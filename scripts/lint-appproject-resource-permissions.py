#!/usr/bin/env python3
"""Every rendered resource must be permitted by its owning Application's AppProject.

    python scripts/lint-appproject-resource-permissions.py [--root DIR]

Follow-up to the 2026-09-17 cert-manager 391 s sync (docs/evidence/gates/
gate-14/sync-duration-evidence-2026-09-22.md). PR #53 rendered cert-manager's
webhook configurations through an Application whose AppProject never
permitted those kinds. Argo CD refused every attempt ("resource ... is not
permitted in project veridex") until PR #54 added the permission. The O11
capability-ordering check compares AppProject widenings, so it could not see
this. This check does.

Model (Argo CD v3.5.3, VERIFIED from source: controller/sync.go
validateSyncPermissions; pkg/apis/application/v1alpha1/app_project_types.go
IsGroupKindNamePermitted and isDestinationMatched; types.go isResourceInList
and isNamedResourceInList; util/glob):

  * Scope comes from API discovery, not from the manifest. Here it comes from
    CRDs rendered in the repo, then the network-policy API inventory, then
    BUILTIN_SCOPES below. A kind with no known scope, or with conflicting
    scopes, fails closed.
  * Namespaced kind: permitted when namespaceResourceWhitelist is absent, or
    present and matching; and not matched by namespaceResourceBlacklist. A
    present but EMPTY whitelist permits nothing (Argo CD tests `== nil`).
    Its namespace must then match a project destination.
  * Cluster-scoped kind: permitted only when clusterResourceWhitelist is
    non-empty and matches (group, kind and optional name), and
    clusterResourceBlacklist does not.
  * Group/kind/name patterns use Go filepath.Match; destination patterns use
    gobwas glob with `!` deny patterns and Argo CD's exact precedence. Only
    a fuzz-verified subset of gobwas patterns is modelled; see
    _gobwas_compile.
  * The Application's own destination must also be permitted.

Fails closed on: unrenderable sources (the lint-wave6-network-deferral.py
renderer), an Application with no resolvable AppProject, an AppProject
defined more than once, duplicate Application names, one object rendered by
two Applications (ambiguous ownership), a destination other than the
in-cluster one, permitOnlyProjectScopedClusters, a namespaced object with no
namespace, an object without a readable kind, apiVersion or name, a
malformed AppProject list entry, and malformed patterns (Argo CD silently
ignores those).

Not modelled: sourceRepos (checked by the ordering preflight for widenings
only), project roles, sync windows, and cluster-side state.
"""

from __future__ import annotations

import argparse
import importlib.util
import re
import sys
from collections import defaultdict
from pathlib import Path

import yaml

HERE = Path(__file__).resolve().parent
_spec = importlib.util.spec_from_file_location("o10", HERE / "lint-wave6-network-deferral.py")
O10 = importlib.util.module_from_spec(_spec)
assert _spec.loader
_spec.loader.exec_module(O10)

INVENTORY = "docs/security/network-policy-api-inventory.yaml"
IN_CLUSTER = {"server": "https://kubernetes.default.svc", "name": "in-cluster"}
DEFAULT_PROJECT = "default"

