#!/usr/bin/env python3
"""Verify the Unit 15 SOPS declaration and, optionally, its live state.

Static mode is read-only and needs PyYAML. Live mode uses read-only kubectl
requests and writes sanitized Markdown evidence when --output is supplied.
It never reads Secret objects or private-key files.
"""
from __future__ import annotations

import argparse
import datetime as dt
import json
import subprocess
import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
APP_PATH = Path("gitops/infrastructure/sops-age-validation.yaml")
SOURCE = Path("kubernetes/cluster/sops-age-validation")
PROJECT_PATH = Path("gitops/projects/veridex.yaml")
KSOPS_PLUGIN = {"name": "ksops"}
DESTINATION_SERVER = "https://kubernetes.default.svc"
# The libyaml loader is the same safe grammar, about ten times faster; PyYAML wheels ship it.
_BASE_LOADER = getattr(yaml, "CSafeLoader", yaml.SafeLoader)


class _StrictLoader(_BASE_LOADER):
    """Safe loader that rejects a repeated mapping key.

    PyYAML keeps the last value of a repeated key; other parsers (Argo CD's, kustomize's) may keep the first or
    refuse the file. A manifest that reads differently to the verifier and to Argo CD is a bypass, so it fails.
    """


def _construct_unique_mapping(loader, node, deep=False):
    seen = set()
    for key_node, _value_node in node.value:
        key = loader.construct_object(key_node, deep=True)
        try:
            hash(key)
        except TypeError:
            continue
        if key in seen:
            raise yaml.constructor.ConstructorError(None, None, f"duplicate key {key!r}", key_node.start_mark)
        seen.add(key)
    return yaml.SafeLoader.construct_mapping(loader, node, deep)


_StrictLoader.add_constructor(yaml.resolver.BaseResolver.DEFAULT_MAPPING_TAG, _construct_unique_mapping)
_YAML_LOADER = _StrictLoader


def _reject_duplicate_json_keys(pairs):
    keys = [k for k, _ in pairs]
    if len(keys) != len(set(keys)):
        raise ValueError("duplicate key")
    return dict(pairs)
