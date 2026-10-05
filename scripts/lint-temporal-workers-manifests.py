#!/usr/bin/env python3
"""Policy lint for the Temporal worker's manifests (worker plan EG5).

EG5: "CI (D9) blocks a merge that fails manifest schema/policy validation or
ships a mutable-tag image reference, and passes on the real manifests." This
script is the policy and image half; scripts/test-temporal-workers-schema.sh
is the schema half (server-side strict dry-run on a pinned k3s).

Reads every resource listed in the app's kustomization.yaml (the SOPS
generator is not a resource) and fails on:

  - an image not pinned by digest (`<repo>[:tag]@sha256:<64 hex>`), in any
    container or init container;
  - a pod that breaks Pod Security `restricted` (the namespace's level):
    runAsNonRoot, RuntimeDefault/Localhost seccomp, no privilege escalation,
    capabilities drop ALL and add none, not privileged, no host namespaces
    or hostPath;
  - a pod that mounts the API token (automountServiceAccountToken must be
    false: ledger O21 condition 1, no workload calls the Kubernetes API);
  - a container without cpu and memory requests and limits;
  - a resource outside namespace veridex-workers.

    python3 scripts/lint-temporal-workers-manifests.py [--dir PATH]
"""

from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
DEFAULT_DIR = ROOT / "kubernetes" / "applications" / "temporal-workers"
NAMESPACE = "veridex-workers"
DIGEST = re.compile(r"^[a-z0-9][a-z0-9._/:-]*@sha256:[0-9a-f]{64}$")
WORKLOADS = {"Deployment", "StatefulSet", "DaemonSet", "Job", "ReplicaSet", "Pod", "CronJob"}


def pod_spec(doc):
    kind = doc["kind"]
    if kind == "Pod":
        return doc.get("spec") or {}
    if kind == "CronJob":
        return ((((doc.get("spec") or {}).get("jobTemplate") or {}).get("spec") or {}).get("template") or {}).get("spec") or {}
    return (((doc.get("spec") or {}).get("template") or {}).get("spec")) or {}


def check_pod(name, spec, errors):
    pod_sc = spec.get("securityContext") or {}
    if spec.get("automountServiceAccountToken") is not False:
        errors.append(f"{name}: automountServiceAccountToken must be false")
    for key in ("hostNetwork", "hostPID", "hostIPC"):
        if spec.get(key):
            errors.append(f"{name}: {key} is not allowed")
    for v in spec.get("volumes") or []:
        if "hostPath" in v:
            errors.append(f"{name}: hostPath volume {v.get('name')!r} is not allowed")
    containers = [("container", c) for c in spec.get("containers") or []] + \
                 [("initContainer", c) for c in spec.get("initContainers") or []]
    if not spec.get("containers"):
        errors.append(f"{name}: no containers")
    for role, c in containers:
        cn = f"{name}/{role} {c.get('name')}"
        image = c.get("image") or ""
        if not DIGEST.match(image):
            errors.append(f"{cn}: image {image!r} is not pinned by digest (@sha256:<64 hex>)")
        sc = c.get("securityContext") or {}
        if sc.get("runAsNonRoot", pod_sc.get("runAsNonRoot")) is not True:
            errors.append(f"{cn}: runAsNonRoot is not true")
        if (sc.get("runAsUser", pod_sc.get("runAsUser")) == 0):
            errors.append(f"{cn}: runs as UID 0")
        seccomp = (sc.get("seccompProfile") or pod_sc.get("seccompProfile") or {}).get("type")
        if seccomp not in ("RuntimeDefault", "Localhost"):
            errors.append(f"{cn}: seccompProfile is {seccomp!r}, not RuntimeDefault/Localhost")
        if sc.get("allowPrivilegeEscalation") is not False:
            errors.append(f"{cn}: allowPrivilegeEscalation is not false")
        if sc.get("privileged"):
            errors.append(f"{cn}: privileged")
        caps = sc.get("capabilities") or {}
        if "ALL" not in (caps.get("drop") or []):
            errors.append(f"{cn}: capabilities do not drop ALL")
        if caps.get("add"):
            errors.append(f"{cn}: capabilities add {caps['add']}")
        res = c.get("resources") or {}
        for part in ("requests", "limits"):
            for r in ("cpu", "memory"):
                if not (res.get(part) or {}).get(r):
                    errors.append(f"{cn}: missing resources.{part}.{r}")


def lint(app_dir: Path) -> list[str]:
    errors: list[str] = []
    kust = yaml.safe_load((app_dir / "kustomization.yaml").read_text(encoding="utf-8"))
    resources = kust.get("resources") or []
    if not resources:
        return [f"{app_dir}/kustomization.yaml lists no resources"]
    workloads = 0
    for rel in resources:
        path = app_dir / rel
        if not path.is_file():
            errors.append(f"kustomization lists {rel}, which does not exist")
            continue
        for doc in yaml.safe_load_all(path.read_text(encoding="utf-8")):
            if not doc:
                continue
            name = f"{rel}: {doc.get('kind')}/{(doc.get('metadata') or {}).get('name')}"
            ns = (doc.get("metadata") or {}).get("namespace") or kust.get("namespace")
            if ns != NAMESPACE:
                errors.append(f"{name}: namespace {ns!r}, expected {NAMESPACE}")
            if doc.get("kind") in WORKLOADS:
                workloads += 1
                check_pod(name, pod_spec(doc), errors)
    if workloads == 0:
        errors.append("no workload found; the lint would pass vacuously")
    return errors


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--dir", type=Path, default=DEFAULT_DIR)
    args = ap.parse_args()
    errors = lint(args.dir)
    for e in errors:
        print(f"ERROR: {e}")
    if errors:
        print(f"{len(errors)} temporal-workers manifest policy violation(s).")
        return 1
    print("temporal-workers manifests: every image pinned by digest; Pod Security restricted, no token automount, resources set.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
