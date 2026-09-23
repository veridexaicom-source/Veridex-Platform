#!/usr/bin/env python3
"""Behavioural test of the workload RBAC guard against a real API server.

    python scripts/test-rbac-guard-admission.py            # run, print a results table
    python scripts/test-rbac-guard-admission.py --keep     # leave the k3s container up

Starts a throwaway k3s (the cluster's pinned version, by digest) in Docker,
creates the Wave 6 and one classified namespace from the repository's own
manifests plus one unclassified namespace, and then:

  1. Replay: applies kubernetes/cluster/policies/rbac-guard.yaml as deployed
     at REPLAY_REF and confirms it denies an empty Role applied through
     `kubectl auth reconcile`. That is the 2026-09-22 post-deploy incident:
     Argo CD reconciles Roles with auth reconcile, which sends `rules: null`,
     and `object.rules.all(...)` on null is an evaluation error that
     failurePolicy Fail turns into a denial. If the replay does not
     reproduce, the test fails: it would no longer prove anything.
  2. Applies the policy exactly as committed, twice. The second apply must
     change nothing (generation unchanged) and the API server must report
     no type-check warnings.
  3. Attempts every case below. Exit 0 only if every case gets the expected
     verdict. A DENY counts only if it names the expected admission policy.

Proof class: isolated. It exercises the real ValidatingAdmissionPolicy
implementation of the pinned Kubernetes version, not the production cluster.

Needs Docker able to run a privileged container, and git history containing
REPLAY_REF (CI checks out with fetch-depth 0).
"""

from __future__ import annotations

import argparse
import json
import pathlib
import subprocess
import sys
import time

import yaml

K3S_IMAGE = "rancher/k3s:v1.36.4-k3s1@sha256:edad48e12bf81c3a09ac1c05c0c0ffaaa22145980b989d6fae84543a76b83657"
CONTAINER = "veridex-rbac-guard-test"
REPO = pathlib.Path(__file__).resolve().parents[1]
POLICY_REL = "kubernetes/cluster/policies/rbac-guard.yaml"
POLICY = REPO / POLICY_REL
# The revision deployed on 2026-09-22 whose policy denied the empty Roles.
REPLAY_REF = "60211296e5bc61569ec05431a5a8daab1649b9fa"
WAVE6 = ["cnpg-system", "veridex-database", "veridex-messaging", "veridex-derived"]
NS = "veridex-database"
UNCLASSIFIED = "zz-unclassified"
ROLE_POLICY = "veridex-deny-wildcard-roles"
BINDING_POLICY = "veridex-deny-privileged-rolebindings"


def sh(args, stdin=None, check=False):
    r = subprocess.run(args, input=stdin, capture_output=True, text=True)
    if check and r.returncode != 0:
        sys.exit(f"command failed: {' '.join(args)}\n{r.stdout}\n{r.stderr}")
    return r


def kubectl(*args, stdin=None):
    return sh(["docker", "exec", "-i", CONTAINER, "kubectl", *args], stdin=stdin)


def dump(*docs):
    return yaml.safe_dump_all(list(docs), sort_keys=False)


def role(name, rules, ns=NS):
    d = {"apiVersion": "rbac.authorization.k8s.io/v1", "kind": "Role", "metadata": {"name": name, "namespace": ns}}
    if rules is not None:
        d["rules"] = rules
    return d


def binding(name, role_ref, subjects, ns=NS):
    d = {"apiVersion": "rbac.authorization.k8s.io/v1", "kind": "RoleBinding",
         "metadata": {"name": name, "namespace": ns}, "roleRef": {"apiGroup": "rbac.authorization.k8s.io", **role_ref}}
    if subjects is not None:
        d["subjects"] = subjects
    return d


def rule(verbs=("get",), groups=("",), resources=("pods",), names=None):
    r = {"apiGroups": list(groups), "resources": list(resources), "verbs": list(verbs)}
    if names is not None:
        r["resourceNames"] = list(names)
    return r


SA_HERE = [{"kind": "ServiceAccount", "name": "main", "namespace": NS}]


