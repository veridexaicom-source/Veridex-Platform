"""Mutants for scripts/render-k3s-config.py (unit 11 D7, plan EG9).

Run (needs the pinned ansible-core on PATH): python3 tests/mutation/run_mutants.py render_k3s_config
"""

TARGET = "scripts/render-k3s-config.py"
TESTS = ["tests/test_render_config_parity.py"]

MUTANTS = [
    ("secrets: K3S_TOKEN kept", 'SECRET_ENV = ("K3S_TOKEN", "ETCD_S3_ACCESS_KEY", "ETCD_S3_SECRET_KEY")', 'SECRET_ENV = ("ETCD_S3_ACCESS_KEY", "ETCD_S3_SECRET_KEY")'),
    ("secrets: access key kept", 'SECRET_ENV = ("K3S_TOKEN", "ETCD_S3_ACCESS_KEY", "ETCD_S3_SECRET_KEY")', 'SECRET_ENV = ("K3S_TOKEN", "ETCD_S3_SECRET_KEY")'),
    ("secrets: secret key kept", 'SECRET_ENV = ("K3S_TOKEN", "ETCD_S3_ACCESS_KEY", "ETCD_S3_SECRET_KEY")', 'SECRET_ENV = ("K3S_TOKEN", "ETCD_S3_ACCESS_KEY")'),
    ("secrets: environment not filtered", "env = {key: value for key, value in os.environ.items() if key not in SECRET_ENV}", "env = dict(os.environ)"),
    ("render: roles path left to the environment", '    env["ANSIBLE_ROLES_PATH"] = str(repo / "ansible" / "roles")', "    pass"),
    ("render: ansible config not set", '    env["ANSIBLE_CONFIG"] = str(repo / "ansible" / "ansible.cfg")', "    pass"),
    ("render: runs in the repo root", 'cwd=repo / "ansible", env=env', "cwd=repo, env=env"),
    ("render: failure tolerated", "    if result.returncode != 0:\n        print(\"RENDER FAILED", "    if False:\n        print(\"RENDER FAILED"),
    ("main: render failure ignored", "        if render(repo, args.ansible_playbook, target) != 0:\n            return 2", "        if render(repo, args.ansible_playbook, target) != 0:\n            pass"),
    ("main: render failure exits 1", "        if render(repo, args.ansible_playbook, target) != 0:\n            return 2", "        if render(repo, args.ansible_playbook, target) != 0:\n            return 1"),
    ("main: missing file tolerated", "            if not path.is_file():\n                print(f\"FAIL: no rendered config for {name}\")\n                failed += 1\n                continue", "            if not path.is_file():\n                continue"),
    ("main: checker failure ignored", "            if checker.returncode != 0:\n                failed += 1", "            if checker.returncode != 0:\n                pass"),
    ("main: checker input error passes", "            if checker.returncode != 0:", "            if checker.returncode == 1:"),
    ("main: wrong role passed to the checker", '"--role", role, "--node-name", name, "--node-ip", ip', '"--role", "server", "--node-name", name, "--node-ip", ip'),
    ("main: wrong address passed to the checker", '"--node-name", name, "--node-ip", ip, "--file", str(path)', '"--node-name", name, "--node-ip", "192.0.2.1", "--file", str(path)'),
    ("main: unexpected files tolerated", "        if extra:\n            print", "        if False:\n            print"),
    ("main: failures exit 0", "        return 1 if failed else 0", "        return 0"),
    ("main: directory not removed", "        shutil.rmtree(target, ignore_errors=True)", "        pass"),
    ("inventory: agents not rendered", 'for group, role in (("k3s_servers", "server"), ("k3s_agents", "agent")):', 'for group, role in (("k3s_servers", "server"),):'),
    ("inventory: servers not rendered", 'for group, role in (("k3s_servers", "server"), ("k3s_agents", "agent")):', 'for group, role in (("k3s_agents", "agent"),):'),
]
# Removed as equivalent: tempfile.mkdtemp already creates the directory with mode 0700, so the explicit
# chmod changes nothing; a test still pins 0700.
