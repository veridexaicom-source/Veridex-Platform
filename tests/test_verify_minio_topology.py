"""Adversarial tests for scripts/verify-minio-topology.py (Gate 23 C7).

CI runs the guard only against the real repo, which always passes, so a
regression that stopped it failing would go unnoticed. Each test here copies
the inputs the guard reads to a temp dir, applies one weakening, and
requires the guard to exit 1 naming the right file. The unmodified copy must
pass, so a guard that failed everything would be caught too.

Run: python tests/test_verify_minio_topology.py
"""
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
INPUTS = ["scripts", "kubernetes/platform/object-storage", "gitops", "ansible/inventory/production/group_vars"]
STS = "kubernetes/platform/object-storage/04-statefulset.yaml"
PV = "kubernetes/platform/object-storage/01-persistentvolumes.yaml"
PDB = "kubernetes/platform/object-storage/05-poddisruptionbudget.yaml"
KUST = "kubernetes/platform/object-storage/kustomization.yaml"
APP = "gitops/platform/minio/application.yaml"

SNEAKY_APP = """apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: sneaky
spec:
  source:
    path: somewhere
  destination:
    namespace: veridex-object
"""
TEMPLATED_APPSET = """apiVersion: argoproj.io/v1alpha1
kind: ApplicationSet
metadata:
  name: gen
spec:
  generators:
    - list:
        elements:
          - path: kubernetes/platform/object-storage-weak
  template:
    metadata:
      name: gen
    spec:
      source:
        path: '{{path}}'
      destination:
        namespace: somewhere-else
"""
PATCHED_APPSET = """apiVersion: argoproj.io/v1alpha1
kind: ApplicationSet
metadata:
  name: gen
spec:
  generators:
    - list:
        elements:
          - x: y
        template:
          spec:
            source:
              path: kubernetes/platform/object-storage
  template:
    metadata:
      name: gen
    spec:
      source:
        path: somewhere-harmless
      destination:
        namespace: somewhere-else
"""

# Builds the guarded path from pieces, so the raw text never spells it out.
SPLIT_APPSET = """apiVersion: argoproj.io/v1alpha1
kind: ApplicationSet
metadata:
  name: split
spec:
  generators:
    - list:
        elements:
          - a: kubernetes/platform
            b: object-storage
            ns: veridex-object
  template:
    metadata:
      name: split
    spec:
      source:
        path: '{{a}}/{{b}}'
      destination:
        namespace: '{{ns}}'
"""

# (name, file, old, new, expected fragment in the error). old=None writes
# `new` as a new file at `file`; new=None deletes `file`.
WEAKENINGS = [
    ("replicas 3", STS, "  replicas: 4\n", "  replicas: 3\n", STS),
    ("pod anti-affinity preferred", STS,
     "        podAntiAffinity:\n          requiredDuringSchedulingIgnoredDuringExecution:",
     "        podAntiAffinity:\n          preferredDuringSchedulingIgnoredDuringExecution:", STS),
    ("anti-affinity on zone", STS, "              topologyKey: kubernetes.io/hostname",
     "              topologyKey: topology.kubernetes.io/zone", STS),
    ("node affinity preferred", STS,
     "        nodeAffinity:\n          requiredDuringSchedulingIgnoredDuringExecution:",
     "        nodeAffinity:\n          preferredDuringSchedulingIgnoredDuringExecution:", STS),
    ("control-plane toleration removed", STS,
     "        - key: node-role.kubernetes.io/control-plane\n          operator: Equal\n          value: \"true\"\n          effect: PreferNoSchedule\n",
     "", STS),
    ("PDB maxUnavailable", PDB, "  minAvailable: 3", "  maxUnavailable: 1", PDB),
    ("PDB minAvailable 2", PDB, "  minAvailable: 3", "  minAvailable: 2", PDB),
    ("PV reclaim Delete", PV, "  persistentVolumeReclaimPolicy: Retain\n", "  persistentVolumeReclaimPolicy: Delete\n", PV),
    ("PV under longhorn", PV, "    path: /var/lib/minio/data\n", "    path: /var/lib/longhorn/minio\n", PV),
    ("PDB not deployed", KUST, "  - 05-poddisruptionbudget.yaml\n", "", KUST),
    ("app path to a copy", APP, "path: kubernetes/platform/object-storage", "path: kubernetes/platform/object-storage-weak", APP),
    ("app plugin removed", APP, "    plugin:\n      name: ksops\n", "", APP),
    ("app plugin env", APP, "      name: ksops\n", "      name: ksops\n      env:\n        - name: X\n          value: y\n", APP),
    ("app extra sources", APP, "  destination:\n", "  sources:\n    - repoURL: https://example.invalid/x.git\n      path: patches\n  destination:\n", APP),
    ("app kustomize patch", APP, "    plugin:\n", "    kustomize:\n      patches: []\n    plugin:\n", APP),
    ("app selfHeal off", APP, "selfHeal: true", "selfHeal: false", APP),
    ("app other branch", APP, "targetRevision: main", "targetRevision: weak-branch", APP),
    ("app repoURL fork", APP, "veridexaicom-source/Veridex-Platform.git", "attacker/Veridex-Platform.git", APP),
    ("second app into veridex-object", "gitops/platform/sneaky.yaml", None, SNEAKY_APP, "gitops/"),
    ("templated ApplicationSet", "gitops/platform/gen.yaml", None, TEMPLATED_APPSET, "gitops/"),
    ("per-generator template", "gitops/platform/gen.yaml", None, PATCHED_APPSET, "gitops/"),
    ("split-path ApplicationSet", "gitops/platform/split.yaml", None, SPLIT_APPSET, "gitops/"),
    ("minio app removed", APP, None, None, "gitops/"),
]


