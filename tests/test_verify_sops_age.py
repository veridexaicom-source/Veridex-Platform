"""Adversarial self-test for the ksops allowlist in scripts/verify-sops-age.py.

ksops is the only path by which an Argo CD Application makes the repo-server
decrypt with the cluster age key, so the allowlist must fail both ways: an
unreviewed Application that reaches the plugin, and a reviewed one that has
gone missing. Each negative case builds a throwaway gitops/ tree the way a
real mistake or bypass would, and asserts the check rejects it.
"""

from __future__ import annotations

import importlib.util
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


if __name__ == "__main__":
    unittest.main()
