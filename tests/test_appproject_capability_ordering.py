"""Adversarial self-test for scripts/lint-appproject-capability-ordering.py (O11)."""

from __future__ import annotations

import importlib.util
import shutil
import subprocess
import sys
import tarfile
import tempfile
import unittest
from io import BytesIO
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("ordering", ROOT / "scripts" / "lint-appproject-capability-ordering.py")
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC.loader
SPEC.loader.exec_module(MODULE)

PROJ = "gitops/projects/veridex.yaml"


def vap(name):
    return {"apiVersion": "admissionregistration.k8s.io/v1", "kind": "MutatingAdmissionPolicy",
            "metadata": {"name": name}, "spec": {"failurePolicy": "Fail"}}


class OrderingTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        t = Path(self.tmp.name)
        self.base, self.head = t / "base", t / "head"
        for tree in (self.base, self.head):
            for part in ("gitops", "kubernetes"):
                shutil.copytree(ROOT / part, tree / part)

    def tearDown(self):
        self.tmp.cleanup()

    def errors(self):
        return MODULE.validate(self.base, self.head)

    def project(self):
        return yaml.safe_load((self.head / PROJ).read_text(encoding="utf-8"))

    def save_project(self, doc):
        (self.head / PROJ).write_text(yaml.safe_dump(doc, sort_keys=False), encoding="utf-8")

    def write(self, rel, docs):
        p = self.head / rel
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(yaml.safe_dump_all(docs, sort_keys=False), encoding="utf-8")

    def widen(self, entry, field="clusterResourceWhitelist"):
        doc = self.project()
        doc["spec"].setdefault(field, []).append(entry)
        self.save_project(doc)

    def test_unchanged_repository_passes(self):
        self.assertEqual([], self.errors())

    def test_widening_plus_dependent_resource_in_another_application_fails(self):
        self.widen({"group": "admissionregistration.k8s.io", "kind": "MutatingAdmissionPolicy"})
        self.write("kubernetes/cluster/policies/zz-map.yaml", [vap("zz-new")])
        errs = self.errors()
        self.assertTrue(any("gains clusterResourceWhitelist admissionregistration.k8s.io/MutatingAdmissionPolicy" in e
                            and "Application cluster-policies" in e and "rendered by root" in e
                            and "stage it" in e for e in errs), errs)

    def test_widening_alone_passes(self):
        self.widen({"group": "admissionregistration.k8s.io", "kind": "MutatingAdmissionPolicy"})
        self.assertEqual([], self.errors())

    def test_dependent_resource_alone_passes_when_already_permitted(self):
        # Second stage: the permission is already in the base tree.
        for tree in (self.base, self.head):
            doc = yaml.safe_load((tree / PROJ).read_text(encoding="utf-8"))
            doc["spec"]["clusterResourceWhitelist"].append({"group": "admissionregistration.k8s.io",
                                                            "kind": "MutatingAdmissionPolicy"})
            (tree / PROJ).write_text(yaml.safe_dump(doc, sort_keys=False), encoding="utf-8")
        self.write("kubernetes/cluster/policies/zz-map.yaml", [vap("zz-new")])
        self.assertEqual([], self.errors())

    def test_wildcard_widening_catches_any_dependent(self):
        self.widen({"group": "*", "kind": "*"})
        self.write("kubernetes/cluster/policies/zz-map.yaml", [vap("zz-new")])
        self.assertTrue(any("clusterResourceWhitelist */*" in e for e in self.errors()))

    def test_dependent_hidden_in_a_list_is_caught(self):
        self.widen({"group": "admissionregistration.k8s.io", "kind": "MutatingAdmissionPolicy"})
        self.write("kubernetes/cluster/policies/zz-list.yaml", [{"apiVersion": "v1", "kind": "List", "items": [vap("zz-l")]}])
        self.assertTrue(any("zz-l" in e for e in self.errors()))

    def test_destination_widening_plus_application_targeting_it_fails(self):
        self.widen({"server": "https://kubernetes.default.svc", "namespace": "veridex-edge"}, field="destinations")
        # veridex-edge is already listed in the repo project; use a fresh one.
        doc = self.project()
        doc["spec"]["destinations"][-1]["namespace"] = "zz-new-ns"
        self.save_project(doc)
        app = yaml.safe_load((self.head / "gitops/applications/site.yaml").read_text(encoding="utf-8"))
        app["metadata"]["name"] = "zz-app"
        app["spec"]["destination"]["namespace"] = "zz-new-ns"
        self.write("gitops/applications/zz-app.yaml", [app])
        self.assertTrue(any("gains destination" in e and "zz-new-ns" in e and "Application zz-app" in e
                            for e in self.errors()), self.errors())

    def test_source_repo_widening_plus_application_using_it_fails(self):
        doc = self.project()
        doc["spec"]["sourceRepos"].append("https://example.invalid/other.git")
        self.save_project(doc)
        app = yaml.safe_load((self.head / "gitops/applications/site.yaml").read_text(encoding="utf-8"))
        app["metadata"]["name"] = "zz-src"
        app["spec"]["source"]["repoURL"] = "https://example.invalid/other.git"
        self.write("gitops/applications/zz-src.yaml", [app])
        self.assertTrue(any("gains sourceRepo https://example.invalid/other.git" in e for e in self.errors()))

    def test_resource_in_a_different_project_is_not_attributed(self):
        self.widen({"group": "admissionregistration.k8s.io", "kind": "MutatingAdmissionPolicy"})
        app = yaml.safe_load((self.head / "gitops/infrastructure/cluster-policies.yaml").read_text(encoding="utf-8"))
        app["spec"]["project"] = "other-project"
        (self.head / "gitops/infrastructure/cluster-policies.yaml").write_text(yaml.safe_dump(app, sort_keys=False),
                                                                             encoding="utf-8")
        self.write("kubernetes/cluster/policies/zz-map.yaml", [vap("zz-new")])
        self.assertEqual([], [e for e in self.errors() if "zz-new" in e])

    def test_same_application_is_not_exempt(self):
        # Review X5: a dependent rendered by the Application that also renders
        # the AppProject (root) is refused too.
        self.widen({"group": "admissionregistration.k8s.io", "kind": "MutatingAdmissionPolicy"})
        self.write("gitops/platform/zz-map.yaml", [vap("zz-root-rendered")])
        errs = self.errors()
        self.assertTrue(any("zz-root-rendered" in e and "the same Application (root)" in e for e in errs), errs)

    def test_new_appproject_with_dependent_is_refused(self):
        doc = self.project()
        doc["metadata"]["name"] = "zz-new-project"
        self.write("gitops/projects/zz-new.yaml", [doc])
        app = yaml.safe_load((self.head / "gitops/infrastructure/cluster-policies.yaml").read_text(encoding="utf-8"))
        app["metadata"]["name"] = "zz-uses-new"
        app["spec"]["project"] = "zz-new-project"
        self.write("gitops/infrastructure/zz-uses-new.yaml", [app])
        self.assertTrue(any("AppProject zz-new-project" in e for e in self.errors()), self.errors())

    def test_zero_base_ref_is_an_explicit_error(self):
        # Review X9: a branch's first push has github.event.before = 000...0.
        r = subprocess.run([sys.executable, str(ROOT / "scripts/lint-appproject-capability-ordering.py"),
                            "--base-ref", "0" * 40], capture_output=True, text=True, cwd=ROOT)
        self.assertEqual(1, r.returncode)
        self.assertIn("empty or all-zero", r.stderr)
        self.assertNotIn("Traceback", r.stderr)

    def test_unreachable_base_ref_is_an_explicit_error(self):
        r = subprocess.run([sys.executable, str(ROOT / "scripts/lint-appproject-capability-ordering.py"),
                            "--base-ref", "deadbeef" * 5], capture_output=True, text=True, cwd=ROOT)
        self.assertEqual(1, r.returncode)
        self.assertIn("cannot read base ref", r.stderr)
        self.assertNotIn("Traceback", r.stderr)

    def test_no_exception_via_annotation_or_sync_wave(self):
        # A sync-wave or comment is not an enforceable orchestration mechanism.
        self.widen({"group": "admissionregistration.k8s.io", "kind": "MutatingAdmissionPolicy"})
        m = vap("zz-waved")
        m["metadata"]["annotations"] = {"argocd.argoproj.io/sync-wave": "100",
                                        "veridex.io/ordering": "appproject-first"}
        self.write("kubernetes/cluster/policies/zz-map.yaml", [m])
        self.assertTrue(any("zz-waved" in e for e in self.errors()))


class IncidentReplayTest(unittest.TestCase):
    """The 2026-09-17 race: d34e943 widened the AppProject for
    ValidatingAdmissionPolicy and added policies of that kind through
    cluster-policies in the same change."""

    def tree(self, ref, dest):
        r = subprocess.run(["git", "-C", str(ROOT), "archive", ref], capture_output=True)
        if r.returncode != 0:
            self.skipTest(f"{ref} not in local history")
        with tarfile.open(fileobj=BytesIO(r.stdout)) as tf:
            tf.extractall(dest, filter="data")

    def test_replay_of_d34e943_is_refused(self):
        with tempfile.TemporaryDirectory() as t:
            base, head = Path(t) / "b", Path(t) / "h"
            self.tree("d34e943^", base)
            self.tree("d34e943", head)
            errs = MODULE.validate(base, head)
        self.assertTrue(any("ValidatingAdmissionPolicy" in e and "cluster-policies" in e for e in errs), errs)


if __name__ == "__main__":
    unittest.main()
