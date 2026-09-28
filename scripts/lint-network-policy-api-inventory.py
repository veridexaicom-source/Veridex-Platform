#!/usr/bin/env python3
"""Every policy-capable API is classified, and every `covered` one is admission-guarded.

Ordering decision O10 depends on no network policy taking effect on four
namespaces. The O10 admission policies
(kubernetes/cluster/policies/o10-network-policy-deferral.yaml) deny the
policy APIs listed as `covered` in docs/security/network-policy-api-inventory.yaml.
This check keeps that list honest. It fails when:

  1. the inventory's cilium_version differs from ansible's cilium_version --
     a Cilium bump can add CRDs, so the inventory must be re-derived (run
     with --derive-cilium to compare against the pinned release's CRD set);
  2. a CustomResourceDefinition anywhere in kubernetes/ or gitops/ has a
     policy-capable group or kind (POLICY_GROUP / POLICY_KIND below) and is
     not in the inventory -- a new enforcing API cannot arrive unclassified;
  3. a `covered` API is not matched by an O10 admission rule, or an O10
     admission rule matches an API that is not listed as `covered`;
  4. an inventory entry is malformed or duplicated;
  5. with --api-resources FILE (the output of `kubectl api-resources -o name`
     captured from the live cluster): a served API matching the pattern is
     not in the inventory. This is the first part of acceptance check G14-B8,
     made repeatable; it never contacts a cluster itself.

Best effort, like the O10 check: the keyword match is a heuristic. What it
cannot see: APIs installed outside Git (Cilium's own CRDs, installed
by roles/cilium). Condition 1 ties those to the pinned Cilium version, and the
live comparison is acceptance check G14-B8.
"""

from __future__ import annotations

import argparse
import hashlib
import re
import sys
import urllib.request
from pathlib import Path

import yaml

INVENTORY = "docs/security/network-policy-api-inventory.yaml"
ADMISSION = "kubernetes/cluster/policies/o10-network-policy-deferral.yaml"
ANSIBLE_VARS = "ansible/inventory/production/group_vars/all.yml"
CLASSES = {"covered", "steering", "agent-config", "admission-control", "not-policy"}
FIELDS = {"group", "kind", "resource", "scope", "class", "reason"}
# Deliberately broad: a false match costs one inventory line; a miss is a
# silent bypass of O10.
POLICY_GROUP = re.compile(r"network|firewall|mesh|istio|calico|antrea|cilium|security|policy|gateway", re.I)
POLICY_KIND = re.compile(r"Polic|Network|Firewall|Envoy|Redirect|Egress|Ingress|Gateway|Route|Mesh|Allow|Deny", re.I)

# Tests repeatedly scan copied trees whose manifests are overwhelmingly
# identical. Content keys preserve fail-closed behavior for changed files and
# allow unchanged YAML to share one parse across all mutation cases.
_PARSED_ALL: dict[str, tuple] = {}
_PARSED_ONE: dict[str, object] = {}


def _text_key(text: str) -> str:
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def load_one(path: Path):
    text = path.read_text(encoding="utf-8")
    key = _text_key(text)
    if key not in _PARSED_ONE:
        _PARSED_ONE[key] = yaml.safe_load(text)
    return _PARSED_ONE[key]


def docs(path: Path):
    out = []
    text = path.read_text(encoding="utf-8")
    key = _text_key(text)
    if key not in _PARSED_ALL:
        _PARSED_ALL[key] = tuple(yaml.safe_load_all(text))
    for d in _PARSED_ALL[key]:
        stack = [d]
        while stack:
            x = stack.pop()
            if not isinstance(x, dict):
                continue
            kind = x.get("kind")
            if isinstance(kind, str) and kind.endswith("List") and isinstance(x.get("items"), list):
                stack.extend(x["items"])
            else:
                out.append(x)
    return out


def load_inventory(root: Path, errors):
    data = load_one(root / INVENTORY) or {}
    seen = {}
    for i, a in enumerate(data.get("apis") or []):
        if not isinstance(a, dict) or set(a) != FIELDS:
            errors.append(f"{INVENTORY}: entry {i} must have exactly {sorted(FIELDS)}")
            continue
        if a["class"] not in CLASSES:
            errors.append(f"{INVENTORY}: {a['kind']} has unknown class {a['class']!r}")
        if not str(a["reason"]).strip():
            errors.append(f"{INVENTORY}: {a['kind']} has no reason")
        key = (a["group"], a["kind"])
        if key in seen:
            errors.append(f"{INVENTORY}: {a['group']}/{a['kind']} listed twice")
        seen[key] = a
    return data, seen


def ansible_cilium_version(root: Path):
    m = re.search(r'^cilium_version:\s*"?([^"\s]+)"?', (root / ANSIBLE_VARS).read_text(encoding="utf-8"), re.M)
    return m.group(1) if m else None


