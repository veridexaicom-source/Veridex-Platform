"""Tests for scripts/check-node-identity.py (unit 11 D1, plan EG1).

Baseline: the real templates pass, and a synthetic node list built from the real
inventory passes. Mutations: one or more per check in plan section 8.4, each of
which must fail. Malformed input must exit 2, never pass.
"""

import copy
import importlib.util
import io
import json
import pathlib
import shutil
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout

REPO = pathlib.Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("cni", REPO / "scripts" / "check-node-identity.py")
cni = importlib.util.module_from_spec(spec)
spec.loader.exec_module(cni)

SERVER = (REPO / cni.SERVER_TEMPLATE).read_text(encoding="utf-8")
AGENT = (REPO / cni.AGENT_TEMPLATE).read_text(encoding="utf-8")
EXTERNAL = cni.CLOUD_PROVIDER + "=external"  # built, so the provider-drift lint sees no literal
UID = "00000000-0000-4000-8000-000000000001"
TAINT = "node.cloudprovider.kubernetes.io/uninitialized"  # literal: must not reuse the checker constant
PUBLIC = "203.0.113.7"  # TEST-NET-3; stands in for an ansible_host value


def fixture_repo(root: pathlib.Path) -> None:
    """A minimal repository: real templates, a synthetic inventory."""
    for rel in (cni.SERVER_TEMPLATE, cni.AGENT_TEMPLATE):
        (root / rel).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy(REPO / rel, root / rel)
    inv = root / cni.HOSTS_FILE
    inv.parent.mkdir(parents=True, exist_ok=True)
    inv.write_text(
        "all:\n  children:\n"
        "    k3s_servers:\n      hosts:\n"
        f"        s1: {{ansible_host: {PUBLIC}, private_ip: 192.0.2.10}}\n"
        "        s2: {private_ip: 192.0.2.11}\n"
        "    k3s_agents:\n      hosts:\n"
        "        a1: {private_ip: 192.0.2.100}\n",
        encoding="utf-8",
    )
    gv = root / cni.GROUP_VARS_FILE
    gv.parent.mkdir(parents=True, exist_ok=True)
    gv.write_text(f'verify_cluster_expected_kube_system_uid: "{UID}"\n', encoding="utf-8")


def node(name, ip, taints=None, provider_id=None, extra_addresses=()):
    spec = {}
    if taints is not None:
        spec["taints"] = taints
    if provider_id is not None:
        spec["providerID"] = provider_id
    addresses = [{"type": "InternalIP", "address": ip}, {"type": "Hostname", "address": name}]
    addresses += list(extra_addresses)
    return {"kind": "Node", "metadata": {"name": name}, "spec": spec, "status": {"addresses": addresses}}


GOOD_NODES = {
    "kind": "List",
    "items": [
        node("s1", "192.0.2.10", taints=[{"key": "node-role.kubernetes.io/control-plane",
                                          "value": "true", "effect": "PreferNoSchedule"}]),
        node("s2", "192.0.2.11"),
        node("a1", "192.0.2.100", provider_id=""),
    ],
}
GOOD_NS = {"kind": "Namespace", "metadata": {"name": "kube-system", "uid": UID}}


def run(argv):
    out, err = io.StringIO(), io.StringIO()
    with redirect_stdout(out), redirect_stderr(err):
        code = cni.main(argv)
    return code, out.getvalue(), err.getvalue()


