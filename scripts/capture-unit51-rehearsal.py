#!/usr/bin/env python3
"""Read-only evidence capture for unit 51 exit-gate items 12 and 13 (Auth Service).

    python scripts/capture-unit51-rehearsal.py preflight --commit <sha>
    python scripts/capture-unit51-rehearsal.py watch --label forward
    python scripts/capture-unit51-rehearsal.py watch --label revert --expect-hash <hash from forward>
    python scripts/capture-unit51-rehearsal.py second-sync before
    python scripts/capture-unit51-rehearsal.py second-sync after

Uses only `kubectl get` with the default (read-only) identity and `git diff`. It never
writes to the cluster. The owner (or Git, through Argo CD) makes the changes; this
script records what happened.

Item 13 (rollback or roll-forward rehearsal): `watch` records a rollout from the moment
Argo CD picks up a new revision until the Deployment has converged, sampling every few
seconds, and judges it against the pass criteria in the item 13 plan.

Item 12 (second sync, no diff): `second-sync before` records the resource versions of
everything Argo manages; after the owner forces a refresh and an explicit sync,
`second-sync after` proves nothing was written.
"""

from __future__ import annotations

import argparse
import datetime
import json
import pathlib
import re
import subprocess
import sys
import time

NS = "veridex-auth"
APP = "auth-service"
DEPLOY = "auth-service"
SERVICE = "auth-service"
QUOTA = "auth-baseline"
ANNOTATION_KEY = "veridex.io/unit51-rollback-rehearsal"
EXPECTED_UID = "d7d8a462-c503-49ed-a1e0-899f372f9465"
REPO = pathlib.Path(__file__).resolve().parents[1]
PATHS = ["kubernetes/applications/auth-service", "kubernetes/cluster/auth-safeguards"]


def sh(args, check=True):
    r = subprocess.run(args, capture_output=True, text=True)
    if check and r.returncode != 0:
        sys.exit(f"command failed: {' '.join(args)}\n{r.stderr.strip()}")
    return r.stdout


def kget(*args):
    return json.loads(sh(["kubectl", *args, "-o", "json"]))


def now():
    return datetime.datetime.now(datetime.timezone.utc)


def stamp(dt=None):
    return (dt or now()).strftime("%Y%m%dT%H%M%SZ")


# ---------------------------------------------------------------- pure helpers (tested)

def diff_is_annotation_only(diff_text: str) -> tuple[bool, list[str]]:
    """True when every changed line is the rehearsal annotation (or a comment about it)."""
    bad = []
    for line in diff_text.splitlines():
        if line.startswith(("+++", "---", "@@", "diff ", "index ")):
            continue
        if line[:1] in "+-":
            body = line[1:].strip()
            if not body or body.startswith("#"):
                continue
            if body.startswith(ANNOTATION_KEY + ":"):
                continue
            bad.append(line)
    return (not bad), bad


def rollout_complete(dep: dict) -> bool:
    spec, st = dep["spec"], dep["status"]
    want = spec.get("replicas", 1)
    return (
        st.get("observedGeneration", 0) >= dep["metadata"]["generation"]
        and st.get("updatedReplicas", 0) == want
        and st.get("replicas", 0) == want
        and st.get("availableReplicas", 0) == want
        and st.get("readyReplicas", 0) == want
    )


def judge(summary: dict, expect_hash: str | None) -> list[tuple[str, bool, str]]:
    """Return (criterion, passed, detail) for a finished rollout summary."""
    out = [
        ("rollout completed within the timeout", summary["completed"], ""),
        ("available replicas never fell below the desired count",
         summary["min_available"] >= summary["desired"], f"minimum {summary['min_available']} of {summary['desired']}"),
        ("the Service always had at least one ready endpoint",
         summary["min_ready_endpoints"] >= 1, f"minimum {summary['min_ready_endpoints']}"),
        ("no container restarted", summary["restart_delta"] == 0, f"delta {summary['restart_delta']}"),
        ("the pod quota never filled", summary["max_quota_used"] < summary["quota_hard"],
         f"peak {summary['max_quota_used']} of {summary['quota_hard']}"),
        ("Argo CD ended Synced and Healthy",
         summary["final_sync"] == "Synced" and summary["final_health"] == "Healthy",
         f"{summary['final_sync']}/{summary['final_health']}"),
        ("the Deployment generation moved", summary["generation_after"] > summary["generation_before"],
         f"{summary['generation_before']} to {summary['generation_after']}"),
    ]
    if expect_hash:
        out.append(("the pod-template hash is the baseline again",
                    summary["hash_after"] == expect_hash, f"{summary['hash_after']} (want {expect_hash})"))
    return out


# ---------------------------------------------------------------- cluster reads

