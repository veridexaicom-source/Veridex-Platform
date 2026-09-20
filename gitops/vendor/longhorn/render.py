#!/usr/bin/env python3
"""Reproduce kubernetes/infrastructure/storage/ from the pinned Longhorn chart.

    python gitops/vendor/longhorn/render.py            # rewrite the manifests
    python gitops/vendor/longhorn/render.py --check    # exit 1 if they differ

Needs Docker (helm runs in a container pinned by digest) and PyYAML. The chart
tarball is fetched from its release URL and its sha256 is checked before
anything is rendered, so a moved or tampered release fails here, not on the
cluster.

Every change made to the upstream render is listed in CHANGES and asserted, so
an upstream change of shape (a renamed Role, a fourth hook Job) stops the
script instead of slipping through.
"""

import argparse
import hashlib
import pathlib
import subprocess
import sys
import tempfile
import urllib.request

import yaml

CHART_VERSION = "1.12.1"
CHART_URL = (
    "https://github.com/longhorn/charts/releases/download/"
    f"longhorn-{CHART_VERSION}/longhorn-{CHART_VERSION}.tgz"
)
CHART_SHA256 = "c8cf4b35a9d872cd5f7e44fd26d8e6ac7c2abaee42f4e2f2a0b0ebbc6e3a6116"
HELM_IMAGE = (
    "alpine/helm:3.19.0@sha256:"
    "aef9b56f64e866207d9591d0abd8f6d767b36aadd12edf68f8a719716d9d29c9"
)
NAMESPACE = "longhorn-system"
# Fixed so the render does not depend on the helm image's default.
KUBE_VERSION = "1.36.4"

HERE = pathlib.Path(__file__).resolve().parent
REPO = HERE.parents[2]
OUT_DIR = REPO / "kubernetes" / "infrastructure" / "storage"

# Chart lifecycle hooks with no meaning under a plain directory source.
HOOK_JOBS = {"longhorn-post-upgrade", "longhorn-uninstall"}
WILDCARD_ROLE = "longhorn"
EXPLICIT_VERBS = (
    '["get", "list", "watch", "create", "update", "patch", "delete", '
    '"deletecollection"]'
)
CRD_GUARD = "argocd.argoproj.io/sync-options: Prune=false,Delete=false"
CLUSTER_ADMIN_BINDING = "longhorn-support-bundle"
READ_VERBS = '["get", "list", "watch"]'
# Upstream rules that let the manager write RBAC objects. Text-exact so a
# change of shape upstream fails the assert instead of slipping past.
CLUSTERROLE_RBAC_WRITE = (
    '- apiGroups: ["rbac.authorization.k8s.io"]\n'
    '  resources: ["clusterrolebindings", "clusterroles"]\n'
    '  verbs: ["*"]'
)
ROLE_RBAC_WRITE = (
    '- apiGroups: ["rbac.authorization.k8s.io"]\n'
    '  resources: ["roles", "rolebindings"]\n'
    '  verbs: ["*"]'
)
RBAC_KINDS = {"roles", "rolebindings", "clusterroles", "clusterrolebindings"}

