#!/usr/bin/env python3
"""Gate 23: refuse a change that weakens MinIO's topology guarantees.

    python3 scripts/verify-minio-topology.py

Reads the committed manifests and the inventory. Touches no cluster. Exits
non-zero on the first violation, naming the file and what it expected.

WHY THIS EXISTS, stated plainly because it was missing for a while:
kubernetes/platform/object-storage/04-statefulset.yaml cited this script as
the CI enforcement for its replica count before the script was written. A
comment asserting a control that does not exist is worse than an
acknowledged gap -- it reads as coverage. The Tier 2 review of Gate 13
(docs/evidence/gates/gate-13/tier2-review.md, finding 2) caught it.

WHAT IT GUARDS. The plan (Gate 23) states "a preferred topology rule is
insufficient" and lists eight enforceable requirements. The ones that can be
checked statically, from the repository, are checked here. The failure this
is built to catch is not a typo -- it is someone later relaxing
`requiredDuringSchedulingIgnoredDuringExecution` to
`preferredDuringSchedulingIgnoredDuringExecution` because pods would not
schedule, which turns a hard guarantee into a hint and silently collapses
four failure domains into however many the scheduler happens to pick.

WHAT IT CANNOT GUARD. Live drift. A running cluster can diverge from these
manifests; that is what the MinIOPodCountLow / MinIODomainCountLow alerts in
vmalert are for. Static and runtime checks are complements, not substitutes.
"""

from __future__ import annotations

import hashlib
import json
import pathlib
import sys

import yaml

REPO = pathlib.Path(__file__).resolve().parents[1]
OBJECT_STORAGE = REPO / "kubernetes" / "platform" / "object-storage"
INVENTORY = REPO / "ansible" / "inventory" / "production" / "group_vars" / "all.yml"

EXPECTED_REPLICAS = 4
EXPECTED_DOMAINS = 4
HOSTNAME_KEY = "kubernetes.io/hostname"
DOMAIN_LABEL = "veridex.io/storage-domain"
DOMAIN_VALUE = "minio"
LONGHORN_PATH = "/var/lib/longhorn"

errors: list[str] = []


def fail(where: str, message: str) -> None:
    errors.append(f"{where}: {message}")


# The file a check read most recently, so a manifest in a shape the check
# cannot read is reported against that file (see run_check in main).
last_loaded = [""]


def load_all(path: pathlib.Path) -> list[dict]:
    rel = path.relative_to(REPO).as_posix()
    last_loaded[0] = rel
    if not path.exists():
        fail(rel, "file is missing")
        return []
    with path.open(encoding="utf-8") as fh:
        return [d for d in yaml.safe_load_all(fh) if d]


def find(docs: list[dict], kind: str) -> list[dict]:
    return [d for d in docs if isinstance(d, dict) and d.get("kind") == kind]