def snapshot() -> dict:
    ns = kget("get", "deploy,pods,endpointslices,resourcequota", "-n", NS)
    app = kget("get", "application", APP, "-n", "argocd")
    dep = next(i for i in ns["items"] if i["kind"] == "Deployment" and i["metadata"]["name"] == DEPLOY)
    pods = [i for i in ns["items"] if i["kind"] == "Pod"
            and i["metadata"].get("labels", {}).get("app.kubernetes.io/name") == DEPLOY]
    slices = [i for i in ns["items"] if i["kind"] == "EndpointSlice"
              and i["metadata"].get("labels", {}).get("kubernetes.io/service-name") == SERVICE]
    quota = next(i for i in ns["items"] if i["kind"] == "ResourceQuota" and i["metadata"]["name"] == QUOTA)
    ready_eps = sum(1 for s in slices for e in s.get("endpoints", []) if e.get("conditions", {}).get("ready"))
    op = app.get("status", {}).get("operationState", {})
    return {
        "t": now().isoformat(timespec="seconds"),
        "argo_revision": app["status"]["sync"].get("revision", ""),
        "argo_sync": app["status"]["sync"]["status"],
        "argo_health": app["status"]["health"]["status"],
        "argo_operation": op.get("phase", ""),
        "generation": dep["metadata"]["generation"],
        "observed": dep["status"].get("observedGeneration", 0),
        "desired": dep["spec"].get("replicas", 1),
        "updated": dep["status"].get("updatedReplicas", 0),
        "ready": dep["status"].get("readyReplicas", 0),
        "available": dep["status"].get("availableReplicas", 0),
        "ready_endpoints": ready_eps,
        "pods": sorted(
            f"{p['metadata']['name']}@{p['spec'].get('nodeName', '?')}" for p in pods
        ),
        "restarts": sum(c.get("restartCount", 0) for p in pods for c in p["status"].get("containerStatuses", [])),
        "template_hash": next((p["metadata"]["labels"].get("pod-template-hash", "") for p in pods), ""),
        "quota_used": int(quota["status"]["used"].get("count/pods", 0)),
        "quota_hard": int(quota["status"]["hard"].get("count/pods", 0)),
        "_dep": dep,
    }


def cluster_uid() -> str:
    return json.loads(sh(["kubectl", "get", "namespace", "kube-system", "-o", "json"]))["metadata"]["uid"]


def header(name: str, result: str, command: str, limitations: str, revision: str) -> list[str]:
    return [
        "gate: unit-51", f"check: {name}", f"captured_utc: {now().strftime('%Y-%m-%dT%H:%M:%SZ')}",
        f"repo_commit: {revision[:12] or 'UNKNOWN'}",
        f"target_identity: kube-system namespace UID {cluster_uid()}",
        "captured_by: agent (read-only identity; the owner merged the changes)",
        f"command: {command}", "proof_class: live", f"result: {result}", f"limitations: {limitations}", "",
    ]


# ---------------------------------------------------------------- commands

def cmd_preflight(args) -> int:
    ok = True

    def check(label, passed, detail=""):
        nonlocal ok
        ok &= bool(passed)
        print(f"{'PASS' if passed else 'FAIL'}  {label}" + (f"  ({detail})" if detail else ""))

    uid = cluster_uid()
    check("connected to the Veridex netcup cluster", uid == EXPECTED_UID, uid)
    s = snapshot()
    check("Argo CD app is Synced and Healthy", s["argo_sync"] == "Synced" and s["argo_health"] == "Healthy",
          f"{s['argo_sync']}/{s['argo_health']}")
    check("no Argo operation is running", s["argo_operation"] != "Running", s["argo_operation"])
    check("all replicas are ready", s["ready"] == s["desired"], f"{s['ready']} of {s['desired']}")
    free = s["quota_hard"] - s["quota_used"]
    check("the pod quota has at least 4 free slots", free >= 4, f"{s['quota_used']} of {s['quota_hard']} used")
    pdb = kget("get", "pdb", "-n", NS)
    allowed = [i["status"].get("disruptionsAllowed", 0) for i in pdb["items"]
               if i["spec"].get("selector", {}).get("matchLabels", {}).get("app.kubernetes.io/name") == DEPLOY]
    check("the disruption budget allows a disruption", bool(allowed) and allowed[0] >= 1, str(allowed))
    sh(["git", "fetch", "-q", "origin", "main"], check=False)
    diff = sh(["git", "diff", "-U0", s["argo_revision"], args.commit, "--", *PATHS], check=False)
    annotation_only, bad = diff_is_annotation_only(diff)
    check(f"the change from the live revision to {args.commit[:12]} touches only the rehearsal annotation",
          annotation_only and bool(diff.strip()), "; ".join(bad[:2]) if bad else ("no diff" if not diff.strip() else ""))
    print("baseline pod-template hash:", s["template_hash"])
    print("baseline pods:", ", ".join(s["pods"]))
    print("\npreflight " + ("PASS" if ok else "FAIL"))
    return 0 if ok else 1


