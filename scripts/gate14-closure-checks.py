#!/usr/bin/env python3
"""Gate 14 live closure check G14-B9 (admission guard is live and unchanged).

Every other read-only Gate 14 check has an already Tier-2-reviewed
implementation and this script does not duplicate them:
  E1, E2, E3, E4, S1-S4  -> scripts/gate14-es-checks.py
  B1, B2, B8, B10        -> scripts/gate14-b-checks.py
  B3, B4, B5, B6, B7     -> tools/gate14-data-harness
  C1-C5, E5              -> tools/gate14-data-harness, tools/gate14-c5-harness

A first version of this file duplicated all of those with weaker logic
(reintroducing bugs a genuine Tier 2 review had already fixed elsewhere,
e.g. an `endpointSelector: {}` blind spot in a from-scratch B2, and a
one-object-per-server NATS stream read in a from-scratch B7). Found by a
second, genuinely independent review, 2026-09-28; the duplicates are
removed rather than patched, since the already-reviewed originals are
strictly stronger. Only B9 has no existing implementation anywhere in the
repo, so it stays here, rewritten per that same review's findings:
  - the comparison was one-way (committed subset of live), so any field
    added live that the committed file does not mention -- a
    matchCondition, a non-empty objectSelector, a widened namespaceSelector
    -- was invisible. Now a full two-way structural diff, after filling in
    only the two specific, documented API defaults the spec names.
  - the read-only checks never verified the cluster identity themselves,
    relying on the wrapper's one check against the default kubeconfig,
    which does not prove the break-glass kubeconfig used for the dry-run
    points at the same cluster. Both paths now check it themselves.

Usage: python scripts/gate14-closure-checks.py B9
"""
import json
import os
import re
import subprocess
import sys
import tempfile

LEDGER_UID = "d7d8a462-c503-49ed-a1e0-899f372f9465"
NAMESPACES = ["cnpg-system", "veridex-database", "veridex-messaging", "veridex-derived"]
FAILED = []


def check(name, ok):
    print(f"assert {name}: {'ok' if ok else 'FAIL'}")
    if not ok:
        FAILED.append(name)


def kubectl(*args, kubeconfig=None):
    cmd = ["kubectl"]
    if kubeconfig:
        cmd += ["--kubeconfig", kubeconfig]
    cmd += list(args)
    return subprocess.run(cmd, check=True, capture_output=True, text=True).stdout


def kget(*args, kubeconfig=None):
    return json.loads(kubectl(*args, "-o", "json", kubeconfig=kubeconfig))


def verify_identity(kubeconfig, label):
    uid = kget("get", "namespace", "kube-system", kubeconfig=kubeconfig)["metadata"]["uid"]
    print(f"{label}: kube-system namespace UID = {uid}")
    if uid != LEDGER_UID:
        raise SystemExit(f"wrong cluster via {label}: {uid} != ledger UID {LEDGER_UID}")


def _effective_equal(committed, live, path=""):
    """Full two-way structural equality: every key committed sets must be
    equal live, AND every key live carries must be accounted for by
    committed (after the caller has already filled in the specific,
    documented API defaults into `committed`) -- so a field ADDED live
    that committed says nothing about is caught, not silently ignored."""
    if isinstance(committed, dict) or isinstance(live, dict):
        if not isinstance(committed, dict) or not isinstance(live, dict):
            return False, [f"{path}: type differs, committed={type(committed).__name__} live={type(live).__name__}"]
        problems = []
        for k in sorted(set(committed) | set(live)):
            ok, sub = _effective_equal(committed.get(k), live.get(k), f"{path}.{k}")
            if not ok:
                problems.extend(sub)
        return not problems, problems
    if isinstance(committed, list) or isinstance(live, list):
        if not isinstance(committed, list) or not isinstance(live, list) or len(committed) != len(live):
            return False, [f"{path}: list differs, committed={committed!r} live={live!r}"]
        problems = []
        for i, (c, l) in enumerate(zip(committed, live)):
            ok, sub = _effective_equal(c, l, f"{path}[{i}]")
            if not ok:
                problems.extend(sub)
        return not problems, problems
    if committed != live:
        return False, [f"{path}: committed={committed!r} live={live!r}"]
    return True, []


