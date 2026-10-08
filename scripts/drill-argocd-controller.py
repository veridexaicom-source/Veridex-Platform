#!/usr/bin/env python3
"""Unit 3 Argo CD controller recovery drill harness (plan AR-1, deliverable D1).

    python scripts/drill-argocd-controller.py --self-test
    python scripts/drill-argocd-controller.py preflight --context veridex-netcup \
        --drift-target configmap/NAME --drift-app APP
    python scripts/drill-argocd-controller.py e1|e2 --context veridex-netcup \
        --breakglass-kubeconfig PATH --drift-target configmap/NAME --drift-app APP \
        --authorization REF

`preflight` only reads. `e1` and `e2` change the live control plane and refuse to
start without `--authorization REF` (the owner's recorded authorization) and a
break-glass kubeconfig path. This script was written and tested against a fake
cluster only; it has not been run live.

Observation always uses the read-only context. The break-glass kubeconfig is used
for exactly three actions and nothing else (`check_mutation`):
  1. delete pod argocd-application-controller-0 -n argocd
  2. scale statefulset argocd-application-controller -n argocd --replicas=0|1
  3. delete <kind>/<name> -n veridex-policy-test, only for the declared drift target

Safety: reads refuse Secrets, impersonation and --raw; the kube-system UID is
checked first (exit 2 on mismatch, nothing written); the outage is capped at
OUTAGE_CAP_S and replicas are restored to 1 in a `finally`; an existing evidence
directory is never overwritten (exit 3). The break-glass file is never read or
printed by this script: its path is only handed to kubectl.
"""

from __future__ import annotations

import argparse
import datetime
import hashlib
import json
import pathlib
import subprocess
import sys
import time

EXPECTED_UID = "d7d8a462-c503-49ed-a1e0-899f372f9465"
REPO = pathlib.Path(__file__).resolve().parents[1]
DEFAULT_OUT = "docs/evidence/unit-3"
ARGO_NS = "argocd"
CONTROLLER_POD = "argocd-application-controller-0"
CONTROLLER_STS = "argocd-application-controller"
DRIFT_NS = "veridex-policy-test"
EXPECTED_APPS = 28
READY_LIMIT_S = 120
RECONCILE_LIMIT_S = 300
OUTAGE_CAP_S = 300
REPAIR_LIMIT_S = 300
DEFAULT_DWELL_S = 60
POLL_S = 5

READ_VERBS = {"get", "version"}
BAD_FLAGS = ("--as", "--as-group", "--as-uid", "--token", "--raw", "--kubeconfig", "--context")
FORBIDDEN_KINDS = {"secret", "secrets"}
# Kinds a drift target may never be: anything stateful, cluster-scoped or credential-bearing.
FORBIDDEN_DRIFT_KINDS = {"secret", "secrets", "namespace", "namespaces", "pvc", "persistentvolumeclaim",
                         "persistentvolumeclaims", "pv", "persistentvolume", "persistentvolumes",
                         "deployment", "statefulset", "daemonset", "pod", "application", "applications",
                         "appproject", "appprojects", "serviceaccount", "role", "rolebinding",
                         "clusterrole", "clusterrolebinding", "networkpolicy", "resourcequota"}
ALLOWED_DRIFT_KINDS = {"configmap", "service", "cronjob"}


class Refused(Exception):
    """A kubectl call the harness will not send."""


# ---------------------------------------------------------------- guards (tested)

def check_read(args: tuple[str, ...]) -> None:
    if not args:
        raise Refused("no arguments")
    if args[0] not in READ_VERBS:
        raise Refused(f"refusing non-read verb {args[0]!r}")
    for a in args:
        if a in BAD_FLAGS or any(a.startswith(f + "=") for f in BAD_FLAGS):
            raise Refused(f"refusing flag {a!r}")
    if args[0] == "get" and len(args) > 1:
        kinds = {kind.split("/")[0].split(".")[0].lower() for kind in args[1].split(",")}
        if kinds & FORBIDDEN_KINDS:
            raise Refused(f"refusing to read {args[1]!r}")


def parse_drift_target(value: str) -> tuple[str, str]:
    kind, sep, name = value.partition("/")
    kind = kind.lower()
    if not sep or not name or "/" in name or name.startswith("-") or " " in value:
        raise Refused(f"drift target must be kind/name, got {value!r}")
    if kind in FORBIDDEN_DRIFT_KINDS or kind not in ALLOWED_DRIFT_KINDS:
        raise Refused(f"drift kind {kind!r} is not allowed")
    return kind, name