def cmd_watch(args) -> int:
    base = snapshot()
    print(f"baseline: revision {base['argo_revision'][:12]}, generation {base['generation']}, hash {base['template_hash']}")
    print(f"watching every {args.interval}s for up to {args.timeout}s; waiting for the rollout to start")
    samples, t0 = [base], time.time()
    started_at = None
    stable_since = None
    while time.time() - t0 < args.timeout:
        time.sleep(args.interval)
        s = snapshot()
        samples.append(s)
        if started_at is None and (s["generation"] > base["generation"] or s["argo_revision"] != base["argo_revision"]):
            started_at = s["t"]
            print(f"change detected at {started_at}: revision {s['argo_revision'][:12]}, generation {s['generation']}")
        if started_at and s["generation"] > base["generation"] and rollout_complete(s["_dep"]) \
                and s["argo_sync"] == "Synced" and s["argo_health"] == "Healthy":
            stable_since = stable_since or time.time()
            if time.time() - stable_since >= args.settle:
                break
        else:
            stable_since = None
    after = samples[-1]
    window = [x for x in samples if started_at and x["t"] >= started_at] or samples
    summary = {
        "completed": bool(started_at and stable_since),
        "desired": after["desired"],
        "min_available": min(x["available"] for x in window),
        "min_ready_endpoints": min(x["ready_endpoints"] for x in window),
        "restart_delta": after["restarts"] - base["restarts"],
        "max_quota_used": max(x["quota_used"] for x in samples),
        "quota_hard": after["quota_hard"],
        "final_sync": after["argo_sync"], "final_health": after["argo_health"],
        "generation_before": base["generation"], "generation_after": after["generation"],
        "hash_before": base["template_hash"], "hash_after": after["template_hash"],
    }
    verdict = judge(summary, args.expect_hash)
    passed = all(p for _, p, _ in verdict)
    lines = header(f"item 13 rollout ({args.label})", "PASS" if passed else "FAIL",
                   f"capture-unit51-rehearsal.py watch --label {args.label}"
                   + (f" --expect-hash {args.expect_hash}" if args.expect_hash else ""),
                   "Availability is judged from the Deployment status and the Service's EndpointSlices, not from live HTTP "
                   "requests, which would need a probe pod (a cluster write). Reads only; the changes were made through Git.",
                   after["argo_revision"])
    lines += [f"label: {args.label}", f"rollout detected: {started_at or 'NO CHANGE OBSERVED'}",
              f"samples: {len(samples)} every {args.interval}s",
              f"revision: {base['argo_revision'][:12]} -> {after['argo_revision'][:12]}",
              f"pod-template hash: {summary['hash_before']} -> {summary['hash_after']}",
              f"pods before: {', '.join(base['pods'])}", f"pods after: {', '.join(after['pods'])}", "",
              "--- criteria ---"]
    lines += [f"{'PASS' if p else 'FAIL'}  {c}" + (f"  ({d})" if d else "") for c, p, d in verdict]
    lines += ["", "--- timeline (changes only) ---"]
    prev = None
    for x in samples:
        key = tuple(x[k] for k in ("argo_revision", "argo_sync", "argo_health", "argo_operation", "generation",
                                    "updated", "ready", "available", "ready_endpoints", "restarts", "quota_used"))
        if key != prev:
            lines.append(json.dumps({k: v for k, v in x.items() if k not in ("_dep", "pods")}))
            prev = key
    out = pathlib.Path(args.out) / f"rehearsal-{args.label}-{stamp()}.txt"
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print("\n".join(f"{'PASS' if p else 'FAIL'}  {c}" + (f"  ({d})" if d else "") for c, p, d in verdict))
    print("wrote", out)
    return 0 if passed else 1


def sh_managed(kind: str, name: str) -> list:
    obj = kget("get", kind.lower(), name, "-n", NS, "--show-managed-fields")
    return obj["metadata"].get("managedFields", [])


def managed_versions() -> dict:
    app = kget("get", "application", APP, "-n", "argocd")
    out = {}
    for r in app["status"].get("resources", []):
        if r.get("namespace") != NS and r.get("kind") != "Namespace":
            continue
        kind, name = r["kind"], r["name"]
        try:
            obj = kget("get", kind.lower(), name, "-n", NS)
        except SystemExit:
            continue
        argo = [f["time"] for f in sh_managed(kind, name) if f.get("manager") == "argocd-controller"
                and not f.get("subresource")]
        out[f"{kind}/{name}"] = {"resourceVersion": obj["metadata"]["resourceVersion"],
                                  "generation": obj["metadata"].get("generation", 0),
                                  "argo_last_write": max(argo, default="")}
    return out


