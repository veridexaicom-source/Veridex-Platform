#!/usr/bin/env python3
"""Unit 3 Argo CD controller recovery drill harness (plan AR-1, deliverable D1).

    python scripts/drill-argocd-controller.py --self-test
    python scripts/drill-argocd-controller.py preflight --context veridex-netcup \
        --drift-target configmap/NAME --drift-app APP
    python scripts/drill-argocd-controller.py e1 --context veridex-netcup \
        --breakglass-kubeconfig PATH --drift-target configmap/NAME --drift-app APP \
        --authorization REF
    python scripts/drill-argocd-controller.py e2 ... --e1-evidence DIR

`preflight` only reads. `e1` and `e2` change the live control plane and refuse to
start without `--authorization REF` (the owner's recorded authorization) and a
break-glass kubeconfig path. `e2` also needs `--e1-evidence DIR`, a PASS e1 run of
the last 24 hours. This script was written and tested against a fake cluster only;
it has not been run live.

Observation always uses the read-only context. The break-glass kubeconfig is used
for exactly three actions and nothing else (`check_mutation`), and only after the
kube-system UID read through that same file equals the expected one:
  1. delete pod argocd-application-controller-0 -n argocd
  2. scale statefulset argocd-application-controller -n argocd --replicas=0|1
  3. delete <kind>/<name> -n veridex-policy-test, only for the declared drift target

Safety: reads refuse Secrets anywhere in the arguments, impersonation, --raw and
any flag that redirects the call to another server or user; the outage ends by a
deadline (OUTAGE_CAP_S minus RESTORE_MARGIN_S), with a short kubectl timeout while
the controller is down; replicas are restored to 1 in a `finally` (retried and
confirmed by a read) for errors, Ctrl-C, SIGTERM and SIGHUP, and a loud message
names the restore command if that fails; evidence is written, also for a
partial run (not when the terminal hangs up and the restore also fails); an existing evidence directory is never overwritten (exit 3). A kill
-9 or power loss cannot be handled: use the restore command in the plan. The
break-glass file is never read or printed by this script: its path is only handed
to kubectl.
"""

from __future__ import annotations

import argparse
import contextlib
import datetime
import hashlib
import json
import pathlib
import signal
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
# Four kubectl calls can still run after the deadline check (the drift delete, the absent check, scale to 1 and the
# confirming read), each up to OUTAGE_KUBECTL_TIMEOUT_S, so the margin is 4 timeouts plus slack.
RESTORE_MARGIN_S = 135
MAX_DWELL_S = OUTAGE_CAP_S - RESTORE_MARGIN_S
CLOCK_SKEW_S = 30
MAX_RECONCILE_AGE_S = 600
REPAIR_LIMIT_S = 300
DEFAULT_DWELL_S = 60
POLL_S = 5
KUBECTL_TIMEOUT_S = 120
OUTAGE_KUBECTL_TIMEOUT_S = 30
RESTORE_ATTEMPTS = 3
E1_MAX_AGE_S = 24 * 3600

KUBECTL = ["kubectl"]
READ_VERBS = {"get", "version"}
BAD_FLAGS = ("--as", "--as-group", "--as-uid", "--token", "--raw", "--kubeconfig", "--context", "--user",
             "--cluster", "--server", "-s", "--certificate-authority", "--client-certificate", "--client-key",
             "--username", "--password", "--insecure-skip-tls-verify", "--tls-server-name", "--filename", "-f",
             "--kustomize", "-k")
FORBIDDEN_KINDS = {"secret", "secrets"}
# Only a ConfigMap may be the drift target: nothing stateful, cluster-scoped, workload-like or credential-bearing.
ALLOWED_DRIFT_KINDS = {"configmap"}


class Refused(Exception):
    """A kubectl call the harness will not send."""


def _child_kwargs() -> dict:
    """Run kubectl in its own process group, so a Ctrl-C at the terminal reaches this script only.

    Without this the terminal sends SIGINT (POSIX) or CTRL_C_EVENT (Windows) to the kubectl child too, and the
    restore's own scale command can die before it is sent.
    """
    if sys.platform == "win32":
        return {"creationflags": subprocess.CREATE_NEW_PROCESS_GROUP}
    return {"start_new_session": True}


# ---------------------------------------------------------------- guards (tested)

def _kind_tokens(token: str) -> set[str]:
    """Every kind named by one positional token such as `pods,secrets`, `secret/x` or `secrets.v1`."""
    return {part.split("/")[0].split(".")[0].lower() for part in token.split(",") if part}


