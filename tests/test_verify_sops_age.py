"""Adversarial self-test for the ksops allowlist in scripts/verify-sops-age.py.

ksops is the only path by which an Argo CD Application makes the repo-server
decrypt with the cluster age key, so the allowlist must fail both ways: an
unreviewed Application that reaches the plugin, and a reviewed one that has
gone missing. Each negative case builds a throwaway gitops/ tree the way a
real mistake or bypass would, and asserts the check rejects it.
"""

from __future__ import annotations

import importlib.util
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("verify_sops_age", ROOT / "scripts" / "verify-sops-age.py")
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC.loader
SPEC.loader.exec_module(MODULE)

KSOPS = {"name": "ksops"}


def application(name: str, plugin: dict | None = KSOPS, *, multi_source: bool = False) -> dict:
    source = {"repoURL": "https://example.invalid/repo.git", "targetRevision": "main", "path": f"k/{name}"}
    if plugin is not None:
        source["plugin"] = plugin
    spec = {"project": "veridex", "destination": {"server": "https://kubernetes.default.svc"}}
    if multi_source:
        spec["sources"] = [{"repoURL": "https://example.invalid/other.git", "path": "x"}, source]
    else:
        spec["source"] = source
    return {"apiVersion": "argoproj.io/v1alpha1", "kind": "Application", "metadata": {"name": name}, "spec": spec}


class KsopsAllowlist(unittest.TestCase):
    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.root = Path(self._tmp.name)

    def tearDown(self) -> None:
        self._tmp.cleanup()

    def write(self, rel: str, *docs: dict) -> None:
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(yaml.safe_dump_all(docs), encoding="utf-8")

    def write_reviewed(self, skip: str | None = None) -> None:
        for rel, name in MODULE.KSOPS_APPLICATIONS:
            if rel != skip:
                self.write(rel, application(name))

    def diff(self) -> tuple[list, list]:
        return MODULE.ksops_allowlist_diff(MODULE.ksops_applications(self.root))

    # -- positive ----------------------------------------------------------

    def test_repository_matches_the_allowlist_exactly(self) -> None:
        self.assertEqual(MODULE.ksops_applications(ROOT), set(MODULE.KSOPS_APPLICATIONS))

    def test_exactly_the_reviewed_set_passes(self) -> None:
        self.write_reviewed()
        self.assertEqual(self.diff(), ([], []))

    def test_applications_without_ksops_are_ignored(self) -> None:
        self.write_reviewed()
        self.write("gitops/platform/plain.yaml", application("plain", plugin=None))
        self.write("gitops/platform/helmish.yaml", application("other-cmp", plugin={"name": "not-ksops"}))
        self.write("gitops/platform/not-an-app.yaml", {"kind": "ConfigMap", "metadata": {"name": "ksops"}})
        self.assertEqual(self.diff(), ([], []))

    # -- negative: unexpected ----------------------------------------------

    def test_unreviewed_application_is_unexpected(self) -> None:
        self.write_reviewed()
        self.write("gitops/platform/rogue.yaml", application("rogue"))
        self.assertEqual(self.diff(), ([("gitops/platform/rogue.yaml", "rogue")], []))

    def test_multi_source_ksops_is_detected(self) -> None:
        self.write_reviewed()
        self.write("gitops/platform/multi.yaml", application("multi", multi_source=True))
        self.assertEqual(self.diff()[0], [("gitops/platform/multi.yaml", "multi")])

    def test_yml_extension_is_detected(self) -> None:
        self.write_reviewed()
        self.write("gitops/platform/sneaky.yml", application("sneaky"))
        self.assertEqual(self.diff()[0], [("gitops/platform/sneaky.yml", "sneaky")])

    def test_applicationset_template_is_detected(self) -> None:
        self.write_reviewed()
        template = application("generated")
        appset = {
            "apiVersion": "argoproj.io/v1alpha1",
            "kind": "ApplicationSet",
            "metadata": {"name": "fleet"},
            "spec": {"generators": [], "template": {"metadata": {"name": "x"}, "spec": template["spec"]}},
        }
        self.write("gitops/platform/fleet.yaml", appset)
        self.assertEqual(self.diff()[0], [("gitops/platform/fleet.yaml", "fleet")])

    def test_second_ksops_document_in_a_reviewed_file_is_unexpected(self) -> None:
        self.write_reviewed()
        rel, name = sorted(MODULE.KSOPS_APPLICATIONS)[0]
        self.write(rel, application(name), application("smuggled"))
        self.assertEqual(self.diff(), ([(rel, "smuggled")], []))

    # -- negative: missing -------------------------------------------------

    def test_removed_reviewed_application_is_missing(self) -> None:
        rel, name = sorted(MODULE.KSOPS_APPLICATIONS)[0]
        self.write_reviewed(skip=rel)
        self.assertEqual(self.diff(), ([], [(rel, name)]))

    def test_reviewed_application_that_drops_ksops_is_missing(self) -> None:
        rel, name = sorted(MODULE.KSOPS_APPLICATIONS)[0]
        self.write_reviewed(skip=rel)
        self.write(rel, application(name, plugin=None))
        self.assertEqual(self.diff(), ([], [(rel, name)]))

    # -- negative: both ----------------------------------------------------

    def test_renamed_application_in_a_reviewed_file_fails_both_ways(self) -> None:
        rel, name = sorted(MODULE.KSOPS_APPLICATIONS)[0]
        self.write_reviewed(skip=rel)
        self.write(rel, application("impostor"))
        self.assertEqual(self.diff(), ([(rel, "impostor")], [(rel, name)]))

    def test_moved_application_fails_both_ways(self) -> None:
        rel, name = sorted(MODULE.KSOPS_APPLICATIONS)[0]
        self.write_reviewed(skip=rel)
        self.write("gitops/elsewhere/moved.yaml", application(name))
        self.assertEqual(self.diff(), ([("gitops/elsewhere/moved.yaml", name)], [(rel, name)]))

    def test_empty_tree_reports_every_reviewed_application_missing(self) -> None:
        (self.root / "gitops").mkdir()
        self.assertEqual(self.diff(), ([], sorted(MODULE.KSOPS_APPLICATIONS)))


