#!/usr/bin/env python3
"""Read-only evidence capture for build-plan units 8 and 9 (Cilium Envoy, Hubble Peer, Hubble Relay).

    python scripts/capture-units-8-9-hubble.py --context veridex-netcup
    python scripts/capture-units-8-9-hubble.py --self-test          # no cluster needed

Unit 8 (`docs/Engineering Documents/sequential-service-build-plan.md`, Stage A):
"Cilium Envoy and Hubble Peer -- Verify node coverage and flow visibility."
Unit 9: "Hubble Relay repair -- Restore ready endpoints before declaring network
observability complete."

Checks (each PASS or FAIL in verdict.json):
  U8-1  cilium agent DaemonSet has one ready pod on every node
  U8-2  cilium-envoy DaemonSet has one ready pod on every node
  U8-3  hubble-peer Service has a ready endpoint on every node
  U8-4  flow visibility: the newest finished `policy-test-hubble` Job (it runs
        `hubble observe` through hubble-relay every 5 minutes) succeeded, is
        recent, and its log carries POLICY_TEST_HUBBLE_PASS with FORWARDED and
        DROPPED flows
  U9-1  hubble-relay Deployment has all desired replicas ready
  U9-2  hubble-relay Service has at least one ready endpoint
  U9-3  no hubble-relay container terminated in the last hour (not crash-looping)

Safety: kubectl `get`, `logs` and `version` only, through a guard that also
refuses impersonation, token and --raw flags and any read of Secrets or
ConfigMaps. The kube-system UID is checked first; on a mismatch nothing is
written (exit 2). Output is a new directory `<out>/<UTC stamp>/`; an existing
one is never overwritten (exit 3). Files are written as bytes so their hashes
hold on Windows. Endpoint addresses and flow contents are not stored: only
counts, node names and verdict totals.
"""

from __future__ import annotations

import argparse
import collections
import datetime
import hashlib
import json
import pathlib
import re
import subprocess
import sys

EXPECTED_UID = "d7d8a462-c503-49ed-a1e0-899f372f9465"
REPO = pathlib.Path(__file__).resolve().parents[1]
DEFAULT_OUT = "docs/evidence/unit-8-9"
NS = "kube-system"
POLICY_NS = "veridex-policy-test"
HUBBLE_JOB_LABEL = "veridex.io/policy-test-suite=hubble"
PASS_MARKER = "POLICY_TEST_HUBBLE_PASS"
JOB_MAX_AGE_MIN = 15
RESTART_WINDOW_MIN = 60

READ_VERBS = {"get", "logs", "version"}
BAD_FLAGS = ("--as", "--as-group", "--as-uid", "--token", "--raw", "--kubeconfig")
FORBIDDEN_KINDS = ("secret", "secrets", "configmap", "configmaps", "cm")
MUTATING = ("apply", "create", "delete", "patch", "replace", "exec", "cp", "label",
            "annotate", "scale", "rollout", "port-forward", "edit", "drain", "cordon",
            "uncordon", "taint", "set", "run", "expose", "debug", "attach")

CONTEXT: str | None = None


def check_args(args: tuple[str, ...]) -> None:
    """Raise SystemExit unless args are a read-only kubectl call this script allows."""
    if not args:
        raise SystemExit("k(): no arguments")
    if args[0] == "config":
        if tuple(args) != ("config", "current-context"):
            raise SystemExit("k(): only `config current-context` is allowed")
        return
    if args[0] not in READ_VERBS:
        raise SystemExit(f"k(): refusing non-read kubectl verb {args[0]!r}")
    for a in args:
        if a in BAD_FLAGS or any(a.startswith(f + "=") for f in BAD_FLAGS):
            raise SystemExit(f"k(): refusing flag {a!r}")
    if args[0] == "get" and len(args) > 1:
        kinds = {kind.split("/")[0].split(".")[0].lower() for kind in args[1].split(",")}
        if kinds & set(FORBIDDEN_KINDS):
            raise SystemExit(f"k(): refusing to read {args[1]!r}")


def k(*args: str) -> tuple[int, str, str]:
    check_args(args)
    cmd = ["kubectl"] + (["--context", CONTEXT] if CONTEXT else []) + list(args)
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=120)
    except subprocess.TimeoutExpired:
        return 124, "", "kubectl timed out after 120 s"
    return p.returncode, p.stdout, p.stderr


def kj(*args: str) -> dict:
    rc, out, err = k(*args, "-o", "json")
    if rc != 0:
        raise RuntimeError(f"kubectl {' '.join(args)}: {err.strip()}")
    return json.loads(out)


# ---------------------------------------------------------------- pure helpers (tested)

