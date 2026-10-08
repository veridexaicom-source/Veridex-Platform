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

    def test_every_jinja_include_form_fails(self):
        for tag in ("{% include 'x' %}", "{%- include 'x' -%}", "{% import 'x' as y %}",
                    "{% from 'x' import y %}", "{% extends 'x' %}"):
            with self.subTest(tag):
                self.assert_fails("agent", AGENT + f"\n{tag}\n", "another template")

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
        self.assertIn("check 7: a1", out)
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

    def test_missing_pyyaml_exits_2(self):
        with mock.patch.object(cni, "yaml", None):
            code, _, err = self.live()
        self.assertEqual(code, 2)
        self.assertIn("PyYAML", err)


class StructureTests(unittest.TestCase):
    """Check 14 (Tier 2 T2-3): the template must parse and use only reviewed keys and arguments."""

    def bad(self, role, text, needle="check 14"):
        failures = cni.check_structure(role, text)
        self.assertTrue(failures, "mutation passed")
        self.assertTrue(any(needle in f for f in failures), failures)

    def test_real_templates_pass(self):
        self.assertEqual(cni.check_structure("server", SERVER), [])
        self.assertEqual(cni.check_structure("agent", AGENT), [])

    def with_arg(self, entry):
        return AGENT.replace("kubelet-arg:\n", f"kubelet-arg:\n{entry}\n")

    def test_escaped_spellings_of_the_setting_fail(self):
        self.bad("agent", self.with_arg('  - "cloud\\x2dprovider=ext"'), "backslash")
        self.bad("agent", self.with_arg('  - "cloud\\u002dprovider=ext"'), "backslash")
        self.bad("agent", self.with_arg('  - "cloud-\\\n      provider=ext"'), "backslash")

    def test_jinja_built_or_variable_items_fail(self):
        self.bad("agent", self.with_arg('  - "{{ \'cloud-\' ~ \'provider\' }}=ext"'), "reviewed argument name")
        self.bad("agent", self.with_arg('  - "{{ extra_kubelet_arg }}"'), "reviewed argument name")
        self.bad("agent", self.with_arg('  - "{{ a\n }}=ext"'), "reviewed argument name")

    def test_unreviewed_keys_and_argument_lists_fail(self):
        self.bad("agent", AGENT + "\nwith-node-id: true\n", "reviewed key list")
        self.bad("agent", AGENT + "\nkube-cloud-controller-manager-arg:\n  - x=y\n", "reviewed key list")
        self.bad("agent", AGENT + "\nkube-cloud-controller-manager-arg:\n  - x=y\n", "is not reviewed")
        self.bad("server", SERVER + "\ndisable-cloud-controller-extra: true\n", "reviewed key list")

    def test_server_key_is_not_reviewed_for_the_other_role(self):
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

    def test_required_key_inside_a_jinja_block_fails(self):
        for opener, closer in (("{% if false %}", "{% endif %}"), ("{%- if false -%}", "{%- endif -%}"),
                               ("{% for x in y %}", "{% endfor %}")):
            with self.subTest(opener):
                text = AGENT.replace("node-ip: {{ private_ip }}", f"{opener}\nnode-ip: {{{{ private_ip }}}}\n{closer}")
                self.bad("agent", text, "sits inside a Jinja block")
        text = SERVER.replace("disable-cloud-controller: true", "{% if false %}\ndisable-cloud-controller: true\n{% endif %}")
        self.bad("server", text, "sits inside a Jinja block")

    def test_closed_and_else_blocks_before_a_key_do_not_count(self):
        text = "{% if a %}\n{% else %}\n{% endif %}\n{% for b in c %}\n{% endfor %}\n" + AGENT
        self.assertEqual(cni.check_structure("agent", text), [])

    def test_duplicate_keys_fail_including_escaped_duplicates(self):
        self.bad("agent", AGENT + "\nnode-ip: x\n", "does not parse")
        self.bad("agent", AGENT + '\n"node\\x2dip": x\n', "backslash")

    def test_unparsable_and_non_mapping_templates_fail(self):
        self.bad("agent", AGENT + "\n  : : [\n", "does not parse")
        self.bad("agent", "- a\n- b\n", "not a YAML mapping")

    def test_backslash_in_a_plain_value_fails(self):
        self.bad("server", SERVER.replace('write-kubeconfig-mode: "0600"', 'write-kubeconfig-mode: "06\\x30"'),
                 "backslash")

    def test_check_template_includes_the_structure_check(self):
        failures = cni.check_template("agent", AGENT + "\nwith-node-id: true\n")
        self.assertTrue(any(f.startswith("check 14") for f in failures), failures)

    def test_missing_pyyaml_is_an_input_error(self):
        with mock.patch.object(cni, "yaml", None):
            with self.assertRaises(cni.InputError):
                cni.check_structure("agent", AGENT)

    def test_jinja_depth(self):
        text = "{% if a %}{%- for b in c -%}K{% endfor %}L{% endif %}M"
        self.assertEqual(cni.jinja_depth_at(text, text.index("K")), 2)
        self.assertEqual(cni.jinja_depth_at(text, text.index("L")), 1)
        self.assertEqual(cni.jinja_depth_at(text, text.index("M")), 0)
        self.assertEqual(cni.jinja_depth_at("{% set x = 1 %}K", 15), 0)
        self.assertEqual(cni.jinja_depth_at("{% endif %}{% if a %}K", 21), 1)  # a stray end never goes negative

    def test_template_yaml(self):
        text = "a: {{ x }}\n{# one\n two #}\n{% if a\n %}\nb: {{ y\n }}\n"
        self.assertEqual(cni.template_yaml(text).split(), ["a:", "JINJA", "b:", "JINJA"])

    def test_parse_unique(self):
        self.assertEqual(cni.parse_unique("a: 1\nb: 2\n"), {"a": 1, "b": 2})
        with self.assertRaises(cni.yaml.YAMLError):
            cni.parse_unique("a: 1\na: 2\n")