def check_read(args: tuple[str, ...]) -> None:
    if not args:
        raise Refused("no arguments")
    if args[0] not in READ_VERBS:
        raise Refused(f"refusing non-read verb {args[0]!r}")
    for a in args:
        if (a in BAD_FLAGS or any(a.startswith(f + "=") for f in BAD_FLAGS if f.startswith("--"))
                or (a.startswith("-s") and not a.startswith("--"))):  # also the attached form `-shttps://...`
            raise Refused(f"refusing flag {a!r}")
    if args[0] == "get":
        # Check every non-flag token, wherever it sits (`get -n ns secrets` must not slip through).
        for a in args[1:]:
            if not a.startswith("-") and _kind_tokens(a) & FORBIDDEN_KINDS:
                raise Refused(f"refusing to read {a!r}")


def parse_drift_target(value: str) -> tuple[str, str]:
    kind, sep, name = value.partition("/")
    kind = kind.lower()
    if not sep or not name or "/" in name or name.startswith("-") or " " in value:
        raise Refused(f"drift target must be kind/name, got {value!r}")
    if kind not in ALLOWED_DRIFT_KINDS:
        raise Refused(f"drift kind {kind!r} is not allowed (only configmap)")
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
        self.bg_verified = False
        self.bg_context: str | None = None
        self.deferred_interrupt = False
        self.timeout = KUBECTL_TIMEOUT_S

    def _run(self, cmd: list[str]) -> tuple[int, str, str]:
        try:
            p = subprocess.run(cmd, capture_output=True, text=True, timeout=self.timeout, **_child_kwargs())
        except subprocess.TimeoutExpired:
            return 124, "", f"kubectl timed out after {self.timeout} s"
        return p.returncode, p.stdout, p.stderr

    def read(self, *args: str) -> tuple[int, str, str]:
        check_read(args)
        return self._run([*KUBECTL, "--context", self.context, *args])

    def verify_breakglass(self) -> None:
        """The break-glass file must point at the expected cluster before it may change anything."""
        if not self.breakglass:
            raise Refused("no break-glass kubeconfig given")
        self.bg_verified = False
        rc, out, _ = self._run([*KUBECTL, "--kubeconfig", self.breakglass, "config", "current-context"])
        ctx = out.strip() if rc == 0 else ""
        if not ctx:
            raise Refused("break-glass kubeconfig has no current-context")
        rc, out, _ = self._run([*KUBECTL, "--kubeconfig", self.breakglass, "--context", ctx, "get", "namespace",
                                "kube-system", "-o", "json"])
        try:
            uid = json.loads(out)["metadata"]["uid"] if rc == 0 else None
        except (ValueError, KeyError):
            uid = None
        if uid != EXPECTED_UID:
            raise Refused("break-glass kubeconfig does not point at the expected cluster")
        # Every mutation names this context. That pins the context name only: an edit of that context's cluster or
        # server entry between this check and a mutation is not detected, and the script never reads the file.
        self.bg_context = ctx
        self.bg_verified = True

    def mutate(self, *args: str) -> tuple[int, str, str]:
        check_mutation(args, self.drift)
        if not self.breakglass or not self.bg_verified:
            raise Refused("break-glass kubeconfig not verified against the target cluster")
        self.mutations.append(" ".join(args))
        return self._run([*KUBECTL, "--kubeconfig", self.breakglass, "--context", self.bg_context, *args])

    def json(self, *args: str) -> dict:
        rc, out, err = self.read(*args, "-o", "json")
        if rc != 0:
            raise RuntimeError(f"kubectl {' '.join(args)}: {err.strip()}")
        return json.loads(out)


# ---------------------------------------------------------------- pure helpers (tested)

def utc_now() -> datetime.datetime:
    return datetime.datetime.now(datetime.timezone.utc)


