#!/usr/bin/env python3
"""Acceptance check G14-B10: Argo CD cannot suppress O10 guard drift or its reconciliation.

    kubectl --context veridex-netcup -n argocd get configmap argocd-cm -o json > cm.json
    python scripts/check-o10-argocd-config.py --argocd-cm cm.json
    # after deployment, also the live guard objects:
    kubectl --context veridex-netcup get validatingadmissionpolicies,validatingadmissionpolicybindings -o json > guard.json
    python scripts/check-o10-argocd-config.py --argocd-cm cm.json --guard-objects guard.json

Read-only: it evaluates captured JSON and never contacts a cluster. The rules
are the "B10 rules for argocd-cm" in docs/security/o10-network-policy-deferral.md;
this script is their executable form. Anything it cannot evaluate with
certainty -- unparsable YAML, an unknown option, a computed JQ expression --
is a FAIL, not a pass.

Two families of Argo CD setting can hide a change to the guard:

  diff suppression       resource.customizations.ignoreDifferences.*,
                         resource.exclusions, resource.inclusions,
                         resource.compareoptions, and the legacy combined
                         resource.customizations key
  reconciliation-trigger resource.customizations.ignoreResourceUpdates.*
  suppression            (kind-specific and .all), and the per-object
                         argocd.argoproj.io/ignore-resource-updates annotation

Exit 0 only if every rule passes.
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path

import yaml

GROUP = "admissionregistration.k8s.io"
KINDS = ("ValidatingAdmissionPolicy", "ValidatingAdmissionPolicyBinding")
GUARD_PREFIX = "veridex-o10-"

# ignoreResourceUpdates may cover the guard kinds only for these fields.
ALLOWED_POINTERS = ("/status", "/metadata/resourceVersion", "/metadata/generation", "/metadata/managedFields")
ALLOWED_JQ = re.compile(
    r"^\.(status|metadata\.resourceVersion|metadata\.generation|metadata\.managedFields)"
    r"(\.[A-Za-z_][A-Za-z0-9_]*)*$"
)
IRU_FIELDS = {"jsonPointers", "jqPathExpressions"}
# compareoptions keys whose effect is limited to status or to ClusterRoles.
ALLOWED_COMPAREOPTIONS = {"ignoreResourceStatusField", "ignoreAggregatedRoles"}

IRU = "resource.customizations.ignoreResourceUpdates."
IDF = "resource.customizations.ignoreDifferences."


def key_covers_guard(suffix: str) -> bool:
    """A resource.customizations.<x>.<suffix> key covers the guard kinds when it
    is `all` or names group_kind for one of them. Argo CD keys are
    `<group>_<kind>`; a wildcard in either part is treated as covering."""
    if suffix == "all":
        return True
    group, _, kind = suffix.rpartition("_")
    group_ok = group in (GROUP, "*") or "*" in group
    kind_ok = kind in KINDS or kind == "*" or "*" in kind
    return group_ok and kind_ok


def selector_covers(entry: dict) -> bool:
    groups = entry.get("apiGroups") or []
    kinds = entry.get("kinds") or []
    return (GROUP in groups or "*" in groups) and (any(k in KINDS for k in kinds) or "*" in kinds)


def pointer_allowed(p) -> bool:
    return isinstance(p, str) and any(p == a or p.startswith(a + "/") for a in ALLOWED_POINTERS)


def evaluate_iru(key: str, raw: str, fails: list, allowed: list):
    try:
        rule = yaml.safe_load(raw)
    except yaml.YAMLError as exc:
        fails.append(f"{key}: unparsable YAML ({exc.__class__.__name__}); cannot rule out suppression")
        return
    if not isinstance(rule, dict):
        fails.append(f"{key}: not a mapping; cannot evaluate")
        return
    unknown = set(rule) - IRU_FIELDS
    if unknown:
        fails.append(f"{key}: fields {sorted(unknown)} are not modelled; cannot rule out suppression")
    for p in rule.get("jsonPointers") or []:
        if not pointer_allowed(p):
            fails.append(f"{key}: jsonPointer {p!r} covers the guard kinds and is not limited to a runtime field")
    for e in rule.get("jqPathExpressions") or []:
        if not (isinstance(e, str) and ALLOWED_JQ.match(e.strip())):
            fails.append(f"{key}: jqPathExpression {e!r} covers the guard kinds and is not a plain path to a runtime field")
    if not unknown and all(pointer_allowed(p) for p in rule.get("jsonPointers") or []) and \
            all(isinstance(e, str) and ALLOWED_JQ.match(e.strip()) for e in rule.get("jqPathExpressions") or []):
        allowed.append(f"{key}: covers the guard kinds but only {rule.get('jsonPointers') or []} "
                       f"{rule.get('jqPathExpressions') or []} -- runtime fields; ALLOWED")


def check_argocd_cm(cm: dict):
    fails, allowed, notes = [], [], []
    data = cm.get("data") or {}
    if (cm.get("metadata") or {}).get("name") != "argocd-cm":
        fails.append("input is not the argocd-cm ConfigMap")
    for key, raw in sorted(data.items()):
        if key.startswith(IRU):
            if key_covers_guard(key[len(IRU):]):
                evaluate_iru(key, raw, fails, allowed)
            else:
                notes.append(f"{key}: does not cover the guard kinds")
        elif key.startswith(IDF):
            if key_covers_guard(key[len(IDF):]):
                fails.append(f"{key}: ignoreDifferences covers the guard kinds")
            else:
                notes.append(f"{key}: does not cover the guard kinds")
        elif key == "resource.customizations":
            # Legacy combined form: a YAML map of "<group>/<kind>" -> settings.
            try:
                legacy = yaml.safe_load(raw) or {}
            except yaml.YAMLError:
                fails.append("resource.customizations: unparsable YAML; cannot rule out suppression")
                continue
            if not isinstance(legacy, dict):
                fails.append("resource.customizations: not a mapping; cannot evaluate")
                continue
            for gk, settings in legacy.items():
                g, _, k = str(gk).rpartition("/")
                covers = str(gk) == "all" or ((g in (GROUP, "*") or "*" in g) and (k in KINDS or "*" in k))
                if covers and isinstance(settings, dict) and ({"ignoreDifferences", "ignoreResourceUpdates"} & set(settings)):
                    fails.append(f"resource.customizations[{gk}]: legacy ignore settings cover the guard kinds")
        elif key == "resource.exclusions":
            try:
                entries = yaml.safe_load(raw) or []
            except yaml.YAMLError:
                fails.append("resource.exclusions: unparsable YAML; cannot rule out exclusion of the guard")
                continue
            if not isinstance(entries, list):
                fails.append("resource.exclusions: not a list; cannot evaluate")
                continue
            hit = [e for e in entries if isinstance(e, dict) and selector_covers(e)]
            bad = [e for e in entries if not isinstance(e, dict)]
            if hit:
                fails.append(f"resource.exclusions: excludes the guard kinds: {hit}")
            if bad:
                fails.append("resource.exclusions: non-mapping entry; cannot evaluate")
            if not hit and not bad:
                notes.append(f"resource.exclusions: {len(entries)} entries, none covering {GROUP} guard kinds")
        elif key == "resource.inclusions":
            try:
                entries = yaml.safe_load(raw) or []
            except yaml.YAMLError:
                fails.append("resource.inclusions: unparsable YAML; cannot rule out the guard being left out")
                continue
            if not (isinstance(entries, list) and any(isinstance(e, dict) and selector_covers(e) for e in entries)):
                fails.append("resource.inclusions: present and does not include the guard kinds")
        elif key == "resource.compareoptions":
            try:
                opts = yaml.safe_load(raw) or {}
            except yaml.YAMLError:
                fails.append("resource.compareoptions: unparsable YAML; cannot evaluate")
                continue
            unknown = set(opts) - ALLOWED_COMPAREOPTIONS if isinstance(opts, dict) else {"<not a mapping>"}
            if unknown:
                fails.append(f"resource.compareoptions: options {sorted(unknown)} are not known to be limited "
                             "to status or ClusterRoles; cannot rule out suppression")
    return fails, allowed, notes


def check_guard_objects(listing: dict):
    fails, notes = [], []
    items = listing.get("items") if listing.get("kind", "").endswith("List") else [listing]
    seen = 0
    for obj in items or []:
        name = (obj.get("metadata") or {}).get("name", "")
        if not name.startswith(GUARD_PREFIX):
            continue
        seen += 1
        for a in sorted(((obj.get("metadata") or {}).get("annotations")) or {}):
            if a.startswith("argocd.argoproj.io/"):
                fails.append(f"{obj.get('kind')} {name}: annotation {a} (e.g. ignore-resource-updates) is not allowed on the guard")
    if seen == 0:
        fails.append("no veridex-o10-* guard objects in the input; nothing to check (is the guard deployed?)")
    else:
        notes.append(f"{seen} guard objects checked for argocd.argoproj.io/* annotations")
    return fails, notes


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--argocd-cm", required=True, help="kubectl get configmap argocd-cm -o json output")
    ap.add_argument("--guard-objects", help="kubectl get validatingadmissionpolicies,validatingadmissionpolicybindings -o json output")
    args = ap.parse_args()
    fails, allowed, notes = check_argocd_cm(json.loads(Path(args.argocd_cm).read_text(encoding="utf-8")))
    if args.guard_objects:
        f2, n2 = check_guard_objects(json.loads(Path(args.guard_objects).read_text(encoding="utf-8")))
        fails += f2
        notes += n2
    for n in notes:
        print(f"note:    {n}")
    for a in allowed:
        print(f"ALLOWED: {a}")
    for f in fails:
        print(f"FAIL:    {f}")
    print("G14-B10: " + ("FAIL" if fails else "PASS"))
    return 1 if fails else 0


if __name__ == "__main__":
    sys.exit(main())
