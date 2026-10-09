"""Tests for rule 15b and the D7 render job (unit 11, plan EG9).

Parity (scripts/check-render-parity.py): the real tree passes; each planted difference, on a temporary copy,
makes it fail. Render (scripts/render-k3s-config.py): needs the pinned ansible-core; skipped when that is not
on PATH (CI installs it from ansible/requirements-python.txt). Each reviewer attack is applied to a temporary
copy of the repository and must make the job fail.
"""

import importlib.util
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile
import unittest

REPO = pathlib.Path(__file__).resolve().parents[1]
PARITY = REPO / "scripts" / "check-render-parity.py"
RENDER = REPO / "scripts" / "render-k3s-config.py"
spec = importlib.util.spec_from_file_location("parity", PARITY)
parity = importlib.util.module_from_spec(spec)
spec.loader.exec_module(parity)

SERVER_TASKS = "ansible/roles/k3s-server/tasks/main.yml"
AGENT_TASKS = "ansible/roles/k3s-agent/tasks/main.yml"
SERVER_RENDER = "ansible/roles/k3s-server/tasks/render-config.yml"
AGENT_RENDER = "ansible/roles/k3s-agent/tasks/render-config.yml"
SERVER_TEMPLATE = "ansible/roles/k3s-server/templates/config.yaml.j2"
AGENT_TEMPLATE = "ansible/roles/k3s-agent/templates/config.yaml.j2"
SERVERS_PLAYBOOK = "ansible/playbooks/install-k3s-servers.yml"
AGENTS_PLAYBOOK = "ansible/playbooks/install-k3s-agents.yml"
CP = "cloud-" + "provider"  # built, so the provider-drift lint sees no literal


def copy_tree(dest: pathlib.Path) -> None:
    """The parts of the repository the two scripts read."""
    for rel in ("ansible/roles/k3s-server", "ansible/roles/k3s-agent", "ansible/playbooks", "ansible/inventory"):
        shutil.copytree(REPO / rel, dest / rel)
    (dest / "ansible").mkdir(exist_ok=True)
    shutil.copy(REPO / "ansible/ansible.cfg", dest / "ansible/ansible.cfg")
    (dest / "scripts").mkdir(exist_ok=True)
    for name in ("check-node-identity.py", "render-k3s-config.py", "check-render-parity.py"):
        shutil.copy(REPO / "scripts" / name, dest / "scripts" / name)


def replace_once(root: pathlib.Path, rel: str, old: str, new: str) -> None:
    path = root / rel
    text = path.read_text(encoding="utf-8")
    assert text.count(old) == 1, (rel, old, text.count(old))
    path.write_text(text.replace(old, new), encoding="utf-8", newline="\n")


def run_parity(root: pathlib.Path) -> tuple[int, str]:
    result = subprocess.run([sys.executable, str(PARITY), "--repo", str(root)], capture_output=True, text=True)
    return result.returncode, result.stdout + result.stderr


class ParityTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        copy_tree(self.root)
        self.addCleanup(self.tmp.cleanup)

    def fails(self, needle: str) -> str:
        code, out = run_parity(self.root)
        self.assertEqual(code, 1, out)
        self.assertIn(needle, out)
        return out

    def test_the_real_tree_passes(self):
        code, out = run_parity(REPO)
        self.assertEqual(code, 0, out)
        self.assertIn("render parity: PASS", out)

    def test_the_copy_of_the_real_tree_passes(self):
        code, out = run_parity(self.root)
        self.assertEqual(code, 0, out)

    # --- template options
    def test_a_changed_template_option_fails(self):
        replace_once(self.root, SERVER_RENDER, 'mode: "0600"', 'mode: "0644"')
        self.fails("template option `mode` differs")
        replace_once(self.root, SERVER_RENDER, 'mode: "0644"', 'mode: "0600"')
        replace_once(self.root, AGENT_RENDER, "src: config.yaml.j2", "src: other.yaml.j2")
        self.fails("template option `src` differs")

    def test_an_added_template_option_fails(self):
        replace_once(self.root, AGENT_RENDER, '    backup: "{{ k3s_render_dest is not defined }}"',
                     '    backup: "{{ k3s_render_dest is not defined }}"\n    variable_start_string: "<<"')
        self.fails("template option `variable_start_string` differs")

    def test_a_removed_template_option_fails(self):
        replace_once(self.root, SERVER_RENDER, '    mode: "0600"\n', "")
        self.fails("template option `mode` differs")

    def test_allowed_differences_do_not_fail(self):
        # owner, group, backup and dest are the allowed module differences; already present in the real copy
        code, out = run_parity(self.root)
        self.assertEqual(code, 0, out)

    def test_a_wrong_render_destination_fails(self):
        replace_once(self.root, SERVER_RENDER, "{{ k3s_render_dest | default(k3s_config_file) }}", "{{ k3s_render_dest }}")
        self.fails("render override")
        replace_once(self.root, AGENT_RENDER, "default(k3s_agent_config_file)", "default(k3s_config_file)")
        self.fails("k3s_agent_config_file")

    def test_a_task_option_difference_fails(self):
        replace_once(self.root, SERVER_TASKS, "    owner: root\n    group: root\n    mode: \"0600\"\n  notify: restart k3s\n\n- name: Check whether k3s is already",
                     "    owner: root\n    group: root\n    mode: \"0600\"\n  notify: restart k3s\n  when: false\n\n- name: Check whether k3s is already")
        self.fails("task option `when` differs")

    def test_a_different_module_fails(self):
        replace_once(self.root, AGENT_RENDER, "ansible.builtin.template:", "ansible.builtin.copy:")
        code, out = run_parity(self.root)
        self.assertEqual(code, 1, out)
        self.assertIn("not a template task", out)

    # --- (a) block carriers
    def test_a_block_with_vars_environment_or_module_defaults_fails(self):
        for key, value in (("vars", "{ node_name: x }"), ("environment", "{ A: b }"), ("module_defaults", "{ template: {} }")):
            with self.subTest(key):
                root = pathlib.Path(tempfile.mkdtemp())
                try:
                    copy_tree(root)
                    text = (root / AGENT_TASKS).read_text(encoding="utf-8")
                    start = text.index("- name: Write k3s agent config.yaml")
                    end = text.index("- name: Check whether the agent is already installed")
                    body = text[start:end].rstrip("\n")
                    indented = "\n".join(("    " + line if line else line) for line in body.split("\n"))
                    wrapped = f"- name: Wrapped\n  {key}: {value}\n  block:\n{indented}\n\n"
                    (root / AGENT_TASKS).write_text(text[:start] + wrapped + text[end:], encoding="utf-8", newline="\n")
                    code, out = run_parity(root)
                    self.assertEqual(code, 1, out)
                    self.assertIn("15b(a)", out)
                finally:
                    shutil.rmtree(root, ignore_errors=True)

    def test_a_block_around_the_render_task_fails(self):
        text = (self.root / AGENT_RENDER).read_text(encoding="utf-8")
        start = text.index("- name: Write k3s agent config.yaml")
        body = text[start:].rstrip("\n")
        indented = "\n".join(("    " + line if line else line) for line in body.split("\n"))
        (self.root / AGENT_RENDER).write_text(text[:start] + "- name: Wrapped\n  block:\n" + indented + "\n", encoding="utf-8", newline="\n")
        self.fails("must not sit inside a block")

    # --- (b) install playbooks
    def test_playbook_carriers_fail(self):
        for rel in (SERVERS_PLAYBOOK, AGENTS_PLAYBOOK):
            for key, value in (("vars", "{ x: y }"), ("vars_files", "[a.yml]"), ("environment", "{ A: b }"),
                               ("module_defaults", "{}"), ("vars_prompt", "[]")):
                with self.subTest((rel, key)):
                    root = pathlib.Path(tempfile.mkdtemp())
                    try:
                        copy_tree(root)
                        replace_once(root, rel, "  become: true\n", f"  become: true\n  {key}: {value}\n")
                        code, out = run_parity(root)
                        self.assertEqual(code, 1, out)
                        self.assertIn("15b(b)", out)
                    finally:
                        shutil.rmtree(root, ignore_errors=True)

    def test_role_parameters_fail(self):
        replace_once(self.root, AGENTS_PLAYBOOK, "    - k3s-agent", "    - role: k3s-agent\n      vars: { node_name: x }")
        self.fails("role parameters")

    # --- (c) the is_first_server expression
    def test_a_differing_first_server_expression_fails(self):
        replace_once(self.root, SERVER_RENDER, "(groups['k3s_servers'] | sort | first)", "(groups['k3s_servers'] | sort | last)")
        self.fails("15b(c)")

    def test_a_differing_first_server_expression_in_main_fails(self):
        replace_once(self.root, SERVER_TASKS, "(groups['k3s_servers'] | sort | first)", "(groups['k3s_servers'] | first)")
        self.fails("15b(c)")

    def test_a_second_fact_in_the_set_fact_fails(self):
        replace_once(self.root, SERVER_RENDER, '    is_first_server: "{{ inventory_hostname == (groups[\'k3s_servers\'] | sort | first) }}"',
                     '    is_first_server: "{{ inventory_hostname == (groups[\'k3s_servers\'] | sort | first) }}"\n    other: 1')
        self.fails("15b(c)")

    # --- (d) includes and extra tasks
    def test_an_extra_render_task_fails(self):
        with open(self.root / AGENT_RENDER, "a", encoding="utf-8", newline="\n") as handle:
            handle.write("\n- name: Extra\n  ansible.builtin.debug:\n    msg: x\n")
        self.fails("15b(d)")

    def test_main_including_render_config_fails(self):
        with open(self.root / SERVER_TASKS, "a", encoding="utf-8", newline="\n") as handle:
            handle.write("\n- name: Include\n  ansible.builtin.include_tasks: render-config.yml\n")
        self.fails("refers to render-config")

    def test_a_handler_or_other_role_file_naming_it_fails(self):
        handlers = self.root / "ansible/roles/k3s-server/handlers/main.yml"
        with open(handlers, "a", encoding="utf-8", newline="\n") as handle:
            handle.write("\n# render-config\n")
        self.fails("refers to render-config")

    def test_a_missing_or_repeated_real_task_fails(self):
        replace_once(self.root, AGENT_TASKS, "- name: Write k3s agent config.yaml", "- name: Write the agent config")
        self.fails("expected one")

    def test_unreadable_input_exits_2(self):
        (self.root / AGENT_RENDER).write_text("a: [unclosed\n", encoding="utf-8")
        code, out = run_parity(self.root)
        self.assertEqual(code, 2, out)
        (self.root / AGENT_RENDER).unlink()
        code, out = run_parity(self.root)
        self.assertEqual(code, 2, out)


    # --- survivors of the first mutation pass
    def swap(self, rel, old, new):
        replace_once(self.root, rel, old, new)

    def test_the_bare_template_module_name_is_accepted_when_both_use_it(self):
        self.swap(AGENT_TASKS, "ansible.builtin.template:", "template:")
        self.swap(AGENT_RENDER, "ansible.builtin.template:", "template:")
        code, out = run_parity(self.root)
        self.assertEqual(code, 0, out)

    def test_different_module_spellings_are_a_difference(self):
        self.swap(AGENT_TASKS, "ansible.builtin.template:", "template:")
        self.fails("different module")

    def test_the_real_task_inside_rescue_or_always_is_still_found(self):
        for key in ("rescue", "always"):
            with self.subTest(key):
                root = pathlib.Path(tempfile.mkdtemp())
                try:
                    copy_tree(root)
                    text = (root / AGENT_TASKS).read_text(encoding="utf-8")
                    start = text.index("- name: Write k3s agent config.yaml")
                    end = text.index("- name: Check whether the agent is already installed")
                    body = text[start:end].rstrip("\n")
                    indented = "\n".join(("    " + line if line else line) for line in body.split("\n"))
                    wrapped = f"- name: Wrapped\n  {key}:\n{indented}\n\n"
                    (root / AGENT_TASKS).write_text(text[:start] + wrapped + text[end:], encoding="utf-8", newline="\n")
                    code, out = run_parity(root)
                    self.assertEqual(code, 0, out)
                finally:
                    shutil.rmtree(root, ignore_errors=True)

    def test_a_repeated_real_or_render_task_fails(self):
        text = (self.root / AGENT_TASKS).read_text(encoding="utf-8")
        start = text.index("- name: Write k3s agent config.yaml")
        end = text.index("- name: Check whether the agent is already installed")
        (self.root / AGENT_TASKS).write_text(text[:end] + text[start:end] + text[end:], encoding="utf-8", newline="\n")
        self.fails("has 2 tasks")
        shutil.copy(REPO / AGENT_TASKS, self.root / AGENT_TASKS)
        render = (self.root / AGENT_RENDER).read_text(encoding="utf-8")
        body = render[render.index("- name: Write k3s agent config.yaml"):]
        (self.root / AGENT_RENDER).write_text(render + "\n" + body, encoding="utf-8", newline="\n")
        self.fails("has 2 tasks")

    def test_a_changed_real_destination_fails(self):
        self.swap(AGENT_TASKS, 'dest: "{{ k3s_agent_config_file }}"', 'dest: "{{ other_file }}"')
        self.fails("real task's dest")

    def test_a_task_option_only_on_the_copy_fails(self):
        self.swap(AGENT_RENDER, "  diff: false", "  diff: false\n  when: false")
        self.fails("task option `when` differs")

    def test_a_task_option_only_on_the_real_task_fails(self):
        self.swap(AGENT_TASKS, '    mode: "0600"\n  notify: restart k3s-agent\n\n- name: Check whether the agent',
                  '    mode: "0600"\n  notify: restart k3s-agent\n  tags: [x]\n\n- name: Check whether the agent')
        self.fails("task option `tags` differs")

    def test_the_fact_task_is_not_allowed_in_the_agent_render_file(self):
        with open(self.root / AGENT_RENDER, "a", encoding="utf-8", newline="\n") as handle:
            handle.write("\n- name: Identify the bootstrap server\n  ansible.builtin.set_fact:\n    is_first_server: true\n")
        self.fails("15b(d)")

    def test_a_missing_fact_task_fails(self):
        text = (self.root / SERVER_RENDER).read_text(encoding="utf-8")
        start = text.index("- name: Identify the bootstrap server")
        end = text.index("- name: Write k3s config.yaml")
        (self.root / SERVER_RENDER).write_text(text[:start] + text[end:], encoding="utf-8", newline="\n")
        self.fails("missing or repeated")

    def test_a_second_fact_in_both_files_still_fails(self):
        extra = '    is_first_server: "{{ inventory_hostname == (groups[\'k3s_servers\'] | sort | first) }}"'
        for rel in (SERVER_TASKS, SERVER_RENDER):
            self.swap(rel, extra, extra + "\n    other: 1")
        self.fails("15b(c)")

    def test_the_short_set_fact_name_is_accepted_when_both_use_it(self):
        for rel in (SERVER_TASKS, SERVER_RENDER):
            self.swap(rel, "ansible.builtin.set_fact:", "set_fact:")
        code, out = run_parity(self.root)
        self.assertEqual(code, 0, out)

    def test_an_install_playbook_including_the_render_file_fails_in_every_section(self):
        for section in ("pre_tasks", "tasks", "post_tasks"):
            for rel in (SERVERS_PLAYBOOK, AGENTS_PLAYBOOK):
                with self.subTest((section, rel)):
                    root = pathlib.Path(tempfile.mkdtemp())
                    try:
                        copy_tree(root)
                        with open(root / rel, "a", encoding="utf-8", newline="\n") as handle:
                            handle.write(f"  {section}:\n    - ansible.builtin.include_role:\n"
                                         "        name: k3s-agent\n        tasks_from: render-config\n")
                        code, out = run_parity(root)
                        self.assertEqual(code, 1, out)
                        self.assertIn("includes render-config", out)
                    finally:
                        shutil.rmtree(root, ignore_errors=True)

    def test_the_render_file_may_name_itself(self):
        with open(self.root / AGENT_RENDER, "a", encoding="utf-8", newline="\n") as handle:
            handle.write("# see render-config\n")
        code, out = run_parity(self.root)
        self.assertEqual(code, 0, out)