class KsopsReviewedShapeAndTrees(unittest.TestCase):
    """Adversarial cases against a copy of the real reviewed trees (D8, review verdict 2026-10-09).

    Matching a (file, name) pair is not enough: a reviewed Application could be retargeted,
    a reviewed tree could run a second executable, and Application objects can reach ksops
    through routes the first allowlist did not scan. Every case here mutates a copy of the
    real repository subset and asserts that one of the three checks rejects it.
    """

    @classmethod
    def setUpClass(cls) -> None:
        cls._template_dir = tempfile.TemporaryDirectory()
        template = Path(cls._template_dir.name)
        shutil.copy2(ROOT / ".sops.yaml", template / ".sops.yaml")
        shutil.copytree(ROOT / "gitops", template / "gitops")
        for path, _namespace in MODULE.KSOPS_SHAPE.values():
            shutil.copytree(ROOT / path, template / path, dirs_exist_ok=True)
        cls.template = template

    @classmethod
    def tearDownClass(cls) -> None:
        cls._template_dir.cleanup()

    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.root = Path(self._tmp.name) / "repo"
        shutil.copytree(self.template, self.root)

    def tearDown(self) -> None:
        self._tmp.cleanup()

    # -- helpers -----------------------------------------------------------

    def write(self, rel: str, text: str) -> None:
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8", newline="\n")

    def edit(self, rel: str, old: str, new: str) -> None:
        path = self.root / rel
        text = path.read_text(encoding="utf-8")
        self.assertIn(old, text, f"{rel} no longer contains the text this case mutates")
        path.write_text(text.replace(old, new, 1), encoding="utf-8", newline="\n")

    def results(self) -> dict:
        discovery = MODULE.discover_ksops(self.root)
        unexpected, missing = MODULE.ksops_allowlist_diff(set(discovery.apps))
        return {
            "unexpected": unexpected,
            "missing": missing,
            "discovery": discovery.errors,
            "shape": MODULE.check_ksops_shapes(self.root, discovery.apps),
            "tree": MODULE.check_ksops_trees(self.root, discovery.apps, MODULE.ksops_recipients(self.root)),
        }

    def assertRejected(self, key: str, fragment: str | None = None) -> dict:
        got = self.results()
        self.assertTrue(got[key], f"expected the {key} check to reject this case, got {got}")
        if fragment:
            self.assertTrue(any(fragment in e if isinstance(e, str) else fragment in str(e) for e in got[key]), f"{fragment!r} not in {got[key]}")
        return got

    NATS = "kubernetes/applications/temporal-nats-workers"
    WORKERS = "kubernetes/applications/temporal-workers"
    APP = (
        "apiVersion: argoproj.io/v1alpha1\nkind: Application\nmetadata:\n  name: {name}\n  namespace: argocd\n"
        "spec:\n  project: veridex\n  source:\n    repoURL: https://github.com/veridexaicom-source/Veridex-Platform.git\n"
        "    targetRevision: main\n    path: {path}\n    plugin:\n      name: ksops\n"
        "  destination:\n    server: https://kubernetes.default.svc\n    namespace: veridex-workers\n"
    )

    # -- positive ----------------------------------------------------------

    def test_the_reviewed_trees_pass_every_check(self) -> None:
        self.assertEqual(self.results(), {"unexpected": [], "missing": [], "discovery": [], "shape": [], "tree": []})

    def test_the_real_repository_passes_every_check(self) -> None:
        discovery = MODULE.discover_ksops(ROOT)
        self.assertEqual(discovery.errors, [])
        self.assertEqual(MODULE.check_ksops_shapes(ROOT, discovery.apps), [])
        self.assertEqual(MODULE.check_ksops_trees(ROOT, discovery.apps, MODULE.ksops_recipients(ROOT)), [])
        self.assertEqual(MODULE.check_application_graphs(ROOT, discovery), [])

    def test_the_shape_table_and_the_allowlist_are_the_same_set(self) -> None:
        self.assertEqual(MODULE.KSOPS_APPLICATIONS, frozenset(MODULE.KSOPS_SHAPE))
        self.assertEqual(len(MODULE.KSOPS_APPLICATIONS), 14)

    # -- A2-A7: routes to the plugin the first allowlist did not scan -------

    def test_a2_json_application_is_detected(self) -> None:
        doc = '{"apiVersion":"argoproj.io/v1alpha1","kind":"Application","metadata":{"name":"rogue-json"},"spec":{"project":"veridex","source":{"repoURL":"x","targetRevision":"main","path":"kubernetes/x","plugin":{"name":"ksops"}}}}'
        self.write("gitops/applications/rogue.json", doc)
        self.assertEqual(self.assertRejected("unexpected")["unexpected"], [("gitops/applications/rogue.json", "rogue-json")])

    def test_a3_application_inside_a_list_is_detected(self) -> None:
        body = self.APP.format(name="rogue-list", path=self.NATS)
        indented = "\n".join("    " + line if line else line for line in body.splitlines())
        self.write("gitops/applications/rogue-list.yaml", "apiVersion: v1\nkind: List\nitems:\n  - " + indented.lstrip() + "\n")
        self.assertEqual(self.assertRejected("unexpected")["unexpected"], [("gitops/applications/rogue-list.yaml", "rogue-list")])

    def test_a4_application_rendered_by_a_reviewed_tree_is_rejected(self) -> None:
        self.write(f"{self.NATS}/rogue-app.yaml", self.APP.format(name="rogue-nested", path="kubernetes/platform/messaging/nats"))
        self.edit(f"{self.NATS}/kustomization.yaml", "  - nats-client-egress.yaml\n", "  - nats-client-egress.yaml\n  - rogue-app.yaml\n")
        self.assertRejected("discovery", "declared outside gitops/")

    def test_a5_applicationset_with_a_templated_plugin_name_is_rejected(self) -> None:
        self.write("gitops/applications/fleet.yaml", "apiVersion: argoproj.io/v1alpha1\nkind: ApplicationSet\nmetadata:\n  name: fleet\n"
                   "spec:\n  goTemplate: true\n  generators:\n    - list:\n        elements:\n          - plugin: ksops\n"
                   "  template:\n    metadata:\n      name: fleet-app\n    spec:\n      project: veridex\n      source:\n        repoURL: x\n"
                   "        path: kubernetes/x\n        plugin:\n          name: '{{.plugin}}'\n")
        got = self.assertRejected("discovery", "ApplicationSet")
        self.assertEqual(got["unexpected"], [("gitops/applications/fleet.yaml", "fleet")])

    def test_a6_applicationset_template_patch_is_rejected(self) -> None:
        self.write("gitops/applications/fleet2.yaml", "apiVersion: argoproj.io/v1alpha1\nkind: ApplicationSet\nmetadata:\n  name: fleet2\n"
                   "spec:\n  generators:\n    - list:\n        elements:\n          - x: y\n"
                   "  template:\n    metadata:\n      name: fleet2-app\n    spec:\n      project: veridex\n      source:\n        repoURL: x\n        path: kubernetes/x\n"
                   "  templatePatch: |\n    spec:\n      source:\n        plugin:\n          name: ksops\n")
        self.assertRejected("discovery", "ApplicationSet")

    def test_a7_applicationset_generator_level_template_is_rejected(self) -> None:
        self.write("gitops/applications/fleet3.yaml", "apiVersion: argoproj.io/v1alpha1\nkind: ApplicationSet\nmetadata:\n  name: fleet3\n"
                   "spec:\n  generators:\n    - list:\n        elements:\n          - x: y\n        template:\n          spec:\n            source:\n              plugin:\n                name: ksops\n"
                   "  template:\n    metadata:\n      name: fleet3-app\n    spec:\n      project: veridex\n      source:\n        repoURL: x\n        path: kubernetes/x\n")
        self.assertRejected("discovery", "ApplicationSet")

    def test_any_applicationset_fails_closed_even_without_ksops(self) -> None:
        self.write("gitops/applications/plain-set.yaml", "apiVersion: argoproj.io/v1alpha1\nkind: ApplicationSet\nmetadata:\n  name: plain-set\nspec:\n  generators: []\n")
        self.assertRejected("discovery", "ApplicationSet")

    def test_an_empty_or_templated_plugin_counts_as_ksops(self) -> None:
        for plugin in ("plugin: {}\n", "plugin:\n      name: '{{ x }}'\n"):
            with self.subTest(plugin=plugin):
                self.write("gitops/applications/auto.yaml", self.APP.format(name="auto", path=self.NATS).replace("plugin:\n      name: ksops\n", plugin))
                self.assertIn(("gitops/applications/auto.yaml", "auto"), self.results()["unexpected"])

    def test_a15_unparseable_file_fails_closed(self) -> None:
        self.write("gitops/applications/tagged.yaml", "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: x\ndata:\n  a: !Custom y\n")
        self.assertRejected("discovery", "unparseable")

    def test_a_json_file_that_is_not_json_fails_closed(self) -> None:
        self.write("kubernetes/applications/temporal-workers/broken.json", "{not json")
        self.assertRejected("discovery", "unparseable")

    def test_duplicate_name_in_one_file_is_rejected(self) -> None:
        rel = "gitops/applications/temporal-workers.yaml"
        text = (self.root / rel).read_text(encoding="utf-8")
        self.write(rel, text + "---\n" + self.APP.format(name="temporal-workers", path=self.NATS))
        self.assertRejected("discovery", "more than one ksops Application")

    def test_application_rendering_from_outside_kubernetes_is_rejected(self) -> None:
        self.write("gitops/applications/odd.yaml", self.APP.format(name="odd", path="services/odd").replace("    plugin:\n      name: ksops\n", ""))
        self.assertRejected("discovery", "outside kubernetes/")

    # -- A8, A9, A13, A14: an allowlisted name is not enough ----------------

    def test_a8_retargeted_path_is_rejected(self) -> None:
        self.edit("gitops/applications/temporal-nats-workers.yaml", f"path: {self.NATS}", "path: kubernetes/platform/messaging/nats")
        self.assertRejected("shape", "source differs")

    def test_a9_unprotected_branch_revision_is_rejected(self) -> None:
        self.edit("gitops/applications/temporal-workers.yaml", "targetRevision: main", "targetRevision: unprotected-branch")
        self.assertRejected("shape", "source differs")

    def test_wrong_repository_is_rejected(self) -> None:
        self.edit("gitops/applications/temporal-workers.yaml", "veridexaicom-source/Veridex-Platform", "someone-else/Veridex-Platform")
        self.assertRejected("shape", "source differs")

    def test_a13_plugin_env_is_rejected(self) -> None:
        self.edit("gitops/applications/temporal-workers.yaml", "    plugin:\n      name: ksops\n", "    plugin:\n      name: ksops\n      env:\n        - name: X\n          value: y\n")
        self.assertRejected("shape", "source differs")

    def test_a14_second_ksops_source_is_rejected(self) -> None:
        rel = "gitops/applications/temporal-workers.yaml"
        self.edit(rel, "  source:\n    repoURL: https://github.com/veridexaicom-source/Veridex-Platform.git\n    targetRevision: main\n    path: kubernetes/applications/temporal-workers\n    plugin:\n      name: ksops\n",
                  "  sources:\n    - repoURL: https://github.com/veridexaicom-source/Veridex-Platform.git\n      targetRevision: main\n      path: kubernetes/applications/temporal-workers\n      plugin:\n        name: ksops\n"
                  "    - repoURL: https://github.com/veridexaicom-source/Veridex-Platform.git\n      targetRevision: main\n      path: kubernetes/applications/auth-service\n      plugin:\n        name: ksops\n")
        self.assertRejected("shape", "source differs")

    def test_other_project_or_namespace_is_rejected(self) -> None:
        self.edit("gitops/applications/temporal-workers.yaml", "project: veridex", "project: default")
        self.assertRejected("shape", "project or destination")
        self.tearDown()
        self.setUp()
        self.edit("gitops/applications/temporal-nats-workers.yaml", "namespace: veridex-workers", "namespace: kube-system")
        self.assertRejected("shape", "project or destination")

    # -- A10-A12 and more: what a reviewed tree may run --------------------

    def test_a10_second_executable_in_the_generator_is_rejected(self) -> None:
        self.edit(f"{self.NATS}/ksops-generator.yaml", "path: ksops", "path: ./render.sh")
        self.write(f"{self.NATS}/render.sh", "#!/bin/sh\nexit 0\n")
        self.assertRejected("tree", "not exactly the reviewed ksops exec")

    def test_a11_exec_transformer_is_rejected(self) -> None:
        self.write(f"{self.WORKERS}/t.yaml", "apiVersion: example.invalid/v1\nkind: Anything\nmetadata:\n  name: t\n  annotations:\n    config.kubernetes.io/function: |\n      exec:\n        path: /bin/sh\n")
        self.edit(f"{self.WORKERS}/kustomization.yaml", "generators:\n  - ksops-generator.yaml\n", "generators:\n  - ksops-generator.yaml\ntransformers:\n  - t.yaml\n")
        got = self.assertRejected("tree", "kustomization key 'transformers' is not in the allowed set")
        self.assertTrue(any("KRM function annotation outside" in e for e in got["tree"]))

    def test_a12_input_traversal_is_rejected(self) -> None:
        self.edit(f"{self.NATS}/ksops-generator.yaml", "  - ./nats-jetstream-credentials.enc.yaml", "  - ./nats-jetstream-credentials.enc.yaml\n  - ../../platform/messaging/nats/nats-users.enc.yaml")
        self.assertRejected("tree", "must be ./<name>.enc.yaml in the same directory")

    def test_an_input_that_starts_with_dot_slash_but_leaves_the_directory_is_rejected(self) -> None:
        # Passes the "./" and ".enc.yaml" shape tests; only the same-directory test stops it.
        self.edit(f"{self.NATS}/ksops-generator.yaml", "  - ./nats-jetstream-credentials.enc.yaml", "  - ./nats-jetstream-credentials.enc.yaml\n  - ./../temporal-workers/ghcr-pull.enc.yaml")
        self.assertRejected("tree", "must be ./<name>.enc.yaml in the same directory")
        self.tearDown()
        self.setUp()
        self.write(f"{self.NATS}/sub/x.enc.yaml", "x: y\n")
        self.edit(f"{self.NATS}/ksops-generator.yaml", "  - ./nats-jetstream-credentials.enc.yaml", "  - ./nats-jetstream-credentials.enc.yaml\n  - ./sub/x.enc.yaml")
        self.assertRejected("tree", "must be ./<name>.enc.yaml in the same directory")

    def test_a_generator_with_extra_fields_is_rejected(self) -> None:
        self.edit(f"{self.NATS}/ksops-generator.yaml", "files:\n", "argsOneLiner: x\nfiles:\n")
        self.assertRejected("tree", "not exactly the reviewed ksops exec")

    def test_a_generator_in_another_directory_is_rejected(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "  - ksops-generator.yaml", "  - ../temporal-workers/ksops-generator.yaml")
        self.assertRejected("tree", "must be a file in the same directory")

    def test_a_function_annotation_in_a_sibling_file_is_rejected(self) -> None:
        self.write(f"{self.NATS}/extra.yaml", "metadata:\n  annotations:\n    config.kubernetes.io/function: |\n      exec:\n        path: ksops\n")
        self.assertRejected("tree", "KRM function annotation outside")

    def test_remote_resource_is_rejected(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "  - nats-client-egress.yaml\n", "  - nats-client-egress.yaml\n  - https://example.invalid/x.yaml\n")
        self.assertRejected("tree", "remote, unusable or missing")

    def test_a_forbidden_kustomize_field_is_rejected(self) -> None:
        for name in ("transformers", "validators", "components", "helmCharts", "helmGlobals", "openapi", "configurations", "crds",
                     "patches", "patchesStrategicMerge", "patchesJson6902", "replacements", "namePrefix", "nameSuffix", "secretGenerator",
                     "configMapGenerator", "images", "replicas", "sortOptions", "buildMetadata", "someFutureKey"):
            with self.subTest(field=name):
                self.tearDown()
                self.setUp()
                path = self.root / self.NATS / "kustomization.yaml"
                path.write_text(path.read_text(encoding="utf-8") + f"{name}:\n  - x\n", encoding="utf-8", newline="\n")
                self.assertRejected("tree", f"kustomization key '{name}' is not in the allowed set")

    def test_a_plaintext_value_in_an_input_is_rejected(self) -> None:
        rel = f"{self.NATS}/nats-jetstream-credentials.enc.yaml"
        doc = yaml.safe_load((self.root / rel).read_text(encoding="utf-8"))
        key = next(iter(doc["stringData"]))
        doc["stringData"][key] = "not-encrypted"
        self.write(rel, yaml.safe_dump(doc))
        self.assertRejected("tree", "not sealed to both recipients")

    def test_an_input_sealed_to_a_different_recipient_is_rejected(self) -> None:
        rel = f"{self.NATS}/nats-jetstream-credentials.enc.yaml"
        doc = yaml.safe_load((self.root / rel).read_text(encoding="utf-8"))
        doc["sops"]["age"] = doc["sops"]["age"][:1]
        self.write(rel, yaml.safe_dump(doc))
        self.assertRejected("tree", "not sealed to both recipients")

    def test_an_input_without_a_mac_is_rejected(self) -> None:
        rel = f"{self.NATS}/nats-jetstream-credentials.enc.yaml"
        doc = yaml.safe_load((self.root / rel).read_text(encoding="utf-8"))
        doc["sops"].pop("mac")
        self.write(rel, yaml.safe_dump(doc))
        self.assertRejected("tree", "not sealed to both recipients")

    def test_an_input_that_is_not_a_secret_in_the_destination_is_rejected(self) -> None:
        rel = f"{self.NATS}/nats-jetstream-credentials.enc.yaml"
        doc = yaml.safe_load((self.root / rel).read_text(encoding="utf-8"))
        doc["metadata"]["namespace"] = "argocd"
        self.write(rel, yaml.safe_dump(doc))
        self.assertRejected("tree", "must be a Secret with metadata.namespace explicitly")

    def test_an_uppercase_extension_does_not_hide_an_application(self) -> None:
        self.write("gitops/applications/SNEAKY.YAML", self.APP.format(name="sneaky", path=self.NATS))
        self.assertEqual(self.assertRejected("unexpected")["unexpected"], [("gitops/applications/SNEAKY.YAML", "sneaky")])

    def test_a_resource_directory_outside_kubernetes_is_rejected(self) -> None:
        self.write("services/x/kustomization.yaml", "apiVersion: kustomize.config.k8s.io/v1beta1\nkind: Kustomization\nresources: []\n")
        self.edit(f"{self.NATS}/kustomization.yaml", "  - nats-client-egress.yaml\n", "  - nats-client-egress.yaml\n  - ../../../services/x\n")
        self.assertRejected("tree", "leaves the reviewed tree")

    # -- A16 and the removal cases -----------------------------------------

    def test_a16_removed_allowlisted_application_is_missing(self) -> None:
        (self.root / "gitops/applications/temporal-nats-workers.yaml").unlink()
        self.assertEqual(self.assertRejected("missing")["missing"], [("gitops/applications/temporal-nats-workers.yaml", "temporal-nats-workers")])

    def test_a_missing_project_source_repo_fails_the_shape_check(self) -> None:
        self.edit("gitops/projects/veridex.yaml", "  sourceRepos:\n    - https://github.com/veridexaicom-source/Veridex-Platform.git\n", "  sourceRepos:\n    - https://github.com/veridexaicom-source/Veridex-Platform.git\n    - https://example.invalid/other.git\n")
        self.assertRejected("shape", "sourceRepos must name exactly this repository")


