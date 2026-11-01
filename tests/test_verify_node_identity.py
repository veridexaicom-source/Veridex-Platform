"""Tests for the D9 tasks (unit 11, plan EG11): ansible/roles/verify-cluster/tasks/node-identity.yml.

Static tests read the task file. Functional tests run the real task file with the pinned ansible-core
against two inventory hosts that use a local connection, a fake `systemctl` and a fake `k3s` on PATH, and
fixture files for one server and one agent; they are skipped when the pinned ansible-core is not on PATH
(CI installs it from ansible/requirements-python.txt) or the platform is not POSIX. The functional tests
never contact a node or a cluster.
"""

import copy
import hashlib
import json
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile
import time
import unittest

import yaml

REPO = pathlib.Path(__file__).resolve().parents[1]
TASKS = REPO / "ansible/roles/verify-cluster/tasks/node-identity.yml"
MAIN = REPO / "ansible/roles/verify-cluster/tasks/main.yml"
WRITE_MODULES = {"copy", "template", "lineinfile", "blockinfile", "replace", "file", "ini_file", "unarchive",
                 "get_url", "assemble", "patch", "git", "uri", "tempfile", "shell", "command", "raw", "script"}
SENTINEL = "SENTINELTOKEN" + "42"


def module_name(task):
    for key in task:
        short = key.replace("ansible.builtin.", "")
        if short in WRITE_MODULES | {"slurp", "stat", "find", "debug", "fail", "set_fact", "assert"}:
            return short
    return None


def walk(tasks):
    for task in tasks or []:
        if any(key in task for key in ("block", "rescue", "always")):
            yield task, True
            for key in ("block", "rescue", "always"):
                yield from walk(task.get(key))
        else:
            yield task, False


def all_tasks():
    return [task for task, is_block in walk(yaml.safe_load(TASKS.read_text(encoding="utf-8"))) if not is_block]