def check_mutation(args: tuple[str, ...], drift: tuple[str, str] | None) -> None:
    """Allow exactly the three drill actions; refuse everything else."""
    a = tuple(args)
    if a == ("delete", "pod", CONTROLLER_POD, "-n", ARGO_NS):
        return
    if a in (("scale", "statefulset", CONTROLLER_STS, "-n", ARGO_NS, "--replicas=0"),
             ("scale", "statefulset", CONTROLLER_STS, "-n", ARGO_NS, "--replicas=1")):
        return
    if drift and a == ("delete", drift[0], drift[1], "-n", DRIFT_NS):
        parse_drift_target(f"{drift[0]}/{drift[1]}")
        return
    raise Refused(f"refusing mutation {' '.join(a)!r}")


class Kube:
    """Two identities: read-only context for observation, break-glass file for the 3 actions."""

    def __init__(self, context: str, breakglass: str | None, drift: tuple[str, str] | None):
        self.context, self.breakglass, self.drift = context, breakglass, drift
        self.mutations: list[str] = []

    def _run(self, cmd: list[str]) -> tuple[int, str, str]:
        try:
            p = subprocess.run(cmd, capture_output=True, text=True, timeout=120)
        except subprocess.TimeoutExpired:
            return 124, "", "kubectl timed out after 120 s"
        return p.returncode, p.stdout, p.stderr

    def read(self, *args: str) -> tuple[int, str, str]:
        check_read(args)
        return self._run(["kubectl", "--context", self.context, *args])

    def mutate(self, *args: str) -> tuple[int, str, str]:
        check_mutation(args, self.drift)
        if not self.breakglass:
            raise Refused("no break-glass kubeconfig given")
        self.mutations.append(" ".join(args))
        return self._run(["kubectl", "--kubeconfig", self.breakglass, *args])

    def json(self, *args: str) -> dict:
        rc, out, err = self.read(*args, "-o", "json")
        if rc != 0:
            raise RuntimeError(f"kubectl {' '.join(args)}: {err.strip()}")
        return json.loads(out)


# ---------------------------------------------------------------- pure helpers (tested)

def utc_now() -> datetime.datetime:
    return datetime.datetime.now(datetime.timezone.utc)


def parse_time(value: str | None) -> datetime.datetime | None:
    if not value:
        return None
    return datetime.datetime.strptime(value, "%Y-%m-%dT%H:%M:%SZ").replace(tzinfo=datetime.timezone.utc)


def sha(obj) -> str:
    return hashlib.sha256(json.dumps(obj, sort_keys=True, separators=(",", ":")).encode()).hexdigest()


def summarize_apps(apps: dict) -> dict:
    out = {}
    for a in apps.get("items", []):
        st = a.get("status", {})
        op = st.get("operationState") or {}
        out[a["metadata"]["name"]] = {
            "sync": (st.get("sync") or {}).get("status"),
            "health": (st.get("health") or {}).get("status"),
            "revision": (st.get("sync") or {}).get("revision"),
            "reconciledAt": st.get("reconciledAt"),
            "opFinishedAt": op.get("finishedAt"),
            "opPhase": op.get("phase"),
            "opRunning": op.get("phase") == "Running",
            "opAutomated": bool(((op.get("operation") or {}).get("initiatedBy") or {}).get("automated")),
            "outOfSyncResources": sum(1 for r in st.get("resources") or [] if r.get("status") == "OutOfSync"),
        }
    return out


def workload_generations(items: list[dict]) -> list[str]:
    return sorted(f"{i['kind']}/{i['metadata']['namespace']}/{i['metadata']['name']}:{i['metadata'].get('generation')}"
                  for i in items)


def stable_pod_uids(pods: dict) -> list[str]:
    """Pod UIDs outside Job-owned pods and outside the controller pod."""
    out = []
    for p in pods.get("items", []):
        owners = {o.get("kind") for o in p["metadata"].get("ownerReferences") or []}
        if "Job" in owners:
            continue
        if p["metadata"]["namespace"] == ARGO_NS and p["metadata"]["name"] == CONTROLLER_POD:
            continue
        out.append(f"{p['metadata']['namespace']}/{p['metadata']['name']}:{p['metadata']['uid']}")
    return sorted(out)


def pod_ready(pod: dict) -> bool:
    return any(c.get("type") == "Ready" and c.get("status") == "True"
               for c in pod.get("status", {}).get("conditions") or [])