class ScanAnsibleTests(unittest.TestCase):
    """Checks 12 and 13 and the drop-in rule (Tier 2 T2-1, T2-2)."""

    TASK = "ansible/roles/x/tasks/main.yml"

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

    def test_baseline_passes(self):
        self.assertEqual(self.failures(), [])
        self.assertEqual(cni.run_static(self.root), [])

    def test_check12_flags_every_identity_source(self):
        for content in ("INSTALL_K3S_EXEC: server", "K3S_NODE_IP: x", "K3S_NODE_NAME: x", "K3S_NODE_EXTERNAL_IP: x",
                        "exec: k3s server --node-ip=1", "exec: k3s --node-name n", "--node-external-ip x",
                        "--hostname-override n", "--kubelet-arg x", "Environment=K3S_TOKEN=x",
                        f"flag {CP} x", "--NODE-IP=1", f"x: {CP.upper()}"):
            with self.subTest(content):
                self.assert_flagged(content + "\n", "check 12")

    def test_check12_ignores_ansible_variable_names_and_comments(self):
        for content in ("k3s_node_register_retries: 5", "INSTALL_K3S_SKIP_START: 'true'", "INSTALL_K3S_VERSION: v1",
                        "# INSTALL_K3S_EXEC is not used here", "   # K3S_NODE_IP", "{# --node-ip #}"):
            with self.subTest(content):
                self.put(self.TASK, content + "\n")
                self.assertEqual(self.failures(), [])

    def test_check12_does_not_apply_to_the_templates_themselves(self):
        server = self.root / cni.SERVER_TEMPLATE
        server.write_text(server.read_text(encoding="utf-8") + "x: --node-ip\n", encoding="utf-8")
        self.assertEqual(self.failures(), [])

    def test_check12_allowlist_is_by_file_and_text(self):
        self.put(self.TASK, "K3S_NODE_IP: x\n")
        self.assertTrue(self.failures())
        with mock.patch.object(cni, "ALLOWED_IDENTITY_SOURCES", frozenset({(self.TASK, "K3S_NODE_IP")})):
            self.assertEqual(self.failures(), [])
            self.put(self.TASK, "K3S_NODE_IP: x\nK3S_NODE_NAME: y\n")
            self.assertTrue(any("K3S_NODE_NAME" in f for f in self.failures()))
            self.put(self.TASK, "")
            self.put("ansible/roles/y/tasks/main.yml", "K3S_NODE_IP: x\n")
            self.assertTrue(any("roles/y" in f for f in self.failures()))

    def test_check13_flags_every_definition_form(self):
        for content in ('vars:\n  private_ip: "{{ ansible_host }}"', "vars: {private_ip: x}",
                        "- set_fact:\n    inventory_hostname: x", "shell: ansible-playbook -e private_ip=1.2.3.4 x",
                        "{% set inventory_hostname = 'x' %}", "ansible_host: 1.2.3.4", '"private_ip": "x"',
                        "ansible_ssh_host: x", "  - private_ip: x", "vars: {a: 1, private_ip: x}"):
            with self.subTest(content):
                self.assert_flagged(content + "\n", "check 13")

    def test_check13_allows_uses_comments_and_lookalikes(self):
        for content in ("node-ip: {{ private_ip }}", "when: private_ip == 'x'", "when: private_ip != 'x'",
                        "# private_ip: x", "msg: private_ip is {{ private_ip }}", "my_private_ip: x",
                        "ansible_host_extra: x", "my_private_ip=1", "when: inventory_hostname in groups['a']"):
            with self.subTest(content):
                self.put(self.TASK, content + "\n")
                self.assertEqual(self.failures(), [])

    def test_check13_applies_to_other_inventories_but_not_the_register(self):
        self.assert_flagged("all:\n  hosts:\n    h: {private_ip: 1.2.3.4}\n", "check 13",
                            rel="ansible/inventory/staging/hosts.yml")
        self.put("ansible/inventory/staging/hosts.yml", "")
        self.assertEqual(self.failures(), [])  # the fixture register itself defines private_ip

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
        self.assertEqual(cni.decode_text(b"a\xffb"), "a�b")

    def test_scan_covers_nested_files_but_not_pycache(self):
        self.assert_flagged("INSTALL_K3S_EXEC\n", "check 12", rel="ansible/a/b/c/d/e/file.txt")
        self.put("ansible/a/b/c/d/e/file.txt", "")
        self.put("ansible/__pycache__/x.cpython-311.pyc", b"INSTALL_K3S_EXEC")
        self.assertEqual(self.failures(), [])

    def test_missing_ansible_directory_is_an_input_error(self):
        with tempfile.TemporaryDirectory() as empty:
            with self.assertRaises(cni.InputError):
                cni.scan_ansible(pathlib.Path(empty))

    def test_cli_exit_codes(self):
        code, out, _ = run(["--repo", str(self.root), "static"])
        self.assertEqual(code, 0, out)
        self.put(self.TASK, "K3S_NODE_IP: x\n")
        code, out, _ = run(["--repo", str(self.root), "static"])
        self.assertEqual(code, 1)
        self.assertIn("FAIL (", out)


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


if __name__ == "__main__":
    unittest.main()
