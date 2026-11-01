"""Tests for scripts/check-node-identity.py (unit 11 D1, plan EG1).

Baseline: the real templates pass, and a synthetic node list built from the real
inventory passes. Mutations: one or more per check in plan section 8.4, each of
which must fail. Malformed input must exit 2, never pass.
"""

import copy
import datetime
import importlib.util
import io
import json
import pathlib
import re
import shutil
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout
from unittest import mock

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
NET = "192.0.2.0/24"  # TEST-NET-1; stands in for the register network in fixtures
CP = cni.CLOUD_PROVIDER
TOK = "K3S_" + "TOKEN"  # built, so the secret-register lint sees no assignment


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
    gv.write_text(f'verify_cluster_expected_kube_system_uid: "{UID}"\nprivate_network_cidr: "{NET}"\n',
                  encoding="utf-8")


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
        # The line checks (1-3) are tested on their own; check 14 has its own tests below, so a
        # weakened line check cannot hide behind the structure check, or the other way round.
        failures = [f for f in cni.check_template(role, text) if not f.startswith("check 14")]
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

    def test_check3_agent_literal_node_name(self):
        self.assert_fails("agent", AGENT.replace("node-name: {{ inventory_hostname }}", "node-name: n1"), "node-name")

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

    # Tier 2 T2-8: every name in the override list, and every include form, is tested on its own.
    def test_each_override_name_in_a_kubelet_arg_fails(self):
        for name in cni.IDENTITY_OVERRIDES:
            with self.subTest(name):
                text = AGENT.replace("kubelet-arg:\n", f'kubelet-arg:\n  - "{name}=x"\n')
                self.assert_fails("agent", text, "outside its required key")

    def test_override_list_is_complete(self):
        self.assertEqual(set(cni.IDENTITY_OVERRIDES),
                         {"node-ip", "node-name", "hostname-override", "advertise-address",
                          "node-external-ip", "bind-address", "provider-id"})

    def test_agent_must_not_set_advertise_address(self):
        self.assert_fails("agent", AGENT + "\nadvertise-address: {{ ansible_host }}\n", "outside its required key")

    def test_multiline_jinja_comment_is_ignored(self):
        text = AGENT + "\n{# first line\n " + EXTERNAL + "\n last line #}\n"
        self.assertEqual(cni.check_template("agent", text), [])

    def test_quoted_required_values_pass(self):
        for quoted in ('"{{ private_ip }}"', "'{{ private_ip }}'"):
            with self.subTest(quoted):
                text = AGENT.replace("node-ip: {{ private_ip }}", f"node-ip: {quoted}")
                self.assertEqual(cni.check_template("agent", text), [])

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

    # Tier 2 T2-4: only addresses inside the register network are printed.
    def test_public_internal_ip_is_not_printed(self):
        code, out, err = self.live(self.mutated(lambda i: i[0]["status"]["addresses"][0].update(address=PUBLIC)))
        self.assertEqual(code, 1)
        self.assertIn("check 7", out)
        self.assertIn(cni.OUTSIDE, out)
        self.assertNotIn(PUBLIC, out + err)

    def test_wrong_private_internal_ip_is_printed(self):
        code, out, _ = self.live(self.mutated(lambda i: i[1]["status"]["addresses"][0].update(address="192.0.2.200")))
        self.assertEqual(code, 1)
        self.assertIn("192.0.2.200", out)
        self.assertIn("[192.0.2.11]", out)

    def test_provider_id_value_is_not_printed(self):
        code, out, err = self.live(self.mutated(lambda i: i[0]["spec"].update(providerID="k3s://" + PUBLIC)))
        self.assertEqual(code, 1)
        self.assertIn("check 8", out)
        self.assertNotIn(PUBLIC, out + err)

    def test_target_mismatch_prints_no_uid(self):
        ns = {"kind": "Namespace", "metadata": {"name": "kube-system", "uid": "other-uid-value"}}
        code, out, err = self.live(ns=ns)
        self.assertEqual(code, 1)
        self.assertNotIn("other-uid-value", out + err)
        self.assertNotIn(UID, out + err)

    # Input encodings and shapes (Tier 2 T2-14).
    def live_bytes(self, nodes_bytes, ns_bytes=None):
        (self.root / "nodes.json").write_bytes(nodes_bytes)
        (self.root / "ns.json").write_bytes(
            ns_bytes if ns_bytes is not None else json.dumps(GOOD_NS).encode("utf-8"))
        return run(["--repo", str(self.root), "live", "--kube-system", str(self.root / "ns.json"),
                    "--nodes", str(self.root / "nodes.json")])

    def test_utf16_nodes_file_is_accepted(self):
        for codec in ("utf-16", "utf-16-le"):
            with self.subTest(codec):
                raw = (b"\xff\xfe" + json.dumps(GOOD_NODES).encode("utf-16-le")) if codec == "utf-16-le" \
                    else json.dumps(GOOD_NODES).encode("utf-16")
                code, out, err = self.live_bytes(raw)
                self.assertEqual(code, 0, out + err)

    def test_utf16_big_endian_namespace_file_is_accepted(self):
        raw = b"\xfe\xff" + json.dumps(GOOD_NS).encode("utf-16-be")
        code, out, err = self.live_bytes(json.dumps(GOOD_NODES).encode("utf-8"), raw)
        self.assertEqual(code, 0, out + err)

    def test_utf8_bom_files_are_accepted(self):
        bom = b"\xef\xbb\xbf"
        code, out, err = self.live_bytes(bom + json.dumps(GOOD_NODES).encode("utf-8"),
                                         bom + json.dumps(GOOD_NS).encode("utf-8"))
        self.assertEqual(code, 0, out + err)

    def test_invalid_bytes_exit_2(self):
        self.assertEqual(self.live_bytes(b"\xff\xfe\xfa{")[0], 2)
        self.assertEqual(self.live_bytes(json.dumps(GOOD_NODES).encode("utf-8"), b"\x80\x81")[0], 2)

    def test_json_array_at_top_level_exits_2(self):
        code, _, err = self.live(raw_nodes="[]")
        self.assertEqual(code, 2)
        self.assertIn("not a JSON object", err)
        code, _, err = self.live_bytes(json.dumps(GOOD_NODES).encode("utf-8"), b"[]")
        self.assertEqual(code, 2)
        self.assertIn("not a JSON object", err)

    def test_inventory_address_outside_the_register_network_is_redacted(self):
        inv = self.root / cni.HOSTS_FILE
        inv.write_text(inv.read_text(encoding="utf-8").replace("a1: {private_ip: 192.0.2.100}",
                                                                f"a1: {{private_ip: {PUBLIC}}}"), encoding="utf-8")
        code, out, err = self.live()
        self.assertEqual(code, 1)
        self.assertIn("check 7: 'a1'", out)
        self.assertIn(cni.OUTSIDE, out)
        self.assertNotIn(PUBLIC, out + err)

    def test_deeply_nested_json_exits_2(self):
        code, _, err = self.live(raw_nodes="[" * 200000 + "]" * 200000)
        self.assertEqual(code, 2, err)

    def test_metadata_of_wrong_type_exits_2(self):
        code, _, err = self.live(nodes={"items": [{"kind": "Node", "metadata": "s1"}]})
        self.assertEqual(code, 2, err)
        self.assertIn("unexpected input shape", err)

    def test_namespace_kind_must_be_namespace(self):
        ns = {"kind": "ConfigMap", "metadata": {"name": "kube-system", "uid": UID}}
        self.assertEqual(self.live(ns=ns)[0], 2)

    def test_empty_expected_uid_is_input_error(self):
        (self.root / cni.GROUP_VARS_FILE).write_text(
            f'verify_cluster_expected_kube_system_uid: ""\nprivate_network_cidr: "{NET}"\n', encoding="utf-8")
        self.assertEqual(self.live()[0], 2)

    def test_missing_or_invalid_register_network_is_input_error(self):
        for text in (f'verify_cluster_expected_kube_system_uid: "{UID}"\n',
                     f'verify_cluster_expected_kube_system_uid: "{UID}"\nprivate_network_cidr: "not-a-net"\n'):
            with self.subTest(text):
                (self.root / cni.GROUP_VARS_FILE).write_text(text, encoding="utf-8")
                self.assertEqual(self.live()[0], 2)

    def test_host_in_both_groups_is_input_error(self):
        inv = self.root / cni.HOSTS_FILE
        inv.write_text(inv.read_text(encoding="utf-8").replace("a1: {private_ip: 192.0.2.100}",
                                                                "s1: {private_ip: 192.0.2.10}"), encoding="utf-8")
        self.assertEqual(self.live()[0], 2)

    def test_empty_private_ip_is_input_error(self):
        inv = self.root / cni.HOSTS_FILE
        inv.write_text(inv.read_text(encoding="utf-8").replace("{private_ip: 192.0.2.100}", '{private_ip: ""}'),
                       encoding="utf-8")
        self.assertEqual(self.live()[0], 2)

    def test_empty_group_is_input_error(self):
        inv = self.root / cni.HOSTS_FILE
        text = inv.read_text(encoding="utf-8").split("    k3s_agents:")[0] + "    k3s_agents:\n      hosts: {}\n"
        inv.write_text(text, encoding="utf-8")
        self.assertEqual(self.live()[0], 2)

    def test_non_dict_taints_are_ignored_not_fatal(self):
        nodes = self.mutated(lambda i: i[1]["spec"].update(taints=["x", 5, None]))
        code, out, err = self.live(nodes)
        self.assertEqual(code, 0, out + err)

    # Re-review T2R-5: a hostile node name or taint effect cannot add or forge output lines.
    def test_hostile_node_name_cannot_forge_an_output_line(self):
        for name in ("x\nPASS: node identity live", "x\r\nPASS: node identity live", "x\x1b[2Jboom", "x\u2028y"):
            with self.subTest(name):
                nodes = self.mutated(lambda i: i.append(node(name, "192.0.2.99")))
                code, out, err = self.live(nodes)
                self.assertEqual(code, 1)
                for line in out.splitlines():
                    self.assertTrue(line.startswith(("FAIL:", "node identity live: FAIL")), repr(line))
                self.assertNotIn("\x1b", out + err)

    def test_long_node_name_is_shortened(self):
        nodes = self.mutated(lambda i: i.append(node("n" * 50000, "192.0.2.99")))
        code, out, _ = self.live(nodes)
        self.assertEqual(code, 1)
        self.assertLess(max(len(line) for line in out.splitlines()), 200)
        self.assertIn("...", out)

    def test_hostile_taint_effect_is_clipped_and_escaped(self):
        taint = {"key": TAINT, "effect": "x\nPASS: node identity live" + "y" * 500}
        code, out, _ = self.live(self.mutated(lambda i: i[2]["spec"].setdefault("taints", []).append(taint)))
        self.assertEqual(code, 1)
        self.assertLess(max(len(line) for line in out.splitlines()), 300)
        for line in out.splitlines():
            self.assertTrue(line.startswith(("FAIL:", "node identity live: FAIL")), repr(line))

    def test_clip(self):
        self.assertEqual(cni.clip("abc"), "'abc'")
        self.assertEqual(cni.clip("a\nb"), "'a\\nb'")
        self.assertEqual(cni.clip(None), "'None'")
        long = cni.clip("z" * 1000)
        self.assertEqual(len(long), cni.NAME_LIMIT)
        self.assertTrue(long.endswith("..."))
        self.assertEqual(len(cni.clip("z" * (cni.NAME_LIMIT - 2))), cni.NAME_LIMIT)  # exactly at the limit: not shortened

    # Re-review T2R-6: input shapes that must stop the run instead of passing.
    def test_duplicate_json_keys_exit_2(self):
        dup_spec = json.dumps(GOOD_NODES).replace('"spec": {}', '"spec": {}, "spec": {"taints": []}', 1)
        self.assertIn('"spec": {}, "spec"', dup_spec)
        code, _, err = self.live(raw_nodes=dup_spec)
        self.assertEqual(code, 2, err)
        self.assertIn("ValueError", err)
        code, _, err = self.live_bytes(json.dumps(GOOD_NODES).encode("utf-8"),
                                       b'{"kind": "Namespace", "kind": "Namespace"}')
        self.assertEqual(code, 2, err)

    def test_duplicate_key_hiding_a_taint_is_not_a_pass(self):
        raw = ('{"items": [{"kind": "Node", "metadata": {"name": "s1"}, '
               f'"spec": {{"taints": [{{"key": "{TAINT}", "effect": "NoSchedule"}}]}}, "spec": {{}}, '
               '"status": {"addresses": [{"type": "InternalIP", "address": "192.0.2.10"}]}}]}')
        self.assertEqual(self.live(raw_nodes=raw)[0], 2)

    def test_non_list_taints_exit_2(self):
        for value in ("NoSchedule", {"key": TAINT}, 5, True):
            with self.subTest(repr(value)):
                code, _, err = self.live(self.mutated(lambda i: i[1]["spec"].update(taints=value)))
                self.assertEqual(code, 2, err)
                self.assertIn("spec.taints is not a list", err)

    def test_null_taints_are_fine(self):
        code, out, err = self.live(self.mutated(lambda i: i[1]["spec"].update(taints=None)))
        self.assertEqual(code, 0, out + err)

    def test_unreadable_inputs_exit_2(self):
        for label in ("nodes", "namespace", "hosts", "group_vars"):
            with self.subTest(label):
                self.setUp()
                (self.root / "nodes.json").write_text(json.dumps(GOOD_NODES), encoding="utf-8")
                (self.root / "ns.json").write_text(json.dumps(GOOD_NS), encoding="utf-8")
                target = {"nodes": self.root / "nodes.json", "namespace": self.root / "ns.json",
                          "hosts": self.root / cni.HOSTS_FILE, "group_vars": self.root / cni.GROUP_VARS_FILE}[label]
                target.unlink()
                target.mkdir()
                code, _, err = run(["--repo", str(self.root), "live", "--kube-system", str(self.root / "ns.json"),
                                    "--nodes", str(self.root / "nodes.json")])
                self.assertEqual(code, 2, err)
                self.assertIn("INPUT ERROR", err)

    def test_null_sections_are_findings_not_crashes(self):
        # (label, mutation, expected exit code): a null spec or null taints is just "no taints".
        for label, mutate, expected in (("metadata", lambda i: i[0].update(metadata=None), 1),
                                        ("spec", lambda i: i[1].update(spec=None), 0),
                                        ("status", lambda i: i[1].update(status=None), 1),
                                        ("addresses", lambda i: i[1]["status"].update(addresses=None), 1),
                                        ("taints", lambda i: i[1]["spec"].update(taints=None), 0)):
            with self.subTest(label):
                code, out, err = self.live(self.mutated(mutate))
                self.assertEqual(code, expected, out + err)
                self.assertNotIn("Traceback", err)
        code, out, _ = self.live(self.mutated(lambda i: i[0].update(metadata=None)))
        self.assertIn("check 5", out)

    def test_non_dict_addresses_are_ignored(self):
        nodes = self.mutated(lambda i: i[1]["status"]["addresses"].extend(["x", 5, None, {"type": "Other"}]))
        code, out, err = self.live(nodes)
        self.assertEqual(code, 0, out + err)

    def test_missing_pyyaml_exits_2(self):
        with mock.patch.object(cni, "yaml", None):
            code, _, err = self.live()
        self.assertEqual(code, 2)
        self.assertIn("PyYAML", err)


class StructureTests(unittest.TestCase):
    """Check 14 (Tier 2 T2-3, re-review T2R-1 and T2R-2): the templates are read with the real
    Jinja lexer, may use only balanced if/for tags, must parse as YAML and use reviewed keys."""

    def bad(self, role, text, needle):
        failures = cni.check_template(role, text)
        self.assertTrue(failures, f"mutation passed: {needle}")
        self.assertTrue(any(needle in f for f in failures), failures)

    def test_real_templates_pass(self):
        self.assertEqual(cni.check_template("server", SERVER), [])
        self.assertEqual(cni.check_template("agent", AGENT), [])

    def with_arg(self, entry):
        return AGENT.replace("kubelet-arg:\n", f"kubelet-arg:\n{entry}\n")

    # --- re-review T2R-1: a string literal that looks like a comment opener
    def test_comment_opener_inside_a_string_does_not_hide_keys(self):
        for opener, closer in (("{#", "#}"), ("{% raw %}", "{% endraw %}")):
            with self.subTest(opener):
                attack = (f"{{{{ ('{opener}')|replace('{opener}','') }}}}\nkube-controller-manager-arg:\n"
                          f"  - \"{CP}=external\"\nnode-external-ip: 8.8.8.8\n{{# end #}}")
                for role, base in (("server", SERVER), ("agent", AGENT)):
                    marker = "node-label:" if role == "agent" else "etcd-snapshot-retention:"
                    text = base.replace(marker, f"x-hide: {attack}\n{marker}", 1)
                    self.assertNotEqual(text, base)
                    self.bad(role, text, "node-external-ip")
                    self.bad(role, text, "reviewed key list")

    def test_comment_closer_inside_a_string_does_not_end_a_comment_early(self):
        text = AGENT + "\n{# start #}\nx: {{ '#}' }}\n{# end\n node-external-ip: 8.8.8.8\n#}\n"
        # the second comment really is a comment to Jinja, so nothing is hidden or revealed
        self.assertEqual(cni.check_template("agent", text), cni.check_template("agent", AGENT + "\nx: {{ '#}' }}\n"))

    def test_tag_opener_inside_a_string_is_not_a_tag(self):
        text = AGENT + "\nx: {{ '{% endif %}' }}\n"
        self.assertEqual([f for f in cni.check_template("agent", text) if "Jinja" in f], [])

    # --- re-review T2R-2: tags that hide a required key
    def test_every_disallowed_tag_fails(self):
        for tag in ("set x", "macro m()", "call m()", "filter upper", "with a=1", "block b", "autoescape true",
                    "do 1", "trans", "include 'x'", "import 'x' as y", "from 'x' import y", "extends 'x'",
                    "for_unknown", "endset", "endmacro"):
            with self.subTest(tag):
                text = AGENT.replace("node-ip: {{ private_ip }}", f"{{% {tag} %}}\nnode-ip: {{{{ private_ip }}}}\n")
                self.bad("agent", text, "not allowed" if not tag.split()[0] in cni.INCLUDE_TAGS else "another template")

    def test_include_forms_name_the_problem(self):
        for tag in ("{% include 'x' %}", "{%- include 'x' -%}", "{% import 'x' as y %}", "{% from 'x' import y %}",
                    "{% extends 'x' %}"):
            with self.subTest(tag):
                self.bad("agent", AGENT + f"\n{tag}\n", "pulls in another template")

    def test_set_block_cannot_hide_a_required_key(self):
        text = AGENT.replace("node-ip: {{ private_ip }}", "{% set x %}\nnode-ip: {{ private_ip }}\n{% endset %}")
        self.bad("agent", text, "not allowed")

    def test_comment_wrapped_endif_cannot_hide_a_required_key(self):
        text = AGENT.replace("node-ip: {{ private_ip }}",
                             "{% if false %}\n{# {% endif %} #}\nnode-ip: {{ private_ip }}\n{% endif %}")
        self.bad("agent", text, "sits inside a Jinja block")

    def test_raw_block_cannot_hide_a_required_key(self):
        text = AGENT.replace("node-ip: {{ private_ip }}",
                             "{% if false %}{% raw %}{% endif %}{% endraw %}\nnode-ip: {{ private_ip }}\n{% endif %}")
        self.bad("agent", text, "`raw` block")

    def test_unbalanced_and_misplaced_tags_fail(self):
        cases = {
            "{% endif %}": "unbalanced `endif`",
            "{% endfor %}": "unbalanced `endfor`",
            "{% if a %}\n{% endfor %}": "unbalanced `endfor`",
            "{% for a in b %}\n{% endif %}": "unbalanced `endif`",
            "{% elif a %}": "`elif` outside an `if`",
            "{% for a in b %}\n{% elif a %}\n{% endfor %}": "`elif` outside an `if`",
            "{% else %}": "`else` outside a block",
            "{% if a %}": "unclosed `if` block",
            "{% for a in b %}": "unclosed `for` block",
            "{% if a %}\n{% if b %}\n{% endif %}": "unclosed `if` block",
        }
        for tail, needle in cases.items():
            with self.subTest(tail):
                self.bad("agent", AGENT + f"\n{tail}\n", needle)

    def test_syntax_errors_fail_instead_of_crashing(self):
        cases = {"{# never closed": "does not lex", "{{ never closed": "unclosed Jinja construct",
                 "{% if never closed": "unclosed Jinja construct", "{% if a %}{% endif": "unclosed Jinja construct"}
        for tail, needle in cases.items():
            with self.subTest(tail):
                self.bad("agent", AGENT + f"\n{tail}\n", needle)

    def test_allowed_blocks_pass_with_whitespace_control_and_else(self):
        text = AGENT + ("\n# a comment keeps the YAML valid\n{%- if a -%}\n{%- elif b -%}\n{%- else -%}\n{%- endif -%}\n"
                        "{% for a in b %}\n{% else %}\n{% endfor %}\n")
        self.assertEqual(cni.check_template("agent", text), [])

    def test_required_key_inside_a_block_fails(self):
        for opener, closer, needle in (("{% if false %}", "{% endif %}", "sits inside a Jinja block"),
                                       ("{% for x in y %}", "{% endfor %}", "sits inside a Jinja block"),
                                       ("{%- if false -%}", "{%- endif -%}", "`node-ip`")):
            with self.subTest(opener):
                text = AGENT.replace("node-ip: {{ private_ip }}", f"{opener}\nnode-ip: {{{{ private_ip }}}}\n{closer}")
                self.bad("agent", text, needle)
        text = SERVER.replace("disable-cloud-controller: true",
                              "{% if false %}\ndisable-cloud-controller: true\n{% endif %}")
        self.bad("server", text, "sits inside a Jinja block")

    def test_required_key_twice_one_inside_a_block_fails(self):
        text = AGENT + "\n{% if a %}\nnode-ip: {{ private_ip }}\n{% endif %}\n"
        self.bad("agent", text, "appears 2 times")

    def test_closed_blocks_before_a_key_do_not_count(self):
        text = "{% if a %}\n{% else %}\n{% endif %}\n{% for b in c %}\n{% endfor %}\n" + AGENT
        self.assertEqual(cni.check_template("agent", text), [])

    # --- the YAML half
    def test_escaped_spellings_of_the_setting_fail(self):
        self.bad("agent", self.with_arg('  - "cloud\\x2dprovider=ext"'), "backslash")
        self.bad("agent", self.with_arg('  - "cloud\\u002dprovider=ext"'), "backslash")
        self.bad("agent", self.with_arg('  - "cloud-\\\n      provider=ext"'), "backslash")

    def test_jinja_built_or_variable_items_fail(self):
        self.bad("agent", self.with_arg('  - "{{ \'cloud-\' ~ \'provider\' }}=ext"'), "reviewed argument name")
        self.bad("agent", self.with_arg('  - "{{ extra_kubelet_arg }}"'), "reviewed argument name")
        self.bad("agent", self.with_arg('  - "{{ a\n }}=ext"'), "reviewed argument name")

    def test_placeholder_text_is_not_a_reviewed_argument(self):
        self.bad("agent", self.with_arg(f"  - {cni.PLACEHOLDER}=x"), "reviewed argument name")

    def test_unreviewed_keys_and_argument_lists_fail(self):
        self.bad("agent", AGENT + "\nwith-node-id: true\n", "reviewed key list")
        self.bad("agent", AGENT + "\nkube-cloud-controller-manager-arg:\n  - x=y\n", "reviewed key list")
        self.bad("agent", AGENT + "\nkube-cloud-controller-manager-arg:\n  - x=y\n", "is not reviewed")
        self.bad("server", SERVER + "\ndisable-cloud-controller-extra: true\n", "reviewed key list")

    def test_other_roles_keys_are_not_reviewed(self):
        self.bad("agent", AGENT + "\ndisable-cloud-controller: true\n", "reviewed key list")
        self.bad("server", SERVER + "\nnode-label:\n  - a=b\n", "reviewed key list")

    def test_unreviewed_or_malformed_argument_entries_fail(self):
        self.bad("agent", self.with_arg("  - max-pods=1"), "reviewed argument name")
        self.bad("agent", self.with_arg("  - system-reserved"), "reviewed argument name")
        self.bad("server", SERVER.replace("kube-apiserver-arg:\n", "kube-apiserver-arg:\n  - anonymous-auth=true\n"),
                 "reviewed argument name")

    def test_scalar_argument_value_fails(self):
        text = re.sub(r"(?m)^kubelet-arg:\n(?:[ \t]+.*\n?)*", "kubelet-arg: max-pods=1\n", AGENT)
        self.assertNotEqual(text, AGENT)
        self.bad("agent", text, "reviewed argument name")

    def test_reviewed_argument_of_the_other_list_fails(self):
        self.bad("agent", self.with_arg("  - enable-admission-plugins=x"), "reviewed argument name")

    def test_duplicate_keys_fail_including_escaped_duplicates(self):
        self.bad("agent", AGENT + "\nnode-ip: x\n", "appears 2 times")
        self.bad("agent", AGENT + "\nnode-label: x\n", "does not parse")
        self.bad("agent", AGENT + '\n"node\\x2dip": x\n', "backslash")

    def test_unparsable_and_non_mapping_templates_fail(self):
        self.bad("agent", AGENT + "\n  : : [\n", "does not parse")
        self.bad("agent", "- a\n- b\n", "not a YAML mapping")

    def test_backslash_in_a_plain_value_fails(self):
        self.bad("server", SERVER.replace('write-kubeconfig-mode: "0600"', 'write-kubeconfig-mode: "06\\x30"'),
                 "backslash")

    def test_missing_libraries_are_input_errors(self):
        with mock.patch.object(cni, "jinja2", None):
            with self.assertRaises(cni.InputError):
                cni.check_template("agent", AGENT)
        with mock.patch.object(cni, "yaml", None):
            with self.assertRaises(cni.InputError):
                cni.check_template("agent", AGENT)

    def test_reviewed_lists_are_pinned(self):
        self.assertEqual(cni.ALLOWED_TAGS, {"if", "elif", "else", "endif", "for", "endfor"})
        self.assertEqual(cni.INCLUDE_TAGS, {"include", "import", "from", "extends"})
        self.assertEqual(cni.ARG_NAMES, {
            "kubelet-arg": {"system-reserved", "kube-reserved", "eviction-hard", "resolv-conf"},
            "kube-apiserver-arg": {"enable-admission-plugins", "audit-policy-file", "audit-log-path",
                                   "audit-log-maxage", "audit-log-maxbackup", "audit-log-maxsize"}})
        self.assertEqual(cni.TOP_LEVEL_KEYS["agent"], {"server", "node-name", "node-ip", "node-label", "kubelet-arg"})
        self.assertEqual(cni.TOP_LEVEL_KEYS["server"], {
            "cluster-init", "server", "node-name", "node-ip", "advertise-address", "write-kubeconfig-mode",
            "flannel-backend", "disable-network-policy", "disable-kube-proxy", "cluster-cidr", "service-cidr",
            "disable-cloud-controller", "disable", "tls-san", "secrets-encryption", "etcd-snapshot-schedule-cron",
            "etcd-snapshot-retention", "etcd-expose-metrics", "etcd-s3", "etcd-s3-endpoint", "etcd-s3-bucket",
            "etcd-s3-folder", "etcd-s3-access-key", "etcd-s3-secret-key", "kubelet-arg", "kube-apiserver-arg",
            "node-taint"})
        self.assertEqual(cni.IDENTITY_OVERRIDES, ("node-ip", "node-name", "hostname-override", "advertise-address",
                                                   "node-external-ip", "bind-address", "provider-id"))
        self.assertEqual(set(cni.REQUIRED_KEYS["server"]), {"disable-cloud-controller", "node-name", "node-ip",
                                                             "advertise-address"})
        self.assertEqual(set(cni.REQUIRED_KEYS["agent"]), {"node-name", "node-ip"})

    def test_real_templates_use_every_reviewed_top_level_key(self):
        for role, text in (("server", SERVER), ("agent", AGENT)):
            document = cni.parse_unique("".join(cni.jinja_views(role, text).yaml))
            self.assertEqual(set(document), cni.TOP_LEVEL_KEYS[role])

    # --- the views themselves
    def test_views(self):
        text = "a: {{ private_ip }}\n{# one\n two #}\n{% if c %}\nb: {{ inventory_hostname\n }}\n{% endif %}\nc: 1\n"
        views = cni.jinja_views("agent", text)
        self.assertEqual(views.failures, [])
        self.assertEqual("".join(views.yaml).split(), ["a:", "JINJA", "b:", "JINJA", "c:", "1"])
        self.assertIn("{{ private_ip }}", "".join(views.raw))
        self.assertNotIn("b:", "".join(views.top))
        self.assertEqual("".join(views.top).count("\n"), "".join(views.yaml).count("\n"))

    def test_parse_unique(self):
        self.assertEqual(cni.parse_unique("a: 1\nb: 2\n"), {"a": 1, "b": 2})
        with self.assertRaises(cni.yaml.YAMLError):
            cni.parse_unique("a: 1\na: 2\n")


