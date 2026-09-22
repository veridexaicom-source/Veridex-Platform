"""Adversarial self-test for scripts/lint-appproject-resource-permissions.py."""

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
SCRIPT = ROOT / "scripts" / "lint-appproject-resource-permissions.py"
SPEC = importlib.util.spec_from_file_location("perm", SCRIPT)
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC.loader
SPEC.loader.exec_module(MODULE)

PROJ = "gitops/projects/veridex.yaml"
POLICIES_APP = "gitops/infrastructure/cluster-policies.yaml"
POLICIES_DIR = "kubernetes/cluster/policies"
SITE_APP = "gitops/applications/site.yaml"


def obj(api, kind, name, ns=None, **extra):
    d = {"apiVersion": api, "kind": kind, "metadata": {"name": name}}
    if ns:
        d["metadata"]["namespace"] = ns
    d.update(extra)
    return d


class Base(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = Path(self.tmp.name)
        for part in ("gitops", "kubernetes"):
            shutil.copytree(ROOT / part, self.root / part)
        (self.root / "docs/security").mkdir(parents=True)
        shutil.copy(ROOT / MODULE.INVENTORY, self.root / MODULE.INVENTORY)

    def tearDown(self):
        self.tmp.cleanup()

    def errors(self):
        return MODULE.validate(self.root)

    def load(self, rel):
        return yaml.safe_load((self.root / rel).read_text(encoding="utf-8"))

    def save(self, rel, doc):
        (self.root / rel).write_text(yaml.safe_dump(doc, sort_keys=False), encoding="utf-8")

    def write(self, rel, docs):
        p = self.root / rel
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(yaml.safe_dump_all(docs, sort_keys=False), encoding="utf-8")

    def project_spec(self, fn):
        doc = self.load(PROJ)
        fn(doc["spec"])
        self.save(PROJ, doc)

    def assertHas(self, errs, *needles):
        self.assertTrue(any(all(n in e for n in needles) for e in errs), errs)


class ClusterScopedTests(Base):
    def test_repository_passes(self):
        self.assertEqual([], self.errors())

    def test_unpermitted_cluster_kind_fails_with_argo_cd_message(self):
        self.write(f"{POLICIES_DIR}/zz.yaml", [obj("admissionregistration.k8s.io/v1", "MutatingAdmissionPolicy", "zz")])
        self.assertHas(self.errors(), "Application cluster-policies",
                       "resource admissionregistration.k8s.io:MutatingAdmissionPolicy is not permitted in project veridex")

    def test_removing_a_whitelist_entry_fails_its_users(self):
        self.project_spec(lambda s: s["clusterResourceWhitelist"].remove(
            {"group": "storage.k8s.io", "kind": "StorageClass"}))
        self.assertHas(self.errors(), "storage.k8s.io:StorageClass is not permitted")

    def test_empty_cluster_whitelist_permits_nothing(self):
        self.project_spec(lambda s: s.__setitem__("clusterResourceWhitelist", []))
        self.assertHas(self.errors(), ":Namespace is not permitted")

    def test_cluster_blacklist_wins_over_wildcard(self):
        def f(s):
            s["clusterResourceWhitelist"] = [{"group": "*", "kind": "*"}]
            s["clusterResourceBlacklist"] = [{"group": "storage.k8s.io", "kind": "StorageClass"}]
        self.project_spec(f)
        errs = self.errors()
        self.assertHas(errs, "storage.k8s.io:StorageClass is not permitted")
        self.assertFalse(any(":Namespace is not permitted" in e for e in errs), errs)

    def test_cluster_whitelist_name_glob(self):
        # ClusterResourceRestrictionItem.name narrows a cluster entry by name.
        def f(s):
            s["clusterResourceWhitelist"] = [e for e in s["clusterResourceWhitelist"] if e["kind"] != "PriorityClass"]
            s["clusterResourceWhitelist"].append({"group": "scheduling.k8s.io", "kind": "PriorityClass", "name": "zz-*"})
        self.project_spec(f)
        self.assertHas(self.errors(), "scheduling.k8s.io:PriorityClass is not permitted")

    def test_go_filepath_match_class(self):
        self.assertTrue(MODULE.go_path_match("[A-Z]*Class", "StorageClass"))
        self.assertFalse(MODULE.go_path_match("[^S]*", "StorageClass"))
        self.assertTrue(MODULE.go_path_match("*", ""))
        self.assertFalse(MODULE.go_path_match("Storage", "StorageClass"))  # whole-string match
        self.assertFalse(MODULE.go_path_match("[", "["))  # malformed never matches

    def test_malformed_pattern_is_flagged(self):
        self.project_spec(lambda s: s["clusterResourceWhitelist"].append({"group": "x", "kind": "[bad"}))
        self.assertHas(self.errors(), "pattern '[bad' is malformed")


class NamespacedTests(Base):
    def test_absent_namespace_whitelist_permits_all(self):
        self.project_spec(lambda s: s.pop("namespaceResourceWhitelist"))
        self.assertEqual([], self.errors())

    def test_present_empty_namespace_whitelist_permits_nothing(self):
        # Argo CD tests `whitelist == nil`, not emptiness.
        self.project_spec(lambda s: s.__setitem__("namespaceResourceWhitelist", []))
        self.assertHas(self.errors(), ":ConfigMap is not permitted")

    def test_namespace_whitelist_without_the_kind_fails(self):
        self.project_spec(lambda s: s.__setitem__("namespaceResourceWhitelist", [{"group": "", "kind": "ConfigMap"}]))
        self.assertHas(self.errors(), "apps:Deployment is not permitted")

    def test_namespace_blacklist_wins(self):
        self.project_spec(lambda s: s.__setitem__("namespaceResourceBlacklist", [{"group": "", "kind": "Secret"}]))
        self.assertHas(self.errors(), ":Secret is not permitted")

    def test_object_namespace_outside_destinations_fails(self):
        self.write(f"{POLICIES_DIR}/zz.yaml", [obj("v1", "ConfigMap", "zz", ns="zz-not-a-destination")])
        self.assertHas(self.errors(), "namespace zz-not-a-destination is not permitted in project 'veridex'")

    def test_object_without_namespace_uses_application_destination(self):
        app = self.load(SITE_APP)
        self.write(f"{app['spec']['source']['path']}/zz.yaml", [obj("v1", "ConfigMap", "zz")])
        self.project_spec(lambda s: s["destinations"].remove(
            {"server": "https://kubernetes.default.svc", "namespace": "site"}))
        self.assertHas(self.errors(), "ConfigMap zz", "namespace site is not permitted")

    def test_deny_destination_pattern_blocks(self):
        self.project_spec(lambda s: s["destinations"].insert(
            0, {"server": "https://kubernetes.default.svc", "namespace": "!monitoring"}))
        self.assertHas(self.errors(), "namespace monitoring is not permitted")

    def test_wildcard_destination_permits(self):
        self.project_spec(lambda s: s.__setitem__(
            "destinations", [{"server": "https://kubernetes.default.svc", "namespace": "*"}]))
        self.write(f"{POLICIES_DIR}/zz.yaml", [obj("v1", "ConfigMap", "zz", ns="anything")])
        self.assertEqual([], self.errors())

    def test_gobwas_subset_matches_the_real_library(self):
        # Expected values recorded from github.com/gobwas/glob v0.2.3 (the
        # 2026-09-22 differential fuzz), not derived from this module.
        real = [("*", "", True), ("*", "anything", True), ("site", "site", True), ("site", "sites", False),
                ("", "", True), ("", "in-cluster", False), ("veridex-*", "veridex-", True),
                ("veridex-*", "veridex-apps", True), ("veridex-*", "xveridex-apps", False),
                ("*-system", "kube-system", True), ("*-system", "-system", True), ("*-system", "system", False),
                ("{site,monitoring}", "monitoring", True), ("{site,monitoring}", "sitemonitoring", False)]
        for pattern, value, expected in real:
            self.assertEqual(expected, MODULE._gobwas_compile(pattern)(value), (pattern, value))

    def test_patterns_where_gobwas_misbehaves_are_not_modelled(self):
        # Real gobwas v0.2.3: "a*a" matches "a" (prefix+suffix overlap), "**{}"
        # matches nothing, "!{" panics. None may be silently modelled.
        for pattern in ("a*a", "veridex-*-x", "**{}", "{}", "{,}", "{a", "a{b,c}", "[a-z]*", "?x", "a" + chr(92) + "b", "**"):
            with self.assertRaises(MODULE.Unsupported, msg=pattern):
                MODULE._gobwas_compile(pattern)

    def test_unsupported_destination_pattern_fails_closed(self):
        self.project_spec(lambda s: s["destinations"].append(
            {"server": "https://kubernetes.default.svc", "namespace": "veridex-*-x"}))
        self.assertHas(self.errors(), "pattern 'veridex-*-x' is outside the modelled gobwas subset")

    def test_unsupported_deny_pattern_never_permits(self):
        # Re-review finding 1: "!!x" strips to "!x", outside the subset. It
        # must not become "not unsupported" == permitted.
        with self.assertRaises(MODULE.Unsupported):
            MODULE.glob_match("!!x", "!x", True)
        spec = {"destinations": [{"server": "https://kubernetes.default.svc", "namespace": "!!x"}]}
        self.assertFalse(MODULE.destination_permitted(spec, "https://kubernetes.default.svc", "in-cluster", "!x"))
        self.assertFalse(MODULE.destination_permitted(spec, "https://kubernetes.default.svc", "in-cluster", "site"))

    def test_non_mapping_metadata_fails_cleanly(self):
        self.write(f"{POLICIES_DIR}/zz.yaml", [{"apiVersion": "v1", "kind": "ConfigMap", "metadata": "oops"}])
        self.assertHas(self.errors(), "object whose metadata is not a mapping")

    def test_deny_pattern_uses_argo_cd_negation(self):
        self.assertFalse(MODULE.glob_match("!monitoring", "monitoring", True))
        self.assertTrue(MODULE.glob_match("!monitoring", "site", True))
        self.assertTrue(MODULE.glob_match("*", "x", False))


class OwnershipAndFailClosedTests(Base):
    def test_blank_destination_value_fails_cleanly(self):
        # Review finding 1: `namespace:` with no value is None in YAML.
        self.project_spec(lambda s: s["destinations"].append({"server": "https://kubernetes.default.svc", "namespace": None}))
        self.assertHas(self.errors(), "destinations entry", "has a non-string namespace")

    def test_blank_whitelist_group_fails_cleanly(self):
        self.project_spec(lambda s: s.__setitem__("namespaceResourceWhitelist", [{"group": None, "kind": "*"}]))
        self.assertHas(self.errors(), "namespaceResourceWhitelist entry", "has a non-string group")

    def test_object_without_name_fails_closed(self):
        # Review finding 3.
        self.write(f"{POLICIES_DIR}/zz.yaml", [{"apiVersion": "v1", "kind": "ConfigMap", "metadata": {"namespace": "kube-system"}}])
        self.assertHas(self.errors(), "ConfigMap without a readable apiVersion and/or metadata.name")

    def test_object_without_api_version_fails_closed(self):
        self.write(f"{POLICIES_DIR}/zz.yaml", [{"kind": "ConfigMap", "metadata": {"name": "zz", "namespace": "kube-system"}}])
        self.assertHas(self.errors(), "ConfigMap without a readable apiVersion and/or metadata.name")

    def test_unknown_scope_fails_closed(self):
        self.write(f"{POLICIES_DIR}/zz.yaml", [obj("example.invalid/v1", "Widget", "zz", ns="kube-system")])
        self.assertHas(self.errors(), "scope of example.invalid/Widget is unknown")

    def test_conflicting_scope_fails_closed(self):
        crd = {"apiVersion": "apiextensions.k8s.io/v1", "kind": "CustomResourceDefinition",
               "metadata": {"name": "storageclasses.storage.k8s.io"},
               "spec": {"group": "storage.k8s.io", "names": {"kind": "StorageClass"}, "scope": "Namespaced"}}
        self.write(f"{POLICIES_DIR}/zz.yaml", [crd])
        self.assertHas(self.errors(), "conflicting scopes for storage.k8s.io/StorageClass")

    def test_same_object_from_two_applications_is_ambiguous(self):
        cm = obj("v1", "ConfigMap", "zz-shared", ns="kube-system")
        self.write(f"{POLICIES_DIR}/zz.yaml", [cm])
        app = self.load(SITE_APP)
        self.write(f"{app['spec']['source']['path']}/zz.yaml", [cm])
        self.assertHas(self.errors(), "ConfigMap kube-system/zz-shared is rendered by 2 Applications", "ownership ambiguous")

    def test_duplicate_application_name_is_ambiguous(self):
        app = self.load(SITE_APP)
        self.write("gitops/applications/zz-dup.yaml", [app])
        self.assertHas(self.errors(), f"Application {app['metadata']['name']} is defined more than once")

    def test_missing_project_fails_closed(self):
        app = self.load(POLICIES_APP)
        app["spec"]["project"] = "zz-missing"
        self.save(POLICIES_APP, app)
        self.assertHas(self.errors(), "uses AppProject 'zz-missing', which no Application renders")

    def test_empty_project_means_default(self):
        app = self.load(POLICIES_APP)
        app["spec"].pop("project")
        self.save(POLICIES_APP, app)
        # The repo's default project permits nothing.
        self.assertHas(self.errors(), "Application cluster-policies", "is not permitted in project default")

    def test_duplicate_appproject_fails_closed(self):
        self.write("gitops/projects/zz-dup.yaml", [self.load(PROJ)])
        self.assertHas(self.errors(), "AppProject veridex is defined more than once")

    def test_foreign_cluster_fails_closed(self):
        app = self.load(SITE_APP)
        app["spec"]["destination"] = {"server": "https://other.invalid", "namespace": "site"}
        self.save(SITE_APP, app)
        self.assertHas(self.errors(), "is not the in-cluster cluster")

    def test_both_server_and_name_fails_closed(self):
        app = self.load(SITE_APP)
        app["spec"]["destination"]["name"] = "in-cluster"
        self.save(SITE_APP, app)
        self.assertHas(self.errors(), "sets both server and name")

    def test_application_destination_must_be_permitted(self):
        app = self.load(SITE_APP)
        app["spec"]["destination"]["namespace"] = "zz-nowhere"
        self.save(SITE_APP, app)
        self.assertHas(self.errors(), f"Application {app['metadata']['name']}: destination namespace 'zz-nowhere'")

    def test_permit_only_project_scoped_clusters_fails_closed(self):
        self.project_spec(lambda s: s.__setitem__("permitOnlyProjectScopedClusters", True))
        self.assertHas(self.errors(), "permitOnlyProjectScopedClusters is not modelled")

    def test_unrenderable_source_fails_closed(self):
        app = self.load(SITE_APP)
        app["spec"]["source"]["helm"] = {"releaseName": "x"}
        self.save(SITE_APP, app)
        self.assertHas(self.errors(), "Helm sources are not modelled")

    def test_generated_resource_is_checked(self):
        # A ksops generator's output is a rendered resource like any other.
        base = self.root / "kubernetes/zz-gen"
        self.write("kubernetes/zz-gen/kustomization.yaml", [{"generators": ["gen.yaml"]}])
        self.write("kubernetes/zz-gen/gen.yaml", [{"apiVersion": "viaduct.ai/v1", "kind": "ksops",
                                                    "metadata": {"name": "g"}, "files": ["s.yaml"]}])
        self.write("kubernetes/zz-gen/s.yaml", [obj("v1", "Secret", "zz-gen", ns="zz-not-a-destination")])
        app = self.load(SITE_APP)
        app["metadata"]["name"] = "zz-gen"
        app["spec"]["source"]["path"] = base.relative_to(self.root).as_posix()
        self.write("gitops/applications/zz-gen.yaml", [app])
        self.assertHas(self.errors(), "Application zz-gen renders core/Secret zz-gen",
                       "namespace zz-not-a-destination is not permitted")


class ReplayTests(unittest.TestCase):
    """PR #53 (cd5a319) rendered cert-manager's webhook configurations before
    the AppProject permitted them; PR #54 (c01ce3c) added the permission."""

    def tree(self, ref, dest):
        r = subprocess.run(["git", "-C", str(ROOT), "archive", ref], capture_output=True)
        if r.returncode != 0:
            self.skipTest(f"{ref} not in local history")
        with tarfile.open(fileobj=BytesIO(r.stdout)) as tf:
            tf.extractall(dest, filter="data")

    def run_at(self, ref):
        with tempfile.TemporaryDirectory() as t:
            self.tree(ref, t)
            return MODULE.validate(Path(t))

    def test_pr53_is_refused(self):
        errs = self.run_at("cd5a319")
        for kind in ("MutatingWebhookConfiguration", "ValidatingWebhookConfiguration"):
            self.assertTrue(any("Application cert-manager" in e and
                                f"resource admissionregistration.k8s.io:{kind} is not permitted in project veridex" in e
                                for e in errs), errs)

    def test_pr54_permits_the_webhooks(self):
        errs = self.run_at("c01ce3c")
        self.assertFalse(any("WebhookConfiguration is not permitted" in e for e in errs), errs)


class CliTest(unittest.TestCase):
    def test_cli_passes_on_repository(self):
        r = subprocess.run([sys.executable, str(SCRIPT), "--root", str(ROOT)], capture_output=True, text=True)
        self.assertEqual(0, r.returncode, r.stdout + r.stderr)


if __name__ == "__main__":
    unittest.main()