# Scopes of the built-in Kubernetes APIs this repo renders or could plausibly
# render (Kubernetes v1.36). A kind missing here and from the repo's CRDs and
# the inventory is an error, so extend this table deliberately.
_NS, _CL = "Namespaced", "Cluster"
BUILTIN_SCOPES = {
    ("", "ConfigMap"): _NS, ("", "Endpoints"): _NS, ("", "LimitRange"): _NS,
    ("", "PersistentVolumeClaim"): _NS, ("", "Pod"): _NS, ("", "PodTemplate"): _NS,
    ("", "ReplicationController"): _NS, ("", "ResourceQuota"): _NS, ("", "Secret"): _NS,
    ("", "Service"): _NS, ("", "ServiceAccount"): _NS,
    ("", "Namespace"): _CL, ("", "Node"): _CL, ("", "PersistentVolume"): _CL,
    ("apps", "DaemonSet"): _NS, ("apps", "Deployment"): _NS, ("apps", "ReplicaSet"): _NS,
    ("apps", "StatefulSet"): _NS, ("apps", "ControllerRevision"): _NS,
    ("batch", "Job"): _NS, ("batch", "CronJob"): _NS,
    ("autoscaling", "HorizontalPodAutoscaler"): _NS,
    ("policy", "PodDisruptionBudget"): _NS,
    ("networking.k8s.io", "Ingress"): _NS, ("networking.k8s.io", "NetworkPolicy"): _NS,
    ("networking.k8s.io", "IngressClass"): _CL,
    ("discovery.k8s.io", "EndpointSlice"): _NS,
    ("coordination.k8s.io", "Lease"): _NS,
    ("rbac.authorization.k8s.io", "Role"): _NS, ("rbac.authorization.k8s.io", "RoleBinding"): _NS,
    ("rbac.authorization.k8s.io", "ClusterRole"): _CL, ("rbac.authorization.k8s.io", "ClusterRoleBinding"): _CL,
    ("admissionregistration.k8s.io", "MutatingWebhookConfiguration"): _CL,
    ("admissionregistration.k8s.io", "ValidatingWebhookConfiguration"): _CL,
    ("admissionregistration.k8s.io", "ValidatingAdmissionPolicy"): _CL,
    ("admissionregistration.k8s.io", "ValidatingAdmissionPolicyBinding"): _CL,
    ("admissionregistration.k8s.io", "MutatingAdmissionPolicy"): _CL,
    ("admissionregistration.k8s.io", "MutatingAdmissionPolicyBinding"): _CL,
    ("apiextensions.k8s.io", "CustomResourceDefinition"): _CL,
    ("apiregistration.k8s.io", "APIService"): _CL,
    ("scheduling.k8s.io", "PriorityClass"): _CL,
    ("storage.k8s.io", "StorageClass"): _CL, ("storage.k8s.io", "CSIDriver"): _CL,
    ("storage.k8s.io", "VolumeAttachment"): _CL,
    ("node.k8s.io", "RuntimeClass"): _CL,
    ("flowcontrol.apiserver.k8s.io", "FlowSchema"): _CL,
    ("flowcontrol.apiserver.k8s.io", "PriorityLevelConfiguration"): _CL,
    ("certificates.k8s.io", "CertificateSigningRequest"): _CL,
    # Argo CD's own CRDs are installed by Ansible, not rendered here.
    ("argoproj.io", "Application"): _NS, ("argoproj.io", "AppProject"): _NS,
    ("argoproj.io", "ApplicationSet"): _NS,
}


class BadPattern(ValueError):
    pass


# ------------------------------------------------------------------ globs

def _go_path_match_regex(pattern: str) -> str:
    """Go path/filepath.Match syntax as a regex; raises BadPattern like ErrBadPattern."""
    out, i, n = [], 0, len(pattern)
    while i < n:
        c = pattern[i]
        if c == "*":
            out.append("[^/]*")
        elif c == "?":
            out.append("[^/]")
        elif c == "\\":
            i += 1
            if i >= n:
                raise BadPattern(pattern)
            out.append(re.escape(pattern[i]))
        elif c == "[":
            i += 1
            neg = i < n and pattern[i] == "^"
            if neg:
                i += 1
            parts, first = [], True
            while True:
                if i >= n:
                    raise BadPattern(pattern)
                if pattern[i] == "]" and not first:
                    break
                first = False
                lo = pattern[i]
                if lo == "\\":
                    i += 1
                    if i >= n:
                        raise BadPattern(pattern)
                    lo = pattern[i]
                elif lo in "-]":
                    raise BadPattern(pattern)
                i += 1
                hi = lo
                if i < n and pattern[i] == "-":
                    i += 1
                    if i >= n:
                        raise BadPattern(pattern)
                    hi = pattern[i]
                    if hi == "\\":
                        i += 1
                        if i >= n:
                            raise BadPattern(pattern)
                        hi = pattern[i]
                    elif hi in "-]":
                        raise BadPattern(pattern)
                    i += 1
                    if hi < lo:
                        raise BadPattern(pattern)
                parts.append(re.escape(lo) + ("-" + re.escape(hi) if hi != lo else ""))
            # Only * and ? exclude the separator; a class, negated or not, does not.
            out.append("[" + ("^" if neg else "") + "".join(parts) + "]")
        else:
            out.append(re.escape(c))
        i += 1
    return "".join(out)


def go_path_match(pattern: str, value: str) -> bool:
    """Argo CD skips an entry whose pattern errors, so a malformed pattern never matches."""
    try:
        return re.fullmatch(_go_path_match_regex(pattern), value, re.S) is not None
    except BadPattern:
        return False