CHANGES = f"""\
# Deliberate changes from the upstream render (asserted by render.py):
#   1. The {len(HOOK_JOBS)} helm-hook Jobs ({', '.join(sorted(HOOK_JOBS))}) are removed.
#      A hook has no meaning under a plain directory source, and the uninstall
#      hook must never run from GitOps. Upgrades run the post-upgrade step
#      deliberately; see docs/architecture/longhorn.md.
#   2. Role {WILDCARD_ROLE}: verbs "*" replaced by the explicit verb list.
#      veridex-deny-wildcard-roles (kubernetes/cluster/policies/rbac-guard.yaml)
#      denies wildcards in any namespace labelled veridex.io/data-classification,
#      and removing that label is not allowed (scripts/lint-namespace-contract.py).
#      Not covered by the explicit list: the "bind" and "escalate" verbs that
#      "*" implied on roles/rolebindings. Proven or disproven live in Gate 12.
#   3. Every CRD carries {CRD_GUARD}.
#      Pruning a Longhorn CRD deletes every volume object of that kind.
#   4. ClusterRoleBinding {CLUSTER_ADMIN_BINDING} is removed. It bound
#      cluster-admin to a ServiceAccount, and CLAUDE.md §8 allows no standing
#      cluster-admin. Admission does not stop it (the rolebinding policy checks
#      namespaced RoleBindings only). Cost: Longhorn support bundles cannot be
#      generated until an approved, expiring alternative exists.
#   5. The manager can no longer write RBAC objects. Upstream's ClusterRole
#      grants "*" on clusterroles/clusterrolebindings, which lets the manager's
#      ServiceAccount bind itself to cluster-admin through the API, and its
#      Role grants "*" on roles/rolebindings. Both become get/list/watch. The
#      manager is still privileged and mounts host paths, so this closes the
#      API path to cluster-admin, not the node-level trust of a storage
#      operator.
"""


def fetch_chart(dest: pathlib.Path) -> None:
    with urllib.request.urlopen(CHART_URL, timeout=120) as resp:
        data = resp.read()
    digest = hashlib.sha256(data).hexdigest()
    if digest != CHART_SHA256:
        sys.exit(f"chart sha256 {digest} != pinned {CHART_SHA256}")
    dest.write_bytes(data)


def helm_template(workdir: pathlib.Path) -> str:
    cmd = [
        "docker", "run", "--rm", "-v", f"{workdir}:/w", "-w", "/w", HELM_IMAGE,
        "template", "longhorn", f"./longhorn-{CHART_VERSION}.tgz",
        "--namespace", NAMESPACE, "--kube-version", KUBE_VERSION,
        "--values", "values.yaml",
    ]
    return subprocess.run(cmd, check=True, capture_output=True, text=True).stdout


def split_docs(rendered: str) -> list[str]:
    docs = [d.strip("\n") for d in rendered.split("\n---\n")]
    return [d for d in docs if yaml.safe_load(d)]


def add_crd_guard(doc: str) -> str:
    lines = doc.split("\n")
    start = lines.index("metadata:") + 1
    end = start
    while end < len(lines) and lines[end].startswith(" "):
        end += 1
    if "  annotations:" in lines[start:end]:
        lines.insert(lines.index("  annotations:", start, end) + 1, f"    {CRD_GUARD}")
    else:
        lines[start:start] = ["  annotations:", f"    {CRD_GUARD}"]
    return "\n".join(lines)