FUNCTION_ANNOTATION = "config.kubernetes.io/function"
MANIFEST_SUFFIXES = (".yaml", ".yml", ".json")
# Argo CD evaluates these in a directory source; they cannot be reviewed as YAML, so any one under a
# scanned root fails the check (a jsonnet file could emit an Application the scan never sees).
JSONNET_SUFFIXES = (".jsonnet", ".libsonnet")
# Files that make Argo CD render a directory with something other than plain manifests.
RENDER_FILE_NAMES = ("kustomization.yaml", "kustomization.yml", "kustomization", "chart.yaml")
KSOPS_GENERATOR_FIELDS = {"apiVersion", "kind", "metadata", "files"}
# The only top-level kustomization keys a ksops tree may use: exactly the set the 13 reviewed trees use today
# (surveyed 2026-10-09). It is an allowlist, not a denylist: patches, replacements, namePrefix, secretGenerator,
# the other builtin transformers and anything added by a later kustomize release are rejected until reviewed,
# because the sidecar runs kustomize with --enable-alpha-plugins --enable-exec and a transformer can copy or move
# the decrypted Secret.
KUSTOMIZE_ALLOWED_KEYS = frozenset({"apiVersion", "kind", "resources", "generators", "namespace", "commonAnnotations", "labels"})
# The only kustomization `labels` entry any ksops tree uses (surveyed 2026-10-09). `includeSelectors: false` matters: true
# would rewrite selectors, and `fields` or `includeTemplates` would widen what a label touches.
KUSTOMIZE_ALLOWED_LABELS = [{"pairs": {"app.kubernetes.io/part-of": "veridex"}, "includeSelectors": False}]
# commonAnnotations may carry only an Argo CD sync wave. Any other annotation can change how Argo CD syncs or prunes a
# resource (sync-options, hook, compare-options), so none is allowed in a ksops tree.
KUSTOMIZE_ALLOWED_ANNOTATIONS = frozenset({"argocd.argoproj.io/sync-wave"})
# The Application object itself. Everything the 13 reviewed Applications use, and nothing else: the shape check used to bind
# only source, project and destination.namespace, so destination.server or .name, the Application's own namespace, annotations,
# finalizers and sync policy could change without a failure.
APPLICATION_TOP_KEYS = frozenset({"apiVersion", "kind", "metadata", "spec"})
APPLICATION_METADATA_KEYS = frozenset({"name", "namespace", "annotations", "finalizers"})
APPLICATION_ANNOTATIONS = frozenset({"argocd.argoproj.io/sync-wave"})
APPLICATION_FINALIZERS = ["resources-finalizer.argocd.argoproj.io"]
# Only these Applications carry the finalizer; none other may (a finalizer turns deleting the Application into a cascade delete
# of what it manages, which for cert-manager-credentials would delete the live Route53 Secret).
APPLICATIONS_WITH_FINALIZER = frozenset({"sops-age-validation"})
APPLICATION_SPEC_KEYS = frozenset({"project", "source", "destination", "syncPolicy", "ignoreDifferences"})
APPLICATION_SYNC_KEYS = frozenset({"automated", "retry", "syncOptions"})
APPLICATION_SYNC_OPTIONS = frozenset({"CreateNamespace=false", "RespectIgnoreDifferences=true"})
APPLICATION_RETRY = {"limit": 5, "backoff": {"duration": "15s", "factor": 2, "maxDuration": "3m"}}
# The one reviewed ignoreDifferences block: auth-service's replica count (an HPA owns it). Any other Application, or any other
# content, hides drift and fails.
APPLICATION_IGNORE_DIFFERENCES = {
    "auth-service": [{"group": "apps", "kind": "Deployment", "name": "auth-service", "jsonPointers": ["/spec/replicas"]}],
}
# Function annotations kyaml honours, beyond the one the generator uses.
FUNCTION_MARKERS = (FUNCTION_ANNOTATION, "config.k8s.io/function", "configFn")
# The exact set of Argo CD Applications permitted to render through the ksops
# config-management plugin. ksops is the only path by which an Application makes
# argocd-repo-server decrypt with the cluster age key, so adding an entry is a
# security review, not a convenience edit. Each key is (manifest path, name) and
# each value is the reviewed shape (source path, destination namespace): the
# verifier requires the Application to match it exactly -- one source, this
# repository, targetRevision main, plugin exactly {"name": "ksops"}, project
# veridex -- and checks the tree it renders (see check_ksops_trees).
#
# Entries up to auth-service were reviewed on 2026-09-22 and later for the same
# controls: plugin exactly {"name": "ksops"} with no env or parameters; project
# veridex; a ksops-generator.yaml requesting only the ksops executable; and
# generator inputs that are existing .enc.yaml files sealed to both .sops.yaml
# recipients with only encrypted values. The two veridex-workers entries were
# reviewed by an independent reviewer on 2026-10-09
# (docs/evidence/unit-15/d8-review-verdict-2026-10-09.md, ledger O46).
KSOPS_SHAPE = {
    ("gitops/infrastructure/sops-age-validation.yaml", "sops-age-validation"): ("kubernetes/cluster/sops-age-validation", "veridex-policy-test"),
    ("gitops/platform/cnpg/cluster.yaml", "main-cnpg"): ("kubernetes/platform/databases/cluster", "veridex-database"),
    ("gitops/platform/minio/application.yaml", "minio"): ("kubernetes/platform/object-storage", "veridex-object"),
    # nats (Gate 14) was reviewed on 2026-09-23 against the same controls. Inputs:
    # nats-users, nats-jetstream-credentials and ghcr-pull.
    ("gitops/platform/nats/application.yaml", "nats"): ("kubernetes/platform/messaging/nats", "veridex-messaging"),
    # redis-cache (Gate 14) was reviewed the same day. Inputs: redis-cache-users
    # and ghcr-pull.
    ("gitops/platform/redis/application.yaml", "redis-cache"): ("kubernetes/platform/cache/redis", "veridex-derived"),
    # Gate 14, O12: Temporal's dedicated CNPG Cluster. Same reviewed shape as
    # main-cnpg; one input, temporal-credentials.enc.yaml, test-only-O10.
    ("gitops/platform/cnpg/temporal-cluster.yaml", "temporal-cnpg"): ("kubernetes/platform/databases/temporal", "veridex-database"),
    # Gate 14, O12: Temporal Server. Same reviewed shape; three generators in
    # three resource directories, one input each: db-credentials/
    # (temporal-db-credentials), ui-basic-auth/ (temporal-ui-basic-auth) and
    # web-ghcr-pull/ (temporal-web-ghcr-pull).
    ("gitops/platform/temporal/application.yaml", "temporal"): ("kubernetes/platform/workflow/temporal", "veridex-messaging"),
    # P1 receiver (PR #188): Alertmanager's Grafana IRM webhook URL. One
    # input, alertmanager-irm-webhook.enc.yaml, produced by irm-bootstrap.yml.
    ("gitops/infrastructure/monitoring/monitoring-app.yaml", "monitoring"): ("kubernetes/infrastructure/monitoring", "monitoring"),
    # Unit 51, O15: auth-service's CNPG Cluster and Redis in veridex-auth.
    # Reviewed 2026-09-25 against the same controls. Inputs, each sealed to
    # both .sops.yaml recipients with a MAC and no plaintext value:
    # auth-cnpg-b2-writer.enc.yaml, auth-db-owner-credentials.enc.yaml and
    # auth-db-app-credentials.enc.yaml (auth-cnpg); auth-redis-users.enc.yaml
    # (auth-redis). Generated by scripts/new-auth-secrets.py or
    # scripts/New-AuthCnpgB2Writer.ps1 and registered in the secret register.
    ("gitops/platform/cnpg/auth-cluster.yaml", "auth-cnpg"): ("kubernetes/platform/databases/auth", "veridex-auth"),
    ("gitops/platform/redis/auth-redis.yaml", "auth-redis"): ("kubernetes/platform/cache/auth-redis", "veridex-auth"),
    # Unit 51 stage 2b, O15: auth-service itself. Same controls; twelve inputs,
    # registered in the secret register: auth-db-credentials,
    # auth-redis-credentials, auth-audit-key, auth-jwt-signing-key,
    # auth-mfa-key, auth-sso-key, auth-internal-service-key,
    # auth-rag-orchestrator-internal-key, auth-db-app-url, audit-worm-writer
    # and audit-worm-reader (each register entry names its generator), plus
    # ghcr-pull from scripts/new-ghcr-pull-secret.py.
    ("gitops/applications/auth-service.yaml", "auth-service"): ("kubernetes/applications/auth-service", "veridex-auth"),
    # Unit 66 T0, O21, reviewed 2026-10-09 (D8): the Temporal worker host in
    # veridex-workers. One input, ghcr-pull.enc.yaml, the image pull token for
    # the private worker image. It is the same classic token as the other
    # ghcr-pull Secrets and so can read every private package of its account.
    ("gitops/applications/temporal-workers.yaml", "temporal-workers"): ("kubernetes/applications/temporal-workers", "veridex-workers"),
    # Wave 5, reviewed 2026-10-09 (D8): the NATS dead-letter mover in
    # veridex-workers. One input, nats-jetstream-credentials.enc.yaml, the
    # deadletter-mover NATS password. Cross-Application dependency: the mover's
    # ServiceAccount pulls its image with the ghcr-pull Secret that
    # temporal-workers renders, so removing that input stops the mover's next
    # image pull.
    ("gitops/applications/temporal-nats-workers.yaml", "temporal-nats-workers"): ("kubernetes/applications/temporal-nats-workers", "veridex-workers"),
    # Unit 15 D6, 2026-10-10 owner decision: the Route 53 DNS-01 credential for cert-manager's ClusterIssuers.
    # One input, route53-credentials.enc.yaml (a NEW AWS access key of IAM user veridex-cert-manager-dns01, scoped
    # by docs/security/route53-iam-policy.json to TXT changes on the ACME challenge records of one hosted zone).
    # A separate Application so the cert-manager Application (plain directory, 1 MB of CRDs, ServerSideApply) is
    # untouched. Reviewed by: see docs/evidence/unit-15/ once the independent review of the D6 PR is saved.
    ("gitops/infrastructure/cert-manager-credentials.yaml", "cert-manager-credentials"): ("kubernetes/infrastructure/cert-manager-credentials", "cert-manager"),
}
KSOPS_APPLICATIONS = frozenset(KSOPS_SHAPE)
EXPECTED_NODES = {
    "veridex-agent-1", "veridex-agent-2", "veridex-server-1",
    "veridex-server-2", "veridex-server-3",
}