def check_statefulset() -> None:
    rel = "kubernetes/platform/object-storage/04-statefulset.yaml"
    docs = load_all(OBJECT_STORAGE / "04-statefulset.yaml")
    sts_list = find(docs, "StatefulSet")
    if len(sts_list) != 1:
        fail(rel, f"expected exactly one StatefulSet, found {len(sts_list)}")
        return
    spec = sts_list[0]["spec"]

    # "StatefulSet replicas exactly four."
    if spec.get("replicas") != EXPECTED_REPLICAS:
        fail(rel, f"replicas is {spec.get('replicas')!r}, must be exactly {EXPECTED_REPLICAS}")

    # A distributed MinIO set forms only once every member is reachable, so
    # OrderedReady deadlocks: pod 0 never becomes Ready, so pod 1 never starts.
    if spec.get("podManagementPolicy") != "Parallel":
        fail(rel, f"podManagementPolicy is {spec.get('podManagementPolicy')!r}, must be Parallel or the set cannot form")

    pod_spec = spec["template"]["spec"]
    affinity = pod_spec.get("affinity") or {}

    # "Required pod anti-affinity using kubernetes.io/hostname."
    anti = affinity.get("podAntiAffinity") or {}
    if anti.get("preferredDuringSchedulingIgnoredDuringExecution"):
        fail(rel, "podAntiAffinity uses preferredDuringScheduling -- the plan states a preferred topology rule is insufficient")
    required_anti = anti.get("requiredDuringSchedulingIgnoredDuringExecution") or []
    if not required_anti:
        fail(rel, "podAntiAffinity has no requiredDuringSchedulingIgnoredDuringExecution term")
    for term in required_anti:
        if term.get("topologyKey") != HOSTNAME_KEY:
            fail(rel, f"anti-affinity topologyKey is {term.get('topologyKey')!r}, must be {HOSTNAME_KEY}")

    # "Exactly four eligible labelled nodes" -- the StatefulSet side of it.
    # Tier 2 review finding 3: the acceptance harness inferred this from where
    # pods happened to be running and never inspected the constraint itself,
    # so a downgrade here would have passed unnoticed. Checked explicitly.
    node_aff = affinity.get("nodeAffinity") or {}
    if node_aff.get("preferredDuringSchedulingIgnoredDuringExecution"):
        fail(rel, "nodeAffinity uses preferredDuringScheduling -- pods could be placed outside the declared storage domains")
    required_node = node_aff.get("requiredDuringSchedulingIgnoredDuringExecution")
    if not required_node:
        fail(rel, "nodeAffinity has no requiredDuringSchedulingIgnoredDuringExecution -- nothing pins pods to the labelled domains")
    else:
        terms = required_node.get("nodeSelectorTerms") or []
        matched = any(
            expr.get("key") == DOMAIN_LABEL
            and expr.get("operator") == "In"
            and DOMAIN_VALUE in (expr.get("values") or [])
            for term in terms
            for expr in (term.get("matchExpressions") or [])
        )
        if not matched:
            fail(rel, f"nodeAffinity does not require {DOMAIN_LABEL}={DOMAIN_VALUE}")

    # "Explicit control-plane tolerations for the selected server nodes."
    # Two of the four domains are control-plane nodes. The taint is
    # PreferNoSchedule, so this is not what makes scheduling work -- it is
    # what makes the placement a recorded decision rather than a preference
    # the scheduler happened to overrule.
    tolerations = pod_spec.get("tolerations") or []
    if not any(t.get("key") == "node-role.kubernetes.io/control-plane" for t in tolerations):
        fail(rel, "no explicit control-plane toleration; two of the four domains are control-plane nodes")


def check_persistent_volumes() -> None:
    rel = "kubernetes/platform/object-storage/01-persistentvolumes.yaml"
    pvs = find(load_all(OBJECT_STORAGE / "01-persistentvolumes.yaml"), "PersistentVolume")

    # "PersistentVolume node affinity; four unique local devices or paths."
    if len(pvs) != EXPECTED_DOMAINS:
        fail(rel, f"found {len(pvs)} PersistentVolumes, expected exactly {EXPECTED_DOMAINS}")

    seen: dict[tuple[str, str], str] = {}
    for pv in pvs:
        name = pv["metadata"]["name"]
        spec = pv["spec"]

        if spec.get("csi") is not None:
            fail(rel, f"{name} is CSI-provisioned; MinIO data must be direct local storage so erasure coding stays the sole replication layer")
            continue
        local = spec.get("local")
        if not local:
            fail(rel, f"{name} has no .spec.local source")
            continue

        path = local.get("path", "")
        if path == LONGHORN_PATH or path.startswith(LONGHORN_PATH + "/"):
            fail(rel, f"{name} path {path} is inside Longhorn's data path -- that is Longhorn-backed MinIO data")

        if spec.get("persistentVolumeReclaimPolicy") != "Retain":
            fail(rel, f"{name} reclaimPolicy is {spec.get('persistentVolumeReclaimPolicy')!r}, must be Retain so releasing a claim never erases a drive")

        required = ((spec.get("nodeAffinity") or {}).get("required") or {})
        terms = required.get("nodeSelectorTerms") or []
        nodes = [
            value
            for term in terms
            for expr in (term.get("matchExpressions") or [])
            if expr.get("key") == HOSTNAME_KEY
            for value in (expr.get("values") or [])
        ]
        if len(nodes) != 1:
            fail(rel, f"{name} must pin to exactly one node via {HOSTNAME_KEY}, got {nodes}")
            continue

        key = (nodes[0], path)
        if key in seen:
            fail(rel, f"{name} and {seen[key]} both bind {path} on {nodes[0]} -- a shared storage path is one failure domain, not two")
        seen[key] = name

    if len(seen) != EXPECTED_DOMAINS and not errors:
        fail(rel, f"expected {EXPECTED_DOMAINS} unique node/path pairs, found {len(seen)}")