class KsopsSecondReviewAdversarial(unittest.TestCase):
    """Cases from the second independent review of PR 581 (N1 to N10), run against a copy of the whole
    gitops/ and kubernetes/ trees, so a route through any directory is visible. Each mutation must make a
    check fail; the CLI cases also prove that static() and main() wire those checks into the exit code."""

    NATS = "kubernetes/applications/temporal-nats-workers"
    APP = (
        "apiVersion: argoproj.io/v1alpha1\nkind: Application\nmetadata:\n  name: {name}\n  namespace: argocd\n"
        "spec:\n  project: veridex\n  source:\n    repoURL: https://github.com/veridexaicom-source/Veridex-Platform.git\n"
        "    targetRevision: attacker\n    path: {path}\n    plugin:\n      name: ksops\n"
        "  destination:\n    server: https://kubernetes.default.svc\n    namespace: argocd\n"
    )

    @classmethod
    def setUpClass(cls) -> None:
        cls._template_dir = tempfile.TemporaryDirectory()
        template = Path(cls._template_dir.name)
        shutil.copy2(ROOT / ".sops.yaml", template / ".sops.yaml")
        shutil.copytree(ROOT / "gitops", template / "gitops")
        shutil.copytree(ROOT / "kubernetes", template / "kubernetes")
        (template / "scripts").mkdir()
        shutil.copy2(ROOT / "scripts" / "verify-sops-age.py", template / "scripts" / "verify-sops-age.py")
        cls.template = template

    @classmethod
    def tearDownClass(cls) -> None:
        cls._template_dir.cleanup()

    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.root = Path(self._tmp.name) / "repo"
        shutil.copytree(self.template, self.root)

    def tearDown(self) -> None:
        self._tmp.cleanup()

    def write(self, rel: str, text: str) -> None:
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8", newline="\n")

    def edit(self, rel: str, old: str, new: str) -> None:
        path = self.root / rel
        text = path.read_text(encoding="utf-8")
        self.assertIn(old, text, rel)
        path.write_text(text.replace(old, new, 1), encoding="utf-8", newline="\n")

    def errors(self) -> dict:
        discovery = MODULE.discover_ksops(self.root)
        unexpected, missing = MODULE.ksops_allowlist_diff(set(discovery.apps))
        return {
            "unexpected": unexpected,
            "missing": missing,
            "discovery": discovery.errors,
            "graph": MODULE.check_application_graphs(self.root, discovery),
            "shape": MODULE.check_ksops_shapes(self.root, discovery.apps),
            "tree": MODULE.check_ksops_trees(self.root, discovery.apps, MODULE.ksops_recipients(self.root)),
        }

    def rejected_by(self, key: str, fragment: str) -> None:
        got = self.errors()
        self.assertTrue(any(fragment in str(e) for e in got[key]), f"{fragment!r} not in {key}: {got}")

    def cli(self) -> subprocess.CompletedProcess:
        return subprocess.run([sys.executable, str(self.root / "scripts" / "verify-sops-age.py")], cwd=self.root, text=True, capture_output=True, check=False)

    # -- the baseline ---------------------------------------------------------

    def test_the_copied_trees_pass_every_check(self) -> None:
        self.assertEqual({k: v for k, v in self.errors().items() if v}, {})

    def test_the_cli_passes_on_the_unmodified_copy(self) -> None:
        result = self.cli()
        self.assertEqual(result.returncode, 0, result.stdout[-2000:] + result.stderr[-1000:])

    # -- N1: jsonnet ----------------------------------------------------------

    def test_n1_a_jsonnet_file_under_gitops_is_rejected(self) -> None:
        self.write("gitops/applications/rogue.jsonnet", '{ apiVersion: "argoproj.io/v1alpha1", kind: "Application" }\n')
        self.rejected_by("discovery", "jsonnet file is not reviewable")

    def test_n1_a_libsonnet_file_under_kubernetes_is_rejected(self) -> None:
        self.write("kubernetes/applications/site/lib.libsonnet", "{}\n")
        self.rejected_by("discovery", "jsonnet file is not reviewable")

    # -- N2: a kustomization base outside the scanned trees ---------------------

    def _n2(self) -> None:
        self.write("services/evil/app.yaml", self.APP.format(name="evil", path="kubernetes/applications/temporal-nats-workers"))
        self.write("kubernetes/applications/site/kustomization.yaml", "apiVersion: kustomize.config.k8s.io/v1beta1\nkind: Kustomization\nresources:\n  - deployment.yaml\n  - ../../../services/evil\n")

    def test_n2_a_base_outside_kubernetes_under_a_plain_application_is_rejected(self) -> None:
        self._n2()
        self.rejected_by("graph", "leaves kubernetes/")

    def test_n2_the_cli_rejects_it(self) -> None:
        self._n2()
        result = self.cli()
        self.assertEqual(result.returncode, 1)
        self.assertIn("FAIL  every Application's kustomize graph stays inside kubernetes/", result.stdout)

    def test_n2_a_remote_base_under_a_non_ksops_application_is_rejected(self) -> None:
        self.write("kubernetes/applications/site/kustomization.yaml", "resources:\n  - deployment.yaml\n  - git@github.com:attacker/repo.git//evil\n")
        self.rejected_by("graph", "remote, unusable or missing")

    def test_n2_a_https_base_under_a_non_ksops_application_is_rejected(self) -> None:
        self.write("kubernetes/applications/site/kustomization.yaml", "resources:\n  - deployment.yaml\n  - https://example.invalid/base\n")
        self.rejected_by("graph", "remote, unusable or missing")

    def test_n2_a_non_manifest_file_resource_under_a_non_ksops_application_is_rejected(self) -> None:
        self.write("kubernetes/applications/site/hidden.txt", "kind: Application\n")
        self.write("kubernetes/applications/site/kustomization.yaml", "resources:\n  - deployment.yaml\n  - hidden.txt\n")
        self.rejected_by("graph", "not a scanned manifest file")

    def test_a_kustomization_under_gitops_is_rejected(self) -> None:
        self.write("gitops/kustomization.yaml", "resources: []\npatches:\n  - path: p.yaml\n")
        self.rejected_by("discovery", "gitops/ must stay plain manifests")

    def test_a_chart_under_gitops_is_rejected(self) -> None:
        self.write("gitops/Chart.yaml", "apiVersion: v2\nname: x\nversion: 0.0.1\n")
        self.rejected_by("discovery", "gitops/ must stay plain manifests")

    # -- N3 and N4: resource entries inside a ksops tree ------------------------

    def test_n3_a_txt_resource_holding_an_application_is_rejected(self) -> None:
        self.write(f"{self.NATS}/app.txt", self.APP.format(name="smuggled", path=self.NATS))
        self.edit(f"{self.NATS}/kustomization.yaml", "  - nats-client-egress.yaml\n", "  - nats-client-egress.yaml\n  - app.txt\n")
        self.rejected_by("tree", "is not a scanned manifest")

    def test_n3_the_cli_rejects_it(self) -> None:
        self.write(f"{self.NATS}/app.txt", self.APP.format(name="smuggled", path=self.NATS))
        self.edit(f"{self.NATS}/kustomization.yaml", "  - nats-client-egress.yaml\n", "  - nats-client-egress.yaml\n  - app.txt\n")
        result = self.cli()
        self.assertEqual(result.returncode, 1)
        self.assertIn("FAIL  every ksops tree runs only the reviewed generator on sealed inputs", result.stdout)

    def test_n3_a_resource_file_outside_the_tree_is_rejected(self) -> None:
        self.write("kubernetes/elsewhere/x.yaml", "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: x\n")
        self.edit(f"{self.NATS}/kustomization.yaml", "  - nats-client-egress.yaml\n", "  - nats-client-egress.yaml\n  - ../../elsewhere/x.yaml\n")
        self.rejected_by("tree", "leaves the reviewed tree")

    def test_n3_a_missing_resource_is_rejected(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "  - nats-client-egress.yaml\n", "  - nats-client-egress.yaml\n  - does-not-exist.yaml\n")
        self.rejected_by("tree", "remote, unusable or missing")

    def test_n4_an_scp_style_remote_resource_is_rejected(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "  - nats-client-egress.yaml\n", "  - nats-client-egress.yaml\n  - git@github.com:attacker/repo.git//evil\n")
        self.rejected_by("tree", "remote, unusable or missing")

    def test_n4_a_non_string_resource_is_rejected(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "  - nats-client-egress.yaml\n", "  - nats-client-egress.yaml\n  - {a: b}\n")
        self.rejected_by("tree", "remote, unusable or missing")

    # -- N5 and N6: transformers that copy or move the decrypted Secret ----------

    def test_n5_replacements_are_rejected(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "generators:\n", "replacements:\n  - source: {kind: Secret, name: nats-jetstream-credentials, fieldPath: data.deadletter-mover-password}\n    targets:\n      - select: {kind: ConfigMap}\n        fieldPaths: [data.leak]\ngenerators:\n")
        self.rejected_by("tree", "kustomization key 'replacements' is not in the allowed set")

    def test_n6_patches_moving_the_secret_are_rejected(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "generators:\n", "patches:\n  - target: {kind: Secret}\n    patch: |-\n      - op: replace\n        path: /metadata/namespace\n        value: kube-system\ngenerators:\n")
        self.rejected_by("tree", "kustomization key 'patches' is not in the allowed set")

    def test_n6_the_cli_rejects_a_patch(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "generators:\n", "patches:\n  - path: p.yaml\ngenerators:\n")
        result = self.cli()
        self.assertEqual(result.returncode, 1)

    def test_a_kustomization_namespace_that_differs_from_the_review_is_rejected(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "generators:\n", "namespace: kube-system\ngenerators:\n")
        self.rejected_by("tree", "differs from the reviewed destination")

    def test_a_kustomization_namespace_equal_to_the_review_is_accepted(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "generators:\n", "namespace: veridex-workers\ngenerators:\n")
        self.assertEqual(self.errors()["tree"], [])

    # -- N7, N8, N10 -------------------------------------------------------------

    def test_n7_a_top_level_sequence_document_is_rejected(self) -> None:
        self.write("gitops/applications/seq.yaml", "- kind: Application\n  metadata: {name: x}\n")
        self.rejected_by("discovery", "top-level list document is not a manifest")

    def test_n7_a_top_level_scalar_document_is_rejected(self) -> None:
        self.write("gitops/applications/scalar.yaml", "just a string\n")
        self.rejected_by("discovery", "top-level str document is not a manifest")

    def test_n8_legacy_function_annotation_keys_in_a_sibling_file_are_rejected(self) -> None:
        for marker in ("config.k8s.io/function", "configFn"):
            with self.subTest(marker=marker):
                self.tearDown()
                self.setUp()
                self.write(f"{self.NATS}/legacy.yaml", f"metadata:\n  annotations:\n    {marker}: |\n      exec:\n        path: ksops\n")
                self.rejected_by("tree", "KRM function annotation outside")

    def test_n10_list_shaped_secret_data_is_an_error_not_a_crash(self) -> None:
        rel = f"{self.NATS}/nats-jetstream-credentials.enc.yaml"
        doc = yaml.safe_load((self.root / rel).read_text(encoding="utf-8"))
        doc["stringData"] = ["a", "b"]
        (self.root / rel).write_text(yaml.safe_dump(doc), encoding="utf-8", newline="\n")
        self.rejected_by("tree", "data and stringData must be mappings")

    # -- parser differentials ----------------------------------------------------

    def test_a_repeated_key_in_an_application_is_rejected(self) -> None:
        text = self.APP.format(name="dup", path=self.NATS).replace("    plugin:\n      name: ksops\n", "    plugin:\n      name: benign\n    plugin:\n      name: ksops\n")
        self.write("gitops/applications/dup.yaml", text)
        self.rejected_by("discovery", "unparseable (ConstructorError)")

    def test_a_repeated_key_in_a_json_application_is_rejected(self) -> None:
        self.write("gitops/applications/dup.json", '{"kind": "Application", "kind": "ConfigMap", "metadata": {"name": "x"}}')
        self.rejected_by("discovery", "unparseable")

    def test_a_repeated_key_in_a_kustomization_is_rejected(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "generators:\n", "namespace: veridex-workers\nnamespace: veridex-workers\ngenerators:\n")
        self.rejected_by("tree", "unparseable")

    # -- third review: strict loader everywhere, explicit input namespace, symlinks --

    def test_a_repeated_key_in_sops_yaml_stops_the_cli(self) -> None:
        self.edit(".sops.yaml", "creation_rules:\n", "creation_rules:\n")
        text = (self.root / ".sops.yaml").read_text(encoding="utf-8")
        (self.root / ".sops.yaml").write_text(text + "creation_rules: []\n", encoding="utf-8", newline="\n")
        result = self.cli()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("duplicate key", result.stdout + result.stderr)

    def test_ksops_recipients_rejects_a_repeated_key_on_its_own(self) -> None:
        text = (self.root / ".sops.yaml").read_text(encoding="utf-8")
        (self.root / ".sops.yaml").write_text(text + "creation_rules: []\n", encoding="utf-8", newline="\n")
        with self.assertRaises(yaml.YAMLError):
            MODULE.ksops_recipients(self.root)

    def test_a_repeated_key_in_the_project_file_stops_the_cli(self) -> None:
        path = self.root / "gitops/projects/veridex.yaml"
        path.write_text(path.read_text(encoding="utf-8") + "spec:\n  sourceRepos: []\n", encoding="utf-8", newline="\n")
        result = self.cli()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("duplicate key", result.stdout + result.stderr)

    def test_an_input_without_an_explicit_namespace_is_rejected(self) -> None:
        rel = f"{self.NATS}/nats-jetstream-credentials.enc.yaml"
        doc = yaml.safe_load((self.root / rel).read_text(encoding="utf-8"))
        del doc["metadata"]["namespace"]
        (self.root / rel).write_text(yaml.safe_dump(doc), encoding="utf-8", newline="\n")
        self.rejected_by("tree", "metadata.namespace explicitly")

    def _symlink(self, link: Path, target: Path) -> None:
        try:
            link.symlink_to(target, target_is_directory=target.is_dir())
        except (OSError, NotImplementedError):
            self.skipTest("symlinks cannot be created in this environment")

    def test_a_symlinked_file_under_gitops_is_rejected(self) -> None:
        self._symlink(self.root / "gitops/applications/link.yaml", self.root / "gitops/applications/site.yaml")
        self.rejected_by("discovery", "a symlink is not reviewable")

    def test_a_symlinked_directory_under_kubernetes_is_rejected(self) -> None:
        self._symlink(self.root / "kubernetes/applications/site-link", self.root / "kubernetes/applications/site")
        self.rejected_by("discovery", "a symlink is not reviewable")

    # -- Tier 2 reading: every Application field and every label or annotation value is bound ------

    TW = "gitops/applications/temporal-workers.yaml"
    TW_TREE = "kubernetes/applications/temporal-workers"

    def test_the_destination_name_instead_of_the_server_is_rejected(self) -> None:
        self.edit(self.TW, "    server: https://kubernetes.default.svc\n", "    name: in-cluster\n")
        self.rejected_by("shape", "spec.destination must be exactly")

    def test_a_different_destination_server_is_rejected(self) -> None:
        self.edit(self.TW, "server: https://kubernetes.default.svc", "server: https://attacker.invalid:6443")
        self.rejected_by("shape", "spec.destination must be exactly")

    def test_an_extra_destination_key_is_rejected(self) -> None:
        self.edit(self.TW, "    namespace: veridex-workers\n  syncPolicy:", "    namespace: veridex-workers\n    name: other\n  syncPolicy:")
        self.rejected_by("shape", "spec.destination must be exactly")

    def test_a_different_application_namespace_is_rejected(self) -> None:
        self.edit(self.TW, "  name: temporal-workers\n  namespace: argocd\n", "  name: temporal-workers\n  namespace: kube-system\n")
        self.rejected_by("shape", "metadata.namespace must be argocd")

    def test_a_sync_annotation_other_than_the_wave_is_rejected(self) -> None:
        self.edit(self.TW, '    argocd.argoproj.io/sync-wave: "5"\n', '    argocd.argoproj.io/sync-wave: "5"\n    argocd.argoproj.io/sync-options: Prune=false\n')
        self.rejected_by("shape", "is allowed in metadata.annotations")

    def test_an_added_finalizer_is_rejected(self) -> None:
        self.edit(self.TW, "  namespace: argocd\n  annotations:", "  namespace: argocd\n  finalizers:\n    - example.invalid/hold\n  annotations:")
        self.rejected_by("shape", "must not carry a finalizer")

    def test_an_extra_metadata_key_is_rejected(self) -> None:
        self.edit(self.TW, "  namespace: argocd\n  annotations:", "  namespace: argocd\n  labels:\n    x: y\n  annotations:")
        self.rejected_by("shape", "unreviewed metadata key")

    def test_an_extra_spec_key_is_rejected(self) -> None:
        self.edit(self.TW, "spec:\n  project: veridex\n", "spec:\n  project: veridex\n  revisionHistoryLimit: 1\n")
        self.rejected_by("shape", "unreviewed spec key")

    def test_an_extra_top_level_key_is_rejected(self) -> None:
        self.edit(self.TW, "spec:\n  project: veridex\n", "status: {}\nspec:\n  project: veridex\n")
        self.rejected_by("shape", "unreviewed top-level key")

    def test_create_namespace_true_is_rejected(self) -> None:
        self.edit(self.TW, "CreateNamespace=false", "CreateNamespace=true")
        self.rejected_by("shape", "syncOptions may use only")

    def test_a_replace_or_no_prune_sync_option_is_rejected(self) -> None:
        for option in ("Replace=true", "Prune=false", "Delete=false", "ServerSideApply=true"):
            with self.subTest(option=option):
                self.tearDown()
                self.setUp()
                self.edit(self.TW, "      - CreateNamespace=false\n", f"      - CreateNamespace=false\n      - {option}\n")
                self.rejected_by("shape", "syncOptions may use only")

    def test_an_extra_sync_policy_key_is_rejected(self) -> None:
        self.edit(self.TW, "  syncPolicy:\n    automated:", "  syncPolicy:\n    managedNamespaceMetadata:\n      labels: {x: y}\n    automated:")
        self.rejected_by("shape", "unreviewed syncPolicy key")

    def test_changed_automation_is_rejected(self) -> None:
        self.edit(self.TW, "      prune: true\n", "      prune: false\n")
        self.rejected_by("shape", "syncPolicy.automated must be exactly")

    def test_a_changed_retry_policy_is_rejected(self) -> None:
        self.edit(self.TW, "      limit: 5\n", "      limit: 500\n")
        self.rejected_by("shape", "syncPolicy.retry differs")

    def test_ignore_differences_on_another_application_is_rejected(self) -> None:
        self.edit(self.TW, "  syncPolicy:\n    automated:", "  ignoreDifferences:\n    - group: \"\"\n      kind: Secret\n      jsonPointers:\n        - /data\n  syncPolicy:\n    automated:")
        self.rejected_by("shape", "spec.ignoreDifferences differs")

    def test_changed_ignore_differences_on_auth_service_is_rejected(self) -> None:
        self.edit("gitops/applications/auth-service.yaml", "        - /spec/replicas\n", "        - /spec/replicas\n        - /spec/template\n")
        self.rejected_by("shape", "spec.ignoreDifferences differs")

    def test_removed_ignore_differences_on_auth_service_is_rejected(self) -> None:
        path = self.root / "gitops/applications/auth-service.yaml"
        doc = yaml.safe_load(path.read_text(encoding="utf-8"))
        del doc["spec"]["ignoreDifferences"]
        path.write_text(yaml.safe_dump(doc), encoding="utf-8", newline="\n")
        self.rejected_by("shape", "spec.ignoreDifferences differs")

    def test_selector_rewriting_labels_are_rejected(self) -> None:
        self.edit(f"{self.TW_TREE}/kustomization.yaml", "includeSelectors: false", "includeSelectors: true")
        self.rejected_by("tree", "kustomization labels must be exactly")

    def test_extra_label_pairs_are_rejected(self) -> None:
        self.edit(f"{self.TW_TREE}/kustomization.yaml", "      app.kubernetes.io/part-of: veridex\n", "      app.kubernetes.io/part-of: veridex\n      injected: x\n")
        self.rejected_by("tree", "kustomization labels must be exactly")

    def test_label_fields_or_template_flags_are_rejected(self) -> None:
        self.edit(f"{self.TW_TREE}/kustomization.yaml", "    includeSelectors: false\n", "    includeSelectors: false\n    includeTemplates: true\n")
        self.rejected_by("tree", "kustomization labels must be exactly")

    def test_labels_added_to_a_tree_that_had_none_are_rejected(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "generators:\n", "labels:\n  - pairs: {x: y}\n    includeSelectors: true\ngenerators:\n")
        self.rejected_by("tree", "kustomization labels must be exactly")

    def test_common_annotations_other_than_the_wave_are_rejected(self) -> None:
        for key in ("argocd.argoproj.io/hook", "argocd.argoproj.io/sync-options", "argocd.argoproj.io/compare-options"):
            with self.subTest(key=key):
                self.tearDown()
                self.setUp()
                self.edit(f"{self.NATS}/kustomization.yaml", "generators:\n", f"commonAnnotations:\n  {key}: x\ngenerators:\n")
                self.rejected_by("tree", "commonAnnotations may carry only")

    def test_the_reviewed_common_annotation_is_accepted(self) -> None:
        self.edit(f"{self.NATS}/kustomization.yaml", "generators:\n", "commonAnnotations:\n  argocd.argoproj.io/sync-wave: \"-2\"\ngenerators:\n")
        self.assertEqual(self.errors()["tree"], [])

    def test_the_cli_rejects_a_destination_change(self) -> None:
        self.edit(self.TW, "server: https://kubernetes.default.svc", "server: https://attacker.invalid:6443")
        result = self.cli()
        self.assertEqual(result.returncode, 1)
        self.assertIn("FAIL  every reviewed ksops Application matches its reviewed shape", result.stdout)

    CMC = "gitops/infrastructure/cert-manager-credentials.yaml"

    def test_the_resources_finalizer_on_cert_manager_credentials_is_rejected(self) -> None:
        # With the finalizer, deleting or reverting the Application would cascade-delete the live Route53 Secret.
        self.edit(self.CMC, "  namespace: argocd\n  annotations:", "  namespace: argocd\n  finalizers:\n    - resources-finalizer.argocd.argoproj.io\n  annotations:")
        self.rejected_by("shape", "must not carry a finalizer")

    def test_sops_age_validation_must_keep_exactly_its_finalizer(self) -> None:
        path = self.root / "gitops/infrastructure/sops-age-validation.yaml"
        text = path.read_text(encoding="utf-8")
        self.assertIn("resources-finalizer.argocd.argoproj.io", text)
        path.write_text(text.replace("    - resources-finalizer.argocd.argoproj.io\n", "    - other.invalid/finalizer\n", 1), encoding="utf-8", newline="\n")
        self.rejected_by("shape", "metadata.finalizers must be exactly")

    def test_the_cli_rejects_a_finalizer_on_cert_manager_credentials(self) -> None:
        self.edit(self.CMC, "  namespace: argocd\n  annotations:", "  namespace: argocd\n  finalizers:\n    - resources-finalizer.argocd.argoproj.io\n  annotations:")
        result = self.cli()
        self.assertEqual(result.returncode, 1)
        self.assertIn("FAIL  every reviewed ksops Application matches its reviewed shape", result.stdout)


if __name__ == "__main__":
    unittest.main()