class Checks:
    def __init__(self) -> None:
        self.items: list[tuple[str, bool, str]] = []

    def add(self, name: str, ok: bool, detail: str = "") -> None:
        self.items.append((name, ok, detail))
        print(f"{'PASS' if ok else 'FAIL'}  {name}" + (f" -- {detail}" if detail else ""))

    @property
    def failed(self) -> bool:
        return any(not ok for _, ok, _ in self.items)


def one(path: Path) -> dict:
    docs = [d for d in yaml.load_all((ROOT / path).read_text(encoding="utf-8"), Loader=_YAML_LOADER) if isinstance(d, dict)]
    if len(docs) != 1:
        raise ValueError(f"{path} must contain exactly one document")
    return docs[0]


class Discovery:
    """What discover_ksops found: the ksops-enabled Applications and every reason to distrust the scan."""

    def __init__(self) -> None:
        self.apps: dict = {}  # (manifest path, name) -> Application document (ksops-enabled only)
        self.all_apps: dict = {}  # every Application under gitops/
        self.errors: list = []


def _load_documents(path: Path, errors: list, label: str | None = None) -> list:
    """Parse a manifest file, failing closed: an unparseable file is an error, never skipped."""
    try:
        text = path.read_text(encoding="utf-8")
        docs = [json.loads(text, object_pairs_hook=_reject_duplicate_json_keys)] if path.suffix == ".json" else list(yaml.load_all(text, Loader=_YAML_LOADER))
    except Exception as exc:  # noqa: BLE001 -- anything unreadable must fail the check
        errors.append(f"{label or path.as_posix()}: unparseable ({type(exc).__name__})")
        return []
    return [d for d in docs if d is not None]


def _flatten(doc, where: str, errors: list, depth: int = 0):
    """Yield the objects in a document, unwrapping kind: List and any *List wrapper."""
    if isinstance(doc, dict) and isinstance(doc.get("kind"), str) and doc["kind"].endswith("List") and "items" in doc:
        if depth > 8 or not isinstance(doc["items"], list):
            errors.append(f"{where}: unusable List")
            return
        for item in doc["items"]:
            yield from _flatten(item, where, errors, depth + 1)
    elif isinstance(doc, dict):
        yield doc
    else:
        errors.append(f"{where}: a top-level {type(doc).__name__} document is not a manifest (fail closed)")