def snapshot(kube: Kube, main_sha: str) -> dict:
    workloads = []
    for kind in ("deployments", "statefulsets", "daemonsets"):
        workloads += kube.json("get", kind, "-A")["items"]
    sts = kube.json("get", "statefulset", CONTROLLER_STS, "-n", ARGO_NS)
    pods = kube.json("get", "pods", "-A")
    apps = summarize_apps(kube.json("get", "applications.argoproj.io", "-n", ARGO_NS))
    controller = next((p for p in pods["items"] if p["metadata"]["namespace"] == ARGO_NS
                       and p["metadata"]["name"] == CONTROLLER_POD), None)
    return {
        "taken": utc_now().strftime("%Y-%m-%dT%H:%M:%SZ"),
        "main_sha": main_sha,
        "apps": apps,
        "generations": workload_generations(workloads),
        "pod_uids": stable_pod_uids(pods),
        "sts_spec_sha256": sha(sts["spec"]),
        "sts_replicas": sts["spec"].get("replicas"),
        "controller_ready": bool(controller and pod_ready(controller)),
        "controller_node": (controller or {}).get("spec", {}).get("nodeName"),
    }


def preflight_checks(snap: dict, apps_expected: int, uid: str, main_sha_now: str,
                     drift_present: bool, drift_tracked_by: str | None, drift_app: str) -> dict:
    apps = snap["apps"]
    revs = {a["revision"] for a in apps.values()}
    return {
        "target_uid": {"pass": uid == EXPECTED_UID},
        "app_count": {"pass": len(apps) == apps_expected, "count": len(apps)},
        "all_synced_healthy": {"pass": bool(apps) and all(a["sync"] == "Synced" and a["health"] == "Healthy"
                                                           for a in apps.values())},
        "one_revision_equal_main": {"pass": len(revs) == 1 and next(iter(revs)) == snap["main_sha"] == main_sha_now,
                                    "revisions": sorted(r or "" for r in revs)},
        "nothing_out_of_sync": {"pass": all(a["outOfSyncResources"] == 0 for a in apps.values())},
        "no_operation_running": {"pass": not any(a["opRunning"] for a in apps.values())},
        "controller_ready": {"pass": snap["controller_ready"] and snap["sts_replicas"] == 1,
                             "node": snap["controller_node"]},
        "drift_target_present": {"pass": drift_present},
        "drift_target_tracked": {"pass": drift_tracked_by == drift_app, "tracked_by": drift_tracked_by},
    }


def compare_snapshots(before: dict, after: dict) -> dict:
    """EG3: nothing but the controller changed. A moved `main` makes the result INVALID."""
    if before["main_sha"] != after["main_sha"]:
        return {"result": "INVALID", "reason": "origin/main moved during the window"}
    gen_diff = sorted(set(before["generations"]) ^ set(after["generations"]))
    pod_diff = sorted(set(before["pod_uids"]) ^ set(after["pod_uids"]))
    ok = not gen_diff and not pod_diff
    return {"result": "PASS" if ok else "FAIL", "generation_changes": gen_diff, "pod_changes": pod_diff}


def reconciled_after(apps: dict, moment: datetime.datetime) -> bool:
    for a in apps.values():
        t = parse_time(a.get("reconciledAt"))
        if t is None or t < moment:
            return False
    return bool(apps)


def all_green(apps: dict) -> bool:
    return bool(apps) and all(a["sync"] == "Synced" and a["health"] == "Healthy" for a in apps.values())


# ---------------------------------------------------------------- experiments

class Clock:
    def __init__(self, sleep=time.sleep, now=utc_now):
        self.sleep, self.now = sleep, now


def wait_until(clock: Clock, predicate, limit_s: int):
    """Poll predicate until true; return (ok, seconds waited)."""
    start = clock.now()
    while True:
        if predicate():
            return True, (clock.now() - start).total_seconds()
        if (clock.now() - start).total_seconds() >= limit_s:
            return False, (clock.now() - start).total_seconds()
        clock.sleep(POLL_S)


def controller_ready_now(kube: Kube) -> bool:
    rc, out, _ = kube.read("get", "pod", CONTROLLER_POD, "-n", ARGO_NS, "-o", "json")
    return rc == 0 and pod_ready(json.loads(out))


def apps_now(kube: Kube) -> dict:
    return summarize_apps(kube.json("get", "applications.argoproj.io", "-n", ARGO_NS))