def _fill_vap_defaults(spec):
    """The specific fields a ValidatingAdmissionPolicy's matchConstraints
    gets server-defaulted, not drift, when the committed manifest leaves
    them unset -- VERIFIED live (2026-09-28) against both
    veridex-o10-deny-namespaced-network-policy (no namespaceSelector or
    objectSelector committed) and veridex-o10-host-only-clusterwide-policy
    (a real committed namespaceSelector, left untouched by this function
    since it is present, not absent):
      - resourceRules[].scope            -> "*"
      - matchConstraints.matchPolicy     -> "Equivalent"
      - matchConstraints.namespaceSelector / .objectSelector, when the
        committed manifest sets neither -> "{}" (an empty LabelSelector
        matches everything, the same meaning as "unset"; the API always
        returns "{}", never a null, for an absent selector here)
    An earlier version of this function checked matchPolicy at the
    top-level spec instead of spec.matchConstraints.matchPolicy, where the
    real field lives, so it could never have caught a drift on this exact
    field; found by re-attacking the fix live, 2026-09-28. Every other
    field, including matchConditions and any selector the committed file
    DOES set, is compared as-is: absent in both is equal, present in only
    one is a difference `_effective_equal` will catch."""
    spec = json.loads(json.dumps(spec))
    mc = spec.setdefault("matchConstraints", {})
    mc.setdefault("matchPolicy", "Equivalent")
    for sel in ("namespaceSelector", "objectSelector"):
        mc.setdefault(sel, {})
    for rule in mc.get("resourceRules", []):
        rule.setdefault("scope", "*")
    return spec


def _fill_binding_defaults(spec):
    """A ValidatingAdmissionPolicyBinding's matchResources.matchPolicy
    defaults to "Equivalent", and its objectSelector to "{}", when the
    committed file sets neither. VERIFIED live against
    veridex-o10-deny-namespaced-network-policy's binding, which commits a
    real namespaceSelector (left untouched here, present not absent) but
    no objectSelector."""
    spec = json.loads(json.dumps(spec))
    if "matchResources" in spec:
        spec["matchResources"].setdefault("matchPolicy", "Equivalent")
        spec["matchResources"].setdefault("objectSelector", {})
    return spec