def _sources(spec: dict) -> list[dict]:
    return [s for s in [spec.get("source")] + list(spec.get("sources") or []) if isinstance(s, dict)]


def _selects_ksops(source: dict) -> bool:
    """True when a source can reach the ksops plugin: named, templated, or left to auto-discovery."""
    if "plugin" not in source:
        return False
    plugin = source["plugin"]
    if not isinstance(plugin, dict):
        return True
    name = plugin.get("name")
    return name in (None, "") or name == "ksops" or "{{" in str(name)


def _ksops_specs(doc: dict) -> list[dict]:
    """The Application specs a document declares: its own, or an ApplicationSet's template."""
    if doc.get("kind") == "Application":
        return [doc.get("spec") or {}]
    if doc.get("kind") == "ApplicationSet":
        return [((doc.get("spec") or {}).get("template") or {}).get("spec") or {}]
    return []


def discover_ksops(root: Path) -> Discovery:
    """Find every route to the ksops plugin in the files Argo CD would apply.

    Scans .yaml, .yml and .json under gitops/ and kubernetes/, unwraps List objects,
    and fails closed on anything it cannot vouch for: an unparseable file, any
    ApplicationSet, an Application rendered outside gitops/ (for example by another
    Application), a duplicate (file, name), or an Application whose source is not
    the root gitops/ directory or a kubernetes/ directory.
    """
    found = Discovery()
    for top in ("gitops", "kubernetes"):
        base = root / top
        if not base.is_dir():
            found.errors.append(f"{top}/ is missing")
            continue
        for path in sorted(base.rglob("*")):
            rel = path.relative_to(root).as_posix()
            if path.is_symlink():
                found.errors.append(f"{rel}: a symlink is not reviewable (fail closed); the scan and Argo CD may follow it differently")
            if not path.is_file():
                continue
            if path.suffix.lower() in JSONNET_SUFFIXES:
                found.errors.append(f"{rel}: a jsonnet file is not reviewable (fail closed)")
            if top == "gitops" and path.name.lower() in RENDER_FILE_NAMES:
                found.errors.append(f"{rel}: gitops/ must stay plain manifests; a kustomization or chart there would let it rewrite Applications (fail closed)")
        for path in sorted(p for p in base.rglob("*") if p.suffix.lower() in MANIFEST_SUFFIXES and p.is_file()):
            rel = path.relative_to(root).as_posix()
            for doc in (d for raw in _load_documents(path, found.errors, rel) for d in _flatten(raw, rel, found.errors)):
                kind = doc.get("kind")
                name = str((doc.get("metadata") or {}).get("name"))
                if kind == "ApplicationSet":
                    found.errors.append(f"{rel}: ApplicationSet {name} is not reviewed (fail closed)")
                if kind not in ("Application", "ApplicationSet"):
                    continue
                if kind == "Application" and top != "gitops":
                    found.errors.append(f"{rel}: Application {name} is declared outside gitops/ (fail closed)")
                    continue
                specs = _ksops_specs(doc)
                if kind == "Application":
                    found.all_apps[(rel, name)] = doc
                    for src in _sources(specs[0]):
                        spath = str(src.get("path", ""))
                        if spath != "gitops" and not spath.startswith("kubernetes/"):
                            found.errors.append(f"{rel}: Application {name} renders from {spath!r}, outside kubernetes/ and the root gitops/ (fail closed)")
                if any(_selects_ksops(src) for spec in specs for src in _sources(spec)):
                    if (rel, name) in found.apps:
                        found.errors.append(f"{rel}: more than one ksops Application named {name}")
                    found.apps[(rel, name)] = doc
    return found