class ScanAnsibleTests(unittest.TestCase):
    """Checks 12 and 13 and the drop-in rule (Tier 2 T2-1, T2-2; re-review T2R-3, T2R-4)."""

    TASK = "ansible/roles/x/files/run.sh"  # line checks; YAML checks pass YML explicitly
    YML = "ansible/roles/x/tasks/main.yml"
    SERVER_INSTALL = ("ansible/roles/k3s-server/tasks/main.yml", 'cmd: "curl -sfL {{ k3s_install_url }} | sh -"')
    AGENT_INSTALL = ("ansible/roles/k3s-agent/tasks/main.yml", 'cmd: "curl -sfL {{ k3s_agent_install_url }} | sh -"')

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        fixture_repo(self.root)

    def tearDown(self):
        self.tmp.cleanup()

    def put(self, rel, content):
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(content.encode("utf-8") if isinstance(content, str) else content)

    def failures(self):
        return cni.scan_ansible(self.root)

    def assert_flagged(self, content, needle, rel=None):
        self.put(rel or self.TASK, content)
        failures = self.failures()
        self.assertTrue(any(needle in f for f in failures), (content, failures))
        return failures

    def assert_clean(self, content, rel=None):
        self.put(rel or self.TASK, content)
        self.assertEqual(self.failures(), [], content)

    def test_baseline_passes(self):
        self.assertEqual(self.failures(), [])
        self.assertEqual(cni.run_static(self.root), [])

    # --- check 12 (an allowlist)
    def test_check12_flags_every_k3s_name_that_is_not_allowed(self):
        for name in ("K3S_CONFIG_FILE", "K3S_KUBELET_ARG", "K3S_NODE_IP", "K3S_NODE_NAME", "K3S_NODE_EXTERNAL_IP",
                     "K3S_CLOUD_PROVIDER", "INSTALL_K3S_EXEC", "INSTALL_K3S_BIN_DIR", "INSTALL_K3S_CHANNEL",
                     "K3S_TOKEN_FILE", "K3S_URL2", "INSTALL_K3S_SKIP_ENABLE", "K3S_DATA_DIR"):
            for form in (f"{name}: x", f"Environment={name}=x", f"export {name}=x"):
                with self.subTest(form):
                    self.assert_flagged(form + "\n", "check 12")

    def test_check12_allows_exactly_the_four_real_names(self):
        for name in sorted(cni.ALLOWED_K3S_NAMES):
            with self.subTest(name):
                self.assert_clean(f"{name}: x\nEnvironment={name}=y\n")
        self.assertEqual(cni.ALLOWED_K3S_NAMES, {"K3S_TOKEN", "K3S_URL", "INSTALL_K3S_VERSION", "INSTALL_K3S_SKIP_START"})

    def test_check12_ignores_lower_case_ansible_variables_and_comments(self):
        for content in ("k3s_node_register_retries: 5", "k3s_node_name: x", "k3s_kubelet_arg: x",
                        "# INSTALL_K3S_EXEC is not used here", "   # K3S_NODE_IP", "{# --node-ip #}"):
            with self.subTest(content):
                self.assert_clean(content + "\n")

    def test_check12_flags_every_identity_flag(self):
        for flag in ("--node-ip=1", "--node-name n", "--node-external-ip x", "--hostname-override n",
                     "--advertise-address x", "--bind-address x", "--config /tmp/x", "--kubelet-arg x",
                     "--with-node-id", "--disable-cloud-controller=false", "--kube-cloud-controller-manager-arg=x",
                     "--NODE-IP=1", "--" + CP + "=x"):
            with self.subTest(flag):
                self.assert_flagged(f"opts: {flag}\n", "check 12")

    def test_check12_cloud_provider_text_outside_a_flag_is_flagged(self):
        self.assert_flagged(f"x: {CP.upper()}\n", "check 12")
        self.assert_flagged(f"flag {CP} x\n", "check 12")

    def test_check12_flags_unreviewed_exec_lines(self):
        for content in ("shell: sh -s - -i 8.8.8.8", "cmd: curl x | sh -s - -i 1", "cmd: curl x | sh", "cmd: curl x |sh -",
                        "cmd: curl x | bash -s - --foo", "cmd: curl x | sudo sh -", "cmd: curl x | zsh", "cmd: x | ksh",
                        "ExecStart=/usr/local/bin/k3s server -i 1", "ExecStartPre=/bin/true", "execstart=x",
                        "EnvironmentFile=/etc/x", "cmd: k3s server --foo", "cmd: k3s agent", "msg: k3s server failed",
                        "cmd: bash -s - -i 1"):
            with self.subTest(content):
                self.assert_flagged(content + "\n", "check 12")

    def test_check12_allows_only_the_two_reviewed_installer_lines(self):
        for rel, line in (self.SERVER_INSTALL, self.AGENT_INSTALL):
            with self.subTest(rel):
                self.assert_clean(f"  {line}  \n", rel=rel)
                self.assert_flagged(line + "\n", "check 12", rel=self.TASK)  # same line, other file
                self.assert_flagged(line.replace("| sh -", "| sh - -i 8.8.8.8") + "\n", "check 12", rel=rel)
                self.assert_flagged(line + "\nshell: curl x | sh\n", "check 12", rel=rel)
                self.put(rel, "")
                self.put(self.TASK, "")
        self.assertEqual(cni.ALLOWED_EXEC_LINES, {self.SERVER_INSTALL, self.AGENT_INSTALL})

    def test_check12_ignores_task_titles_but_not_other_k3s_runs(self):
        for content in ("- name: Install the k3s agent", "  name: Write the k3s server config", "name: k3s server"):
            with self.subTest(content):
                self.assert_clean(content + "\n")
        self.assert_flagged("- name: x\n  shell: k3s server\n", "check 12")

    def test_check12_does_not_apply_to_the_templates_themselves(self):
        server = self.root / cni.SERVER_TEMPLATE
        server.write_text(server.read_text(encoding="utf-8") + "x: --node-ip K3S_NODE_IP | sh\n", encoding="utf-8")
        self.assertEqual(self.failures(), [])

    def test_check12_allowlist_is_by_file_and_text(self):
        self.put(self.TASK, "--node-ip=1\n")
        self.assertTrue(self.failures())
        with mock.patch.object(cni, "ALLOWED_IDENTITY_SOURCES", frozenset({(self.TASK, "--node-ip")})):
            self.assertEqual(self.failures(), [])
            self.put(self.TASK, "--node-ip=1 --node-name=2\n")
            self.assertTrue(any("--node-name" in f for f in self.failures()))
            self.put(self.TASK, "")
            self.put("ansible/roles/y/tasks/main.yml", "--node-ip=1\n")
            self.assertTrue(any("roles/y" in f for f in self.failures()))

    def test_check12_reports_every_match_on_a_line(self):
        failures = self.assert_flagged("K3S_NODE_IP K3S_NODE_NAME --node-ip --node-name\n", "check 12")
        text = " ".join(failures)
        for token in ("K3S_NODE_IP", "K3S_NODE_NAME", "--node-ip", "--node-name"):
            self.assertIn(token, text)

    # --- check 13
    def test_check13_flags_every_definition_form(self):
        for content in ('vars:\n  private_ip: "{{ ansible_host }}"', "vars: {private_ip: x}",
                        "- set_fact:\n    inventory_hostname: x", "shell: ansible-playbook -e private_ip=1.2.3.4 x",
                        "{% set inventory_hostname = 'x' %}", "ansible_host: 1.2.3.4", '"private_ip": "x"',
                        "ansible_ssh_host: x", "  - private_ip: x", "vars: {a: 1, private_ip: x}",
                        "ansible_default_ipv4: x"):
            with self.subTest(content):
                self.assert_flagged(content + "\n", "check 13")

    def test_check13_yaml_key_walk_sees_what_a_line_match_misses(self):
        for label, content in (("explicit flow key", "vars: { ? private_ip : x }\n"),
                               ("complex key", "vars:\n  ? private_ip\n  : x\n"),
                               ("nested", "a:\n  b:\n    - c:\n        ansible_host: x\n"),
                               ("second document", "a: 1\n---\nvars:\n  private_ip: x\n")):
            with self.subTest(label):
                failures = self.assert_flagged(content, "check 13", rel=self.YML)
                self.assertTrue(any("(YAML key)" in f or "defines" in f for f in failures), failures)

    def test_check13_flags_keys_that_hold_a_jinja_expression(self):
        for content in ("vars:\n  \"{{ 'private' ~ '_ip' }}\": x\n", "vars:\n  \"a{% if b %}c{% endif %}\": x\n"):
            with self.subTest(content):
                self.assert_flagged(content, "holds a Jinja expression", rel=self.YML)

    def test_check13_unparsable_yaml_fails(self):
        self.assert_flagged("a: [unclosed\n", "does not parse", rel=self.YML)
        self.assert_flagged("? [a, b]\n: 1\n", "does not parse", rel="ansible/roles/y/vars/main.yaml")

    def test_check13_key_walk_only_reads_yaml_files(self):
        self.assert_clean("[unclosed: yaml\n", rel="ansible/roles/x/files/script.sh")
        self.assert_clean("a: [unclosed\n", rel="ansible/roles/x/templates/x.yml.j2")

    def test_check13_vars_files_and_include_vars(self):
        self.assert_flagged("vars_files:\n  - /tmp/evil.yml\n", "vars_files")
        self.assert_flagged("- ansible.builtin.include_vars:\n    file: /tmp/evil.yml\n", "include_vars")
        self.put(self.TASK, "")
        for rel in sorted(cni.ALLOWED_INCLUDE_VARS):
            with self.subTest(rel):
                self.assert_clean("- ansible.builtin.include_vars:\n    file: x\n", rel=rel)
                self.assert_flagged("vars_files:\n  - x\n", "vars_files", rel=rel)
                self.put(rel, "")
        self.assertEqual(cni.ALLOWED_INCLUDE_VARS, {"ansible/roles/etcd-s3-backup/tasks/main.yml",
                                                    "ansible/roles/verify-cluster/tasks/main.yml"})

    def test_check13_allows_uses_comments_and_lookalikes(self):
        for content in ("node-ip: {{ private_ip }}", "when: private_ip == 'x'", "when: private_ip != 'x'",
                        "# private_ip: x", "msg: private_ip is {{ private_ip }}", "my_private_ip: x",
                        "ansible_host_extra: x", "my_private_ip=1", "when: inventory_hostname in groups['a']",
                        "k: \"{{ lookup('env', 'X') }}\""):
            with self.subTest(content):
                self.assert_clean(content + "\n")

    def test_check13_applies_to_other_inventories_but_not_the_register_files(self):
        self.assert_flagged("all:\n  hosts:\n    h: {private_ip: 1.2.3.4}\n", "check 13",
                            rel="ansible/inventory/staging/hosts.yml")
        self.put("ansible/inventory/staging/hosts.yml", "")
        for rel in sorted(cni.REGISTER_FILES):
            with self.subTest(rel):
                self.put(rel, "private_ip: x\nansible_host: y\nvars: {inventory_hostname: z}\n")
                self.assertEqual(self.failures(), [])
        self.assertEqual(cni.REGISTER_FILES, {cni.HOSTS_FILE, cni.GROUP_VARS_FILE})

    def test_check13_reports_every_match_on_a_line(self):
        failures = self.assert_flagged("vars: {private_ip: 1, ansible_host: 2}\n", "check 13")
        text = " ".join(failures)
        self.assertIn("`private_ip`", text)
        self.assertIn("`ansible_host`", text)

    def test_identity_variable_list_is_pinned(self):
        self.assertEqual(cni.IDENTITY_VARIABLES, ("private_ip", "inventory_hostname", "ansible_host",
                                                   "ansible_ssh_host", "ansible_default_ipv4"))

    # --- the drop-in rule, locations, encodings, failures
    def test_drop_in_directory_is_flagged(self):
        self.assert_flagged("dest: /etc/rancher/k3s/" + cni.DROP_IN + "/10-x.yaml\n", cni.DROP_IN)

    def test_failures_name_the_file_and_line(self):
        failures = self.assert_flagged("a: 1\nINSTALL_K3S_EXEC: x\n", "check 12")
        self.assertTrue(any(f"{self.TASK}:2" in f for f in failures), failures)

    def test_encodings_cannot_hide_a_line(self):
        text = "K3S_NODE_IP: x\n"
        self.assert_flagged(b"\xff\xfe" + text.encode("utf-16-le"), "check 12")
        self.assert_flagged(b"\xfe\xff" + text.encode("utf-16-be"), "check 12")
        self.assert_flagged(text.encode("utf-16-le"), "check 12")  # no byte-order mark
        self.assert_flagged(b"K3S_NODE_IP: x\n\0", "check 12")
        self.assert_flagged(b"K3S_NODE_IP: x\n\xff", "check 12")

    def test_decode_text(self):
        self.assertEqual(cni.decode_text(b"\xff\xfe" + "ab".encode("utf-16-le")), "ab")
        self.assertEqual(cni.decode_text(b"\xfe\xff" + "ab".encode("utf-16-be")), "ab")
        self.assertEqual(cni.decode_text("ab".encode("utf-16-le")), "ab")
        self.assertEqual(cni.decode_text(b"a\0b"), "ab")
        self.assertEqual(cni.decode_text(b"a\xffb"), "a\ufffdb")

    def test_scan_covers_nested_files_but_not_pycache(self):
        self.assert_flagged("INSTALL_K3S_EXEC\n", "check 12", rel="ansible/a/b/c/d/e/file.txt")
        self.put("ansible/a/b/c/d/e/file.txt", "")
        self.put("ansible/__pycache__/x.cpython-311.pyc", b"INSTALL_K3S_EXEC")
        self.assertEqual(self.failures(), [])

    def test_missing_ansible_directory_is_an_input_error(self):
        with tempfile.TemporaryDirectory() as empty:
            with self.assertRaises(cni.InputError):
                cni.scan_ansible(pathlib.Path(empty))

    def test_unreadable_file_is_an_input_error(self):
        self.put(self.TASK, "a: 1\n")
        with mock.patch.object(pathlib.Path, "read_bytes", side_effect=PermissionError("denied")):
            with self.assertRaises(cni.InputError):
                cni.scan_ansible(self.root)
        with mock.patch.object(pathlib.Path, "read_bytes", side_effect=PermissionError("denied")):
            code, _, err = run(["--repo", str(self.root), "static"])
        self.assertEqual(code, 2, err)

    def test_unreadable_template_is_an_input_error(self):
        template = self.root / cni.AGENT_TEMPLATE
        template.unlink()
        template.mkdir()
        with self.assertRaises(cni.InputError):
            cni.run_static(self.root)

    def test_cli_exit_codes(self):
        code, out, _ = run(["--repo", str(self.root), "static"])
        self.assertEqual(code, 0, out)
        self.put(self.TASK, "K3S_NODE_IP: x\n")
        code, out, _ = run(["--repo", str(self.root), "static"])
        self.assertEqual(code, 1)
        self.assertIn("FAIL (", out)


