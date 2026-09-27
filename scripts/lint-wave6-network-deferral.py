#!/usr/bin/env python3
"""Early warning for ordering decision O10: Wave 6 network policy DECLARED, not ENFORCED.

BEST EFFORT, NOT PROOF. This is a static model of what Argo CD will render
and reconcile. Argo CD has more ways to change what is applied than any such
model covers; four independent review rounds each found one this missed
(docs/evidence/gates/gate-14/build-status.md). A green run means no known
construct was found, not that nothing Argo CD applies weakens O10. The
enforcement boundary is the admission guard; drift is detected by the live
checks G14-B9/B10. See docs/security/o10-network-policy-deferral.md.

O10 (docs/evidence/gate-ledger.md) lets Gate 14 run workloads in four Wave 6
namespaces before Gate 33 authorizes network enforcement. While O10 is active
this check requires, for each covered namespace:

  DECLARED  kubernetes/cluster/network-policy/declared/<ns>/ holds a
            default-deny for ingress and egress, DNS egress only to CoreDNS,
            and at least one allow policy selecting every registered workload.
  ENFORCED  false: no Argo CD Application -- the root app included -- would
            render a NetworkPolicy or CiliumNetworkPolicy for the namespace,
            or a CiliumClusterwideNetworkPolicy whose endpoint selector could
            match it. A CCNP that selects only host endpoints (nodeSelector,
            no endpointSelector) is allowed: it cannot select a pod.

It requires the O10 admission guard (kubernetes/cluster/policies/
o10-network-policy-deferral.yaml) to be present, rendered by an Application,
and no weaker than specified, so removing or relaxing it fails CI.

It also enforces O10's bounds: the namespaces carry the deferred-O10
annotation; O10 fails CI from 2026-11-01T00:00:00Z unless an appended ledger
row renews it ("renews O10 until <ISO-8601 Z>") or closes it ("closes O10");
and Gate 15 cannot have a closed-gate row while O10 is active.

O10 ends when Gate 33 has a closed-gate row, or a row closes it. After that
this check passes without asserting ENFORCED=false, because enforcing the
declared set is then the expected next change.

Kustomize `generators:` are rendered when they are ksops generators (every
listed file is scanned, with no text prefilter, and an unreadable kind is an
error); any other generator is an error.

Within what it models, anything it cannot render faithfully -- a Helm source, multiple sources, a
remote kustomize resource, an unknown generator -- is an error, not a skip.
Fails closed.
"""

from __future__ import annotations

import argparse
import datetime as dt
import fnmatch
import hashlib
import re
import sys
from pathlib import Path

import yaml

COVERED = ("cnpg-system", "veridex-database", "veridex-messaging", "veridex-derived")
DECLARED_DIR = "kubernetes/cluster/network-policy/declared"
ACTIVE_NS_DIR = "kubernetes/cluster/namespaces/active"
LEDGER = "docs/evidence/gate-ledger.md"
WORKLOAD_MAP = "docs/architecture/workload-namespace-map.yaml"
ANNOTATION = ("veridex.io/network-enforcement", "deferred-O10")
DEFAULT_EXPIRY = dt.datetime(2026, 10, 31, 23, 59, 59, tzinfo=dt.timezone.utc)
POLICY_KINDS = {"NetworkPolicy", "CiliumNetworkPolicy"}
CCNP = "CiliumClusterwideNetworkPolicy"
NS_LABEL_KEYS = {
    "k8s:io.kubernetes.pod.namespace",
    "io.kubernetes.pod.namespace",
    "k8s:io.cilium.k8s.namespace.labels.kubernetes.io/metadata.name",
}
KSOPS_API = "viaduct.ai/v1"
# secretFrom is deliberately absent: nothing in this repo uses it, and what it
# can emit was never verified against the pinned ksops (review 2, Q1 residual).
KSOPS_FIELDS = {"apiVersion", "kind", "metadata", "files"}
JSONNET_SUFFIXES = {".jsonnet", ".libsonnet"}
CONTROLLER_KINDS = {"Deployment", "StatefulSet", "DaemonSet", "Job", "CronJob"}


# Parsed documents keyed by content hash. Several checks parse the same large
# rendered files, and nothing here mutates a parsed document in place, so the
# parse is shared. Keyed on content, not path, so a changed file is re-parsed.
_PARSED: dict[str, list] = {}


def load_docs(path: Path):
    try:
        text = path.read_text(encoding="utf-8")
        key = hashlib.sha256(text.encode("utf-8")).hexdigest()
        if key not in _PARSED:
            _PARSED[key] = [d for d in yaml.safe_load_all(text) if isinstance(d, dict)]
        return list(_PARSED[key])
    except (OSError, UnicodeDecodeError, yaml.YAMLError) as exc:
        raise ValueError(f"cannot parse {path.as_posix()}: {exc}") from exc


