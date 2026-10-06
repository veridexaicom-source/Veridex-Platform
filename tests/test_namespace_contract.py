from __future__ import annotations

import importlib.util
import shutil
import tempfile
import unittest
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location(
    "namespace_contract", ROOT / "scripts" / "lint-namespace-contract.py"
)
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC.loader
SPEC.loader.exec_module(MODULE)


class NamespaceContractTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)
        shutil.copytree(ROOT / "gitops", self.root / "gitops")
        (self.root / "docs").mkdir()
        shutil.copytree(ROOT / "docs" / "architecture", self.root / "docs" / "architecture")
        shutil.copytree(ROOT / "kubernetes", self.root / "kubernetes")

    def tearDown(self):
        self.temp.cleanup()

    def errors(self):
        return MODULE.validate(self.root)

    def mutate_one(self, relative, callback):
        path = self.root / relative
        documents = list(yaml.safe_load_all(path.read_text(encoding="utf-8")))
        callback(documents[0])
        path.write_text(yaml.safe_dump_all(documents, sort_keys=False), encoding="utf-8")

    def test_repository_contract_passes(self):
        self.assertEqual([], self.errors())

    def test_rejects_project_default(self):
        self.mutate_one(
            "gitops/applications/site.yaml",
            lambda doc: doc["spec"].update(project="default"),
        )
        self.assertTrue(any("must use project veridex" in error for error in self.errors()))

    def test_rejects_application_targeting_planned_namespace(self):
        self.mutate_one(
            "gitops/applications/site.yaml",
            lambda doc: doc["spec"]["destination"].update(namespace="veridex-edge"),
        )
        self.assertTrue(any("targets planned namespace" in error for error in self.errors()))

    def test_rejects_missing_required_label(self):
        self.mutate_one(
            "kubernetes/cluster/namespaces/planned/veridex-edge.yaml",
            lambda doc: doc["metadata"]["labels"].pop("veridex.io/recovery-class"),
        )
        self.assertTrue(any("missing or empty label veridex.io/recovery-class" in error for error in self.errors()))

    def test_rejects_namespace_source_outside_active(self):
        self.mutate_one(
            "gitops/infrastructure/namespaces.yaml",
            lambda doc: doc["spec"]["source"].update(path="kubernetes/cluster/namespaces"),
        )
        self.assertTrue(any("source only the active directory" in error for error in self.errors()))

    def test_rejects_malformed_yaml_fail_closed(self):
        path = self.root / "kubernetes/cluster/namespaces/planned/veridex-edge.yaml"
        path.write_text("apiVersion: v1\nmetadata: [\n", encoding="utf-8")
        self.assertTrue(any("cannot parse" in error for error in self.errors()))

    def test_rejects_wildcard_project_destination(self):
        self.mutate_one(
            "gitops/projects/veridex.yaml",
            lambda doc: doc["spec"].update(
                destinations=[{"server": "https://kubernetes.default.svc", "namespace": "*"}]
            ),
        )
        errors = self.errors()
        self.assertTrue(any("exact map/server pairs" in error for error in errors))


    def test_rejects_external_application_server(self):
        self.mutate_one(
            "gitops/applications/site.yaml",
            lambda doc: doc["spec"]["destination"].update(server="https://evil.example"),
        )
        self.assertTrue(any("server is not in-cluster" in error for error in self.errors()))

    def test_rejects_application_source_drift(self):
        self.mutate_one(
            "gitops/applications/site.yaml",
            lambda doc: doc["spec"]["source"].update(repoURL="https://evil.example/repo.git"),
        )
        self.assertTrue(any("repoURL is not approved" in error for error in self.errors()))

    def test_rejects_application_on_old_owner_url(self):
        # The pre-2026-09-25 owner URL still redirects to this repo, but no
        # Application may go back to it.
        self.mutate_one(
            "gitops/applications/site.yaml",
            lambda doc: doc["spec"]["source"].update(
                repoURL="https://github.com/caribrefresh-source/Veridex-Platform.git"
            ),
        )
        self.assertTrue(any("repoURL is not approved" in error for error in self.errors()))

    def test_rejects_project_source_repo_added(self):
        self.mutate_one(
            "gitops/projects/veridex.yaml",
            lambda doc: doc["spec"]["sourceRepos"].append("https://evil.example/repo.git"),
        )
        self.assertTrue(any("sourceRepos differs" in error for error in self.errors()))

    def test_rejects_project_source_repo_lookalike(self):
        # Case or .git differences are distinct strings to Argo CD's match.
        self.mutate_one(
            "gitops/projects/veridex.yaml",
            lambda doc: doc["spec"].update(sourceRepos=[
                "https://github.com/veridexaicom-source/veridex-platform",
            ]),
        )
        self.assertTrue(any("sourceRepos differs" in error for error in self.errors()))

    def test_rejects_project_readding_old_owner_url(self):
        # The old owner's URL is only a redirect; whoever next creates a repo
        # of that name under caribrefresh-source would control it.
        self.mutate_one(
            "gitops/projects/veridex.yaml",
            lambda doc: doc["spec"]["sourceRepos"].insert(
                0, "https://github.com/caribrefresh-source/Veridex-Platform.git"
            ),
        )
        self.assertTrue(any("sourceRepos differs" in error for error in self.errors()))

    def test_rejects_project_source_wildcard(self):
        self.mutate_one(
            "gitops/projects/veridex.yaml",
            lambda doc: doc["spec"].update(sourceRepos=["*"]),
        )
        self.assertTrue(any("sourceRepos differs" in error for error in self.errors()))

    def test_rejects_map_manifest_owner_drift(self):
        self.mutate_one(
            "kubernetes/cluster/namespaces/planned/veridex-edge.yaml",
            lambda doc: doc["metadata"]["annotations"].update(
                {"veridex.io/owner": "wrong-owner"}
            ),
        )
        self.assertTrue(any("owner disagrees" in error for error in self.errors()))

    def test_rejects_duplicate_appproject(self):
        source = self.root / "gitops/projects/veridex.yaml"
        duplicate = self.root / "gitops/projects/veridex-duplicate.yaml"
        duplicate.write_text(source.read_text(encoding="utf-8"), encoding="utf-8")
        self.assertTrue(any("AppProject declared more than once" in error for error in self.errors()))

    def test_rejects_default_project_resource_grant(self):
        self.mutate_one(
            "gitops/projects/default-deny.yaml",
            lambda doc: doc["spec"].update(
                clusterResourceWhitelist=[{"group": "*", "kind": "*"}]
            ),
        )
        self.assertTrue(any("cluster resource whitelist" in error for error in self.errors()))

    def test_rejects_duplicate_workload_mapping(self):
        self.mutate_one(
            "docs/architecture/workload-namespace-map.yaml",
            lambda doc: doc["spec"]["workloads"].append(
                {"name": "longhorn", "namespace": "longhorn-system"}
            ),
        )
        self.assertTrue(any("mapped more than once" in error for error in self.errors()))

    def test_rejects_unregistered_deployed_workload(self):
        path = self.root / "kubernetes" / "applications" / "site" / "rogue.yaml"
        path.write_text(
            "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n"
            "  name: rogue\n  namespace: site\n",
            encoding="utf-8",
        )
        self.assertTrue(any("unregistered deployed workload" in error for error in self.errors()))

    def test_rejects_workload_in_wrong_namespace(self):
        self.mutate_one(
            "kubernetes/applications/site/deployment.yaml",
            lambda doc: doc["metadata"].update(namespace="monitoring"),
        )
        errors = self.errors()
        self.assertTrue(any("unregistered deployed workload" in error for error in errors))
        self.assertTrue(any("registered deployed workload Deployment/site/site not found" in error for error in errors))

    def test_rejects_registered_workload_with_wrong_namespace(self):
        self.mutate_one(
            "docs/architecture/workload-namespace-map.yaml",
            lambda doc: doc["spec"]["deployedResources"][0].update(namespace="monitoring"),
        )
        self.assertTrue(any("disagrees with workload" in error for error in self.errors()))

    def test_rejects_stale_deployed_workload_registration(self):
        (self.root / "kubernetes" / "applications" / "site" / "deployment.yaml").unlink()
        self.assertTrue(any("registered deployed workload Deployment/site/site not found" in error for error in self.errors()))

    def test_rejects_wrong_registered_manifest_path(self):
        self.mutate_one(
            "docs/architecture/workload-namespace-map.yaml",
            lambda doc: doc["spec"]["deployedResources"][0].update(path="kubernetes/applications/site/wrong.yaml"),
        )
        self.assertTrue(any("manifest path" in error and "disagrees" in error for error in self.errors()))

    def test_rejects_duplicate_deployed_resource_registration(self):
        self.mutate_one(
            "docs/architecture/workload-namespace-map.yaml",
            lambda doc: doc["spec"]["deployedResources"].append(
                dict(doc["spec"]["deployedResources"][0])
            ),
        )
        self.assertTrue(any("deployed resource" in error and "mapped more than once" in error for error in self.errors()))

    def test_rejects_external_appproject_server(self):
        self.mutate_one(
            "gitops/projects/veridex.yaml",
            lambda doc: doc["spec"]["destinations"][0].update(
                server="https://evil.example"
            ),
        )
        self.assertTrue(any("exact map/server pairs" in error for error in self.errors()))


    # Component namespaces (cilium-secrets): mapped, but never an Argo CD
    # destination and never declared in Git.

    def test_component_namespace_is_mapped(self):
        mapped = MODULE.load_map(self.root)[0]
        self.assertEqual("component", mapped["cilium-secrets"]["lifecycle"])

    def test_rejects_project_destination_for_component_namespace(self):
        self.mutate_one(
            "gitops/projects/veridex.yaml",
            lambda doc: doc["spec"]["destinations"].append(
                {"server": "https://kubernetes.default.svc", "namespace": "cilium-secrets"}
            ),
        )
        self.assertTrue(any("exact map/server pairs" in error for error in self.errors()))

    def test_rejects_application_targeting_component_namespace(self):
        self.mutate_one(
            "gitops/applications/site.yaml",
            lambda doc: doc["spec"]["destination"].update(namespace="cilium-secrets"),
        )
        self.assertTrue(any("targets component namespace" in error for error in self.errors()))

    def test_rejects_git_declaration_of_component_namespace(self):
        (self.root / "kubernetes" / "cluster" / "namespaces" / "active" / "cilium-secrets.yaml").write_text(
            "apiVersion: v1\nkind: Namespace\nmetadata:\n  name: cilium-secrets\n", encoding="utf-8"
        )
        self.assertTrue(any("component namespace must not be declared" in error for error in self.errors()))

    def test_rejects_unknown_lifecycle(self):
        path = self.root / "docs" / "architecture" / "namespace-map.yaml"
        text = path.read_text(encoding="utf-8")
        path.write_text(text.replace("lifecycle: component", "lifecycle: external", 1), encoding="utf-8")
        self.assertTrue(any("invalid lifecycle" in error for error in self.errors()))


if __name__ == "__main__":
    unittest.main()