def repo_crds(root: Path, errors):
    out = []
    for base in ("kubernetes", "gitops"):
        for p in sorted(q for q in (root / base).rglob("*") if q.suffix in {".yaml", ".yml", ".json"}):
            try:
                text = p.read_text(encoding="utf-8")
            except (OSError, UnicodeDecodeError) as exc:
                errors.append(f"cannot read {p.relative_to(root).as_posix()}: {exc}")
                continue
            # Skip only files that cannot spell the kind in any encoding: no
            # literal kind, no backslash escape or continuation, no YAML tag.
            if "CustomResourceDefinition" not in text and "\\" not in text and "!!" not in text:
                continue
            try:
                for d in docs(p):
                    if d.get("kind") == "CustomResourceDefinition":
                        spec = d.get("spec") or {}
                        out.append((p.relative_to(root).as_posix(), spec.get("group", ""),
                                    (spec.get("names") or {}).get("kind", ""),
                                    (spec.get("names") or {}).get("plural", "")))
            except yaml.YAMLError as exc:
                errors.append(f"cannot parse {p.relative_to(root).as_posix()}: {exc}")
    return out


def admission_rules(root: Path, errors):
    """(group, resource) pairs the O10 admission policies match on CREATE+UPDATE."""
    path = root / ADMISSION
    if not path.exists():
        errors.append(f"{ADMISSION} is missing")
        return set()
    pairs = set()
    for d in docs(path):
        if d.get("kind") != "ValidatingAdmissionPolicy":
            continue
        for rule in ((d.get("spec") or {}).get("matchConstraints") or {}).get("resourceRules") or []:
            ops = set(rule.get("operations") or [])
            if not {"CREATE", "UPDATE"} <= ops:
                continue
            for g in rule.get("apiGroups") or []:
                for r in rule.get("resources") or []:
                    pairs.add((g, r))
    return pairs


def served_unclassified(root: Path, api_resources_file: Path, errors):
    """Served APIs (from `kubectl api-resources -o name`) that match the
    policy-capable pattern and are not in the inventory."""
    _, inv = load_inventory(root, [])
    by_resource = {(a["group"], a["resource"]) for a in inv.values()}
    out = []
    for line in api_resources_file.read_text(encoding="utf-8").splitlines():
        name = line.strip()
        if not name:
            continue
        if not re.fullmatch(r"[a-z0-9]([a-z0-9.-]*[a-z0-9])?", name):
            errors.append(f"{api_resources_file.name}: unexpected line {name!r}; expected `kubectl api-resources -o name` output")
            continue
        resource, _, group = name.partition(".")
        if (POLICY_GROUP.search(group) or POLICY_KIND.search(resource)) and (group, resource) not in by_resource:
            out.append(f"served API {group or 'core'}/{resource} matches the policy-capable pattern and is not classified in {INVENTORY}")
    return out


def validate(root: Path, api_resources_file: Path | None = None):
    errors = []
    data, inv = load_inventory(root, errors)
    if api_resources_file is not None:
        errors += served_unclassified(root, api_resources_file, errors)

    want = ansible_cilium_version(root)
    if str(data.get("cilium_version")) != str(want):
        errors.append(
            f"{INVENTORY} cilium_version {data.get('cilium_version')!r} != ansible cilium_version {want!r}: "
            "re-derive the inventory for the new Cilium release (--derive-cilium) before bumping"
        )

    for rel, group, kind, _ in repo_crds(root, errors):
        if (POLICY_GROUP.search(group) or POLICY_KIND.search(kind)) and (group, kind) not in inv:
            errors.append(f"{rel}: policy-capable CRD {group}/{kind} is not classified in {INVENTORY}")

    rules = admission_rules(root, errors)
    covered = {(a["group"], a["resource"]) for a in inv.values() if a["class"] == "covered"}
    for g, r in sorted(covered):
        if (g, r) not in rules and (g, "*") not in rules:
            errors.append(f"covered API {g}/{r} is not denied on CREATE+UPDATE by {ADMISSION}")
    for g, r in sorted(rules):
        if r == "*":
            if not any(cg == g for cg, _ in covered):
                errors.append(f"{ADMISSION} matches {g}/* but no API in that group is classified covered")
        elif (g, r) not in covered:
            errors.append(f"{ADMISSION} matches {g}/{r}, which is not classified covered")
    return errors


def derive_cilium(version: str):
    """Print the CRD set the pinned Cilium release ships, for re-deriving the inventory."""
    api = f"https://api.github.com/repos/cilium/cilium/git/trees/v{version}?recursive=1"
    with urllib.request.urlopen(api, timeout=60) as resp:  # noqa: S310 (pinned https URL)
        tree = yaml.safe_load(resp.read())
    paths = [t["path"] for t in tree["tree"]
             if re.match(r"^pkg/k8s/apis/cilium.io/client/crds/v2[a-z0-9]*/.*\.yaml$", t["path"])]
    for p in sorted(paths):
        url = f"https://raw.githubusercontent.com/cilium/cilium/v{version}/{p}"
        with urllib.request.urlopen(url, timeout=60) as resp:  # noqa: S310
            d = yaml.safe_load(resp.read())
        n = d["spec"]["names"]
        print(f"cilium.io {n['kind']} {n['plural']} {d['spec']['scope']}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".")
    ap.add_argument("--derive-cilium", metavar="VERSION")
    ap.add_argument("--api-resources", metavar="FILE",
                    help="compare a captured `kubectl api-resources -o name` list with the inventory")
    args = ap.parse_args()
    if args.derive_cilium:
        derive_cilium(args.derive_cilium)
        return 0
    errors = validate(Path(args.root).resolve(), Path(args.api_resources) if args.api_resources else None)
    if errors:
        for e in errors:
            print(f"ERROR: {e}")
        print(f"{len(errors)} network-policy API inventory violation(s).")
        return 1
    print("Network-policy API inventory is complete and every covered API is admission-guarded.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