def start():
    sh(["docker", "rm", "-f", CONTAINER])
    sh(["docker", "run", "-d", "--privileged", "--name", CONTAINER, K3S_IMAGE, "server",
        "--disable=traefik,servicelb,metrics-server,local-storage,coredns",
        "--disable-network-policy", "--disable-helm-controller"], check=True)
    for _ in range(120):
        if kubectl("get", "--raw", "/readyz").stdout.strip() == "ok":
            return
        time.sleep(2)
    sys.exit("k3s API server never became ready")


def retry(fn, what, attempts=5):
    """Transient API-server errors right after start are retried; admission
    verdicts are never retried (they are asserted by the cases)."""
    for i in range(attempts):
        r = fn()
        if r.returncode == 0:
            return r
        time.sleep(2 * (i + 1))
    sys.exit(f"{what} failed: {r.stderr}")


def namespaces():
    for ns in WAVE6:
        body = (REPO / f"kubernetes/cluster/namespaces/active/{ns}.yaml").read_text(encoding="utf-8")
        retry(lambda: kubectl("apply", "-f", "-", stdin=body), f"namespace {ns}")
    retry(lambda: kubectl("create", "namespace", UNCLASSIFIED), "unclassified namespace")


def wave6_rbac():
    """The repository's own wave6-safeguards Roles and RoleBindings."""
    roles, bindings = [], []
    for ns in WAVE6:
        for d in yaml.safe_load_all((REPO / f"kubernetes/cluster/wave6-safeguards/{ns}.yaml").read_text(encoding="utf-8")):
            if isinstance(d, dict) and d.get("kind") == "Role":
                roles.append(d)
            elif isinstance(d, dict) and d.get("kind") == "RoleBinding":
                bindings.append(d)
    if len(roles) != len(WAVE6) or len(bindings) != len(WAVE6):
        sys.exit(f"expected one Role and one RoleBinding per Wave 6 namespace, found {len(roles)} and {len(bindings)}")
    return roles, bindings


def wait_policies(names, budget=180):
    """Wait until the policies are reconciled AND actually enforcing.

    Two waits, because they answer different questions. `observedGeneration
    == generation` says the type checker has looked at this revision, which
    is what the no-warning assertion reads. It does not say the admission
    plugin is applying the policy yet.

    The old code waited 60s for the first and then slept 3s for the second.
    Both were guesses, and on a loaded CI runner the first ran out: the job
    failed with "admission policies never reported type checking" on an
    unrelated pull request (2026-09-22). The budget is now larger, and the
    second wait probes the real thing -- a wildcard Role must be refused --
    so the suite starts when the guard is live rather than when a sleep
    expires. The probe is a server-side dry run and stores nothing; every
    version of this policy refuses wildcards, so it works for the replayed
    policy too.
    """
    deadline = time.monotonic() + budget
    pending = list(names)
    while pending and time.monotonic() < deadline:
        for n in list(pending):
            d = json.loads(kubectl("get", "validatingadmissionpolicy", n, "-o", "json").stdout or "{}")
            gen = (d.get("metadata") or {}).get("generation")
            if gen is not None and (d.get("status") or {}).get("observedGeneration") == gen:
                pending.remove(n)
        if pending:
            time.sleep(2)
    if pending:
        sys.exit(f"admission policies never reported type checking within {budget}s: {pending}")

    probe = dump(role("zz-wait-probe", [rule(verbs=["*"])]))
    while time.monotonic() < deadline:
        r = kubectl("create", "-f", "-", "--dry-run=server", stdin=probe)
        if r.returncode != 0 and f"ValidatingAdmissionPolicy '{ROLE_POLICY}'" in r.stderr:
            return
        time.sleep(2)
    sys.exit(f"{ROLE_POLICY} was applied but did not refuse a wildcard Role within {budget}s")


def apply_policy(text):
    retry(lambda: kubectl("apply", "--server-side", "--force-conflicts", "-f", "-", stdin=text), "policy apply")
    wait_policies([ROLE_POLICY, BINDING_POLICY])


def attempt(args, docs):
    return kubectl(*args, stdin=dump(*docs))


RECONCILE = ["auth", "reconcile", "-f", "-"]
APPLY = ["apply", "-f", "-"]
SSA = ["apply", "--server-side", "-f", "-"]
CREATE = ["create", "-f", "-"]