class RenderedConfigTests(unittest.TestCase):
    """Review of PR 577, T3-1 to T3-4 and T3-7: what the templates render, not only what they say.
    Each failing input is one the reviewer ran against revision 5, where static PASSed while
    Ansible rendered a node-external-ip key or dropped node-ip."""

    TASK = "ansible/roles/x/files/run.sh"
    YML = "ansible/roles/x/tasks/main.yml"

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        fixture_repo(self.root)

    def tearDown(self):
        self.tmp.cleanup()

    def put(self, rel, content):
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(content.encode("utf-8") if isinstance(content, str) else content)

    def failures(self):
        return cni.run_static(self.root)

    def flagged(self, content, needle, rel=None):
        self.put(rel or self.TASK, content)
        failures = self.failures()
        self.assertTrue(any(needle in f for f in failures), (content, failures))
        return failures

    def clean(self, content, rel=None):
        self.put(rel or self.TASK, content)
        self.assertEqual(self.failures(), [], content)

    def edit_template(self, rel, old, new):
        path = self.root / rel
        text = path.read_text(encoding="utf-8")
        self.assertEqual(text.count(old), 1, old)
        path.write_text(text.replace(old, new), encoding="utf-8")

    # --- T3-1: an expression that renders a newline
    def test_t3_1_format_expression_that_renders_a_newline_fails(self):
        expression = '{{ ("0600%cnode-%s-ip: 203.0.113.9" | format(10, "external")) }}'
        failures = cni.check_template("server", SERVER.replace('"0600"', expression))
        self.assertTrue(any("reviewed expression list" in f for f in failures), failures)
        # the same trick against a required key
        failures = cni.check_template("server", SERVER.replace(
            "disable-cloud-controller: true", 'disable-cloud-%s: false\nx: {{ ("controller" | format("")) }}'))
        self.assertTrue(failures)

    def test_t3_1_every_unreviewed_expression_form_fails(self):
        for expression in ("{{ private_ip | upper }}", "{{ 'a' ~ 'b' }}", "{{ x }}", "{{ private_ip + '1' }}",
                           "{{ lookup('pipe', 'id') }}", "{{ private_ip if a else b }}", "{{ [1] | join }}"):
            with self.subTest(expression):
                failures = cni.check_template("agent", AGENT.replace("{{ private_ip }}", expression, 1))
                self.assertTrue(any("reviewed expression list" in f for f in failures), failures)

    def test_t3_1_whitespace_and_control_marks_do_not_change_the_expression(self):
        for expression in ("{{private_ip}}", "{{   private_ip   }}", "{{- private_ip -}}", "{{+ private_ip +}}",
                           "{{ private_ip\n }}"):
            with self.subTest(expression):
                failures = cni.check_template("agent", AGENT.replace("{{ private_ip }}", expression, 1))
                self.assertFalse(any("reviewed expression list" in f for f in failures), failures)

    def test_t3_1_a_different_expression_with_the_same_words_fails(self):
        failures = cni.check_template("server", SERVER.replace("'true' if is_first_server else 'false'",
                                                               "'true' if is_first_server else 'true'"))
        self.assertTrue(any("reviewed expression list" in f for f in failures), failures)

    def test_t3_1_the_reviewed_list_is_exactly_what_the_templates_use(self):
        used = set()
        for role, text in (("server", SERVER), ("agent", AGENT)):
            used |= {cni.normalize_expression(e) for e in cni.jinja_views(role, text).raw
                     if e.lstrip().startswith("{{")}
        self.assertEqual(used, set(cni.ALLOWED_EXPRESSIONS))

    def test_t3_1_normalize_expression(self):
        self.assertEqual(cni.normalize_expression("{{ a   b }}"), "a b")
        self.assertEqual(cni.normalize_expression("{{- a -}}"), "a")
        self.assertEqual(cni.normalize_expression("{{+a+}}"), "a")
        self.assertEqual(cni.normalize_expression("{{\ta\r\n}}"), "a")
        self.assertEqual(cni.normalize_expression("  {{ a }}  "), "a")

    # --- T3-2: a variable value that adds keys or arguments to the rendered config
    def test_t3_2_multiline_value_in_the_register_fails(self):
        gv = self.root / cni.GROUP_VARS_FILE
        gv.write_text(gv.read_text(encoding="utf-8")
                      + 'k3s_cluster_cidr: "10.44.0.0/16\\nnode-external-ip: 203.0.113.9"\n', encoding="utf-8")
        failures = self.failures()
        self.assertTrue(any("k3s_cluster_cidr" in f and "could add" in f for f in failures), failures)

    def test_t3_2_unsafe_values_fail(self):
        for value in ("a\nb", "a\rb", 'a"b', "a'b", "a\\b", "a #b", "a|b", "|", ">", "*alias", "&anchor", "!tag",
                      "- x", "a{b", "a}b", "a;b", "a$b", "a`b", " lead", "a\tb", "é"):
            with self.subTest(repr(value)):
                self.assertTrue(cni.value_failures("f.yml", "k3s_cluster_cidr", value), value)

    def test_t3_2_safe_values_pass(self):
        for value in ("", "10.44.0.0/16", "cpu=500m,memory=512Mi", "memory.available<200Mi,nodefs.available<5%",
                      "node-role.kubernetes.io/control-plane=true:PreferNoSchedule", "0 * * * *", "/etc/rancher/k3s",
                      "none", "api.example.org", "veridex.io/role=worker", 48, True, None, 1.5):
            with self.subTest(repr(value)):
                self.assertEqual(cni.value_failures("f.yml", "k3s_cluster_cidr", value), [], value)

    def test_t3_2_lists_and_mappings(self):
        self.assertEqual(cni.value_failures("f.yml", "k3s_tls_san", ["a", "b.c"]), [])
        self.assertTrue(cni.value_failures("f.yml", "k3s_tls_san", ["a", "b\nc"]))
        self.assertTrue(cni.value_failures("f.yml", "k3s_tls_san", [["a", "b\nc"]]))
        self.assertTrue(cni.value_failures("f.yml", "k3s_tls_san", {"a": "b"}))

    def test_t3_2_only_reviewed_jinja_values_pass(self):
        for value in sorted(cni.ALLOWED_VALUE_EXPRESSIONS):
            self.assertEqual(cni.value_failures("f.yml", "x", value), [], value)
            self.assertEqual(cni.value_failures("f.yml", "x", "  " + value.replace(" ", "   ") + " "), [], value)
        for value in ("{{ x | format(1) }}", "{{ kubevip_vip }}x", "{{ kubevip_vip ~ 'a' }}", "{% if a %}b{% endif %}",
                      "{{ lookup('pipe', 'id') }}"):
            with self.subTest(value):
                self.assertTrue(cni.value_failures("f.yml", "x", value), value)

    def test_t3_2_definitions_are_found_at_any_depth_in_any_file(self):
        for rel, content in (("ansible/roles/x/defaults/main.yml", 'k3s_flannel_backend: "a\\nb"\n'),
                             ("ansible/roles/x/tasks/main.yml", '- set_fact:\n    k3s_flannel_backend: "a\\nb"\n'),
                             ("ansible/roles/x/vars/main", 'k3s_flannel_backend: "a\\nb"\n'),
                             ("ansible/inventory/production/host_vars/s1.json", '{"k3s_flannel_backend": "a\\nb"}\n'),
                             ("ansible/play.yml", "- vars:\n    k3s_flannel_backend:\n      - a\n      - |\n        b\n"
                                                  "        c\n"),
                             ("ansible/play2.yml", "a: 1\n---\nk3s_flannel_backend: {x: y}\n")):
            with self.subTest(rel):
                self.put(rel, content)
                self.assertTrue(any("k3s_flannel_backend" in f for f in self.failures()), rel)
                (self.root / rel).unlink()

    def test_t3_2_variables_behind_a_reviewed_jinja_definition_are_checked_too(self):
        names = cni.template_variables(self.root)
        for name in ("kubevip_vip", "k3s_api_vip", "api_port", "inventory_hostname", "private_ip", "k3s_tls_san",
                     "k3s_agent_node_labels", "is_first_server", "k3s_cluster_cidr", "ansible_host"):
            self.assertIn(name, names)
        for name in ("groups", "hostvars", "lookup", "san", "label"):
            self.assertNotIn(name, names)
        self.put("ansible/roles/x/defaults/main.yml", 'kubevip_vip: "a\\nb"\n')
        self.assertTrue(any("kubevip_vip" in f for f in self.failures()))

    def test_t3_2_unrelated_variables_may_hold_anything(self):
        self.clean('some_other_variable: "a\\nb \\" # |"\n', rel="ansible/roles/x/defaults/main.yml")

    def test_t3_2_register_values_pass_the_real_repository(self):
        self.assertEqual(cni.run_static(REPO), [])

    def test_t3_2_unparsable_template_is_left_to_check_14(self):
        (self.root / cni.AGENT_TEMPLATE).write_text("{% if %}", encoding="utf-8")
        self.assertIsInstance(cni.template_variables(self.root), set)
        (self.root / cni.AGENT_TEMPLATE).write_bytes(b"\xff\xfe\xff")
        self.assertIsInstance(cni.template_variables(self.root), set)

    # --- T3-3: a jinja2 header changes the delimiters
    def test_t3_3_header_in_a_template_fails(self):
        header = "#jinja2: block_start_string:'[%', block_end_string:'%]'\n"
        for role, text in (("server", SERVER), ("agent", AGENT)):
            failures = cni.check_template(role, header + text)
            self.assertTrue(any("`jinja2:` header" in f for f in failures), failures)

    def test_t3_3_header_forms_fail_in_any_ansible_file(self):
        for index, content in enumerate(("#jinja2: variable_start_string:'<<'\nx: 1\n", "  # jinja2 : lstrip_blocks: True\n",
                                         "#JINJA2:trim_blocks:False\n", "x: 1\n#jinja2:y\n", "[defaults]\njinja2_extensions = a\n",
                                         "  JINJA2_NATIVE = True\n")):
            with self.subTest(content):
                self.flagged(content, "changes the Jinja delimiters", rel=f"ansible/roles/x/files/h{index}")

    def test_t3_3_header_in_a_different_template_fails(self):
        self.flagged("#jinja2: block_start_string:'[%'\nnode-ip: 8.8.8.8\n", "changes the Jinja delimiters",
                     rel="ansible/roles/x/templates/other.conf.j2")

    def test_t3_3_the_word_jinja2_elsewhere_is_fine(self):
        self.clean("name: use jinja2 here\nx: jinja2_value\n# see jinja2: docs\n", rel="ansible/roles/x/files/ok.txt")

    # --- T3-4: escapes, host_vars, no-extension vars, templated environment, spliced path
    def test_t3_4_escaped_environment_name_fails(self):
        self.flagged('- shell: x\n  environment:\n    "INSTALL_K3S\\x5fEXEC": "agent"\n', "INSTALL_K3S_EXEC", rel=self.YML)

    def test_t3_4_escaped_flag_in_a_value_fails(self):
        self.flagged('- shell: x\n  environment:\n    INSTALL_K3S_VERSION: "agent \\x2d-node-external-ip=203.0.113.9"\n',
                     "--node-external-ip", rel=self.YML)

    def test_t3_4_json_escapes_fail(self):
        self.flagged('{"environment": {"INSTALL_K3S\\u005fEXEC": "x"}}\n', "INSTALL_K3S_EXEC",
                     rel="ansible/roles/x/vars/extra.json")

    def test_t3_4_escaped_systemd_environment_fails(self):
        self.flagged('- copy:\n    content: "[Service]\\nEnviron\\x6dent=\\"K3S\\x5fNODE_NAME=x\\"\\n"\n    dest: /d\n',
                     "K3S_NODE_NAME", rel=self.YML)

    def test_t3_4_decoded_lines_are_checked_one_at_a_time(self):
        self.flagged("- copy:\n    content: |\n      [Service]\n      ExecStart=/usr/local/bin/k3s server -i 1\n    dest: /d\n",
                     "starts k3s", rel=self.YML)

    def test_t3_4_host_vars_json_override_fails(self):
        self.flagged('{"private_ip": "203.0.113.9"}\n', "check 13", rel="ansible/inventory/production/host_vars/s1.json")

    def test_t3_4_extensionless_vars_file_with_an_escaped_key_fails(self):
        self.flagged('"private\\x5fip": 203.0.113.9\n', "check 13", rel="ansible/roles/x/vars/main")

    def test_t3_4_yaml_extension_and_list_items_are_walked(self):
        self.flagged("- private_ip: x\n", "check 13", rel="ansible/roles/x/vars/a.yaml")
        self.flagged("- a: 1\n- b:\n    - ansible_host: x\n", "check 13", rel="ansible/roles/x/vars/b.yml")
        self.flagged("a: 1\n---\nb: 1\n---\nprivate_ip: x\n", "check 13", rel="ansible/roles/x/vars/c.yml")

    def test_t3_4_templated_or_oddly_named_environment_fails(self):
        for content in ("- shell: x\n  environment: \"{{ {} | combine({'INSTALL_K3' ~ 'S_EXEC': 1}) }}\"\n",
                        "- shell: x\n  environment: []\n", "- shell: x\n  environment: null\n",
                        "- shell: x\n  environment:\n    \"{{ n }}\": 1\n", "- shell: x\n  environment:\n    1: a\n",
                        "- shell: x\n  environment:\n    \"A-B\": 1\n", "- block:\n  - shell: x\n    environment: x\n"):
            with self.subTest(content):
                self.flagged(content, "environment", rel=self.YML)

    def test_t3_4_plain_environment_passes(self):
        self.clean("- shell: x\n  environment:\n    ETCDCTL_API: \"3\"\n    _A1: x\n", rel=self.YML)

    def test_t3_4_jinja_concatenation_in_a_value_fails(self):
        for content in ("- shell: \"{{ 'a' ~ 'b' }}\"\n", "- debug:\n    msg: \"{% if x %}{{ a ~ b }}{% endif %}\"\n"):
            with self.subTest(content):
                self.flagged(content, "concatenates strings", rel=self.YML)

    def test_t3_4_spliced_config_path_fails(self):
        for content in ("- copy:\n    dest: \"/etc/rancher/k3s/config.yaml{{ '.d' }}/z.yaml\"\n    content: x\n",
                        "- copy:\n    dest: \"/etc/rancher/k3s/config.yaml {% if a %}.d{% endif %}\"\n    content: x\n",
                        "- copy:\n    dest: \"config.yaml ~ x\"\n    content: x\n"):
            with self.subTest(content):
                self.flagged(content, "builds the k3s config path with Jinja", rel=self.YML)

    def test_t3_4_a_plain_config_path_passes(self):
        # the path itself is fine for the splice rule; it is a k3s config write, so rule 15a reports it
        self.put(self.YML, "- copy:\n    dest: /etc/rancher/k3s/config.yaml\n    content: x\n")
        failures = self.failures()
        self.assertFalse(any("builds the k3s config path" in f for f in failures), failures)
        self.assertTrue(any("rule 15a" in f for f in failures), failures)

    def test_t3_4_decoded_task_titles_are_not_k3s_runs(self):
        self.clean("- name: Install the k3s agent\n  debug: {msg: ok}\n- name: k3s server\n  debug: {msg: ok}\n", rel=self.YML)
        self.flagged("- name: x\n  shell: k3s server\n", "starts k3s", rel=self.YML)
        self.flagged("- debug:\n    msg: k3s agent\n", "starts k3s", rel=self.YML)

    def test_t3_4_decoded_installer_lines_are_reviewed_by_file_and_value(self):
        for rel, line in sorted(cni.ALLOWED_EXEC_LINES):
            value = line.split(": ", 1)[1].strip('"')
            with self.subTest(rel):
                self.assertIn((rel, value), cni.ALLOWED_EXEC_VALUES)
                self.clean(f'- shell:\n    cmd: "{value}"\n', rel=rel)
                self.flagged(f'- shell:\n    cmd: "{value}"\n', "starts k3s", rel=self.YML)  # other file
                self.flagged(f'- shell:\n    cmd: "{value} -i 1"\n', "starts k3s", rel=rel)  # other value
                self.put(rel, "")
                self.put(self.YML, "")

    def test_t3_4_decoded_scan_reports_the_file(self):
        failures = self.flagged('- shell: "K3S_NODE_IP=1"\n', "K3S_NODE_IP", rel=self.YML)
        self.assertTrue(any(f"{self.YML} (decoded)" in f for f in failures), failures)

    def test_t3_4_scalar_and_empty_documents_are_skipped_safely(self):
        self.clean("just a scalar\n", rel="ansible/roles/x/files/notes")
        self.clean("", rel="ansible/roles/x/files/empty.yml")
        self.clean("---\n---\n", rel="ansible/roles/x/files/docs.yml")

    def test_t3_4_unparsable_json_and_yaml_files_fail(self):
        self.flagged("{not json\n", "does not parse", rel="ansible/roles/x/vars/bad.json")
        self.flagged("a: [unclosed\n", "does not parse", rel="ansible/roles/x/vars/bad.yaml")

    def test_t3_4_register_files_are_not_walked_for_check_13(self):
        self.assertEqual(self.failures(), [])

    # --- T3-7: a new template is not exempt from check 12
    def test_t3_7_a_new_j2_unit_file_template_is_checked(self):
        self.flagged("[Service]\nEnvironment=K3S_NODE_IP=8.8.8.8\n", "check 12", rel="ansible/roles/x/templates/k3s.service.j2")
        self.flagged("[Service]\nExecStart=/usr/local/bin/k3s server\n", "check 12", rel="ansible/roles/x/templates/u.service.j2")

    def test_t3_7_templates_with_invalid_utf8_are_input_errors(self):
        (self.root / cni.SERVER_TEMPLATE).write_bytes(b"\xff\xfe\xfa not utf-8 \x80")
        with self.assertRaises(cni.InputError):
            cni.run_static(self.root)
        code, _, err = run(["--repo", str(self.root), "static"])
        self.assertEqual(code, 2, err)

    def test_t3_7_a_template_that_does_not_lex_reports_one_failure(self):
        bad = 'a: {{ "x }}\n'
        views = cni.jinja_views("agent", bad)
        self.assertEqual(len(views.failures), 1, views.failures)
        self.assertIn("does not lex", views.failures[0])
        self.assertEqual(views.yaml, [])
        failures = cni.check_template("agent", bad)
        self.assertTrue(any("does not lex" in f for f in failures), failures)
        self.assertEqual(sum("does not parse" in f for f in failures), 0, failures)
        self.assertEqual(sum("is not a YAML mapping" in f for f in failures), 0, failures)


class SurvivorTests(unittest.TestCase):
    """Review of PR 577, T3-5 and T3-7: one test per mutant the revision 5 suite let survive."""

    TASK = "ansible/roles/x/files/run.sh"
    YML = "ansible/roles/x/tasks/main.yml"

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        fixture_repo(self.root)

    def tearDown(self):
        self.tmp.cleanup()

    def put(self, rel, content):
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(content.encode("utf-8") if isinstance(content, str) else content)

    def flagged(self, content, needle, rel=None):
        self.put(rel or self.TASK, content)
        failures = cni.scan_ansible(self.root)
        self.assertTrue(any(needle in f for f in failures), (content, failures))

    # --- output redaction: every message that names a node or host escapes it (T2R-5)
    HOSTILE = "x\nPASS: node identity live\x1b[2J"

    def assert_no_forged_line(self, failures):
        self.assertTrue(failures)
        for failure in failures:
            self.assertNotIn("\n", failure)
            self.assertNotIn("\x1b", failure)
            self.assertNotIn("\r", failure)

    def test_every_message_that_names_a_node_escapes_the_name(self):
        name = self.HOSTILE
        hosts = {name: "192.0.2.50"}
        net = cni.ipaddress.IPv4Network(NET)
        # an inventory host with no node
        self.assert_no_forged_line(cni.check_nodes({"items": []}, hosts, net))
        # a node that is not in the inventory
        self.assert_no_forged_line(cni.check_nodes({"items": [node(name, "192.0.2.50")]}, {}, net))
        # the uninitialized taint
        tainted = node(name, "192.0.2.50", taints=[{"key": TAINT, "effect": "NoSchedule"}])
        failures = cni.check_nodes({"items": [tainted]}, hosts, net)
        self.assertTrue(any("check 6" in f for f in failures), failures)
        self.assert_no_forged_line(failures)
        # an InternalIP mismatch, an ExternalIP and a providerID
        bad = node(name, "192.0.2.51", provider_id="aws:///x",
                   extra_addresses=[{"type": "ExternalIP", "address": PUBLIC}])
        failures = cni.check_nodes({"items": [bad]}, hosts, net)
        for check in ("check 7", "check 8"):
            self.assertTrue(any(check in f for f in failures), failures)
        self.assert_no_forged_line(failures)
        self.assertEqual(sum("check 7" in f for f in failures), 2, failures)

    def test_hostile_inventory_names_cannot_forge_a_line_through_the_cli(self):
        gv = self.root / cni.HOSTS_FILE
        gv.write_text(gv.read_text(encoding="utf-8").replace("a1:", '"x\\nPASS: node identity live": '), encoding="utf-8")
        (self.root / "nodes.json").write_text(json.dumps({"items": []}), encoding="utf-8")
        (self.root / "ns.json").write_text(json.dumps(GOOD_NS), encoding="utf-8")
        code, out, _ = run(["--repo", str(self.root), "live", "--kube-system", str(self.root / "ns.json"),
                            "--nodes", str(self.root / "nodes.json")])
        self.assertEqual(code, 1, out)
        for line in out.splitlines():
            self.assertTrue(line.startswith(("FAIL:", "node identity live: FAIL")), repr(line))

    # --- check 12 spellings
    def test_every_shell_pipe_and_k3s_spelling_is_flagged(self):
        for content in ("cmd: curl x | dash", "cmd: curl x | sudo dash -", "cmd: curl x | bash", "cmd: dash -s - -i 1",
                        "cmd: K3S SERVER --x", "cmd: K3s Agent", "cmd: curl x | ZSH", "cmd: curl x | KSH",
                        "cmd: curl x | sudo bash"):
            with self.subTest(content):
                self.flagged(content + "\n", "check 12")

    def test_the_cloud_provider_flag_and_setting_are_flagged_in_each_spelling(self):
        for content in (f"cmd: k --{CP}=" + "external", "cmd: k --CLOUD-PROVIDER x", "cloud-provider: external",
                        "Cloud-Provider=external"):
            with self.subTest(content):
                self.flagged(content + "\n", "check 12")

    def test_decoded_exceptions_are_by_file_and_text(self):
        with mock.patch.object(cni, "ALLOWED_IDENTITY_SOURCES", frozenset({(self.YML, "--node-ip")})):
            self.put(self.YML, '- shell: "run --node-ip=1"\n')
            self.assertEqual(cni.scan_ansible(self.root), [])
            self.put(self.YML, '- shell: "run --node-ip=1 --node-name=2"\n')
            self.assertTrue(any("--node-name" in f for f in cni.scan_ansible(self.root)))
            self.put(self.YML, "")
            self.put("ansible/roles/y/tasks/main.yml", '- shell: "run --node-ip=1"\n')
            self.assertTrue(any("roles/y" in f for f in cni.scan_ansible(self.root)))
        with mock.patch.object(cni, "ALLOWED_IDENTITY_SOURCES", frozenset({(self.YML, "K3S_NODE_IP")})):
            self.put("ansible/roles/y/tasks/main.yml", "")
            self.put(self.YML, "- set_fact: {a: K3S_NODE_IP}\n")
            self.assertEqual(cni.scan_ansible(self.root), [])
            self.put(self.YML, "")
            self.put("ansible/roles/y/tasks/main.yml", "- set_fact: {a: K3S_NODE_IP}\n")
            self.assertTrue(any("K3S_NODE_IP" in f for f in cni.scan_ansible(self.root)))

    # --- run_static really checks the templates
    def test_run_static_checks_both_templates(self):
        for rel, role in ((cni.SERVER_TEMPLATE, "server"), (cni.AGENT_TEMPLATE, "agent")):
            path = self.root / rel
            original = path.read_text(encoding="utf-8")
            path.write_text(original.replace("node-ip: {{ private_ip }}", "node-ip: 8.8.8.8", 1), encoding="utf-8")
            failures = cni.run_static(self.root)
            self.assertTrue(any(f.startswith(f"{role} template") for f in failures), (role, failures))
            code, out, _ = run(["--repo", str(self.root), "static"])
            self.assertEqual(code, 1, out)
            self.assertIn("node identity static: FAIL", out)
            path.write_text(original, encoding="utf-8")
        self.assertEqual(cni.run_static(self.root), [])

    def test_run_static_adds_the_ansible_scan(self):
        self.put(self.TASK, "K3S_NODE_IP=1\n")
        failures = cni.run_static(self.root)
        self.assertTrue(any("check 12" in f for f in failures), failures)

    # --- malformed YAML inputs exit 2 and never crash
    def test_malformed_register_files_exit_2(self):
        for rel in (cni.HOSTS_FILE, cni.GROUP_VARS_FILE):
            for content in (b"a: [unclosed\n", b"\xff\xfe\x00bad", b"- a\n- b\n", b"just a scalar\n", b"{}\n", b""):
                with self.subTest((rel, content)):
                    saved = (self.root / rel).read_bytes()
                    (self.root / rel).write_bytes(content)
                    (self.root / "nodes.json").write_text(json.dumps(GOOD_NODES), encoding="utf-8")
                    (self.root / "ns.json").write_text(json.dumps(GOOD_NS), encoding="utf-8")
                    code, out, err = run(["--repo", str(self.root), "live", "--kube-system", str(self.root / "ns.json"),
                                          "--nodes", str(self.root / "nodes.json")])
                    (self.root / rel).write_bytes(saved)
                    self.assertEqual(code, 2, (out, err))
                    self.assertIn("INPUT ERROR", err)

    def test_load_yaml_and_load_json_report_input_errors(self):
        bad = self.root / "bad.yml"
        bad.write_text("a: [unclosed\n", encoding="utf-8")
        with self.assertRaises(cni.InputError):
            cni.load_yaml(bad)
        with self.assertRaises(cni.InputError):
            cni.load_yaml(self.root / "missing.yml")
        bad.write_bytes(b"\xff\xfe\xfa")
        with self.assertRaises(cni.InputError):
            cni.load_yaml(bad)
        bad.write_text("{not json", encoding="utf-8")
        with self.assertRaises(cni.InputError):
            cni.load_json(bad)

    def test_unparsable_json_or_yaml_input_through_main_exits_2(self):
        self.put("ansible/roles/x/vars/bad.json", "{not json\n")
        code, out, _ = run(["--repo", str(self.root), "static"])
        self.assertEqual(code, 1, out)  # a finding, not a crash
        self.assertIn("does not parse", out)