# --------------------------------------------------------------------- ledger

def o10_state(root: Path, now: dt.datetime):
    """Return (active, expiry, errors)."""
    text = (root / LEDGER).read_text(encoding="utf-8")
    rows = [line for line in text.splitlines() if line.startswith("|")]
    if not any(r.startswith("| O10 |") for r in rows):
        return False, None, ["ledger has no O10 row; this check has nothing to enforce"]
    closed_gates = {m.group(1) for r in rows if (m := re.match(r"^\| (\d+) \|", r))}
    after_o10 = rows[next(i for i, r in enumerate(rows) if r.startswith("| O10 |")) + 1:]
    decision_rows = [r for r in after_o10 if re.match(r"^\| O\d+ \|", r)]
    if "33" in closed_gates or any("closes O10" in r for r in decision_rows):
        return False, None, []
    expiry = DEFAULT_EXPIRY
    for r in decision_rows:
        for ts in re.findall(r"renews O10 until (\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ)", r):
            expiry = max(expiry, dt.datetime.strptime(ts, "%Y-%m-%dT%H:%M:%SZ").replace(tzinfo=dt.timezone.utc))
    errors = []
    if now > expiry:
        errors.append(
            f"O10 expired at {expiry.isoformat()}; append a decision row that renews "
            "('renews O10 until <ISO Z>') or closes ('closes O10') it"
        )
    if "15" in closed_gates:
        errors.append("Gate 15 has a closed-gate row while O10 is active; O10 forbids it")
    return True, expiry, errors


# ------------------------------------------------------------------ selectors

def selector_matches(selector, labels) -> bool:
    """Kubernetes LabelSelector semantics. None never matches; {} matches all."""
    if selector is None:
        return False
    for key, value in (selector.get("matchLabels") or {}).items():
        if labels.get(key) != value:
            return False
    for expr in selector.get("matchExpressions") or []:
        key, op, values = expr.get("key"), expr.get("operator"), expr.get("values") or []
        if op == "In" and labels.get(key) not in values:
            return False
        if op == "NotIn" and labels.get(key) in values:
            return False
        if op == "Exists" and key not in labels:
            return False
        if op == "DoesNotExist" and key in labels:
            return False
        if op not in {"In", "NotIn", "Exists", "DoesNotExist"}:
            return False
    return True


def ccnp_selector_excludes_covered(selector) -> bool:
    """True only if the endpoint selector provably cannot match a covered namespace."""
    for key, value in (selector.get("matchLabels") or {}).items():
        if key in NS_LABEL_KEYS and value not in COVERED:
            return True
    for expr in selector.get("matchExpressions") or []:
        if expr.get("key") not in NS_LABEL_KEYS:
            continue
        values = set(expr.get("values") or [])
        if expr.get("operator") == "In" and not values & set(COVERED):
            return True
        if expr.get("operator") == "NotIn" and set(COVERED) <= values:
            return True
    return False


# ----------------------------------------------------------------- rendering

