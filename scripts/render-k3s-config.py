#!/usr/bin/env python3
"""Render every k3s node's config.yaml on the controller and judge each with check-node-identity.py (unit 11 D7).

    python3 scripts/render-k3s-config.py [--repo PATH] [--ansible-playbook PATH]

Runs ansible/playbooks/render-k3s-config.yml (connection local, no facts, no host contacted) into a private
temporary directory, then runs `check-node-identity.py rendered` on the file of each inventory host. The
directory is removed on exit. Secrets the role defaults read from the environment (K3S_TOKEN and the etcd S3
keys) are removed from the child environment, so no rendered file holds one.

Exit codes: 0 every host passed; 1 a host failed or a file is missing; 2 the render itself failed.
"""

import argparse
import os
import pathlib
import shutil
import subprocess
import sys
import tempfile

import yaml

REPO = pathlib.Path(__file__).resolve().parents[1]
HOSTS_FILE = "ansible/inventory/production/hosts.yml"
PLAYBOOK = "playbooks/render-k3s-config.yml"
SECRET_ENV = ("K3S_TOKEN", "ETCD_S3_ACCESS_KEY", "ETCD_S3_SECRET_KEY")


def inventory_hosts(repo: pathlib.Path) -> list[tuple[str, str, str]]:
    document = yaml.safe_load((repo / HOSTS_FILE).read_text(encoding="utf-8"))
    children = document["all"]["children"]
    hosts = []
    for group, role in (("k3s_servers", "server"), ("k3s_agents", "agent")):
        for name, values in sorted(children[group]["hosts"].items()):
            hosts.append((name, role, str(values["private_ip"])))
    return hosts


def render(repo: pathlib.Path, ansible_playbook: str, target: pathlib.Path) -> int:
    env = {key: value for key, value in os.environ.items() if key not in SECRET_ENV}
    env["ANSIBLE_CONFIG"] = str(repo / "ansible" / "ansible.cfg")
    env["ANSIBLE_ROLES_PATH"] = str(repo / "ansible" / "roles")  # CI sets a relative one that breaks under cwd=ansible/
    env["ANSIBLE_NOCOLOR"] = "1"
    result = subprocess.run(
        [ansible_playbook, PLAYBOOK, "-e", f"render_dir={target}"],
        cwd=repo / "ansible", env=env, capture_output=True, text=True, check=False)
    if result.returncode != 0:
        print("RENDER FAILED: ansible-playbook exited", result.returncode, file=sys.stderr)
        print("\n".join(result.stdout.splitlines()[-25:]), file=sys.stderr)
        print("\n".join(result.stderr.splitlines()[-10:]), file=sys.stderr)
    return result.returncode


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--repo", type=pathlib.Path, default=REPO)
    parser.add_argument("--ansible-playbook", default="ansible-playbook")
    args = parser.parse_args(argv)
    repo = args.repo.resolve()
    hosts = inventory_hosts(repo)
    target = pathlib.Path(tempfile.mkdtemp(prefix="k3s-render-"))
    try:
        target.chmod(0o700)
        if render(repo, args.ansible_playbook, target) != 0:
            return 2
        failed = 0
        for name, role, ip in hosts:
            path = target / f"{name}.yaml"
            if not path.is_file():
                print(f"FAIL: no rendered config for {name}")
                failed += 1
                continue
            checker = subprocess.run(
                [sys.executable, str(repo / "scripts" / "check-node-identity.py"), "--repo", str(repo), "rendered",
                 "--role", role, "--node-name", name, "--node-ip", ip, "--file", str(path)],
                capture_output=True, text=True, check=False)
            if checker.returncode != 0:
                failed += 1
                print(f"FAIL: {name} ({role})")
                print(checker.stdout.rstrip())
                print(checker.stderr.rstrip(), file=sys.stderr)
            else:
                print(f"PASS: {name} ({role})")
        extra = sorted(p.name for p in target.iterdir() if p.name not in {f"{n}.yaml" for n, _, _ in hosts})
        if extra:
            print(f"FAIL: unexpected rendered files: {', '.join(extra)}")
            failed += 1
        print(f"k3s render: {'FAIL' if failed else 'PASS'} ({len(hosts)} hosts)")
        return 1 if failed else 0
    finally:
        shutil.rmtree(target, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