def check_disruption_budget() -> None:
    rel = "kubernetes/platform/object-storage/05-poddisruptionbudget.yaml"
    pdbs = find(load_all(OBJECT_STORAGE / "05-poddisruptionbudget.yaml"), "PodDisruptionBudget")

    # "PodDisruptionBudget and a MinIO-aware maintenance guard."
    #
    # The budget IS the maintenance guard, and minAvailable is what makes it
    # MinIO-aware: at four pods it permits one voluntary eviction, and it
    # stops permitting any the moment the set is already short a member. A
    # drain therefore cannot remove a second drive while the first is still
    # healing. maxUnavailable: 1 is arithmetically identical at four pods and
    # would NOT do this -- it keeps allowing one eviction at any set size.
    if len(pdbs) != 1:
        fail(rel, f"expected exactly one PodDisruptionBudget, found {len(pdbs)}")
        return
    spec = pdbs[0]["spec"]
    if "maxUnavailable" in spec:
        fail(rel, "PDB uses maxUnavailable; use minAvailable so the guard tightens if the replica count ever changes")
    if spec.get("minAvailable") != EXPECTED_REPLICAS - 1:
        fail(rel, f"PDB minAvailable is {spec.get('minAvailable')!r}, must be {EXPECTED_REPLICAS - 1}")


def check_inventory() -> None:
    rel = "ansible/inventory/production/group_vars/all.yml"
    if not INVENTORY.exists():
        fail(rel, "file is missing")
        return
    last_loaded[0] = INVENTORY.relative_to(REPO).as_posix()
    data = yaml.safe_load(INVENTORY.read_text(encoding="utf-8")) or {}

    nodes = data.get("minio_storage_nodes")
    if not isinstance(nodes, list) or len(nodes) != EXPECTED_DOMAINS:
        fail(rel, f"minio_storage_nodes must list exactly {EXPECTED_DOMAINS} hosts, got {nodes!r}")
    elif len(set(nodes)) != EXPECTED_DOMAINS:
        fail(rel, f"minio_storage_nodes contains duplicates: {nodes!r}")

    path = data.get("minio_data_path", "")
    if not str(path).startswith("/"):
        fail(rel, f"minio_data_path {path!r} must be absolute")
    if path == LONGHORN_PATH or str(path).startswith(LONGHORN_PATH + "/"):
        fail(rel, f"minio_data_path {path!r} is inside Longhorn's data path")

    if data.get("minio_domain_label_key") != DOMAIN_LABEL:
        fail(rel, f"minio_domain_label_key is {data.get('minio_domain_label_key')!r}, must be {DOMAIN_LABEL}")
    if data.get("minio_domain_label_value") != DOMAIN_VALUE:
        fail(rel, f"minio_domain_label_value is {data.get('minio_domain_label_value')!r}, must be {DOMAIN_VALUE}")


GITOPS = REPO / "gitops"

# Ground truth for what Argo CD reconciles, pinned here rather than read from
# gitops/bootstrap/root-application.yaml: that file is in the same PR as any
# change it would vouch for, and Ansible (roles/argocd-bootstrap) applies it
# from main without checking it. Changing these is a change to this guard,
# visible as such in review. Keep EXPECTED_REPO_URL equal to
# argocd_repo_url in roles/argocd-bootstrap/defaults/main.yml.
EXPECTED_REPO_URL = "https://github.com/veridexaicom-source/Veridex-Platform.git"
EXPECTED_REVISION = "main"
EXPECTED_ROOT_PATH = "gitops"
OBJECT_STORAGE_PATH = "kubernetes/platform/object-storage"
MINIO_NAMESPACE = "veridex-object"

# ApplicationSets whose rendered targets were reviewed by hand and confirmed
# never to reach the MinIO path or namespace. Their generators fill the
# target at reconcile time, so this script cannot check them itself, and a
# name or path match on the raw text is not enough: a generator can build
# "kubernetes/platform/object-storage" from pieces that never spell it out.
#
# Keyed by the sha256 of the exact reviewed document (application_set_digest),
# not by file: a file name would also exempt a second document appended to
# that file later, or a later edit of the reviewed one. Any change to the
# document changes its digest, and the exception stops applying until it is
# reviewed again. The refusal message prints the digest. Empty.
REVIEWED_APPLICATIONSETS: set[str] = set()