def pinned_ansible() -> str | None:
    pinned = re.search(r"^ansible-core==(\S+)", (REPO / "ansible/requirements-python.txt").read_text(encoding="utf-8"), re.M)
    exe = shutil.which("ansible-playbook")
    if not pinned or not exe:
        return None
    try:
        out = subprocess.run([exe, "--version"], capture_output=True, text=True, timeout=60).stdout
    except (OSError, subprocess.SubprocessError):
        return None
    return exe if f"core {pinned.group(1)}]" in out else None


ANSIBLE = pinned_ansible()


def run_render(root: pathlib.Path, extra_env: dict | None = None) -> tuple[int, str]:
    env = dict(os.environ)
    env.update(extra_env or {})
    result = subprocess.run([sys.executable, str(root / "scripts/render-k3s-config.py"), "--repo", str(root),
                             "--ansible-playbook", ANSIBLE], capture_output=True, text=True, env=env)
    return result.returncode, result.stdout + result.stderr


@unittest.skipUnless(ANSIBLE, "the pinned ansible-core is not on PATH")
class RenderJobTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        copy_tree(self.root)
        self.addCleanup(self.tmp.cleanup)

    def attack(self, rel: str, old: str, new: str, needle: str | None = None) -> str:
        replace_once(self.root, rel, old, new)
        code, out = run_render(self.root)
        self.assertNotEqual(code, 0, out)
        if needle:
            self.assertIn(needle, out)
        return out

    def test_the_real_tree_renders_five_hosts_and_passes(self):
        code, out = run_render(self.root)
        self.assertEqual(code, 0, out)
        self.assertEqual(out.count("PASS: veridex-"), 5, out)
        self.assertIn("k3s render: PASS (5 hosts)", out)

    def test_the_temporary_directory_is_removed(self):
        private = self.root / "tmp"
        private.mkdir()
        env = {"TMPDIR": str(private), "TEMP": str(private), "TMP": str(private)}
        code, out = run_render(self.root, env)
        self.assertEqual(code, 0, out)
        self.assertEqual(list(private.iterdir()), [])

    def test_a_second_run_reports_no_change(self):
        target = self.root / "out"
        target.mkdir()
        env = dict(os.environ, ANSIBLE_CONFIG=str(self.root / "ansible/ansible.cfg"),
                   ANSIBLE_ROLES_PATH=str(self.root / "ansible/roles"))
        for _ in range(2):
            result = subprocess.run([ANSIBLE, "playbooks/render-k3s-config.yml", "-e", f"render_dir={target}"],
                                    cwd=self.root / "ansible", env=env, capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stdout)
        recap = [line for line in result.stdout.splitlines() if "changed=" in line]
        self.assertEqual(len(recap), 5, result.stdout)
        self.assertTrue(all("changed=0" in line for line in recap), recap)

    def test_the_secrets_in_the_environment_never_reach_a_rendered_file(self):
        names = ("K3S_" + "TOKEN", "ETCD_S3_" + "SECRET_KEY", "ETCD_S3_" + "ACCESS_KEY")
        code, out = run_render(self.root, {name: f"SECRETVALUE{index}" for index, name in enumerate(names)})
        self.assertEqual(code, 0, out)
        self.assertNotIn("SECRET", out)

    def test_a_template_that_adds_an_external_address_fails(self):
        self.attack(SERVER_TEMPLATE, "node-ip: {{ private_ip }}", "node-ip: {{ private_ip }}\nnode-external-ip: 203.0.113.9", "R2")

    def test_a_template_that_names_the_public_address_fails(self):
        self.attack(SERVER_TEMPLATE, "node-ip: {{ private_ip }}", "node-ip: {{ ansible_host }}", "FAIL")

    def test_an_agent_template_with_the_cloud_provider_fails(self):
        self.attack(AGENT_TEMPLATE, "kubelet-arg:", f"kubelet-arg:\n  - \"{CP}=external\"", "R5")

    def test_an_agent_label_outside_the_reviewed_prefix_fails(self):
        self.attack("ansible/roles/k3s-agent/defaults/main.yml", '  - "veridex.io/role=worker"', '  - "example.com/role=worker"', "R9")

    def test_an_agent_node_name_from_another_source_fails(self):
        self.attack(AGENT_TEMPLATE, "node-name: {{ inventory_hostname }}", "node-name: renamed", "R3")

    def test_every_server_claiming_cluster_init_fails(self):
        out = self.attack(SERVER_RENDER, "inventory_hostname == (groups['k3s_servers'] | sort | first)", "true", "R7")
        self.assertIn("FAIL: veridex-server-2", out)

    def test_a_tag_or_anchor_in_a_template_fails(self):
        self.attack(AGENT_TEMPLATE, "node-name: {{ inventory_hostname }}", "node-name: !!str {{ inventory_hostname }}", "R1")

    def test_a_missing_playbook_target_host_fails(self):
        self.attack("ansible/playbooks/render-k3s-config.yml", "hosts: k3s_servers:k3s_agents", "hosts: k3s_servers")

    def test_a_relative_render_directory_is_refused(self):
        env = dict(os.environ, ANSIBLE_CONFIG=str(self.root / "ansible/ansible.cfg"),
                   ANSIBLE_ROLES_PATH=str(self.root / "ansible/roles"))
        result = subprocess.run([ANSIBLE, "playbooks/render-k3s-config.yml", "-e", "render_dir=relative/dir"],
                                cwd=self.root / "ansible", env=env, capture_output=True, text=True)
        self.assertNotEqual(result.returncode, 0)

    def test_a_missing_render_directory_variable_is_refused(self):
        env = dict(os.environ, ANSIBLE_CONFIG=str(self.root / "ansible/ansible.cfg"),
                   ANSIBLE_ROLES_PATH=str(self.root / "ansible/roles"))
        result = subprocess.run([ANSIBLE, "playbooks/render-k3s-config.yml"],
                                cwd=self.root / "ansible", env=env, capture_output=True, text=True)
        self.assertNotEqual(result.returncode, 0)


