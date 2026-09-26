#!/usr/bin/env python3
"""Scheduled O10 guard drift check: P1, acceptance check G14-B11.

Runs as the in-cluster CronJob monitoring/o10-drift-check every five minutes
(docs/security/p1-scheduled-drift-check.md). Each run evaluates, read-only:

  G14-B9, read-only form   the six veridex-o10-* guard objects exist, keep
                           failurePolicy Fail and validationActions [Deny],
                           bind the policy they are named after, report no
                           type-checking warnings and carry no Argo CD
                           annotation except tracking-id; the guard
                           Application reports Synced overall and for each
                           guard object, from a reconcile under 600 s old;
                           and no NetworkPolicy or CiliumNetworkPolicy exists
                           in the four covered namespaces.
  G14-B10, live form       every live-configuration rule of
                           scripts/check-o10-argocd-config.py (argocd-cm,
                           argocd-cmd-params-cm, the guard Application and
                           its AppProject). The repository-evidence inputs
                           are not evaluated here.

Field-by-field equality with Git is Argo CD's diff: B10, in the same run,
proves nothing can suppress that diff for the guard kinds. B9's server-side
dry run is NOT run: it needs create permission and this identity is
read-only by design.

Result: PASS resolves the O10GuardDrift alert and exits 0 (so the CronJob's
lastSuccessfulTime moves and the missed-run alert stays quiet). Anything
else -- drift, or a check that cannot complete -- posts O10GuardDrift (P0)
to Alertmanager and exits 1. Failing to post exits 2. Standard library only,
apart from the checker's PyYAML.
"""

from __future__ import annotations

import importlib.util
import json
import os
import ssl
import sys
import urllib.error
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

# The guard, as committed in kubernetes/cluster/policies/
# o10-network-policy-deferral.yaml. tests/test_o10_drift_check.py fails CI if
# these drift from that file.
GUARD_NAMES = (
    "veridex-o10-deny-namespaced-network-policy",
    "veridex-o10-host-only-clusterwide-policy",
    "veridex-o10-deny-admin-network-policy",
)
NAMESPACED_GUARD = "veridex-o10-deny-namespaced-network-policy"
COVERED_NAMESPACES = ("cnpg-system", "veridex-database", "veridex-messaging", "veridex-derived")
GUARD_APP = "cluster-policies"
ARGO_NS = "argocd"
SELF_NS = "monitoring"
SELF_CRONJOB = "o10-drift-check"

VAP = "ValidatingAdmissionPolicy"
VAPB = "ValidatingAdmissionPolicyBinding"
ADM = "/apis/admissionregistration.k8s.io/v1"

# Argo CD refreshes every 120 s + 60 s jitter here (B10 evidence); a status
# older than this means the controller is not comparing, so Synced is stale.
MAX_RECONCILE_AGE_SECONDS = 600
# endsAt on a firing alert. Three runs: a persisting failure is re-posted
# long before this, and an alert whose poster died still clears eventually
# (the missed-run alert covers that case).
ALERT_HOLD_SECONDS = 900
RUNBOOK = "docs/security/p1-scheduled-drift-check.md#when-o10guarddrift-fires"
ALERT_LABELS = {
    "alertname": "O10GuardDrift",
    "severity": "P0",
    "class": "security",
    "namespace": SELF_NS,
    "source": SELF_CRONJOB,
}
ANNOTATION_LIMIT = 3500

API_SERVER = os.environ.get("O10_API_SERVER", "https://kubernetes.default.svc")
ALERTMANAGER = os.environ.get("O10_ALERTMANAGER", "http://alertmanager.monitoring.svc:9093")
SA_DIR = Path("/var/run/secrets/kubernetes.io/serviceaccount")
HTTP_TIMEOUT = 15


def load_checker():
    """scripts/check-o10-argocd-config.py, at the same relative path in the
    repository and in the image (/app/scripts/...)."""
    path = Path(os.environ.get("O10_CHECKER") or
                Path(__file__).resolve().parents[2] / "scripts" / "check-o10-argocd-config.py")
    spec = importlib.util.spec_from_file_location("check_o10_argocd_config", path)
    module = importlib.util.module_from_spec(spec)
    assert spec.loader
    spec.loader.exec_module(module)
    return module