def application_set_digest(doc: dict) -> str | None:
    """sha256 of one document, independent of key order and formatting.

    None if the document holds anything but plain JSON data (NaN and
    Infinity included, which JSON does not allow). A YAML !!set
    would stringify in hash-seed order, so its digest would change from run
    to run; a timestamp or other tagged value has no single canonical form
    either. An ApplicationSet has no reason to carry them, so such a
    document is never reviewable rather than silently coerced.
    """
    def reject(value):
        raise TypeError(type(value).__name__)
    try:
        canonical = json.dumps(doc, sort_keys=True, separators=(",", ":"), default=reject, allow_nan=False)
    except (TypeError, ValueError):
        return None
    return hashlib.sha256(canonical.encode("utf-8")).hexdigest()


def review_hint(doc: dict) -> str:
    digest = application_set_digest(doc)
    if digest is None:
        return "it holds YAML values that are not plain JSON data (a set or timestamp), so it cannot be reviewed; remove them"
    return f"if its targets never reach MinIO, add digest {digest} to REVIEWED_APPLICATIONSETS after review"


def expand_lists(docs: list) -> list:
    """Unwrap `kind: List` (and any `*List` kind) into its items, nested lists
    included, so an Application inside a List is examined like one on its
    own. Kubernetes tooling applies a List's items as separate objects; a
    guard that skipped the wrapper would miss them. A List that contains
    itself (a YAML anchor) is unwrapped once."""
    out, entered = [], set()

    def walk(doc):
        if (isinstance(doc, dict) and str(doc.get("kind", "")).endswith("List")
                and isinstance(doc.get("items"), list)):
            if id(doc) in entered:
                return
            entered.add(id(doc))
            for item in doc["items"]:
                walk(item)
        else:
            out.append(doc)

    for d in docs:
        walk(d)
    return out


def check_application() -> None:
    """Every check above reads kubernetes/platform/object-storage. That only
    guards the cluster if Argo CD deploys exactly that directory, unaltered.

    Without this, a change to gitops/platform/minio/application.yaml could
    point MinIO at a copy of the manifests with the topology weakened, or
    layer patches or extra sources on top, and no check here would see it.
    selfHeal is asserted because it is what reverts a hand edit of the live
    StatefulSet: there is no admission rule for MinIO topology.
    """
    minio, others = [], []
    for path in sorted(GITOPS.rglob("*.yaml")):
        rel = path.relative_to(REPO).as_posix()
        for doc in expand_lists(load_all(path)):
            # gitops/ also holds values files and policy data that are not
            # Kubernetes objects; a document that is not a map is not an
            # Application either.
            if not isinstance(doc, dict) or doc.get("kind") not in ("Application", "ApplicationSet"):
                continue
            name = (doc.get("metadata") or {}).get("name")
            spec = doc.get("spec") or {}
            if doc.get("kind") == "ApplicationSet" and application_set_digest(doc) in REVIEWED_APPLICATIONSETS - {None}:
                continue
            if doc.get("kind") == "ApplicationSet":
                # templatePatch, or a template inside any generator (matrix
                # and merge nest them), can replace the top-level template
                # per element, so the template below would not be what runs.
                # YAML anchors can make a node contain itself, so the walk
                # tracks what it has entered. A cycle cannot be judged and is
                # treated as a template: refuse with a message, never a
                # RecursionError that names no file.
                def has_template(node, entered=None):
                    entered = set() if entered is None else entered
                    if isinstance(node, (dict, list)):
                        if id(node) in entered:
                            return True
                        entered = entered | {id(node)}
                    if isinstance(node, dict):
                        return "template" in node or any(has_template(v, entered) for v in node.values())
                    if isinstance(node, list):
                        return any(has_template(v, entered) for v in node)
                    return False
                if spec.get("templatePatch") or has_template(spec.get("generators")):
                    others.append(f"{rel} (ApplicationSet {name}: templatePatch or per-generator template cannot be checked statically; {review_hint(doc)})")
                    continue
                spec = ((spec.get("template") or {}).get("spec")) or {}
                # A generator fills template placeholders at reconcile time,
                # so a templated path or namespace cannot be judged here: it
                # could render to the object-storage path or veridex-object.
                srcs = [spec.get("source") or {}] + list(spec.get("sources") or [])
                templated = [v for v in [(spec.get("destination") or {}).get("namespace")]
                             + [s.get("path") for s in srcs] + [s.get("repoURL") for s in srcs]
                             if "{{" in str(v)]
                if templated:
                    others.append(f"{rel} (ApplicationSet {name}: templated path, repoURL or namespace {templated} cannot be checked statically; {review_hint(doc)})")
                    continue
            if doc.get("kind") == "Application" and name == "minio":
                minio.append((rel, spec))
                continue
            sources = [spec.get("source") or {}] + list(spec.get("sources") or [])
            if (spec.get("destination") or {}).get("namespace") == MINIO_NAMESPACE or any(
                    str(s.get("path", "")).rstrip("/").startswith(OBJECT_STORAGE_PATH) for s in sources):
                others.append(f"{rel} ({doc.get('kind')} {name})")

    if others:
        fail("gitops/", f"only the minio Application may deploy {OBJECT_STORAGE_PATH} or into {MINIO_NAMESPACE}; also found: {', '.join(others)}")
    if len(minio) != 1:
        fail("gitops/", f"expected exactly one Application named minio, found {len(minio)}")
        return
    rel, spec = minio[0]
    source = spec.get("source") or {}
    if spec.get("sources"):
        fail(rel, "spec.sources is set: extra sources could patch the guarded manifests")
    if source.get("path") != OBJECT_STORAGE_PATH:
        fail(rel, f"source.path is {source.get('path')!r}, must be {OBJECT_STORAGE_PATH}")
    # A fork holding weakened manifests would pass every other check, so the
    # repository is pinned (EXPECTED_REPO_URL), not read from the root.
    if source.get("repoURL") != EXPECTED_REPO_URL:
        fail(rel, f"source.repoURL is {source.get('repoURL')!r}, must be {EXPECTED_REPO_URL}")
    if source.get("targetRevision") != "main":
        fail(rel, f"source.targetRevision is {source.get('targetRevision')!r}, must be main")
    if source.get("plugin") != {"name": "ksops"}:
        fail(rel, f"source.plugin is {source.get('plugin')!r}, must be exactly {{name: ksops}} (no env or parameters)")
    extra = sorted(set(source) - {"repoURL", "targetRevision", "path", "plugin"})
    if extra:
        fail(rel, f"source carries {', '.join(extra)}, which could alter the rendered manifests")
    if (spec.get("destination") or {}).get("namespace") != MINIO_NAMESPACE:
        fail(rel, f"destination.namespace must be {MINIO_NAMESPACE}")
    if (((spec.get("syncPolicy") or {}).get("automated")) or {}).get("selfHeal") is not True:
        fail(rel, "syncPolicy.automated.selfHeal must be true: it is what reverts a hand edit of the live StatefulSet")


