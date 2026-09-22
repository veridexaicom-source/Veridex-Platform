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
certainty -- unparsable YAML, an unknown option, a computed JQ expression, a
non-clean JSON pointer, or ANY argocd-cm key no rule here models (for example
timeout.reconciliation) -- is a FAIL, not a pass.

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
KNOWN_TYPE_FIELDS = "resource.customizations.knownTypeFields."
NON_DRIFT_CUSTOMIZATIONS = ("resource.customizations.health.", "resource.customizations.actions.",
                            "resource.customizations.useOpenLibs.")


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
    # `clusters` is deliberately ignored: this check cannot know which API
    # server URL Argo CD uses for this cluster, so an entry scoped to "some
    # other cluster" is still treated as covering. Over-cautious by design
    # (review V4): a false FAIL, never a false PASS.
    groups = entry.get("apiGroups") or []
    kinds = entry.get("kinds") or []
    return (GROUP in groups or "*" in groups) and (any(k in KINDS for k in kinds) or "*" in kinds)


def pointer_tokens(p):
    """RFC 6901 tokens of a JSON pointer, or None if it is not a clean pointer.
    Empty tokens (a trailing or doubled slash) and `.`/`..` tokens are refused:
    JSON Pointer has no parent traversal, so such a pointer is either inert or
    a mistake, and neither may be trusted as "limited to status" (review V2)."""
    if not isinstance(p, str) or not p.startswith("/"):
        return None
    toks = [t.replace("~1", "/").replace("~0", "~") for t in p[1:].split("/")]
    if any(t in ("", ".", "..") for t in toks):
        return None
    return toks


ALLOWED_POINTER_TOKENS = [pointer_tokens(a) for a in ALLOWED_POINTERS]


def pointer_allowed(p) -> bool:
    toks = pointer_tokens(p)
    return toks is not None and any(toks[: len(a)] == a for a in ALLOWED_POINTER_TOKENS)


def evaluate_iru(key: str, raw, fails: list, allowed: list):
    if not isinstance(raw, str):
        fails.append(f"{key}: value is not a string; cannot evaluate")
        return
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
    for field in IRU_FIELDS & set(rule):
        if not isinstance(rule[field], list):
            fails.append(f"{key}: {field} is not a list; cannot evaluate")
            return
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
        if not isinstance(raw, str):
            fails.append(f"{key}: value is not a string; cannot evaluate")
            continue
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
        elif key.startswith(KNOWN_TYPE_FIELDS):
            # knownTypeFields changes how Argo CD normalises a kind for diffing.
            if key_covers_guard(key[len(KNOWN_TYPE_FIELDS):]):
                fails.append(f"{key}: knownTypeFields covers the guard kinds and changes how their diff is computed")
            else:
                notes.append(f"{key}: does not cover the guard kinds")
        elif key.startswith(NON_DRIFT_CUSTOMIZATIONS):
            # health, actions and Lua library settings change status or offer
            # UI actions; they do not change diffing or reconciliation.
            notes.append(f"{key}: health/action customization; not a drift or reconciliation setting")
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
        else:
            # Fail closed (review V1): argocd-cm holds settings that change when
            # and how Argo CD reconciles -- timeout.reconciliation,
            # timeout.hard.reconciliation, application.instanceLabelKey (resource
            # tracking), and more in later releases. A key no rule here models
            # is a FAIL until a reviewed rule is added for it.
            fails.append(f"{key}: argocd-cm key not modelled by B10; it may change reconciliation or "
                         "resource tracking, so it fails until a reviewed rule covers it")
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