def parse_time(value: str | None) -> datetime.datetime | None:
    if not value:
        return None
    return datetime.datetime.strptime(value, "%Y-%m-%dT%H:%M:%SZ").replace(
        tzinfo=datetime.timezone.utc)


def selector_string(workload: dict) -> str:
    """Label selector from a workload's own spec.selector; refuses matchExpressions."""
    sel = workload.get("spec", {}).get("selector") or {}
    if sel.get("matchExpressions"):
        raise ValueError("selector uses matchExpressions; not supported")
    labels = sel.get("matchLabels") or {}
    if not labels:
        raise ValueError("workload has no matchLabels selector")
    return ",".join(f"{key}={labels[key]}" for key in sorted(labels))


def _pod_ready(pod: dict) -> bool:
    for c in pod.get("status", {}).get("conditions") or []:
        if c.get("type") == "Ready":
            return c.get("status") == "True"
    return False


def daemonset_coverage(ds: dict, pods: dict, node_names: list[str]) -> dict:
    """One ready pod of the DaemonSet on every node."""
    ready_on: dict[str, int] = collections.Counter()
    seen_on: set[str] = set()
    for p in pods.get("items", []):
        node = p.get("spec", {}).get("nodeName")
        if not node:
            continue
        seen_on.add(node)
        if _pod_ready(p):
            ready_on[node] += 1
    nodes = sorted(node_names)
    missing = [n for n in nodes if n not in seen_on]
    not_ready = [n for n in nodes if n in seen_on and ready_on[n] == 0]
    status = ds.get("status", {})
    desired = status.get("desiredNumberScheduled")
    ready = status.get("numberReady")
    ok = (bool(nodes) and not missing and not not_ready
          and desired == len(nodes) and ready == len(nodes))
    return {"pass": ok, "nodes": len(nodes), "desired": desired, "ready": ready,
            "missing_nodes": missing, "not_ready_nodes": not_ready}


def endpointslice_summary(slices: dict) -> dict:
    """Ready endpoint count and the node names they sit on (addresses not kept)."""
    ready = 0
    total = 0
    nodes: set[str] = set()
    for s in slices.get("items", []):
        for ep in s.get("endpoints") or []:
            total += 1
            if (ep.get("conditions") or {}).get("ready") is True:
                ready += 1
                if ep.get("nodeName"):
                    nodes.add(ep["nodeName"])
    return {"endpoints": total, "ready": ready, "ready_nodes": sorted(nodes)}


def latest_finished_job(jobs: dict) -> dict | None:
    """Newest Job that has finished (succeeded or failed), by completion/start time."""
    finished = []
    for j in jobs.get("items", []):
        st = j.get("status", {})
        conds = {c.get("type"): c.get("status") for c in st.get("conditions") or []}
        if conds.get("Complete") == "True" or conds.get("Failed") == "True":
            when = parse_time(st.get("completionTime")) or parse_time(st.get("startTime"))
            if when is None:
                for c in st.get("conditions") or []:
                    when = when or parse_time(c.get("lastTransitionTime"))
            finished.append((when or datetime.datetime.min.replace(tzinfo=datetime.timezone.utc), j))
    if not finished:
        return None
    return max(finished, key=lambda pair: pair[0])[1]


def job_result(job: dict, now: datetime.datetime, max_age_min: int) -> dict:
    st = job.get("status", {})
    conds = {c.get("type"): c.get("status") for c in st.get("conditions") or []}
    finished = parse_time(st.get("completionTime")) or parse_time(st.get("startTime"))
    age = (now - finished).total_seconds() / 60 if finished else None
    succeeded = conds.get("Complete") == "True" and (st.get("succeeded") or 0) >= 1
    # -2: tolerate the capturing PC's clock running a little behind the cluster.
    recent = age is not None and -2 <= age <= max_age_min
    return {"name": job["metadata"]["name"], "succeeded": succeeded,
            "finished_utc": st.get("completionTime") or st.get("startTime"),
            "age_minutes": round(age, 1) if age is not None else None, "recent": recent}


def parse_flow_log(text: str) -> dict:
    """Totals from a policy-test-hubble log: marker, verdict counts, flow node names."""
    verdicts: collections.Counter = collections.Counter()
    nodes: set[str] = set()
    for line in text.splitlines():
        line = line.strip()
        if not line.startswith("{"):
            continue
        try:
            doc = json.loads(line)
        except json.JSONDecodeError:
            continue
        flow = doc.get("flow") if isinstance(doc.get("flow"), dict) else doc
        verdict = flow.get("verdict")
        if verdict:
            verdicts[verdict] += 1
        if flow.get("node_name"):
            nodes.add(flow["node_name"])
    marker = any(line.strip() == PASS_MARKER for line in text.splitlines())
    return {"pass_marker": marker, "verdicts": dict(sorted(verdicts.items())),
            "flow_nodes": sorted(nodes)}