# The two files that decide what Argo CD deploys for MinIO, each pinned as
# ONE exact document. Pinning field by field left a gap every time a field
# or file trick was not on the list (review iterations 9-11: root
# repoURL/revision/path, then directory exclude/recurse, then a second
# document in the root file -- Ansible applies that file whole with kubectl
# apply -f -- and ignoreDifferences on the minio Application, which blinds
# selfHeal to chosen fields). An exact match rejects every unlisted field,
# value and extra document at once. Changing either file means changing
# this constant: a visible change to the guard, reviewed as one.
ROOT_APP_FILE = "gitops/bootstrap/root-application.yaml"
MINIO_APP_FILE = "gitops/platform/minio/application.yaml"
KUSTOMIZATION_FILE = "kubernetes/platform/object-storage/kustomization.yaml"
GENERATOR_FILE = "kubernetes/platform/object-storage/ksops-generator.yaml"
EXPECTED_DOCUMENTS = {
    ROOT_APP_FILE: {
        "apiVersion": "argoproj.io/v1alpha1",
        "kind": "Application",
        "metadata": {
            "name": "root",
            "namespace": "argocd",
            "finalizers": ["resources-finalizer.argocd.argoproj.io"],
        },
        "spec": {
            "project": "veridex",
            "source": {
                "repoURL": EXPECTED_REPO_URL,
                "targetRevision": EXPECTED_REVISION,
                "path": EXPECTED_ROOT_PATH,
                "directory": {
                    "recurse": True,
                    "exclude": "{bootstrap/**,policies/**,templates/**,vendor/**,secrets/**}",
                },
            },
            "destination": {"server": "https://kubernetes.default.svc", "namespace": "argocd"},
            "syncPolicy": {"automated": {"prune": True, "selfHeal": True}},
        },
    },
    MINIO_APP_FILE: {
        "apiVersion": "argoproj.io/v1alpha1",
        "kind": "Application",
        "metadata": {
            "name": "minio",
            "namespace": "argocd",
            "annotations": {"argocd.argoproj.io/sync-wave": "2"},
        },
        "spec": {
            "project": "veridex",
            "source": {
                "repoURL": EXPECTED_REPO_URL,
                "targetRevision": EXPECTED_REVISION,
                "path": OBJECT_STORAGE_PATH,
                "plugin": {"name": "ksops"},
            },
            "destination": {"server": "https://kubernetes.default.svc", "namespace": MINIO_NAMESPACE},
            "syncPolicy": {
                "automated": {"prune": True, "selfHeal": True},
                "syncOptions": ["CreateNamespace=false"],
                "retry": {"limit": 5, "backoff": {"duration": "15s", "factor": 2, "maxDuration": "3m"}},
            },
        },
    },
    # Review round 12: Argo renders the object-storage directory through
    # kustomization.yaml, so a patches/images/replacements key there would
    # change what is deployed while every file this script reads stays
    # compliant. The kustomization and the generator it runs are pinned
    # whole: only these resources, only this generator, no transforms.
    KUSTOMIZATION_FILE: {
        "apiVersion": "kustomize.config.k8s.io/v1beta1",
        "kind": "Kustomization",
        "resources": [
            "00-storageclass.yaml",
            "01-persistentvolumes.yaml",
            "02-tls.yaml",
            "03-services.yaml",
            "04-statefulset.yaml",
            "05-poddisruptionbudget.yaml",
            "06-bucket-policy.yaml",
            "07-serviceaccounts.yaml",
        ],
        "generators": ["ksops-generator.yaml"],
    },
    GENERATOR_FILE: {
        "apiVersion": "viaduct.ai/v1",
        "kind": "ksops",
        "metadata": {
            "name": "minio-secrets",
            "annotations": {"config.kubernetes.io/function": "exec:\n  path: ksops\n"},
        },
        "files": ["./minio-root-credentials.enc.yaml", "./minio-kms-key.enc.yaml"],
    },
}