def kustomize_files(root: Path, directory: Path, errors, seen=None, override=None):
    """Return (file, namespace_override) pairs. A kustomization's top-level
    `namespace:` rewrites every object beneath it, and an outer one wins."""
    seen = seen if seen is not None else set()
    if directory in seen:
        return []
    seen.add(directory)
    kfile = next((directory / n for n in ("kustomization.yaml", "kustomization.yml", "Kustomization") if (directory / n).exists()), None)
    if kfile is None:
        errors.append(f"{directory.relative_to(root).as_posix()}: kustomize/plugin source has no kustomization")
        return []
    k = (load_docs(kfile) or [{}])[0]
    override = override or k.get("namespace")
    for field in ("helmCharts", "helmChartInflationGenerator", "components", "patches", "patchesStrategicMerge", "patchesJson6902"):
        if k.get(field):
            if field.startswith("patch"):
                # Patches cannot add a new object kind, but a patch could rewrite a
                # namespace; refuse rather than model it.
                errors.append(f"{kfile.relative_to(root).as_posix()}: '{field}' not modelled by this check")
            else:
                errors.append(f"{kfile.relative_to(root).as_posix()}: '{field}' cannot be rendered by this check")
    out = []
    # Generators (hardening finding R1, Tier 2 review 2026-09-21). A generator
    # emits objects that `resources:` never lists, so ignoring the field let a
    # policy reach the live render unseen. The only generator this repo uses
    # is ksops, which emits exactly the files its `files:` list names; those
    # are scanned like resources. Anything else fails closed.
    for gen in k.get("generators") or []:
        gpath = (directory / gen).resolve() if isinstance(gen, str) else None
        if gpath is None or not gpath.is_file():
            errors.append(f"{kfile.relative_to(root).as_posix()}: generator {gen!r} is not a local file; not modelled by this check")
            continue
        for gdoc in load_docs(gpath):
            if gdoc.get("apiVersion") != KSOPS_API or gdoc.get("kind") != "ksops":
                errors.append(f"{gpath.relative_to(root).as_posix()}: generator {gdoc.get('apiVersion')}/{gdoc.get('kind')} is not modelled by this check")
                continue
            unknown = set(gdoc) - KSOPS_FIELDS
            if unknown:
                errors.append(f"{gpath.relative_to(root).as_posix()}: ksops fields {sorted(unknown)} are not modelled by this check")
            for f in gdoc.get("files") or []:
                target = (gpath.parent / f).resolve()
                if target.is_file():
                    out.append((target, override, True))
                else:
                    errors.append(f"{gpath.relative_to(root).as_posix()}: ksops file {f!r} does not exist")
    for res in k.get("resources") or []:
        if "://" in res or res.startswith("github.com"):
            errors.append(f"{kfile.relative_to(root).as_posix()}: remote resource {res!r}")
            continue
        target = (directory / res).resolve()
        if target.is_dir():
            out.extend(kustomize_files(root, target, errors, seen, override))
        elif target.exists():
            out.append((target, override, False))
        else:
            errors.append(f"{kfile.relative_to(root).as_posix()}: missing resource {res!r}")
    return out


def directory_files(root: Path, base: Path, directory_spec):
    recurse = bool((directory_spec or {}).get("recurse"))
    include = (directory_spec or {}).get("include")
    exclude = (directory_spec or {}).get("exclude")

    def patterns(value):
        if not value:
            return []
        value = value.strip()
        if value.startswith("{") and value.endswith("}"):
            return [p.strip() for p in value[1:-1].split(",")]
        return [value]

    inc, exc = patterns(include), patterns(exclude)
    paths = base.rglob("*") if recurse else base.glob("*")
    out = []
    for p in sorted(paths):
        if not p.is_file():
            continue
        if p.suffix in JSONNET_SUFFIXES:
            # Argo CD's directory source evaluates Jsonnet, which this check
            # cannot (review round 4, finding U1). Fail closed.
            out.append(p)
            continue
        if p.suffix not in {".yaml", ".yml", ".json"}:
            continue
        rel = p.relative_to(base).as_posix()
        if inc and not any(fnmatch.fnmatch(rel, pat) for pat in inc):
            continue
        if exc and any(fnmatch.fnmatch(rel, pat) for pat in exc):
            continue
        out.append(p)
    return out


def applications(root: Path):
    apps = []
    for p in sorted(q for q in (root / "gitops").rglob("*") if q.suffix in {".yaml", ".yml", ".json"}):
        try:
            docs = load_docs(p)
        except ValueError:
            continue
        for d in docs:
            if d.get("kind") == "Application":
                apps.append((p.relative_to(root).as_posix(), d))
    return apps


def flatten(doc, where, errors, depth=0):
    """Unwrap `kind: List` and any `<Kind>List` carrying `items:` (review 2,
    finding Q1). kubectl, kustomize and Argo CD apply each item of a List as
    its own object, so a policy wrapped in one is rendered live exactly like a
    bare policy. Nested Lists are unwrapped too; a malformed List fails closed."""
    kind = doc.get("kind")
    if isinstance(kind, str) and kind.endswith("List") and "items" in doc:
        items = doc.get("items")
        if not isinstance(items, list) or depth > 8:
            errors.append(f"{where}: {kind} with unusable items; cannot rule out a network policy")
            return
        for item in items:
            if not isinstance(item, dict):
                errors.append(f"{where}: {kind} item is not an object; cannot rule out a network policy")
                continue
            yield from flatten(item, where, errors, depth + 1)
        return
    yield doc


