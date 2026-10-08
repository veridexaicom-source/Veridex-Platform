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

static  checks 1-3 and 14 on the k3s server and agent templates, and checks 12-13
        (and the config.yaml.d drop-in rule) on every file under ansible/.
live    checks 5-8 on a node list against the inventory, after confirming the
        kube-system UID equals verify_cluster_expected_kube_system_uid.
Check 4 (inventory addresses unique, inside the node block, VIP outside it) is
scripts/validate-inventory.py, which already runs on every PR.

Why checks 12-14: k3s flags and K3S_* environment variables override config.yaml,
Ansible play and role variables override inventory host variables, and a text match
on the template misses YAML escapes and Jinja. So identity sources are limited to
the two templates, identity variables are defined only in the register, and each
template must parse as YAML and use only reviewed keys and arguments.

Safety: the script runs no kubectl, Ansible or network call and writes nothing. The
operator pipes kubectl output in, so it holds no credentials. It prints node names
and addresses inside the register network only; any other reported address is shown
as <outside register network>, and ansible_host is never read.

Input files may be UTF-8, UTF-8 with a byte-order mark or UTF-16 (the PowerShell 5.1
redirect form). Exit codes: 0 every check passed, 1 a check failed, 2 unreadable or
malformed input.
"""

from __future__ import annotations

import argparse
import ipaddress
import json
import pathlib
import re
import sys

try:
    import yaml  # scripts/requirements-lint.txt
except ImportError:  # reported as an input error when a mode needs it
    yaml = None

REPO = pathlib.Path(__file__).resolve().parents[1]
SERVER_TEMPLATE = "ansible/roles/k3s-server/templates/config.yaml.j2"
AGENT_TEMPLATE = "ansible/roles/k3s-agent/templates/config.yaml.j2"
HOSTS_FILE = "ansible/inventory/production/hosts.yml"
GROUP_VARS_FILE = "ansible/inventory/production/group_vars/all.yml"
REGISTER_FILES = {HOSTS_FILE, GROUP_VARS_FILE}
K3S_GROUPS = ("k3s_servers", "k3s_agents")
UNINITIALIZED_TAINT = "node.cloudprovider.kubernetes.io/uninitialized"
CLOUD_PROVIDER = "cloud-provider"
DROP_IN = "config.yaml.d"
OUTSIDE = "<outside register network>"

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

# Check 14: the reviewed top-level keys and `*-arg` argument names of each template.
# A new key or argument needs a one-line edit here, which a reviewer confirms does
# not set node identity.
TOP_LEVEL_KEYS = {
    "server": {
        "cluster-init", "server", "node-name", "node-ip", "advertise-address", "write-kubeconfig-mode",
        "flannel-backend", "disable-network-policy", "disable-kube-proxy", "cluster-cidr", "service-cidr",
        "disable-cloud-controller", "disable", "tls-san", "secrets-encryption",
        "etcd-snapshot-schedule-cron", "etcd-snapshot-retention", "etcd-expose-metrics", "etcd-s3",
        "etcd-s3-endpoint", "etcd-s3-bucket", "etcd-s3-folder", "etcd-s3-access-key", "etcd-s3-secret-key",
        "kubelet-arg", "kube-apiserver-arg", "node-taint",
    },
    "agent": {"server", "node-name", "node-ip", "node-label", "kubelet-arg"},
}
ARG_NAMES = {
    "kubelet-arg": {"system-reserved", "kube-reserved", "eviction-hard", "resolv-conf"},
    "kube-apiserver-arg": {"enable-admission-plugins", "audit-policy-file", "audit-log-path",
                           "audit-log-maxage", "audit-log-maxbackup", "audit-log-maxsize"},
}
PLACEHOLDER = "JINJA"

# Check 12: places other than the two templates that can set node identity or the
# cloud-provider setting. k3s flags and K3S_* environment variables override config.yaml.
# Environment variable names are case-sensitive (and k3s_node_* Ansible variables are not
# environment variables); flag names and the cloud-provider setting are matched in any case.
IDENTITY_SOURCE = re.compile(
    r"INSTALL_K3S_EXEC|K3S_NODE_[A-Z_]+|Environment=K3S_"
    r"|(?i:--node-ip|--node-name|--node-external-ip|--hostname-override|--kubelet-arg|cloud-provider)")
# Reviewed exceptions as (path, matched text); empty because none exist today.
ALLOWED_IDENTITY_SOURCES: frozenset[tuple[str, str]] = frozenset()

# Check 13: variables defined only in the register. Ansible lets play and role
# variables override inventory host variables, so a definition elsewhere wins.
IDENTITY_VARIABLES = ("private_ip", "inventory_hostname", "ansible_host", "ansible_ssh_host")
VARIABLE_KEY = re.compile(
    r"""(?:^|[{,])\s*(?:-\s*)?["']?(%s)["']?\s*:""" % "|".join(IDENTITY_VARIABLES), re.M)
VARIABLE_ASSIGN = re.compile(r"\b(%s)\s*=(?!=)" % "|".join(IDENTITY_VARIABLES))
JINJA_TAG = re.compile(r"\{%-?\s*(\w+)", re.S)
BLOCK_OPEN = {"if", "for", "macro", "call", "filter", "block", "with", "raw"}


class InputError(Exception):
    """Unreadable or malformed input: exit 2, never a pass."""


def require_yaml() -> None:
    if yaml is None:
        raise InputError("PyYAML is required: pip install -r scripts/requirements-lint.txt")


def decode_text(data: bytes) -> str:
    """Text of a file: UTF-16 with a mark decoded, otherwise NUL bytes dropped (so
    UTF-16 without a mark and a stray NUL cannot hide text), undecodable bytes replaced."""
    if data.startswith((b"\xff\xfe", b"\xfe\xff")):
        return data.decode("utf-16", errors="replace")
    return data.replace(b"\0", b"").decode("utf-8", errors="replace")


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


def jinja_depth_at(text: str, offset: int) -> int:
    """Jinja block nesting depth (if/for/...) at a character offset."""
    depth = 0
    for match in JINJA_TAG.finditer(text):
        if match.start() >= offset:
            break
        tag = match.group(1)
        if tag in BLOCK_OPEN:
            depth += 1
        elif tag.startswith("end") and tag[3:] in BLOCK_OPEN:
            depth = max(0, depth - 1)
    return depth


def template_yaml(text: str) -> str:
    """The template as YAML text: comments, block tags removed; each expression a placeholder."""
    text = re.sub(r"\{#.*?#\}", "", text, flags=re.S)
    text = re.sub(r"\{%.*?%\}", "", text, flags=re.S)
    return re.sub(r"\{\{.*?\}\}", PLACEHOLDER, text, flags=re.S)


def parse_unique(text: str):
    """yaml.safe_load that rejects duplicate keys instead of keeping the last one."""
    class UniqueLoader(yaml.SafeLoader):
        pass

    def construct(loader, node, deep=False):
        seen = set()
        for key_node, _ in node.value:
            key = loader.construct_object(key_node, deep=deep)
            if key in seen:
                raise yaml.constructor.ConstructorError(None, None, f"duplicate key {key!r}", key_node.start_mark)
            seen.add(key)
        return yaml.SafeLoader.construct_mapping(loader, node, deep)

    UniqueLoader.add_constructor(yaml.resolver.BaseResolver.DEFAULT_MAPPING_TAG, construct)
    return yaml.load(text, Loader=UniqueLoader)


def check_structure(role: str, text: str) -> list[str]:
    """Check 14: the template parses, uses reviewed keys and arguments, and keeps its
    required keys outside Jinja blocks."""
    require_yaml()
    failures: list[str] = []
    for key in REQUIRED_KEYS[role]:
        for match in re.finditer(rf"(?m)^{re.escape(key)}:", text):
            if jinja_depth_at(text, match.start()) > 0:
                failures.append(f"check 14: {role} template: `{key}` sits inside a Jinja block")
    stripped = template_yaml(text)
    if "\\" in stripped:
        failures.append(f"check 14: {role} template contains a backslash (a YAML escape could rewrite a value)")
    try:
        document = parse_unique(stripped)
    except yaml.YAMLError as exc:
        return failures + [f"check 14: {role} template does not parse as YAML after removing Jinja: "
                           f"{str(exc).splitlines()[0]}"]
    if not isinstance(document, dict):
        return failures + [f"check 14: {role} template is not a YAML mapping"]
    for key, value in document.items():
        if key not in TOP_LEVEL_KEYS[role]:
            failures.append(f"check 14: {role} template key `{key}` is not in the reviewed key list")
        if key in ARG_NAMES:
            entries = value if isinstance(value, list) else [value]
            for entry in entries:
                name = entry.split("=", 1)[0] if isinstance(entry, str) and "=" in entry else None
                if name not in ARG_NAMES[key]:
                    failures.append(f"check 14: {role} template `{key}` entry {str(entry)!r} "
                                    f"does not start with a reviewed argument name")
        elif key.endswith("-arg"):
            failures.append(f"check 14: {role} template argument list `{key}` is not reviewed")
    return failures


def check_template(role: str, text: str) -> list[str]:
    """Checks 1-3 and 14 for one template. Returns failure messages."""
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
    return failures + check_structure(role, text)


def scan_ansible(repo: pathlib.Path) -> list[str]:
    """Checks 12 and 13 and the drop-in rule over every file under ansible/."""
    failures: list[str] = []
    root = repo / "ansible"
    if not root.is_dir():
        raise InputError("ansible/ is missing")
    templates = {SERVER_TEMPLATE, AGENT_TEMPLATE}
    for path in sorted(root.rglob("*")):
        if not path.is_file() or "__pycache__" in path.parts:
            continue
        rel = path.relative_to(repo).as_posix()
        try:
            text = decode_text(path.read_bytes())
        except OSError as exc:
            raise InputError(f"cannot read {rel}: {exc}") from exc
        for lineno, line in enumerate(text.splitlines(), 1):
            stripped = line.strip()
            if stripped.startswith(("#", "{#")):
                continue
            if DROP_IN in line:
                failures.append(f"{rel}:{lineno} mentions the k3s drop-in directory {DROP_IN}")
            if rel not in templates:
                for match in IDENTITY_SOURCE.finditer(line):
                    if (rel, match.group(0)) not in ALLOWED_IDENTITY_SOURCES:
                        failures.append(f"check 12: {rel}:{lineno} names {match.group(0)!r}, which can set node "
                                        f"identity outside the templates")
            if rel not in REGISTER_FILES:
                for match in list(VARIABLE_KEY.finditer(line)) + list(VARIABLE_ASSIGN.finditer(line)):
                    failures.append(f"check 13: {rel}:{lineno} defines `{match.group(1)}`, which only the "
                                    f"address register may define")
    return failures


def run_static(repo: pathlib.Path) -> list[str]:
    failures: list[str] = []
    for role, rel in (("server", SERVER_TEMPLATE), ("agent", AGENT_TEMPLATE)):
        try:
            text = (repo / rel).read_text(encoding="utf-8")
        except (OSError, UnicodeError) as exc:
            raise InputError(f"cannot read {rel}: {exc}") from exc
        failures += check_template(role, text)
    return failures + scan_ansible(repo)


def load_yaml(path: pathlib.Path):
    require_yaml()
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
        data = path.read_bytes()
        text = data.decode("utf-16") if data.startswith((b"\xff\xfe", b"\xfe\xff")) else data.decode("utf-8-sig")
        loaded = json.loads(text)
    except (OSError, UnicodeError, json.JSONDecodeError, RecursionError) as exc:
        raise InputError(f"cannot read {path}: {type(exc).__name__}") from exc
    if not isinstance(loaded, dict):
        raise InputError(f"{path} is not a JSON object")
    return loaded


def show(address, network: ipaddress.IPv4Network | None) -> str:
    """An address for output: only addresses inside the register network are printed."""
    try:
        if network is not None and ipaddress.ip_address(str(address)) in network:
            return str(address)
    except ValueError:
        pass
    return OUTSIDE


def check_target(namespace: dict, expected_uid) -> list[str]:
    """Wrong-cluster guard: the kube-system UID must equal the recorded one."""
    if not isinstance(expected_uid, str) or not expected_uid:
        raise InputError(f"{GROUP_VARS_FILE} has no verify_cluster_expected_kube_system_uid")
    meta = namespace.get("metadata") or {}
    if namespace.get("kind") != "Namespace" or meta.get("name") != "kube-system":
        raise InputError("--kube-system is not the kube-system Namespace object")
    if meta.get("uid") != expected_uid:
        return ["target mismatch: kube-system UID differs from the recorded value"]
    return []


def check_nodes(nodes: dict, hosts: dict[str, str], network: ipaddress.IPv4Network | None = None) -> list[str]:
    """Checks 5-8. Addresses are printed only when inside `network`."""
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
            failures.append(f"check 7: {name} InternalIP {[show(a, network) for a in internal]} "
                            f"!= inventory [{show(expected, network)}]")
        if external:
            failures.append(f"check 7: {name} reports ExternalIP ({len(external)} address(es))")
        if spec.get("providerID"):
            failures.append(f"check 8: {name} has a non-empty providerID")
    return failures


def register_network(group_vars) -> ipaddress.IPv4Network:
    cidr = group_vars.get("private_network_cidr") if isinstance(group_vars, dict) else None
    try:
        return ipaddress.IPv4Network(str(cidr))
    except ValueError as exc:
        raise InputError(f"{GROUP_VARS_FILE} has no valid private_network_cidr") from exc


def run_live(repo: pathlib.Path, kube_system: pathlib.Path, nodes: pathlib.Path) -> list[str]:
    group_vars = load_yaml(repo / GROUP_VARS_FILE)
    expected_uid = group_vars.get("verify_cluster_expected_kube_system_uid") if isinstance(group_vars, dict) else None
    mismatch = check_target(load_json(kube_system), expected_uid)
    if mismatch:
        return mismatch  # never compare nodes from an unidentified cluster
    return check_nodes(load_json(nodes), inventory_hosts(load_yaml(repo / HOSTS_FILE)),
                       register_network(group_vars))


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--repo", type=pathlib.Path, default=REPO, help=argparse.SUPPRESS)
    sub = parser.add_subparsers(dest="mode", required=True)
    sub.add_parser("static", help="check the k3s templates and ansible/ (checks 1-3, 12-14)")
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
    except (RecursionError, AttributeError, TypeError, KeyError, ValueError) as exc:
        print(f"INPUT ERROR: unexpected input shape ({type(exc).__name__})", file=sys.stderr)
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
