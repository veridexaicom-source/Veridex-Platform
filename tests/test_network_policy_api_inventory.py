"""Adversarial self-test for scripts/lint-network-policy-api-inventory.py (O10)."""

from __future__ import annotations

import importlib.util
import shutil
import tempfile
import unittest
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location(
    "api_inventory", ROOT / "scripts" / "lint-network-policy-api-inventory.py"
)
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC.loader
SPEC.loader.exec_module(MODULE)

INV = "docs/security/network-policy-api-inventory.yaml"
ADM = "kubernetes/cluster/policies/o10-network-policy-deferral.yaml"


def crd(group, kind, plural, scope="Namespaced"):
    return {"apiVersion": "apiextensions.k8s.io/v1", "kind": "CustomResourceDefinition",
            "metadata": {"name": f"{plural}.{group}"},
            "spec": {"group": group, "scope": scope, "names": {"kind": kind, "plural": plural},
                     "versions": [{"name": "v1", "served": True, "storage": True,
                                   "schema": {"openAPIV3Schema": {"type": "object"}}}]}}


class InventoryTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)
        for part in ("kubernetes", "gitops"):
            shutil.copytree(ROOT / part, self.root / part)
        (self.root / "docs/security").mkdir(parents=True)
        shutil.copy(ROOT / INV, self.root / INV)
        (self.root / "ansible/inventory/production/group_vars").mkdir(parents=True)
        shutil.copy(ROOT / "ansible/inventory/production/group_vars/all.yml",
                    self.root / "ansible/inventory/production/group_vars/all.yml")

    def tearDown(self):
        self.temp.cleanup()

    def errors(self):
        return MODULE.validate(self.root)

    def assertRejected(self, needle):
        errs = self.errors()
        self.assertTrue(any(needle in e for e in errs), f"{needle!r} not in {errs}")

    def write(self, rel, docs):
        p = self.root / rel
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(yaml.safe_dump_all(docs, sort_keys=False), encoding="utf-8")

    def inventory(self):
        return yaml.safe_load((self.root / INV).read_text(encoding="utf-8"))

    def save_inventory(self, data):
        (self.root / INV).write_text(yaml.safe_dump(data, sort_keys=False), encoding="utf-8")

    def test_repository_passes(self):
        self.assertEqual([], self.errors())

    def test_rejects_new_unclassified_policy_crd(self):
        self.write("kubernetes/infrastructure/zz/crds.yaml",
                   [crd("security.example.io", "PodFirewallRule", "podfirewallrules")])
        self.assertRejected("policy-capable CRD security.example.io/PodFirewallRule is not classified")

    def test_rejects_unclassified_crd_hidden_in_a_list(self):
        self.write("gitops/vendor/zz/crds.yaml",
                   [{"apiVersion": "v1", "kind": "List",
                     "items": [crd("policy.networking.k8s.io", "FutureNetworkPolicy", "futurenetworkpolicies", "Cluster")]}])
        self.assertRejected("FutureNetworkPolicy is not classified")

    def test_rejects_unclassified_crd_in_json_with_escaped_kind(self):
        import json as _json
        doc = crd("security.example.io", "PodFirewallRule", "podfirewallrules")
        text = _json.dumps(doc).replace("CustomResourceDefinition", "Custom\\u0052esourceDefinition")
        self.assertNotIn("CustomResourceDefinition", text)
        (self.root / "gitops/vendor/zz.json").write_text(text, encoding="utf-8")
        self.assertRejected("PodFirewallRule is not classified")

    def test_rejects_unclassified_crd_in_yaml_with_escaped_kind(self):
        text = ('apiVersion: apiextensions.k8s.io/v1\n'
                'kind: "Custom\\x52esourceDefinition"\n'
                'metadata: {name: podfirewallrules.security.example.io}\n'
                'spec: {group: security.example.io, scope: Namespaced, '
                'names: {kind: PodFirewallRule, plural: podfirewallrules}}\n')
        self.assertNotIn("CustomResourceDefinition", text)
        (self.root / "kubernetes/infrastructure/zz-esc.yaml").write_text(text, encoding="utf-8")
        self.assertRejected("PodFirewallRule is not classified")

    # --- live served-API comparison (G14-B8 part 1), fixture read 2026-09-22 ---

    LIVE = ROOT / "tests/fixtures/api-resources-2026-09-22.txt"

    def test_live_api_list_fully_classified(self):
        self.assertEqual([], MODULE.validate(self.root, self.LIVE))

    def test_live_list_detects_each_of_the_nine_if_unclassified(self):
        nine = [("admissionregistration.k8s.io", "ValidatingAdmissionPolicy"),
                ("admissionregistration.k8s.io", "ValidatingAdmissionPolicyBinding"),
                ("admissionregistration.k8s.io", "MutatingAdmissionPolicy"),
                ("admissionregistration.k8s.io", "MutatingAdmissionPolicyBinding"),
                ("networking.k8s.io", "Ingress"), ("networking.k8s.io", "IngressClass"),
                ("networking.k8s.io", "IPAddress"), ("networking.k8s.io", "ServiceCIDR"),
                ("policy", "PodDisruptionBudget")]
        for group, kind in nine:
            with self.subTest(kind=kind):
                data = self.inventory()
                entry = next(a for a in data["apis"] if a["group"] == group and a["kind"] == kind)
                data["apis"] = [a for a in data["apis"] if a is not entry]
                self.save_inventory(data)
                errs = MODULE.validate(self.root, self.LIVE)
                self.assertTrue(any(f"{group}/{entry['resource']}" in e for e in errs), errs)
                data["apis"].append(entry)
                self.save_inventory(data)

    def test_live_list_rejects_a_new_served_policy_api(self):
        f = self.root / "live.txt"
        f.write_text(self.LIVE.read_text(encoding="utf-8") + "clusterfirewallrules.security.example.io\n", encoding="utf-8")
        self.assertTrue(any("security.example.io/clusterfirewallrules" in e for e in MODULE.validate(self.root, f)))

    def test_live_list_rejects_unexpected_input(self):
        f = self.root / "live.txt"
        f.write_text("NAME SHORTNAMES APIVERSION\n", encoding="utf-8")
        self.assertTrue(any("unexpected line" in e for e in MODULE.validate(self.root, f)))

    def test_mutating_admission_policy_is_admission_control(self):
        data = self.inventory()
        classes = {a["kind"]: a["class"] for a in data["apis"]}
        self.assertEqual("admission-control", classes["MutatingAdmissionPolicy"])
        self.assertEqual("admission-control", classes["ValidatingAdmissionPolicy"])

    def test_rejects_cilium_bump_without_reinventory(self):
        p = self.root / "ansible/inventory/production/group_vars/all.yml"
        p.write_text(p.read_text(encoding="utf-8").replace('cilium_version: "1.20.1"', 'cilium_version: "1.21.0"'),
                     encoding="utf-8")
        self.assertRejected("re-derive the inventory")

    def test_rejects_covered_api_without_admission_rule(self):
        data = self.inventory()
        data["apis"].append({"group": "cilium.io", "kind": "CiliumFuturePolicy", "resource": "ciliumfuturepolicies",
                             "scope": "Namespaced", "class": "covered", "reason": "test"})
        self.save_inventory(data)
        self.assertRejected("covered API cilium.io/ciliumfuturepolicies is not denied")

    def test_rejects_downgrading_a_covered_api(self):
        data = self.inventory()
        for a in data["apis"]:
            if a["kind"] == "CiliumNetworkPolicy":
                a["class"] = "not-policy"
        self.save_inventory(data)
        self.assertRejected("matches cilium.io/ciliumnetworkpolicies, which is not classified covered")

    def test_rejects_admission_rule_dropped(self):
        p = self.root / ADM
        docs = [d for d in yaml.safe_load_all(p.read_text(encoding="utf-8")) if d]
        for d in docs:
            if d["kind"] == "ValidatingAdmissionPolicy" and d["metadata"]["name"] == "veridex-o10-deny-admin-network-policy":
                d["spec"]["matchConstraints"]["resourceRules"] = []
        p.write_text(yaml.safe_dump_all(docs, sort_keys=False), encoding="utf-8")
        self.assertRejected("covered API policy.networking.k8s.io/adminnetworkpolicies is not denied")

    def test_rejects_entry_without_reason(self):
        data = self.inventory()
        data["apis"][0]["reason"] = " "
        self.save_inventory(data)
        self.assertRejected("has no reason")

    def test_rejects_unknown_class(self):
        data = self.inventory()
        data["apis"][0]["class"] = "probably-fine"
        self.save_inventory(data)
        self.assertRejected("unknown class")

    def test_rejects_duplicate_entry(self):
        data = self.inventory()
        data["apis"].append(dict(data["apis"][0]))
        self.save_inventory(data)
        self.assertRejected("listed twice")


if __name__ == "__main__":
    unittest.main()