def rendered(root: Path, errors, needles=("NetworkPolicy",)):
    """Yield (app_file, app_name, dest_namespace, file, doc) for rendered objects.

    Non-generated files are parsed only if their text contains one of
    `needles`, which keeps the large rendered CRD files out of the parse."""
    for rel, app in applications(root):
        spec = app.get("spec") or {}
        name = (app.get("metadata") or {}).get("name")
        if spec.get("sources"):
            errors.append(f"{rel}: multi-source Applications are not modelled by this check")
            continue
        src = spec.get("source") or {}
        if src.get("chart") or src.get("helm"):
            errors.append(f"{rel}: Helm sources are not modelled by this check")
            continue
        path = src.get("path")
        if not path:
            errors.append(f"{rel}: Application has no source path")
            continue
        base = (root / path).resolve()
        if not base.is_dir():
            errors.append(f"{rel}: source path {path!r} does not exist")
            continue
        dest = (spec.get("destination") or {}).get("namespace")
        if src.get("plugin") is not None or src.get("kustomize") is not None or (base / "kustomization.yaml").exists():
            files = kustomize_files(root, base, errors)
        else:
            files = [(f, None, False) for f in directory_files(root, base, src.get("directory"))]
        for f, override, generated in files:
            rel_f = f.relative_to(root).as_posix()
            # Every rendered file is parsed; there is no text prefilter.
            # Round 3 (T2) showed a prefilter can be defeated by escapes, and
            # round 4 (U2) that it silently skipped malformed input, which must
            # fail. `needles` is kept in the signature for callers but unused.
            if f.suffix in JSONNET_SUFFIXES:
                errors.append(f"{rel_f}: Jsonnet is rendered by Argo CD but not modelled by this check")
                continue
            try:
                docs = load_docs(f)
            except ValueError as exc:
                errors.append(str(exc))
                continue
            for d in (item for doc in docs for item in flatten(doc, rel_f, errors)):
                if d.get("kind") in ("Application", "AppProject", "ApplicationSet") and not rel_f.startswith("gitops/"):
                    # Only gitops/ Applications are modelled; an Application or
                    # AppProject rendered from elsewhere would render objects
                    # this check never sees (review X6). Fail closed.
                    errors.append(f"{rel_f}: {d.get('kind')} rendered outside gitops/ is not modelled by this check")
                    continue
                if generated and (not isinstance(d.get("kind"), str) or str(d.get("kind")).startswith("ENC[")):
                    errors.append(f"{rel_f}: generated object's kind is not readable in plaintext; cannot rule out a network policy")
                    continue
                if override:
                    d = {**d, "metadata": {**(d.get("metadata") or {}), "namespace": override}}
                yield rel, name, dest, f.relative_to(root).as_posix(), d


def check_not_enforced(root: Path):
    errors, findings = [], []
    for app_rel, app_name, dest, file_rel, doc in rendered(root, errors):
        kind = doc.get("kind")
        if file_rel.startswith(DECLARED_DIR + "/"):
            findings.append(f"Application {app_name} ({app_rel}) renders {file_rel}, the declared-only directory")
            continue
        if kind in POLICY_KINDS:
            ns = (doc.get("metadata") or {}).get("namespace") or dest
            if ns in COVERED:
                findings.append(f"Application {app_name} renders {kind}/{(doc.get('metadata') or {}).get('name')} into {ns} ({file_rel})")
        elif kind == CCNP:
            specs = ([doc["spec"]] if doc.get("spec") is not None else []) + list(doc.get("specs") or [])
            for s in specs:
                ep = s.get("endpointSelector")
                if ep is None and s.get("nodeSelector") is not None:
                    continue  # host endpoints only; cannot select a pod
                if ep is None or not ccnp_selector_excludes_covered(ep):
                    findings.append(
                        f"Application {app_name} renders {CCNP}/{(doc.get('metadata') or {}).get('name')} "
                        f"whose endpoint selector could match a covered namespace ({file_rel})"
                    )
    return errors + findings


# ------------------------------------------------------------------ declared

def pod_labels_for_registered(root: Path, namespace: str, errors):
    """Pod-template labels of every registered controller in the namespace."""
    doc = load_docs(root / WORKLOAD_MAP)[0]
    out = []
    for item in (doc.get("spec") or {}).get("deployedResources") or []:
        if item.get("namespace") != namespace:
            continue
        path = root / item["path"]
        found = None
        for d in load_docs(path) if path.exists() else []:
            meta = d.get("metadata") or {}
            if d.get("kind") == item["kind"] and meta.get("name") == item["name"]:
                found = d
        if not found:
            errors.append(f"{namespace}: registered {item['kind']}/{item['name']} not found at {item['path']}")
            continue
        spec = found.get("spec") or {}
        if item["kind"] == "CronJob":
            spec = ((spec.get("jobTemplate") or {}).get("spec")) or {}
        labels = (((spec.get("template") or {}).get("metadata") or {}).get("labels")) or {}
        out.append((f"{item['kind']}/{item['name']}", labels))
    return out