# Destination patterns go through gobwas/glob v0.2.3 (Argo CD v3.5.3's pinned
# version). Its compiler optimises patterns, and some optimisations change
# the result: `a*a` compiles to a prefix+suffix test that also matches "a",
# `{}` and an unclosed `{` behave inconsistently or panic. Rather than port
# the compiler, this check models only a subset whose results were verified
# identical to the real library by differential fuzzing on 2026-09-22
# (598,257 pattern/value cases against github.com/gobwas/glob v0.2.3, of
# which 85,158 fall in the subset: 0 mismatches): `*`, a plain literal,
# `literal*`, `*literal`, and `{lit,lit,...}`. A literal contains none of * ? [ ] { } , \ ! or NUL.
# Anything else is reported as not modelled, so the check fails closed.
_GOBWAS_SPECIAL = set("*?[]{},!") | {"\\", "\x00"}


class Unsupported(ValueError):
    pass


def _literal(text):
    return not (set(text) & _GOBWAS_SPECIAL)


def _gobwas_compile(pattern: str):
    """Return a matcher for a pattern in the verified subset; raise Unsupported."""
    if pattern == "*":
        return lambda v: True
    if _literal(pattern):
        return lambda v: v == pattern
    if pattern.endswith("*") and _literal(pattern[:-1]) and pattern[:-1]:
        return lambda v: v.startswith(pattern[:-1])
    if pattern.startswith("*") and _literal(pattern[1:]) and pattern[1:]:
        return lambda v: v.endswith(pattern[1:])
    if pattern.startswith("{") and pattern.endswith("}"):
        alts = pattern[1:-1].split(",")
        if len(alts) >= 2 and all(a and _literal(a) for a in alts):
            return lambda v: v in alts
    raise Unsupported(pattern)


def glob_match(pattern: str, value: str, allow_negation: bool) -> bool:
    """Argo CD's globMatch (app_project_types.go) over util/glob.Match.

    Raises Unsupported for a pattern outside the modelled subset, so no
    caller can turn "not modelled" into a match or, through a deny
    pattern's negation, into a permit (re-review finding 1)."""
    if allow_negation and pattern.startswith("!"):
        return not _gobwas_compile(pattern[1:])(value)
    if pattern == "*":
        return True
    return _gobwas_compile(pattern)(value)


# ------------------------------------------------------------- permissions

def _in_list(group, kind, name, items, named):
    for it in items:
        if not (go_path_match(it.get("kind", ""), kind) and go_path_match(it.get("group", ""), group)):
            continue
        if not named or not it.get("name"):
            return True
        if go_path_match(it["name"], name):
            return True
    return False


def group_kind_name_permitted(spec, group, kind, name, namespaced):
    """IsGroupKindNamePermitted."""
    if namespaced:
        wl = spec.get("namespaceResourceWhitelist")
        bl = spec.get("namespaceResourceBlacklist") or []
        white = wl is None or (len(wl) != 0 and _in_list(group, kind, name, wl, False))
        black = len(bl) != 0 and _in_list(group, kind, name, bl, False)
        return white and not black
    wl = spec.get("clusterResourceWhitelist") or []
    bl = spec.get("clusterResourceBlacklist") or []
    white = len(wl) != 0 and _in_list(group, kind, name, wl, True)
    black = len(bl) != 0 and _in_list(group, kind, name, bl, True)
    return white and not black


def destination_permitted(spec, server, name, namespace):
    """isDestinationMatched, including its operator precedence. A pattern
    outside the modelled subset makes the destination not permitted (fail
    closed); pattern_errors reports the pattern itself."""
    try:
        return _destination_matched(spec, server, name, namespace)
    except Unsupported:
        return False


def _destination_matched(spec, server, name, namespace):
    any_matched = False
    for item in spec.get("destinations") or []:
        iname, iserver, ins = item.get("name", ""), item.get("server", ""), item.get("namespace", "")
        name_m = name != "" and glob_match(iname, name, True)
        server_m = server != "" and glob_match(iserver, server, True)
        ns_m = glob_match(ins, namespace, True)
        if (server_m or name_m) and ns_m:
            any_matched = True
        elif (not name_m and iname.startswith("!")) or ((not server_m and iserver.startswith("!")) and ns_m):
            return False
        elif not ns_m and ins.startswith("!") and server_m:
            return False
    return any_matched


LIST_FIELDS = ("clusterResourceWhitelist", "clusterResourceBlacklist",
               "namespaceResourceWhitelist", "namespaceResourceBlacklist")