class GuardRejectsWeakening(unittest.TestCase):
    def guard(self, mutate=None):
        tmp = tempfile.mkdtemp()
        try:
            for d in INPUTS:
                shutil.copytree(os.path.join(REPO, d), os.path.join(tmp, d))
            if mutate:
                mutate(tmp)
            r = subprocess.run([sys.executable, os.path.join(tmp, "scripts", "verify-minio-topology.py")],
                               capture_output=True, text=True)
            return r.returncode, r.stdout + r.stderr
        finally:
            shutil.rmtree(tmp)

    def test_unmodified_copy_passes(self):
        rc, out = self.guard()
        self.assertEqual(rc, 0, out)
        self.assertIn("MinIO topology OK", out)

    def test_reviewed_applicationset_is_accepted(self):
        # The exception path: a reviewed ApplicationSet listed by file passes.
        def mutate(tmp):
            with open(os.path.join(tmp, "gitops", "platform", "gen.yaml"), "w", encoding="utf-8") as f:
                f.write(TEMPLATED_APPSET)
            guard = os.path.join(tmp, "scripts", "verify-minio-topology.py")
            with open(guard, encoding="utf-8") as f:
                text = f.read()
            old = "REVIEWED_APPLICATIONSETS: set[str] = set()"
            self.assertEqual(text.count(old), 1)
            with open(guard, "w", encoding="utf-8", newline="\n") as f:
                f.write(text.replace(old, 'REVIEWED_APPLICATIONSETS: set[str] = {"gitops/platform/gen.yaml"}'))
        rc, out = self.guard(mutate)
        self.assertEqual(rc, 0, out)

    def test_each_weakening_fails(self):
        for name, rel, old, new, where in WEAKENINGS:
            with self.subTest(name):
                def mutate(tmp, rel=rel, old=old, new=new, name=name):
                    path = os.path.join(tmp, rel)
                    if new is None:
                        os.remove(path)
                    elif old is None:
                        with open(path, "w", encoding="utf-8") as f:
                            f.write(new)
                    else:
                        with open(path, encoding="utf-8") as f:
                            text = f.read()
                        # Weaken the first occurrence only: one bad PV of four
                        # is the realistic attack.
                        self.assertGreaterEqual(text.count(old), 1, f"{name}: mutation target not found")
                        with open(path, "w", encoding="utf-8", newline="\n") as f:
                            f.write(text.replace(old, new, 1))
                rc, out = self.guard(mutate)
                self.assertEqual(rc, 1, f"{name}: guard did not fail\n{out}")
                self.assertIn(f"ERROR: {where}", out, f"{name}: failure did not name {where}\n{out}")


if __name__ == "__main__":
    unittest.main(verbosity=2)