# Every object each rendered file may hold, by (kind, name). The checks above
# read the StatefulSet, PVs and PDB from their own files only, so a second
# StatefulSet, a workload or a PDB added to another listed file would deploy
# unchecked. Adding or moving an object is a change to this guard.
EXPECTED_OBJECTS = {
    "00-storageclass.yaml": {("StorageClass", "minio-local")},
    "01-persistentvolumes.yaml": {("PersistentVolume", f"minio-drive-{i}") for i in range(EXPECTED_DOMAINS)},
    "02-tls.yaml": {("Certificate", "minio-ca"), ("Certificate", "minio-tls"),
                    ("Issuer", "minio-ca"), ("Issuer", "minio-selfsigned")},
    "03-services.yaml": {("Service", "minio"), ("Service", "minio-headless")},
    "04-statefulset.yaml": {("StatefulSet", "minio")},
    "05-poddisruptionbudget.yaml": {("PodDisruptionBudget", "minio")},
    "06-bucket-policy.yaml": {("ConfigMap", "minio-bucket-policy"), ("CronJob", "minio-bucket-policy")},
    "07-serviceaccounts.yaml": {("ServiceAccount", "minio"), ("ServiceAccount", "minio-bucket-policy")},
}


def check_rendered_objects() -> None:
    for name, want in EXPECTED_OBJECTS.items():
        rel = f"{OBJECT_STORAGE_PATH}/{name}"
        docs = expand_lists(load_all(OBJECT_STORAGE / name))
        got, count = set(), 0
        for doc in docs:
            if not isinstance(doc, dict):
                fail(rel, "holds a document that is not a Kubernetes object")
                continue
            count += 1
            got.add((doc.get("kind"), (doc.get("metadata") or {}).get("name")))
        if got != want or count != len(want):
            extra = sorted(map(str, got - want))
            missing = sorted(map(str, want - got))
            fail(rel, f"objects differ from the pinned set (extra {extra}, missing {missing}, "
                      f"{count} documents for {len(want)} objects); adding or moving an object is a change to this guard")



def differing_paths(got, want, prefix=""):
    """Dotted paths where got and want differ, for a readable failure."""
    if isinstance(got, dict) and isinstance(want, dict):
        out = []
        for k in sorted(set(got) | set(want), key=str):
            out += differing_paths(got.get(k, "<absent>"), want.get(k, "<absent>"), f"{prefix}{k}.")
        return out
    return [] if got == want else [prefix.rstrip(".") or "<document>"]