def shape_errors(pname, spec):
    """Every list entry must be a mapping of string values (review finding 1:
    a key left blank in YAML is None and would otherwise crash the check)."""
    errs = []
    for field in LIST_FIELDS + ("destinations",):
        value = spec.get(field)
        if value is None:
            continue
        if not isinstance(value, list):
            errs.append(f"AppProject {pname}: {field} is not a list")
            continue
        keys = ("server", "name", "namespace") if field == "destinations" else ("group", "kind", "name")
        for it in value:
            if not isinstance(it, dict):
                errs.append(f"AppProject {pname}: {field} entry {it!r} is not a mapping")
                continue
            for key in keys:
                if key in it and not isinstance(it[key], str):
                    errs.append(f"AppProject {pname}: {field} entry {it!r} has a non-string {key}")
    return errs


def pattern_errors(pname, spec):
    errs = []
    for field in ("clusterResourceWhitelist", "clusterResourceBlacklist",
                  "namespaceResourceWhitelist", "namespaceResourceBlacklist"):
        for it in spec.get(field) or []:
            for key in ("group", "kind", "name"):
                if key in it:
                    try:
                        _go_path_match_regex(str(it[key]))
                    except BadPattern:
                        errs.append(f"AppProject {pname}: {field} {key} pattern {it[key]!r} is malformed "
                                    "(Argo CD ignores it silently)")
    for it in spec.get("destinations") or []:
        for key in ("server", "name", "namespace"):
            v = str(it.get(key, ""))
            try:
                _gobwas_compile(v[1:] if v.startswith("!") else v)
            except Unsupported:
                errs.append(f"AppProject {pname}: destination {key} pattern {v!r} is outside the "
                            "modelled gobwas subset (*, literal, literal*, *literal, {a,b}); not modelled")
    return errs


# ------------------------------------------------------------------ scopes

def scopes(root: Path, objs, errors):
    table = {}
    sources = {}

    def add(key, scope, src):
        if scope not in (_NS, _CL):
            errors.append(f"{src}: scope {scope!r} for {key[0] or 'core'}/{key[1]} is not Namespaced or Cluster")
            return
        if key in table and table[key] != scope:
            errors.append(f"conflicting scopes for {key[0] or 'core'}/{key[1]}: {table[key]} ({sources[key]}) "
                          f"and {scope} ({src})")
            return
        table[key], sources[key] = scope, src

    for (g, k), s in BUILTIN_SCOPES.items():
        add((g, k), s, "built-in table")
    inv = root / INVENTORY
    if inv.exists():
        for e in (yaml.safe_load(inv.read_text(encoding="utf-8")) or {}).get("apis") or []:
            if isinstance(e, dict) and "scope" in e:
                add((e.get("group") or "", e.get("kind")), e.get("scope"), INVENTORY)
    for *_, file_rel, d in objs:
        if d.get("kind") == "CustomResourceDefinition":
            sp = d.get("spec") or {}
            add((sp.get("group") or "", (sp.get("names") or {}).get("kind")), sp.get("scope"), file_rel)
    return table


# ------------------------------------------------------------------ validate

def _group(api_version):
    return api_version.split("/")[0] if isinstance(api_version, str) and "/" in api_version else ""


def _cluster(dest):
    server, name = dest.get("server") or "", dest.get("name") or ""
    if server and name:
        return None, "destination sets both server and name (Argo CD rejects it)"
    if (server and server != IN_CLUSTER["server"]) or (name and name != IN_CLUSTER["name"]):
        return None, f"destination {server or name!r} is not the in-cluster cluster; not modelled"
    if not server and not name:
        return None, "destination has neither server nor name"
    return IN_CLUSTER, None