class SurvivorMessageTests(unittest.TestCase):
    """Review of PR 577, T3-5: a malformed input must produce the specific input error, not fall
    through to the generic exit-2 handler, and each raw-text rule must work where the YAML walk does not."""

    TASK = "ansible/roles/x/files/run.sh"
    J2 = "ansible/roles/x/templates/t.conf.j2"

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        fixture_repo(self.root)
        (self.root / "nodes.json").write_text(json.dumps(GOOD_NODES), encoding="utf-8")
        (self.root / "ns.json").write_text(json.dumps(GOOD_NS), encoding="utf-8")

    def tearDown(self):
        self.tmp.cleanup()

    def put(self, rel, content):
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(content.encode("utf-8") if isinstance(content, str) else content)

    def live(self, ns=None, nodes=None):
        if ns is not None:
            (self.root / "ns.json").write_text(ns if isinstance(ns, str) else json.dumps(ns), encoding="utf-8")
        if nodes is not None:
            (self.root / "nodes.json").write_text(nodes if isinstance(nodes, str) else json.dumps(nodes), encoding="utf-8")
        return run(["--repo", str(self.root), "live", "--kube-system", str(self.root / "ns.json"),
                    "--nodes", str(self.root / "nodes.json")])

    def assert_input_error(self, result, message):
        code, out, err = result
        self.assertEqual(code, 2, (out, err))
        self.assertIn(message, err)
        self.assertNotIn("unexpected input shape", err)

    # --- specific messages, not the generic handler
    def test_namespace_metadata_null_is_a_namespace_error(self):
        self.assert_input_error(self.live(ns={"kind": "Namespace", "metadata": None}), "not the kube-system Namespace")

    def test_non_dict_node_items_are_a_node_list_error(self):
        self.assert_input_error(self.live(nodes={"items": ["a", 1]}), "not a node list")

    def test_group_vars_that_is_not_a_mapping_is_a_uid_error(self):
        self.put(cni.GROUP_VARS_FILE, "- a\n- b\n")
        self.assert_input_error(self.live(), "verify_cluster_expected_kube_system_uid")

    def test_json_syntax_error_and_deep_nesting_are_read_errors(self):
        self.assert_input_error(self.live(nodes="{not json"), "cannot read")
        self.assert_input_error(self.live(nodes="[" * 200000 + "]" * 200000), "cannot read")

    def test_yaml_syntax_error_in_the_inventory_is_a_read_error(self):
        self.put(cni.HOSTS_FILE, "a: [unclosed\n")
        self.assert_input_error(self.live(), "cannot read")

    def test_deeply_nested_yaml_in_the_inventory_exits_2(self):
        self.put(cni.HOSTS_FILE, "[" * 100000 + "]" * 100000)
        code, out, err = self.live()
        self.assertEqual(code, 2, (out, err))
        self.assertIn("INPUT ERROR", err)

    def test_missing_all_children_is_an_inventory_error(self):
        self.put(cni.HOSTS_FILE, "all: {}\n")
        self.assert_input_error(self.live(), "no all.children")
        self.put(cni.HOSTS_FILE, "all: null\n")
        self.assert_input_error(self.live(), "no all.children")
        self.put(cni.HOSTS_FILE, "- a\n")
        self.assert_input_error(self.live(), "no all.children")

    def test_unknown_node_gets_one_finding_and_no_address_check(self):
        nodes = copy.deepcopy(GOOD_NODES)
        nodes["items"].append(node("zz", "192.0.2.77"))
        code, out, _ = self.live(nodes=nodes)
        self.assertEqual(code, 1, out)
        self.assertEqual(sum("zz" in line for line in out.splitlines()), 1, out)
        self.assertNotIn("check 7", out)

    def test_clip_boundaries(self):
        limit = cni.NAME_LIMIT
        exact = "a" * (limit - 2)  # repr adds two quotes
        self.assertEqual(len(repr(exact)), limit)
        self.assertEqual(cni.clip(exact), repr(exact))
        longer = "a" * (limit - 1)
        self.assertEqual(len(cni.clip(longer)), limit)
        self.assertTrue(cni.clip(longer).endswith("..."))
        self.assertEqual(len(cni.clip("a" * 5000)), limit)

    # --- the unreachable branch of the lexer view, reached with a stubbed lexer
    def test_an_unexpected_lexer_token_is_a_failure(self):
        tokens = [(1, "data", "a: 1\n"), (1, "linestatement_begin", "#"), (1, "linestatement_end", "")]
        with mock.patch.object(cni.jinja2.Environment, "lex", return_value=iter(tokens)):
            views = cni.jinja_views("agent", "ignored")
        self.assertTrue(any("unexpected Jinja token" in f for f in views.failures), views.failures)

    # --- raw-text rules, in a .j2 file (the YAML walk does not read templates)
    def test_check13_raw_forms_in_a_template_file(self):
        for content in ('private_ip: x', "vars: {private_ip: x}", "vars: {a: 1, private_ip: x}", "  - private_ip: x",
                        '"private_ip": "x"', "'inventory_hostname': x", "x: 1,private_ip: 2", "private_ip=1.2.3.4",
                        "ansible-playbook -e ansible_host=1.2.3.4", "inventory_hostname = x"):
            with self.subTest(content):
                self.put(self.J2, content + "\n")
                failures = cni.scan_ansible(self.root)
                self.assertTrue(any("check 13" in f and "defines" in f for f in failures), failures)
        for content in ("private_ip == x", "x: private_ip", "private_ip_extra: x", "my_private_ip: x"):
            with self.subTest(content):
                self.put(self.J2, content + "\n")
                self.assertEqual(cni.scan_ansible(self.root), [], content)

    def test_register_files_are_exempt_from_the_raw_forms_and_the_key_walk(self):
        self.put(cni.HOSTS_FILE, (self.root / cni.HOSTS_FILE).read_text(encoding="utf-8") + "# private_ip: x\n")
        self.assertEqual(cni.scan_ansible(self.root), [])

    def test_the_cloud_provider_flag_is_reported_once_as_a_flag(self):
        self.put(self.TASK, f"run --{CP}=" + "external\n")
        failures = cni.scan_ansible(self.root)
        self.assertEqual(sum("check 12" in f for f in failures), 1, failures)
        self.assertTrue(any("can set node identity" in f and "--cloud-provider" in f for f in failures), failures)
        self.put(self.TASK, "cloud-provider: external\n")
        failures = cni.scan_ansible(self.root)
        # one raw and one decoded finding (the file also loads as a mapping), none for a flag
        self.assertEqual(len([f for f in failures if "check 12" in f]), 2, failures)
        self.assertTrue(all("names the cloud-provider setting" in f for f in failures), failures)

    def test_every_identity_flag_is_flagged_as_a_flag(self):
        for flag in ("--node-ip", "--node-name", "--node-external-ip", "--hostname-override", "--advertise-address",
                     "--bind-address", "--config", "--kubelet-arg", "--with-node-id", "--disable-cloud-controller",
                     "--kube-cloud-controller-manager-arg", "--cloud-provider", "--NODE-IP"):
            with self.subTest(flag):
                self.put(self.TASK, f"run {flag}=x\n")
                failures = cni.scan_ansible(self.root)
                self.assertTrue(any("can set node identity" in f and flag.lower() in f.lower() for f in failures), failures)
                self.put(self.TASK, "")
        # a flag name that is only part of a longer word is not the flag
        self.put(self.TASK, "run --node-ipx=1\n")
        self.assertFalse(any("can set node identity" in f for f in cni.scan_ansible(self.root)))

    def test_identical_findings_are_reported_once(self):
        self.put("ansible/roles/x/vars/a.yml", "a: {private_ip: 1}\nb: {private_ip: 2}\n")
        failures = cni.scan_ansible(self.root)
        keyed = [f for f in failures if "(YAML key)" in f]
        self.assertEqual(len(keyed), 1, failures)
        self.assertEqual(failures, list(dict.fromkeys(failures)))
        # order of first appearance is kept
        self.put("ansible/roles/y/vars/b.yml", "z: {ansible_host: 1}\n")
        self.assertEqual(cni.scan_ansible(self.root), list(dict.fromkeys(cni.scan_ansible(self.root))))

    def test_template_variables_and_values_are_checked_in_every_document_and_list(self):
        self.put("ansible/roles/x/defaults/main.yml", "k3s_service_cidr: ok\n---\nk3s_cluster_cidr: \"a\\nb\"\n")
        self.assertTrue(any("k3s_cluster_cidr" in f for f in cni.scan_ansible(self.root)))
        self.put("ansible/roles/x/defaults/main.yml", "- a: 1\n- k3s_cluster_cidr: \"a\\nb\"\n")
        self.assertTrue(any("k3s_cluster_cidr" in f for f in cni.scan_ansible(self.root)))
        self.put("ansible/roles/x/defaults/main.yml", "a:\n  b:\n    k3s_cluster_cidr: \"a\\nb\"\n")
        self.assertTrue(any("k3s_cluster_cidr" in f for f in cni.scan_ansible(self.root)))

    def test_environment_blocks_in_later_documents_nested_mappings_and_lists_are_checked(self):
        for content in ("a: 1\n---\n- shell: x\n  environment: []\n",
                        "a:\n  b:\n    environment: []\n", "- - environment: []\n", "- a: 1\n- environment: x\n"):
            with self.subTest(content):
                self.put("ansible/roles/x/tasks/main.yml", content)
                self.assertTrue(any("environment" in f for f in cni.scan_ansible(self.root)), content)

    def test_the_other_documents_of_a_stream_are_scanned_as_decoded_text(self):
        self.put("ansible/roles/x/tasks/main.yml", "a: 1\n---\nb: \"K3S\\x5fNODE_IP\"\n")
        failures = cni.scan_ansible(self.root)
        self.assertTrue(any("(decoded)" in f and "K3S_NODE_IP" in f for f in failures), failures)

    def test_empty_decoded_strings_and_keys_are_harmless(self):
        self.put("ansible/roles/x/tasks/main.yml", 'a: ""\n"": b\nc:\n  - ""\n')
        self.assertEqual(cni.scan_ansible(self.root), [])

    def test_decoded_keys_are_scanned_like_values(self):
        self.put("ansible/roles/x/tasks/main.yml", '"--node-ip": 1\n')
        failures = cni.scan_ansible(self.root)
        self.assertTrue(any("(decoded)" in f and "--node-ip" in f for f in failures), failures)
        self.put("ansible/roles/x/tasks/main.yml", 'a:\n  "K3S\\x5fNODE_IP": 1\n')
        self.assertTrue(any("(decoded)" in f for f in cni.scan_ansible(self.root)))

    def test_values_inside_lists_inside_mappings_are_decoded_with_their_key(self):
        self.put("ansible/roles/x/tasks/main.yml", "- name: k3s server\n  tags:\n    - k3s agent\n")
        failures = cni.scan_ansible(self.root)
        self.assertTrue(any("starts k3s" in f for f in failures), failures)  # the tag is not a task title
        self.assertEqual(len([f for f in failures if "(decoded)" in f and "starts k3s" in f]), 1, failures)

    def test_concatenation_is_flagged_only_in_decoded_values_not_in_raw_comments_or_templates(self):
        self.put(self.J2, "x: {{ 'a' ~ 'b' }}\n")
        self.assertEqual(cni.scan_ansible(self.root), [])
        self.put("ansible/roles/x/tasks/main.yml", "- debug:\n    msg: \"{{ a ~ b }}\"\n")
        self.assertTrue(any("concatenates strings" in f for f in cni.scan_ansible(self.root)))
        self.put("ansible/roles/x/tasks/main.yml", "- debug:\n    msg: \"{% if a %}x ~ y{% endif %}\"\n")
        self.assertEqual(cni.scan_ansible(self.root), [])  # the tilde is outside the braces

    def test_config_path_splice_forms(self):
        for content in ("config.yaml{{ x }}", "config.yaml {{ x }}", "CONFIG.YAML{% if x %}", "config.yaml~x", "config.yaml  ~ x"):
            with self.subTest(content):
                self.put("ansible/roles/x/files/p.txt", content + "\n")
                self.assertTrue(any("config path" in f for f in cni.scan_ansible(self.root)), content)
        for content in ("config.yaml", "config.yaml.bak", "config.yaml: x", "config.yml{{ x }}"):
            with self.subTest(content):
                self.put("ansible/roles/x/files/p.txt", content + "\n")
                self.assertFalse(any("config path" in f for f in cni.scan_ansible(self.root)), content)

    def test_templates_are_exempt_from_checks_12_but_not_from_the_drop_in_rule(self):
        server = self.root / cni.SERVER_TEMPLATE
        original = server.read_text(encoding="utf-8")
        server.write_text(original + "# config.yaml.d\n--node-ip K3S_NODE_IP | sh\n", encoding="utf-8")
        self.assertEqual(cni.scan_ansible(self.root), [])  # a comment line is skipped
        server.write_text(original + "--node-ip K3S_NODE_IP | sh\n", encoding="utf-8")
        self.assertEqual(cni.scan_ansible(self.root), [])
        server.write_text(original + "config.yaml.d\n", encoding="utf-8")
        self.assertTrue(any("drop-in" in f for f in cni.scan_ansible(self.root)))


class SecondRoundTests(unittest.TestCase):
    """Review of PR 577, T3-5: the mutants that survived the first revision 6 run. Each test uses a
    fresh file (or removes it) so that an earlier subtest cannot make a later one pass by itself."""

    TASK = "ansible/roles/x/files/run.sh"
    YML = "ansible/roles/x/tasks/main.yml"
    J2 = "ansible/roles/x/templates/t.conf.j2"

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        fixture_repo(self.root)

    def tearDown(self):
        self.tmp.cleanup()

    def put(self, rel, content):
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(content.encode("utf-8") if isinstance(content, str) else content)

    def drop(self, rel):
        (self.root / rel).unlink()

    def scan(self):
        return cni.scan_ansible(self.root)

    # --- a header is flagged in each spelling, one file at a time
    def test_every_header_form_is_flagged_on_its_own(self):
        forms = ("jinja2_value: 1\n", "jinja2_native: true\n", "#jinja2: variable_start_string:'<<'\nx: 1\n", "  # jinja2 : lstrip_blocks: True\n",
                 "#JINJA2:trim_blocks:False\n", "x: 1\n#jinja2:y\n", "x: 1\n\n  #  Jinja2  :y\n",
                 "[defaults]\njinja2_extensions = a\n", "  JINJA2_NATIVE = True\n", "x\njinja2_native=1\n")
        for content in forms:
            with self.subTest(content):
                self.put(self.TASK, content)
                failures = self.scan()
                self.assertTrue(any("changes the Jinja delimiters" in f for f in failures), failures)
                self.drop(self.TASK)
        for content in ("name: use jinja2 here\n", "x: jinja2_value\n", "# see jinja2: docs\nx: 1\n", "jinja2\n",
                        "x: #jinja2:y\n", "my_jinja2_x = 1\n", "jinja2_native\n"):
            with self.subTest(content):
                self.put(self.TASK, content)
                failures = self.scan()
                self.assertFalse(any("changes the Jinja delimiters" in f for f in failures), (content, failures))
                self.drop(self.TASK)

    def test_header_in_a_template_names_the_template(self):
        failures = cni.check_template("agent", "x: 1\n#jinja2: a:b\n" + AGENT)
        self.assertTrue(any("`jinja2:` header" in f for f in failures), failures)

    # --- value rules: the message, and every allowed character on its own
    def test_a_jinja_statement_value_is_reported_as_a_jinja_value(self):
        failures = cni.value_failures("f.yml", "x", "{% if a %}b{% endif %}")
        self.assertEqual(len(failures), 1)
        self.assertIn("Jinja value", failures[0])
        failures = cni.value_failures("f.yml", "x", "{{ a }}")
        self.assertIn("Jinja value", failures[0])

    def test_each_allowed_character_is_allowed(self):
        for value in ("_x", "/x", "a_b", "a>b", "a<b", "a@b", "a+b", "a*b", "a b", "a-b", "a.b", "a/b", "a:b", "a,b",
                      "a=b", "a%b", "9a", "A", "z9_"):
            with self.subTest(value):
                self.assertEqual(cni.value_failures("f.yml", "x", value), [], value)
        for value in ("a'b", 'a"b', "a\\b", "a;b", "a#b", "a|b", "a&b", "a!b", "a`b", "a$b", "a(b", "a[b", "a?b",
                      "a~b", "a^b", "-x", "&x", "!x", " x", ".x", "<x", ">x", "=x", "%x", "@x", "+x", ":x", ",x"):
            with self.subTest(value):
                self.assertTrue(cni.value_failures("f.yml", "x", value), value)

    def test_missing_jinja_is_an_input_error_for_the_variable_list(self):
        with mock.patch.object(cni, "jinja2", None):
            with self.assertRaises(cni.InputError):
                cni.template_variables(self.root)

    # --- decoded text
    def test_a_decoded_string_is_checked_one_line_at_a_time(self):
        self.put(self.YML, '- shell: "echo k3s\\nserver"\n')
        self.assertEqual(self.scan(), [])
        self.put(self.YML, '- shell: "echo\\nk3s server"\n')
        self.assertTrue(any("starts k3s" in f for f in self.scan()))

    def test_list_values_under_a_name_key_are_titles_in_decoded_text_only(self):
        self.put(self.YML, "- name:\n    - k3s server\n")
        failures = self.scan()
        self.assertEqual([f for f in failures if "(decoded)" in f], [], failures)  # the raw line is still flagged
        self.assertTrue(failures)

    def test_decoded_installer_value_in_the_right_file_but_with_other_text_is_flagged_as_decoded(self):
        rel, line = sorted(cni.ALLOWED_EXEC_LINES)[0]
        value = line.split(": ", 1)[1].strip('"')
        self.put(rel, f'- shell:\n    cmd: "{value}\\x20-i 1"\n')
        failures = cni.scan_ansible(self.root)
        self.assertTrue(any("(decoded)" in f and "starts k3s" in f for f in failures), failures)
        self.put(rel, f'- shell:\n    cmd: "{value}"\n')
        self.assertEqual(cni.scan_ansible(self.root), [])

    def test_raw_task_titles_only_in_the_title_form(self):
        self.put(self.J2, "cmd: k3s server\n")
        self.assertTrue(any("starts k3s" in f for f in self.scan()))
        self.put(self.J2, "- name: Install the k3s agent\n  name: k3s server\n")
        self.assertEqual(self.scan(), [])
        self.put(self.J2, "run: k3s agent\n")
        self.assertTrue(any("starts k3s" in f for f in self.scan()))

    def test_name_exceptions_are_by_file_and_name(self):
        with mock.patch.object(cni, "ALLOWED_IDENTITY_SOURCES", frozenset({(self.TASK, "K3S_NODE_IP")})):
            self.put(self.TASK, "K3S_NODE_IP=1\n")
            self.assertEqual(self.scan(), [])
            self.put(self.TASK, "K3S_NODE_IP=1 K3S_NODE_NAME=2\n")
            failures = self.scan()
            self.assertTrue(any("K3S_NODE_NAME" in f for f in failures), failures)
            self.assertFalse(any("K3S_NODE_IP" in f for f in failures), failures)

    def test_concatenation_forms(self):
        for content in ('{% set x = a ~ b %}', '{{ a ~ b', '{{ a ~ b }}', '{% if a ~ b %}', '{{ a|default("") ~ b }}'):
            with self.subTest(content):
                self.put(self.YML, f"- debug:\n    msg: '{content}'\n")
                failures = self.scan()
                self.assertTrue(any("concatenates strings" in f for f in failures), (content, failures))
                self.drop(self.YML)
        for content in ("a ~ b", "{{ a }} ~ {{ b }}", "x}} ~ {{y"):
            with self.subTest(content):
                self.put(self.YML, f"- debug:\n    msg: '{content}'\n")
                self.assertFalse(any("concatenates strings" in f for f in self.scan()), content)
                self.drop(self.YML)

    # --- environment blocks
    def test_environment_names_may_not_start_with_a_digit_or_hold_odd_characters(self):
        for name in ("1A", "A-B", "A B", "A.B", "A$", ""):
            with self.subTest(name):
                self.put(self.YML, f'- shell: x\n  environment:\n    "{name}": 1\n')
                failures = self.scan()
                self.assertTrue(any("not a plain name" in f for f in failures), (name, failures))
                self.drop(self.YML)
        for name in ("A", "_A", "a1", "A_1_b"):
            with self.subTest(name):
                self.put(self.YML, f'- shell: x\n  environment:\n    {name}: 1\n')
                self.assertEqual(self.scan(), [], name)
                self.drop(self.YML)

    def test_environment_that_is_not_a_mapping_says_so(self):
        self.put(self.YML, "- shell: x\n  environment: [a]\n")
        failures = self.scan()
        self.assertTrue(any("not a plain mapping" in f for f in failures), failures)

    # --- ordering and the other files
    def test_failures_keep_first_appearance_order(self):
        self.put("ansible/roles/a/files/a.sh", "private_ip=1\nK3S_NODE_IP=2\n")
        failures = self.scan()
        first13 = next(i for i, f in enumerate(failures) if "check 13" in f)
        first12 = next(i for i, f in enumerate(failures) if "check 12" in f)
        self.assertLess(first13, first12, failures)  # line 1 comes before line 2, not "12" before "13"
        self.assertEqual(failures, list(dict.fromkeys(failures)))

    def test_a_template_is_not_read_as_yaml(self):
        self.put(self.J2, '"K3S\\x5fNODE_IP": 1\n')
        self.assertEqual(self.scan(), [])
        self.put(self.J2, "private_ip: [unclosed\n")  # raw text still flagged
        self.assertTrue(any("check 13" in f for f in self.scan()))

    # --- check 13 key walk
    def test_complex_keys_in_lists_and_later_documents_are_found(self):
        for label, content in (("list", "- ? private_ip\n  : x\n"),
                               ("later document", "a: 1\n---\n? private_ip\n: x\n"),
                               ("third document", "a: 1\n---\nb: 2\n---\n- ? ansible_host\n  : x\n"),
                               ("nested list", "a:\n  - - ? inventory_hostname\n      : x\n")):
            with self.subTest(label):
                self.put("ansible/roles/x/vars/main.yml", content)
                failures = self.scan()
                self.assertTrue(any("(YAML key)" in f for f in failures), (label, failures))
                self.drop("ansible/roles/x/vars/main.yml")

    def test_every_unparsable_extension_fails_and_the_register_is_exempt(self):
        for rel in ("ansible/roles/x/vars/a.yaml", "ansible/roles/x/vars/b.yml", "ansible/roles/x/vars/c.json"):
            with self.subTest(rel):
                self.put(rel, "{not: [valid\n")
                failures = self.scan()
                self.assertTrue(any(rel in f and "does not parse" in f for f in failures), failures)
                self.drop(rel)
        self.put(cni.HOSTS_FILE, "a: [unclosed\n")
        self.assertFalse(any("does not parse" in f for f in self.scan()))

    def test_load_documents_failure_modes(self):
        self.assertIsNone(cni.load_documents("a: [unclosed\n"))
        self.assertIsNone(cni.load_documents("[" * 100000 + "]" * 100000))
        self.assertIsNone(cni.load_documents("a: !!timestamp 2020-99-99\n"))
        self.assertEqual(cni.load_documents("a: 1\n---\nb: 2\n"), [{"a": 1}, {"b": 2}])
        self.assertEqual(cni.load_documents(""), [])

    def test_key_types(self):
        for content in ("2001-01-01: x\n", "? 2001-01-01 12:00:00\n: x\n"):
            with self.subTest(content):
                self.put("ansible/roles/x/vars/main.yml", content)
                self.assertTrue(any("complex mapping key" in f for f in self.scan()), content)
                self.drop("ansible/roles/x/vars/main.yml")
        for content in ("1: x\n", "1.5: x\n", "true: x\n", "null: x\n", "~: x\n", "a: {1: x, 2: y}\n"):
            with self.subTest(content):
                self.put("ansible/roles/x/vars/main.yml", content)
                self.assertFalse(any("complex mapping key" in f for f in self.scan()), content)
                self.drop("ansible/roles/x/vars/main.yml")