def extra_pod_labels(root: Path, namespace: str):
    """Operator-managed pods that no controller manifest declares.

    CloudNativePG creates instance pods from a Cluster resource and labels
    them cnpg.io/cluster=<name>. They are workloads for coverage purposes.
    """
    out = []
    for p in sorted((root / "kubernetes").rglob("*.y*ml")):
        if (DECLARED_DIR + "/") in p.relative_to(root).as_posix() + "/":
            continue
        try:
            if "postgresql.cnpg.io" not in p.read_text(encoding="utf-8"):
                continue
            docs = load_docs(p)
        except (OSError, UnicodeDecodeError, ValueError):
            continue
        for d in docs:
            meta = d.get("metadata") or {}
            if d.get("kind") == "Cluster" and str(d.get("apiVersion", "")).startswith("postgresql.cnpg.io/") and meta.get("namespace") == namespace:
                out.append((f"Cluster/{meta.get('name')}", {"cnpg.io/cluster": meta.get("name")}))
    return out


def rendered_controllers(root: Path, namespace: str, errors):
    """Pod-template labels of every controller any Application renders into
    the namespace (review finding R2). The workload registry is hand-kept; a
    controller that reaches the render without being registered must still
    need an allow policy."""
    out = []
    for _, app_name, dest, file_rel, d in rendered(root, errors, needles=tuple(f"kind: {k}" for k in CONTROLLER_KINDS)):
        if d.get("kind") not in CONTROLLER_KINDS:
            continue
        if ((d.get("metadata") or {}).get("namespace") or dest) != namespace:
            continue
        spec = d.get("spec") or {}
        if d["kind"] == "CronJob":
            spec = ((spec.get("jobTemplate") or {}).get("spec")) or {}
        labels = (((spec.get("template") or {}).get("metadata") or {}).get("labels")) or {}
        out.append((f"{d['kind']}/{(d.get('metadata') or {}).get('name')} (rendered by {app_name})", labels))
    return out


def check_declared(root: Path):
    errors = []
    for ns in COVERED:
        d = root / DECLARED_DIR / ns
        if not d.is_dir():
            errors.append(f"{ns}: no declared policy directory {DECLARED_DIR}/{ns}")
            continue
        policies = []
        for f in sorted(d.glob("*.y*ml")):
            for doc in load_docs(f):
                if doc.get("kind") not in POLICY_KINDS:
                    errors.append(f"{f.relative_to(root).as_posix()}: only NetworkPolicy/CiliumNetworkPolicy belong here, found {doc.get('kind')}")
                    continue
                if (doc.get("metadata") or {}).get("namespace") != ns:
                    errors.append(f"{f.relative_to(root).as_posix()}: policy namespace must be {ns}")
                    continue
                policies.append(doc)
        np = [p for p in policies if p["kind"] == "NetworkPolicy"]
        deny = [
            p for p in np
            if (p.get("spec") or {}).get("podSelector") == {}
            and set((p.get("spec") or {}).get("policyTypes") or []) == {"Ingress", "Egress"}
            and not (p.get("spec") or {}).get("ingress") and not (p.get("spec") or {}).get("egress")
        ]
        if not deny:
            errors.append(f"{ns}: DECLARED requires a default-deny NetworkPolicy for Ingress and Egress")
        dns_ok = False
        for p in np:
            for rule in (p.get("spec") or {}).get("egress") or []:
                peers = rule.get("to") or []
                ports = {(x.get("protocol", "TCP"), x.get("port")) for x in rule.get("ports") or []}
                if peers and all(
                    (peer.get("namespaceSelector") or {}).get("matchLabels") == {"kubernetes.io/metadata.name": "kube-system"}
                    and (peer.get("podSelector") or {}).get("matchLabels") == {"k8s-app": "kube-dns"}
                    for peer in peers
                ) and {("UDP", 53), ("TCP", 53)} <= ports:
                    dns_ok = True
                elif any(x.get("port") == 53 for x in rule.get("ports") or []):
                    errors.append(f"{ns}: {p['metadata']['name']} allows port 53 to something other than CoreDNS")
        if not dns_ok:
            errors.append(f"{ns}: DECLARED requires DNS egress (UDP+TCP 53) to kube-system/k8s-app=kube-dns only")
        allows = [p for p in policies if p not in deny and (p.get("spec") or {}).get("podSelector", (p.get("spec") or {}).get("endpointSelector")) != {}]
        workloads = pod_labels_for_registered(root, ns, errors) + extra_pod_labels(root, ns) + rendered_controllers(root, ns, errors)
        for workload, labels in workloads:
            if not labels:
                errors.append(f"{ns}: {workload} has no pod-template labels; no policy can select it")
                continue
            sel = lambda p: (p.get("spec") or {}).get("podSelector") if p["kind"] == "NetworkPolicy" else (p.get("spec") or {}).get("endpointSelector")
            if not any(selector_matches(sel(p), labels) for p in allows):
                errors.append(f"{ns}: DECLARED requires an allow policy selecting {workload} (labels {labels})")
    return errors