def transform(docs: list[str]) -> tuple[list[str], list[str]]:
    crds, rest, dropped, role_fixed, admin_bindings, clusterrole_fixed = [], [], [], 0, [], 0
    for doc in docs:
        obj = yaml.safe_load(doc)
        kind, meta = obj["kind"], obj["metadata"]
        if "helm.sh/hook" in (meta.get("annotations") or {}):
            dropped.append(meta["name"])
            continue
        if kind == "ClusterRoleBinding" and obj["roleRef"]["name"] == "cluster-admin":
            admin_bindings.append(meta["name"])
            continue
        if kind == "ClusterRole" and meta["name"] == "longhorn-role":
            assert doc.count(CLUSTERROLE_RBAC_WRITE) == 1, "upstream ClusterRole changed shape"
            doc = doc.replace(
                CLUSTERROLE_RBAC_WRITE, CLUSTERROLE_RBAC_WRITE.replace('["*"]', READ_VERBS))
            clusterrole_fixed += 1
        if kind == "Role" and meta["name"] == WILDCARD_ROLE:
            assert doc.count('verbs: ["*"]') == 7, "upstream Role changed shape"
            assert doc.count(ROLE_RBAC_WRITE) == 1, "upstream Role rbac rule changed shape"
            doc = doc.replace(ROLE_RBAC_WRITE, ROLE_RBAC_WRITE.replace('["*"]', READ_VERBS))
            doc = doc.replace('verbs: ["*"]', f"verbs: {EXPLICIT_VERBS}")
            role_fixed += 1
        if kind == "CustomResourceDefinition":
            doc = add_crd_guard(doc)
            crds.append(doc)
        else:
            rest.append(doc)
    assert set(dropped) == HOOK_JOBS, f"hook Jobs changed upstream: {dropped}"
    assert role_fixed == 1, "Role longhorn not found exactly once"
    assert clusterrole_fixed == 1, "ClusterRole longhorn-role not found exactly once"
    assert admin_bindings == [CLUSTER_ADMIN_BINDING], (
        f"cluster-admin bindings changed upstream: {admin_bindings}")
    for doc in crds + rest:
        obj = yaml.safe_load(doc)
        if obj["kind"] in ("ClusterRoleBinding", "RoleBinding"):
            assert obj["roleRef"]["name"] != "cluster-admin", "cluster-admin binding survived"
        if obj["kind"] == "Role":
            for rule in obj["rules"]:
                assert "*" not in rule["verbs"], "wildcard verb survived"
        if obj["kind"] in ("Role", "ClusterRole"):
            for rule in obj["rules"]:
                if "rbac.authorization.k8s.io" in rule.get("apiGroups", []) and (
                        RBAC_KINDS & set(rule.get("resources", []))):
                    assert set(rule["verbs"]) <= {"get", "list", "watch"}, (
                        f"{obj['metadata']['name']} can write RBAC objects: {rule}")
        if obj["kind"] == "CustomResourceDefinition":
            ann = obj["metadata"]["annotations"]
            assert ann["argocd.argoproj.io/sync-options"] == "Prune=false,Delete=false"
    return crds, rest


def header(title: str) -> str:
    return (
        "---\n"
        f"# Longhorn {CHART_VERSION} -- RENDERED, DO NOT HAND-EDIT.\n"
        "#\n"
        f"# {title}\n"
        "#\n"
        f"# Source:  {CHART_URL}\n"
        f"# sha256:  {CHART_SHA256}\n"
        f"# Helm:    {HELM_IMAGE}, kube-version {KUBE_VERSION}\n"
        "# Values:  gitops/vendor/longhorn/values.yaml\n"
        "# Rebuild: python gitops/vendor/longhorn/render.py\n"
        "#\n"
        "# The Namespace is not in this render: it is declared once, in\n"
        "# kubernetes/cluster/namespaces/active/longhorn-system.yaml, so exactly\n"
        "# one Argo CD path owns it (CLAUDE.md §13).\n"
        "#\n"
        f"{CHANGES}"
    )


def strip_trailing_space(text: str) -> str:
    """helm leaves whitespace-only lines; yamllint (a required check) errors on them."""
    return "\n".join(line.rstrip() for line in text.split("\n"))


def build() -> dict[str, str]:
    with tempfile.TemporaryDirectory() as tmp:
        work = pathlib.Path(tmp)
        fetch_chart(work / f"longhorn-{CHART_VERSION}.tgz")
        (work / "values.yaml").write_bytes((HERE / "values.yaml").read_bytes())
        crds, rest = transform(split_docs(helm_template(work)))
    return {
        "crds.yaml": strip_trailing_space(
            header("CustomResourceDefinitions.") + "---\n"
            + "\n---\n".join(crds) + "\n"),
        "longhorn.yaml": strip_trailing_space(
            header("Everything except the CRDs and the Namespace.")
            + "---\n" + "\n---\n".join(rest) + "\n"),
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    files = build()
    stale = []
    for name, text in files.items():
        path = OUT_DIR / name
        if args.check:
            if not path.exists() or path.read_text(encoding="utf-8") != text:
                stale.append(name)
        else:
            path.write_text(text, encoding="utf-8", newline="\n")
            print(f"wrote {path.relative_to(REPO)}")
    if stale:
        print(f"out of date: {', '.join(stale)}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