def b9():
    import yaml

    verify_identity(None, "default kubeconfig")

    with open("kubernetes/cluster/policies/o10-network-policy-deferral.yaml", encoding="utf-8") as f:
        committed_docs = [d for d in yaml.safe_load_all(f) if d]
    live = kget("get", "validatingadmissionpolicies,validatingadmissionpolicybindings")
    live_by_key = {(i["kind"], i["metadata"]["name"]): i for i in live["items"]}

    o10_names = {"veridex-o10-deny-admin-network-policy", "veridex-o10-deny-namespaced-network-policy",
                 "veridex-o10-host-only-clusterwide-policy"}
    o10_docs = [d for d in committed_docs if d["metadata"]["name"] in o10_names]
    check("exactly 3 O10 policies and 3 bindings committed (6 objects)", len(o10_docs) == 6)

    all_equal = True
    all_typecheck_clean = True
    all_no_suppression = True
    suppression_annotation_prefixes = ("argocd.argoproj.io/compare-options", "argocd.argoproj.io/sync-options")
    for doc in o10_docs:
        key = (doc["kind"], doc["metadata"]["name"])
        live_obj = live_by_key.get(key)
        print(f"== {key}")
        if live_obj is None:
            print("  MISSING LIVE")
            all_equal = False
            continue

        committed_spec = doc.get("spec", {})
        live_spec = live_obj.get("spec", {})
        if doc["kind"] == "ValidatingAdmissionPolicy":
            committed_spec = _fill_vap_defaults(committed_spec)
        else:
            committed_spec = _fill_binding_defaults(committed_spec)
        ok, problems = _effective_equal(committed_spec, live_spec, f"{key}.spec")
        print(f"  spec equal (two-way, only the two named API defaults filled in): {ok}"
              + ("" if ok else f" -- {problems}"))
        all_equal = all_equal and ok

        anns = live_obj["metadata"].get("annotations") or {}
        suppress = [a for a in anns if a.startswith(suppression_annotation_prefixes) or a.startswith("argocd.argoproj.io/ignore-")
                    or a.startswith("argocd.argoproj.io/refresh") or "hook" in a]
        print(f"  annotations: {list(anns.keys())}; suppression-looking: {suppress}")
        all_no_suppression = all_no_suppression and not suppress

        if doc["kind"] == "ValidatingAdmissionPolicy":
            warnings = live_obj.get("status", {}).get("typeChecking", {}).get("expressionWarnings", [])
            print(f"  typeChecking.expressionWarnings: {warnings}")
            all_typecheck_clean = all_typecheck_clean and warnings == []

    check("every committed field is equal live, two-way (only the two named API defaults excluded)", all_equal)
    check("no ValidatingAdmissionPolicy reports an expression warning", all_typecheck_clean)
    check("no Argo CD suppression annotation on any guard object", all_no_suppression)

    app = kget("-n", "argocd", "get", "application", "cluster-policies")
    sync = app["status"]["sync"]["status"]
    automated = app["spec"].get("syncPolicy", {}).get("automated", {})
    print(f"cluster-policies Application: sync={sync} automated={automated}")
    check("the Application rendering the guard reports Synced with automated selfHeal:true",
          sync == "Synced" and automated.get("selfHeal") is True)

    # Server-side dry run: writes nothing (the API server validates and
    # discards), but needs create permission, which the default read-only
    # identity does not have -- runs only under the standard break-glass
    # kubeconfig (docs/security/secret-register.yml), whose cluster
    # identity is separately verified here (I7): the default kubeconfig's
    # own UID check above does not prove this one points at the same
    # cluster. No environment-variable override: an unregistered env var
    # here would itself fail scripts/lint-secret-register.py, and nothing
    # asked for this path to be overridable.
    bg = os.path.expanduser("~/.kube/veridex-netcup-breakglass.yaml")
    if not os.path.exists(bg):
        raise SystemExit(f"break-glass kubeconfig not found: {bg}")
    verify_identity(bg, "break-glass kubeconfig")

    all_denied = True
    for ns in NAMESPACES:
        manifest = (
            "apiVersion: networking.k8s.io/v1\nkind: NetworkPolicy\n"
            f"metadata:\n  name: g14-b9-dryrun-test\n  namespace: {ns}\n"
            "spec:\n  podSelector: {}\n  policyTypes: [Ingress]\n"
        )
        with tempfile.NamedTemporaryFile("w", delete=False, suffix=".yaml") as f:
            f.write(manifest)
            path = f.name
        try:
            r = subprocess.run(["kubectl", "--kubeconfig", bg, "create", "--dry-run=server", "-f", path],
                               capture_output=True, text=True)
            denied = (r.returncode != 0 and "veridex-o10-deny-namespaced-network-policy" in r.stderr
                      and "Forbidden" in r.stderr)
            print(f"dry-run NetworkPolicy create in {ns}: exit={r.returncode} denied_by_guard={denied}")
            if not denied:
                print(f"  stdout={r.stdout!r} stderr={r.stderr!r}")
            all_denied = all_denied and denied
        finally:
            os.unlink(path)
    check("a server-side dry-run NetworkPolicy create is denied by the guard in all four namespaces",
          all_denied)


if __name__ == "__main__":
    if len(sys.argv) != 2 or sys.argv[1].upper() != "B9":
        sys.exit("usage: gate14-closure-checks.py B9")
    b9()
    print(f"checks failed: {len(FAILED)}")
    sys.exit(1 if FAILED else 0)
