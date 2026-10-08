#!/usr/bin/env python3
"""Read-only node identity check for build-plan unit 11 (no cloud controller).

    python3 scripts/check-node-identity.py static
    kubectl get namespace kube-system -o json > ns.json
    kubectl get nodes -o json > nodes.json
    python3 scripts/check-node-identity.py live --kube-system ns.json --nodes nodes.json

Plan: docs/Engineering Documents/unit-11-node-identity-plan.md (D1, EG1; checks in
section 8.4). netcup has no cloud controller manager, so k3s must run with its
built-in one disabled and without the external cloud-provider setting; with that
setting every node keeps the node.cloudprovider.kubernetes.io/uninitialized taint
and nothing schedules. Node names and addresses must come only from the Ansible
inventory.

static  checks the k3s server and agent templates (checks 1-3).
live    checks a node list against the inventory (checks 5-8), after confirming the
        kube-system UID equals verify_cluster_expected_kube_system_uid.
Check 4 (inventory addresses unique, inside the node block, VIP outside it) is
scripts/validate-inventory.py, which already runs on every PR.

Safety: the script runs no kubectl, Ansible or network call and writes nothing. The
operator pipes kubectl output in, so it holds no credentials. It prints node names
and vLAN addresses only, never a public address (ansible_host is not read).

Exit codes: 0 every check passed, 1 a check failed, 2 unreadable or malformed input.
"""

from __future__ import annotations

import argparse
import json
import pathlib
import re
import sys

REPO = pathlib.Path(__file__).resolve().parents[1]
SERVER_TEMPLATE = "ansible/roles/k3s-server/templates/config.yaml.j2"
AGENT_TEMPLATE = "ansible/roles/k3s-agent/templates/config.yaml.j2"
HOSTS_FILE = "ansible/inventory/production/hosts.yml"
GROUP_VARS_FILE = "ansible/inventory/production/group_vars/all.yml"
K3S_GROUPS = ("k3s_servers", "k3s_agents")
UNINITIALIZED_TAINT = "node.cloudprovider.kubernetes.io/uninitialized"
CLOUD_PROVIDER = "cloud-provider"
DROP_IN = "config.yaml.d"

# Template key lines that must appear exactly once, with exactly this value.
REQUIRED_KEYS = {
    "server": {
        "disable-cloud-controller": r"true",
        "node-name": r"\{\{\s*inventory_hostname\s*\}\}",
        "node-ip": r"\{\{\s*private_ip\s*\}\}",
        "advertise-address": r"\{\{\s*private_ip\s*\}\}",
    },
    "agent": {
        "node-name": r"\{\{\s*inventory_hostname\s*\}\}",
        "node-ip": r"\{\{\s*private_ip\s*\}\}",
    },
}
# Names that, anywhere outside their own key line, could override node identity
# (for example a kubelet-arg "node-ip=..." or "hostname-override=...").
IDENTITY_OVERRIDES = ("node-ip", "node-name", "hostname-override", "advertise-address",
                      "node-external-ip", "bind-address", "provider-id")


class InputError(Exception):
    """Unreadable or malformed input: exit 2, never a pass."""


def strip_comments(text: str) -> list[str]:
    """Template lines without Jinja comments and full-line YAML comments.

    Inline `# ...` text is kept, so nothing can hide behind a `#` that YAML would
    read as part of a quoted value; only key values are trimmed (value_of).
    """
    text = re.sub(r"\{#.*?#\}", "", text, flags=re.S)
    return [raw.rstrip() for raw in text.splitlines() if raw.strip() and not raw.lstrip().startswith("#")]


def value_of(raw: str) -> str:
    """A key's value without an inline comment or quotes."""
    return re.split(r"\s+#", raw, maxsplit=1)[0].strip().strip("\"'")