class StaticTests(unittest.TestCase):
    def test_the_file_is_imported_once_under_the_gate4_tag(self):
        tasks = yaml.safe_load(MAIN.read_text(encoding="utf-8"))
        imports = [t for t in tasks if "ansible.builtin.import_tasks" in t and t["ansible.builtin.import_tasks"] == "node-identity.yml"]
        self.assertEqual(len(imports), 1)
        self.assertEqual(imports[0]["tags"], ["gate4"])

    def test_no_task_hides_a_failure(self):
        for task in all_tasks():
            for forbidden in ("ignore_errors", "failed_when", "ignore_unreachable"):
                self.assertNotIn(forbidden, task, task["name"])

    def test_every_task_is_read_only_or_confined_to_the_controller_directory(self):
        for task in all_tasks():
            module = module_name(task)
            self.assertIsNotNone(module, task.get("name"))
            if module in {"copy", "file", "tempfile"}:
                self.assertEqual(task.get("delegate_to"), "localhost", task["name"])
                self.assertIs(task.get("become"), False, task["name"])
            if module == "file":
                state = task["ansible.builtin.file"].get("state")
                path = str(task["ansible.builtin.file"]["path"])
                self.assertIn(state, ("directory", "absent"), task["name"])
                self.assertIn("_ni_", path, task["name"])
            if module in {"lineinfile", "blockinfile", "replace", "template", "get_url", "uri", "script", "raw", "shell"}:
                self.fail(f"unexpected module {module} in {task['name']}")

    def test_every_command_is_a_read(self):
        commands = []
        for task in all_tasks():
            if module_name(task) == "command":
                args = task["ansible.builtin.command"]
                commands.append(str(args.get("cmd") or args.get("argv")))
        self.assertTrue(commands)
        for text in commands:
            self.assertTrue(re.search(r"kubectl .*get |systemctl|check-node-identity|ni_script|_ni_argv|ansible_playbook_python", text), text)
            for verb in ("apply", "delete", "patch", "edit", "create", "restart", "start", "stop", "daemon-reload", "enable", "disable"):
                self.assertNotRegex(text, rf"[\s\"']{verb}[\s\"']", f"{verb} in {text}")

    def test_every_task_is_check_mode_safe_and_reports_no_change(self):
        for task in all_tasks():
            if module_name(task) in {"debug", "fail"}:
                continue
            self.assertIs(task.get("check_mode"), False, task["name"])
            if module_name(task) in {"command", "copy", "file", "tempfile"}:
                self.assertIs(task.get("changed_when"), False, task["name"])

    def test_tasks_that_carry_node_content_hide_their_results(self):
        carrying = ("read config.yaml", "read the unit file", "read the reviewed drop-in", "read the unit's properties",
                    "read the manager's default environment", "read the environment files that exist",
                    "hand this node's files", "hand the environment files", "stat the environment files")
        seen = set()
        for task in all_tasks():
            for word in carrying:
                if word in task["name"]:
                    seen.add(word)
                    self.assertIs(task.get("no_log"), True, task["name"])
        self.assertEqual(seen, set(carrying))

    def test_copies_to_the_controller_are_private_and_undiffed(self):
        copies = [t for t in all_tasks() if module_name(t) == "copy"]
        self.assertEqual(len(copies), 3)
        for task in copies:
            self.assertEqual(task["ansible.builtin.copy"]["mode"], "0600", task["name"])
            self.assertIs(task.get("diff"), False, task["name"])

    def test_the_controller_directories_are_restricted_and_removed(self):
        text = TASKS.read_text(encoding="utf-8")
        self.assertEqual(text.count("mode: \"0700\""), 2)
        self.assertEqual(text.count("state: absent"), 2)
        self.assertEqual(text.count("always:"), 2)

    def test_failure_messages_name_no_value(self):
        for task in all_tasks():
            if module_name(task) == "fail":
                message = task["ansible.builtin.fail"]["msg"]
                self.assertNotRegex(message, r"_ni_(config|unit|env|show|override)", task["name"])

    def test_the_checker_is_called_with_the_modes_the_plan_names(self):
        text = TASKS.read_text(encoding="utf-8")
        self.assertIn("- live", text)
        self.assertIn("'host'", text)
        self.assertIn("--leases", text)
        self.assertIn("--now", text)


def pinned_ansible():
    pinned = re.search(r"^ansible-core==(\S+)", (REPO / "ansible/requirements-python.txt").read_text(encoding="utf-8"), re.M)
    exe = shutil.which("ansible-playbook")
    if os.name != "posix" or not pinned or not exe:
        return None
    try:
        out = subprocess.run([exe, "--version"], capture_output=True, text=True, timeout=60).stdout
    except (OSError, subprocess.SubprocessError):
        return None
    return exe if f"core {pinned.group(1)}]" in out else None


ANSIBLE = pinned_ansible()
SERVER, AGENT = "veridex-server-1", "veridex-agent-1"
HARNESS = """---
- name: Harness for node-identity.yml
  hosts: all
  gather_facts: true
  become: false
  tasks:
    - name: Identify the bootstrap server
      ansible.builtin.set_fact:
        is_first_server: "{{ inventory_hostname == (groups['k3s_servers'] | sort | first) }}"
    - name: Provide the node list the role reads earlier
      ansible.builtin.set_fact:
        _g4_nodes:
          stdout: "{{ lookup('file', fx ~ '/nodes.json') }}"
      when: is_first_server | bool
    - name: Run the D9 tasks
      ansible.builtin.import_tasks: ROLE_TASKS
"""
FAKE_K3S = """#!/bin/sh
case "$*" in
  *"get namespace kube-system"*) cat "$FX/namespace.json" ;;
  *"get leases"*) cat "$FX/leases.json" ;;
  *"get nodes"*) cat "$FX/nodes.json" ;;
  *) echo "unexpected: $*" >&2; exit 9 ;;
esac
"""
FAKE_SYSTEMCTL = """#!/bin/sh
case "$*" in
  "show --property=Environment") cat "$FX/manager-environment.txt" ;;
  "show k3s-agent "*) cat "$FX/show-k3s-agent.txt" ;;
  "show k3s "*) cat "$FX/show-k3s.txt" ;;
  *) echo "unexpected: $*" >&2; exit 9 ;;
esac
"""


