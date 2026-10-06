#!/usr/bin/env python3
"""Binding lint for Traefik ForwardAuth (unit 52 D5, plan EG6).

The binding contract is docs/architecture/forwardauth-binding.md ("Middleware
contract"); tests/forwardauth/ is its tested form (D3, proved by D4). This
lint keeps every manifest in kubernetes/, gitops/ and tests/forwardauth/ to
that contract, so a later route (unit 98) cannot weaken it unnoticed.

Fails on:
  - Traefik's watch list (daemonset.yaml) including veridex-auth: Traefik's
    ClusterRole can read Secrets everywhere and it loads those of the
    namespaces it watches (D1, FA-TM-11);
  - the internal `probe` entrypoint published on a host port;
  - any Middleware with forwardAuth that differs from the contract in any
    field (address, trustForwardHeader, preserveRequestMethod,
    maxResponseBodySize, the exact authRequestHeaders and authResponseHeaders,
    or anything extra such as authResponseHeadersRegex);
  - a Middleware named strip-identity-headers that differs from the contract;
  - an IngressRoute without entryPoints;
  - a route that uses a forwardAuth Middleware without strip-identity-headers
    immediately before it, or that refers to either across namespaces, or to
    one that does not exist;
  - a route in veridex-policy-test on any entrypoint but `probe`, or a route
    elsewhere on `probe`;
  - a deployed copy of the tested probe objects (anywhere outside tests/)
    that differs from tests/forwardauth/, or a partial copy.

And it closes ways around those checks:
  - a `chain` Middleware wrapping ForwardAuth or the strip (it would hide
    their order from the route check);
  - the legacy traefik.containo.us API group (not scanned as traefik.io);
  - a kustomization patch against a Middleware or IngressRoute (it would
    change the contract after this lint read the files);
  - Traefik's kubernetesingress or kubernetesgateway provider (routes from
    objects this lint does not read).

    python3 scripts/lint-forwardauth-bindings.py [--root PATH]
"""

from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
DAEMONSET = Path("kubernetes/infrastructure/ingress/daemonset.yaml")
TESTED = Path("tests/forwardauth")
SCANNED = ("kubernetes", "gitops", "tests/forwardauth")
PROBE_NS = "veridex-policy-test"
FORBIDDEN_WATCH = {"veridex-auth"}

STRIP_NAME = "strip-identity-headers"
STRIP_SPEC = {"headers": {"customRequestHeaders": {
    "X-User-ID": "", "X-Tenant-ID": "", "X-Roles": "", "X-PII-Clearance": "",
    "X_User_ID": "", "X_Tenant_ID": "", "X_Roles": "", "X_PII_Clearance": "",
}}}
FORWARDAUTH_SPEC = {
    "address": "http://auth-service.veridex-auth.svc.cluster.local:8080/v1/auth/forward",
    "trustForwardHeader": False,
    "preserveRequestMethod": False,
    "maxResponseBodySize": 4096,
    "authRequestHeaders": ["Authorization", "X-Request-ID"],
    "authResponseHeaders": ["X-User-ID", "X-Tenant-ID", "X-Roles", "X-PII-Clearance", "X-Request-ID"],
}
# Fields a deployed probe copy may differ in from the tested one. None today:
# D7 deploys the tested manifests as they are.
ALLOWED_PROBE_DIFFERENCES: set[tuple[str, ...]] = set()


def load(root: Path) -> tuple[list[tuple[Path, dict]], list[str]]:
    """Every Traefik-related document under the scanned trees."""
    docs, errors = [], []
    for top in SCANNED:
        base = root / top
        if not base.is_dir():
            continue
        for path in sorted(base.rglob("*.y*ml")):
            if path.name.endswith((".enc.yaml", ".enc.yml")) or path.name == "crds.yaml":
                continue
            text = path.read_text(encoding="utf-8")
            if "traefik.containo.us" in text:
                errors.append(f"{path.relative_to(root)}: uses the legacy traefik.containo.us API group; use traefik.io")
            if "traefik.io/" not in text:
                continue
            try:
                for doc in yaml.safe_load_all(text):
                    if isinstance(doc, dict):
                        docs.append((path.relative_to(root), doc))
            except yaml.YAMLError as exc:
                errors.append(f"{path.relative_to(root)}: cannot parse: {exc}")
    return docs, errors


def key(doc: dict) -> tuple[str, str, str]:
    meta = doc.get("metadata") or {}
    return doc.get("kind", ""), meta.get("namespace", ""), meta.get("name", "")