# Fields the API server adds to the guard objects and stores (acceptance
# spec G14-B9: "Values the API server defaults in and stores ... are not
# drift"). Each may appear live without being in the committed file, but only
# with exactly this value. Anything else live that the file does not set is
# drift. "*" stands for any list index. VERIFIED against the live objects
# 2026-09-26.
SERVER_DEFAULTS = {
    VAP: {
        ("matchConstraints", "matchPolicy"): "Equivalent",
        ("matchConstraints", "namespaceSelector"): {},
        ("matchConstraints", "objectSelector"): {},
        ("matchConstraints", "resourceRules", "*", "scope"): "*",
    },
    VAPB: {
        ("matchResources", "matchPolicy"): "Equivalent",
        ("matchResources", "namespaceSelector"): {},
        ("matchResources", "objectSelector"): {},
        ("matchResources", "resourceRules", "*", "scope"): "*",
    },
}


def load_committed_guard():
    """{(kind, name): object} from kubernetes/cluster/policies/
    o10-network-policy-deferral.yaml, at the same relative path in the
    repository and in the image (/app/kubernetes/...). The image is rebuilt
    whenever that file changes (.github/workflows/o10-drift-check.yml)."""
    import yaml  # the image's only dependency, installed for the checker

    path = Path(os.environ.get("O10_GUARD_FILE") or
                Path(__file__).resolve().parents[2] / "kubernetes" / "cluster" / "policies"
                / "o10-network-policy-deferral.yaml")
    docs = [d for d in yaml.safe_load_all(path.read_text(encoding="utf-8")) if d]
    return {(d["kind"], d["metadata"]["name"]): d for d in docs
            if d.get("kind") in (VAP, VAPB) and d["metadata"]["name"] in GUARD_NAMES}


def _pattern(path):
    return tuple("*" if isinstance(p, int) else p for p in path)


def _fmt(path):
    out = ""
    for p in path:
        out += f"[{p}]" if isinstance(p, int) else f".{p}"
    return out or "."


def spec_drift(kind, want, got, path=()):
    """Every field `want` (the committed spec) sets must be equal in `got`
    (the live spec), and `got` may hold nothing more than SERVER_DEFAULTS.
    Lists must have the same length and are compared item by item."""
    if isinstance(want, dict):
        if not isinstance(got, dict):
            return [f"{_fmt(path)} is {type(got).__name__}, not an object"]
        out = []
        for k, v in want.items():
            if k not in got:
                out.append(f"{_fmt(path + (k,))} is missing")
            else:
                out += spec_drift(kind, v, got[k], path + (k,))
        for k, v in got.items():
            if k in want:
                continue
            allowed = SERVER_DEFAULTS.get(kind, {})
            key = _pattern(path + (k,))
            if key not in allowed:
                out.append(f"{_fmt(path + (k,))} is set live but not in Git")
            elif v != allowed[key]:
                out.append(f"{_fmt(path + (k,))} is {json.dumps(v)[:80]}, not the server default "
                           f"{json.dumps(allowed[key])}")
        return out
    if isinstance(want, list):
        if not isinstance(got, list):
            return [f"{_fmt(path)} is {type(got).__name__}, not a list"]
        if len(got) != len(want):
            return [f"{_fmt(path)} has {len(got)} items live, {len(want)} in Git"]
        out = []
        for i, (w, g) in enumerate(zip(want, got)):
            out += spec_drift(kind, w, g, path + (i,))
        return out
    return [] if want == got else [f"{_fmt(path)} is {json.dumps(got)[:80]} live, {json.dumps(want)[:80]} in Git"]


class Api:
    """Read-only GETs as the pod's ServiceAccount. O10_API_SERVER without a
    token (e.g. `kubectl proxy`) is for an operator dry run only."""

    def __init__(self):
        token_file = SA_DIR / "token"
        self.token = token_file.read_text(encoding="utf-8").strip() if token_file.exists() else None
        ca = SA_DIR / "ca.crt"
        self.ctx = ssl.create_default_context(cafile=str(ca)) if ca.exists() else None

    def get(self, path):
        """The object, or None on 404. Any other failure raises."""
        headers = {"Accept": "application/json"}
        if self.token:
            headers["Authorization"] = f"Bearer {self.token}"
        req = urllib.request.Request(API_SERVER + path, headers=headers)
        try:
            with urllib.request.urlopen(req, context=self.ctx, timeout=HTTP_TIMEOUT) as resp:
                return json.load(resp)
        except urllib.error.HTTPError as exc:
            if exc.code == 404:
                return None
            raise RuntimeError(f"GET {path}: HTTP {exc.code}") from None