def check_application_graphs(root: Path, discovery: Discovery) -> list[str]:
    """Every kustomization reachable from ANY Application (ksops or not) stays inside kubernetes/.

    Discovery scans gitops/ and kubernetes/. A kustomization under kubernetes/ could still name a base
    elsewhere in the repository, and that base could hold an Application the scan never read. So each
    reachable resource, base or component must exist, be a local path under kubernetes/, and be a
    manifest file or a directory; a remote or scp-style reference is an error.
    """
    errors: list[str] = []
    kroot = (root / "kubernetes").resolve()
    seen: set[Path] = set()

    def rel(p: Path) -> str:
        try:
            return p.relative_to(root.resolve()).as_posix()
        except ValueError:
            return p.as_posix()

    def walk(directory: Path) -> None:
        directory = directory.resolve()
        if directory in seen:
            return
        seen.add(directory)
        kfile = next((directory / n for n in ("kustomization.yaml", "kustomization.yml", "Kustomization") if (directory / n).is_file()), None)
        if kfile is None:
            return
        docs = _load_documents(kfile, errors, rel(kfile))
        kustomization = docs[0] if docs and isinstance(docs[0], dict) else {}
        for key in ("resources", "bases", "components"):
            for entry in kustomization.get(key) or []:
                target = (directory / entry).resolve() if isinstance(entry, str) and "://" not in entry and not entry.startswith(("github.com", "git@")) else None
                if target is None or not target.exists():
                    errors.append(f"{rel(kfile)}: {key} entry {entry!r} is remote, unusable or missing (fail closed)")
                elif not target.is_relative_to(kroot):
                    errors.append(f"{rel(kfile)}: {key} entry {entry!r} leaves kubernetes/, where discovery cannot see what it holds (fail closed)")
                elif target.is_dir():
                    walk(target)
                elif target.suffix.lower() not in MANIFEST_SUFFIXES:
                    errors.append(f"{rel(kfile)}: {key} entry {entry!r} is not a scanned manifest file (fail closed)")

    for (where, name), doc in sorted(discovery.all_apps.items()):
        for src in _sources(doc.get("spec") or {}):
            path = str(src.get("path", ""))
            if path.startswith("kubernetes/"):
                walk(root / path)
    return errors


def ksops_applications(root: Path) -> set[tuple[str, str]]:
    """Every (manifest path, name) that renders through ksops."""
    return set(discover_ksops(root).apps)


def ksops_allowlist_diff(found: set[tuple[str, str]], allowed: frozenset = KSOPS_APPLICATIONS) -> tuple[list, list]:
    """(unexpected, missing), each sorted. The control holds only if both are empty."""
    return sorted(set(found) - allowed), sorted(allowed - set(found))


def ksops_recipients(root: Path) -> set[str]:
    rule = yaml.load((root / ".sops.yaml").read_text(encoding="utf-8"), Loader=_YAML_LOADER)["creation_rules"][0]
    return {x.strip() for x in rule["age"].split(",")}


def check_application_fields(key: tuple, app: dict, namespace: str) -> list[str]:
    """Bind every field of a reviewed Application, not only its source."""
    errors: list[str] = []
    where = key[0]
    name = key[1]
    metadata = app.get("metadata") or {}
    spec = app.get("spec") or {}
    for extra in sorted(set(app) - APPLICATION_TOP_KEYS):
        errors.append(f"{where}: unreviewed top-level key {extra!r}")
    for extra in sorted(set(metadata) - APPLICATION_METADATA_KEYS):
        errors.append(f"{where}: unreviewed metadata key {extra!r}")
    if metadata.get("namespace") != "argocd":
        errors.append(f"{where}: metadata.namespace must be argocd")
    annotations = metadata.get("annotations") or {}
    if not isinstance(annotations, dict) or set(annotations) - APPLICATION_ANNOTATIONS:
        errors.append(f"{where}: only {sorted(APPLICATION_ANNOTATIONS)} is allowed in metadata.annotations")
    if name in APPLICATIONS_WITH_FINALIZER:
        if metadata.get("finalizers") != APPLICATION_FINALIZERS:
            errors.append(f"{where}: metadata.finalizers must be exactly {APPLICATION_FINALIZERS}")
    elif "finalizers" in metadata:
        errors.append(f"{where}: this Application must not carry a finalizer")
    for extra in sorted(set(spec) - APPLICATION_SPEC_KEYS):
        errors.append(f"{where}: unreviewed spec key {extra!r}")
    destination = spec.get("destination")
    if destination != {"server": DESTINATION_SERVER, "namespace": namespace}:
        errors.append(f"{where}: spec.destination must be exactly {{server: {DESTINATION_SERVER}, namespace: {namespace}}} (no destination.name)")
    sync = spec.get("syncPolicy")
    if not isinstance(sync, dict):
        errors.append(f"{where}: spec.syncPolicy must be a mapping")
    else:
        for extra in sorted(set(sync) - APPLICATION_SYNC_KEYS):
            errors.append(f"{where}: unreviewed syncPolicy key {extra!r}")
        if sync.get("automated") != {"prune": True, "selfHeal": True}:
            errors.append(f"{where}: syncPolicy.automated must be exactly {{prune: true, selfHeal: true}}")
        options = sync.get("syncOptions") or []
        if not isinstance(options, list) or set(options) - APPLICATION_SYNC_OPTIONS:
            errors.append(f"{where}: syncPolicy.syncOptions may use only {sorted(APPLICATION_SYNC_OPTIONS)} (never CreateNamespace=true, Replace, Prune=false, Delete=false or similar)")
        if "retry" in sync and sync["retry"] != APPLICATION_RETRY:
            errors.append(f"{where}: syncPolicy.retry differs from the reviewed {APPLICATION_RETRY}")
    if spec.get("ignoreDifferences") != APPLICATION_IGNORE_DIFFERENCES.get(name):
        errors.append(f"{where}: spec.ignoreDifferences differs from the reviewed value (only auth-service may have one)")
    return errors