def relay_restart_health(pods: dict, now: datetime.datetime, window_min: int) -> dict:
    rows = []
    ok = bool(pods.get("items"))
    for p in pods.get("items", []):
        for cs in p.get("status", {}).get("containerStatuses") or []:
            term = (cs.get("lastState") or {}).get("terminated") or {}
            finished = parse_time(term.get("finishedAt"))
            recent = (finished is not None
                      and (now - finished).total_seconds() / 60 <= window_min)
            rows.append({"pod": p["metadata"]["name"], "container": cs.get("name"),
                         "ready": bool(cs.get("ready")),
                         "restartCount": cs.get("restartCount", 0),
                         "lastTerminatedUtc": term.get("finishedAt"),
                         "terminatedWithinWindow": recent})
            if recent or not cs.get("ready"):
                ok = False
    return {"pass": ok and bool(rows), "window_minutes": window_min, "containers": rows}


def evaluate(data: dict, now: datetime.datetime) -> dict:
    """Turn captured inputs into the seven checks. Pure: no cluster access."""
    nodes = data["node_names"]
    checks: dict[str, dict] = {}
    checks["U8-1 cilium agent on every node"] = daemonset_coverage(
        data["cilium_ds"], data["cilium_pods"], nodes)
    checks["U8-2 cilium-envoy on every node"] = daemonset_coverage(
        data["envoy_ds"], data["envoy_pods"], nodes)
    peer = endpointslice_summary(data["peer_slices"])
    peer["pass"] = sorted(peer["ready_nodes"]) == sorted(nodes) and peer["ready"] >= len(nodes) > 0
    checks["U8-3 hubble-peer ready on every node"] = peer
    job = data.get("hubble_job")
    if job is None:
        flow = {"pass": False, "reason": "no finished policy-test-hubble Job found"}
    else:
        flow = job_result(job, now, JOB_MAX_AGE_MIN)
        flow.update(parse_flow_log(data.get("hubble_log", "")))
        v = flow["verdicts"]
        flow["pass"] = (flow["succeeded"] and flow["recent"] and flow["pass_marker"]
                        and v.get("FORWARDED", 0) > 0 and v.get("DROPPED", 0) > 0)
    checks["U8-4 flow visibility through hubble-relay"] = flow
    dep = data["relay_deploy"]
    desired = dep.get("spec", {}).get("replicas")
    ready = dep.get("status", {}).get("readyReplicas", 0)
    checks["U9-1 hubble-relay replicas ready"] = {
        "pass": bool(desired) and ready == desired, "desired": desired, "ready": ready}
    relay = endpointslice_summary(data["relay_slices"])
    relay["pass"] = relay["ready"] >= 1
    checks["U9-2 hubble-relay ready endpoint"] = relay
    checks["U9-3 hubble-relay not crash-looping"] = relay_restart_health(
        data["relay_pods"], now, RESTART_WINDOW_MIN)
    return checks


def verdict(checks: dict, files: dict, errors: dict) -> dict:
    unit8 = all(v["pass"] for key, v in checks.items() if key.startswith("U8-"))
    unit9 = all(v["pass"] for key, v in checks.items() if key.startswith("U9-"))
    ok = not errors and unit8 and unit9 and len(checks) == 7
    return {"result": "PASS" if ok else "FAIL",
            "unit8": "PASS" if unit8 and not errors else "FAIL",
            "unit9": "PASS" if unit9 and not errors else "FAIL",
            "checks": {key: "PASS" if v["pass"] else "FAIL" for key, v in checks.items()},
            "files_sha256": files, "errors": errors}


# ---------------------------------------------------------------- self-test

def self_test() -> int:
    text = pathlib.Path(__file__).read_text(encoding="utf-8")
    calls = re.findall(r"\bkj?\(\s*\"([a-z-]+)\"", text)
    bad = sorted({c for c in calls if c in MUTATING or c not in READ_VERBS | {"config"}})
    refused = 0
    probes = (("exec", "pod", "--", "hubble"), ("get", "secrets", "-A"), ("get", "cm"),
              ("logs", "x", "--as=admin"), ("get", "--raw", "/api"), ("port-forward", "svc/x"))
    for probe in probes:
        try:
            check_args(probe)
        except SystemExit:
            refused += 1
    print(f"kubectl verbs used: {sorted(set(calls))}")
    print(f"guard refused {refused} of {len(probes)} forbidden probes")
    if bad or refused != len(probes):
        print(f"SELF-TEST FAIL: bad verbs {bad}, refused {refused}/{len(probes)}")
        return 1
    print("SELF-TEST PASS")
    return 0


