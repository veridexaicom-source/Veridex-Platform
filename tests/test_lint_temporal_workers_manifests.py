#!/usr/bin/env python3
"""Tests for scripts/lint-temporal-workers-manifests.py (worker plan EG5).

Every case copies the real kubernetes/applications/temporal-workers/ into a
scratch directory, breaks one rule in it, and expects the lint to name that
break. The unmodified copy must pass.

    python3 -m unittest tests/test_lint_temporal_workers_manifests.py
"""

from __future__ import annotations

import importlib.util
import shutil
import tempfile
import unittest
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
APP = ROOT / "kubernetes" / "applications" / "temporal-workers"
spec = importlib.util.spec_from_file_location("lint_tw", ROOT / "scripts" / "lint-temporal-workers-manifests.py")
lint_tw = importlib.util.module_from_spec(spec)
spec.loader.exec_module(lint_tw)

DIGEST = "@sha256:" + "a" * 64


class Lint(unittest.TestCase):
    def setUp(self):
        self.tmp = Path(tempfile.mkdtemp())
        self.app = self.tmp / "temporal-workers"
        shutil.copytree(APP, self.app)

    def tearDown(self):
        shutil.rmtree(self.tmp, ignore_errors=True)

    def mutate(self, filename, fn, kind="Deployment"):
        """Apply fn to the first `kind` document in filename."""
        path = self.app / filename
        docs = [d for d in yaml.safe_load_all(path.read_text(encoding="utf-8")) if d]
        target = next(d for d in docs if d["kind"] == kind)
        fn(target)
        path.write_text(yaml.safe_dump_all(docs, sort_keys=False), encoding="utf-8")

    def container(self, d):
        return d["spec"]["template"]["spec"]["containers"][0]

    def errors(self):
        return "\n".join(lint_tw.lint(self.app))

    def assertBlocked(self, needle):
        out = self.errors()
        self.assertIn(needle, out, out or "(no errors: the lint passed)")

    def test_real_manifests_pass(self):
        self.assertEqual(lint_tw.lint(APP), [])

    def test_mutable_tag_blocked(self):
        self.mutate("deployment.yaml", lambda d: self.container(d).__setitem__("image", "ghcr.io/x/worker:v4"))
        self.assertBlocked("is not pinned by digest")

    def test_latest_blocked(self):
        self.mutate("namespace-job.yaml", lambda d: self.container(d).__setitem__("image", "temporalio/admin-tools:latest"), kind="Job")
        self.assertBlocked("is not pinned by digest")

    def test_short_digest_blocked(self):
        self.mutate("deployment.yaml", lambda d: self.container(d).__setitem__("image", "ghcr.io/x/worker@sha256:abc123"))
        self.assertBlocked("is not pinned by digest")

    def test_tag_plus_digest_allowed(self):
        self.mutate("deployment.yaml", lambda d: self.container(d).__setitem__("image", "ghcr.io/x/worker:v4" + DIGEST))
        self.assertNotIn("is not pinned by digest", self.errors())

    def test_init_container_tag_blocked(self):
        def add_init(d):
            d["spec"]["template"]["spec"]["initContainers"] = [dict(self.container(d), name="init", image="busybox:1.37")]
        self.mutate("deployment.yaml", add_init)
        self.assertBlocked("initContainer init: image 'busybox:1.37' is not pinned by digest")

    def test_privilege_escalation_blocked(self):
        self.mutate("deployment.yaml", lambda d: self.container(d)["securityContext"].__setitem__("allowPrivilegeEscalation", True))
        self.assertBlocked("allowPrivilegeEscalation is not false")

    def test_privileged_blocked(self):
        self.mutate("deployment.yaml", lambda d: self.container(d)["securityContext"].__setitem__("privileged", True))
        self.assertBlocked("privileged")

    def test_capability_add_blocked(self):
        self.mutate("deployment.yaml", lambda d: self.container(d)["securityContext"].__setitem__("capabilities", {"drop": ["ALL"], "add": ["NET_ADMIN"]}))
        self.assertBlocked("capabilities add")

    def test_seccomp_unconfined_blocked(self):
        def f(d):
            d["spec"]["template"]["spec"].setdefault("securityContext", {})["seccompProfile"] = {"type": "Unconfined"}
            self.container(d).setdefault("securityContext", {}).pop("seccompProfile", None)
        self.mutate("deployment.yaml", f)
        self.assertBlocked("seccompProfile is 'Unconfined'")

    def test_root_blocked(self):
        def f(d):
            d["spec"]["template"]["spec"]["securityContext"]["runAsNonRoot"] = False
            self.container(d).setdefault("securityContext", {}).pop("runAsNonRoot", None)
        self.mutate("deployment.yaml", f)
        self.assertBlocked("runAsNonRoot is not true")

    def test_token_automount_blocked(self):
        self.mutate("deployment.yaml", lambda d: d["spec"]["template"]["spec"].__setitem__("automountServiceAccountToken", True))
        self.assertBlocked("automountServiceAccountToken must be false")

    def test_host_network_blocked(self):
        self.mutate("deployment.yaml", lambda d: d["spec"]["template"]["spec"].__setitem__("hostNetwork", True))
        self.assertBlocked("hostNetwork is not allowed")

    def test_host_path_blocked(self):
        self.mutate("deployment.yaml", lambda d: d["spec"]["template"]["spec"].setdefault("volumes", []).append({"name": "h", "hostPath": {"path": "/"}}))
        self.assertBlocked("hostPath volume 'h'")

    def test_missing_limits_blocked(self):
        self.mutate("deployment.yaml", lambda d: self.container(d)["resources"].pop("limits"))
        self.assertBlocked("missing resources.limits.cpu")

    def test_wrong_namespace_blocked(self):
        self.mutate("deployment.yaml", lambda d: d["metadata"].__setitem__("namespace", "default"))
        self.assertBlocked("namespace 'default'")

    def test_unlisted_file_is_not_a_hole(self):
        # A resource the kustomization does not list is not deployed; one it
        # lists but that is missing is an error.
        (self.app / "pdb.yaml").unlink()
        self.assertBlocked("kustomization lists pdb.yaml, which does not exist")


if __name__ == "__main__":
    unittest.main()