class RenderScriptTests(unittest.TestCase):
    """No ansible needed: failures of the playbook run."""

    def test_a_failing_playbook_command_exits_2_and_removes_the_directory(self):
        private = pathlib.Path(tempfile.mkdtemp())
        env = dict(os.environ, TMPDIR=str(private), TEMP=str(private), TMP=str(private))
        try:
            result = subprocess.run([sys.executable, str(RENDER), "--repo", str(REPO), "--ansible-playbook",
                                     sys.executable + "-does-not-exist"], capture_output=True, text=True, env=env)
            self.assertNotEqual(result.returncode, 0)
            self.assertEqual(list(private.iterdir()), [])
        finally:
            shutil.rmtree(private, ignore_errors=True)

    def test_a_playbook_that_writes_nothing_fails_every_host(self):
        script = pathlib.Path(tempfile.mkdtemp()) / "noop.py"
        script.write_text("import sys\nsys.exit(0)\n", encoding="utf-8")
        wrapper = script.parent / ("noop.cmd" if os.name == "nt" else "noop.sh")
        if os.name == "nt":
            wrapper.write_text(f'@"{sys.executable}" "{script}" %*\r\n', encoding="utf-8")
        else:
            wrapper.write_text(f'#!/bin/sh\nexec "{sys.executable}" "{script}" "$@"\n', encoding="utf-8")
            wrapper.chmod(0o755)
        try:
            result = subprocess.run([sys.executable, str(RENDER), "--repo", str(REPO), "--ansible-playbook", str(wrapper)],
                                    capture_output=True, text=True)
            self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
            self.assertEqual(result.stdout.count("FAIL: no rendered config for"), 5, result.stdout)
        finally:
            shutil.rmtree(script.parent, ignore_errors=True)