def exec_entry(argv, ignore=False):
    path = argv.split()[0]
    return (f"{{ path={path} ; argv[]={argv} ; ignore_errors={'yes' if ignore else 'no'} ; "
            f"start_time=[n/a] ; stop_time=[n/a] ; pid=0 ; code=(null) ; status=0/0 }}")


@unittest.skipUnless(ANSIBLE, "the pinned ansible-core is not on PATH (or not POSIX)")
class FunctionalTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.base = pathlib.Path(tempfile.mkdtemp(prefix="d9-"))
        for rel in ("ansible/roles", "ansible/inventory", "ansible/playbooks"):
            shutil.copytree(REPO / rel, cls.base / "repo" / rel)
        (cls.base / "repo/scripts").mkdir()
        shutil.copy(REPO / "scripts/check-node-identity.py", cls.base / "repo/scripts/check-node-identity.py")
        inventory = yaml.safe_load((REPO / "ansible/inventory/production/hosts.yml").read_text(encoding="utf-8"))
        children = inventory["all"]["children"]
        cls.ips = {name: values["private_ip"] for group in ("k3s_servers", "k3s_agents")
                   for name, values in children[group]["hosts"].items()}
        cls.servers = sorted(children["k3s_servers"]["hosts"])
        cls.agents = sorted(children["k3s_agents"]["hosts"])
        hosts_yaml = {"all": {"children": {
            "k3s_servers": {"hosts": {SERVER: {"ansible_connection": "local", "private_ip": cls.ips[SERVER]}}},
            "k3s_agents": {"hosts": {AGENT: {"ansible_connection": "local", "private_ip": cls.ips[AGENT]}}}}}}
        (cls.base / "inventory.yml").write_text(yaml.safe_dump(hosts_yaml), encoding="utf-8")
        playbooks = cls.base / "repo/ansible/playbooks"
        (playbooks / "harness.yml").write_text(
            HARNESS.replace("ROLE_TASKS", str(cls.base / "repo/ansible/roles/verify-cluster/tasks/node-identity.yml")), encoding="utf-8")
        bin_dir = cls.base / "bin"
        bin_dir.mkdir()
        for name, text in (("k3s", FAKE_K3S), ("systemctl", FAKE_SYSTEMCTL)):
            (bin_dir / name).write_text(text, encoding="utf-8")
            (bin_dir / name).chmod(0o755)
        # real rendered configs for the two hosts
        rendered = cls.base / "rendered"
        rendered.mkdir()
        env = dict(os.environ, ANSIBLE_CONFIG=str(REPO / "ansible/ansible.cfg"), ANSIBLE_ROLES_PATH=str(REPO / "ansible/roles"))
        subprocess.run([ANSIBLE, "playbooks/render-k3s-config.yml", "-e", f"render_dir={rendered}"],
                       cwd=REPO / "ansible", env=env, capture_output=True, text=True, check=True)
        cls.rendered = rendered
        cls.uid = yaml.safe_load((REPO / "ansible/inventory/production/group_vars/all.yml").read_text(encoding="utf-8"))[
            "verify_cluster_expected_kube_system_uid"]

    @classmethod
    def tearDownClass(cls):
        shutil.rmtree(cls.base, ignore_errors=True)

    # --- the fixture tree
    def setUp(self):
        self.fx = pathlib.Path(tempfile.mkdtemp(prefix="fx-", dir=self.base))
        self.private_tmp = pathlib.Path(tempfile.mkdtemp(prefix="tmp-", dir=self.base))
        for host, unit, role in ((SERVER, "k3s", "server"), (AGENT, "k3s-agent", "agent")):
            etc = self.fx / host / "rancher"
            unit_dir = self.fx / host / "systemd"
            (unit_dir / f"{unit}.service.d").mkdir(parents=True)
            etc.mkdir(parents=True)
            shutil.copy(self.rendered / f"{host}.yaml", etc / "config.yaml")
            (unit_dir / f"{unit}.service").write_text(
                f"[Unit]\nDescription=k3s\n[Service]\nType=notify\nEnvironmentFile=-{unit_dir}/{unit}.service.env\n"
                f"ExecStart=/usr/local/bin/k3s \\\n    {role} \\\n", encoding="utf-8")
            (unit_dir / f"{unit}.service.d" / "override.conf").write_text(
                "# MANAGED BY ANSIBLE\n[Service]\nOOMScoreAdjust=-999\nLimitNOFILE=1048576\nRestart=always\nRestartSec=10\n", encoding="utf-8")
            env = f"K3S_TOKEN={SENTINEL}\n" + (f"K3S_URL=https://{self.vip()}:6443\n" if role == "agent" else "")
            (unit_dir / f"{unit}.service.env").write_text(env, encoding="utf-8")
            self.write_show(host, unit, role)
        (self.fx / "manager-environment.txt").write_text(
            "Environment=LANG=en_US.UTF-8 PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin\n", encoding="utf-8")
        self.write_cluster()

    def vip(self):
        return yaml.safe_load((REPO / "ansible/inventory/production/group_vars/all.yml").read_text(encoding="utf-8"))["kubevip_vip"]

    def write_show(self, host, unit, role, **override):
        unit_dir = self.fx / host / "systemd"
        lines = {
            "NeedDaemonReload": "no", "FragmentPath": f"/etc/systemd/system/{unit}.service",
            "DropInPaths": f"/etc/systemd/system/{unit}.service.d/override.conf",
            "ExecStart": exec_entry(f"/usr/local/bin/k3s {role}"),
            "ExecStartPre": exec_entry("/sbin/modprobe br_netfilter", True),
            "Environment": "",
            # the real unit lists three files and `systemctl show` prints one line per file
            "EnvironmentFiles": [f"{self.fx}/{host}/etc-default-{unit} (ignore_errors=yes)",
                                 f"{self.fx}/{host}/etc-sysconfig-{unit} (ignore_errors=yes)",
                                 f"{unit_dir}/{unit}.service.env (ignore_errors=yes)"],
        }
        lines.update(override)
        text = "".join(f"{k}={item}\n" for k, v in lines.items() for item in (v if isinstance(v, list) else [v]))
        (self.fx / f"show-{unit}.txt").write_text(text, encoding="utf-8")

    def write_cluster(self, mutate=None, lease_age=10):
        now = time.time()
        nodes, leases = [], []
        for name, ip in self.ips.items():
            taints = ([{"key": "node-role.kubernetes.io/control-plane", "value": "true", "effect": "PreferNoSchedule"}]
                      if name in self.servers else [])
            nodes.append({"kind": "Node", "metadata": {"name": name}, "spec": {"taints": taints},
                          "status": {"addresses": [{"type": "InternalIP", "address": ip}, {"type": "Hostname", "address": name}],
                                     "conditions": [{"type": "Ready", "status": "True"}]}})
            stamp = time.strftime("%Y-%m-%dT%H:%M:%S", time.gmtime(now - lease_age)) + ".000000Z"
            leases.append({"metadata": {"name": name}, "spec": {"renewTime": stamp}})
        nodes_doc = {"kind": "List", "items": nodes}
        if mutate:
            mutate(nodes_doc)
        (self.fx / "nodes.json").write_text(json.dumps(nodes_doc), encoding="utf-8")
        (self.fx / "leases.json").write_text(json.dumps({"kind": "LeaseList", "items": leases}), encoding="utf-8")
        (self.fx / "namespace.json").write_text(
            json.dumps({"kind": "Namespace", "metadata": {"name": "kube-system", "uid": self.uid}}), encoding="utf-8")

    def tree_digest(self):
        digest = hashlib.sha256()
        for path in sorted(self.fx.rglob("*")):
            digest.update(str(path.relative_to(self.fx)).encode())
            if path.is_file():
                digest.update(path.read_bytes())
        return digest.hexdigest()

    def run_play(self, extra_args=()):
        env = dict(os.environ, PATH=f"{self.base / 'bin'}:{os.environ['PATH']}", FX=str(self.fx),
                   TMPDIR=str(self.private_tmp), ANSIBLE_ROLES_PATH=str(self.base / "repo/ansible/roles"),
                   ANSIBLE_NOCOLOR="1", ANSIBLE_HOST_KEY_CHECKING="False")
        env.pop("ANSIBLE_CONFIG", None)
        result = subprocess.run(
            [ANSIBLE, "-i", str(self.base / "inventory.yml"), str(self.base / "repo/ansible/playbooks/harness.yml"),
             "-e", f"fx={self.fx}", "-e", f"k3s_config_dir={self.fx}/{{{{ inventory_hostname }}}}/rancher",
             "-e", f"ni_unit_dir={self.fx}/{{{{ inventory_hostname }}}}/systemd", *extra_args],
            cwd=self.base / "repo/ansible/playbooks", env=env, capture_output=True, text=True)
        return result.returncode, result.stdout + result.stderr

    def passes(self):
        code, out = self.run_play()
        self.assertEqual(code, 0, out[-3000:])
        return out

    def fails(self, needle=None):
        code, out = self.run_play()
        self.assertNotEqual(code, 0, out[-3000:])
        self.assertNotIn(SENTINEL, out)
        if needle:
            self.assertIn(needle, out)
        return out

    # --- tests
    def test_a_clean_cluster_and_clean_nodes_pass_and_nothing_is_written(self):
        before = self.tree_digest()
        out = self.passes()
        self.assertEqual(before, self.tree_digest(), "the fixture tree changed")
        self.assertNotIn(SENTINEL, out)
        self.assertEqual(list(self.private_tmp.iterdir()), [], "a controller directory was left behind")
        recap = [line for line in out.splitlines() if "changed=" in line]
        self.assertEqual(len(recap), 2, out[-1500:])
        self.assertTrue(all("changed=0" in line for line in recap), recap)

    def test_a_config_dropin_directory_fails(self):
        (self.fx / SERVER / "rancher" / "config.yaml.d").mkdir()
        self.fails("config.yaml.d")

    def test_an_extra_drop_in_file_fails(self):
        (self.fx / SERVER / "systemd" / "k3s.service.d" / "zz.conf").write_text("[Service]\nRestart=always\n", encoding="utf-8")
        self.fails("drop-in directory")

    def test_a_hidden_drop_in_file_fails(self):
        (self.fx / SERVER / "systemd" / "k3s.service.d" / ".zz.conf").write_text("[Service]\nRestart=always\n", encoding="utf-8")
        self.fails("drop-in directory")

    def test_a_symlinked_drop_in_file_fails(self):
        target = self.fx / "elsewhere.conf"
        target.write_text("[Service]\nRestart=always\n", encoding="utf-8")
        (self.fx / SERVER / "systemd" / "k3s.service.d" / "zz.conf").symlink_to(target)
        self.fails("drop-in directory")

    def test_a_drop_in_directory_named_like_a_conf_file_fails(self):
        (self.fx / SERVER / "systemd" / "k3s.service.d" / "zz.conf").mkdir()
        self.fails("drop-in directory")

    def test_a_changed_exec_start_fails(self):
        self.write_show(SERVER, "k3s", "server", ExecStart=exec_entry("/usr/local/bin/k3s server --node-ip 1.2.3.4"))
        self.fails("ExecStart")

    def test_an_extra_environment_name_fails_without_printing_the_token(self):
        env_file = self.fx / AGENT / "systemd" / "k3s-agent.service.env"
        env_file.write_text(env_file.read_text(encoding="utf-8") + "K3S_NODE_IP=1.2.3.4\n", encoding="utf-8")
        self.fails("environment file")

    def test_a_missing_required_environment_file_fails(self):
        unit_dir = self.fx / SERVER / "systemd"
        self.write_show(SERVER, "k3s", "server", EnvironmentFiles=f"{unit_dir}/k3s.service.env (ignore_errors=no)")
        (unit_dir / "k3s.service.env").unlink()
        self.fails("required environment file")

    def test_an_unreviewed_directive_in_the_reviewed_drop_in_fails(self):
        override = self.fx / AGENT / "systemd" / "k3s-agent.service.d" / "override.conf"
        override.write_text(override.read_text(encoding="utf-8") + "ExecStart=/bin/true\n", encoding="utf-8")
        self.fails("reviewed directive")

    def test_an_identity_flag_in_the_unit_file_fails(self):
        unit = self.fx / SERVER / "systemd" / "k3s.service"
        unit.write_text(unit.read_text(encoding="utf-8") + "ExecStartPost=/bin/true --node-ip=1.2.3.4\n", encoding="utf-8")
        self.fails("the unit file")

    def test_a_k3s_name_in_the_managers_environment_fails(self):
        (self.fx / "manager-environment.txt").write_text("Environment=LANG=C K3S_NODE_IP=1.2.3.4\n", encoding="utf-8")
        self.fails("manager default environment")

    def test_an_empty_managers_environment_passes(self):
        (self.fx / "manager-environment.txt").write_text("", encoding="utf-8")
        self.passes()

    def test_a_wrong_node_name_in_the_config_fails(self):
        config = self.fx / AGENT / "rancher" / "config.yaml"
        config.write_text(config.read_text(encoding="utf-8").replace(f"node-name: {AGENT}", "node-name: renamed"), encoding="utf-8")
        self.fails("R3")

    def test_a_node_that_is_not_ready_fails(self):
        def mutate(doc):
            doc["items"][0]["status"]["conditions"] = [{"type": "Ready", "status": "False"}]
        self.write_cluster(mutate)
        self.fails("check 9")

    def test_an_external_address_fails(self):
        def mutate(doc):
            doc["items"][1]["status"]["addresses"].append({"type": "ExternalIP", "address": "203.0.113.9"})
        self.write_cluster(mutate)
        out = self.fails("check 7")
        self.assertNotIn("203.0.113.9", out)

    def test_a_provider_id_fails(self):
        def mutate(doc):
            doc["items"][1]["spec"]["providerID"] = "x://y"
        self.write_cluster(mutate)
        self.fails("check 8")

    def test_the_uninitialized_taint_fails(self):
        def mutate(doc):
            doc["items"][1]["spec"]["taints"] = [{"key": "node.cloudprovider.kubernetes.io/uninitialized", "effect": "NoSchedule"}]
        self.write_cluster(mutate)
        self.fails("check 6")

    def test_a_missing_node_fails(self):
        def mutate(doc):
            doc["items"].pop()
        self.write_cluster(mutate)
        self.fails("check 5")

    def test_a_stale_lease_fails(self):
        self.write_cluster(lease_age=900)
        self.fails("check 10")

    def test_the_wrong_cluster_fails_before_anything_else(self):
        (self.fx / "namespace.json").write_text(
            json.dumps({"kind": "Namespace", "metadata": {"name": "kube-system", "uid": "other"}}), encoding="utf-8")
        self.fails()

    def test_a_failing_run_leaves_no_controller_directory_and_no_secret(self):
        env_file = self.fx / SERVER / "systemd" / "k3s.service.env"
        env_file.write_text(env_file.read_text(encoding="utf-8") + "K3S_NODE_IP=1.2.3.4\n", encoding="utf-8")
        out = self.fails()
        self.assertEqual(list(self.private_tmp.iterdir()), [])
        self.assertNotIn(SENTINEL, out)


if __name__ == "__main__":
    unittest.main()