class StaticTests(unittest.TestCase):
    def test_repository_templates_pass(self):
        self.assertEqual(cni.run_static(REPO), [])

    def test_cli_static_passes_on_repository(self):
        code, out, _ = run(["static"])
        self.assertEqual(code, 0, out)

    def assert_fails(self, role, text, needle):
        failures = cni.check_template(role, text)
        self.assertTrue(failures, f"mutation passed: {needle}")
        self.assertTrue(any(needle in f for f in failures), failures)

    # Check 1: the built-in cloud controller stays disabled.
    def test_check1_missing_disable(self):
        self.assert_fails("server", SERVER.replace("disable-cloud-controller: true\n", ""),
                          "disable-cloud-controller")

    def test_check1_disable_false(self):
        self.assert_fails("server", SERVER.replace("disable-cloud-controller: true",
                                                   "disable-cloud-controller: false"),
                          "disable-cloud-controller")

    def test_check1_disable_commented_out(self):
        self.assert_fails("server", SERVER.replace("disable-cloud-controller: true",
                                                   "# disable-cloud-controller: true"),
                          "disable-cloud-controller")

    def test_check1_disable_duplicated(self):
        self.assert_fails("server", SERVER + "\ndisable-cloud-controller: false\n", "appears 2 times")

    # Check 2: no external cloud-provider setting anywhere.
    def test_check2_kubelet_arg_on_agent(self):
        text = AGENT.replace("kubelet-arg:\n", f'kubelet-arg:\n  - "{EXTERNAL}"\n')
        self.assert_fails("agent", text, cni.CLOUD_PROVIDER)

    def test_check2_top_level_key_on_server(self):
        self.assert_fails("server", SERVER + f"\n{cni.CLOUD_PROVIDER}: external\n", cni.CLOUD_PROVIDER)

    def test_check2_inside_jinja_block(self):
        text = AGENT + "{% if x %}\nkube-controller-manager-arg:\n  - \"" + EXTERNAL + "\"\n{% endif %}\n"
        self.assert_fails("agent", text, cni.CLOUD_PROVIDER)

    def test_check2_comment_is_not_a_setting(self):
        # The real templates explain the rule in comments; comments must not trip it.
        self.assertEqual(cni.check_template("agent", AGENT + f"# never set {EXTERNAL}\n"), [])
        self.assertEqual(cni.check_template("agent", AGENT + f"{{# {EXTERNAL} #}}\n"), [])

    # Check 3: name and address come from inventory variables only.
    def test_check3_literal_node_ip(self):
        self.assert_fails("agent", AGENT.replace("node-ip: {{ private_ip }}", "node-ip: 192.0.2.50"),
                          "node-ip")

    def test_check3_wrong_variable(self):
        self.assert_fails("server", SERVER.replace("node-ip: {{ private_ip }}", "node-ip: {{ ansible_host }}"),
                          "node-ip")

    def test_check3_literal_node_name(self):
        self.assert_fails("server", SERVER.replace("node-name: {{ inventory_hostname }}", "node-name: n1"),
                          "node-name")

    def test_check3_advertise_address_public(self):
        self.assert_fails("server", SERVER.replace("advertise-address: {{ private_ip }}",
                                                   "advertise-address: {{ ansible_host }}"),
                          "advertise-address")

    def test_check3_missing_node_ip(self):
        self.assert_fails("agent", AGENT.replace("node-ip: {{ private_ip }}\n", ""), "node-ip")

    def test_check3_override_through_kubelet_arg(self):
        text = AGENT.replace("kubelet-arg:\n", 'kubelet-arg:\n  - "node-ip={{ ansible_host }}"\n')
        self.assert_fails("agent", text, "node-ip")

    def test_check3_hostname_override(self):
        text = AGENT.replace("kubelet-arg:\n", 'kubelet-arg:\n  - "hostname-override=n9"\n')
        self.assert_fails("agent", text, "hostname-override")

    def test_check3_node_external_ip(self):
        self.assert_fails("agent", AGENT + "\nnode-external-ip: {{ ansible_host }}\n", "node-external-ip")

    def test_agent_must_not_carry_server_flag(self):
        self.assert_fails("agent", AGENT + "\ndisable-cloud-controller: true\n", "server-only")

    def test_hidden_after_hash_inside_quoted_value(self):
        text = AGENT.replace("kubelet-arg:\n", f'kubelet-arg:\n  - "x #{EXTERNAL}"\n')
        self.assert_fails("agent", text, cni.CLOUD_PROVIDER)

    def test_inline_comment_on_required_key_still_passes(self):
        text = AGENT.replace("node-ip: {{ private_ip }}", "node-ip: {{ private_ip }}  # vLAN")
        self.assertEqual(cni.check_template("agent", text), [])

    def test_indented_duplicate_key(self):
        self.assert_fails("agent", AGENT + "\nextra:\n  node-ip: 192.0.2.50\n", "node-ip")

    def test_jinja_include(self):
        self.assert_fails("agent", AGENT + "\n{% include 'more.j2' %}\n", "another template")

    def test_drop_in_directory_under_ansible(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            fixture_repo(root)
            task = root / "ansible/roles/x/tasks/main.yml"
            task.parent.mkdir(parents=True)
            task.write_text("dest: /etc/rancher/k3s/" + cni.DROP_IN + "/10-x.yaml\n", encoding="utf-8")
            self.assertTrue(any(cni.DROP_IN in f for f in cni.run_static(root)))
            task.unlink()
            self.assertEqual(cni.run_static(root), [])

    def test_unreadable_template_exits_2(self):
        with tempfile.TemporaryDirectory() as tmp:
            code, _, err = run(["--repo", tmp, "static"])
        self.assertEqual(code, 2, err)


class LiveTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        fixture_repo(self.root)

    def tearDown(self):
        self.tmp.cleanup()

    def live(self, nodes=GOOD_NODES, ns=GOOD_NS, raw_nodes=None):
        (self.root / "nodes.json").write_text(raw_nodes if raw_nodes is not None else json.dumps(nodes),
                                              encoding="utf-8")
        (self.root / "ns.json").write_text(json.dumps(ns), encoding="utf-8")
        return run(["--repo", str(self.root), "live", "--kube-system", str(self.root / "ns.json"),
                    "--nodes", str(self.root / "nodes.json")])

    def mutated(self, fn):
        nodes = copy.deepcopy(GOOD_NODES)
        fn(nodes["items"])
        return nodes

    def assert_live_fails(self, nodes, needle):
        code, out, err = self.live(nodes)
        self.assertEqual(code, 1, out + err)
        self.assertIn(needle, out)

    def test_baseline_passes(self):
        code, out, err = self.live()
        self.assertEqual(code, 0, out + err)

    def test_output_never_contains_public_address(self):
        for nodes in (GOOD_NODES, self.mutated(lambda i: i[0]["status"]["addresses"].append(
                {"type": "ExternalIP", "address": PUBLIC}))):
            _, out, err = self.live(nodes)
            self.assertNotIn(PUBLIC, out + err)

    # Wrong-target guard.
    def test_wrong_cluster_fails_before_node_checks(self):
        ns = {"kind": "Namespace", "metadata": {"name": "kube-system", "uid": "other"}}
        bad_nodes = self.mutated(lambda i: i.pop())
        code, out, _ = self.live(bad_nodes, ns=ns)
        self.assertEqual(code, 1)
        self.assertIn("target mismatch", out)
        self.assertNotIn("check 5", out)

    def test_namespace_object_must_be_kube_system(self):
        code, _, _ = self.live(ns={"kind": "Namespace", "metadata": {"name": "default", "uid": UID}})
        self.assertEqual(code, 2)

    def test_missing_expected_uid_is_input_error(self):
        (self.root / cni.GROUP_VARS_FILE).write_text("other: 1\n", encoding="utf-8")
        self.assertEqual(self.live()[0], 2)

    # Check 5: node set equals inventory set.
    def test_check5_extra_node(self):
        self.assert_live_fails(self.mutated(lambda i: i.append(node("rogue", "192.0.2.99"))), "rogue")

    def test_check5_missing_node(self):
        self.assert_live_fails(self.mutated(lambda i: i.pop()), "a1")

    def test_check5_duplicate_node(self):
        self.assert_live_fails(self.mutated(lambda i: i.append(copy.deepcopy(i[0]))), "duplicate")

    # Check 6: no uninitialized taint, any effect.
    def test_check6_taint_noschedule(self):
        self.assert_live_fails(self.mutated(lambda i: i[2]["spec"].setdefault("taints", []).append(
            {"key": TAINT, "value": "true", "effect": "NoSchedule"})), "check 6")

    def test_check6_taint_other_effect(self):
        self.assert_live_fails(self.mutated(lambda i: i[0]["spec"]["taints"].append(
            {"key": TAINT, "effect": "PreferNoSchedule"})), "check 6")

    # Check 7: exactly one InternalIP, equal to inventory; no ExternalIP.
    def test_check7_wrong_internal_ip(self):
        self.assert_live_fails(self.mutated(lambda i: i[1]["status"]["addresses"][0].update(
            address="192.0.2.200")), "check 7")

    def test_check7_two_internal_ips(self):
        self.assert_live_fails(self.mutated(lambda i: i[1]["status"]["addresses"].append(
            {"type": "InternalIP", "address": "192.0.2.12"})), "check 7")

    def test_check7_no_internal_ip(self):
        self.assert_live_fails(self.mutated(lambda i: i[1]["status"].update(addresses=[])), "check 7")

    def test_check7_external_ip(self):
        self.assert_live_fails(self.mutated(lambda i: i[0]["status"]["addresses"].append(
            {"type": "ExternalIP", "address": PUBLIC})), "ExternalIP")

    # Check 8: no providerID (no cloud controller ran).
    def test_check8_provider_id(self):
        self.assert_live_fails(self.mutated(lambda i: i[0]["spec"].update(providerID="k3s://s1")), "check 8")

    # Malformed input: exit 2, never a pass.
    def test_malformed_nodes_json(self):
        self.assertEqual(self.live(raw_nodes="{not json")[0], 2)

    def test_nodes_not_a_list(self):
        self.assertEqual(self.live(nodes={"kind": "List"})[0], 2)

    def test_items_of_wrong_kind(self):
        self.assertEqual(self.live(nodes={"items": [{"kind": "Pod", "metadata": {"name": "s1"}}]})[0], 2)

    def test_inventory_without_private_ip(self):
        inv = self.root / cni.HOSTS_FILE
        inv.write_text(inv.read_text(encoding="utf-8").replace("{private_ip: 192.0.2.100}", "{}"),
                       encoding="utf-8")
        self.assertEqual(self.live()[0], 2)

    def test_inventory_missing_group(self):
        inv = self.root / cni.HOSTS_FILE
        text = inv.read_text(encoding="utf-8")
        inv.write_text(text.split("    k3s_agents:")[0], encoding="utf-8")
        self.assertEqual(self.live()[0], 2)

    def test_empty_node_list_fails(self):
        self.assert_live_fails({"kind": "List", "items": []}, "check 5")


class ReadOnlyTests(unittest.TestCase):
    def test_script_makes_no_calls_and_writes_nothing(self):
        source = (REPO / "scripts" / "check-node-identity.py").read_text(encoding="utf-8")
        for forbidden in ("subprocess", "os.system", "urllib", "socket", "write_text", "write_bytes",
                          "\"w\"", "'w'", "\"a\"", "'a'", "unlink", "rmtree"):
            self.assertNotIn(forbidden, source, forbidden)


if __name__ == "__main__":
    unittest.main()
