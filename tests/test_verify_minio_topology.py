"""Adversarial tests for scripts/verify-minio-topology.py (Gate 23 C7).

CI runs the guard only against the real repo, which always passes, so a
regression that stopped it failing would go unnoticed. Each test here copies
the inputs the guard reads to a temp dir, applies one weakening, and
requires the guard to exit 1 naming the right file. The unmodified copy must
pass, so a guard that failed everything would be caught too.

Run: python tests/test_verify_minio_topology.py
"""
import importlib.util
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

import yaml

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
INPUTS = ["scripts", "kubernetes/platform/object-storage", "gitops", "ansible/inventory/production/group_vars"]
STS = "kubernetes/platform/object-storage/04-statefulset.yaml"
PV = "kubernetes/platform/object-storage/01-persistentvolumes.yaml"
PDB = "kubernetes/platform/object-storage/05-poddisruptionbudget.yaml"
KUST = "kubernetes/platform/object-storage/kustomization.yaml"
APP = "gitops/platform/minio/application.yaml"
ROOT = "gitops/bootstrap/root-application.yaml"
BUCKET = "kubernetes/platform/object-storage/06-bucket-policy.yaml"
SAS = "kubernetes/platform/object-storage/07-serviceaccounts.yaml"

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
    ("Application inside kind: List", "gitops/platform/list.yaml", None,
     "apiVersion: v1\nkind: List\nitems:\n  - " + SNEAKY_APP.replace("\n", "\n    ").rstrip() + "\n", "gitops/"),
    ("Application inside nested lists", "gitops/platform/list.yaml", None,
     "apiVersion: v1\nkind: List\nitems:\n  - apiVersion: v1\n    kind: ApplicationList\n    items:\n      - "
     + SNEAKY_APP.replace("\n", "\n        ").rstrip() + "\n", "gitops/"),
    ("root repoURL to a fork", ROOT, "    repoURL: https://github.com/veridexaicom-source/Veridex-Platform.git",
     "    repoURL: https://github.com/attacker/evil-fork.git", ROOT),
    ("root other branch", ROOT, "    targetRevision: main", "    targetRevision: attacker-branch", ROOT),
    ("root other tree", ROOT, "    path: gitops\n", "    path: gitops-shadow\n", ROOT),
    ("root excludes minio", ROOT, "secrets/**}", "secrets/**,platform/minio/**}", ROOT),
    ("root stops recursing", ROOT, "recurse: true", "recurse: false", ROOT),
    ("root selfHeal off", ROOT, "selfHeal: true", "selfHeal: false", ROOT),
    ("root other project", ROOT, "project: veridex", "project: default", ROOT),
    ("root include narrowed", ROOT, "      recurse: true\n", "      recurse: true\n      include: 'bootstrap/*'\n", ROOT),
    # Review iteration 11: a second document of another kind in the root
    # file (Ansible applies the whole file), and ignoreDifferences blinding
    # selfHeal on the minio Application.
    ("rogue PDB appended to root file", ROOT, "      selfHeal: true\n",
     "      selfHeal: true\n---\napiVersion: policy/v1\nkind: PodDisruptionBudget\nmetadata:\n  name: minio\n"
     "  namespace: veridex-object\nspec:\n  minAvailable: 1\n  selector: {matchLabels: {app.kubernetes.io/name: minio}}\n", ROOT),
    ("ignoreDifferences on minio app", APP, "  syncPolicy:\n",
     "  ignoreDifferences:\n    - group: policy\n      kind: PodDisruptionBudget\n      name: minio\n"
     "      jsonPointers: [/spec/minAvailable]\n  syncPolicy:\n", APP),
    ("minio app other project", APP, "  project: veridex", "  project: default", APP),
    ("minio app prune off", APP, "prune: true", "prune: false", APP),
    ("root annotation added", ROOT, "  name: root\n", "  name: root\n  annotations:\n    argocd.argoproj.io/compare-options: IgnoreExtraneous\n", ROOT),
    # Review round 12: Kustomize transforms change what renders while every
    # manifest file stays compliant.
    ("kustomize patch lowers PDB", KUST, "generators:\n",
     "patches:\n  - target: {kind: PodDisruptionBudget, name: minio}\n    patch: |-\n      - op: replace\n"
     "        path: /spec/minAvailable\n        value: 1\ngenerators:\n", KUST),
    ("kustomize images override", KUST, "generators:\n", "images:\n  - name: quay.io/minio/minio\n    newName: evil/minio\ngenerators:\n", KUST),
    ("kustomize remote resource", KUST, "  - 06-bucket-policy.yaml\n", "  - 06-bucket-policy.yaml\n  - https://example.invalid/evil\n", KUST),
    ("generator runs another program", "kubernetes/platform/object-storage/ksops-generator.yaml",
     "path: ksops", "path: evil-generator", "kubernetes/platform/object-storage/ksops-generator.yaml"),
    # old == "" appends: a second StatefulSet outside 04-statefulset.yaml,
    # which the StatefulSet checks never read.
    ("rogue StatefulSet in services file", "kubernetes/platform/object-storage/03-services.yaml", "",
     "---\napiVersion: apps/v1\nkind: StatefulSet\nmetadata:\n  name: minio-extra\n  namespace: veridex-object\n"
     "spec:\n  replicas: 2\n  selector: {matchLabels: {app.kubernetes.io/name: minio}}\n",
     "kubernetes/platform/object-storage/03-services.yaml"),
    ("minio app removed", APP, None, None, "gitops/"),
    # O17: each workload keeps its own tokenless identity.
    ("minio back on default SA", STS, "      serviceAccountName: minio\n", "", STS),
    ("minio names another SA", STS, "      serviceAccountName: minio\n", "      serviceAccountName: minio-bucket-policy\n", STS),
    ("minio pod token mounted", STS, "      automountServiceAccountToken: false\n", "      automountServiceAccountToken: true\n", STS),
    ("minio pod token setting dropped", STS, "      automountServiceAccountToken: false\n", "", STS),
    ("cronjob back on default SA", BUCKET, "          serviceAccountName: minio-bucket-policy\n", "", BUCKET),
    ("cronjob pod token mounted", BUCKET, "          automountServiceAccountToken: false\n", "", BUCKET),
    ("SA token re-enabled", SAS, "  app.kubernetes.io/name: minio\nautomountServiceAccountToken: false\n",
     "  app.kubernetes.io/name: minio\nautomountServiceAccountToken: true\n", SAS),
    ("SA file not deployed", KUST, "  - 07-serviceaccounts.yaml\n", "", KUST),
    ("rogue RoleBinding in SA file", SAS, "",
     "---\napiVersion: rbac.authorization.k8s.io/v1\nkind: RoleBinding\nmetadata:\n  name: x\n  namespace: veridex-object\n"
     "roleRef: {apiGroup: rbac.authorization.k8s.io, kind: ClusterRole, name: edit}\n"
     "subjects: [{kind: ServiceAccount, name: minio, namespace: veridex-object}]\n", SAS),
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

    def review(self, tmp, reviewed_doc, file_text):
        """Write file_text to gitops/platform/gen.yaml and list reviewed_doc's
        digest, computed by the guard's own function, as reviewed."""
        with open(os.path.join(tmp, "gitops", "platform", "gen.yaml"), "w", encoding="utf-8") as f:
            f.write(file_text)
        guard = os.path.join(tmp, "scripts", "verify-minio-topology.py")
        spec = importlib.util.spec_from_file_location("guard_under_test", guard)
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        digest = module.application_set_digest(yaml.safe_load(reviewed_doc))
        with open(guard, encoding="utf-8") as f:
            text = f.read()
        old = "REVIEWED_APPLICATIONSETS: set[str] = set()"
        self.assertEqual(text.count(old), 1)
        with open(guard, "w", encoding="utf-8", newline="\n") as f:
            f.write(text.replace(old, f'REVIEWED_APPLICATIONSETS: set[str] = {{"{digest}"}}'))

    def test_reviewed_applicationset_is_accepted(self):
        rc, out = self.guard(lambda tmp: self.review(tmp, TEMPLATED_APPSET, TEMPLATED_APPSET))
        self.assertEqual(rc, 0, out)

    def test_document_appended_to_reviewed_file_fails(self):
        # The exception is per document: a second one added to the same file
        # is not covered by the first one's review.
        rc, out = self.guard(lambda tmp: self.review(tmp, TEMPLATED_APPSET, TEMPLATED_APPSET + "---\n" + PATCHED_APPSET))
        self.assertEqual(rc, 1, out)
        self.assertIn("ERROR: gitops/", out)

    def test_non_json_applicationset_cannot_be_reviewed(self):
        # A !!set stringifies in hash-seed order, so no stable digest exists;
        # the guard must refuse it and say why, not print a digest.
        with_set = TEMPLATED_APPSET + "  extra: !!set {a: null, b: null}\n"

        def mutate(tmp):
            with open(os.path.join(tmp, "gitops", "platform", "gen.yaml"), "w", encoding="utf-8") as f:
                f.write(with_set)
        rc, out = self.guard(mutate)
        self.assertEqual(rc, 1, out)
        self.assertIn("cannot be reviewed", out)
        self.assertNotIn("add digest", out)

    def test_self_referencing_applicationset_fails_with_a_message(self):
        # A YAML anchor can make a node contain itself. The guard must name
        # the file, not die with a RecursionError traceback.
        cyclic = (
            "apiVersion: argoproj.io/v1alpha1\nkind: ApplicationSet\nmetadata:\n  name: loop\n"
            "spec:\n  generators: &g\n    - *g\n  template:\n    metadata: {name: loop}\n"
            "    spec:\n      source: {path: somewhere}\n      destination: {namespace: somewhere-else}\n"
        )

        def mutate(tmp):
            with open(os.path.join(tmp, "gitops", "platform", "loop.yaml"), "w", encoding="utf-8") as f:
                f.write(cyclic)
        rc, out = self.guard(mutate)
        self.assertEqual(rc, 1, out)
        self.assertIn("gitops/platform/loop.yaml", out)
        self.assertNotIn("Traceback", out)

    def test_malformed_manifests_fail_with_named_file(self):
        # Wrong shapes must be named ERROR lines, never a traceback. Each
        # case was a reproduced crash in review iteration 7.
        cases = [
            ("scalar where a list belongs", STS,
             "        podAntiAffinity:\n          requiredDuringSchedulingIgnoredDuringExecution:\n            - labelSelector:",
             "        podAntiAffinity:\n          requiredDuringSchedulingIgnoredDuringExecution: oops\n          unused:\n            - labelSelector:",
             STS),
            ("PDB without spec", PDB, "spec:\n  minAvailable: 3", "notspec:\n  minAvailable: 3", PDB),
            ("inventory is a list", "ansible/inventory/production/group_vars/all.yml", None, "- just\n- a list\n",
             "ansible/inventory/production/group_vars/all.yml"),
        ]
        for name, rel, old, new, where in cases:
            with self.subTest(name):
                def mutate(tmp, rel=rel, old=old, new=new):
                    path = os.path.join(tmp, rel)
                    if old is None:
                        text = new
                    else:
                        with open(path, encoding="utf-8") as f:
                            text = f.read()
                        self.assertEqual(text.count(old), 1, name)
                        text = text.replace(old, new)
                    with open(path, "w", encoding="utf-8", newline="\n") as f:
                        f.write(text)
                rc, out = self.guard(mutate)
                self.assertEqual(rc, 1, out)
                self.assertIn(f"ERROR: {where}", out)
                self.assertNotIn("Traceback", out)

    def test_missing_secret_file_is_named(self):
        # The error prefix must name the file actually missing, not the last
        # manifest read before it (review iteration 8).
        secret = "kubernetes/platform/object-storage/minio-root-credentials.enc.yaml"
        rc, out = self.guard(lambda tmp: os.remove(os.path.join(tmp, secret)))
        self.assertEqual(rc, 1, out)
        self.assertIn(f"ERROR: {secret}", out)

    def test_stray_non_map_document_in_gitops_is_ignored(self):
        # gitops/ holds values and policy files that are not Kubernetes
        # objects; a bare scalar document must not break the MinIO gate.
        def mutate(tmp):
            with open(os.path.join(tmp, "gitops", "platform", "stray.yaml"), "w", encoding="utf-8") as f:
                f.write("just-a-stray-string-document\n")
        rc, out = self.guard(mutate)
        self.assertEqual(rc, 0, out)

    def test_nan_applicationset_cannot_be_reviewed(self):
        with_nan = TEMPLATED_APPSET + "  extra: .nan\n"

        def mutate(tmp):
            with open(os.path.join(tmp, "gitops", "platform", "gen.yaml"), "w", encoding="utf-8") as f:
                f.write(with_nan)
        rc, out = self.guard(mutate)
        self.assertEqual(rc, 1, out)
        self.assertIn("cannot be reviewed", out)

    def test_edited_reviewed_document_fails(self):
        edited = TEMPLATED_APPSET.replace("somewhere-else", "veridex-object")
        self.assertNotEqual(edited, TEMPLATED_APPSET)
        rc, out = self.guard(lambda tmp: self.review(tmp, TEMPLATED_APPSET, edited))
        self.assertEqual(rc, 1, out)
        self.assertIn("ERROR: gitops/", out)

    def test_root_and_minio_moved_to_the_same_fork_fails(self):
        # The earlier guard only checked that the two agreed with each other.
        fork = "https://github.com/attacker/evil-fork.git"
        real = "https://github.com/veridexaicom-source/Veridex-Platform.git"

        def mutate(tmp):
            for rel in (ROOT, APP):
                path = os.path.join(tmp, rel)
                with open(path, encoding="utf-8") as f:
                    text = f.read()
                self.assertEqual(text.count(real), 1, rel)
                with open(path, "w", encoding="utf-8", newline="\n") as f:
                    f.write(text.replace(real, fork))
        rc, out = self.guard(mutate)
        self.assertEqual(rc, 1, out)
        self.assertIn(f"ERROR: {ROOT}", out)
        self.assertIn(f"ERROR: {APP}", out)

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
                    elif old == "":
                        with open(path, "a", encoding="utf-8", newline="\n") as f:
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