def run_e1(kube: Kube, clock: Clock, main_sha) -> dict:
    before = snapshot(kube, main_sha())
    t0 = clock.now()
    rc, _, err = kube.mutate("delete", "pod", CONTROLLER_POD, "-n", ARGO_NS)
    if rc != 0:
        return {"experiment": "E1", "result": "FAIL", "reason": f"delete failed: {err.strip()}"}
    # The old pod can still report Ready for a moment: wait for it to go, then for the new one.
    wait_until(clock, lambda: not controller_ready_now(kube), 60)
    ready, ready_s = wait_until(clock, lambda: controller_ready_now(kube), READY_LIMIT_S)
    back = clock.now()
    reconciled, rec_s = wait_until(clock, lambda: reconciled_after(apps_now(kube), back), RECONCILE_LIMIT_S)
    green, _ = wait_until(clock, lambda: all_green(apps_now(kube)), 60)
    after = snapshot(kube, main_sha())
    cmp_ = compare_snapshots(before, after)
    ok = ready and reconciled and green and cmp_["result"] == "PASS"
    result = "INVALID" if cmp_["result"] == "INVALID" else ("PASS" if ok else "FAIL")
    return {"experiment": "E1", "result": result, "started": t0.strftime("%Y-%m-%dT%H:%M:%SZ"),
            "ready_s": round(ready_s, 1), "ready_limit_s": READY_LIMIT_S, "ready": ready,
            "reconciled_s": round(rec_s, 1), "reconciled_limit_s": RECONCILE_LIMIT_S, "reconciled": reconciled,
            "all_green_after": green, "eg3": cmp_, "before": before, "after": after}


def restore_controller(kube: Kube) -> bool:
    """Idempotent: scale to 1 (a no-op when already 1)."""
    rc, _, _ = kube.mutate("scale", "statefulset", CONTROLLER_STS, "-n", ARGO_NS, "--replicas=1")
    return rc == 0


def run_e2(kube: Kube, clock: Clock, main_sha, drift_app: str, dwell_s: int = DEFAULT_DWELL_S) -> dict:
    kind, name = kube.drift
    before = snapshot(kube, main_sha())
    outage_start = clock.now()
    restored = False
    drift_deleted = False
    reason = None
    try:
        rc, _, err = kube.mutate("scale", "statefulset", CONTROLLER_STS, "-n", ARGO_NS, "--replicas=0")
        if rc != 0:
            raise RuntimeError(f"scale to 0 failed: {err.strip()}")
        wait_until(clock, lambda: not controller_ready_now(kube), 60)
        rc, _, err = kube.mutate("delete", kind, name, "-n", DRIFT_NS)
        drift_deleted = rc == 0
        if not drift_deleted:
            raise RuntimeError(f"drift delete failed: {err.strip()}")
        dwell = min(dwell_s, OUTAGE_CAP_S - 30)
        clock.sleep(max(dwell, 0))
    except Exception as exc:  # noqa: BLE001 - the restore below must run for any failure
        reason = f"{type(exc).__name__}: {exc}"
    finally:
        restored = restore_controller(kube)
    outage_s = (clock.now() - outage_start).total_seconds()
    back = clock.now()
    ready, ready_s = wait_until(clock, lambda: controller_ready_now(kube), READY_LIMIT_S) if restored else (False, 0)

    def repaired() -> bool:
        return kube.read("get", kind, name, "-n", DRIFT_NS)[0] == 0

    fixed, fix_s = wait_until(clock, repaired, REPAIR_LIMIT_S) if restored and drift_deleted else (False, 0)
    app = apps_now(kube).get(drift_app, {})
    finished = parse_time(app.get("opFinishedAt"))
    # The repairing operation must be automated and must have finished after the controller returned.
    automated = bool(app.get("opAutomated")) and finished is not None and finished >= back
    green, _ = wait_until(clock, lambda: all_green(apps_now(kube)), 60) if restored else (False, 0)
    after = snapshot(kube, main_sha())
    cmp_ = compare_snapshots(before, after)
    # Pods of the controller are excluded from the pod set; replicas and spec are checked by EG6.
    ok = (reason is None and restored and ready and fixed and automated and green
          and outage_s <= OUTAGE_CAP_S and cmp_["result"] == "PASS")
    result = "INVALID" if cmp_["result"] == "INVALID" else ("PASS" if ok else "FAIL")
    return {"experiment": "E2", "result": result, "reason": reason, "outage_s": round(outage_s, 1),
            "outage_cap_s": OUTAGE_CAP_S, "restored": restored, "ready": ready, "ready_s": round(ready_s, 1),
            "drift_repaired": fixed, "repair_s": round(fix_s, 1), "repair_limit_s": REPAIR_LIMIT_S,
            "repair_by_automation": automated, "all_green_after": green, "eg3": cmp_,
            "returned": back.strftime("%Y-%m-%dT%H:%M:%SZ"), "before": before, "after": after}