def check_template(role: str, text: str) -> list[str]:
    """Checks 1-3 for one template. Returns failure messages."""
    failures: list[str] = []
    lines = strip_comments(text)
    for key, value in REQUIRED_KEYS[role].items():
        pattern = re.compile(rf"^{re.escape(key)}:\s*(.*?)\s*$")
        found = [value_of(m.group(1)) for line in lines if (m := pattern.match(line))]
        if len(found) != 1:
            failures.append(f"{role} template: `{key}` appears {len(found)} times, expected once")
        elif not re.fullmatch(value, found[0]):
            failures.append(f"{role} template: `{key}` is {found[0]!r}, expected {value}")
    for line in lines:
        if CLOUD_PROVIDER in line:
            failures.append(f"{role} template sets {CLOUD_PROVIDER}: {line.strip()!r}")
        if re.search(r"\{%-?\s*(include|import|from|extends)\b", line):
            failures.append(f"{role} template pulls in another template: {line.strip()!r}")
        for name in IDENTITY_OVERRIDES:
            # Only this role's own top-level required key line may name it; checked above.
            if name in line and not (line.startswith(f"{name}:") and name in REQUIRED_KEYS[role]):
                failures.append(f"{role} template sets `{name}` outside its required key: {line.strip()!r}")
    if role == "agent" and any(line.startswith("disable-cloud-controller") for line in lines):
        failures.append("agent template sets disable-cloud-controller (a server-only flag)")
    return failures


def run_static(repo: pathlib.Path) -> list[str]:
    failures: list[str] = []
    for role, rel in (("server", SERVER_TEMPLATE), ("agent", AGENT_TEMPLATE)):
        try:
            text = (repo / rel).read_text(encoding="utf-8")
        except (OSError, UnicodeError) as exc:
            raise InputError(f"cannot read {rel}: {exc}") from exc
        failures += check_template(role, text)
    # k3s also merges /etc/rancher/k3s/config.yaml.d/*.yaml, which would bypass the
    # template checks; nothing under ansible/ may write or mention one.
    for path in sorted((repo / "ansible").rglob("*")):
        if path.is_file() and DROP_IN in path.read_text(encoding="utf-8", errors="replace"):
            failures.append(f"{path.relative_to(repo).as_posix()} mentions the k3s drop-in directory {DROP_IN}")
    return failures


def load_yaml(path: pathlib.Path):
    try:
        import yaml  # scripts/requirements-lint.txt; only live mode needs it
    except ImportError as exc:
        raise InputError("PyYAML is required: pip install -r scripts/requirements-lint.txt") from exc
    try:
        with path.open(encoding="utf-8") as fh:
            return yaml.safe_load(fh)
    except (OSError, UnicodeError, yaml.YAMLError) as exc:
        raise InputError(f"cannot read {path}: {exc}") from exc


def inventory_hosts(inventory) -> dict[str, str]:
    """Map each k3s host to its private_ip. Raises InputError on a malformed inventory."""
    try:
        children = inventory["all"]["children"]
    except (TypeError, KeyError) as exc:
        raise InputError("inventory has no all.children") from exc
    hosts: dict[str, str] = {}
    for group in K3S_GROUPS:
        members = (children.get(group) or {}).get("hosts") if isinstance(children, dict) else None
        if not isinstance(members, dict) or not members:
            raise InputError(f"inventory group {group} has no hosts")
        for name, host_vars in members.items():
            ip = (host_vars or {}).get("private_ip") if isinstance(host_vars, dict) else None
            if not isinstance(ip, str) or not ip:
                raise InputError(f"inventory host {name} has no private_ip")
            if name in hosts:
                raise InputError(f"inventory host {name} is in more than one k3s group")
            hosts[str(name)] = ip
    return hosts


def load_json(path: pathlib.Path) -> dict:
    try:
        data = json.loads(path.read_text(encoding="utf-8-sig"))
    except (OSError, UnicodeError, json.JSONDecodeError) as exc:
        raise InputError(f"cannot read {path}: {exc}") from exc
    if not isinstance(data, dict):
        raise InputError(f"{path} is not a JSON object")
    return data