def check_pinned_documents() -> None:
    for rel, want in EXPECTED_DOCUMENTS.items():
        # Raw documents, not expand_lists: a List wrapper is itself a second
        # shape kubectl would apply, so it must fail here too.
        docs = load_all(REPO / rel)
        if not docs:
            continue  # load_all already reported the file missing
        if len(docs) != 1:
            fail(rel, f"holds {len(docs)} documents, must hold exactly one: every document in it is applied")
            continue
        if docs[0] != want:
            paths = differing_paths(docs[0], want)
            fail(rel, f"differs from the pinned document at {', '.join(paths[:8])}; "
                      "this file decides what Argo CD deploys for MinIO, so a change here is a change to this guard")


def check_kustomization_coverage() -> None:
    """Under a plugin source Argo renders kustomization.yaml, not the directory.

    A manifest present but unlisted is silently not deployed -- which for
    01-persistentvolumes.yaml or 05-poddisruptionbudget.yaml would remove a
    topology guarantee without changing a single line of it.
    """
    rel = "kubernetes/platform/object-storage/kustomization.yaml"
    kdocs = load_all(OBJECT_STORAGE / "kustomization.yaml")
    if not kdocs:
        return
    k = kdocs[0]
    listed = set(k.get("resources") or []) | set(k.get("generators") or [])

    gdocs = load_all(OBJECT_STORAGE / "ksops-generator.yaml")
    encrypted = {f.lstrip("./") for f in (gdocs[0].get("files") or [])} if gdocs else set()

    present = {p.name for p in OBJECT_STORAGE.glob("*.yaml")} - {"kustomization.yaml"}
    missing = sorted(present - (listed | encrypted))
    if missing:
        fail(rel, f"present but not listed, so Argo will not deploy them: {', '.join(missing)}")


# MINIO_* variables that must stay in the environment because MinIO reads them
# nowhere else. Anything else belongs in the reconciler's server-config
# (06-bucket-policy.yaml): a MINIO_* env change deadlocks the rolling update,
# because MinIO refuses to join a set whose peers disagree on MINIO_* env and
# StatefulSet updates are ordered. That happened twice on 2026-09-21.
ALLOWED_MINIO_ENV = {
    "MINIO_ROOT_USER",
    "MINIO_ROOT_PASSWORD",
    "MINIO_KMS_SECRET_KEY",
    "MINIO_KMS_AUTO_ENCRYPTION",
    "MINIO_PROMETHEUS_AUTH_TYPE",
    # Audit: `enable` does not persist in MinIO's config store, so it cannot
    # live there (verified 2026-09-21). See 04-statefulset.yaml.
    "MINIO_AUDIT_WEBHOOK_ENABLE",
    "MINIO_AUDIT_WEBHOOK_ENDPOINT",
}
SECRET_FILES = ("minio-root-credentials.enc.yaml", "minio-kms-key.enc.yaml")
CHECKSUM_ANNOTATION = "veridex.io/secrets-checksum"


def secrets_checksum() -> str:
    """sha256 over the encrypted Secrets, line endings normalized to LF.

    Git stores LF; a Windows checkout has CRLF. Hashing raw bytes would make
    this script and a workstation disagree about an unchanged file.
    """
    h = hashlib.sha256()
    for name in SECRET_FILES:
        path = OBJECT_STORAGE / name
        last_loaded[0] = path.relative_to(REPO).as_posix()
        h.update(path.read_bytes().replace(b"\r\n", b"\n"))
    return "sha256:" + h.hexdigest()


def check_env_and_checksum() -> None:
    rel = "kubernetes/platform/object-storage/04-statefulset.yaml"
    docs = load_all(OBJECT_STORAGE / "04-statefulset.yaml")
    sts = find(docs, "StatefulSet")
    if not sts:
        return
    template = sts[0]["spec"]["template"]

    env = template["spec"]["containers"][0].get("env") or []
    names = {e.get("name") for e in env}
    extra = sorted(n for n in names if n and n.startswith("MINIO_") and n not in ALLOWED_MINIO_ENV)
    if extra:
        fail(rel, "MINIO_* tunables in the environment: " + ", ".join(extra)
             + " -- declare them in 06-bucket-policy.yaml server-config instead; an env change deadlocks the rolling update")
    missing = sorted(ALLOWED_MINIO_ENV - names)
    if missing:
        fail(rel, "required MINIO_* variables missing from the environment: " + ", ".join(missing))

    # A rotated Secret changes no part of the pod spec, so without this
    # nothing rolls out, and the next pod to restart for an unrelated reason
    # comes up with a value its peers do not have. The checksum makes rotation
    # change the template, so it fails loudly at rotation time instead.
    want = secrets_checksum()
    got = ((template.get("metadata") or {}).get("annotations") or {}).get(CHECKSUM_ANNOTATION)
    if got != want:
        fail(rel, f"{CHECKSUM_ANNOTATION} is {got!r}, but the encrypted Secrets hash to {want!r} -- "
                  "update it with the rotation, or pods will silently split on their next restart")