def check_ksops_shapes(root: Path, apps: dict, shape: dict = KSOPS_SHAPE) -> list[str]:
    """Each allowlisted Application must match its reviewed shape exactly, not only by name."""
    errors: list[str] = []
    project = yaml.load((root / PROJECT_PATH).read_text(encoding="utf-8"), Loader=_YAML_LOADER)
    repos = (project.get("spec") or {}).get("sourceRepos") or []
    if len(repos) != 1:
        return [f"{PROJECT_PATH.as_posix()}: sourceRepos must name exactly this repository"]
    for key in sorted(set(apps) & set(shape)):
        path, namespace = shape[key]
        spec = apps[key].get("spec") or {}
        want = {"repoURL": repos[0], "targetRevision": "main", "path": path, "plugin": KSOPS_PLUGIN}
        if spec.get("sources") or spec.get("source") != want:
            errors.append(f"{key[0]}: source differs from the reviewed shape (one source, {path}, targetRevision main, plugin exactly ksops)")
        if spec.get("project") != "veridex" or (spec.get("destination") or {}).get("namespace") != namespace:
            errors.append(f"{key[0]}: project or destination namespace differs from the reviewed shape (veridex, {namespace})")
        errors += check_application_fields(key, apps[key], namespace)
    return errors


def check_ksops_trees(root: Path, apps: dict, recipients: set[str], shape: dict = KSOPS_SHAPE) -> list[str]:
    """Each allowlisted tree may run only the reviewed ksops generator, on sealed same-directory inputs."""
    errors: list[str] = []
    for key in sorted(set(apps) & set(shape)):
        path, namespace = shape[key]
        _check_tree(root, root / path, namespace, recipients, errors, set(), (root / path).resolve())
    return errors


def _check_tree(root: Path, directory: Path, namespace: str, recipients: set[str], errors: list, seen: set, tree_root: Path) -> None:
    directory = directory.resolve()
    if directory in seen:
        return
    seen.add(directory)

    def rel(p: Path) -> str:
        try:
            return p.resolve().relative_to(root.resolve()).as_posix()
        except ValueError:
            return p.as_posix()

    kfile = next((directory / n for n in ("kustomization.yaml", "kustomization.yml", "Kustomization") if (directory / n).is_file()), None)
    if kfile is None:
        errors.append(f"{rel(directory)}: no kustomization")
        return
    docs = _load_documents(kfile, errors, rel(kfile))
    kustomization = docs[0] if docs and isinstance(docs[0], dict) else {}
    for name in sorted(set(kustomization) - KUSTOMIZE_ALLOWED_KEYS):
        errors.append(f"{rel(kfile)}: kustomization key {name!r} is not in the allowed set {sorted(KUSTOMIZE_ALLOWED_KEYS)} for a ksops tree")
    if "labels" in kustomization and kustomization["labels"] != KUSTOMIZE_ALLOWED_LABELS:
        errors.append(f"{rel(kfile)}: kustomization labels must be exactly {KUSTOMIZE_ALLOWED_LABELS}")
    if "commonAnnotations" in kustomization:
        common = kustomization["commonAnnotations"]
        if not isinstance(common, dict) or set(common) - KUSTOMIZE_ALLOWED_ANNOTATIONS:
            errors.append(f"{rel(kfile)}: commonAnnotations may carry only {sorted(KUSTOMIZE_ALLOWED_ANNOTATIONS)}")
    if kustomization.get("namespace") not in (None, namespace):
        errors.append(f"{rel(kfile)}: kustomization namespace {kustomization.get('namespace')!r} differs from the reviewed destination {namespace!r}")
    reviewed: set[Path] = set()
    for entry in kustomization.get("generators") or []:
        generator = (directory / entry).resolve() if isinstance(entry, str) else None
        if generator is None or generator.parent != directory or not generator.is_file():
            errors.append(f"{rel(kfile)}: generator {entry!r} must be a file in the same directory")
            continue
        reviewed.add(generator)
        for doc in _load_documents(generator, errors, rel(generator)):
            annotation = ((doc.get("metadata") or {}).get("annotations") or {}).get(FUNCTION_ANNOTATION) if isinstance(doc, dict) else None
            try:
                function = yaml.load(annotation, Loader=_YAML_LOADER) if isinstance(annotation, str) else None
            except yaml.YAMLError:
                function = None
            if not isinstance(doc, dict) or doc.get("apiVersion") != "viaduct.ai/v1" or doc.get("kind") != "ksops" \
                    or set(doc) - KSOPS_GENERATOR_FIELDS or function != {"exec": {"path": "ksops"}}:
                errors.append(f"{rel(generator)}: generator is not exactly the reviewed ksops exec")
                continue
            for item in doc.get("files") or []:
                source = (directory / item).resolve() if isinstance(item, str) else None
                if source is None or not item.startswith("./") or not item.endswith(".enc.yaml") or source.parent != directory or not source.is_file():
                    errors.append(f"{rel(generator)}: input {item!r} must be ./<name>.enc.yaml in the same directory")
                    continue
                for secret in _load_documents(source, errors, rel(source)):
                    _check_input(rel(source), secret, namespace, recipients, errors)
    for sibling in sorted(directory.iterdir()):
        if sibling.is_file() and sibling.suffix.lower() in MANIFEST_SUFFIXES and sibling.resolve() not in reviewed \
                and any(marker in sibling.read_text(encoding="utf-8", errors="replace") for marker in FUNCTION_MARKERS):
            errors.append(f"{rel(sibling)}: KRM function annotation outside the reviewed generator")
    for entry in kustomization.get("resources") or []:
        target = (directory / entry).resolve() if isinstance(entry, str) else None
        if target is None or not target.exists():
            errors.append(f"{rel(kfile)}: resource {entry!r} is remote, unusable or missing (fail closed)")
        elif not target.is_relative_to(tree_root):
            errors.append(f"{rel(kfile)}: resource {entry!r} leaves the reviewed tree {rel(tree_root)}")
        elif target.is_dir():
            _check_tree(root, target, namespace, recipients, errors, seen, tree_root)
        elif target.suffix.lower() not in MANIFEST_SUFFIXES:
            errors.append(f"{rel(kfile)}: resource file {entry!r} is not a scanned manifest (.yaml, .yml or .json)")