# ---------------------------------------------------------------- main

def capture() -> dict:
    """All cluster reads, in one place."""
    data: dict = {}
    data["node_names"] = [n["metadata"]["name"] for n in kj("get", "nodes")["items"]]
    data["cilium_ds"] = kj("get", "daemonset", "cilium", "-n", NS)
    data["cilium_pods"] = kj("get", "pods", "-n", NS, "-l", selector_string(data["cilium_ds"]))
    data["envoy_ds"] = kj("get", "daemonset", "cilium-envoy", "-n", NS)
    data["envoy_pods"] = kj("get", "pods", "-n", NS, "-l", selector_string(data["envoy_ds"]))
    data["peer_slices"] = kj("get", "endpointslices", "-n", NS,
                             "-l", "kubernetes.io/service-name=hubble-peer")
    data["relay_deploy"] = kj("get", "deployment", "hubble-relay", "-n", NS)
    data["relay_pods"] = kj("get", "pods", "-n", NS, "-l", selector_string(data["relay_deploy"]))
    data["relay_slices"] = kj("get", "endpointslices", "-n", NS,
                              "-l", "kubernetes.io/service-name=hubble-relay")
    job = latest_finished_job(kj("get", "jobs", "-n", POLICY_NS, "-l", HUBBLE_JOB_LABEL))
    data["hubble_job"] = job
    data["hubble_log"] = ""
    if job is not None:
        pods = kj("get", "pods", "-n", POLICY_NS, "-l", f"job-name={job['metadata']['name']}")
        if pods.get("items"):
            name = pods["items"][0]["metadata"]["name"]
            rc, out, err = k("logs", name, "-n", POLICY_NS)
            if rc != 0:
                raise RuntimeError(f"kubectl logs {name}: {err.strip()}")
            data["hubble_log"] = out
    return data


def main(argv: list[str] | None = None) -> int:
    global CONTEXT
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--context", help="kubectl context to use (default: current)")
    ap.add_argument("--out", default=DEFAULT_OUT, help=f"evidence root (default {DEFAULT_OUT})")
    ap.add_argument("--self-test", action="store_true")
    a = ap.parse_args(argv)
    if a.self_test:
        return self_test()
    CONTEXT = a.context
    if not CONTEXT:
        rc, cur, err = k("config", "current-context")
        if rc != 0 or not cur.strip():
            print(f"ABORT: no current kubectl context ({err.strip()}). Nothing was written.",
                  file=sys.stderr)
            return 2
        CONTEXT = cur.strip()

    rc, uid, err = k("get", "namespace", "kube-system", "-o", "jsonpath={.metadata.uid}")
    if rc != 0 or uid.strip() != EXPECTED_UID:
        print(f"ABORT: target-context mismatch: kube-system uid {uid.strip() or err.strip()!r}, "
              f"expected {EXPECTED_UID}. Nothing was written.", file=sys.stderr)
        return 2

    now = datetime.datetime.now(datetime.timezone.utc)
    root = pathlib.Path(a.out)
    out = (root if root.is_absolute() else REPO / root) / now.strftime("%Y%m%dT%H%M%SZ")
    if out.exists():
        print(f"ABORT: {out} already exists; evidence is never overwritten.", file=sys.stderr)
        return 3

    errors: dict[str, str] = {}
    checks: dict = {}
    try:
        checks = evaluate(capture(), now)
    except Exception as exc:  # recorded, never hidden
        errors["capture"] = str(exc)

    out.mkdir(parents=True)
    hashes: dict[str, str] = {}

    def write(name: str, data) -> None:
        body = (json.dumps(data, indent=2, sort_keys=True) + "\n").encode("utf-8")
        (out / f"{name}.json").write_bytes(body)
        hashes[f"{name}.json"] = hashlib.sha256(body).hexdigest()

    write("identity", {"captured_utc": now.strftime("%Y-%m-%dT%H:%M:%SZ"),
                       "kube_system_uid": uid.strip(), "expected_uid": EXPECTED_UID,
                       "context": CONTEXT})
    write("checks", checks)
    v = verdict(checks, dict(hashes), errors)
    write("verdict", v)

    shown = out.relative_to(REPO) if out.is_relative_to(REPO) else out
    print(f"units 8-9: {v['result']} (unit 8 {v['unit8']}, unit 9 {v['unit9']}) -> {shown}")
    for key, result in v["checks"].items():
        print(f"  {result}  {key}")
    for key, msg in errors.items():
        print(f"  ERROR {key}: {msg}")
    return 0 if v["result"] == "PASS" else 1


if __name__ == "__main__":
    sys.exit(main())
