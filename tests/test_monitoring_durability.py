"""Adversarial self-test for scripts/lint-monitoring-durability.py.

Each test mutates a copy of the monitoring manifests the way a real mistake
would -- a hostPath that looked convenient, a limit dropped to stop a pod
being evicted, a scrape job removed because "nothing uses it" -- and asserts
the check rejects it. The happy path is one test; the negative cases are the
point, because a check that cannot fail proves nothing.
"""

from __future__ import annotations

import importlib.util
import shutil
import tempfile
import unittest
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location(
    "monitoring_durability", ROOT / "scripts" / "lint-monitoring-durability.py"
)
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC.loader
SPEC.loader.exec_module(MODULE)

MONITORING = MODULE.MONITORING_DIR


class Case(unittest.TestCase):
    """A throwaway copy of the monitoring manifests, mutated per test."""

    def setUp(self):
        self.tmp = Path(tempfile.mkdtemp(prefix="monitoring-durability-"))
        self.addCleanup(shutil.rmtree, self.tmp, ignore_errors=True)
        shutil.copytree(ROOT / MONITORING, self.tmp / MONITORING)

    def path(self, name: str) -> Path:
        return self.tmp / MONITORING / name

    def docs(self, name: str) -> list:
        return [d for d in yaml.safe_load_all(self.path(name).read_text(encoding="utf-8")) if d]

    def write(self, name: str, docs: list) -> None:
        self.path(name).write_text(yaml.safe_dump_all(docs), encoding="utf-8")

    def edit(self, name: str, kind: str, doc_name: str, mutate) -> None:
        """Apply `mutate` to the one document of that kind and name."""
        docs = self.docs(name)
        for doc in docs:
            if doc.get("kind") == kind and doc.get("metadata", {}).get("name") == doc_name:
                mutate(doc)
                break
        else:
            self.fail(f"{kind}/{doc_name} not found in {name}")
        self.write(name, docs)

    def errors(self) -> list[str]:
        return MODULE.validate(self.tmp)

    def assertRejected(self, needle: str) -> None:
        errors = self.errors()
        self.assertTrue(
            any(needle in e for e in errors),
            f"expected an error mentioning {needle!r}; got {errors}",
        )


class TestCleanTree(Case):
    def test_committed_manifests_pass(self):
        self.assertEqual(MODULE.validate(ROOT), [])

    def test_the_copy_this_suite_mutates_also_passes(self):
        # Otherwise a later failure could be an artefact of copying, not of
        # the mutation under test.
        self.assertEqual(self.errors(), [])


class TestHostPath(Case):
    def test_loki_going_back_to_a_hostpath_is_rejected(self):
        def mutate(doc):
            volumes = doc["spec"]["template"]["spec"]["volumes"]
            for volume in volumes:
                if volume["name"] == "data":
                    volume.pop("persistentVolumeClaim", None)
                    volume["hostPath"] = {
                        "path": "/var/lib/monitoring/loki-data",
                        "type": "DirectoryOrCreate",
                    }

        self.edit("loki-deployment.yaml", "Deployment", "loki", mutate)
        self.assertRejected("mounts hostPath /var/lib/monitoring/loki-data")

    def test_a_new_hostpath_on_an_allowlisted_workload_is_still_rejected(self):
        # The allowlist is per path, not per workload: node-exporter may read
        # /proc; that is not permission to keep data on the node.
        def mutate(doc):
            doc["spec"]["template"]["spec"]["volumes"].append(
                {"name": "sneaky", "hostPath": {"path": "/var/lib/monitoring/node-exporter-data"}}
            )

        self.edit("node-exporter-daemonset.yaml", "DaemonSet", "node-exporter", mutate)
        self.assertRejected("/var/lib/monitoring/node-exporter-data")

    def test_the_allowlisted_per_node_paths_are_accepted(self):
        # Fluent Bit's tail positions are genuinely node-local state; if this
        # ever fails, the allowlist has become a blanket ban and the next
        # author will delete the check instead of the hostPath.
        self.assertEqual(MODULE.check_hostpaths(self.tmp), [])