def cmd_second_sync(args) -> int:
    state = pathlib.Path(args.out) / ".unit51-second-sync-before.json"
    s = snapshot()
    op = kget("get", "application", APP, "-n", "argocd")["status"].get("operationState", {})
    here = {"t": s["t"], "revision": s["argo_revision"], "generation": s["generation"], "replicas": s["desired"],
            "pods": s["pods"], "op_finished": op.get("finishedAt", ""), "managed": managed_versions()}
    if args.phase == "before":
        state.parent.mkdir(parents=True, exist_ok=True)
        state.write_text(json.dumps(here, indent=2), encoding="utf-8")
        print(f"recorded {len(here['managed'])} managed resources at revision {here['revision'][:12]}; now force the refresh and sync")
        return 0
    before = json.loads(state.read_text(encoding="utf-8"))
    app = kget("get", "application", APP, "-n", "argocd")["status"]
    op = app.get("operationState", {})
    res = op.get("syncResult", {}).get("resources", [])
    # resourceVersion also moves on controller status updates (CronJob schedule, HPA metrics),
    # so the test is: no Argo CD write after the baseline, and no generation change.
    changed = sorted(k for k, v in here["managed"].items()
                     if v["argo_last_write"] > before["t"] or v["generation"] != before["managed"].get(k, v)["generation"])
    checks = [
        ("a new sync operation ran after the baseline", op.get("finishedAt", "") > before["op_finished"], op.get("finishedAt", "")),
        ("the operation Succeeded", op.get("phase") == "Succeeded", op.get("phase", "")),
        ("every synced resource reports Synced",
         bool(res) and all(r.get("status") == "Synced" for r in res), str(sorted({r.get("status") for r in res}))),
        ("Argo CD wrote no managed resource after the baseline and no generation changed", not changed, ", ".join(changed[:4])),
        ("the Deployment generation is unchanged", here["generation"] == before["generation"], f"{before['generation']} to {here['generation']}"),
        ("the pod set is unchanged", here["pods"] == before["pods"], ""),
        ("the replica count is unchanged (the autoscaler owns it)", here["replicas"] == before["replicas"], f"{before['replicas']} to {here['replicas']}"),
        ("the revision is the same", here["revision"] == before["revision"], f"{before['revision'][:12]} to {here['revision'][:12]}"),
        ("Argo CD is Synced and Healthy", s["argo_sync"] == "Synced" and s["argo_health"] == "Healthy", f"{s['argo_sync']}/{s['argo_health']}"),
    ]
    passed = all(c[1] for c in checks)
    lines = header("item 12 second sync, no diff", "PASS" if passed else "FAIL",
                   "capture-unit51-rehearsal.py second-sync before|after (the owner ran the refresh and the sync)",
                   "Proves the sync wrote nothing to the managed resources. It does not show the encrypted secrets are unchanged "
                   "beyond their resource versions.", here["revision"])
    lines += [f"{'PASS' if ok else 'FAIL'}  {c}" + (f"  ({d})" if d else "") for c, ok, d in checks]
    lines += ["", "--- managed resources compared ---", *[f"{k}: {v}" for k, v in sorted(here['managed'].items())]]
    out = pathlib.Path(args.out) / f"second-sync-diff-{stamp()}.txt"
    out.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print("\n".join(l for l in lines if l.startswith(("PASS", "FAIL"))))
    print("wrote", out)
    return 0 if passed else 1


def main() -> int:
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)
    p = sub.add_parser("preflight")
    p.add_argument("--commit", required=True, help="the commit the owner is about to merge")
    p = sub.add_parser("watch")
    p.add_argument("--label", required=True, choices=["forward", "revert"])
    p.add_argument("--expect-hash", help="pod-template hash the revert must restore")
    p.add_argument("--interval", type=float, default=2.0)
    p.add_argument("--timeout", type=float, default=1200)
    p.add_argument("--settle", type=float, default=30, help="seconds the result must stay stable")
    p.add_argument("--out", default="docs/evidence/unit-51")
    p = sub.add_parser("second-sync")
    p.add_argument("phase", choices=["before", "after"])
    p.add_argument("--out", default="docs/evidence/unit-51")
    args = ap.parse_args()
    return {"preflight": cmd_preflight, "watch": cmd_watch, "second-sync": cmd_second_sync}[args.cmd](args)


if __name__ == "__main__":
    raise SystemExit(main())