def check_daemonset(root: Path) -> list[str]:
    path = root / DAEMONSET
    if not path.is_file():
        return [f"{DAEMONSET}: missing"]
    errors = []
    text = path.read_text(encoding="utf-8")
    m = re.search(r"--providers\.kubernetescrd\.namespaces=(\S+)", text)
    if not m:
        errors.append(f"{DAEMONSET}: no --providers.kubernetescrd.namespaces; Traefik would watch every namespace")
    else:
        watched = set(m.group(1).split(","))
        for ns in sorted(watched & FORBIDDEN_WATCH):
            errors.append(f"{DAEMONSET}: Traefik watches {ns}; it must never load auth-service's secrets")
    for provider in ("kubernetesingress", "kubernetesgateway"):
        if re.search(rf"--providers\.{provider}\b", text):
            errors.append(f"{DAEMONSET}: the {provider} provider is enabled; its routes bypass this lint (extend it first)")
    for doc in yaml.safe_load_all(text):
        if not isinstance(doc, dict) or doc.get("kind") != "DaemonSet":
            continue
        for c in doc["spec"]["template"]["spec"].get("containers", []):
            probe_port = next((a.split(":")[-1] for a in c.get("args", []) if a.startswith("--entrypoints.probe.address=")), None)
            for p in c.get("ports", []):
                if p.get("hostPort") and (p.get("name") == "probe" or str(p.get("containerPort")) == probe_port):
                    errors.append(f"{DAEMONSET}: the internal probe entrypoint is published on host port {p['hostPort']}")
    return errors


def check_middlewares(docs: list[tuple[Path, dict]]) -> tuple[list[str], dict[tuple[str, str], dict]]:
    errors, index = [], {}
    for path, doc in docs:
        if doc.get("kind") != "Middleware":
            continue
        _, ns, name = key(doc)
        index[(ns, name)] = doc
        spec = doc.get("spec") or {}
        if "forwardAuth" in spec:
            fa = spec["forwardAuth"]
            if fa != FORWARDAUTH_SPEC:
                extra = sorted(set(fa) - set(FORWARDAUTH_SPEC))
                wrong = sorted(k for k in FORWARDAUTH_SPEC if fa.get(k) != FORWARDAUTH_SPEC[k])
                errors.append(f"{path}: Middleware {ns}/{name} forwardAuth differs from the contract"
                              f" (wrong or missing: {wrong}; extra: {extra})")
            if set(spec) != {"forwardAuth"}:
                errors.append(f"{path}: Middleware {ns}/{name} combines forwardAuth with {sorted(set(spec) - {'forwardAuth'})}")
        if "chain" in spec:
            members = {m.get("name") for m in (spec["chain"] or {}).get("middlewares") or []}
            if members & {STRIP_NAME, "forwardauth"}:
                errors.append(f"{path}: Middleware {ns}/{name} wraps {sorted(members & {STRIP_NAME, 'forwardauth'})} in a chain; list them on the route")
        if name == STRIP_NAME and spec != STRIP_SPEC:
            errors.append(f"{path}: Middleware {ns}/{STRIP_NAME} differs from the contract")
    return errors, index


def check_routes(docs: list[tuple[Path, dict]], middlewares: dict[tuple[str, str], dict]) -> list[str]:
    errors = []
    for path, doc in docs:
        if doc.get("kind") != "IngressRoute":
            continue
        _, ns, name = key(doc)
        spec = doc.get("spec") or {}
        eps = spec.get("entryPoints") or []
        if not eps:
            errors.append(f"{path}: IngressRoute {ns}/{name} has no entryPoints, so it would answer on every entrypoint")
        if ns == PROBE_NS and eps != ["probe"]:
            errors.append(f"{path}: IngressRoute {ns}/{name} is in {PROBE_NS} but on {eps}; only the internal `probe` entrypoint is allowed")
        if ns != PROBE_NS and "probe" in eps:
            errors.append(f"{path}: IngressRoute {ns}/{name} uses the internal `probe` entrypoint outside {PROBE_NS}")
        for i, route in enumerate(spec.get("routes") or []):
            refs = route.get("middlewares") or []
            names = [r.get("name", "") for r in refs]
            for r in refs:
                if r.get("namespace", ns) != ns and (r.get("name") in (STRIP_NAME, "forwardauth")
                                                     or "forwardAuth" in (middlewares.get((r.get("namespace"), r.get("name"))) or {}).get("spec", {})):
                    errors.append(f"{path}: IngressRoute {ns}/{name} route {i} refers to {r.get('namespace')}/{r.get('name')} across namespaces")
            for j, n in enumerate(names):
                target = middlewares.get((ns, n))
                is_fa = n == "forwardauth" or (target is not None and "forwardAuth" in (target.get("spec") or {}))
                if not is_fa:
                    continue
                if target is None:
                    errors.append(f"{path}: IngressRoute {ns}/{name} route {i} uses Middleware {ns}/{n}, which no manifest defines")
                if j == 0 or names[j - 1] != STRIP_NAME:
                    errors.append(f"{path}: IngressRoute {ns}/{name} route {i} uses ForwardAuth without {STRIP_NAME} immediately before it (order: {names})")
                elif (ns, STRIP_NAME) not in middlewares:
                    errors.append(f"{path}: IngressRoute {ns}/{name} route {i} uses {ns}/{STRIP_NAME}, which no manifest defines")
    return errors