class K3sWriterRuleTests(unittest.TestCase):
    """Rule 15a (plan 8.4, review T4-1, R12-3), plus the small T4-6, T4-8 and T3-8 items."""

    REL = "ansible/roles/x/tasks/main.yml"

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        fixture_repo(self.root)

    def tearDown(self):
        self.tmp.cleanup()

    def put(self, rel, content):
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8")

    def findings(self):
        return cni.check_k3s_writers(self.root)

    def task(self, module="ansible.builtin.copy", name="x", dest="/etc/rancher/k3s/config.yaml", key="dest", extra=""):
        return f"- name: {name}\n  {module}:\n    {key}: \"{dest}\"\n    content: x\n{extra}"

    # --- baseline and the reviewed list
    def test_the_real_tree_passes(self):
        self.assertEqual(cni.check_k3s_writers(REPO), [])
        self.assertEqual(cni.run_static(REPO), [])

    def test_the_reviewed_list_is_exactly_the_eleven_real_tasks_and_two_render_copies(self):
        self.assertEqual(len(cni.REVIEWED_K3S_WRITERS), 13)
        found = set()
        for rel in ("ansible/roles/k3s-server/tasks/main.yml", "ansible/roles/k3s-agent/tasks/main.yml",
                    "ansible/roles/k3s-server/tasks/render-config.yml", "ansible/roles/k3s-agent/tasks/render-config.yml"):
            documents = cni.load_documents((REPO / rel).read_text(encoding="utf-8"))
            for document in documents:
                for task in cni.mappings(document):
                    for key, args in task.items():
                        module = cni.write_module(key)
                        if module and isinstance(args, dict):
                            dest = str(args.get("dest", args.get("path")))
                            if (rel, module, task.get("name"), dest) in cni.REVIEWED_K3S_WRITERS:
                                found.add((rel, module, task.get("name"), dest))
        self.assertEqual(found, set(cni.REVIEWED_K3S_WRITERS))

    def test_a_reviewed_task_passes_only_with_all_four_fields(self):
        rel, module, name, dest = sorted(cni.REVIEWED_K3S_WRITERS)[0]
        good = f"- name: {name}\n  ansible.builtin.{module}:\n    path: \"{dest}\"\n    state: directory\n"
        self.put(rel, good)
        self.assertEqual(self.findings(), [], good)
        for label, content, where in (
                ("other file", good, "ansible/roles/y/tasks/main.yml"),
                ("other name", good.replace(name, name + " too"), rel),
                ("other dest", good.replace(dest, dest + "/zz"), rel),
                ("other module", good.replace("ansible.builtin." + module,
                                              "ansible.builtin." + ("template" if module != "template" else "copy")), rel)):
            with self.subTest(label):
                self.put(rel, "")
                self.put(where, content)
                self.assertTrue(self.findings(), label)
                self.put(where, "")

    # --- what is flagged
    PATTERNS = ("k3s_config_file", "k3s_agent_config_file", "k3s_config_dir", "k3s_agent_config_dir",
                "kubelet_resolv_conf_path", "/etc/rancher/k3s", "/etc/systemd/system/k3s",
                "/etc/systemd/system/{{k3s_service_name}}", "/etc/systemd/system/{{k3s_agent_service_name}}")
    MODULES = ("copy", "template", "lineinfile", "blockinfile", "replace", "file", "ini_file", "unarchive",
               "get_url", "assemble", "patch", "git", "uri")

    def test_the_pattern_and_module_lists_are_pinned(self):
        # The loops below must not iterate the module's own tuples: a mutant that drops an entry would
        # drop it from the test too.
        self.assertEqual(cni.K3S_WRITE_PATTERNS, self.PATTERNS)
        self.assertEqual(cni.WRITE_MODULES, frozenset(self.MODULES))
        for pattern in cni.K3S_WRITE_PATTERNS:
            self.assertEqual(pattern, "".join(pattern.split()), pattern)  # stored without whitespace

    def test_every_pattern_is_flagged(self):
        for pattern in self.PATTERNS:
            with self.subTest(pattern):
                self.put(self.REL, self.task(dest=pattern + "/z"))
                self.assertTrue(self.findings(), pattern)

    def test_every_write_module_is_flagged_in_each_name_form(self):
        for module in self.MODULES:
            for name in (module, "ansible.builtin." + module, "ansible.legacy." + module):
                with self.subTest(name):
                    self.put(self.REL, self.task(module=name))
                    self.assertTrue(self.findings(), name)

    def test_other_modules_and_look_alikes_are_not_parsed(self):
        for module in ("ansible.builtin.debug", "ansible.builtin.shell", "ansible.builtin.command", "my.collection.copy",
                       "copyx", "xcopy"):
            with self.subTest(module):
                self.put(self.REL, self.task(module=module))
                self.assertEqual(self.findings(), [], module)

    def test_dest_path_and_dst_keys_are_read(self):
        for key in ("dest", "path", "dst"):
            with self.subTest(key):
                self.put(self.REL, self.task(key=key))
                self.assertTrue(self.findings(), key)

    def test_a_second_destination_key_makes_a_reviewed_task_unreviewed(self):
        rel, module, name, dest = sorted(cni.REVIEWED_K3S_WRITERS)[0]
        base = f"- name: {name}\n  ansible.builtin.{module}:\n    path: \"{dest}\"\n    state: directory\n"
        self.put(rel, base)
        self.assertEqual(self.findings(), [])
        self.put(rel, base + "    dest: /tmp/other\n")
        self.assertTrue(self.findings())
        self.put(rel, base + "    dst: /etc/rancher/k3s/zz\n")
        self.assertTrue(self.findings())

    def test_two_destinations_that_concatenate_to_a_reviewed_one_are_not_reviewed(self):
        rel, module, name, dest = ("ansible/roles/k3s-server/tasks/main.yml", "template", "Write the API audit policy",
                                   "{{ k3s_config_dir }}/audit-policy.yaml")
        self.assertIn((rel, module, name, dest), cni.REVIEWED_K3S_WRITERS)
        self.put(rel, f"- name: {name}\n  ansible.builtin.{module}:\n    dest: \"{{{{ k3s_config_dir }}}}/\"\n"
                      f"    path: \"audit-policy.yaml\"\n")
        failures = self.findings()
        self.assertEqual(len(failures), 1, failures)
        self.put(rel, f"- name: {name}\n  ansible.builtin.{module}:\n    dest: \"{dest}\"\n")
        self.assertEqual(self.findings(), [])

    def test_looped_dict_values_are_read(self):
        self.put(self.REL, "- name: x\n  ansible.builtin.file:\n    path: \"{{ item.value }}\"\n"
                           "  with_dict:\n    a: /etc/rancher/k3s/config.yaml.d\n")
        self.assertTrue(self.findings())
        self.put(self.REL, "- name: x\n  ansible.builtin.file:\n    path: \"{{ item.value }}\"\n"
                           "  loop:\n    - key:\n        - /etc/rancher/k3s/config.yaml.d\n")
        self.assertTrue(self.findings())

    def test_free_form_arguments_are_read(self):
        self.put(self.REL, "- name: x\n  ansible.builtin.copy: src=a dest=/etc/rancher/k3s/config.yaml\n")
        self.assertTrue(self.findings())

    def test_looped_values_are_read(self):
        for loop in ("loop", "with_items", "with_flattened"):
            with self.subTest(loop):
                self.put(self.REL, f"- name: x\n  ansible.builtin.file:\n    path: \"{{{{ item }}}}\"\n"
                                   f"  {loop}:\n    - /etc/rancher/k3s/config.yaml.d\n")
                self.assertTrue(self.findings(), loop)
        self.put(self.REL, "- name: x\n  ansible.builtin.file:\n    path: \"{{ item }}\"\n  loop:\n    - /tmp/ok\n")
        self.assertEqual(self.findings(), [])

    def test_tasks_inside_blocks_rescues_and_roles_are_found(self):
        task = {"name": "x", "ansible.builtin.lineinfile": {"path": "{{ k3s_config_file }}", "line": "y"}}
        for wrapper in ("block", "rescue", "always"):
            with self.subTest(wrapper):
                self.put(self.REL, cni.yaml.safe_dump([{wrapper: [task]}]))
                self.assertTrue(self.findings(), wrapper)
        self.put(self.REL, cni.yaml.safe_dump([{"hosts": "all", "tasks": [{"block": [task]}]}]))
        self.assertTrue(self.findings())
        self.put(self.REL, cni.yaml.safe_dump([{"block": [{"block": [{"rescue": [task]}]}]}]))
        self.assertTrue(self.findings())

    def test_whitespace_inside_a_jinja_pattern_does_not_hide_a_path(self):
        for dest in ("/etc/systemd/system/{{k3s_service_name}}.service.d/a.conf",
                     "/etc/systemd/system/{{   k3s_service_name   }}.service.d/a.conf"):
            with self.subTest(dest):
                self.put(self.REL, self.task(dest=dest))
                self.assertTrue(self.findings(), dest)

    def test_unrelated_paths_are_not_flagged(self):
        for dest in ("/etc/systemd/system/nftables.service.d/10.conf", "/etc/rancher/other/x", "/tmp/k3s", "/etc/hosts"):
            with self.subTest(dest):
                self.put(self.REL, self.task(dest=dest))
                self.assertEqual(self.findings(), [], dest)

    def test_non_yaml_and_unparsable_files_are_skipped_not_crashed(self):
        self.put("ansible/roles/x/templates/t.j2", self.task())
        self.put("ansible/roles/x/files/script.sh", self.task())
        self.put("ansible/roles/x/tasks/bad.yml", "a: [unclosed\n")
        self.put("ansible/roles/x/tasks/scalar.yml", "just text\n")
        self.put("ansible/roles/x/tasks/empty.yml", "")
        self.assertEqual(self.findings(), [])

    def test_yaml_extension_and_later_documents_are_read(self):
        self.put("ansible/roles/x/tasks/a.yaml", self.task())
        self.assertTrue(self.findings())
        self.put("ansible/roles/x/tasks/a.yaml", "a: 1\n---\n" + self.task())
        self.assertTrue(self.findings())

    def test_a_task_without_a_name_or_dest_still_reports(self):
        self.put(self.REL, "- ansible.builtin.copy:\n    content: x\n    dest: /etc/rancher/k3s/a\n")
        failures = self.findings()
        self.assertEqual(len(failures), 1, failures)
        self.assertIn("rule 15a", failures[0])
        self.assertIn(self.REL, failures[0])

    def test_run_static_includes_the_rule_and_exits_1(self):
        self.put(self.REL, self.task())
        self.assertTrue(any("rule 15a" in f for f in cni.run_static(self.root)))
        code, out, _ = run(["--repo", str(self.root), "static"])
        self.assertEqual(code, 1, out)
        self.assertIn("rule 15a", out)

    def test_missing_ansible_directory_is_an_input_error(self):
        shutil.rmtree(self.root / "ansible")
        with self.assertRaises(cni.InputError):
            cni.check_k3s_writers(self.root)

    def test_unreadable_file_is_an_input_error(self):
        self.put(self.REL, "a: 1\n")
        with mock.patch.object(pathlib.Path, "read_bytes", side_effect=PermissionError("denied")):
            with self.assertRaises(cni.InputError):
                cni.check_k3s_writers(self.root)

    def test_missing_pyyaml_is_an_input_error(self):
        with mock.patch.object(cni, "yaml", None):
            with self.assertRaises(cni.InputError):
                cni.check_k3s_writers(self.root)

    # --- T4-8: the colon form of a jinja2 setting
    def test_t4_8_colon_form_of_a_jinja2_setting_fails(self):
        for content in ("jinja2_native: true\n", "  jinja2_extensions: a\n", "JINJA2_NATIVE:True\n", "[defaults]\njinja2_native = True\n"):
            with self.subTest(content):
                self.assertTrue(cni.JINJA_HEADER.search(content), content)
        for content in ("jinja2_value\n", "x: jinja2_native\n", "# note jinja2_native: x\n", "my_jinja2_native: 1\n"):
            with self.subTest(content):
                self.assertFalse(cni.JINJA_HEADER.search(content), content)

    # --- T4-6: an unreviewed expression inside a block, and a leading quote
    def test_t4_6_an_unreviewed_expression_inside_an_if_block_fails(self):
        text = SERVER.replace("{% if k3s_audit_enabled %}", "{% if k3s_audit_enabled %}\n  # x: {{ 'a' ~ 'b' }}", 1)
        failures = cni.check_template("server", text)
        self.assertTrue(any("reviewed expression list" in f for f in failures), failures)
        text = AGENT.replace("{% for label in k3s_agent_node_labels %}", "{% for label in k3s_agent_node_labels %}{{ label | upper }}", 1)
        self.assertTrue(any("reviewed expression list" in f for f in cni.check_template("agent", text)))

    def test_t4_6_a_leading_quote_in_a_variable_value_fails(self):
        for value in ("'x", '"x', "'", '"'):
            with self.subTest(value):
                self.assertTrue(cni.value_failures("f.yml", "k3s_cluster_cidr", value), value)

    # --- T3-8: output must survive a narrow console
    def test_t3_8_output_is_ascii_safe(self):
        self.assertEqual(cni.safe_text("a"), "a")
        self.assertEqual(cni.safe_text("１０"), "\\uff11\\uff10")
        self.assertEqual(cni.safe_text("café"), "caf\\xe9")
        self.assertEqual(cni.safe_text("line1\nline2"), "line1\nline2")

    def test_t3_8_a_finding_with_a_non_ascii_name_does_not_crash_a_cp1252_console(self):
        self.put(self.REL, self.task(name="tâche １０"))
        raw = io.BytesIO()
        console = io.TextIOWrapper(raw, encoding="cp1252", errors="strict", newline="\n")
        err = io.StringIO()
        with mock.patch("sys.stdout", console), redirect_stderr(err):
            code = cni.main(["--repo", str(self.root), "static"])
        console.flush()
        self.assertEqual(code, 1, err.getvalue())
        self.assertIn(b"rule 15a", raw.getvalue())


class HelperTests(unittest.TestCase):
    def test_show_redacts_outside_the_register_network(self):
        net = cni.ipaddress.IPv4Network(NET)
        self.assertEqual(cni.show("192.0.2.10", net), "192.0.2.10")
        for value in (PUBLIC, "not-an-address", "::1", None, "192.0.3.1"):
            with self.subTest(value):
                self.assertEqual(cni.show(value, net), cni.OUTSIDE)
        self.assertEqual(cni.show("192.0.2.10", None), cni.OUTSIDE)

    def test_register_network(self):
        self.assertEqual(str(cni.register_network({"private_network_cidr": NET})), NET)
        for bad in ({}, {"private_network_cidr": "x"}, None, {"private_network_cidr": None}):
            with self.subTest(bad):
                with self.assertRaises(cni.InputError):
                    cni.register_network(bad)


class ReadOnlyTests(unittest.TestCase):
    def test_script_makes_no_calls_and_writes_nothing(self):
        source = (REPO / "scripts" / "check-node-identity.py").read_text(encoding="utf-8")
        for forbidden in ("subprocess", "os.system", "urllib", "socket", "write_text", "write_bytes",
                          "\"w\"", "'w'", "\"a\"", "'a'", "unlink", "rmtree"):
            self.assertNotIn(forbidden, source, forbidden)


def render_real(role: str, host: str) -> str:
    """The real template of `role` rendered for `host` with the real register, role defaults and inventory,
    resolving templated variable values; environment lookups are empty. D7 does this with ansible-core;
    this is the unit-test stand-in (jinja2 only)."""
    import jinja2
    ctx: dict = {}
    for rel in ("ansible/roles/k3s-server/defaults/main.yml", "ansible/roles/k3s-agent/defaults/main.yml",
                "ansible/inventory/production/group_vars/all.yml"):
        ctx.update(yaml_load(REPO / rel))
    inventory = yaml_load(REPO / cni.HOSTS_FILE)
    children = inventory["all"]["children"]
    hostvars = {}
    for group in ("k3s_servers", "k3s_agents"):
        for name, values in children[group]["hosts"].items():
            hostvars[name] = dict(values)
    servers = sorted(children["k3s_servers"]["hosts"])
    ctx.update(hostvars[host])
    ctx.update(inventory_hostname=host, groups={"k3s_servers": servers, "k3s_agents": sorted(children["k3s_agents"]["hosts"])},
               hostvars=hostvars, is_first_server=(host == servers[0]), lookup=lambda *_: "")
    env = jinja2.Environment(undefined=jinja2.StrictUndefined)

    def resolve(node):
        if isinstance(node, str) and "{{" in node:
            return env.from_string(node).render(**ctx)
        if isinstance(node, list):
            return [resolve(item) for item in node]
        return node

    for _ in range(6):
        for key in list(ctx):
            if key not in ("groups", "hostvars", "lookup", "inventory_hostname", "is_first_server"):
                ctx[key] = resolve(ctx[key])
    template = REPO / ("ansible/roles/k3s-server/templates/config.yaml.j2" if role == "server"
                       else "ansible/roles/k3s-agent/templates/config.yaml.j2")
    return env.from_string(template.read_text(encoding="utf-8")).render(**ctx)


def yaml_load(path):
    return cni.yaml.safe_load(pathlib.Path(path).read_text(encoding="utf-8"))


D6_NET = "192.0.2.0/24"


def d6_repo(root: pathlib.Path) -> None:
    """A fixture repository for D6: its own register (network, api_port, VIP) and inventory."""
    fixture_repo(root)
    gv = root / cni.GROUP_VARS_FILE
    gv.write_text(gv.read_text(encoding="utf-8") + 'api_port: 6443\nkubevip_vip: "192.0.2.250"\n', encoding="utf-8")