def check_target(namespace: dict, expected_uid) -> list[str]:
    """Wrong-cluster guard: the kube-system UID must equal the recorded one."""
    if not isinstance(expected_uid, str) or not expected_uid:
        raise InputError(f"{GROUP_VARS_FILE} has no verify_cluster_expected_kube_system_uid")
    meta = namespace.get("metadata") or {}
    if namespace.get("kind") != "Namespace" or meta.get("name") != "kube-system":
        raise InputError("--kube-system is not the kube-system Namespace object")
    if meta.get("uid") != expected_uid:
        return [f"target mismatch: kube-system UID {meta.get('uid')!r} != recorded {expected_uid!r}"]
    return []


def check_nodes(nodes: dict, hosts: dict[str, str]) -> list[str]:
    """Checks 5-8."""
    items = nodes.get("items")
    if not isinstance(items, list) or any(not isinstance(i, dict) or i.get("kind", "Node") != "Node" for i in items):
        raise InputError("--nodes is not a node list (kubectl get nodes -o json)")
    failures: list[str] = []
    names = [str((i.get("metadata") or {}).get("name")) for i in items]
    if len(set(names)) != len(names):
        failures.append("node list contains a duplicate name")
    for extra in sorted(set(names) - set(hosts)):
        failures.append(f"check 5: node {extra} is not in the inventory")
    for missing in sorted(set(hosts) - set(names)):
        failures.append(f"check 5: inventory host {missing} has no node")
    for item, name in zip(items, names):
        spec = item.get("spec") or {}
        for taint in spec.get("taints") or []:
            if isinstance(taint, dict) and taint.get("key") == UNINITIALIZED_TAINT:
                failures.append(f"check 6: {name} has taint {UNINITIALIZED_TAINT}:{taint.get('effect')}")
        addresses = (item.get("status") or {}).get("addresses") or []
        internal = [a.get("address") for a in addresses if isinstance(a, dict) and a.get("type") == "InternalIP"]
        external = [a.get("address") for a in addresses if isinstance(a, dict) and a.get("type") == "ExternalIP"]
        expected = hosts.get(name)
        if expected is not None and internal != [expected]:
            failures.append(f"check 7: {name} InternalIP {internal} != inventory [{expected}]")
        if external:
            failures.append(f"check 7: {name} reports ExternalIP ({len(external)} address(es))")
        if spec.get("providerID"):
            failures.append(f"check 8: {name} has providerID {spec.get('providerID')!r}")
    return failures


def run_live(repo: pathlib.Path, kube_system: pathlib.Path, nodes: pathlib.Path) -> list[str]:
    group_vars = load_yaml(repo / GROUP_VARS_FILE)
    expected_uid = group_vars.get("verify_cluster_expected_kube_system_uid") if isinstance(group_vars, dict) else None
    mismatch = check_target(load_json(kube_system), expected_uid)
    if mismatch:
        return mismatch  # never compare nodes from an unidentified cluster
    return check_nodes(load_json(nodes), inventory_hosts(load_yaml(repo / HOSTS_FILE)))


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--repo", type=pathlib.Path, default=REPO, help=argparse.SUPPRESS)
    sub = parser.add_subparsers(dest="mode", required=True)
    sub.add_parser("static", help="check the k3s templates (checks 1-3)")
    live = sub.add_parser("live", help="check a node list against the inventory (checks 5-8)")
    live.add_argument("--kube-system", type=pathlib.Path, required=True,
                      help="kubectl get namespace kube-system -o json")
    live.add_argument("--nodes", type=pathlib.Path, required=True, help="kubectl get nodes -o json")
    args = parser.parse_args(argv)
    try:
        if args.mode == "static":
            failures = run_static(args.repo)
        else:
            failures = run_live(args.repo, args.kube_system, args.nodes)
    except InputError as exc:
        print(f"INPUT ERROR: {exc}", file=sys.stderr)
        return 2
    for failure in failures:
        print(f"FAIL: {failure}")
    if failures:
        print(f"node identity {args.mode}: FAIL ({len(failures)} finding(s))")
        return 1
    print(f"node identity {args.mode}: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