# ------------------------------------------------------------------ admission

ADMISSION_FILE = "kubernetes/cluster/policies/o10-network-policy-deferral.yaml"
VAP_NS = "veridex-o10-deny-namespaced-network-policy"
VAP_CCNP = "veridex-o10-host-only-clusterwide-policy"
VAP_ADMIN = "veridex-o10-deny-admin-network-policy"
CCNP_EXPRESSIONS = [
    "has(object.spec) || (has(object.specs) && size(object.specs) > 0)",
    "!has(object.spec) || (has(object.spec.nodeSelector) && !has(object.spec.endpointSelector))",
    "!has(object.specs) || object.specs.all(s, has(s.nodeSelector) && !has(s.endpointSelector))",
]
# Fields that could narrow or soften a policy or binding. None is allowed.
VAP_FORBIDDEN = {"matchConditions", "paramKind", "variables", "auditAnnotations"}
BINDING_FORBIDDEN = {"paramRef"}


def _norm(expr):
    return " ".join(str(expr).split())


def _rules(vap):
    out = []
    for r in ((vap.get("spec") or {}).get("matchConstraints") or {}).get("resourceRules") or []:
        for g in r.get("apiGroups") or []:
            for res in r.get("resources") or []:
                out.append((g, res, frozenset(r.get("operations") or []), tuple(r.get("apiVersions") or [])))
    return out