def golden_server(first: bool = True, name: str = "s1", ip: str = "192.0.2.10") -> dict:
    config = {
        "cluster-init": first,
        "node-name": name,
        "node-ip": ip,
        "advertise-address": ip,
        "write-kubeconfig-mode": "0600",
        "flannel-backend": "none",
        "disable-network-policy": True,
        "disable-kube-proxy": True,
        "cluster-cidr": "10.44.0.0/16",
        "service-cidr": "10.45.0.0/16",
        "disable-cloud-controller": True,
        "disable": ["traefik", "servicelb", "local-storage", "metrics-server", "coredns"],
        "tls-san": ["192.0.2.250", "127.0.0.1", "localhost", ip],
        "secrets-encryption": True,
        "etcd-snapshot-schedule-cron": "0 * * * *",
        "etcd-snapshot-retention": 48,
        "etcd-expose-metrics": True,
        "kubelet-arg": ["system-reserved=cpu=500m,memory=512Mi", "kube-reserved=cpu=500m,memory=512Mi",
                        "eviction-hard=memory.available<200Mi", "resolv-conf=/etc/rancher/k3s/resolv.conf"],
        "kube-apiserver-arg": ["enable-admission-plugins=NodeRestriction,PodSecurity",
                               "audit-policy-file=/etc/rancher/k3s/audit-policy.yaml"],
        "node-taint": ["node-role.kubernetes.io/control-plane=true:PreferNoSchedule"],
    }
    if not first:
        config["server"] = "https://192.0.2.10:6443"
    return config


def golden_agent(name: str = "a1", ip: str = "192.0.2.100") -> dict:
    return {
        "server": "https://192.0.2.250:6443",
        "node-name": name,
        "node-ip": ip,
        "node-label": ["veridex.io/role=worker", "veridex.io/cni=cilium"],
        "kubelet-arg": ["system-reserved=cpu=250m,memory=256Mi", "resolv-conf=/etc/rancher/k3s/resolv.conf"],
    }


def dump(config: dict) -> str:
    return cni.yaml.safe_dump(config, sort_keys=False)


class RenderedRealTests(unittest.TestCase):
    """The real templates, rendered for the five real hosts, pass every rendered rule."""

    HOSTS = {"veridex-server-1": "server", "veridex-server-2": "server", "veridex-server-3": "server",
             "veridex-agent-1": "agent", "veridex-agent-2": "agent"}

    def hosts(self):
        inventory = yaml_load(REPO / cni.HOSTS_FILE)
        out = {}
        for group, role in (("k3s_servers", "server"), ("k3s_agents", "agent")):
            for name, values in inventory["all"]["children"][group]["hosts"].items():
                out[name] = (role, values["private_ip"])
        return out

    def test_all_five_real_hosts_pass(self):
        hosts = self.hosts()
        self.assertEqual(len(hosts), 5)
        for name, (role, ip) in hosts.items():
            with self.subTest(name):
                text = render_real(role, name)
                with tempfile.TemporaryDirectory() as tmp:
                    path = pathlib.Path(tmp) / "c.yaml"
                    path.write_text(text, encoding="utf-8")
                    code, out, err = run(["rendered", "--role", role, "--node-name", name, "--node-ip", ip,
                                          "--file", str(path)])
                self.assertEqual(code, 0, out + err)
                self.assertIn("node identity rendered: PASS", out)

    def test_a_real_config_fails_for_another_node(self):
        hosts = self.hosts()
        (role, ip), (other_role, other_ip) = hosts["veridex-server-2"], hosts["veridex-server-3"]
        text = render_real("server", "veridex-server-2")
        with tempfile.TemporaryDirectory() as tmp:
            path = pathlib.Path(tmp) / "c.yaml"
            path.write_text(text, encoding="utf-8")
            code, out, _ = run(["rendered", "--role", "server", "--node-name", "veridex-server-3",
                                "--node-ip", other_ip, "--file", str(path)])
        self.assertEqual(code, 1, out)
        self.assertIn("R3", out)

    def test_the_first_server_has_cluster_init_and_no_join_url(self):
        text = render_real("server", "veridex-server-1")
        config = cni.yaml.safe_load(text)
        self.assertIs(config["cluster-init"], True)
        self.assertNotIn("server", config)
        other = cni.yaml.safe_load(render_real("server", "veridex-server-2"))
        self.assertIs(other["cluster-init"], False)
        first_ip = yaml_load(REPO / cni.HOSTS_FILE)["all"]["children"]["k3s_servers"]["hosts"]["veridex-server-1"]["private_ip"]
        self.assertEqual(other["server"], f"https://{first_ip}:6443")

    def test_reviewed_argument_names_never_include_an_identity_argument(self):
        identity = {cni.norm_name(n) for n in cni.FORBIDDEN_NAMES} | {cni.norm_name(n) for n in cni.IDENTITY_OVERRIDES}
        for key, names in cni.ARG_NAMES.items():
            self.assertFalse({cni.norm_name(n) for n in names} & identity, key)
        for role, keys in cni.TOP_LEVEL_KEYS.items():
            self.assertFalse({cni.norm_name(k) for k in keys} & {cni.norm_name(n) for n in cni.FORBIDDEN_NAMES}, role)


class RenderedRuleTests(unittest.TestCase):
    """Rules R1 to R7, R9 and R10 and the input contract of `rendered` mode."""

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        d6_repo(self.root)
        self.addCleanup(self.tmp.cleanup)

    def check(self, text, role="server", name=None, ip=None, extra=()):
        name = name or ("s1" if role == "server" else "a1")
        ip = ip or ("192.0.2.10" if role == "server" else "192.0.2.100")
        path = self.root / "c.yaml"
        path.write_text(text if isinstance(text, str) else dump(text), encoding="utf-8")
        return run(["--repo", str(self.root), "rendered", "--role", role, "--node-name", name, "--node-ip", ip,
                    "--file", str(path), *extra])

    def failing(self, config, needle, **kw):
        code, out, err = self.check(config, **kw)
        self.assertEqual(code, 1, (out, err))
        self.assertTrue(any(needle in line for line in out.splitlines() if line.startswith("FAIL")), out)
        return out

    def mutated(self, base, **changes):
        config = dict(base)
        for key, value in changes.items():
            key = key.replace("__", "-")
            if value is cni:  # sentinel: delete
                config.pop(key, None)
            else:
                config[key] = value
        return config

    # --- the baselines
    def test_golden_configs_pass(self):
        for text, role, name, ip in ((golden_server(True), "server", "s1", "192.0.2.10"),
                                     (golden_server(False, "s2", "192.0.2.11"), "server", "s2", "192.0.2.11"),
                                     (golden_agent(), "agent", "a1", "192.0.2.100")):
            code, out, err = self.check(text, role, name, ip)
            self.assertEqual(code, 0, (name, out, err))

    def test_stdin_is_the_default_input(self):
        raw = io.BytesIO(dump(golden_agent()).encode("utf-8"))
        with mock.patch("sys.stdin", io.TextIOWrapper(raw)):
            code, out, err = run(["--repo", str(self.root), "rendered", "--role", "agent", "--node-name", "a1",
                                  "--node-ip", "192.0.2.100"])
        self.assertEqual(code, 0, (out, err))
        raw = io.BytesIO(dump(golden_agent()).encode("utf-8"))
        with mock.patch("sys.stdin", io.TextIOWrapper(raw)):
            code, out, err = run(["--repo", str(self.root), "rendered", "--role", "agent", "--node-name", "a1",
                                  "--node-ip", "192.0.2.100", "--file", "-"])
        self.assertEqual(code, 0, (out, err))

    # --- input contract: exit 2, never a pass
    def test_malformed_input_exits_2(self):
        big = "a: " + "x" * (cni.MAX_INPUT_BYTES + 10)
        for label, text in (("empty", ""), ("unclosed", "a: [unclosed\n"), ("list", "- a\n- b\n"), ("scalar", "just text\n"),
                            ("two documents", dump(golden_agent()) + "---\n" + dump(golden_agent())),
                            ("duplicate key", "node-name: a\nnode-name: b\n"), ("too big", big),
                            ("nul", "a: 1\x00\n"), ("null document", "null\n"), ("tab indent", "a:\n\t- b\n")):
            with self.subTest(label):
                code, out, err = self.check(text, "agent")
                self.assertEqual(code, 2, (label, out, err))
                self.assertIn("INPUT ERROR", err)
                self.assertNotIn("PASS", out)

    def test_bad_bytes_exit_2(self):
        for label, data in (("invalid utf-8", b"a: \xff\xfe\xfa\n"), ("bom only garbage", b"\xef\xbb\xbf\xff")):
            with self.subTest(label):
                path = self.root / "c.yaml"
                path.write_bytes(data)
                code, _, err = run(["--repo", str(self.root), "rendered", "--role", "agent", "--node-name", "a1",
                                    "--node-ip", "192.0.2.100", "--file", str(path)])
                self.assertEqual(code, 2, err)

    def test_utf16_and_utf8_bom_inputs_are_accepted(self):
        text = dump(golden_agent())
        for label, data in (("utf-8 bom", b"\xef\xbb\xbf" + text.encode("utf-8")), ("utf-16", text.encode("utf-16"))):
            with self.subTest(label):
                path = self.root / "c.yaml"
                path.write_bytes(data)
                code, out, err = run(["--repo", str(self.root), "rendered", "--role", "agent", "--node-name", "a1",
                                      "--node-ip", "192.0.2.100", "--file", str(path)])
                self.assertEqual(code, 0, (out, err))

    def test_unreadable_and_missing_inputs_exit_2(self):
        code, _, err = run(["--repo", str(self.root), "rendered", "--role", "agent", "--node-name", "a1",
                            "--node-ip", "192.0.2.100", "--file", str(self.root / "missing.yaml")])
        self.assertEqual(code, 2, err)
        (self.root / cni.GROUP_VARS_FILE).unlink()
        code, _, err = self.check(golden_agent(), "agent")
        self.assertEqual(code, 2, err)

    def test_register_problems_exit_2(self):
        gv = self.root / cni.GROUP_VARS_FILE
        base = gv.read_text(encoding="utf-8")
        for label, text in (("no api_port", base.replace("api_port: 6443\n", "")),
                            ("bool api_port", base.replace("api_port: 6443", "api_port: true")),
                            ("string api_port", base.replace("api_port: 6443", 'api_port: "6443"')),
                            ("port zero", base.replace("api_port: 6443", "api_port: 0")),
                            ("port too big", base.replace("api_port: 6443", "api_port: 70000")),
                            ("no vip", base.replace('kubevip_vip: "192.0.2.250"\n', "")),
                            ("vip outside", base.replace("192.0.2.250", "198.51.100.1")),
                            ("vip not an address", base.replace("192.0.2.250", "not-an-ip")),
                            ("no network", base.replace(f'private_network_cidr: "{NET}"\n', ""))):
            with self.subTest(label):
                gv.write_text(text, encoding="utf-8")
                code, _, err = self.check(golden_agent(), "agent")
                self.assertEqual(code, 2, (label, err))
        gv.write_text(base, encoding="utf-8")

    def test_inventory_problems_exit_2(self):
        hosts = self.root / cni.HOSTS_FILE
        hosts.write_text("all: {}\n", encoding="utf-8")
        code, _, err = self.check(golden_agent(), "agent")
        self.assertEqual(code, 2, err)

    def test_first_server_outside_the_network_exits_2(self):
        hosts = self.root / cni.HOSTS_FILE
        hosts.write_text(hosts.read_text(encoding="utf-8").replace("192.0.2.10", "198.51.100.10"), encoding="utf-8")
        code, _, err = self.check(golden_agent(), "agent")
        self.assertEqual(code, 2, err)

    def test_expected_values_are_validated(self):
        for name, ip in (("S1", "192.0.2.10"), ("a b", "192.0.2.10"), ("s1\n", "192.0.2.10"),
                         ("s1", "198.51.100.10"), ("s1", "not-an-ip"), ("s1", "192.0.2.256")):
            with self.subTest((name, ip)):
                code, _, err = self.check(golden_server(), "server", name, ip)
                self.assertEqual(code, 2, (name, ip, err))
        (self.root / "c.yaml").write_text(dump(golden_server()), encoding="utf-8")
        for name, ip in (("", "192.0.2.10"), ("s1", ""), ("-s1", "192.0.2.10")):
            with self.subTest((name, ip)):
                code, _, err = run(["--repo", str(self.root), "rendered", "--role", "server", f"--node-name={name}",
                                    f"--node-ip={ip}", "--file", str(self.root / "c.yaml")])
                self.assertEqual(code, 2, err)

    def test_unknown_role_is_a_usage_error(self):
        with self.assertRaises(SystemExit):
            with redirect_stderr(io.StringIO()):
                cni.main(["rendered", "--role", "worker", "--node-name", "a", "--node-ip", "192.0.2.1"])

    # --- R1
    def test_r1_anchor_alias_and_tag_fail(self):
        for label, text in (("anchor", "node-name: &a a1\nnode-ip: 192.0.2.100\n"),
                            ("alias", "x: &a v\nnode-name: *a\n"),
                            ("explicit tag", "node-name: !!str a1\n"),
                            ("tagged list", "node-label: !!seq [veridex.io/a=b]\n"),
                            ("tagged mapping", "x: !!map {a: b}\n")):
            with self.subTest(label):
                code, out, _ = self.check(text, "agent")
                self.assertEqual(code, 1, (label, out))
                self.assertIn("R1", out)

    def test_r1_unknown_tag_and_merge_key_are_input_errors_never_a_pass(self):
        for text in ("node-name: !custom a1\n", "base: &b {a: 1}\nm:\n  <<: *b\n"):
            code, out, err = self.check(text, "agent")
            self.assertEqual(code, 2, (text, out, err))
            self.assertNotIn("PASS", out)

    def test_r1_non_string_key_fails(self):
        config = golden_agent()
        config[1] = "x"
        self.failing(config, "R1", role="agent")

    # --- R2
    def test_r2_unreviewed_and_appending_keys_fail(self):
        for key in ("node-label+", "kubelet-arg+", "node-external-ip", "extra-key", "debug", "token"):
            with self.subTest(key):
                config = golden_agent()
                config[key] = ["a=b"] if key.endswith("arg+") or key.endswith("label+") else "x"
                self.failing(config, "R2", role="agent")
        self.failing(self.mutated(golden_server(), **{"etcd-s3+": True}), "ends with `+`")

    def test_r2_a_server_key_on_an_agent_and_the_reverse_fail(self):
        config = golden_agent()
        config["advertise-address"] = "192.0.2.100"
        self.failing(config, "R2", role="agent")
        config = golden_server()
        config["node-label"] = ["veridex.io/a=b"]
        self.failing(config, "R2")

    def test_r2_every_required_key_is_required(self):
        for key in sorted(set(cni.REQUIRED_KEYS["server"]) | {"cluster-init"}):
            with self.subTest("server " + key):
                config = golden_server()
                del config[key]
                self.failing(config, "R2")
        for key in sorted(set(cni.REQUIRED_KEYS["agent"]) | {"server"}):
            with self.subTest("agent " + key):
                config = golden_agent()
                del config[key]
                self.failing(config, "R2", role="agent")

    # --- R3
    def test_r3_identity_values(self):
        for key in ("node-name", "node-ip", "advertise-address"):
            for bad in ("other", "192.0.2.99", "", None, 7, ["s1"]):
                with self.subTest((key, bad)):
                    config = golden_server()
                    config[key] = bad
                    self.failing(config, "R3")
        for key in ("node-name", "node-ip"):
            config = golden_agent()
            config[key] = "other"
            self.failing(config, "R3", role="agent")

    def test_r3_disable_cloud_controller_must_be_the_boolean_true(self):
        for bad in (False, "true", 1, None, "yes", [True]):
            with self.subTest(repr(bad)):
                self.failing(self.mutated(golden_server(), disable__cloud__controller=bad), "R3")

    def test_r3_a_public_address_is_never_printed(self):
        config = golden_server()
        config["node-ip"] = "203.0.113.9"
        out = self.failing(config, "R3")
        self.assertNotIn("203.0.113.9", out)

    # --- R4
    def test_r4_every_forbidden_name_in_every_spelling(self):
        for name in cni.FORBIDDEN_NAMES:
            for spelled in (name, "--" + name, name.upper(), name.replace("-", "_"), "--" + name.replace("-", "_"),
                            " " + name + " "):
                with self.subTest((name, spelled)):
                    config = golden_agent()
                    config[spelled] = "x"
                    code, out, _ = self.check(config, "agent")
                    self.assertEqual(code, 1, out)
                    self.assertIn("R4", out)

    def test_r4_inside_argument_lists_and_nested_mappings(self):
        for name in cni.FORBIDDEN_NAMES:
            with self.subTest("arg " + name):
                config = golden_agent()
                config["kubelet-arg"] = config["kubelet-arg"] + [f"{name}=x"]
                code, out, _ = self.check(config, "agent")
                self.assertEqual(code, 1)
                self.assertIn("R4", out)
            with self.subTest("nested " + name):
                config = golden_agent()
                config["node-label"] = [{name: "x"}]
                code, out, _ = self.check(config, "agent")
                self.assertEqual(code, 1)
                self.assertIn("R4", out)

    # --- R5
    def test_r5_argument_lists(self):
        for label, value in (("not a list", "a=b"), ("mapping", {"a": "b"}), ("no equals", ["system-reserved"]),
                             ("unreviewed", ["node-ip=192.0.2.100"]), ("identity", ["hostname-override=x"]),
                             ("int entry", [1]), ("none entry", [None]), ("nested list", [["system-reserved=a"]]),
                             ("empty name", ["=x"]), ("wrong list", ["audit-log-path=x"]),
                             ("case", ["System-Reserved=a"])):
            with self.subTest(label):
                config = golden_agent()
                config["kubelet-arg"] = value
                self.failing(config, "R5", role="agent")

    def test_r5_an_identity_argument_in_the_api_server_list_fails(self):
        config = golden_server()
        config["kube-apiserver-arg"] = config["kube-apiserver-arg"] + ["advertise-address=203.0.113.9"]
        self.failing(config, "R5")

    def test_r5_an_unknown_arg_list_fails_both_rules(self):
        config = golden_agent()
        config["kube-controller-manager-arg"] = ["x=y"]
        code, out, _ = self.check(config, "agent")
        self.assertEqual(code, 1)
        self.assertIn("R2", out)
        self.assertIn("R5", out)

    def test_r5_the_message_never_prints_the_entry(self):
        config = golden_agent()
        config["kubelet-arg"] = ["node-ip=SECRETVALUE9"]
        out = self.failing(config, "R5", role="agent")
        self.assertNotIn("SECRETVALUE9", out)

    # --- R6
    def test_r6_multiline_strings(self):
        for label, change in (("value lf", {"cluster-cidr": "10.44.0.0/16\nnode-external-ip: 1.2.3.4"}),
                              ("value cr", {"cluster-cidr": "a\rb"}),
                              ("in a list", {"disable": ["a\nb"]}), ("nested", {"disable": [{"k": "a\nb"}]})):
            with self.subTest(label):
                config = golden_server()
                config.update(change)
                self.failing(config, "R6")
        config = golden_server()
        config["a\nb"] = "x"
        code, out, _ = self.check(config)
        self.assertEqual(code, 1)
        self.assertIn("R6", out)

    # --- R7
    def test_r7_cluster_init_and_server(self):
        self.failing(golden_server(first=False, name="s1", ip="192.0.2.10"), "R7")  # first server joining
        config = golden_server(first=True, name="s2", ip="192.0.2.11")
        self.failing(config, "R7", name="s2", ip="192.0.2.11")  # joining server claims cluster-init
        config = golden_server(first=True)
        config["server"] = "https://192.0.2.10:6443"
        self.failing(config, "R7")  # first server with a server key
        config = golden_server(first=False, name="s2", ip="192.0.2.11")
        del config["server"]
        self.failing(config, "R7", name="s2", ip="192.0.2.11")  # joining server without it

    def test_r7_the_url_must_be_exact(self):
        for bad in ("https://192.0.2.10:6444", "http://192.0.2.10:6443", "https://192.0.2.11:6443",
                    "https://192.0.2.10:6443/", "https://192.0.2.10", "https://user@192.0.2.10:6443",
                    "https://198.51.100.1:6443", "https://192.0.2.250:6443", "192.0.2.10:6443", "", None, 6443,
                    "https://192.0.2.10:6443?x=1", "HTTPS://192.0.2.10:6443"):
            with self.subTest(repr(bad)):
                config = golden_server(first=False, name="s2", ip="192.0.2.11")
                config["server"] = bad
                self.failing(config, "R7", name="s2", ip="192.0.2.11")
        for bad in ("https://192.0.2.10:6443", "https://192.0.2.250:6444", "https://192.0.2.250", "https://203.0.113.9:6443", None):
            with self.subTest("agent " + repr(bad)):
                config = golden_agent()
                config["server"] = bad
                self.failing(config, "R7", role="agent")

    # --- R9
    def test_r9_taints_and_labels(self):
        for label, value in (("other taint", ["node-role.kubernetes.io/control-plane=true:NoSchedule"]),
                             ("uninitialized", ["node.cloudprovider.kubernetes.io/uninitialized=true:NoSchedule"]),
                             ("two taints", ["node-role.kubernetes.io/control-plane=true:PreferNoSchedule", "a=b:NoExecute"]),
                             ("not a list", "node-role.kubernetes.io/control-plane=true:PreferNoSchedule"),
                             ("none", None), ("int", [3]), ("empty", [""])):
            with self.subTest(label):
                config = golden_server()
                config["node-taint"] = value
                self.failing(config, "R9")
        for label, value in (("other prefix", ["example.com/a=b"]), ("no prefix", ["role=worker"]), ("not a list", "veridex.io/a=b"),
                             ("int", [1]), ("lookalike", ["veridex.io.evil/a=b"]), ("capital", ["Veridex.io/a=b"])):
            with self.subTest("label " + label):
                config = golden_agent()
                config["node-label"] = value
                self.failing(config, "R9", role="agent")

    def test_r9_the_uninitialized_taint_in_any_value_fails(self):
        config = golden_server()
        config["tls-san"] = config["tls-san"] + ["node.cloudprovider.kubernetes.io/uninitialized"]
        self.failing(config, "R9")

    # --- R10
    def test_r10_the_s3_keys_are_all_or_none(self):
        full = {"etcd-s3": True, "etcd-s3-endpoint": "s3.example.org", "etcd-s3-bucket": "b", "etcd-s3-folder": "f",
                "etcd-s3-access-key": "AK", "etcd-s3-secret-key": "SK"}
        config = golden_server()
        config.update(full)
        # the keys are reviewed top-level keys, so a complete set passes
        code, out, err = self.check(config)
        self.assertEqual(code, 0, (out, err))
        for key in full:
            with self.subTest("missing " + key):
                partial = dict(config)
                del partial[key]
                self.failing(partial, "R10")
        for key in list(full)[1:]:
            with self.subTest("empty " + key):
                bad = dict(config)
                bad[key] = " "
                self.failing(bad, "R10")
        for bad in (False, "true", 1):
            with self.subTest("etcd-s3 " + repr(bad)):
                changed = dict(config)
                changed["etcd-s3"] = bad
                self.failing(changed, "R10")

    def test_r10_secret_values_are_never_printed(self):
        config = golden_server()
        config.update({"etcd-s3": True, "etcd-s3-endpoint": "s3.example.org", "etcd-s3-bucket": "b", "etcd-s3-folder": "f",
                       "etcd-s3-access-key": "ACCESSSENTINEL", "etcd-s3-secret-key": "SECRETSENTINEL",
                       "node-name": "wrong"})
        code, out, err = self.check(config)
        self.assertEqual(code, 1)
        self.assertNotIn("SENTINEL", out + err)

    def test_every_finding_is_ascii(self):
        config = golden_agent()
        config["\u00e9\uff11"] = "x"
        code, out, _ = self.check(config, "agent")
        self.assertEqual(code, 1)
        out.encode("ascii")

    def test_pass_prints_one_summary_line(self):
        code, out, _ = self.check(golden_agent(), "agent")
        self.assertEqual(out.strip().splitlines(), ["node identity rendered: PASS"])

    def test_findings_are_deduplicated_and_counted(self):
        config = golden_agent()
        config["node-name"] = "x"
        config["node-ip"] = "y"
        code, out, _ = self.check(config, "agent")
        lines = out.strip().splitlines()
        self.assertEqual(lines[-1], f"node identity rendered: FAIL ({len(lines) - 1} finding(s))")
        self.assertEqual(len(lines) - 1, len(set(lines[:-1])))