class Results:
    def __init__(self):
        self.rows, self.failed = [], 0

    def case(self, cid, title, expect, r, policy=None):
        got = "ALLOW" if r.returncode == 0 else "DENY"
        ok = got == expect
        if ok and expect == "DENY" and policy and f"ValidatingAdmissionPolicy '{policy}'" not in r.stderr:
            ok = False  # denied, but not by the policy under test
        self.failed += 0 if ok else 1
        detail = "" if ok else (r.stderr.strip().splitlines() or [""])[0][:200]
        self.rows.append((cid, title, expect, got, "ok" if ok else "UNEXPECTED", detail))


def replay(res):
    old = sh(["git", "-C", str(REPO), "show", f"{REPLAY_REF}:{POLICY_REL}"])
    if old.returncode != 0:
        sys.exit(f"cannot read {POLICY_REL} at {REPLAY_REF} (fetch full history): {old.stderr.strip()}")
    apply_policy(old.stdout)
    r = attempt(RECONCILE, [role("replay-empty", [])])
    res.case("P01", f"replay {REPLAY_REF[:8]}: empty Role via auth reconcile (the incident)", "DENY", r, ROLE_POLICY)
    if r.returncode != 0 and "resulted in error" not in r.stderr:
        res.failed += 1
        res.rows.append(("P01b", "replay denial is the evaluation error, not a wildcard verdict", "error", "other",
                         "UNEXPECTED", r.stderr.strip()[:200]))
    # The RoleBinding policy's `!has(object.subjects) || ...` is NOT affected:
    # auth reconcile does not send a null subjects list. Asserted so that a
    # change in that behaviour is noticed.
    r = attempt(RECONCILE, [binding("replay-no-subjects", {"kind": "Role", "name": "x"}, [])])
    res.case("P02", f"replay {REPLAY_REF[:8]}: RoleBinding without subjects via auth reconcile (unaffected)", "ALLOW", r)
    kubectl("delete", "role,rolebinding", "--all", "-n", NS)


def committed_policy(res):
    text = POLICY.read_text(encoding="utf-8")
    apply_policy(text)
    before = {n: json.loads(kubectl("get", "validatingadmissionpolicy", n, "-o", "json").stdout)
              for n in (ROLE_POLICY, BINDING_POLICY)}
    again = kubectl("apply", "--server-side", "--force-conflicts", "-f", "-", stdin=text)
    after = {n: json.loads(kubectl("get", "validatingadmissionpolicy", n, "-o", "json").stdout)
             for n in (ROLE_POLICY, BINDING_POLICY)}
    for n in (ROLE_POLICY, BINDING_POLICY):
        same = again.returncode == 0 and before[n]["metadata"]["generation"] == after[n]["metadata"]["generation"]
        res.rows.append(("I-" + n[-5:], f"{n}: second apply is a no-op (generation unchanged)", "same",
                         "same" if same else "changed", "ok" if same else "UNEXPECTED", ""))
        res.failed += 0 if same else 1
        warnings = ((after[n].get("status") or {}).get("typeChecking") or {}).get("expressionWarnings") or []
        res.rows.append(("T-" + n[-5:], f"{n}: no type-check warnings", "none",
                         "none" if not warnings else "warnings", "ok" if not warnings else "UNEXPECTED",
                         str(warnings)[:200]))
        res.failed += 1 if warnings else 0