def end_state(kube: Kube, preflight_snap: dict, main_sha) -> dict:
    snap = snapshot(kube, main_sha())
    ok = (snap["sts_replicas"] == 1 and snap["controller_ready"]
          and snap["sts_spec_sha256"] == preflight_snap["sts_spec_sha256"])
    return {"result": "PASS" if ok else "FAIL", "replicas": snap["sts_replicas"],
            "spec_unchanged": snap["sts_spec_sha256"] == preflight_snap["sts_spec_sha256"],
            "break_glass_actions": list(kube.mutations)}


# ---------------------------------------------------------------- evidence and CLI

def write_evidence(out_root: pathlib.Path, files: dict) -> pathlib.Path:
    stamp = utc_now().strftime("%Y%m%dT%H%M%SZ")
    out = out_root / f"drill-{stamp}"
    if out.exists():
        raise SystemExit(f"{out} exists; refusing to overwrite")
    out.mkdir(parents=True)
    hashes = {}
    for name, body in files.items():
        data = (json.dumps(body, indent=2, sort_keys=True) + "\n").encode()
        (out / name).write_bytes(data)
        hashes[name] = hashlib.sha256(data).hexdigest()
    (out / "SHA256SUMS.json").write_bytes((json.dumps(hashes, indent=2, sort_keys=True) + "\n").encode())
    return out


def git_main_sha() -> str:
    p = subprocess.run(["git", "ls-remote", "origin", "refs/heads/main"], capture_output=True, text=True,
                       cwd=REPO, timeout=60)
    return p.stdout.split()[0] if p.returncode == 0 and p.stdout.strip() else ""


def cluster_uid(kube: Kube) -> str:
    return kube.json("get", "namespace", "kube-system")["metadata"]["uid"]


def drift_tracking(kube: Kube) -> tuple[bool, str | None]:
    kind, name = kube.drift
    rc, out, _ = kube.read("get", kind, name, "-n", DRIFT_NS, "-o", "json")
    if rc != 0:
        return False, None
    meta = json.loads(out)["metadata"]
    label = (meta.get("labels") or {}).get("app.kubernetes.io/instance")
    ann = (meta.get("annotations") or {}).get("argocd.argoproj.io/tracking-id", "")
    return True, (ann.split(":")[0] if ann else label)


def main(argv=None) -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("command", nargs="?", choices=["preflight", "e1", "e2"])
    ap.add_argument("--self-test", action="store_true")
    ap.add_argument("--context")
    ap.add_argument("--breakglass-kubeconfig")
    ap.add_argument("--drift-target")
    ap.add_argument("--drift-app")
    ap.add_argument("--authorization", help="reference of the owner's recorded authorization")
    ap.add_argument("--dwell", type=int, default=DEFAULT_DWELL_S)
    ap.add_argument("--out", default=DEFAULT_OUT)
    args = ap.parse_args(argv)
    if args.self_test:
        import pytest
        return pytest.main([str(REPO / "tests" / "test_drill_argocd_controller.py"), "-q"])
    if not args.command or not args.context or not args.drift_target or not args.drift_app:
        ap.error("command, --context, --drift-target and --drift-app are required")
    try:
        drift = parse_drift_target(args.drift_target)
    except Refused as exc:
        print(exc, file=sys.stderr)
        return 2
    if args.command != "preflight" and (not args.authorization or not args.breakglass_kubeconfig):
        print("e1/e2 need --authorization and --breakglass-kubeconfig", file=sys.stderr)
        return 2
    kube = Kube(args.context, args.breakglass_kubeconfig, drift)
    uid = cluster_uid(kube)
    if uid != EXPECTED_UID:
        print(f"target UID mismatch: {uid}", file=sys.stderr)
        return 2
    clock = Clock()
    main_sha = git_main_sha
    snap0 = snapshot(kube, main_sha())
    present, tracked = drift_tracking(kube)
    pre = preflight_checks(snap0, EXPECTED_APPS, uid, main_sha(), present, tracked, args.drift_app)
    files = {"preflight.json": {"checks": pre, "snapshot": snap0, "authorization": args.authorization}}
    ok = all(c["pass"] for c in pre.values())
    if args.command != "preflight" and ok:
        run = run_e1 if args.command == "e1" else (lambda k, c, m: run_e2(k, c, m, args.drift_app, args.dwell))
        files[f"{args.command}.json"] = run(kube, clock, main_sha)
        files["end-state.json"] = end_state(kube, snap0, main_sha)
        ok = files[f"{args.command}.json"]["result"] == "PASS" and files["end-state.json"]["result"] == "PASS"
    elif args.command != "preflight":
        print("preflight failed; nothing was changed", file=sys.stderr)
    out = write_evidence(REPO / args.out, files)
    print(f"{args.command}: {'PASS' if ok else 'FAIL'} -> {out}")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