class TestPvcProtection(Case):
    def test_dropping_delete_false_is_rejected(self):
        def mutate(doc):
            doc["metadata"]["annotations"]["argocd.argoproj.io/sync-options"] = "Prune=false"

        self.edit("loki-pvc.yaml", "PersistentVolumeClaim", "loki-data", mutate)
        self.assertRejected("Delete=false")

    def test_dropping_the_annotation_entirely_is_rejected(self):
        def mutate(doc):
            doc["metadata"].pop("annotations", None)

        self.edit("vmsingle-pvc.yaml", "PersistentVolumeClaim", "vmsingle-data", mutate)
        self.assertRejected("vmsingle-data")


class TestResources(Case):
    def test_removing_a_memory_limit_is_rejected(self):
        def mutate(doc):
            doc["spec"]["template"]["spec"]["containers"][0]["resources"]["limits"].pop("memory")

        self.edit("loki-deployment.yaml", "Deployment", "loki", mutate)
        self.assertRejected("sets no limits.memory")

    def test_removing_resources_entirely_is_rejected(self):
        def mutate(doc):
            doc["spec"]["template"]["spec"]["containers"][0].pop("resources")

        self.edit("node-exporter-daemonset.yaml", "DaemonSet", "node-exporter", mutate)
        self.assertRejected("sets no requests.cpu")


class TestLogPipelineMonitored(Case):
    def scrape_config(self):
        docs = self.docs("vmagent-deployment.yaml")
        for doc in docs:
            if doc.get("kind") == "ConfigMap" and "scrape.yml" in (doc.get("data") or {}):
                return docs, doc
        self.fail("vmagent scrape ConfigMap not found")

    def rules_config(self):
        docs = self.docs("vmalert-deployment.yaml")
        for doc in docs:
            if doc.get("kind") == "ConfigMap" and "rules.yml" in (doc.get("data") or {}):
                return docs, doc
        self.fail("vmalert rules ConfigMap not found")

    def test_removing_the_fluent_bit_scrape_job_is_rejected(self):
        docs, cm = self.scrape_config()
        parsed = yaml.safe_load(cm["data"]["scrape.yml"])
        parsed["scrape_configs"] = [
            j for j in parsed["scrape_configs"] if j.get("job_name") != "fluent-bit"
        ]
        cm["data"]["scrape.yml"] = yaml.safe_dump(parsed)
        self.write("vmagent-deployment.yaml", docs)
        self.assertRejected("no fluent-bit scrape job")

    def test_scraping_fluent_bit_on_the_default_path_is_rejected(self):
        # The failure this catches is silent by construction: the target is
        # up, the scrape returns 200, and no fluentbit_* series exist.
        docs, cm = self.scrape_config()
        parsed = yaml.safe_load(cm["data"]["scrape.yml"])
        for job in parsed["scrape_configs"]:
            if job.get("job_name") == "fluent-bit":
                job.pop("metrics_path")
        cm["data"]["scrape.yml"] = yaml.safe_dump(parsed)
        self.write("vmagent-deployment.yaml", docs)
        self.assertRejected("/metrics (default)")

    def test_every_required_alert_expression_is_load_bearing(self):
        for needle in MODULE.REQUIRED_ALERT_EXPRS:
            with self.subTest(expr=needle):
                self.setUp()
                docs, cm = self.rules_config()
                parsed = yaml.safe_load(cm["data"]["rules.yml"])
                for group in parsed["groups"]:
                    group["rules"] = [r for r in group["rules"] if needle not in str(r.get("expr", ""))]
                cm["data"]["rules.yml"] = yaml.safe_dump(parsed)
                self.write("vmalert-deployment.yaml", docs)
                self.assertRejected(needle)


class TestAlertMetadata(Case):
    def test_an_alert_without_severity_is_rejected(self):
        docs = self.docs("vmalert-deployment.yaml")
        for doc in docs:
            if doc.get("kind") == "ConfigMap" and "rules.yml" in (doc.get("data") or {}):
                parsed = yaml.safe_load(doc["data"]["rules.yml"])
                parsed["groups"][0]["rules"][0]["labels"].pop("severity")
                doc["data"]["rules.yml"] = yaml.safe_dump(parsed)
        self.write("vmalert-deployment.yaml", docs)
        self.assertRejected("has no severity label")

    def test_an_alert_without_a_summary_is_rejected(self):
        docs = self.docs("vmalert-deployment.yaml")
        for doc in docs:
            if doc.get("kind") == "ConfigMap" and "rules.yml" in (doc.get("data") or {}):
                parsed = yaml.safe_load(doc["data"]["rules.yml"])
                parsed["groups"][0]["rules"][0]["annotations"].pop("summary")
                doc["data"]["rules.yml"] = yaml.safe_dump(parsed)
        self.write("vmalert-deployment.yaml", docs)
        self.assertRejected("has no summary annotation")