def _check_input(where: str, secret, namespace: str, recipients: set[str], errors: list) -> None:
    sops = (secret.get("sops") or {}) if isinstance(secret, dict) else {}
    raw = [secret.get("data") or {}, secret.get("stringData") or {}] if isinstance(secret, dict) else []
    if any(not isinstance(part, dict) for part in raw):
        errors.append(f"{where}: data and stringData must be mappings")
        return
    values = (raw[0] | raw[1]) if raw else {}
    sealed = {a.get("recipient") for a in sops.get("age") or []} == recipients and bool(sops.get("mac"))
    # sops leaves an empty value unencrypted, so allow "" beside at least one ENC[ value.
    encrypted_only = bool(values) and all(v == "" or str(v).startswith("ENC[") for v in values.values()) and any(str(v).startswith("ENC[") for v in values.values())
    if not sealed or not encrypted_only:
        errors.append(f"{where}: not sealed to both recipients with a MAC and encrypted values only")
    if not isinstance(secret, dict) or secret.get("kind") != "Secret" or (secret.get("metadata") or {}).get("namespace") != namespace:
        errors.append(f"{where}: input must be a Secret with metadata.namespace explicitly {namespace}")


def static(checks: Checks) -> None:
    config = one(Path(".sops.yaml"))
    rule = config["creation_rules"][0]
    expected = {x.strip() for x in rule["age"].split(",")}
    checks.add(".sops.yaml has exactly two age recipients", len(expected) == 2 and all(x.startswith("age1") for x in expected))

    encrypted = one(SOURCE / "canary-secret.enc.yaml")
    recorded = {x["recipient"] for x in encrypted["sops"]["age"]}
    values = encrypted.get("data", {}) | encrypted.get("stringData", {})
    checks.add("canary is encrypted to both configured recipients", recorded == expected, f"recipients={len(recorded)}")
    checks.add("canary contains only encrypted values", bool(values) and all(str(v).startswith("ENC[") for v in values.values()))

    app = one(APP_PATH)
    source = app["spec"]["source"]
    checks.add("validation Application explicitly opts into ksops", source.get("plugin") == {"name": "ksops"})
    checks.add("validation Application targets the canary directory", source.get("path") == SOURCE.as_posix())
    checks.add("validation Application tracks main", source.get("targetRevision") == "main")

    discovery = discover_ksops(ROOT)
    unexpected, missing = ksops_allowlist_diff(set(discovery.apps))
    checks.add("no unexpected ksops-enabled Application", not unexpected, str(unexpected))
    checks.add("every reviewed ksops Application is present", not missing, str(missing))
    checks.add("ksops discovery is complete and fails closed", not discovery.errors, "; ".join(discovery.errors))
    graph_errors = check_application_graphs(ROOT, discovery)
    checks.add("every Application's kustomize graph stays inside kubernetes/", not graph_errors, "; ".join(graph_errors))
    shape_errors = check_ksops_shapes(ROOT, discovery.apps)
    checks.add("every reviewed ksops Application matches its reviewed shape", not shape_errors, "; ".join(shape_errors))
    tree_errors = check_ksops_trees(ROOT, discovery.apps, expected)
    checks.add("every ksops tree runs only the reviewed generator on sealed inputs", not tree_errors, "; ".join(tree_errors))

    generator = one(SOURCE / "ksops-generator.yaml")
    fn = yaml.load(generator["metadata"]["annotations"]["config.kubernetes.io/function"], Loader=_YAML_LOADER)
    files = generator.get("files", [])
    checks.add("only the ksops executable is requested", fn == {"exec": {"path": "ksops"}})
    checks.add("generator inputs are existing encrypted YAML files", bool(files) and all(f.endswith(".enc.yaml") and (ROOT / SOURCE / f).is_file() for f in files), str(files))

    workload_docs = [d for d in yaml.load_all((ROOT / SOURCE / "workload.yaml").read_text(encoding="utf-8"), Loader=_YAML_LOADER) if isinstance(d, dict)]
    deploy = next(d for d in workload_docs if d["kind"] == "Deployment")
    service = next(d for d in workload_docs if d["kind"] == "Service")
    labels = deploy["spec"]["template"]["metadata"]["labels"]
    checks.add("Service selector matches canary pod labels", all(labels.get(k) == v for k, v in service["spec"]["selector"].items()))
    container = deploy["spec"]["template"]["spec"]["containers"][0]
    checks.add("canary has readiness and liveness probes", "readinessProbe" in container and "livenessProbe" in container)