def diff_paths(a, b, prefix=()) -> list[tuple[str, ...]]:
    if isinstance(a, dict) and isinstance(b, dict):
        out = []
        for k in sorted(set(a) | set(b), key=str):
            out += diff_paths(a.get(k), b.get(k), prefix + (str(k),))
        return out
    return [] if a == b else [prefix]


def check_probe_copy(root: Path, docs: list[tuple[Path, dict]]) -> list[str]:
    tested, deployed = {}, {}
    for path, doc in docs:
        target = tested if path.parts[:2] == TESTED.parts else deployed
        target[key(doc)] = (path, doc)
    # Non-Traefik objects of the probe (Deployment, Service, NetworkPolicy)
    # live in the same tested files; load those too.
    for f in sorted((root / TESTED).glob("*.y*ml")):
        for doc in yaml.safe_load_all(f.read_text(encoding="utf-8")):
            if isinstance(doc, dict):
                tested.setdefault(key(doc), (f.relative_to(root), doc))
    if not tested:
        return [f"{TESTED}: no tested binding manifests"]
    for top in ("kubernetes", "gitops"):
        base = root / top
        if not base.is_dir():
            continue
        for path in sorted(base.rglob("*.y*ml")):
            if path.name.endswith((".enc.yaml", ".enc.yml")) or path.name == "crds.yaml":
                continue
            text = path.read_text(encoding="utf-8")
            if "forwardauth-probe" not in text and STRIP_NAME not in text:
                continue
            for doc in yaml.safe_load_all(text):
                if isinstance(doc, dict) and key(doc) in tested:
                    deployed[key(doc)] = (path.relative_to(root), doc)
    errors = []
    present = [k for k in tested if k in deployed]
    if present and len(present) != len(tested):
        missing = sorted("/".join(k) for k in tested if k not in deployed)
        errors.append(f"partial deployment of the tested probe: missing {missing}")
    for k in present:
        dpath, ddoc = deployed[k]
        bad = [p for p in diff_paths(tested[k][1], ddoc) if p not in ALLOWED_PROBE_DIFFERENCES]
        if bad:
            errors.append(f"{dpath}: {'/'.join(k)} differs from the tested {tested[k][0]} at {['.'.join(p) for p in bad]}")
    return errors


def check_kustomize_patches(root: Path) -> list[str]:
    errors = []
    kinds = ("Middleware", "IngressRoute")
    for top in ("kubernetes", "gitops"):
        base = root / top
        if not base.is_dir():
            continue
        for kfile in sorted(base.rglob("kustomization.y*ml")):
            try:
                k = yaml.safe_load(kfile.read_text(encoding="utf-8")) or {}
            except yaml.YAMLError:
                continue
            entries = []
            for field in ("patches", "patchesStrategicMerge", "patchesJson6902"):
                entries += [(field, e) for e in (k.get(field) or [])]
            for field, e in entries:
                hit = False
                if isinstance(e, dict):
                    hit = (e.get("target") or {}).get("kind") in kinds or any(f"kind: {x}" in str(e.get("patch", "")) for x in kinds)
                    ref = e.get("path")
                else:
                    ref = e
                if not hit and isinstance(ref, str) and (kfile.parent / ref).is_file():
                    hit = any(f"kind: {x}" in (kfile.parent / ref).read_text(encoding="utf-8") for x in kinds)
                if hit:
                    errors.append(f"{kfile.relative_to(root)}: {field} patches a Traefik Middleware or IngressRoute; edit the manifest instead")
    return errors


def check(root: Path) -> list[str]:
    docs, errors = load(root)
    errors += check_kustomize_patches(root)
    errors += check_daemonset(root)
    mw_errors, middlewares = check_middlewares(docs)
    errors += mw_errors
    errors += check_routes(docs, middlewares)
    errors += check_probe_copy(root, docs)
    return errors


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", type=Path, default=ROOT)
    root = ap.parse_args().root.resolve()
    errors = check(root)
    if errors:
        print("ForwardAuth binding lint failed:", file=sys.stderr)
        for e in errors:
            print(f"  - {e}", file=sys.stderr)
        return 1
    print("ForwardAuth binding lint passed.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