def collect(api):
    """Everything the checks read, as one dict. Raises if a read fails."""
    snap = {"guard": {}, "policies": {}}
    for name in GUARD_NAMES:
        snap["guard"][(VAP, name)] = api.get(f"{ADM}/validatingadmissionpolicies/{name}")
        snap["guard"][(VAPB, name)] = api.get(f"{ADM}/validatingadmissionpolicybindings/{name}")
    snap["argocd_cm"] = api.get(f"/api/v1/namespaces/{ARGO_NS}/configmaps/argocd-cm")
    snap["cmd_params"] = api.get(f"/api/v1/namespaces/{ARGO_NS}/configmaps/argocd-cmd-params-cm")
    app = api.get(f"/apis/argoproj.io/v1alpha1/namespaces/{ARGO_NS}/applications/{GUARD_APP}")
    snap["app"] = app
    project = ((app or {}).get("spec") or {}).get("project")
    snap["project"] = api.get(f"/apis/argoproj.io/v1alpha1/namespaces/{ARGO_NS}/appprojects/{project}") \
        if project else None
    for ns in COVERED_NAMESPACES:
        nps = api.get(f"/apis/networking.k8s.io/v1/namespaces/{ns}/networkpolicies")
        cnps = api.get(f"/apis/cilium.io/v2/namespaces/{ns}/ciliumnetworkpolicies")
        snap["policies"][ns] = {
            "NetworkPolicy": None if nps is None else [i["metadata"]["name"] for i in nps.get("items") or []],
            "CiliumNetworkPolicy": None if cnps is None else [i["metadata"]["name"] for i in cnps.get("items") or []],
        }
    return snap


def parse_time(raw):
    if not isinstance(raw, str):
        return None
    try:
        return datetime.fromisoformat(raw.replace("Z", "+00:00"))
    except ValueError:
        return None