class TestHostPort(Case):
    def test_a_hostport_is_rejected(self):
        # The 2026-09-22 failure, as a test: a manifest that admission will
        # refuse the next time anything recreates the pod.
        def mutate(doc):
            doc["spec"]["template"]["spec"]["containers"][0]["ports"] = [
                {"name": "metrics", "containerPort": 9100, "hostPort": 9100}
            ]

        self.edit("node-exporter-daemonset.yaml", "DaemonSet", "node-exporter", mutate)
        self.assertRejected("declares hostPort 9100")

    def test_ports_under_hostnetwork_are_rejected(self):
        # The 2026-09-22 sequel: removing only the explicit hostPort is not
        # enough. The API server defaults hostPort to containerPort for a
        # hostNetwork pod, so a bare `ports` stanza is still undeployable.
        def mutate(doc):
            doc["spec"]["template"]["spec"]["containers"][0]["ports"] = [
                {"name": "metrics", "containerPort": 9100}
            ]

        self.edit("node-exporter-daemonset.yaml", "DaemonSet", "node-exporter", mutate)
        self.assertRejected("hostNetwork and declares ports")

    def test_node_exporter_declares_no_ports(self):
        ds = next(d for d in self.docs("node-exporter-daemonset.yaml")
                  if d.get("kind") == "DaemonSet" and d["metadata"]["name"] == "node-exporter")
        for container in MODULE.pod_spec(ds)["containers"]:
            self.assertIsNone(container.get("ports"), container.get("name"))

    def test_hostnetwork_alone_is_accepted(self):
        # node-exporter still needs the host's network namespace. If this ever
        # fails, the check has overreached and will be deleted rather than
        # obeyed.
        self.assertEqual(MODULE.check_hostports(self.tmp), [])


class TestSecretFileReferences(Case):
    SECRET_FILE = "alertmanager-irm-webhook.enc.yaml"
    SECRET = "alertmanager-irm-webhook"

    def set_secret_keys(self, *keys):
        # Values stand in for SOPS ciphertext; C7 reads key names only.
        def mutate(doc):
            doc["stringData"] = {k: "ENC[AES256_GCM,data:x,type:str]" for k in keys}
        self.edit(self.SECRET_FILE, "Secret", self.SECRET, mutate)

    def test_every_referenced_key_present_passes(self):
        self.set_secret_keys("url", "heartbeat-url")
        self.assertEqual(MODULE.check_secret_file_references(self.tmp), [])

    def test_heartbeat_url_without_its_secret_key_is_rejected(self):
        self.set_secret_keys("url")
        self.assertRejected("has no key 'heartbeat-url'")

    def test_dropping_the_page_webhook_key_is_rejected(self):
        self.set_secret_keys("heartbeat-url")
        self.assertRejected("has no key 'url'")

    def test_a_secret_with_no_manifest_is_rejected(self):
        self.path(self.SECRET_FILE).unlink()
        self.assertRejected("which has no manifest")

    def test_a_quoted_reference_is_still_checked(self):
        self.set_secret_keys("url", "heartbeat-url")

        def mutate(doc):
            doc["data"]["alertmanager.yml"] = doc["data"]["alertmanager.yml"].replace(
                "url_file: /etc/alertmanager-irm/url", 'url_file: "/etc/alertmanager-irm/typo"')
        self.edit("alertmanager-deployment.yaml", "ConfigMap", "alertmanager-config", mutate)
        self.assertRejected("has no key 'typo'")


class TestFailsClosed(Case):
    def test_unparsable_yaml_is_an_error_not_a_skip(self):
        self.path("loki-pvc.yaml").write_text("{ this: is: not: yaml", encoding="utf-8")
        with self.assertRaises(ValueError):
            self.errors()

    def test_a_missing_monitoring_directory_is_an_error(self):
        shutil.rmtree(self.tmp / MONITORING)
        with self.assertRaises(ValueError):
            self.errors()

    def test_a_scrape_config_that_disappears_is_an_error(self):
        self.path("vmagent-deployment.yaml").unlink()
        with self.assertRaises(ValueError):
            self.errors()


if __name__ == "__main__":
    unittest.main()