def stamp(t: datetime.datetime) -> str:
    return t.strftime("%Y-%m-%dT%H:%M:%SZ")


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
        resources = st.get("resources") or []
        out[a["metadata"]["name"]] = {
            "sync": (st.get("sync") or {}).get("status"),
            "health": (st.get("health") or {}).get("status"),
            "revision": (st.get("sync") or {}).get("revision"),
            "reconciledAt": st.get("reconciledAt"),
            "opFinishedAt": op.get("finishedAt"),
            "opPhase": op.get("phase"),
            "opRunning": op.get("phase") == "Running",
            "opAutomated": bool(((op.get("operation") or {}).get("initiatedBy") or {}).get("automated")),
            "outOfSyncResources": sum(1 for r in resources if r.get("status") == "OutOfSync"),
            "resourceCount": len(resources),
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


def pvc_states(pvcs: dict) -> list[str]:
    """PVC identity and whether it is being deleted: a prune of a PVC in use shows as Terminating."""
    return sorted(f"{p['metadata']['namespace']}/{p['metadata']['name']}:{p['metadata']['uid']}:"
                  f"{'deleting' if p['metadata'].get('deletionTimestamp') else 'live'}"
                  for p in pvcs.get("items", []))


def ready_since(pod: dict | None) -> datetime.datetime | None:
    """When the API server says the pod became Ready (server clock)."""
    for c in (pod or {}).get("status", {}).get("conditions") or []:
        if c.get("type") == "Ready" and c.get("status") == "True":
            return parse_time(c.get("lastTransitionTime"))
    return None


def created_at(pod: dict | None) -> datetime.datetime | None:
    return parse_time(((pod or {}).get("metadata") or {}).get("creationTimestamp"))


def pod_ready(pod: dict) -> bool:
    return any(c.get("type") == "Ready" and c.get("status") == "True"
               for c in pod.get("status", {}).get("conditions") or [])


def snapshot(kube: Kube, main_sha: str, now: datetime.datetime | None = None) -> dict:
    now = now or utc_now()
    workloads = []
    for kind in ("deployments", "statefulsets", "daemonsets"):
        workloads += kube.json("get", kind, "-A")["items"]
    sts = kube.json("get", "statefulset", CONTROLLER_STS, "-n", ARGO_NS)
    pods = kube.json("get", "pods", "-A")
    pvcs = kube.json("get", "persistentvolumeclaims", "-A")
    apps = summarize_apps(kube.json("get", "applications.argoproj.io", "-n", ARGO_NS))
    controller = next((p for p in pods["items"] if p["metadata"]["namespace"] == ARGO_NS
                       and p["metadata"]["name"] == CONTROLLER_POD), None)
    ages = [(now - parse_time(a["reconciledAt"])).total_seconds() for a in apps.values() if a["reconciledAt"]]
    return {
        "taken": stamp(now),
        "min_reconcile_age_s": min(ages, default=None),
        "max_reconcile_age_s": max(ages, default=None),
        "main_sha": main_sha,
        "apps": apps,
        "resource_counts": {n: a["resourceCount"] for n, a in apps.items()},
        "generations": workload_generations(workloads),
        "pod_uids": stable_pod_uids(pods),
        "pvcs": pvc_states(pvcs),
        "sts_spec_sha256": sha(sts["spec"]),
        "sts_replicas": sts["spec"].get("replicas"),
        "controller_ready": bool(controller and pod_ready(controller)),
        "controller_uid": (controller or {}).get("metadata", {}).get("uid"),
        "controller_node": (controller or {}).get("spec", {}).get("nodeName"),
    }


def drift_tracked_by(annotation: str, kind: str, name: str) -> str | None:
    """Argo CD annotation tracking id `app:group/Kind:namespace/name`; None unless it names this object."""
    app, _, rest = annotation.partition(":")
    parts = rest.split(":")
    if not app or len(parts) != 2:
        return None
    gk, nsname = parts
    if gk.split("/")[-1].lower() != kind or nsname != f"{DRIFT_NS}/{name}":
        return None
    return app


def preflight_checks(snap: dict, apps_expected: int, uid: str, main_sha_now: str,
                     drift_present: bool, tracked_by: str | None, drift_app: str) -> dict:
    apps = snap["apps"]
    revs = {a["revision"] for a in apps.values()}
    return {
        "target_uid": {"pass": uid == EXPECTED_UID},
        "app_count": {"pass": len(apps) == apps_expected, "count": len(apps)},
        "all_synced_healthy": {"pass": bool(apps) and all(a["sync"] == "Synced" and a["health"] == "Healthy"
                                                           for a in apps.values())},
        "one_revision_equal_main": {"pass": bool(main_sha_now) and len(revs) == 1
                                    and next(iter(revs)) == snap["main_sha"] == main_sha_now,
                                    "revisions": sorted(r or "" for r in revs)},
        "nothing_out_of_sync": {"pass": all(a["outOfSyncResources"] == 0 for a in apps.values())},
        "no_operation_running": {"pass": not any(a["opRunning"] for a in apps.values())},
        "controller_ready": {"pass": snap["controller_ready"] and snap["sts_replicas"] == 1,
                             "node": snap["controller_node"]},
        "no_pvc_deleting": {"pass": not any(p.endswith(":deleting") for p in snap["pvcs"])},
        # A local clock behind the server shows reconciledAt in the future; one far ahead inflates the ages.
        "clock_and_reconcile_age": {"pass": snap["min_reconcile_age_s"] is not None
                                    and snap["min_reconcile_age_s"] >= -CLOCK_SKEW_S
                                    and snap["max_reconcile_age_s"] <= MAX_RECONCILE_AGE_S,
                                    "min_age_s": snap["min_reconcile_age_s"], "max_age_s": snap["max_reconcile_age_s"]},
        "drift_target_present": {"pass": drift_present},
        "drift_target_tracked": {"pass": tracked_by is not None and tracked_by == drift_app, "tracked_by": tracked_by},
    }


# E2 scales the controller StatefulSet to 0 and back to 1. Each scale is a spec change, so its metadata.generation
# rises by exactly 1 per scale (observed live 2026-10-09: 1 -> 3, docs/evidence/unit-3/drill-20261009T171832Z/e2.json).
# Only that object, only that amount.
E2_CONTROLLER_GENERATION_DELTA = 2
CONTROLLER_GEN_KEY = f"StatefulSet/{ARGO_NS}/{CONTROLLER_STS}"


def _without_expected_controller_bump(before: list[str], after: list[str], delta: int) -> tuple[list[str], list[str]]:
    """Drop the controller StatefulSet entry from both lists only if its generation rose by exactly `delta`."""
    def pick(items):
        return [i for i in items if i.rpartition(":")[0] == CONTROLLER_GEN_KEY]
    b, a = pick(before), pick(after)
    if len(b) != 1 or len(a) != 1:
        return before, after
    try:
        if int(a[0].rpartition(":")[2]) - int(b[0].rpartition(":")[2]) != delta:
            return before, after
    except ValueError:
        return before, after
    return [i for i in before if i != b[0]], [i for i in after if i != a[0]]


def compare_snapshots(before: dict, after: dict, controller_generation_delta: int = 0) -> dict:
    """EG3: nothing but the controller changed. A moved or unknown `main` makes the result INVALID.

    `controller_generation_delta` is the exact generation rise allowed on the controller StatefulSet (E2: 2).
    Any other amount, or any other object, is a change."""
    if not before["main_sha"] or before["main_sha"] != after["main_sha"]:
        return {"result": "INVALID", "reason": "origin/main moved or could not be read during the window"}
    gen_before, gen_after = before["generations"], after["generations"]
    if controller_generation_delta:
        gen_before, gen_after = _without_expected_controller_bump(gen_before, gen_after, controller_generation_delta)
    gen_diff = sorted(set(gen_before) ^ set(gen_after))
    pod_diff = sorted(set(before["pod_uids"]) ^ set(after["pod_uids"]))
    pvc_diff = sorted(set(before["pvcs"]) ^ set(after["pvcs"]))
    res_diff = sorted(n for n in set(before["resource_counts"]) | set(after["resource_counts"])
                      if before["resource_counts"].get(n) != after["resource_counts"].get(n))
    ok = not (gen_diff or pod_diff or pvc_diff or res_diff)
    return {"result": "PASS" if ok else "FAIL", "generation_changes": gen_diff, "pod_changes": pod_diff,
            "pvc_changes": pvc_diff, "resource_count_changes": res_diff}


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


def wait_until(clock: Clock, predicate, limit_s: float):
    """Poll predicate until true; return (ok, seconds waited)."""
    start = clock.now()
    while True:
        if predicate():
            return True, (clock.now() - start).total_seconds()
        waited = (clock.now() - start).total_seconds()
        if waited >= limit_s:
            return False, waited
        clock.sleep(min(POLL_S, max(limit_s - waited, 0)) or POLL_S)


def _not_found(err: str) -> bool:
    return "notfound" in err.replace(" ", "").lower()


def controller_pod(kube: Kube) -> dict | None:
    """The controller pod, or None when it is really gone. Any other read error is an error, not 'gone'."""
    rc, out, err = kube.read("get", "pod", CONTROLLER_POD, "-n", ARGO_NS, "-o", "json")
    if rc == 0:
        return json.loads(out)
    if _not_found(err):
        return None
    raise RuntimeError(f"cannot read the controller pod: {err.strip()}")


def drift_exists(kube: Kube) -> bool:
    rc, _, err = kube.read("get", kube.drift[0], kube.drift[1], "-n", DRIFT_NS)
    if rc == 0:
        return True
    if _not_found(err):
        return False
    raise RuntimeError(f"cannot tell whether the drift target exists: {err.strip()}")


def controller_running(kube: Kube) -> bool:
    pod = controller_pod(kube)
    return bool(pod and pod_ready(pod))


def apps_now(kube: Kube) -> dict:
    return summarize_apps(kube.json("get", "applications.argoproj.io", "-n", ARGO_NS))


def run_e1(kube: Kube, clock: Clock, main_sha) -> dict:
    kube.verify_breakglass()  # again, right before the change
    before = snapshot(kube, main_sha(), clock.now())
    old_uid = before["controller_uid"]
    t0 = clock.now()
    rc, _, err = kube.mutate("delete", "pod", CONTROLLER_POD, "-n", ARGO_NS)
    if rc != 0:
        return {"experiment": "E1", "result": "FAIL", "reason": f"delete failed: {err.strip()}", "before": before}

    seen = {}

    def replaced_and_ready() -> bool:
        pod = controller_pod(kube)
        # A new pod (new UID) must be Ready: an untouched old pod proves nothing.
        ok_ = bool(pod and pod_ready(pod) and pod["metadata"]["uid"] != old_uid)
        if ok_:
            seen["pod"] = pod
        return ok_

    ready, _ = wait_until(clock, replaced_and_ready, READY_LIMIT_S)
    ready_s = (clock.now() - t0).total_seconds()  # from the delete command, as the plan SLI says
    # Reconciliation must be newer than the moment the API server says the new pod became Ready, so a skewed
    # local clock cannot make an old reconcile count.
    back = ready_since(seen.get("pod")) or clock.now()
    reconciled, rec_s = wait_until(clock, lambda: reconciled_after(apps_now(kube), back), RECONCILE_LIMIT_S)
    green, _ = wait_until(clock, lambda: all_green(apps_now(kube)), 60)
    after = snapshot(kube, main_sha(), clock.now())
    cmp_ = compare_snapshots(before, after)
    ok = ready and ready_s <= READY_LIMIT_S and reconciled and green and cmp_["result"] == "PASS"
    result = "INVALID" if cmp_["result"] == "INVALID" else ("PASS" if ok else "FAIL")
    return {"experiment": "E1", "result": result, "started": stamp(t0),
            "ready_s": round(ready_s, 1), "ready_limit_s": READY_LIMIT_S, "ready": ready,
            "reconciled_s": round(rec_s, 1), "reconciled_limit_s": RECONCILE_LIMIT_S, "reconciled": reconciled,
            "all_green_after": green, "eg3": cmp_, "before": before, "after": after}


RESTORE_COMMAND = (f"kubectl --kubeconfig <break-glass> --context <its context> -n {ARGO_NS} scale statefulset "
                   f"{CONTROLLER_STS} --replicas=1")


def loud_restore_message() -> None:
    print(f"RESTORE FAILED: the controller may still be at 0 replicas. Run now: {RESTORE_COMMAND}", file=sys.stderr)


@contextlib.contextmanager
def deferred_signals(kube: Kube):
    """Hold SIGINT, SIGTERM, SIGHUP and SIGBREAK while the restore runs; a second Ctrl-C must not abandon it."""
    old = {}

    def note(signum, _frame):
        kube.deferred_interrupt = True

    try:
        for name in ("SIGINT", "SIGTERM", "SIGHUP", "SIGBREAK"):
            if hasattr(signal, name):
                try:
                    old[name] = signal.signal(getattr(signal, name), note)
                except (ValueError, OSError):  # not the main thread
                    pass
        yield
    finally:
        for name, handler in old.items():
            signal.signal(getattr(signal, name), handler)


def restore_controller(kube: Kube, clock: Clock) -> bool:
    """Scale to 1 and confirm by a read; retried. Idempotent (a no-op when already 1). Signals are held."""
    with deferred_signals(kube):
        for attempt in range(1, RESTORE_ATTEMPTS + 1):
            try:
                kube.mutate("scale", "statefulset", CONTROLLER_STS, "-n", ARGO_NS, "--replicas=1")
                rc, out, _ = kube.read("get", "statefulset", CONTROLLER_STS, "-n", ARGO_NS, "-o", "json")
                if rc == 0 and json.loads(out)["spec"].get("replicas") == 1:
                    return True
            except Exception:  # noqa: BLE001 - any failure is retried; nothing may abandon the restore
                pass
            if attempt < RESTORE_ATTEMPTS:
                clock.sleep(POLL_S * attempt)
    loud_restore_message()
    return False


def run_e2(kube: Kube, clock: Clock, main_sha, drift_app: str, dwell_s: int = DEFAULT_DWELL_S) -> dict:
    kind, name = kube.drift
    kube.verify_breakglass()  # again, right before the change
    before = snapshot(kube, main_sha(), clock.now())
    outage_start = clock.now()
    deadline = outage_start + datetime.timedelta(seconds=OUTAGE_CAP_S - RESTORE_MARGIN_S)
    drift_deleted = False
    absent_during = False
    reason = None
    interrupt: BaseException | None = None
    kube.timeout = OUTAGE_KUBECTL_TIMEOUT_S  # a hung kubectl must not eat the outage budget
    try:
        rc, _, err = kube.mutate("scale", "statefulset", CONTROLLER_STS, "-n", ARGO_NS, "--replicas=0")
        if rc != 0:
            raise RuntimeError(f"scale to 0 failed: {err.strip()}")
        remaining = (deadline - clock.now()).total_seconds()
        down, _ = wait_until(clock, lambda: not controller_running(kube), min(60, max(remaining, 0)))
        if not down:
            raise RuntimeError("controller still running after scale to 0; no outage, drift not created")
        if clock.now() >= deadline:
            raise RuntimeError("no time left in the outage window; drift not created")
        rc, _, err = kube.mutate("delete", kind, name, "-n", DRIFT_NS)
        drift_deleted = rc == 0
        if not drift_deleted:
            raise RuntimeError(f"drift delete failed: {err.strip()}")
        remaining = (deadline - clock.now()).total_seconds()
        clock.sleep(max(min(dwell_s, remaining), 0))
        # While the controller is down the target must still be gone, or the outage proved nothing.
        absent_during = not drift_exists(kube)  # only NotFound counts as absent
        if not absent_during:
            raise RuntimeError("drift target present at the end of the outage; not an outage proof")
    except BaseException as exc:  # noqa: BLE001 - the restore below must run for any failure or interrupt
        reason = f"{type(exc).__name__}: {exc}"
        if not isinstance(exc, Exception):
            interrupt = exc
    finally:
        restored = restore_controller(kube, clock)
        kube.timeout = KUBECTL_TIMEOUT_S
    outage_end = clock.now()
    outage_s = (outage_end - outage_start).total_seconds()
    if interrupt is None and kube.deferred_interrupt:
        interrupt = KeyboardInterrupt("signal received during the restore")
    if interrupt is not None:
        interrupt.partial = {"restored": restored, "outage_s": round(outage_s, 1), "drift_deleted": drift_deleted,
                             "drift_absent_during_outage": absent_during, "before": before}
        raise interrupt
    try:
        ready, ready_s = wait_until(clock, lambda: controller_running(kube), READY_LIMIT_S) if restored else (False, 0)
        back = clock.now()
        # The repairing operation must finish after the restored pod was created, by the server's clock.
        anchor = (created_at(controller_pod(kube)) if restored else None) or outage_end

        fixed, fix_s = wait_until(clock, lambda: drift_exists(kube), REPAIR_LIMIT_S) if restored and drift_deleted else (False, 0)

        def repair_recorded() -> bool:
            # The object exists before Argo records the operation as finished, so poll for the record.
            app = apps_now(kube).get(drift_app, {})
            finished = parse_time(app.get("opFinishedAt"))
            return (app.get("opPhase") == "Succeeded" and bool(app.get("opAutomated"))
                    and finished is not None and finished >= anchor)

        automated, _ = wait_until(clock, repair_recorded, max(REPAIR_LIMIT_S - fix_s, 0)) if fixed else (False, 0)
        green, _ = wait_until(clock, lambda: all_green(apps_now(kube)), 60) if restored else (False, 0)
        after = snapshot(kube, main_sha(), clock.now())
        cmp_ = compare_snapshots(before, after, E2_CONTROLLER_GENERATION_DELTA)
        ok = (reason is None and restored and absent_during and ready and fixed and automated and green
              and outage_s <= OUTAGE_CAP_S and cmp_["result"] == "PASS")
        result = "INVALID" if cmp_["result"] == "INVALID" else ("PASS" if ok else "FAIL")
        return {"experiment": "E2", "result": result, "reason": reason, "outage_s": round(outage_s, 1),
                "outage_cap_s": OUTAGE_CAP_S, "restored": restored, "drift_absent_during_outage": absent_during,
                "ready": ready, "ready_s": round(ready_s, 1), "drift_repaired": fixed, "repair_s": round(fix_s, 1),
                "repair_limit_s": REPAIR_LIMIT_S, "repair_by_automation": automated, "all_green_after": green,
                "eg3": cmp_, "returned": stamp(back), "before": before, "after": after}
    except Exception as exc:  # noqa: BLE001 - a read failure after the restore is a recorded ERROR, not a crash
        return {"experiment": "E2", "result": "ERROR", "restored": restored, "outage_s": round(outage_s, 1),
                "reason": f"{reason + ' | ' if reason else ''}after the restore: {type(exc).__name__}: {exc}",
                "drift_absent_during_outage": absent_during, "before": before}
    except BaseException as exc:  # an interrupt after the restore: keep what is known, then let it through
        exc.partial = {"restored": restored, "outage_s": round(outage_s, 1), "drift_deleted": drift_deleted,
                       "drift_absent_during_outage": absent_during, "before": before}
        raise


def end_state(kube: Kube, preflight_snap: dict, main_sha, now: datetime.datetime | None = None) -> dict:
    snap = snapshot(kube, main_sha(), now)
    drift_present = drift_exists(kube)
    spec_same = snap["sts_spec_sha256"] == preflight_snap["sts_spec_sha256"]
    green = all_green(snap["apps"])
    ok = snap["sts_replicas"] == 1 and snap["controller_ready"] and spec_same and green and drift_present
    return {"result": "PASS" if ok else "FAIL", "replicas": snap["sts_replicas"],
            "controller_ready": snap["controller_ready"], "spec_unchanged": spec_same,
            "all_green": green, "drift_target_present": drift_present,
            "break_glass_actions": list(kube.mutations)}


def check_e1_evidence(path: pathlib.Path, now: datetime.datetime, drift_target: str = "",
                      drift_app: str = "") -> str | None:
    """None when `path` holds a whole, recent PASS e1 run for this drift target; else the reason it is not.

    The hashes sit beside the files, so this guards against mistakes (a wrong or edited directory), not
    against someone who recomputes them.
    """
    try:
        sums = json.loads((path / "SHA256SUMS.json").read_text(encoding="utf-8"))
        docs = {}
        for name in ("preflight.json", "e1.json", "end-state.json", "verdict.json"):
            raw = (path / name).read_bytes()
            if sums.get(name) != hashlib.sha256(raw).hexdigest():
                return f"{name} does not match SHA256SUMS.json"
            docs[name] = json.loads(raw)
    except (OSError, ValueError):
        return "e1 evidence is missing, incomplete or unreadable"
    try:
        if docs["e1.json"].get("result") != "PASS" or docs["end-state.json"].get("result") != "PASS" \
                or docs["verdict.json"].get("overall") != "PASS" or docs["verdict.json"].get("command") != "e1":
            return "e1 did not PASS as a whole run"
        pre = docs["preflight.json"]
        if not pre.get("checks", {}).get("target_uid", {}).get("pass"):
            return "e1 ran against another cluster"
        if pre.get("drift_target") != drift_target or pre.get("drift_app") != drift_app:
            return "e1 ran with a different drift target or application"
        started = parse_time(docs["e1.json"].get("started"))
        age = (now - started).total_seconds() if started else None
        if age is None or age < -CLOCK_SKEW_S or age > E1_MAX_AGE_S:
            return "e1 evidence is not from the last 24 hours"
    except (AttributeError, TypeError, ValueError, KeyError):
        return "e1 evidence is malformed"
    return None


# ---------------------------------------------------------------- evidence and CLI

def write_evidence(out_root: pathlib.Path, files: dict) -> pathlib.Path:
    out = out_root / f"drill-{utc_now().strftime('%Y%m%dT%H%M%SZ')}"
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
    sha_ = p.stdout.split()[0] if p.returncode == 0 and p.stdout.strip() else ""
    if not sha_:
        raise RuntimeError("could not read origin/main")
    return sha_


def cluster_uid(kube: Kube) -> str:
    return kube.json("get", "namespace", "kube-system")["metadata"]["uid"]


def drift_tracking(kube: Kube) -> tuple[bool, str | None]:
    kind, name = kube.drift
    rc, out, _ = kube.read("get", kind, name, "-n", DRIFT_NS, "-o", "json")
    if rc != 0:
        return False, None
    ann = (json.loads(out)["metadata"].get("annotations") or {}).get("argocd.argoproj.io/tracking-id", "")
    return True, drift_tracked_by(ann, kind, name)


def _raise_on_signal(signum, _frame):
    raise KeyboardInterrupt(f"signal {signum}")


def main(argv=None) -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("command", nargs="?", choices=["preflight", "e1", "e2"])
    ap.add_argument("--self-test", action="store_true")
    ap.add_argument("--context")
    ap.add_argument("--breakglass-kubeconfig")
    ap.add_argument("--drift-target")
    ap.add_argument("--drift-app")
    ap.add_argument("--authorization", help="reference of the owner's recorded authorization")
    ap.add_argument("--e1-evidence", help="directory of a PASS e1 run (required for e2)")
    ap.add_argument("--dwell", type=int, default=DEFAULT_DWELL_S, help=f"seconds, 0 to {MAX_DWELL_S}")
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
    if not 0 <= args.dwell <= MAX_DWELL_S:
        print(f"--dwell must be between 0 and {MAX_DWELL_S}", file=sys.stderr)
        return 2
    live = args.command != "preflight"
    if live and (not args.authorization or not args.breakglass_kubeconfig):
        print("e1/e2 need --authorization and --breakglass-kubeconfig", file=sys.stderr)
        return 2
    if args.command == "e2":
        problem = check_e1_evidence(pathlib.Path(args.e1_evidence), utc_now(), args.drift_target, args.drift_app) \
            if args.e1_evidence else "e2 needs --e1-evidence"
        if problem:
            print(problem, file=sys.stderr)
            return 2
    kube = Kube(args.context, args.breakglass_kubeconfig, drift)
    uid = cluster_uid(kube)
    if uid != EXPECTED_UID:
        print(f"target UID mismatch: {uid}", file=sys.stderr)
        return 2
    if live:
        try:
            kube.verify_breakglass()
        except Refused as exc:
            print(exc, file=sys.stderr)
            return 2
        for name in ("SIGTERM", "SIGHUP", "SIGBREAK"):  # SIGHUP does not exist on Windows; SIGBREAK is its Ctrl-Break
            if hasattr(signal, name):
                signal.signal(getattr(signal, name), _raise_on_signal)
    clock = Clock()
    snap0 = snapshot(kube, git_main_sha(), utc_now())
    present, tracked = drift_tracking(kube)
    pre = preflight_checks(snap0, EXPECTED_APPS, uid, git_main_sha(), present, tracked, args.drift_app)
    files = {"preflight.json": {"checks": pre, "snapshot": snap0, "authorization": args.authorization,
                                "drift_target": args.drift_target, "drift_app": args.drift_app}}
    ok = all(c["pass"] for c in pre.values())
    interrupted: BaseException | None = None
    if live and ok:
        exp = args.command
        try:
            if exp == "e1":
                files["e1.json"] = run_e1(kube, clock, git_main_sha)
            else:
                files["e2.json"] = run_e2(kube, clock, git_main_sha, args.drift_app, args.dwell)
        except BaseException as exc:  # noqa: BLE001 - always record a partial run
            files[f"{exp}.json"] = {**getattr(exc, "partial", {}), "experiment": exp.upper(), "result": "ERROR",
                                    "reason": f"{type(exc).__name__}: {exc}", "break_glass_actions": list(kube.mutations)}
            if not isinstance(exc, Exception):
                interrupted = exc
        try:
            files["end-state.json"] = end_state(kube, snap0, git_main_sha, utc_now())
        except BaseException as exc:  # noqa: BLE001
            files["end-state.json"] = {"result": "ERROR", "reason": f"{type(exc).__name__}: {exc}",
                                       "break_glass_actions": list(kube.mutations)}
        if files["end-state.json"].get("replicas") != 1:
            loud_restore_message()  # whatever happened, an operator must see the controller may be down
        ok = files[f"{exp}.json"]["result"] == "PASS" and files["end-state.json"]["result"] == "PASS"
    elif live:
        print("preflight failed; nothing was changed", file=sys.stderr)
    files["verdict.json"] = {"command": args.command, "overall": "PASS" if ok else "FAIL",
                             "preflight": all(c["pass"] for c in pre.values()),
                             "experiment": files.get(f"{args.command}.json", {}).get("result"),
                             "end_state": files.get("end-state.json", {}).get("result")}
    out = write_evidence(REPO / args.out, files)
    print(f"{args.command}: {'PASS' if ok else 'FAIL'} -> {out}")
    if interrupted is not None:
        return 130
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