def check_b9_live(snap, checker, now, committed):
    """(fails, drifted guard objects). Fails are human-readable lines.
    `committed` is load_committed_guard(): each live object's spec is compared
    field by field with it (spec_drift), so content drift is detected here,
    not only through Argo CD's own Synced status."""
    fails, drifted = [], set()

    def bad(kind, name, msg):
        drifted.add(f"{kind}/{name}")
        fails.append(f"B9: {kind} {name}: {msg}")

    present = []
    for (kind, name), obj in snap["guard"].items():
        if obj is None:
            bad(kind, name, "missing")
            continue
        present.append(obj)
        spec = obj.get("spec") or {}
        want = committed.get((kind, name))
        if want is None:
            bad(kind, name, "is not in the committed guard file")
        else:
            diff = spec_drift(kind, want.get("spec") or {}, spec)
            for k, v in ((want.get("metadata") or {}).get("labels") or {}).items():
                if ((obj.get("metadata") or {}).get("labels") or {}).get(k) != v:
                    diff.append(f"metadata.labels.{k} differs from Git")
            if diff:
                more = f" (+{len(diff) - 5} more)" if len(diff) > 5 else ""
                bad(kind, name, "differs from Git: " + "; ".join(diff[:5]) + more)
        if kind == VAP:
            if spec.get("failurePolicy") != "Fail":
                bad(kind, name, f"failurePolicy is {spec.get('failurePolicy')!r}, not 'Fail'")
            if not spec.get("validations"):
                bad(kind, name, "has no validations")
            warnings = ((obj.get("status") or {}).get("typeChecking") or {}).get("expressionWarnings")
            if warnings:
                bad(kind, name, f"type-checking warnings: {json.dumps(warnings)[:300]}")
        else:
            if spec.get("policyName") != name:
                bad(kind, name, f"binds policy {spec.get('policyName')!r}, not {name!r}")
            if spec.get("validationActions") != ["Deny"]:
                bad(kind, name, f"validationActions is {spec.get('validationActions')!r}, not ['Deny']")
            if name == NAMESPACED_GUARD:
                covered = set()
                for expr in ((spec.get("matchResources") or {}).get("namespaceSelector") or {}) \
                        .get("matchExpressions") or []:
                    if expr.get("key") == "kubernetes.io/metadata.name" and expr.get("operator") == "In":
                        covered |= set(expr.get("values") or [])
                missing = sorted(set(COVERED_NAMESPACES) - covered)
                if missing:
                    bad(kind, name, f"no longer selects namespaces {missing}")
    if present:  # all missing is already reported above
        for f in checker.check_guard_objects({"kind": "List", "items": present})[0]:
            fails.append(f"B9: {f}")
            kind, name = (f.split(" ", 2) + ["", ""])[:2]  # "<kind> <name>: annotation ..."
            drifted.add(f"{kind}/{name.rstrip(':')}")

    app = snap["app"]
    if app is None:
        fails.append(f"B9: Application {ARGO_NS}/{GUARD_APP} is missing")
    else:
        status = app.get("status") or {}
        sync = (status.get("sync") or {}).get("status")
        if sync != "Synced":
            fails.append(f"B9: Application {GUARD_APP} sync status is {sync!r}, not 'Synced'")
        reconciled = parse_time(status.get("reconciledAt"))
        if reconciled is None:
            fails.append(f"B9: Application {GUARD_APP} has no reconciledAt; its Synced cannot be trusted")
        elif (now - reconciled).total_seconds() > MAX_RECONCILE_AGE_SECONDS:
            fails.append(f"B9: Application {GUARD_APP} last reconciled {status.get('reconciledAt')}, over "
                         f"{MAX_RECONCILE_AGE_SECONDS}s ago; Argo CD is not comparing the guard with Git")
        by_key = {(r.get("kind"), r.get("name")): r.get("status") for r in status.get("resources") or []
                  if r.get("group") == "admissionregistration.k8s.io"}
        for key in snap["guard"]:
            if by_key.get(key) != "Synced":
                bad(key[0], key[1], f"Argo CD reports {by_key.get(key)!r}, not 'Synced' (differs from Git)")

    for ns, kinds in snap["policies"].items():
        for kind, names in kinds.items():
            if names is None:
                fails.append(f"B9: {kind} API not served for namespace {ns}; cannot confirm none exist")
            elif names:
                fails.append(f"B9: {len(names)} {kind}(s) exist in {ns} despite the guard: {sorted(names)}")
    return fails, drifted


def check_b10_live(snap, checker):
    fails = []
    if snap["argocd_cm"] is None:
        return ["B10: ConfigMap argocd/argocd-cm is missing"]
    f1, _, _ = checker.check_argocd_cm(snap["argocd_cm"])
    f2, _, _ = checker.check_cmd_params(snap["cmd_params"])  # None: absent, defaults apply
    fails += f1 + f2
    if snap["app"] is None or snap["project"] is None:
        fails.append("B10-A: guard Application or its AppProject could not be read")
    else:
        _, f3 = checker.check_b10a(snap["argocd_cm"], snap["cmd_params"], snap["app"], snap["project"], live=True)
        fails += f3
    return [f if f.startswith("B10") else f"B10: {f}" for f in fails]


def cluster_identity(api):
    try:
        ns = api.get("/api/v1/namespaces/kube-system")
        return f"kube-system UID {ns['metadata']['uid']} ({API_SERVER})" if ns else "UNKNOWN (kube-system not found)"
    except Exception as exc:  # noqa: BLE001 -- identity is informational; the check already failed or passed
        return f"UNKNOWN ({exc})"


def elapsed_since_last_pass(api, now):
    """The drift began after the last passing run, so this bounds its age."""
    try:
        cj = api.get(f"/apis/batch/v1/namespaces/{SELF_NS}/cronjobs/{SELF_CRONJOB}")
    except Exception as exc:  # noqa: BLE001
        return f"UNKNOWN ({exc})"
    last = parse_time(((cj or {}).get("status") or {}).get("lastSuccessfulTime"))
    if last is None:
        return "UNKNOWN (no passing run recorded)"
    return f"at most {int((now - last).total_seconds())}s (last passing run {last.isoformat()})"