class HostFixture:
    """The files of one node, as the caller (D9) would pass them."""

    def __init__(self, root: pathlib.Path, role: str = "server") -> None:
        self.root = root
        self.role = role
        self.unit = "k3s" if role == "server" else "k3s-agent"
        self.name, self.ip = ("s1", "192.0.2.10") if role == "server" else ("a1", "192.0.2.100")
        self.config = dump(golden_server() if role == "server" else golden_agent())
        self.config_dir_absent = True
        self.unit_text = (f"[Unit]\nDescription=Lightweight Kubernetes\n[Service]\nType=notify\n"
                          f"EnvironmentFile=-/etc/systemd/system/{self.unit}.service.env\n"
                          f"ExecStart=/usr/local/bin/k3s \\\n    {role} \\\n")
        self.override = "# MANAGED BY ANSIBLE\n[Service]\nOOMScoreAdjust=-999\nLimitNOFILE=1048576\nRestart=always\nRestartSec=10\n"
        self.env = {f"/etc/systemd/system/{self.unit}.service.env":
                    (f"{TOK}=SECRETTOKEN1\n" + ("K3S_URL=https://192.0.2.250:6443\n" if role == "agent" else ""))}
        self.listing = "override.conf\n"
        self.show_lines = {
            "NeedDaemonReload": ["no"], "FragmentPath": [f"/etc/systemd/system/{self.unit}.service"],
            "DropInPaths": [f"/etc/systemd/system/{self.unit}.service.d/override.conf"],
            "ExecStart": [self.exec_entry(f"/usr/local/bin/k3s {role}", False)],
            "ExecStartPre": [self.exec_entry("/sbin/modprobe br_netfilter", True), self.exec_entry("/sbin/modprobe overlay", True)],
            "Environment": [""],
            "EnvironmentFiles": [f"/etc/systemd/system/{self.unit}.service.env (ignore_errors=yes)"],
            "DefaultEnvironment": [""],
        }

    @staticmethod
    def exec_entry(argv: str, ignore: bool) -> str:
        path = argv.split()[0]
        return (f"{{ path={path} ; argv[]={argv} ; ignore_errors={'yes' if ignore else 'no'} ; "
                f"start_time=[n/a] ; stop_time=[n/a] ; pid=0 ; code=(null) ; status=0/0 }}")

    def show(self) -> str:
        return "\n".join(f"{key}={value}" for key, values in self.show_lines.items() for value in values) + "\n"

    def args(self, extra=()):
        def put(name, text):
            path = self.root / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(text, encoding="utf-8")
            return str(path)

        argv = ["--repo", str(self.root), "host", "--role", self.role, "--node-name", self.name, "--node-ip", self.ip,
                "--config", put("config.yaml", self.config), "--show", put("show.txt", self.show()),
                "--unit", put("unit.service", self.unit_text), "--dropin-dir-listing", put("listing.txt", self.listing)]
        if self.config_dir_absent:
            argv.append("--config-dir-absent")
        if self.override is not None:
            argv += ["--dropin", f"override.conf={put('override.conf', self.override)}"]
        for index, (name, text) in enumerate(self.env.items()):
            argv += ["--env-file", f"{name}={put(f'env{index}', text)}"]
        return argv + list(extra)


class HostRuleTests(unittest.TestCase):
    """Rule R8 and the input contract of `host` mode."""

    ROLES = ("server", "agent")

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        d6_repo(self.root)
        self.addCleanup(self.tmp.cleanup)

    def fixture(self, role="server"):
        return HostFixture(self.root, role)

    def run_host(self, fixture, extra=()):
        return run(fixture.args(extra))

    def failing(self, fixture, needle, extra=()):
        code, out, err = self.run_host(fixture, extra)
        self.assertEqual(code, 1, (out, err))
        self.assertTrue(any(needle in line for line in out.splitlines() if line.startswith("FAIL")), out)
        return out

    def test_a_clean_node_passes_for_both_roles(self):
        for role in self.ROLES:
            with self.subTest(role):
                code, out, err = self.run_host(self.fixture(role))
                self.assertEqual(code, 0, (out, err))
                self.assertIn("node identity host: PASS", out)

    def test_the_config_runs_through_the_rendered_rules(self):
        for role in self.ROLES:
            fx = self.fixture(role)
            fx.config = fx.config.replace("node-name:", "node-name: other\nx:", 1) if False else dump({**cni.yaml.safe_load(fx.config), "node-name": "other"})
            self.failing(fx, "R3")

    def test_config_dir_must_be_shown_absent(self):
        fx = self.fixture()
        fx.config_dir_absent = False
        self.failing(fx, "config.yaml.d")

    def test_the_unit_needs_no_reload(self):
        for value in ("yes", "", "maybe"):
            with self.subTest(value):
                fx = self.fixture()
                fx.show_lines["NeedDaemonReload"] = [value]
                self.failing(fx, "daemon-reload")

    def test_every_required_show_property_is_required(self):
        for key in ("NeedDaemonReload", "FragmentPath", "DropInPaths", "ExecStart", "Environment", "EnvironmentFiles",
                    "DefaultEnvironment"):
            with self.subTest(key):
                fx = self.fixture()
                del fx.show_lines[key]
                self.failing(fx, key)

    def test_a_repeated_single_property_fails(self):
        fx = self.fixture()
        fx.show_lines["FragmentPath"] = [f"/etc/systemd/system/k3s.service", "/etc/systemd/system/other.service"]
        self.failing(fx, "repeats")

    def test_the_fragment_path_is_the_installers(self):
        for role in self.ROLES:
            fx = self.fixture(role)
            fx.show_lines["FragmentPath"] = ["/usr/lib/systemd/system/k3s.service"]
            self.failing(fx, "unit file")

    def test_exec_start_is_exactly_k3s_and_the_role(self):
        for role in self.ROLES:
            other = "agent" if role == "server" else "server"
            for argv in (f"/usr/local/bin/k3s {other}", f"/usr/local/bin/k3s {role} --node-ip 1.2.3.4",
                         f"/usr/local/bin/k3s {role} --config /x", f"/opt/k3s {role}", f"/usr/local/bin/k3s",
                         f"/bin/sh -c k3s {role}", f"/usr/local/bin/k3s {role} -i 1.2.3.4"):
                with self.subTest((role, argv)):
                    fx = self.fixture(role)
                    fx.show_lines["ExecStart"] = [fx.exec_entry(argv, False)]
                    self.failing(fx, "ExecStart")
        fx = self.fixture()
        fx.show_lines["ExecStart"] = [fx.exec_entry("/usr/local/bin/k3s server", False)] * 2
        self.failing(fx, "ExecStart")
        fx = self.fixture()
        fx.show_lines["ExecStart"] = ["{ no argv here }"]
        self.failing(fx, "ExecStart")
        fx = self.fixture()
        fx.show_lines["ExecStart"] = [fx.exec_entry("/usr/local/bin/k3s server", True)]
        self.failing(fx, "ExecStart")

    def test_exec_start_pre_is_reviewed(self):
        fx = self.fixture()
        fx.show_lines["ExecStartPre"] = [fx.exec_entry("/bin/sh -c evil", False)]
        self.failing(fx, "ExecStartPre")
        fx = self.fixture()
        fx.show_lines["ExecStartPre"] = [fx.exec_entry("/sbin/modprobe br_netfilter", False)]  # lost the `-`
        self.failing(fx, "ExecStartPre")
        fx = self.fixture()
        del fx.show_lines["ExecStartPre"]
        code, out, _ = self.run_host(fx)
        self.assertEqual(code, 0, out)  # none is fine

    def test_only_the_reviewed_drop_in_is_loaded(self):
        for role in self.ROLES:
            unit = "k3s" if role == "server" else "k3s-agent"
            for paths in (f"/etc/systemd/system/{unit}.service.d/override.conf /etc/systemd/system/{unit}.service.d/zz.conf",
                          f"/run/systemd/system/{unit}.service.d/override.conf", "/etc/systemd/system/k3s.service.d/x.conf",
                          f"/etc/systemd/system/{unit}.service.d/evil.conf"):
                with self.subTest((role, paths)):
                    fx = self.fixture(role)
                    fx.show_lines["DropInPaths"] = [paths]
                    code, out, _ = self.run_host(fx)
                    if role == "agent" and paths == "/etc/systemd/system/k3s.service.d/x.conf":
                        self.assertEqual(code, 1)
                    else:
                        self.assertEqual(code, 1, (paths, out))
                    self.assertIn("drop-in", out)
        fx = self.fixture()
        fx.show_lines["DropInPaths"] = [""]
        code, _, _ = self.run_host(fx)
        self.assertEqual(code, 0)

    def test_a_reviewed_distro_drop_in_is_accepted_only_by_full_path(self):
        path = "/usr/lib/systemd/system/k3s.service.d/10-distro.conf"
        fx = self.fixture()
        fx.show_lines["DropInPaths"] = [f"/etc/systemd/system/k3s.service.d/override.conf {path}"]
        self.failing(fx, "drop-in")
        with mock.patch.object(cni, "REVIEWED_DISTRO_DROPINS", frozenset({path})):
            code, out, _ = self.run_host(fx)
            self.assertEqual(code, 0, out)
            fx.show_lines["DropInPaths"] = [f"/etc/systemd/system/k3s.service.d/override.conf /elsewhere/10-distro.conf"]
            self.assertEqual(self.run_host(fx)[0], 1)

    def test_environment_property_must_be_empty(self):
        for value in ("K3S_NODE_IP=1.2.3.4", "A=b", " "):
            with self.subTest(value):
                fx = self.fixture()
                fx.show_lines["Environment"] = [value]
                code, out, _ = self.run_host(fx)
                self.assertEqual(code, 1 if value.strip() else 0, out)

    def test_default_environment_has_no_k3s_name(self):
        fx = self.fixture()
        fx.show_lines["DefaultEnvironment"] = ["HTTP_PROXY=x K3S_NODE_IP=1.2.3.4"]
        self.failing(fx, "default environment")
        fx = self.fixture()
        fx.show_lines["DefaultEnvironment"] = ["HTTP_PROXY=http://proxy"]
        self.assertEqual(self.run_host(fx)[0], 0)

    # --- the drop-in directory on disk
    def test_only_the_reviewed_conf_file_may_be_on_disk(self):
        for listing, expect in (("override.conf\n", 0), ("override.conf\nzz.conf\n", 1), ("zz.conf\n", 1), ("", 1),
                                ("override.conf\noverride.conf.4242.2026-10-09@10:00:00~\n", 0), ("override.conf\nREADME\n", 0),
                                ("override.conf\nx.CONF\n", 0), ("override.conf\n  \n", 0)):
            with self.subTest(repr(listing)):
                fx = self.fixture()
                fx.listing = listing
                self.assertEqual(self.run_host(fx)[0], expect, listing)

    def test_the_listing_is_required(self):
        fx = self.fixture()
        argv = fx.args()
        index = argv.index("--dropin-dir-listing")
        del argv[index:index + 2]
        code, out, _ = run(argv)
        self.assertEqual(code, 1)
        self.assertIn("listing", out)

    # --- the unit file and the drop-in
    def test_the_unit_file_names_nothing_that_sets_identity(self):
        for line in ("ExecStart=/usr/local/bin/k3s server --node-ip=1.2.3.4", "Environment=K3S_NODE_NAME=x",
                     "Environment=\"X=1\"", "ExecStart=/usr/local/bin/k3s server --config /x",
                     "ExecStart=/usr/local/bin/k3s server --hostname-override=x", "EnvironmentFile=/x K3S_CONFIG_FILE",
                     "ExecStart=/usr/local/bin/k3s server --kubelet-arg=node-ip=1"):
            with self.subTest(line):
                fx = self.fixture()
                fx.unit_text += line + "\n"
                self.failing(fx, "the unit file")

    def test_the_unit_file_is_required(self):
        fx = self.fixture()
        argv = fx.args()
        index = argv.index("--unit")
        del argv[index:index + 2]
        code, out, _ = run(argv)
        self.assertEqual(code, 1)
        self.assertIn("unit file was not given", out)

    def test_the_drop_in_has_only_reviewed_directives(self):
        for line in ("Environment=K3S_NODE_IP=1.2.3.4", "ExecStart=/bin/true", "EnvironmentFile=/x", "[Unit]",
                     "ExecStartPre=/bin/true", "OOMScoreAdjust=-999 \\", "oomscoreadjust=1", "Restart", "=x", "[Install]"):
            with self.subTest(line):
                fx = self.fixture()
                fx.override += line + "\n"
                self.failing(fx, "override.conf")
        fx = self.fixture()
        fx.override = ""
        self.assertEqual(self.run_host(fx)[0], 0)

    def test_an_unreviewed_drop_in_file_fails(self):
        fx = self.fixture()
        argv = fx.args()
        extra = self.root / "zz.conf"
        extra.write_text("[Service]\nRestart=always\n", encoding="utf-8")
        code, out, _ = run(argv + ["--dropin", f"zz.conf={extra}"])
        self.assertEqual(code, 1)
        self.assertIn("not the reviewed one", out)

    def test_drop_in_arguments_are_validated(self):
        fx = self.fixture()
        argv = fx.args()
        code, _, err = run(argv + ["--dropin", "no-equals"])
        self.assertEqual(code, 2, err)
        extra = self.root / "x"
        extra.write_text("", encoding="utf-8")
        code, _, err = run(argv + ["--dropin", f"override.conf={extra}"])
        self.assertEqual(code, 2, err)  # a name given twice
        code, _, err = run(argv + ["--env-file", "noequals"])
        self.assertEqual(code, 2, err)

    # --- environment files
    def test_environment_names_are_reviewed(self):
        for role in self.ROLES:
            name = f"/etc/systemd/system/{'k3s' if role == 'server' else 'k3s-agent'}.service.env"
            for line in ("K3S_NODE_IP=1.2.3.4", "K3S_CONFIG_FILE=/x", "INSTALL_K3S_EXEC=server", "HTTP_PROXY=http://x",
                         "K3S_NODE_NAME=x", "K3S_KUBELET_ARG=x", "k3s_token=x", "PATH=/bin"):
                with self.subTest((role, line)):
                    fx = self.fixture(role)
                    fx.env[name] += line + "\n"
                    self.failing(fx, "environment file")
        fx = self.fixture("server")
        fx.env["/etc/systemd/system/k3s.service.env"] += "K3S_URL=https://192.0.2.250:6443\n"
        self.failing(fx, "environment file")  # K3S_URL is for agents only

    def test_environment_file_syntax(self):
        name = "/etc/systemd/system/k3s.service.env"
        for text, expect in ((f"{TOK}=a\n{TOK}=b\n", 1), ("not a variable\n", 1), (f"# comment\n\n{TOK}=a\n", 0),
                             (f"{TOK}=\"a b\"\n", 0), (f"export {TOK}=a\n", 1), ("K3S_TOKEN\n", 1), ("1BAD=x\n", 1),
                             (f"{TOK}=a # trailing\n", 0)):
            with self.subTest(text):
                fx = self.fixture()
                fx.env[name] = text
                self.assertEqual(self.run_host(fx)[0], expect, text)

    def test_the_agent_join_url_must_match(self):
        name = "/etc/systemd/system/k3s-agent.service.env"
        for value, expect in (("https://192.0.2.250:6443", 0), ("\"https://192.0.2.250:6443\"", 0),
                              ("https://192.0.2.10:6443", 1), ("https://203.0.113.9:6443", 1), ("http://192.0.2.250:6443", 1),
                              ("", 1), ("https://192.0.2.250:6443/x", 1)):
            with self.subTest(value):
                fx = self.fixture("agent")
                fx.env[name] = f"{TOK}=a\nK3S_URL={value}\n"
                code, out, _ = self.run_host(fx)
                self.assertEqual(code, expect, (value, out))
                self.assertNotIn("203.0.113.9", out)

    def test_a_required_environment_file_must_be_given_an_optional_one_need_not(self):
        name = "/etc/systemd/system/k3s.service.env"
        fx = self.fixture()
        fx.show_lines["EnvironmentFiles"] = [f"{name} (ignore_errors=no)"]
        del fx.env[name]
        self.failing(fx, "required environment file")
        fx = self.fixture()
        fx.show_lines["EnvironmentFiles"] = [f"{name} (ignore_errors=yes)"]
        del fx.env[name]
        self.assertEqual(self.run_host(fx)[0], 0)
        fx = self.fixture()
        fx.show_lines["EnvironmentFiles"] = [""]
        self.failing(fx, "does not load it")  # a file was given that the unit does not list

    def test_several_listed_files_are_each_read(self):
        a, b = "/etc/systemd/system/k3s.service.env", "/etc/default/k3s"
        fx = self.fixture()
        fx.show_lines["EnvironmentFiles"] = [f"{a} (ignore_errors=yes) {b} (ignore_errors=yes)"]
        fx.env[b] = "K3S_NODE_IP=1.2.3.4\n"
        self.failing(fx, "environment file")
        fx = self.fixture()
        fx.show_lines["EnvironmentFiles"] = [f"{a} (ignore_errors=yes) {b} (ignore_errors=yes)"]
        self.assertEqual(self.run_host(fx)[0], 0)

    def test_an_unreadable_environment_files_value_fails(self):
        fx = self.fixture()
        fx.show_lines["EnvironmentFiles"] = ["garbage without entries"]
        fx.env = {}
        self.failing(fx, "EnvironmentFiles")

    def test_secrets_are_never_printed(self):
        fx = self.fixture()
        fx.env["/etc/systemd/system/k3s.service.env"] = f"{TOK}=SECRETTOKEN1\nK3S_NODE_IP=SECRETIP9\n"
        fx.config = dump({**cni.yaml.safe_load(fx.config), "etcd-s3": True, "etcd-s3-secret-key": "SECRETKEY2", "node-name": "x"})
        code, out, err = self.run_host(fx)
        self.assertEqual(code, 1)
        for secret in ("SECRETTOKEN1", "SECRETIP9", "SECRETKEY2"):
            self.assertNotIn(secret, out + err)

    def test_input_errors_in_host_mode_exit_2(self):
        fx = self.fixture()
        argv = fx.args()
        index = argv.index("--show")
        code, _, err = run(argv[:index + 1] + [str(self.root / "missing.txt")] + argv[index + 2:])
        self.assertEqual(code, 2, err)
        index = argv.index("--config")
        broken = self.root / "broken.yaml"
        broken.write_text("a: [unclosed\n", encoding="utf-8")
        code, _, err = run(argv[:index + 1] + [str(broken)] + argv[index + 2:])
        self.assertEqual(code, 2, err)
        code, _, err = run(argv + ["--env-file", f"/etc/systemd/system/k3s.service.env={self.root / 'missing'}"])
        self.assertEqual(code, 2, err)

    def test_show_text_may_come_from_stdin(self):
        fx = self.fixture()
        argv = fx.args()
        index = argv.index("--show")
        argv[index + 1] = "-"
        with mock.patch("sys.stdin", io.TextIOWrapper(io.BytesIO(fx.show().encode("utf-8")))):
            code, out, err = run(argv)
        self.assertEqual(code, 0, (out, err))

    def test_parse_show_keeps_repeated_keys_and_ignores_other_lines(self):
        parsed = cni.parse_show("A=1\nB=2\nA=3\nnot a property\n =x\n1x=y\nC=\r\n")
        self.assertEqual(parsed, {"A": ["1", "3"], "B": ["2"], "C": [""]})

    def test_exec_commands(self):
        entry = HostFixture.exec_entry("/a/b c d", True)
        self.assertEqual(cni.exec_commands([entry]), ["-/a/b c d"])
        self.assertEqual(cni.exec_commands([HostFixture.exec_entry("/a/b", False)]), ["/a/b"])
        self.assertEqual(cni.exec_commands(["junk"]), ["<unparsable>"])
        self.assertEqual(cni.exec_commands([]), [])