def cases(res):
    c = res.case
    # Empty Roles: the Gate 34 "grants nothing" baseline, by every client path.
    c("R01", "empty Role via auth reconcile (Argo CD's path)", "ALLOW", attempt(RECONCILE, [role("r01", [])]))
    c("R02", "empty Role via client-side apply", "ALLOW", attempt(APPLY, [role("r02", [])]))
    c("R03", "empty Role via server-side apply", "ALLOW", attempt(SSA, [role("r03", [])]))
    c("R04", "Role with no rules key via create", "ALLOW", attempt(CREATE, [role("r04", None)]))
    c("R05", "auth reconcile of an unchanged empty Role again (no-op)", "ALLOW", attempt(RECONCILE, [role("r01", [])]))
    roles, bindings = wave6_rbac()
    c("R06", "the repository's four wave6 workload-baseline Roles via auth reconcile", "ALLOW", attempt(RECONCILE, roles))
    c("R07", "Role with a specific rule via auth reconcile", "ALLOW", attempt(RECONCILE, [role("r07", [rule()])]))
    # Wildcards are still denied, by every client path and every field.
    c("R08", "wildcard verb via auth reconcile", "DENY", attempt(RECONCILE, [role("r08", [rule(verbs=["*"])])]), ROLE_POLICY)
    c("R09", "wildcard apiGroup via client-side apply", "DENY", attempt(APPLY, [role("r09", [rule(groups=["*"])])]), ROLE_POLICY)
    c("R10", "wildcard resource via server-side apply", "DENY", attempt(SSA, [role("r10", [rule(resources=["*"])])]), ROLE_POLICY)
    c("R11", "wildcard resourceName via create", "DENY", attempt(CREATE, [role("r11", [rule(names=["*"])])]), ROLE_POLICY)
    c("R12", "wildcard only in the second rule", "DENY", attempt(APPLY, [role("r12", [rule(), rule(verbs=["*"])])]), ROLE_POLICY)
    c("R13", "UPDATE an empty Role to a wildcard", "DENY", attempt(APPLY, [role("r02", [rule(verbs=["*"])])]), ROLE_POLICY)
    c("R14", "UPDATE an empty Role to a wildcard via auth reconcile", "DENY",
      attempt(RECONCILE, [role("r01", [rule(verbs=["*"])])]), ROLE_POLICY)
    c("R15", "wildcard Role in an unclassified namespace (out of scope)", "ALLOW",
      attempt(APPLY, [role("r15", [rule(verbs=["*"])], ns=UNCLASSIFIED)]))
    # RoleBindings.
    c("B01", "RoleBinding without subjects via auth reconcile", "ALLOW",
      attempt(RECONCILE, [binding("b01", {"kind": "Role", "name": "r01"}, [])]))
    c("B02", "RoleBinding with no subjects key via create", "ALLOW",
      attempt(CREATE, [binding("b02", {"kind": "Role", "name": "r01"}, None)]))
    c("B03", "the repository's four wave6 RoleBindings via auth reconcile", "ALLOW", attempt(RECONCILE, bindings))
    c("B04", "RoleBinding to ClusterRole view", "ALLOW",
      attempt(APPLY, [binding("b04", {"kind": "ClusterRole", "name": "view"}, SA_HERE)]))
    c("B05", "RoleBinding to ClusterRole cluster-admin", "DENY",
      attempt(APPLY, [binding("b05", {"kind": "ClusterRole", "name": "cluster-admin"}, SA_HERE)]), BINDING_POLICY)
    # No auth-reconcile variant of B05: kubectl v1.36.4's auth reconcile panics
    # client-side (nil pointer) on a ClusterRole roleRef before any request.
    c("B07", "cross-namespace ServiceAccount subject", "DENY",
      attempt(APPLY, [binding("b07", {"kind": "Role", "name": "r01"},
                              [{"kind": "ServiceAccount", "name": "x", "namespace": "kube-system"}])]), BINDING_POLICY)
    c("B08", "cross-namespace subject after an empty-subject binding exists (UPDATE)", "DENY",
      attempt(APPLY, [binding("b02", {"kind": "Role", "name": "r01"},
                              [{"kind": "ServiceAccount", "name": "x", "namespace": "kube-system"}])]), BINDING_POLICY)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--keep", action="store_true")
    args = ap.parse_args()
    res = Results()
    start()
    try:
        namespaces()
        replay(res)
        committed_policy(res)
        cases(res)
    finally:
        if not args.keep:
            sh(["docker", "rm", "-f", CONTAINER])
    width = max(len(r[1]) for r in res.rows)
    for cid, title, expect, got, verdict, detail in res.rows:
        print(f"{cid:8} {title:{width}}  expect {expect:5} got {got:8} {verdict}" + (f"  {detail}" if detail else ""))
    total = len(res.rows)
    print(f"{total - res.failed}/{total} cases as expected")
    return 1 if res.failed else 0


if __name__ == "__main__":
    sys.exit(main())