# O17: each workload runs as its own ServiceAccount, never `default`, and no
# pod carries a Kubernetes API token -- neither MinIO nor `mc` calls the API.
# The pod-level automountServiceAccountToken overrides the ServiceAccount's,
# so both are required: dropping either one alone brings a token back only
# if the other is also changed, and this check refuses both.
WORKLOAD_IDENTITIES = {
    ("04-statefulset.yaml", "StatefulSet", "minio"): "minio",
    ("06-bucket-policy.yaml", "CronJob", "minio-bucket-policy"): "minio-bucket-policy",
}


def check_workload_identity() -> None:
    accounts = {}
    for doc in find(load_all(OBJECT_STORAGE / "07-serviceaccounts.yaml"), "ServiceAccount"):
        accounts[(doc.get("metadata") or {}).get("name")] = doc
    for (name, kind, obj), want in WORKLOAD_IDENTITIES.items():
        rel = f"{OBJECT_STORAGE_PATH}/{name}"
        docs = [d for d in find(load_all(OBJECT_STORAGE / name), kind)
                if (d.get("metadata") or {}).get("name") == obj]
        if len(docs) != 1:
            fail(rel, f"expected exactly one {kind}/{obj}, found {len(docs)}")
            continue
        spec = docs[0]["spec"]
        if kind == "CronJob":
            spec = spec["jobTemplate"]["spec"]
        pod = spec["template"]["spec"]
        if pod.get("serviceAccountName") != want:
            fail(rel, f"{kind}/{obj} serviceAccountName is {pod.get('serviceAccountName')!r}, must be {want!r} (never default)")
        if pod.get("automountServiceAccountToken") is not False:
            fail(rel, f"{kind}/{obj} must set automountServiceAccountToken: false -- it never calls the Kubernetes API")
        account = accounts.get(want)
        if account is None:
            fail(f"{OBJECT_STORAGE_PATH}/07-serviceaccounts.yaml", f"ServiceAccount {want!r} is missing")
        elif account.get("automountServiceAccountToken") is not False:
            fail(f"{OBJECT_STORAGE_PATH}/07-serviceaccounts.yaml",
                 f"ServiceAccount {want!r} must set automountServiceAccountToken: false")


def run_check(check) -> None:
    """Run one check; a manifest in a shape it cannot read becomes a named
    failure against the file it was reading, never a bare traceback.

    The checks index parsed YAML directly (spec["template"], lists of maps).
    A missing key, a scalar where a list belongs, or a self-referencing
    anchor would otherwise stop the run with an exception naming no file.
    This fails closed exactly as before, and says where.
    """
    last_loaded[0] = ""
    try:
        check()
    except Exception as exc:  # noqa: BLE001 -- any shape error is a finding
        fail(last_loaded[0] or check.__name__,
             f"{check.__name__} cannot read this file's structure ({type(exc).__name__}: {exc}); "
             "it is not the shape the MinIO topology requires")


def main() -> int:
    for check in (check_statefulset, check_persistent_volumes, check_disruption_budget,
                  check_inventory, check_pinned_documents, check_rendered_objects, check_application, check_kustomization_coverage,
                  check_env_and_checksum, check_workload_identity):
        run_check(check)

    if errors:
        print("MinIO topology check FAILED -- Gate 23 forbids weakening these guarantees:\n")
        for e in errors:
            print(f"  ERROR: {e}")
        print(
            "\nIf a change here is deliberate, it is a topology change: update "
            "docs/evidence/gates/gate-23/ and this script together, and say why."
        )
        return 1

    print(
        f"MinIO topology OK: {EXPECTED_REPLICAS} replicas, required hostname anti-affinity, "
        f"required {DOMAIN_LABEL}={DOMAIN_VALUE} node affinity, {EXPECTED_DOMAINS} unique "
        f"node/path local PVs (Retain, non-CSI, outside {LONGHORN_PATH}), control-plane "
        f"toleration present, PDB minAvailable={EXPECTED_REPLICAS - 1}, inventory agrees, "
        "root and minio Applications match their pinned documents, no other Application reaches MinIO, "
        "kustomization covers every manifest, env holds only non-tunable MINIO_* variables, secrets checksum current, "
        "each workload runs as its own tokenless ServiceAccount."
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