def check_admission(root: Path):
    """The O10 admission policies must be present, rendered, and no weaker than
    specified. Removing or relaxing them is an explicit, failing change while
    O10 is active (owner's rule, 2026-09-21)."""
    errors = []
    path = root / ADMISSION_FILE
    if not path.exists():
        return [f"{ADMISSION_FILE} is missing; the O10 admission guard must exist while O10 is active"]
    objs = {}
    for d in load_docs(path):
        for x in flatten(d, ADMISSION_FILE, errors):
            objs[(x.get("kind"), (x.get("metadata") or {}).get("name"))] = x

    def vap(name):
        v = objs.get(("ValidatingAdmissionPolicy", name))
        if not v:
            errors.append(f"ValidatingAdmissionPolicy {name} is missing")
            return None
        spec = v.get("spec") or {}
        if spec.get("failurePolicy") != "Fail":
            errors.append(f"{name}: failurePolicy must be Fail")
        for f in sorted(VAP_FORBIDDEN & set(spec)):
            errors.append(f"{name}: {f} is not allowed; it could narrow the policy")
        mc = spec.get("matchConstraints") or {}
        for f in ("namespaceSelector", "objectSelector", "excludeResourceRules"):
            if mc.get(f):
                errors.append(f"{name}: matchConstraints.{f} is not allowed; it could narrow the policy")
        if mc.get("matchPolicy", "Equivalent") != "Equivalent":
            errors.append(f"{name}: matchPolicy must be Equivalent")
        for g, res, ops, vers in _rules(v):
            if ops != frozenset({"CREATE", "UPDATE"}):
                errors.append(f"{name}: rule {g}/{res} must match exactly CREATE and UPDATE (DELETE stays allowed)")
            if vers != ("*",):
                errors.append(f"{name}: rule {g}/{res} must match apiVersions ['*']")
        return v

    def binding(name):
        b = objs.get(("ValidatingAdmissionPolicyBinding", name))
        if not b:
            errors.append(f"ValidatingAdmissionPolicyBinding {name} is missing")
            return None
        spec = b.get("spec") or {}
        if spec.get("policyName") != name:
            errors.append(f"binding {name}: policyName must be {name}")
        if spec.get("validationActions") != ["Deny"]:
            errors.append(f"binding {name}: validationActions must be exactly [Deny]")
        for f in sorted(BINDING_FORBIDDEN & set(spec)):
            errors.append(f"binding {name}: {f} is not allowed")
        return b

    v = vap(VAP_NS)
    if v:
        got = {(g, r) for g, r, _, _ in _rules(v)}
        if got != {("networking.k8s.io", "networkpolicies"), ("cilium.io", "ciliumnetworkpolicies")}:
            errors.append(f"{VAP_NS}: must match exactly networkpolicies and ciliumnetworkpolicies, found {sorted(got)}")
        if [_norm(x.get("expression")) for x in (v.get("spec") or {}).get("validations") or []] != ["false"]:
            errors.append(f"{VAP_NS}: validations must be exactly one expression 'false'")
    b = binding(VAP_NS)
    if b:
        mr = (b.get("spec") or {}).get("matchResources") or {}
        extra = set(mr) - {"namespaceSelector"}
        if extra:
            errors.append(f"binding {VAP_NS}: matchResources may hold only namespaceSelector, found {sorted(extra)}")
        sel = mr.get("namespaceSelector") or {}
        exprs = sel.get("matchExpressions") or []
        ok = (
            not sel.get("matchLabels") and len(exprs) == 1
            and exprs[0].get("key") == "kubernetes.io/metadata.name"
            and exprs[0].get("operator") == "In"
            and set(exprs[0].get("values") or []) == set(COVERED)
            and len(exprs[0].get("values") or []) == len(COVERED)
        )
        if not ok:
            errors.append(
                f"binding {VAP_NS}: namespaceSelector must be exactly kubernetes.io/metadata.name In {list(COVERED)} "
                "(the immutable name label, never the removable annotation)"
            )

    v = vap(VAP_CCNP)
    if v:
        got = {(g, r) for g, r, _, _ in _rules(v)}
        if got != {("cilium.io", "ciliumclusterwidenetworkpolicies")}:
            errors.append(f"{VAP_CCNP}: must match exactly ciliumclusterwidenetworkpolicies, found {sorted(got)}")
        exprs = [_norm(x.get("expression")) for x in (v.get("spec") or {}).get("validations") or []]
        if exprs != [_norm(e) for e in CCNP_EXPRESSIONS]:
            errors.append(f"{VAP_CCNP}: validations must be exactly the three host-only expressions")
    b = binding(VAP_CCNP)
    if b and (b.get("spec") or {}).get("matchResources"):
        errors.append(f"binding {VAP_CCNP}: matchResources is not allowed; it could narrow the binding")

    v = vap(VAP_ADMIN)
    if v:
        got = {(g, r) for g, r, _, _ in _rules(v)}
        if got != {("policy.networking.k8s.io", "*")}:
            errors.append(f"{VAP_ADMIN}: must match exactly policy.networking.k8s.io/*, found {sorted(got)}")
        if [_norm(x.get("expression")) for x in (v.get("spec") or {}).get("validations") or []] != ["false"]:
            errors.append(f"{VAP_ADMIN}: validations must be exactly one expression 'false'")
    b = binding(VAP_ADMIN)
    if b and (b.get("spec") or {}).get("matchResources"):
        errors.append(f"binding {VAP_ADMIN}: matchResources is not allowed; it could narrow the binding")

    # Within the guard file every object is defined once: the API server keeps
    # the last one applied, so a second, weaker copy would silently win.
    seen_in_file = {}
    for d in load_docs(path):
        for x in flatten(d, ADMISSION_FILE, errors):
            key = (x.get("kind"), (x.get("metadata") or {}).get("name"))
            seen_in_file[key] = seen_in_file.get(key, 0) + 1
    for key, n in sorted(seen_in_file.items(), key=str):
        if n > 1:
            errors.append(f"{ADMISSION_FILE}: {key[0]} {key[1]} is defined {n} times")

    # Across everything any Application renders (review round 3, finding T1):
    # every veridex-o10-* admission object must come from the guard file, be
    # rendered exactly once, by exactly one Application, and that Application
    # must not tolerate live drift.
    sources = {}
    for app_rel, app_name, _, file_rel, d in rendered(
            root, errors, needles=("ValidatingAdmissionPolicy", "veridex-o10")):
        kind = d.get("kind")
        name = (d.get("metadata") or {}).get("name")
        if kind in ("ValidatingAdmissionPolicy", "ValidatingAdmissionPolicyBinding") \
                and isinstance(name, str) and name.startswith("veridex-o10-"):
            sources.setdefault((kind, name), []).append((app_rel, app_name, file_rel))
    wanted = [("ValidatingAdmissionPolicy", n) for n in (VAP_NS, VAP_CCNP, VAP_ADMIN)]
    wanted += [("ValidatingAdmissionPolicyBinding", n) for n in (VAP_NS, VAP_CCNP, VAP_ADMIN)]
    for key in wanted:
        if key in objs and key not in sources:
            errors.append(f"{key[0]} {key[1]} is not rendered by any Application")
    guard_apps = set()
    for key, where in sorted(sources.items(), key=str):
        foreign = [w for w in where if w[2] != ADMISSION_FILE]
        for app_rel, app_name, file_rel in foreign:
            errors.append(
                f"{key[0]} {key[1]} is also defined in {file_rel} (rendered by {app_name}); "
                f"O10 admission objects may be defined only in {ADMISSION_FILE}"
            )
        if len(where) > 1:
            errors.append(f"{key[0]} {key[1]} is rendered {len(where)} times; exactly once is allowed")
        guard_apps.update(w[0] for w in where if w[2] == ADMISSION_FILE)
    apps = dict(applications(root))
    guard_projects = set()
    for app_rel in sorted(guard_apps):
        app = apps.get(app_rel) or {}
        spec = app.get("spec") or {}
        automated = ((spec.get("syncPolicy") or {}).get("automated")) or {}
        if automated.get("selfHeal") is not True:
            errors.append(f"{app_rel} renders the O10 guard and must have syncPolicy.automated.selfHeal: true")
        if automated.get("enabled") is False:
            errors.append(f"{app_rel} renders the O10 guard and must not set syncPolicy.automated.enabled: false")
        if spec.get("ignoreDifferences"):
            errors.append(f"{app_rel} renders the O10 guard and must not set ignoreDifferences")
        guard_projects.add(spec.get("project"))

    # The guard objects themselves carry no Argo CD annotations (compare or
    # sync options could exclude them from diffing or syncing).
    for key, obj in objs.items():
        anns = ((obj.get("metadata") or {}).get("annotations")) or {}
        for a in sorted(anns):
            if a.startswith("argocd.argoproj.io/"):
                errors.append(f"{key[0]} {key[1]}: annotation {a} is not allowed on the O10 guard")

    # Global drift suppression (review round 4, finding U3): argocd-cm can set
    # resource.customizations.ignoreDifferences, resource.exclusions and
    # similar for a whole kind, outside any Application. Nothing in this repo
    # manages argocd-cm; rendering one from Git is refused while O10 is active.
    for _, app_name, dest, file_rel, d in rendered(root, errors):
        if d.get("kind") == "ConfigMap" and (d.get("metadata") or {}).get("name") == "argocd-cm":
            errors.append(
                f"{file_rel}: Application {app_name} renders argocd-cm; Argo CD's global config can "
                "suppress O10 guard drift and must not be managed from Git while O10 is active"
            )

    # A deny sync window on the guard's AppProject stops self-heal.
    for _, proj in applications_and_projects(root):
        if (proj.get("metadata") or {}).get("name") in guard_projects:
            for w in ((proj.get("spec") or {}).get("syncWindows")) or []:
                if w.get("kind") == "deny" or w.get("manualSync") is False:
                    errors.append(
                        f"AppProject {proj['metadata']['name']} has a {w.get('kind')} sync window; "
                        "it can stop the O10 guard's self-heal"
                    )
    return errors