def sync_state(snap):
    app = snap.get("app") if snap else None
    if not app:
        return "UNKNOWN (Application not read)"
    st = app.get("status") or {}
    per = {f"{r.get('kind')}/{r.get('name')}": r.get("status") for r in st.get("resources") or []
           if str(r.get("name", "")).startswith("veridex-o10-")}
    return (f"{GUARD_APP}: sync {(st.get('sync') or {}).get('status')} at "
            f"{str((st.get('sync') or {}).get('revision'))[:12]}, health {(st.get('health') or {}).get('status')}, "
            f"reconciledAt {st.get('reconciledAt')}; guard objects {json.dumps(per, sort_keys=True)}")


def build_alert(fails, drifted, identity, elapsed, sync, now, firing):
    ends = now.timestamp() + (ALERT_HOLD_SECONDS if firing else 0)
    alert = {"labels": dict(ALERT_LABELS),
             "endsAt": datetime.fromtimestamp(ends, timezone.utc).isoformat().replace("+00:00", "Z")}
    if firing:
        cut = lambda s: s if len(s) <= ANNOTATION_LIMIT else s[:ANNOTATION_LIMIT] + " ...(truncated)"
        alert["annotations"] = {
            "summary": "O10 network-policy guard drift, or the drift check could not complete",
            "guard_object": ", ".join(sorted(drifted)) or "none identified (see detected_difference)",
            "detected_difference": cut("\n".join(fails)),
            "cluster_identity": identity,
            "detection_timestamp": now.isoformat().replace("+00:00", "Z"),
            "elapsed_time": elapsed,
            "argocd_ownership_sync_state": cut(sync),
            "runbook_reference": RUNBOOK,
        }
    return alert


def post_alert(alert):
    body = json.dumps([alert]).encode("utf-8")
    req = urllib.request.Request(ALERTMANAGER + "/api/v2/alerts", data=body, method="POST",
                                 headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=HTTP_TIMEOUT) as resp:
        if resp.status != 200:
            raise RuntimeError(f"Alertmanager returned HTTP {resp.status}")


def evaluate(api, checker, now, committed=None):
    """(fails, drifted, snap). A read failure is itself a FAIL: an unknown
    guard state must page, not pass."""
    try:
        if committed is None:
            committed = load_committed_guard()
        if set(committed) != {(k, n) for n in GUARD_NAMES for k in (VAP, VAPB)}:
            raise ValueError(f"committed guard file holds {sorted(committed)}, not the six guard objects")
        snap = collect(api)
    except Exception as exc:  # noqa: BLE001
        return [f"check could not complete: {exc}"], set(), None
    b9, drifted = check_b9_live(snap, checker, now, committed)
    try:
        b10 = check_b10_live(snap, checker)
    except Exception as exc:  # noqa: BLE001
        b10 = [f"B10: evaluation error: {exc!r}"]
    return b9 + b10, drifted, snap


def log(**record):
    print(json.dumps({"ts": datetime.now(timezone.utc).isoformat(), "check": SELF_CRONJOB, **record},
                     sort_keys=True), flush=True)


def main(argv=None):
    argv = sys.argv[1:] if argv is None else argv
    dry_run = "--dry-run" in argv  # print the alert instead of posting it
    now = datetime.now(timezone.utc)
    api = Api()
    checker = load_checker()
    fails, drifted, snap = evaluate(api, checker, now)
    firing = bool(fails)
    if firing:
        alert = build_alert(fails, drifted, cluster_identity(api), elapsed_since_last_pass(api, now),
                            sync_state(snap), now, True)
    else:
        alert = build_alert([], set(), "", "", "", now, False)
    log(result="FAIL" if firing else "PASS", fails=fails, guard_objects=sorted(drifted))
    if dry_run:
        print(json.dumps(alert, indent=2, sort_keys=True))
        return 1 if firing else 0
    try:
        post_alert(alert)
    except Exception as exc:  # noqa: BLE001
        log(result="ALERT_POST_FAILED", error=str(exc))
        # A PASS whose resolve did not reach Alertmanager is still a PASS: the
        # stale alert clears at its endsAt.
        return 2 if firing else 0
    log(alert="posted" if firing else "resolved")
    return 1 if firing else 0


if __name__ == "__main__":
    sys.exit(main())