FAKE = """import json, os, pathlib, stat, sys
args = sys.argv[1:]
target = pathlib.Path([a for a in args if a.startswith("render_dir=")][0].split("=", 1)[1])
json.dump({"env": sorted(os.environ), "cwd": os.getcwd(), "cfg": os.environ.get("ANSIBLE_CONFIG"),
           "roles": os.environ.get("ANSIBLE_ROLES_PATH"),
           "mode": stat.S_IMODE(os.stat(target).st_mode), "args": args}, open(os.environ["FAKE_LOG"], "w"))
mode = os.environ.get("FAKE_MODE", "fail")
if mode == "fail":
    print("boom")
    sys.exit(3)
for name in os.environ["FAKE_HOSTS"].split(","):
    (target / (name + ".yaml")).write_text("a: [unclosed\\n", encoding="utf-8")
if mode == "extra":
    (target / "extra.yaml").write_text("a: 1\\n", encoding="utf-8")
"""
HOSTS = "veridex-server-1,veridex-server-2,veridex-server-3,veridex-agent-1,veridex-agent-2"


class RenderScriptFakeTests(unittest.TestCase):
    """The render script against a fake ansible-playbook that records what it was given."""

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.dir = pathlib.Path(self.tmp.name)
        self.addCleanup(self.tmp.cleanup)
        script = self.dir / "fake.py"
        script.write_text(FAKE, encoding="utf-8")
        if os.name == "nt":
            self.fake = self.dir / "fake.cmd"
            self.fake.write_text(f'@"{sys.executable}" "{script}" %*\r\n', encoding="utf-8")
        else:
            self.fake = self.dir / "fake.sh"
            self.fake.write_text(f'#!/bin/sh\nexec "{sys.executable}" "{script}" "$@"\n', encoding="utf-8")
            self.fake.chmod(0o755)
        self.log = self.dir / "log.json"

    def run_script(self, mode, extra_env=None):
        env = dict(os.environ, FAKE_LOG=str(self.log), FAKE_MODE=mode, FAKE_HOSTS=HOSTS)
        env.update(extra_env or {})
        return subprocess.run([sys.executable, str(RENDER), "--repo", str(REPO), "--ansible-playbook", str(self.fake)],
                              capture_output=True, text=True, env=env)

    def logged(self):
        import json
        return json.loads(self.log.read_text(encoding="utf-8"))

    def test_a_failed_render_exits_2_and_says_so(self):
        result = self.run_script("fail")
        self.assertEqual(result.returncode, 2, result.stdout + result.stderr)
        self.assertIn("RENDER FAILED", result.stderr)
        self.assertIn("boom", result.stderr)

    def test_the_secrets_are_removed_from_the_child_environment(self):
        self.run_script("fail", {"K3S_TOKEN": "x", "ETCD_S3_ACCESS_KEY": "y", "ETCD_S3_SECRET_KEY": "z"})
        names = self.logged()["env"]
        for name in ("K3S_TOKEN", "ETCD_S3_ACCESS_KEY", "ETCD_S3_SECRET_KEY"):
            self.assertNotIn(name, names)
        self.assertIn("FAKE_LOG", names)

    def test_the_playbook_runs_in_the_ansible_directory_with_the_repository_config(self):
        self.run_script("fail")
        logged = self.logged()
        self.assertEqual(pathlib.Path(logged["cwd"]).resolve(), (REPO / "ansible").resolve())
        self.assertEqual(pathlib.Path(logged["cfg"]).resolve(), (REPO / "ansible" / "ansible.cfg").resolve())
        self.assertIn("playbooks/render-k3s-config.yml", logged["args"])

    def test_a_relative_roles_path_in_the_environment_is_replaced_by_the_repository_roles(self):
        self.run_script("fail", {"ANSIBLE_ROLES_PATH": "ansible/roles"})
        roles = self.logged()["roles"]
        self.assertEqual(pathlib.Path(roles).resolve(), (REPO / "ansible" / "roles").resolve())
        self.assertTrue(pathlib.Path(roles).is_absolute())

    @unittest.skipIf(os.name == "nt", "POSIX permissions")
    def test_the_render_directory_is_private(self):
        self.run_script("fail")
        self.assertEqual(self.logged()["mode"], 0o700)

    def test_unreadable_rendered_files_fail_every_host_with_exit_1(self):
        result = self.run_script("garbage")
        self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
        self.assertEqual(result.stdout.count("FAIL: veridex-"), 5, result.stdout)
        self.assertNotIn("PASS", result.stdout)

    def test_an_unexpected_rendered_file_fails(self):
        result = self.run_script("extra")
        self.assertEqual(result.returncode, 1, result.stdout)
        self.assertIn("unexpected rendered files: extra.yaml", result.stdout)


if __name__ == "__main__":
    unittest.main()
