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

    def test_the_shape_table_and_the_allowlist_are_the_same_set(self) -> None:
        self.assertEqual(MODULE.KSOPS_APPLICATIONS, frozenset(MODULE.KSOPS_SHAPE))
        self.assertEqual(len(MODULE.KSOPS_APPLICATIONS), 13)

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
        got = self.assertRejected("tree", "'transformers' is not allowed")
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
        self.assertRejected("tree", "remote or unusable resource")

    def test_a_forbidden_kustomize_field_is_rejected(self) -> None:
        for name in MODULE.KUSTOMIZE_FORBIDDEN:
            with self.subTest(field=name):
                self.tearDown()
                self.setUp()
                path = self.root / self.NATS / "kustomization.yaml"
                path.write_text(path.read_text(encoding="utf-8") + f"{name}:\n  - x\n", encoding="utf-8", newline="\n")
                self.assertRejected("tree", f"'{name}' is not allowed")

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
        self.assertRejected("tree", "must be a Secret in")

    def test_an_uppercase_extension_does_not_hide_an_application(self) -> None:
        self.write("gitops/applications/SNEAKY.YAML", self.APP.format(name="sneaky", path=self.NATS))
        self.assertEqual(self.assertRejected("unexpected")["unexpected"], [("gitops/applications/SNEAKY.YAML", "sneaky")])

    def test_a_resource_directory_outside_kubernetes_is_rejected(self) -> None:
        self.write("services/x/kustomization.yaml", "apiVersion: kustomize.config.k8s.io/v1beta1\nkind: Kustomization\nresources: []\n")
        self.edit(f"{self.NATS}/kustomization.yaml", "  - nats-client-egress.yaml\n", "  - nats-client-egress.yaml\n  - ../../../services/x\n")
        self.assertRejected("tree", "outside kubernetes/")

    # -- A16 and the removal cases -----------------------------------------

    def test_a16_removed_allowlisted_application_is_missing(self) -> None:
        (self.root / "gitops/applications/temporal-nats-workers.yaml").unlink()
        self.assertEqual(self.assertRejected("missing")["missing"], [("gitops/applications/temporal-nats-workers.yaml", "temporal-nats-workers")])

    def test_a_missing_project_source_repo_fails_the_shape_check(self) -> None:
        self.edit("gitops/projects/veridex.yaml", "  sourceRepos:\n    - https://github.com/veridexaicom-source/Veridex-Platform.git\n", "  sourceRepos:\n    - https://github.com/veridexaicom-source/Veridex-Platform.git\n    - https://example.invalid/other.git\n")
        self.assertRejected("shape", "sourceRepos must name exactly this repository")


if __name__ == "__main__":
    unittest.main()
