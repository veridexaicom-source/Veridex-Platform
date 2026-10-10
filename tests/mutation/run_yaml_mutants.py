#!/usr/bin/env python3
"""Mutation runner for an Ansible task file (unit 11 D9): applies each mutant to a copy of the repository and
runs one unit-test module there. A mutant is KILLED when the tests fail. `run_mutants.py` compiles its target
as Python, so it cannot mutate YAML; this runner does the same job for the D9 task file.

    python3 tests/mutation/run_yaml_mutants.py [--jobs N]     (needs the pinned ansible-core on PATH)

Exit 0 when every mutant is killed and none is stale.
"""

import argparse
import concurrent.futures
import pathlib
import shutil
import subprocess
import sys
import tempfile

REPO = pathlib.Path(__file__).resolve().parents[2]
TARGET = "ansible/roles/verify-cluster/tasks/node-identity.yml"
TESTS = "tests.test_verify_node_identity"
COPY = ("ansible/roles", "ansible/inventory", "ansible/playbooks", "ansible/requirements-python.txt",
        "ansible/ansible.cfg", "scripts/check-node-identity.py", "tests/test_verify_node_identity.py")

MUTANTS = [
    ("config.yaml.d presence ignored", "+ ([] if _ni_config_d.stat.exists else ['--config-dir-absent'])", "+ ['--config-dir-absent']"),
    ("config.yaml.d always reported present", "+ ([] if _ni_config_d.stat.exists else ['--config-dir-absent'])", "+ []"),
    ("reviewed drop-in not passed", "+ (['--dropin=override.conf=' ~ _ni_dir.path ~ '/override.conf'] if _ni_override is not skipped else [])", "+ []"),
    ("environment files not passed", "+ (_ni_env_paths | zip(_ni_env_locals) | map('join', '=') | map('regex_replace', '^', '--env-file=') | list) }}", "+ []) }}"),
    ("environment file regex loses the slash", "regex_findall('(/\\\\S+) \\\\(ignore_errors=(?:yes|no)\\\\)')", "regex_findall('(\\\\S+) \\\\(ignore_errors=(?:yes|no)\\\\)')"),
    ("leases not passed to the checker", "          - --leases\n          - \"{{ _ni_live_dir.path }}/leases.json\"\n          - --now\n          - \"{{ ansible_facts['date_time']['epoch'] }}\"\n", ""),
    ("unit file not passed", "'--unit', _ni_dir.path ~ '/unit.service',\n", ""),
    ("drop-in listing not passed", "'--dropin-dir-listing', _ni_dir.path ~ '/listing.txt']", "]"),
    ("manager environment not appended", "_ni_show_unit.stdout ~ nl ~ 'DefaultEnvironment=' ~ (_ni_show_manager.stdout | regex_replace('^Environment=', '') | trim) ~ nl", "_ni_show_unit.stdout ~ nl ~ 'DefaultEnvironment=' ~ nl"),
    ("manager property read is the old one", "          - --property=Environment\n      register: _ni_show_manager", "          - --property=DefaultEnvironment\n      register: _ni_show_manager"),
    ("node name taken from the wrong variable", "'--node-name', inventory_hostname,", "'--node-name', 'veridex-server-1',"),
    ("node address taken from the wrong variable", "'--node-ip', private_ip,", "'--node-ip', '127.0.0.1',"),
    ("role fixed to server", "ni_role: \"{{ 'server' if inventory_hostname in groups['k3s_servers'] else 'agent' }}\"", "ni_role: server"),
    ("unit fixed to the server unit", "ni_unit: \"{{ 'k3s' if inventory_hostname in groups['k3s_servers'] else 'k3s-agent' }}\"", "ni_unit: k3s"),
    ("hidden files not listed", "        hidden: true\n", ""),
    ("directories not listed", "        file_type: any\n", "        file_type: file\n"),
    ("namespace read from a different command", "cmd: k3s kubectl get namespace kube-system -o json", "cmd: k3s kubectl get nodes -o json"),
    ("leases read from a different command", "cmd: k3s kubectl -n kube-node-lease get leases -o json", "cmd: k3s kubectl get nodes -o json"),
    ("the node list is not the one handed over", "name: nodes.json, content: \"{{ _g4_nodes.stdout }}\"", "name: nodes.json, content: \"{{ _ni_leases.stdout }}\""),
    ("the controller directory is left behind", "        path: \"{{ _ni_dir.path }}\"\n        state: absent", "        path: \"{{ _ni_dir.path }}\"\n        state: directory"),
]


# Removed as equivalent: `manager environment key not renamed` only leaves an `Environment=` prefix in front of the
# value handed to the checker, which scans the value for K3S_* names alone; a stray prefix can neither hide nor add one.


def run_one(args):
    index, (name, old, new) = args
    original = (REPO / TARGET).read_text(encoding="utf-8")
    if original.count(old) != 1:
        return name, f"STALE (anchor occurs {original.count(old)} times)"
    work = pathlib.Path(tempfile.mkdtemp(prefix=f"ymut{index}-"))
    try:
        for rel in COPY:
            source = REPO / rel
            target = work / rel
            target.parent.mkdir(parents=True, exist_ok=True)
            if source.is_dir():
                shutil.copytree(source, target)
            else:
                shutil.copy(source, target)
        (work / "tests/__init__.py").write_text("", encoding="utf-8")
        (work / TARGET).write_text(original.replace(old, new, 1), encoding="utf-8", newline="\n")
        result = subprocess.run([sys.executable, "-m", "unittest", TESTS], cwd=work, capture_output=True, text=True, timeout=900)
        return name, "SURVIVED" if result.returncode == 0 else "KILLED"
    except subprocess.TimeoutExpired:
        return name, "TIMEOUT"
    finally:
        shutil.rmtree(work, ignore_errors=True)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--jobs", type=int, default=4)
    parser.add_argument("--only", action="append", help="run only mutants whose name contains this text (repeatable)")
    args = parser.parse_args()
    names = [name for name, _, _ in MUTANTS]
    if len(set(names)) != len(names):
        raise SystemExit("duplicate mutant names")
    chosen = [(i, m) for i, m in enumerate(MUTANTS) if not args.only or any(text in m[0] for text in args.only)]
    if not chosen:
        raise SystemExit("no mutant matches --only")
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.jobs) as pool:
        results = list(pool.map(run_one, chosen))
    for name, verdict in results:
        print(f"{verdict:9} {name}")
    killed = sum(1 for _, v in results if v == "KILLED")
    print(f"mutants: {len(results)}  killed: {killed}  not killed: {len(results) - killed}")
    return 0 if killed == len(results) else 1


if __name__ == "__main__":
    sys.exit(main())