def validate(root: Path):
    errors = []
    objs = list(O10.rendered(root, errors))

    projects, apps = {}, {}
    for app_rel, app_name, dest, file_rel, d in objs:
        if d.get("kind") == "AppProject":
            pname = (d.get("metadata") or {}).get("name")
            if pname in projects:
                errors.append(f"AppProject {pname} is defined more than once ({projects[pname][1]}, {file_rel})")
            projects[pname] = (d, file_rel)
    for rel, app in O10.applications(root):
        n = (app.get("metadata") or {}).get("name")
        if not n:
            errors.append(f"{rel}: Application has no name; ownership unknown")
            continue
        if n in apps:
            errors.append(f"Application {n} is defined more than once ({apps[n][0]}, {rel}); ownership ambiguous")
        apps[n] = (rel, app)

    malformed = set()
    for pname, (proj, file_rel) in projects.items():
        spec = proj.get("spec") or {}
        shape = shape_errors(pname, spec)
        if shape:
            errors += shape
            malformed.add(pname)
            continue
        errors += pattern_errors(pname, spec)
        if spec.get("permitOnlyProjectScopedClusters"):
            errors.append(f"AppProject {pname}: permitOnlyProjectScopedClusters is not modelled")

    table = scopes(root, objs, errors)

    # Each Application's own destination.
    for n, (rel, app) in sorted(apps.items()):
        spec = app.get("spec") or {}
        pname = spec.get("project") or DEFAULT_PROJECT
        if pname not in projects:
            errors.append(f"Application {n} uses AppProject {pname!r}, which no Application renders; "
                          "cannot verify its permissions")
            continue
        if pname in malformed:
            continue  # reported above; permissions cannot be evaluated
        cluster, why = _cluster(spec.get("destination") or {})
        if cluster is None:
            errors.append(f"Application {n}: {why}")
            continue
        ns = (spec.get("destination") or {}).get("namespace") or ""
        if not destination_permitted(projects[pname][0].get("spec") or {}, cluster["server"], cluster["name"], ns):
            errors.append(f"Application {n}: destination namespace {ns!r} is not permitted in project '{pname}'")

    owners = defaultdict(set)
    for app_rel, app_name, dest, file_rel, d in objs:
        kind = d.get("kind")
        meta = d.get("metadata") or {}
        if not isinstance(meta, dict):
            errors.append(f"{file_rel}: object whose metadata is not a mapping; cannot verify its permission")
            continue
        if not isinstance(kind, str) or not kind:
            errors.append(f"{file_rel}: object without a readable kind; cannot verify its permission")
            continue
        api, name = d.get("apiVersion"), meta.get("name")
        if not isinstance(api, str) or not api or not isinstance(name, str) or not name:
            errors.append(f"{file_rel}: {kind} without a readable apiVersion and/or metadata.name; "
                          "cannot verify its permission")
            continue
        group = _group(api)
        if app_name not in apps:
            errors.append(f"{file_rel}: {group or 'core'}/{kind} {name} has no resolvable owning Application")
            continue
        aspec = apps[app_name][1].get("spec") or {}
        pname = aspec.get("project") or DEFAULT_PROJECT
        if pname not in projects or pname in malformed:
            continue  # reported once per Application / AppProject above
        scope = table.get((group, kind))
        if scope is None:
            errors.append(f"{file_rel}: scope of {group or 'core'}/{kind} is unknown (not a repo CRD, not in "
                          f"{INVENTORY}, not built in); cannot verify Application {app_name}'s permission")
            continue
        namespaced = scope == _NS
        # Argo CD places a namespaced object with no namespace in the
        # Application's destination namespace.
        ns = (meta.get("namespace") or dest or "") if namespaced else ""
        owners[(group, kind, ns, name)].add(app_name)
        pspec = projects[pname][0].get("spec") or {}
        if not group_kind_name_permitted(pspec, group, kind, name, namespaced):
            errors.append(f"Application {app_name} renders {group or 'core'}/{kind} {name} ({file_rel}): "
                          f"resource {group}:{kind} is not permitted in project {pname}")
            continue
        if namespaced:
            if not ns:
                errors.append(f"Application {app_name} renders namespaced {group or 'core'}/{kind} {name} "
                              f"({file_rel}) with no namespace and no destination namespace")
                continue
            cluster, why = _cluster(aspec.get("destination") or {})
            if cluster is None:
                continue  # reported per Application above
            if not destination_permitted(pspec, cluster["server"], cluster["name"], ns):
                errors.append(f"Application {app_name} renders {group or 'core'}/{kind} {name} ({file_rel}): "
                              f"namespace {ns} is not permitted in project '{pname}'")

    for (group, kind, ns, name), who in sorted(owners.items()):
        if len(who) > 1:
            where = f"{ns}/" if ns else ""
            errors.append(f"{group or 'core'}/{kind} {where}{name} is rendered by {len(who)} Applications "
                          f"({', '.join(sorted(who))}); ownership ambiguous")
    return errors


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".")
    args = ap.parse_args()
    errors = validate(Path(args.root).resolve())
    if errors:
        for e in errors:
            print(f"ERROR: {e}")
        print(f"{len(errors)} AppProject resource-permission violation(s).")
        return 1
    print("Every rendered resource is permitted by its Application's AppProject.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