class D6SurvivorRenderedTests(unittest.TestCase):
    """Tests added for survivors of the first D6 mutation pass."""

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        d6_repo(self.root)
        self.addCleanup(self.tmp.cleanup)

    def check(self, text, role="agent", name=None, ip=None):
        name = name or ("s1" if role == "server" else "a1")
        ip = ip or ("192.0.2.10" if role == "server" else "192.0.2.100")
        path = self.root / "c.yaml"
        path.write_text(text if isinstance(text, str) else dump(text), encoding="utf-8")
        return run(["--repo", str(self.root), "rendered", "--role", role, "--node-name", name, "--node-ip", ip,
                    "--file", str(path)])

    def test_the_forbidden_names_are_this_exact_list(self):
        self.assertEqual(sorted(cni.FORBIDDEN_NAMES), sorted([
            "node-external-ip", "hostname-override", "provider-id", "bind-address", "cloud-provider",
            "with-node-id", "kube-cloud-controller-manager-arg"]))
        for name in ("bind-address", "provider-id", "with-node-id", "cloud-provider"):
            config = golden_agent()
            config[name] = "x"
            code, out, _ = self.check(config)
            self.assertEqual(code, 1)
            self.assertIn("R4", out)

    def test_two_documents_say_exactly_one_document(self):
        code, out, err = self.check(dump(golden_agent()) + "---\n" + dump(golden_agent()))
        self.assertEqual(code, 2)
        self.assertTrue("exactly one" in err or "document" in err, err)

    def test_non_mapping_documents_say_mapping(self):
        for text in ("- a\n- b\n", "just text\n"):
            code, _, err = self.check(text)
            self.assertEqual(code, 2, err)
            self.assertIn("mapping", err)

    def test_an_alias_is_named_and_findings_are_not_repeated(self):
        code, out, _ = self.check("x: &a v\nnode-name: *a\n")
        self.assertEqual(code, 1)
        self.assertIn("YAML alias", out)
        code, out, _ = self.check("a: &p 1\nb: &q 2\nc: &r 3\n")
        self.assertEqual(code, 1)
        lines = [line for line in out.splitlines() if "YAML anchor" in line]
        self.assertEqual(len(lines), 1, out)

    def test_names_in_entries_split_at_the_first_equals(self):
        config = golden_agent()
        config["kubelet-arg"] = config["kubelet-arg"] + ["provider-id=a=b"]
        code, out, _ = self.check(config)
        self.assertEqual(code, 1)
        self.assertIn("R4", out)

    def test_a_non_list_argument_value_is_named(self):
        config = golden_agent()
        config["kubelet-arg"] = "system-reserved=cpu=250m"
        code, out, _ = self.check(config)
        self.assertEqual(code, 1)
        self.assertIn("is not a list", out)

    def test_an_unknown_argument_list_rejects_even_reviewed_names(self):
        config = golden_agent()
        config["kube-controller-manager-arg"] = ["system-reserved=cpu=1"]
        code, out, _ = self.check(config)
        self.assertEqual(code, 1)
        self.assertIn("R5", out)

    def test_cluster_init_must_be_the_boolean(self):
        for bad in ("yes", 1, "true"):
            config = golden_server(first=True)
            config["cluster-init"] = bad
            code, out, _ = self.check(config, "server")
            self.assertEqual(code, 1, bad)
            self.assertIn("R7", out)

    def test_the_first_server_is_decided_by_name_not_address(self):
        config = golden_server(first=False, name="s2", ip="192.0.2.10")
        code, out, err = self.check(config, "server", "s2", "192.0.2.10")
        self.assertEqual(code, 0, (out, err))

    def test_label_and_taint_non_lists_are_named(self):
        config = golden_agent()
        config["node-label"] = "veridex.io/a=b"
        code, out, _ = self.check(config)
        self.assertIn("`node-label` is not a list", out)
        config = golden_server()
        config["node-taint"] = "x"
        code, out, _ = self.check(config, "server")
        self.assertIn("`node-taint` is not a list", out)

    def test_s3_values_must_be_strings(self):
        config = golden_server()
        config.update({"etcd-s3": True, "etcd-s3-endpoint": 5, "etcd-s3-bucket": "b", "etcd-s3-folder": "f",
                       "etcd-s3-access-key": "a", "etcd-s3-secret-key": "s"})
        code, out, _ = self.check(config, "server")
        self.assertEqual(code, 1)
        self.assertIn("`etcd-s3-endpoint` is empty", out)

    def test_exec_commands_strip_padding(self):
        entry = "{ path=/a ; argv[]= /a/b c  ; ignore_errors=no ; start_time=[n/a] }"
        self.assertEqual(cni.exec_commands([entry]), ["/a/b c"])


class D6SurvivorHostTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        d6_repo(self.root)
        self.addCleanup(self.tmp.cleanup)

    def fixture(self, role="server"):
        return HostFixture(self.root, role)

    def host(self, fx, extra=()):
        return run(fx.args(extra))

    def test_the_distro_drop_in_list_is_empty_by_default(self):
        self.assertEqual(cni.REVIEWED_DISTRO_DROPINS, frozenset())
        for path in ("/elsewhere/10-distro.conf", "/usr/lib/systemd/system/k3s.service.d/10-distro.conf"):
            fx = self.fixture()
            fx.show_lines["DropInPaths"] = [f"/etc/systemd/system/k3s.service.d/override.conf {path}"]
            code, out, _ = self.host(fx)
            self.assertEqual(code, 1, path)
            self.assertIn("drop-in that is not reviewed", out)

    def test_the_override_directive_set_is_exact(self):
        self.assertEqual(cni.OVERRIDE_DIRECTIVES, frozenset({"OOMScoreAdjust", "LimitNOFILE", "Restart", "RestartSec"}))
        fx = self.fixture()
        fx.override += "Environment=A=b\n"
        code, out, _ = self.host(fx)
        self.assertEqual(code, 1)
        self.assertIn("is not a reviewed directive", out)

    def test_env_lines_must_start_with_a_letter_or_underscore(self):
        fx = self.fixture()
        fx.env["/etc/systemd/system/k3s.service.env"] += "1BAD=x\n"
        code, out, _ = self.host(fx)
        self.assertEqual(code, 1)
        self.assertIn("is not NAME=value", out)

    def test_env_lines_and_values_are_stripped(self):
        fx = self.fixture("agent")
        fx.env["/etc/systemd/system/k3s-agent.service.env"] = (
            f"  {TOK}=a\n\tK3S_URL=  \"https://192.0.2.250:6443\"  \n")
        code, out, err = self.host(fx)
        self.assertEqual(code, 0, (out, err))

    def test_override_comments_and_padding(self):
        fx = self.fixture()
        fx.override += "; a comment\nRestart =always\n"
        code, out, err = self.host(fx)
        self.assertEqual(code, 0, (out, err))

    def test_an_indented_environment_line_in_the_unit_fails(self):
        fx = self.fixture()
        fx.unit_text += "   Environment=FOO=bar\n"
        code, out, _ = self.host(fx)
        self.assertEqual(code, 1)
        self.assertIn("sets Environment=", out)

    def test_repeated_findings_in_a_unit_are_reported_once(self):
        fx = self.fixture()
        fx.unit_text += "ExecStart=/x --node-ip=1\nExecStart=/y --node-ip=2\n"
        code, out, _ = self.host(fx)
        lines = [line for line in out.splitlines() if line.startswith("FAIL") and "node-ip" in line]
        self.assertEqual(len(lines), len(set(lines)), out)

    def test_config_parse_findings_reach_host_mode(self):
        fx = self.fixture()
        fx.config = "node-name: &a s1\n" + fx.config.replace("node-name: s1\n", "")
        code, out, _ = self.host(fx)
        self.assertEqual(code, 1)
        self.assertIn("YAML anchor", out)

    def test_exec_start_may_repeat_but_other_properties_may_not(self):
        fx = self.fixture()
        fx.show_lines["ExecStart"] = [fx.exec_entry("/usr/local/bin/k3s server", False)] * 2
        code, out, _ = self.host(fx)
        self.assertEqual(code, 1)
        self.assertNotIn("repeats", out)

    def test_listing_lines_are_stripped(self):
        fx = self.fixture()
        fx.listing = "  override.conf  \n"
        code, out, err = self.host(fx)
        self.assertEqual(code, 0, (out, err))

    def test_an_empty_drop_in_path_is_an_input_error(self):
        fx = self.fixture()
        code, _, err = run(fx.args(["--dropin", "zz.conf="]))
        self.assertEqual(code, 2, err)

    def test_drop_in_text_is_scanned_for_identity_flags(self):
        fx = self.fixture()
        argv = fx.args()
        extra = self.root / "zz.conf"
        extra.write_text("ExecStart=/x --node-ip=1.2.3.4\n", encoding="utf-8")
        code, out, _ = run(argv + ["--dropin", f"zz.conf={extra}"])
        self.assertEqual(code, 1)
        self.assertIn("which can set node identity", out)

    def test_an_environment_file_name_twice_is_an_input_error(self):
        fx = self.fixture()
        name = "/etc/systemd/system/k3s.service.env"
        extra = self.root / "again"
        extra.write_text(f"{TOK}=a\n", encoding="utf-8")
        code, _, err = run(fx.args(["--env-file", f"{name}={extra}"]))
        self.assertEqual(code, 2, err)

    def test_host_mode_validates_the_expected_values(self):
        fx = self.fixture()
        fx.name = "S1"
        code, _, err = self.host(fx)
        self.assertEqual(code, 2, err)
        fx = self.fixture()
        fx.ip = "198.51.100.10"
        code, _, err = self.host(fx)
        self.assertEqual(code, 2, err)


class NodeHealthTests(unittest.TestCase):
    """Checks 9 (Ready) and 10 (node lease age) of live mode, used by D9."""

    NOW = 1791547200  # 2026-10-09T12:00:00Z

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        fixture_repo(self.root)
        self.addCleanup(self.tmp.cleanup)

    def ready_nodes(self):
        nodes = copy.deepcopy(GOOD_NODES)
        for item in nodes["items"]:
            item["status"]["conditions"] = [{"type": "Ready", "status": "True"}]
        return nodes

    def leases(self, ages=None):
        ages = ages or {}
        items = []
        for name in ("s1", "s2", "a1"):
            when = datetime.datetime.fromtimestamp(self.NOW - ages.get(name, 10), datetime.timezone.utc)
            items.append({"metadata": {"name": name}, "spec": {"renewTime": when.strftime("%Y-%m-%dT%H:%M:%S.%f") + "Z"}})
        return {"kind": "LeaseList", "items": items}

    def health(self, nodes=None, leases=None, now=None):
        return cni.check_node_health(nodes or self.ready_nodes(), leases or self.leases(), self.NOW if now is None else now)

    def test_a_healthy_cluster_passes(self):
        self.assertEqual(self.health(), [])

    def test_a_node_that_is_not_ready_fails(self):
        for status in ("False", "Unknown", "true", ""):
            nodes = self.ready_nodes()
            nodes["items"][1]["status"]["conditions"] = [{"type": "Ready", "status": status}]
            failures = self.health(nodes)
            self.assertEqual(len(failures), 1, status)
            self.assertIn("check 9: 's2' is not Ready", failures[0])

    def test_a_missing_or_repeated_ready_condition_fails(self):
        nodes = self.ready_nodes()
        nodes["items"][0]["status"]["conditions"] = []
        self.assertIn("check 9: 's1' is not Ready", self.health(nodes)[0])
        nodes["items"][0]["status"]["conditions"] = [{"type": "Ready", "status": "True"}, {"type": "Ready", "status": "True"}]
        self.assertIn("check 9: 's1' is not Ready", self.health(nodes)[0])
        del nodes["items"][0]["status"]["conditions"]
        self.assertIn("check 9: 's1' is not Ready", self.health(nodes)[0])

    def test_other_conditions_do_not_count(self):
        nodes = self.ready_nodes()
        nodes["items"][0]["status"]["conditions"] = [{"type": "MemoryPressure", "status": "True"},
                                                     {"type": "Ready", "status": "True"}]
        self.assertEqual(self.health(nodes), [])
        nodes["items"][0]["status"]["conditions"] = [{"type": "MemoryPressure", "status": "True"}]
        self.assertIn("check 9", self.health(nodes)[0])

    def test_lease_age_boundaries(self):
        self.assertEqual(self.health(leases=self.leases({"s1": 300})), [])
        failures = self.health(leases=self.leases({"s1": 301}))
        self.assertEqual(len(failures), 1)
        self.assertIn("check 10: 's1' lease was last renewed more than 300 seconds ago", failures[0])
        self.assertEqual(self.health(leases=self.leases({"s1": -300})), [])
        failures = self.health(leases=self.leases({"s1": -301}))
        self.assertIn("in the future", failures[0])

    def test_a_missing_lease_fails(self):
        leases = self.leases()
        leases["items"] = leases["items"][1:]
        self.assertIn("check 10: 's1' has no node lease", self.health(leases=leases)[0])

    def test_a_repeated_lease_fails(self):
        leases = self.leases()
        leases["items"].append(copy.deepcopy(leases["items"][0]))
        self.assertTrue(any("appears twice" in f for f in self.health(leases=leases)))

    def test_an_unreadable_renew_time_fails(self):
        for value in (None, "", "yesterday", "2026-10-09T12:00:00", "2026-13-40T99:00:00Z", 5, "2026-10-09T12:00:00+00:00"):
            leases = self.leases()
            leases["items"][0]["spec"]["renewTime"] = value
            failures = self.health(leases=leases)
            self.assertEqual(len(failures), 1, value)
            self.assertIn("no readable lease renewTime", failures[0])

    def test_renew_time_without_fractions_is_accepted(self):
        leases = self.leases()
        leases["items"][0]["spec"]["renewTime"] = "2026-10-09T11:59:59Z"
        self.assertEqual(self.health(leases=leases), [])

    def test_parse_renew_time(self):
        self.assertEqual(cni.parse_renew_time("2026-10-09T12:00:00Z"), self.NOW)
        self.assertEqual(cni.parse_renew_time("2026-10-09T12:00:00.123456Z"), self.NOW)
        self.assertIsNone(cni.parse_renew_time("2026-10-09 12:00:00Z"))

    def test_non_lists_are_input_errors(self):
        for nodes, leases in (({}, self.leases()), (self.ready_nodes(), {}), ({"items": {}}, self.leases())):
            with self.assertRaises(cni.InputError):
                cni.check_node_health(nodes, leases, self.NOW)
        with self.assertRaises(cni.InputError):
            cni.check_node_health({"items": ["x"]}, self.leases(), self.NOW)

    def cli(self, nodes, leases, extra=()):
        files = {}
        for label, data in (("ns", GOOD_NS), ("nodes", nodes), ("leases", leases)):
            path = self.root / f"{label}.json"
            path.write_text(json.dumps(data), encoding="utf-8")
            files[label] = str(path)
        args = ["--repo", str(self.root), "live", "--kube-system", files["ns"], "--nodes", files["nodes"]]
        if leases is not None:
            args += ["--leases", files["leases"], "--now", str(self.NOW)]
        return run(args + list(extra))

    def test_the_cli_runs_checks_9_and_10_only_when_asked(self):
        nodes = self.ready_nodes()
        nodes["items"][0]["status"]["conditions"] = [{"type": "Ready", "status": "False"}]
        code, out, _ = self.cli(nodes, None)
        self.assertEqual(code, 0, out)  # no --leases: the original checks only
        code, out, _ = self.cli(nodes, self.leases())
        self.assertEqual(code, 1, out)
        self.assertIn("check 9", out)
        code, out, _ = self.cli(self.ready_nodes(), self.leases())
        self.assertEqual(code, 0, out)

    def test_leases_and_now_go_together(self):
        for extra in (["--leases", str(self.root / "x.json")], ["--now", "5"]):
            (self.root / "ns.json").write_text(json.dumps(GOOD_NS), encoding="utf-8")
            (self.root / "nodes.json").write_text(json.dumps(self.ready_nodes()), encoding="utf-8")
            code, _, err = run(["--repo", str(self.root), "live", "--kube-system", str(self.root / "ns.json"),
                                "--nodes", str(self.root / "nodes.json"), *extra])
            self.assertEqual(code, 2, err)

    def test_an_unidentified_cluster_never_reaches_the_health_checks(self):
        bad = {"kind": "Namespace", "metadata": {"name": "kube-system", "uid": "other"}}
        for label, data in (("ns", bad), ("nodes", self.ready_nodes()), ("leases", self.leases({"s1": 9999}))):
            (self.root / f"{label}.json").write_text(json.dumps(data), encoding="utf-8")
        code, out, _ = run(["--repo", str(self.root), "live", "--kube-system", str(self.root / "ns.json"), "--nodes",
                            str(self.root / "nodes.json"), "--leases", str(self.root / "leases.json"), "--now", str(self.NOW)])
        self.assertEqual(code, 1)
        self.assertNotIn("check 10", out)


class ReadOnlyVerifierTests(unittest.TestCase):
    """The single exemption for the D9 verifier file: line-text rules only, nothing else."""

    VERIFIER = "ansible/roles/verify-cluster/tasks/node-identity.yml"
    OTHER = "ansible/roles/verify-cluster/tasks/other.yml"
    NAMING = ('- name: read\n  ansible.builtin.stat:\n    path: "/etc/rancher/k3s/config.yaml.d"\n'
              '- name: run\n  ansible.builtin.command:\n    argv: [x, "--node-name", y, "--config", z]\n')

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        fixture_repo(self.root)
        self.addCleanup(self.tmp.cleanup)

    def put(self, rel, text):
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8", newline="\n")

    def test_the_exemption_is_exactly_one_reviewed_path(self):
        self.assertEqual(cni.READ_ONLY_VERIFIERS, frozenset({self.VERIFIER}))

    def test_the_verifier_may_name_the_checker_flags_and_the_drop_in_directory(self):
        self.put(self.VERIFIER, self.NAMING)
        self.assertEqual(cni.scan_ansible(self.root), [])

    def test_any_other_file_naming_them_is_flagged(self):
        self.put(self.OTHER, self.NAMING)
        failures = cni.scan_ansible(self.root)
        self.assertTrue(any("config.yaml.d" in f for f in failures), failures)
        self.assertTrue(any("--node-name" in f for f in failures), failures)

    def test_the_decoded_string_rules_are_also_skipped_only_for_the_verifier(self):
        text = '- name: x\n  ansible.builtin.debug:\n    msg: "{{ a ~ b }} --node-ip"\n'
        self.put(self.VERIFIER, text)
        self.assertEqual(cni.scan_ansible(self.root), [])
        self.put(self.VERIFIER, "")
        self.put(self.OTHER, text)
        self.assertTrue(cni.scan_ansible(self.root))

    def test_the_verifier_still_may_not_write_a_k3s_path(self):
        self.put(self.VERIFIER, '- name: write\n  ansible.builtin.copy:\n    dest: "/etc/rancher/k3s/config.yaml"\n    content: x\n')
        self.assertTrue(any("rule 15a" in f for f in cni.check_k3s_writers(self.root)))

    def test_the_verifier_still_may_not_define_an_address_variable(self):
        self.put(self.VERIFIER, "- ansible.builtin.set_fact:\n    private_ip: 1.2.3.4\n")
        self.assertTrue(cni.scan_ansible(self.root))

    def test_the_verifier_still_may_not_use_a_jinja_header(self):
        self.put(self.VERIFIER, "# jinja2: variable_start_string:'<<'\n- name: x\n  ansible.builtin.debug:\n    msg: y\n")
        self.assertTrue(any("check 14" in f for f in cni.scan_ansible(self.root)))

    def test_the_real_verifier_file_is_read_only(self):
        text = (REPO / self.VERIFIER).read_text(encoding="utf-8")
        for module in ("lineinfile", "blockinfile", "template", "replace", "get_url", "unarchive"):
            self.assertNotIn(module + ":", text)
        self.assertEqual(cni.check_k3s_writers(REPO), [])


class RealUnitShapeTests(unittest.TestCase):
    """The shape `systemctl show` had on the real nodes (first live run, 2026-10-10): the k3s unit lists
    three environment files and `systemctl show` prints one `EnvironmentFiles=` line per file."""

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        d6_repo(self.root)
        self.addCleanup(self.tmp.cleanup)

    def fixture(self, role="server"):
        fx = HostFixture(self.root, role)
        unit = fx.unit
        fx.show_lines["EnvironmentFiles"] = [
            f"/etc/default/{unit} (ignore_errors=yes)",
            f"/etc/sysconfig/{unit} (ignore_errors=yes)",
            f"/etc/systemd/system/{unit}.service.env (ignore_errors=yes)",
        ]
        return fx

    def test_three_environment_file_lines_pass(self):
        for role in ("server", "agent"):
            fx = self.fixture(role)
            code, out, err = run(fx.args())
            self.assertEqual(code, 0, (role, out, err))

    def test_the_repeated_lines_are_not_reported_as_a_repeat(self):
        code, out, _ = run(self.fixture().args())
        self.assertNotIn("repeats", out)
        self.assertNotIn("was given but the unit does not load it", out)

    def test_a_file_on_a_later_line_is_still_read_and_judged(self):
        fx = self.fixture()
        fx.env["/etc/default/k3s"] = "K3S_NODE_IP=1.2.3.4\n"
        code, out, _ = run(fx.args())
        self.assertEqual(code, 1, out)
        self.assertIn("environment file", out)

    def test_a_file_on_the_first_line_is_still_read_and_judged(self):
        fx = self.fixture()
        fx.env["/etc/systemd/system/k3s.service.env"] += "K3S_NODE_IP=1.2.3.4\n"
        code, out, _ = run(fx.args())
        self.assertEqual(code, 1, out)

    def test_a_given_file_the_unit_does_not_list_still_fails(self):
        fx = self.fixture()
        fx.env["/etc/other/k3s.env"] = "K3S_TOKEN=x\n"
        code, out, _ = run(fx.args())
        self.assertEqual(code, 1, out)
        self.assertIn("does not load it", out)

    def test_a_required_listed_file_that_is_missing_fails_on_any_line(self):
        fx = self.fixture()
        fx.show_lines["EnvironmentFiles"][1] = "/etc/sysconfig/k3s (ignore_errors=no)"
        code, out, _ = run(fx.args())
        self.assertEqual(code, 1, out)
        self.assertIn("required environment file", out)

    def test_other_properties_still_may_not_repeat(self):
        for key in ("FragmentPath", "DropInPaths", "NeedDaemonReload", "Environment"):
            fx = self.fixture()
            fx.show_lines[key] = fx.show_lines[key] * 2
            code, out, _ = run(fx.args())
            self.assertEqual(code, 1, key)
            self.assertIn("repeats " + key, out)

    def test_the_repeated_property_set_is_exact(self):
        self.assertEqual(cni.REPEATED_SHOW_PROPERTIES, frozenset({"ExecStartPre", "ExecStart", "EnvironmentFiles"}))


if __name__ == "__main__":
    unittest.main()