def kubectl(*args: str) -> dict:
    result = subprocess.run(["kubectl", *args, "-o", "json"], text=True, capture_output=True, check=False)
    if result.returncode:
        raise RuntimeError(result.stderr.strip())
    return json.loads(result.stdout)


def kubectl_optional(*args: str) -> tuple[dict | None, str]:
    try:
        return kubectl(*args), ""
    except RuntimeError as exc:
        return None, str(exc)


def live(checks: Checks, revision: str) -> None:
    nodes = kubectl("get", "nodes")["items"]
    names = {x["metadata"]["name"] for x in nodes}
    ready = all(any(c["type"] == "Ready" and c["status"] == "True" for c in x["status"]["conditions"]) for x in nodes)
    checks.add("target cluster identity and node readiness", names == EXPECTED_NODES and ready, str(sorted(names)))

    apps = kubectl("-n", "argocd", "get", "applications.argoproj.io")["items"]
    app = next((x for x in apps if x["metadata"]["name"] == "sops-age-validation"), None)
    status = (app or {}).get("status", {})
    checks.add("sops-age-validation Application exists", app is not None)
    checks.add("sops-age-validation is Synced and Healthy", status.get("sync", {}).get("status") == "Synced" and status.get("health", {}).get("status") == "Healthy", json.dumps({"sync": status.get("sync"), "health": status.get("health")}))
    checks.add("Application reconciles the expected revision", status.get("sync", {}).get("revision") == revision, str(status.get("sync", {}).get("revision")))

    repo = kubectl("-n", "argocd", "get", "deployment", "argocd-repo-server")
    spec = repo["spec"]["template"]["spec"]
    containers = {x["name"] for x in spec.get("containers", [])}
    mounts = [(c["name"], m["name"]) for c in spec.get("containers", []) for m in c.get("volumeMounts", [])]
    checks.add("repo-server is available with ksops sidecar", repo["status"].get("availableReplicas") == repo["spec"].get("replicas") and {"argocd-repo-server", "ksops"} <= containers, str(sorted(containers)))
    checks.add("age key volume is mounted only by ksops", [x for x in mounts if x[1] == "ksops-age-key"] == [("ksops", "ksops-age-key")])

    dep, dep_error = kubectl_optional("-n", "veridex-policy-test", "get", "deployment", "sops-age-validation")
    checks.add("canary Deployment is available", bool(dep) and dep["status"].get("availableReplicas") == dep["spec"].get("replicas") == 1, dep_error)
    svc, svc_error = kubectl_optional("-n", "veridex-policy-test", "get", "service", "sops-age-validation")
    slice_doc, slice_error = kubectl_optional("-n", "veridex-policy-test", "get", "endpointslices", "-l", "kubernetes.io/service-name=sops-age-validation")
    endpoints = [e for s in (slice_doc or {}).get("items", []) for e in s.get("endpoints", [])]
    checks.add("Service exists with ready EndpointSlice", bool(svc) and svc["spec"].get("clusterIP") not in (None, "None") and bool(endpoints) and all(e.get("conditions", {}).get("ready") is True for e in endpoints), svc_error or slice_error or f"endpoints={len(endpoints)}")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--live", action="store_true")
    ap.add_argument("--expected-revision")
    ap.add_argument("--output", type=Path)
    args = ap.parse_args()
    if args.live and not args.expected_revision:
        ap.error("--live requires --expected-revision")
    checks = Checks()
    static(checks)
    if args.live:
        live(checks, args.expected_revision)
    if args.output:
        lines = ["# Unit 15 SOPS + age verification", "", f"Captured UTC: {dt.datetime.now(dt.timezone.utc).isoformat()}", f"Expected revision: `{args.expected_revision or 'static-only'}`", "", "| Check | Verdict | Detail |", "| --- | --- | --- |"]
        lines += [f"| {name} | {'PASS' if ok else 'FAIL'} | {detail.replace('|', '/')} |" for name, ok, detail in checks.items]
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"\n{len(checks.items) - sum(not x[1] for x in checks.items)}/{len(checks.items)} checks passed")
    return 1 if checks.failed else 0


if __name__ == "__main__":
    sys.exit(main())