def applications_and_projects(root: Path):
    out = []
    for p in sorted(q for q in (root / "gitops").rglob("*") if q.suffix in {".yaml", ".yml", ".json"}):
        try:
            for d in load_docs(p):
                if d.get("kind") == "AppProject":
                    out.append((p.relative_to(root).as_posix(), d))
        except ValueError:
            continue
    return out


def check_annotations(root: Path):
    errors = []
    for ns in COVERED:
        f = root / ACTIVE_NS_DIR / f"{ns}.yaml"
        if not f.exists():
            errors.append(f"{ns}: not an active namespace ({f.relative_to(root).as_posix()} missing)")
            continue
        anns = ((load_docs(f)[0].get("metadata") or {}).get("annotations")) or {}
        if anns.get(ANNOTATION[0]) != ANNOTATION[1]:
            errors.append(f"{ns}: namespace must carry {ANNOTATION[0]}: {ANNOTATION[1]} while O10 is active")
    return errors


def validate(root: Path, now: dt.datetime | None = None):
    now = now or dt.datetime.now(dt.timezone.utc)
    active, _, errors = o10_state(root, now)
    if not active:
        return errors
    return errors + check_annotations(root) + check_admission(root) + check_declared(root) + check_not_enforced(root)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".")
    ap.add_argument("--now", help="override the clock (ISO 8601, Z) for testing")
    args = ap.parse_args()
    now = dt.datetime.strptime(args.now, "%Y-%m-%dT%H:%M:%SZ").replace(tzinfo=dt.timezone.utc) if args.now else None
    root = Path(args.root).resolve()
    errors = validate(root, now)
    active, expiry, _ = o10_state(root, now or dt.datetime.now(dt.timezone.utc))
    if errors:
        for e in errors:
            print(f"ERROR: {e}")
        print(f"{len(errors)} O10 violation(s).")
        return 1
    if active:
        print(f"O10 active until {expiry.isoformat()}: {len(COVERED)} namespaces DECLARED=true ENFORCED=false.")
    else:
        print("O10 not active (closed or Gate 33 closed); nothing to enforce.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
