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

static  checks 1-3 and 14 on the k3s server and agent templates (read with Jinja's own
        lexer), and checks 12-13 (and the config.yaml.d drop-in rule) on every file
        under ansible/.
live    checks 5-8 on a node list against the inventory, after confirming the
        kube-system UID equals verify_cluster_expected_kube_system_uid.
rendered  rules R1-R7, R9, R10 on one rendered k3s config for one node (D6):
        python3 scripts/check-node-identity.py rendered --role server --node-name N --node-ip A --file config.yaml
host    rule R8 and the rendered rules on the files of one node: config.yaml, the absence of
        config.yaml.d, the unit, its drop-ins and environment files, and `systemctl show` text,
        all given as files or standard input (D6; the checker never runs a command).
Check 4 (inventory addresses unique, inside the node block, VIP outside it) is
scripts/validate-inventory.py, which already runs on every PR.

Why checks 12-14: k3s flags and K3S_* environment variables override config.yaml,
Ansible play and role variables override inventory host variables, and a text match
on a template misses YAML escapes and Jinja. So identity sources are an allowlist,
identity variables are defined only in the register, and each template is read with
the real Jinja lexer, may use only if/for tags, must parse as YAML and may use only
reviewed keys and arguments.

Safety: the script runs no kubectl, Ansible or network call and writes nothing. The
operator pipes kubectl output in, so it holds no credentials. It prints node names
(shortened, with repr) and addresses inside the register network only; any other
reported address is shown as <outside register network>, and ansible_host is never read.

Input files may be UTF-8, UTF-8 with a byte-order mark or UTF-16 (the PowerShell 5.1
redirect form). Exit codes: 0 every check passed, 1 a check failed, 2 unreadable or
malformed input (including duplicate JSON keys).
"""

from __future__ import annotations

import argparse
import datetime
import ipaddress
import json
import pathlib
import re
import sys

try:
    import yaml  # scripts/requirements-lint.txt
except ImportError:  # reported as an input error when a mode needs it
    yaml = None
try:
    import jinja2  # scripts/requirements-lint.txt
    import jinja2.meta
except ImportError:  # reported as an input error when a mode needs it
    jinja2 = None

REPO = pathlib.Path(__file__).resolve().parents[1]
SERVER_TEMPLATE = "ansible/roles/k3s-server/templates/config.yaml.j2"
AGENT_TEMPLATE = "ansible/roles/k3s-agent/templates/config.yaml.j2"
HOSTS_FILE = "ansible/inventory/production/hosts.yml"
GROUP_VARS_FILE = "ansible/inventory/production/group_vars/all.yml"
REGISTER_FILES = {HOSTS_FILE, GROUP_VARS_FILE}
TEMPLATES = frozenset({SERVER_TEMPLATE, AGENT_TEMPLATE})
K3S_GROUPS = ("k3s_servers", "k3s_agents")
UNINITIALIZED_TAINT = "node.cloudprovider.kubernetes.io/uninitialized"
CLOUD_PROVIDER = "cloud-provider"
DROP_IN = "config.yaml.d"
OUTSIDE = "<outside register network>"
NAME_LIMIT = 80

# Template key lines that must appear exactly once, outside any block, with exactly this value.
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
# The only Jinja tags the templates may use, and how they nest.
ALLOWED_TAGS = frozenset({"if", "elif", "else", "endif", "for", "endfor"})
INCLUDE_TAGS = frozenset({"include", "import", "from", "extends"})
# T3-1: the only `{{ }}` expressions the two templates may contain (whitespace collapsed). An
# expression is rendered, so a format filter or a concatenation could emit a newline and add a key
# that no source-text check can see. A new expression needs a one-line edit here.
ALLOWED_EXPRESSIONS = frozenset({
    "'true' if is_first_server else 'false'",
    "hostvars[groups['k3s_servers'] | sort | first].private_ip",
    "ansible_host", "api_port", "etcd_s3_access_key", "etcd_s3_bucket", "etcd_s3_endpoint",
    "etcd_s3_folder", "etcd_s3_secret_key", "inventory_hostname", "k3s_agent_join_url",
    "k3s_agent_kubelet_eviction_hard", "k3s_agent_kubelet_kube_reserved",
    "k3s_agent_kubelet_system_reserved", "k3s_audit_log_dir", "k3s_audit_log_maxage",
    "k3s_audit_log_maxbackup", "k3s_audit_log_maxsize", "k3s_cluster_cidr", "k3s_config_dir",
    "k3s_control_plane_taint", "k3s_etcd_snapshot_cron", "k3s_etcd_snapshot_retention",
    "k3s_flannel_backend", "k3s_kubelet_eviction_hard", "k3s_kubelet_kube_reserved",
    "k3s_kubelet_system_reserved", "k3s_service_cidr", "kubelet_resolv_conf_path", "label",
    "private_ip", "san",
})
# T3-2: every variable a template uses (and every variable those definitions use) may be defined
# only as a plain value of these characters, or as one of these reviewed Jinja strings. A newline,
# quote, backslash, `#`, `|` or leading `*`/`&`/`!` in a value could add a key, an argument or a
# block scalar to the rendered config.
SAFE_VALUE = re.compile(r"[A-Za-z0-9_/][A-Za-z0-9_./:,=<>%@+* \-]*")
ALLOWED_VALUE_EXPRESSIONS = frozenset({
    "{{ kubevip_vip }}",
    "https://{{ k3s_api_vip }}:{{ api_port }}",
    "{{ lookup('env', 'ETCD_S3_ACCESS_KEY') | default('', true) }}",
    "{{ lookup('env', 'ETCD_S3_SECRET_KEY') | default('', true) }}",
    "{{ inventory_hostname == (groups['k3s_servers'] | sort | first) }}",
})
JINJA_BUILTINS = frozenset({"groups", "hostvars", "lookup"})
# T3-3: a `#jinja2:` header (or a jinja2_* ansible.cfg key) changes the delimiters Ansible renders
# with, so the template this checker lexes is not the one Ansible renders.
JINJA_HEADER = re.compile(r"^\s*#\s*jinja2\s*:|^\s*jinja2_\w+\s*[=:]", re.I | re.M)
JINJA_CONCAT = re.compile(r"\{[{%][^}]*~")
CONFIG_SPLICE = re.compile(r"config\.yaml\s*(?:\{\{|\{%|~)", re.I)
ENV_KEY = re.compile(r"[A-Za-z_][A-Za-z0-9_]*")

# Check 12 (an allowlist): upper-case K3S_* / INSTALL_K3S_* names must be one of these; k3s flags
# and these variables override config.yaml. (Lower-case k3s_* names are Ansible variables, and
# environment variable names are case-sensitive, so they are not environment sources.)
ALLOWED_K3S_NAMES = frozenset({"K3S_TOKEN", "K3S_URL", "INSTALL_K3S_VERSION", "INSTALL_K3S_SKIP_START"})
K3S_NAME = re.compile(r"\b(?:INSTALL_)?K3S_[A-Z0-9_]+\b")
# Lines that start k3s with arguments or change how its unit starts must be reviewed lines.
EXEC_LINE = re.compile(
    r"\|\s*(?:sudo\s+)?(?:ba|da|z|k)?sh\b|\b(?:ba|da|z)?sh\s+-s\b"
    r"|\bExecStart\w*|\bEnvironmentFile\b|\bINSTALL_K3S_EXEC\b", re.I)
# Running k3s itself; a YAML task title such as "- name: Install the k3s agent" cannot run anything.
K3S_RUN = re.compile(r"\bk3s\s+(?:server|agent)\b", re.I)
TASK_NAME = re.compile(r"^(?:-\s+)?name:")
# Reviewed (path, stripped line) pairs for EXEC_LINE: the two installer commands.
ALLOWED_EXEC_LINES = frozenset({
    ("ansible/roles/k3s-server/tasks/main.yml", 'cmd: "curl -sfL {{ k3s_install_url }} | sh -"'),
    ("ansible/roles/k3s-agent/tasks/main.yml", 'cmd: "curl -sfL {{ k3s_agent_install_url }} | sh -"'),
})
# The same lines as a YAML loader decodes them (the value of the `cmd` key).
ALLOWED_EXEC_VALUES = frozenset((path, line.split(": ", 1)[1].strip('"')) for path, line in ALLOWED_EXEC_LINES)
# Flags that set node identity, addresses, config, controllers or the cloud provider.
IDENTITY_FLAG = re.compile(
    r"(?i:--(?:node-ip|node-name|node-external-ip|hostname-override|advertise-address|bind-address"
    r"|config|kubelet-arg|with-node-id|disable-cloud-controller|kube-cloud-controller-manager-arg"
    r"|cloud-provider)\b)")
# Reviewed exceptions as (path, matched text) for any check-12 match; empty because none exist today.
ALLOWED_IDENTITY_SOURCES: frozenset[tuple[str, str]] = frozenset()

# Check 13: variables defined only in the register. Ansible lets play and role
# variables override inventory host variables, so a definition elsewhere wins.
IDENTITY_VARIABLES = ("private_ip", "inventory_hostname", "ansible_host", "ansible_ssh_host",
                      "ansible_default_ipv4")
VARIABLE_KEY = re.compile(
    r"""(?:^|[{,])\s*(?:-\s*)?["']?(%s)["']?\s*:""" % "|".join(IDENTITY_VARIABLES), re.M)
VARIABLE_ASSIGN = re.compile(r"\b(%s)\s*=(?!=)" % "|".join(IDENTITY_VARIABLES))
VARS_FILES = re.compile(r"\bvars_files\b")
INCLUDE_VARS = re.compile(r"\binclude_vars\b")
# The two files that load sibling role defaults; their path arguments are not checked (residual).
# The one read-only verifier that has to name the checker's own flags (`--node-name`, `--config`) and the
# k3s drop-in directory it looks for (unit 11 D9). Only the line-text rules (check 12 and the drop-in
# mention) are skipped for it; every other rule, including rule 15a (a writer naming a k3s path), still
# applies. tests/test_verify_node_identity.py asserts that it contains no writer of a k3s path.
READ_ONLY_VERIFIERS = frozenset({"ansible/roles/verify-cluster/tasks/node-identity.yml"})
ALLOWED_INCLUDE_VARS = frozenset({
    "ansible/roles/etcd-s3-backup/tasks/main.yml",
    "ansible/roles/verify-cluster/tasks/main.yml",
})


# ----------------------------------------------------------------------------------------------
# D6 (plan section 8.4): judge one rendered k3s config and the files on one node. Rules R1 to R7,
# R9 and R10 apply to a rendered config (`rendered` mode); R8 applies to a node's files (`host`
# mode). One rule set, used by CI (D7) and by `verify-cluster` (D9); the checker runs no command.
MAX_INPUT_BYTES = 1 << 20
FORBIDDEN_NAMES = (
    "node-external-ip", "hostname-override", "provider-id", "bind-address", "cloud-provider",
    "with-node-id", "kube-cloud-controller-manager-arg",
)
REVIEWED_TAINTS = frozenset({"node-role.kubernetes.io/control-plane=true:PreferNoSchedule"})
REVIEWED_LABEL_PREFIXES = ("veridex.io/",)
ETCD_S3_KEYS = ("etcd-s3", "etcd-s3-endpoint", "etcd-s3-bucket", "etcd-s3-folder",
                "etcd-s3-access-key", "etcd-s3-secret-key")
UNIT_NAMES = {"server": "k3s", "agent": "k3s-agent"}
# The unit shape below is ASSUMED from the k3s installer (not read here); D9's retained
# observation of a real node fixes it by a reviewed edit, and an unknown shape fails closed.
K3S_BINARY = "/usr/local/bin/k3s"
# `systemctl show` prints one line per element for these list properties (first live run, 2026-10-10:
# the k3s unit lists several environment files).
REPEATED_SHOW_PROPERTIES = frozenset({"ExecStartPre", "ExecStart", "EnvironmentFiles"})
REVIEWED_EXEC_START_PRE = frozenset({"-/sbin/modprobe br_netfilter", "-/sbin/modprobe overlay"})
REVIEWED_DISTRO_DROPINS: frozenset[str] = frozenset()
REVIEWED_DROPIN = "override.conf"
OVERRIDE_DIRECTIVES = frozenset({"OOMScoreAdjust", "LimitNOFILE", "Restart", "RestartSec"})
ENV_NAMES = {"server": frozenset({"K3S_TOKEN"}), "agent": frozenset({"K3S_TOKEN", "K3S_URL"})}
NODE_NAME = re.compile(r"[a-z0-9]([a-z0-9.-]*[a-z0-9])?")
ENV_LINE = re.compile(r"([A-Za-z_][A-Za-z0-9_]*)=(.*)")
SHOW_LINE = re.compile(r"([A-Za-z][A-Za-z0-9]*)=(.*)")
ARGV = re.compile(r"argv\[\]=(.*?) ; ")
RENEW_TIME = re.compile(r"(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)(?:\.\d{1,9})?Z")
ENV_FILE_ENTRY = re.compile(r"(\S+) \(ignore_errors=(yes|no)\)")


# Rule 15a (unit 11 plan section 8.4): a task that writes a file under the k3s config or unit paths
# must be on a reviewed list. This is a drift signal, not the control (the deploy-time checks are).
WRITE_MODULES = frozenset({
    "copy", "template", "lineinfile", "blockinfile", "replace", "file", "ini_file", "unarchive",
    "get_url", "assemble", "patch", "git", "uri",
})
MODULE_PREFIXES = ("ansible.builtin.", "ansible.legacy.")
K3S_WRITE_PATTERNS = (
    "k3s_config_file", "k3s_agent_config_file", "k3s_config_dir", "k3s_agent_config_dir",
    "kubelet_resolv_conf_path", "/etc/rancher/k3s", "/etc/systemd/system/k3s",
    "/etc/systemd/system/{{k3s_service_name}}", "/etc/systemd/system/{{k3s_agent_service_name}}",
)
# (file, module, task name, exact dest or path as written). The four fields are compared together,
# so a second task that borrows an existing task's name is not exempt.
REVIEWED_K3S_WRITERS = frozenset({
    ("ansible/roles/k3s-agent/tasks/main.yml", "file", "Ensure the config directory exists",
     "{{ k3s_agent_config_dir }}"),
    ("ansible/roles/k3s-agent/tasks/main.yml", "copy", "Write kubelet's resolver file",
     "{{ kubelet_resolv_conf_path }}"),
    ("ansible/roles/k3s-agent/tasks/main.yml", "template", "Write k3s agent config.yaml",
     "{{ k3s_agent_config_file }}"),
    ("ansible/roles/k3s-agent/tasks/main.yml", "file", "Ensure the systemd drop-in directory exists",
     "/etc/systemd/system/{{ k3s_agent_service_name }}.service.d"),
    ("ansible/roles/k3s-agent/tasks/main.yml", "copy", "Apply systemd hardening for the k3s-agent unit",
     "/etc/systemd/system/{{ k3s_agent_service_name }}.service.d/override.conf"),
    ("ansible/roles/k3s-server/tasks/main.yml", "file", "Ensure config and audit directories exist",
     "{{ item }}"),
    ("ansible/roles/k3s-server/tasks/main.yml", "template", "Write the API audit policy",
     "{{ k3s_config_dir }}/audit-policy.yaml"),
    ("ansible/roles/k3s-server/tasks/main.yml", "copy", "Write kubelet's resolver file",
     "{{ kubelet_resolv_conf_path }}"),
    ("ansible/roles/k3s-server/tasks/main.yml", "template", "Write k3s config.yaml", "{{ k3s_config_file }}"),
    ("ansible/roles/k3s-server/tasks/main.yml", "file", "Ensure the systemd drop-in directory exists",
     "/etc/systemd/system/k3s.service.d"),
    ("ansible/roles/k3s-server/tasks/main.yml", "copy", "Apply systemd hardening for the k3s unit",
     "/etc/systemd/system/k3s.service.d/override.conf"),
    # The two render-only copies of the config task (unit 11 D7). Nothing includes them from a role or an
    # install playbook; scripts/check-render-parity.py keeps each equal to the real task above.
    ("ansible/roles/k3s-server/tasks/render-config.yml", "template", "Write k3s config.yaml",
     "{{ k3s_render_dest | default(k3s_config_file) }}"),
    ("ansible/roles/k3s-agent/tasks/render-config.yml", "template", "Write k3s agent config.yaml",
     "{{ k3s_render_dest | default(k3s_agent_config_file) }}"),
})


class InputError(Exception):
    """Unreadable or malformed input: exit 2, never a pass."""


def require_yaml() -> None:
    if yaml is None:
        raise InputError("PyYAML is required: pip install -r scripts/requirements-lint.txt")


def require_jinja() -> None:
    if jinja2 is None:
        raise InputError("Jinja2 is required: pip install -r scripts/requirements-lint.txt")


def safe_text(text: str) -> str:
    """ASCII-only output: a narrow console (Windows cp1252) raises on a fullwidth digit or other
    non-ASCII character in a finding, which would turn a failed check into a crash."""
    return text.encode("ascii", "backslashreplace").decode("ascii")


def clip(value) -> str:
    """A value for output: repr, so control characters are escaped, shortened."""
    text = repr(str(value))
    return text if len(text) <= NAME_LIMIT else text[:NAME_LIMIT - 3] + "..."


def decode_text(data: bytes) -> str:
    """Text of a file: UTF-16 with a mark decoded, otherwise NUL bytes dropped (so
    UTF-16 without a mark and a stray NUL cannot hide text), undecodable bytes replaced."""
    if data.startswith((b"\xff\xfe", b"\xfe\xff")):
        return data.decode("utf-16", errors="replace")
    return data.replace(b"\0", b"").decode("utf-8", errors="replace")


def value_of(raw: str) -> str:
    """A key's value without an inline comment or quotes."""
    return re.split(r"\s+#", raw, maxsplit=1)[0].strip().strip("\"'")


class Views:
    """A template as Jinja sees it: `raw` keeps expressions verbatim, `top` is `raw` with
    everything inside a block blanked (line structure kept), `yaml` replaces each
    expression with a placeholder. Comments and block tags are dropped from all three."""

    def __init__(self) -> None:
        self.raw: list[str] = []
        self.top: list[str] = []
        self.yaml: list[str] = []
        self.failures: list[str] = []


def normalize_expression(source: str) -> str:
    """`{{ a  b }}` -> `a b`: delimiters and whitespace-control marks removed, whitespace collapsed."""
    body = source.strip()[2:-2] if source.strip().startswith("{{") and source.strip().endswith("}}") else source
    return " ".join(body.strip("-+ " + chr(9) + chr(10) + chr(13)).split())


def jinja_views(role: str, text: str) -> Views:
    """Read a template with Jinja's lexer. Anything the lexer calls a comment is dropped,
    a string holding `{#` stays inside its expression, and only if/for tags are allowed."""
    require_jinja()
    views = Views()
    stack: list[str] = []
    try:
        tokens = list(jinja2.Environment().lex(text))
    except jinja2.TemplateSyntaxError as exc:
        views.failures.append(f"check 14: {role} template does not lex as Jinja: {exc.message}")
        return views
    state = None  # "variable" | "block" | "comment" | "raw"
    expression: list[str] = []
    tag: str | None = None
    for _, kind, value in tokens:
        if state == "variable":
            expression.append(value)
            if kind == "variable_end":
                source = "".join(expression)
                if normalize_expression(source) not in ALLOWED_EXPRESSIONS:
                    views.failures.append(f"check 14: {role} template expression {clip(source)} is not in the "
                                          f"reviewed expression list (it is rendered, and could emit a newline)")
                views.raw.append(source)
                if not stack:
                    views.top.append(source)
                views.yaml.append(PLACEHOLDER)
                state = None
            continue
        if state == "block":
            if kind == "name" and tag is None:
                tag = value
            if kind == "block_end":
                state = None
                name = tag or ""
                if name in INCLUDE_TAGS:
                    views.failures.append(f"check 14: {role} template pulls in another template ({name})")
                elif name not in ALLOWED_TAGS:
                    views.failures.append(f"check 14: {role} template uses the Jinja tag `{name}`, "
                                          f"which is not allowed")
                elif name in ("if", "for"):
                    stack.append(name)
                elif name == "elif" and (not stack or stack[-1] != "if"):
                    views.failures.append(f"check 14: {role} template has an `elif` outside an `if`")
                elif name == "else" and not stack:
                    views.failures.append(f"check 14: {role} template has an `else` outside a block")
                elif name in ("endif", "endfor"):
                    wanted = "if" if name == "endif" else "for"
                    if not stack or stack[-1] != wanted:
                        views.failures.append(f"check 14: {role} template has an unbalanced `{name}`")
                    else:
                        stack.pop()
            continue
        if state in ("comment", "raw"):
            if kind in ("comment_end", "raw_end"):
                state = None
            continue
        if kind == "data":
            views.raw.append(value)
            views.top.append(value if not stack else "\n" * value.count("\n"))
            views.yaml.append(value)
        elif kind == "variable_begin":
            state, expression = "variable", [value]
        elif kind == "block_begin":
            state, tag = "block", None
        elif kind == "comment_begin":
            state = "comment"
        elif kind == "raw_begin":
            state = "raw"
            views.failures.append(f"check 14: {role} template uses a Jinja `raw` block, which is not allowed")
        else:
            views.failures.append(f"check 14: {role} template has an unexpected Jinja token `{kind}`")
    if state is not None:
        views.failures.append(f"check 14: {role} template ends inside an unclosed Jinja construct")
    if stack:
        views.failures.append(f"check 14: {role} template has an unclosed `{stack[-1]}` block")
    return views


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


def check_structure(role: str, yaml_text: str) -> list[str]:
    """Check 14, YAML half: the placeholder view parses and uses reviewed keys and arguments."""
    require_yaml()
    failures: list[str] = []
    if "\\" in yaml_text:
        failures.append(f"check 14: {role} template contains a backslash (a YAML escape could rewrite a value)")
    try:
        document = parse_unique(yaml_text)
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


def significant_lines(parts: list[str]) -> list[str]:
    """Non-blank lines that are not full-line YAML comments."""
    joined = "".join(parts)
    return [raw.rstrip() for raw in joined.splitlines() if raw.strip() and not raw.lstrip().startswith("#")]


def check_template(role: str, text: str) -> list[str]:
    """Checks 1-3 and 14 for one template. Returns failure messages."""
    views = jinja_views(role, text)
    failures = list(views.failures)
    if JINJA_HEADER.search(text):
        failures.append(f"check 14: {role} template has a `jinja2:` header, which changes the Jinja delimiters")
    raw_lines = significant_lines(views.raw)
    top_lines = significant_lines(views.top)
    for key, value in REQUIRED_KEYS[role].items():
        pattern = re.compile(rf"^{re.escape(key)}:\s*(.*?)\s*$")
        anywhere = [m.group(1) for line in raw_lines if (m := pattern.match(line))]
        at_top = [value_of(m.group(1)) for line in top_lines if (m := pattern.match(line))]
        if len(anywhere) != 1:
            failures.append(f"{role} template: `{key}` appears {len(anywhere)} times, expected once")
        elif len(at_top) != 1:
            failures.append(f"check 14: {role} template: `{key}` sits inside a Jinja block")
        elif not re.fullmatch(value, at_top[0]):
            failures.append(f"{role} template: `{key}` is {at_top[0]!r}, expected {value}")
    for line in raw_lines:
        if CLOUD_PROVIDER in line:
            failures.append(f"{role} template sets {CLOUD_PROVIDER}: {line.strip()!r}")
        for name in IDENTITY_OVERRIDES:
            # Only this role's own top-level required key line may name it; checked above.
            if name in line and not (line.startswith(f"{name}:") and name in REQUIRED_KEYS[role]):
                failures.append(f"{role} template sets `{name}` outside its required key: {line.strip()!r}")
    if role == "agent" and any(line.startswith("disable-cloud-controller") for line in raw_lines):
        failures.append("agent template sets disable-cloud-controller (a server-only flag)")
    if views.failures and not views.yaml:
        return failures
    return failures + check_structure(role, "".join(views.yaml))


def yaml_keys(node):
    """Every mapping key, at any depth, of a loaded YAML document."""
    if isinstance(node, dict):
        for key, value in node.items():
            yield key
            yield from yaml_keys(value)
    elif isinstance(node, list):
        for item in node:
            yield from yaml_keys(item)


def decoded_strings(node, parent=None):
    """(parent key, text) for every mapping key and string value of a loaded document, as
    the YAML or JSON loader decoded it, so an escape such as a hex-coded underscore is already resolved."""
    if isinstance(node, dict):
        for key, value in node.items():
            if isinstance(key, str):
                yield parent, key
            yield from decoded_strings(value, key)
    elif isinstance(node, list):
        for item in node:
            yield from decoded_strings(item, parent)
    elif isinstance(node, str):
        yield parent, node


def load_documents(text: str):
    """Every document of a YAML or JSON text, or None when it does not parse as either."""
    try:
        return list(yaml.safe_load_all(text))
    except (yaml.YAMLError, RecursionError, ValueError):
        return None


def check_yaml_keys(rel: str, documents) -> list[str]:
    """Check 13, key walk: a loaded file may not define an identity variable or use a key that
    holds a Jinja expression (it could build one)."""
    failures = []
    for document in documents:
        for key in yaml_keys(document):
            if not isinstance(key, (str, int, float, bool, type(None))):
                failures.append(f"check 13: {rel} has a complex mapping key")
            elif isinstance(key, str) and key in IDENTITY_VARIABLES:
                failures.append(f"check 13: {rel} defines `{key}` (YAML key), which only the address register may define")
            elif isinstance(key, str) and ("{{" in key or "{%" in key):
                failures.append(f"check 13: {rel} has a key that holds a Jinja expression ({clip(key)})")
    return failures


def environment_failures(rel: str, node) -> list[str]:
    """Check 12, `environment:` blocks: a mapping of plain names to values. A templated mapping
    or a templated name could build INSTALL_K3S_EXEC or K3S_NODE_IP at render time."""
    failures: list[str] = []
    if isinstance(node, dict):
        for key, value in node.items():
            if key == "environment":
                if not isinstance(value, dict):
                    failures.append(f"check 12: {rel} has an `environment:` that is not a plain mapping")
                else:
                    for name in value:
                        if not isinstance(name, str) or not ENV_KEY.fullmatch(name):
                            failures.append(f"check 12: {rel} has an environment variable name {clip(name)} "
                                            f"that is not a plain name")
            failures += environment_failures(rel, value)
    elif isinstance(node, list):
        for item in node:
            failures += environment_failures(rel, item)
    return failures


def text_failures(rel: str, where: str, line: str, *, parent=None, decoded: bool = False) -> list[str]:
    """Check 12 and the drop-in rule for one line of raw text, or for one decoded line of a
    YAML or JSON string (`parent` is the key that holds it)."""
    failures: list[str] = []
    stripped = line.strip()
    if DROP_IN in line:
        failures.append(f"{where} mentions the k3s drop-in directory {DROP_IN}")
    if rel in TEMPLATES:
        return failures
    if CONFIG_SPLICE.search(line):
        failures.append(f"check 12: {where} builds the k3s config path with Jinja, which could hide the drop-in directory")
    if decoded and JINJA_CONCAT.search(line):
        failures.append(f"check 12: {where} concatenates strings in Jinja, which could build a k3s name or flag")
    for match in K3S_NAME.finditer(line):
        name = match.group(0)
        if name not in ALLOWED_K3S_NAMES and (rel, name) not in ALLOWED_IDENTITY_SOURCES:
            failures.append(f"check 12: {where} names {name!r}, which is not an allowed k3s variable")
    is_title = parent == "name" if decoded else bool(TASK_NAME.match(stripped))
    runs_k3s = K3S_RUN.search(line) and not is_title
    reviewed = (rel, stripped) in (ALLOWED_EXEC_VALUES if decoded else ALLOWED_EXEC_LINES)
    if (EXEC_LINE.search(line) or runs_k3s) and not reviewed:
        failures.append(f"check 12: {where} starts k3s or changes how its unit starts and is not a reviewed line")
    for match in IDENTITY_FLAG.finditer(line):
        if (rel, match.group(0)) not in ALLOWED_IDENTITY_SOURCES:
            failures.append(f"check 12: {where} names {match.group(0)!r}, which can set node identity "
                            f"outside the templates")
    if CLOUD_PROVIDER in line.lower() and not IDENTITY_FLAG.search(line):
        failures.append(f"check 12: {where} names the {CLOUD_PROVIDER} setting")
    return failures


def template_variables(repo: pathlib.Path) -> set[str]:
    """Every variable the two templates use, and every variable the reviewed Jinja definitions
    behind them use, read with Jinja's own parser (loop variables are not undeclared)."""
    require_jinja()
    env = jinja2.Environment()
    names: set[str] = set()
    for rel in (SERVER_TEMPLATE, AGENT_TEMPLATE):
        try:
            names |= jinja2.meta.find_undeclared_variables(env.parse((repo / rel).read_text(encoding="utf-8")))
        except (OSError, UnicodeError, jinja2.TemplateSyntaxError):
            continue  # check_template reports an unreadable or unparsable template
    for value in ALLOWED_VALUE_EXPRESSIONS:
        names |= jinja2.meta.find_undeclared_variables(env.parse(value))
    return names - JINJA_BUILTINS


def definitions(node, names: set[str]):
    """(name, value) for every mapping entry whose key is one of `names`, at any depth."""
    if isinstance(node, dict):
        for key, value in node.items():
            if isinstance(key, str) and key in names:
                yield key, value
            yield from definitions(value, names)
    elif isinstance(node, list):
        for item in node:
            yield from definitions(item, names)


def value_failures(rel: str, name: str, value) -> list[str]:
    """T3-2: one definition of a template variable must render as one plain scalar."""
    if isinstance(value, dict):
        return [f"check 14: {rel} defines template variable `{name}` as a mapping"]
    if isinstance(value, list):
        return [f for item in value for f in value_failures(rel, name, item)]
    if not isinstance(value, str):
        return []
    if "{{" in value or "{%" in value:
        if " ".join(value.split()) in ALLOWED_VALUE_EXPRESSIONS:
            return []
        return [f"check 14: {rel} defines template variable `{name}` with a Jinja value {clip(value)} "
                f"that is not in the reviewed list"]
    if value == "" or SAFE_VALUE.fullmatch(value):
        return []
    return [f"check 14: {rel} defines template variable `{name}` with a value {clip(value)} that could add "
            f"a key or argument to the rendered config (newline, quote, backslash, `#`, `|` or a leading symbol)"]


def scan_ansible(repo: pathlib.Path) -> list[str]:
    """Checks 12 and 13, the variable-value rule and the drop-in rule over every file under ansible/."""
    failures: list[str] = []
    root = repo / "ansible"
    if not root.is_dir():
        raise InputError("ansible/ is missing")
    names = template_variables(repo)
    for path in sorted(root.rglob("*")):
        if not path.is_file() or "__pycache__" in path.parts:
            continue
        rel = path.relative_to(repo).as_posix()
        try:
            text = decode_text(path.read_bytes())
        except OSError as exc:
            raise InputError(f"cannot read {rel}: {exc.__class__.__name__}") from exc
        if JINJA_HEADER.search(text):
            failures.append(f"check 14: {rel} has a `jinja2:` header or jinja2_* setting, which changes the Jinja delimiters")
        documents = None if rel.endswith(".j2") else load_documents(text)
        if documents is None:
            if rel.endswith((".yml", ".yaml", ".json")) and rel not in REGISTER_FILES:
                failures.append(f"check 13: {rel} does not parse as YAML, so its keys cannot be checked")
        else:
            if rel not in REGISTER_FILES:
                failures += check_yaml_keys(rel, documents)
            for document in documents:
                failures += environment_failures(rel, document)
                for name, value in definitions(document, names):
                    failures += value_failures(rel, name, value)
                if isinstance(document, (dict, list)) and rel not in READ_ONLY_VERIFIERS:
                    for parent, string in decoded_strings(document):
                        for part in string.splitlines() or [string]:
                            failures += text_failures(rel, f"{rel} (decoded)", part, parent=parent, decoded=True)
        for lineno, line in enumerate(text.splitlines(), 1):
            if line.strip().startswith(("#", "{#")):
                continue
            where = f"{rel}:{lineno}"
            if rel not in READ_ONLY_VERIFIERS:
                failures += text_failures(rel, where, line)
            if rel not in REGISTER_FILES:
                for match in list(VARIABLE_KEY.finditer(line)) + list(VARIABLE_ASSIGN.finditer(line)):
                    failures.append(f"check 13: {where} defines `{match.group(1)}`, which only the "
                                    f"address register may define")
                if VARS_FILES.search(line):
                    failures.append(f"check 13: {where} uses vars_files, which can load identity variables from any file")
                if INCLUDE_VARS.search(line) and rel not in ALLOWED_INCLUDE_VARS:
                    failures.append(f"check 13: {where} uses include_vars outside the reviewed files")
    return list(dict.fromkeys(failures))


def write_module(key) -> str | None:
    """The short module name when `key` names a file-writing module, else None."""
    if not isinstance(key, str):
        return None
    short = key.rsplit(".", 1)[-1]
    if short in WRITE_MODULES and (key == short or key.startswith(MODULE_PREFIXES)):
        return short
    return None


def mappings(node):
    """Every mapping at any depth of a loaded document (a task can sit inside a block or a role)."""
    if isinstance(node, dict):
        yield node
        for value in node.values():
            yield from mappings(value)
    elif isinstance(node, list):
        for item in node:
            yield from mappings(item)


def string_values(node):
    if isinstance(node, str):
        yield node
    elif isinstance(node, dict):
        for value in node.values():
            yield from string_values(value)
    elif isinstance(node, list):
        for item in node:
            yield from string_values(item)


def check_k3s_writers(repo: pathlib.Path) -> list[str]:
    """Rule 15a: a file-writing task whose destination, or whose looped item, names a k3s config or
    unit path fails unless it is on REVIEWED_K3S_WRITERS. `shell` and `command` tasks are not parsed
    (that cannot be done statically); the deploy-time checks cover them."""
    require_yaml()
    failures: list[str] = []
    root = repo / "ansible"
    if not root.is_dir():
        raise InputError("ansible/ is missing")
    patterns = K3S_WRITE_PATTERNS  # stored without whitespace; a test pins that
    for path in sorted(root.rglob("*")):
        if not path.is_file() or path.suffix not in (".yml", ".yaml"):
            continue
        rel = path.relative_to(repo).as_posix()
        try:
            documents = load_documents(decode_text(path.read_bytes()))
        except OSError as exc:
            raise InputError(f"cannot read {rel}: {exc.__class__.__name__}") from exc
        for document in documents or []:
            for task in mappings(document):
                for key, args in list(task.items()):
                    module = write_module(key)
                    if module is None:
                        continue
                    if isinstance(args, dict):
                        dests = [str(args[k]) for k in ("dest", "path", "dst") if k in args]
                    else:
                        dests = [str(args)]
                    loop_values = [text for k, v in task.items()
                                   if k == "loop" or (isinstance(k, str) and k.startswith("with_"))
                                   for text in string_values(v)]
                    squashed = [re.sub(r"\s+", "", text) for text in dests + loop_values]
                    if not any(pattern in text for pattern in patterns for text in squashed):
                        continue
                    name = task.get("name")
                    # every destination is part of the key: a task that adds a second dest or path
                    # key next to a reviewed one is no longer the reviewed task
                    exact = " | ".join(dests) if dests else None
                    if (rel, module, name, exact) not in REVIEWED_K3S_WRITERS:
                        failures.append(
                            f"rule 15a: {rel}: task {clip(name)} ({module}) writes {clip(exact)}, a k3s config or "
                            f"unit path, and is not on the reviewed writer list")
    return failures


def run_static(repo: pathlib.Path) -> list[str]:
    failures: list[str] = []
    for role, rel in (("server", SERVER_TEMPLATE), ("agent", AGENT_TEMPLATE)):
        try:
            text = (repo / rel).read_text(encoding="utf-8")
        except (OSError, UnicodeError) as exc:
            raise InputError(f"cannot read {rel}: {exc.__class__.__name__}") from exc
        failures += check_template(role, text)
    return failures + scan_ansible(repo) + check_k3s_writers(repo)


def load_yaml(path: pathlib.Path):
    require_yaml()
    try:
        with path.open(encoding="utf-8") as fh:
            return yaml.safe_load(fh)
    except (OSError, UnicodeError, yaml.YAMLError) as exc:
        raise InputError(f"cannot read {path}: {exc.__class__.__name__}") from exc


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


def reject_duplicates(pairs):
    """json object_pairs_hook: a repeated key would silently keep the last value."""
    seen = {}
    for key, value in pairs:
        if key in seen:
            raise ValueError("duplicate JSON key")
        seen[key] = value
    return seen


def load_json(path: pathlib.Path) -> dict:
    try:
        data = path.read_bytes()
        text = data.decode("utf-16") if data.startswith((b"\xff\xfe", b"\xfe\xff")) else data.decode("utf-8-sig")
        loaded = json.loads(text, object_pairs_hook=reject_duplicates)
    except (OSError, ValueError, RecursionError) as exc:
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
    """Checks 5-8. Addresses are printed only when inside `network`; names are clipped."""
    items = nodes.get("items")
    if not isinstance(items, list) or any(not isinstance(i, dict) or i.get("kind", "Node") != "Node" for i in items):
        raise InputError("--nodes is not a node list (kubectl get nodes -o json)")
    failures: list[str] = []
    names = [str((i.get("metadata") or {}).get("name")) for i in items]
    if len(set(names)) != len(names):
        failures.append("node list contains a duplicate name")
    for extra in sorted(set(names) - set(hosts)):
        failures.append(f"check 5: node {clip(extra)} is not in the inventory")
    for missing in sorted(set(hosts) - set(names)):
        failures.append(f"check 5: inventory host {clip(missing)} has no node")
    for item, name in zip(items, names):
        spec = item.get("spec") or {}
        taints = spec.get("taints")
        if taints is not None and not isinstance(taints, list):
            raise InputError(f"node {clip(name)}: spec.taints is not a list")
        for taint in taints or []:
            if isinstance(taint, dict) and taint.get("key") == UNINITIALIZED_TAINT:
                failures.append(f"check 6: {clip(name)} has taint {UNINITIALIZED_TAINT}:{clip(taint.get('effect'))}")
        addresses = (item.get("status") or {}).get("addresses") or []
        internal = [a.get("address") for a in addresses if isinstance(a, dict) and a.get("type") == "InternalIP"]
        external = [a.get("address") for a in addresses if isinstance(a, dict) and a.get("type") == "ExternalIP"]
        expected = hosts.get(name)
        if expected is not None and internal != [expected]:
            failures.append(f"check 7: {clip(name)} InternalIP {[show(a, network) for a in internal]} "
                            f"!= inventory [{show(expected, network)}]")
        if external:
            failures.append(f"check 7: {clip(name)} reports ExternalIP ({len(external)} address(es))")
        if spec.get("providerID"):
            failures.append(f"check 8: {clip(name)} has a non-empty providerID")
    return failures


LEASE_MAX_AGE_SECONDS = 300  # ASSUMED threshold; kubelet renews its node lease about every ten seconds


def parse_renew_time(value) -> float | None:
    """Seconds since the epoch of an RFC 3339 `renewTime` (with or without fractional seconds), else None."""
    if not isinstance(value, str):
        return None
    match = RENEW_TIME.fullmatch(value)
    if not match:
        return None
    try:
        parsed = datetime.datetime.strptime(match.group(1), "%Y-%m-%dT%H:%M:%S").replace(tzinfo=datetime.timezone.utc)
    except ValueError:
        return None
    return parsed.timestamp()


def check_node_health(nodes: dict, leases: dict, now: int) -> list[str]:
    """Checks 9 and 10 (D9): every node is Ready and its node Lease was renewed within five minutes.
    `now` is the epoch the caller read from the cluster's own host, not the controller's clock."""
    items = nodes.get("items")
    lease_items = leases.get("items")
    if not isinstance(items, list) or not isinstance(lease_items, list):
        raise InputError("--nodes or --leases is not a list (kubectl get ... -o json)")
    failures: list[str] = []
    by_name = {}
    for lease in lease_items:
        if isinstance(lease, dict):
            name = (lease.get("metadata") or {}).get("name")
            if name in by_name:
                failures.append(f"check 10: node lease {clip(name)} appears twice")
            by_name[name] = lease
    for item in items:
        if not isinstance(item, dict):
            raise InputError("--nodes holds an entry that is not an object")
        name = (item.get("metadata") or {}).get("name")
        conditions = (item.get("status") or {}).get("conditions") or []
        ready = [c.get("status") for c in conditions if isinstance(c, dict) and c.get("type") == "Ready"]
        if ready != ["True"]:
            failures.append(f"check 9: {clip(name)} is not Ready")
        lease = by_name.get(name)
        if lease is None:
            failures.append(f"check 10: {clip(name)} has no node lease")
            continue
        renewed = parse_renew_time((lease.get("spec") or {}).get("renewTime"))
        if renewed is None:
            failures.append(f"check 10: {clip(name)} has no readable lease renewTime")
        elif now - renewed > LEASE_MAX_AGE_SECONDS:
            failures.append(f"check 10: {clip(name)} lease was last renewed more than {LEASE_MAX_AGE_SECONDS} seconds ago")
        elif renewed - now > LEASE_MAX_AGE_SECONDS:
            failures.append(f"check 10: {clip(name)} lease renewTime is more than {LEASE_MAX_AGE_SECONDS} seconds in the future")
    return failures


def register_network(group_vars) -> ipaddress.IPv4Network:
    cidr = group_vars.get("private_network_cidr") if isinstance(group_vars, dict) else None
    try:
        return ipaddress.IPv4Network(str(cidr))
    except ValueError as exc:
        raise InputError(f"{GROUP_VARS_FILE} has no valid private_network_cidr") from exc


def run_live(repo: pathlib.Path, kube_system: pathlib.Path, nodes: pathlib.Path,
             leases: pathlib.Path | None = None, now: int | None = None) -> list[str]:
    if (leases is None) != (now is None):
        raise InputError("--leases and --now are given together or not at all")
    group_vars = load_yaml(repo / GROUP_VARS_FILE)
    expected_uid = group_vars.get("verify_cluster_expected_kube_system_uid") if isinstance(group_vars, dict) else None
    mismatch = check_target(load_json(kube_system), expected_uid)
    if mismatch:
        return mismatch  # never compare nodes from an unidentified cluster
    node_list = load_json(nodes)
    failures = check_nodes(node_list, inventory_hosts(load_yaml(repo / HOSTS_FILE)), register_network(group_vars))
    if leases is not None:
        failures += check_node_health(node_list, load_json(leases), now)
    return failures


class RenderContext:
    """What the register says about the cluster: the network, the API port, the VIP and the first server."""

    def __init__(self, network, api_port: int, vip: str, first_name: str, first_ip: str) -> None:
        self.network = network
        self.api_port = api_port
        self.vip = vip
        self.first_name = first_name
        self.first_ip = first_ip

    def server_url(self) -> str:
        """The `server:` value of a joining server: the first server's private address."""
        return f"https://{self.first_ip}:{self.api_port}"

    def agent_url(self) -> str:
        """The `server:` value of an agent (and its K3S_URL): the API VIP."""
        return f"https://{self.vip}:{self.api_port}"


def norm_name(text: str) -> str:
    return text.strip().lower().lstrip("-").replace("_", "-")


def read_input(arg: str) -> str:
    """Text of a file or, for `-`, standard input: at most 1 MiB, UTF-8 (with or without a mark) or
    UTF-16 with a mark, no NUL byte. Anything else is an input error, never a pass."""
    try:
        if arg == "-":
            data = sys.stdin.buffer.read(MAX_INPUT_BYTES + 1)
        else:
            with open(arg, "rb") as handle:
                data = handle.read(MAX_INPUT_BYTES + 1)
    except OSError as exc:
        raise InputError(f"cannot read {clip(arg)}: {exc.__class__.__name__}") from exc
    if len(data) > MAX_INPUT_BYTES:
        raise InputError(f"{clip(arg)} is larger than {MAX_INPUT_BYTES} bytes")
    try:
        if data.startswith((b"\xff\xfe", b"\xfe\xff")):
            text = data.decode("utf-16")
        else:
            text = data.decode("utf-8-sig")
    except UnicodeError as exc:
        raise InputError(f"{clip(arg)} is not valid UTF-8") from exc
    if "\0" in text:
        raise InputError(f"{clip(arg)} contains a NUL byte")
    return text


def load_context(register_file: pathlib.Path, hosts_file: pathlib.Path) -> RenderContext:
    group_vars = load_yaml(register_file)
    network = register_network(group_vars)
    port = group_vars.get("api_port") if isinstance(group_vars, dict) else None
    if isinstance(port, bool) or not isinstance(port, int) or not 0 < port < 65536:
        raise InputError(f"{clip(str(register_file))} has no valid api_port")
    vip = group_vars.get("kubevip_vip")
    try:
        if not isinstance(vip, str) or ipaddress.IPv4Address(vip) not in network:
            raise ValueError
    except ValueError as exc:
        raise InputError(f"{clip(str(register_file))} has no valid kubevip_vip inside the register network") from exc
    inventory = load_yaml(hosts_file)
    hosts = inventory_hosts(inventory)
    servers = inventory["all"]["children"]["k3s_servers"]["hosts"]
    first = sorted(str(name) for name in servers)[0]
    first_ip = hosts[first]
    try:
        if ipaddress.IPv4Address(first_ip) not in network:
            raise ValueError
    except ValueError as exc:
        raise InputError("the first server's private_ip is not inside the register network") from exc
    return RenderContext(network, port, vip, first, first_ip)


def check_expected(node_name: str, node_ip: str, context: RenderContext) -> None:
    if not isinstance(node_name, str) or not NODE_NAME.fullmatch(node_name):
        raise InputError("--node-name is not a plain host name")
    try:
        if ipaddress.IPv4Address(node_ip) not in context.network:
            raise ValueError
    except ValueError as exc:
        raise InputError("--node-ip is not an address inside the register network") from exc


def parse_rendered(text: str) -> tuple[dict, list[str]]:
    """R1: one YAML mapping, no duplicate key (an input error), no tag, anchor or alias (a finding)."""
    require_yaml()
    findings: list[str] = []
    try:
        events = list(yaml.parse(text, Loader=yaml.SafeLoader))
    except yaml.YAMLError as exc:
        raise InputError(f"not valid YAML: {str(exc).splitlines()[0] if str(exc) else 'error'}") from exc
    documents = sum(isinstance(event, yaml.DocumentStartEvent) for event in events)
    if documents != 1:
        raise InputError(f"expected exactly one YAML document, found {documents}")
    for event in events:
        if isinstance(event, yaml.AliasEvent):
            findings.append("R1: the config uses a YAML alias")
        elif getattr(event, "anchor", None):
            findings.append("R1: the config uses a YAML anchor")
        if isinstance(event, (yaml.ScalarEvent, yaml.SequenceStartEvent, yaml.MappingStartEvent)) and event.tag is not None:
            findings.append("R1: the config uses an explicit YAML tag")
    try:
        document = parse_unique(text)
    except yaml.YAMLError as exc:
        raise InputError("duplicate key or invalid YAML mapping") from exc
    if not isinstance(document, dict):
        raise InputError("the config is not a YAML mapping")
    return document, list(dict.fromkeys(findings))


def walk_strings(node):
    """Every string key and value at any depth."""
    if isinstance(node, dict):
        for key, value in node.items():
            if isinstance(key, str):
                yield key
            yield from walk_strings(value)
    elif isinstance(node, list):
        for item in node:
            yield from walk_strings(item)
    elif isinstance(node, str):
        yield node


def all_names(node):
    """Every mapping key and every `name` of a `name=value` list entry, at any depth."""
    if isinstance(node, dict):
        for key, value in node.items():
            if isinstance(key, str):
                yield key
            yield from all_names(value)
    elif isinstance(node, list):
        for item in node:
            if isinstance(item, str) and "=" in item:
                yield item.split("=", 1)[0]
            else:
                yield from all_names(item)


def check_rendered(role: str, document: dict, node_name: str, node_ip: str, context: RenderContext) -> list[str]:
    """Rules R2 to R7, R9 and R10 for one rendered config of one node."""
    failures: list[str] = []
    reviewed = TOP_LEVEL_KEYS[role]
    for key in document:
        if not isinstance(key, str):
            failures.append("R1: the config has a key that is not a string")
            continue
        if key.endswith("+"):
            failures.append(f"R2: key {clip(key)} ends with `+`, which makes k3s append to an earlier file")
        if key not in reviewed:
            failures.append(f"R2: key {clip(key)} is not in the reviewed key list for the {role}")
    required = set(REQUIRED_KEYS[role]) | ({"cluster-init"} if role == "server" else {"server"})
    for key in sorted(required):
        if key not in document:
            failures.append(f"R2: required key `{key}` is missing")

    # R3: identity values
    if document.get("node-name") != node_name:
        failures.append("R3: `node-name` is not the expected node name")
    if document.get("node-ip") != node_ip:
        failures.append("R3: `node-ip` is not the expected node address")
    if role == "server":
        if document.get("advertise-address") != node_ip:
            failures.append("R3: `advertise-address` is not the expected node address")
        if document.get("disable-cloud-controller") is not True:
            failures.append("R3: `disable-cloud-controller` is not the boolean true")

    # R4: identity names in any spelling the loader produced
    forbidden = {norm_name(name) for name in FORBIDDEN_NAMES}
    for name in all_names(document):
        if norm_name(name) in forbidden:
            failures.append(f"R4: the config names {clip(name)}, which can set node identity or the cloud provider")

    # R5: argument lists
    for key, value in document.items():
        if not (isinstance(key, str) and key.endswith("-arg")):
            continue
        if not isinstance(value, list):
            failures.append(f"R5: `{clip(key)[1:-1]}` is not a list")
            continue
        allowed = ARG_NAMES.get(key, frozenset())
        for index, entry in enumerate(value):
            if not (isinstance(entry, str) and "=" in entry and entry.split("=", 1)[0] in allowed):
                failures.append(f"R5: entry {index} of `{clip(key)[1:-1]}` is not `name=value` of a reviewed argument")

    # R6: single-line strings
    for text in walk_strings(document):
        if "\n" in text or "\r" in text:
            failures.append("R6: the config holds a string that spans more than one line")
            break

    # R7: the join URL and cluster-init
    first = node_name == context.first_name
    if role == "server":
        if document.get("cluster-init") is not first:
            failures.append("R7: `cluster-init` must be true on the first server and false on the others")
        if first:
            if "server" in document:
                failures.append("R7: the first server must not carry `server:`")
        elif document.get("server") != context.server_url():
            failures.append("R7: `server` is not the first server's join URL")
    elif document.get("server") != context.agent_url():
        failures.append("R7: `server` is not the API VIP join URL")

    # R9: taints and labels
    for text in walk_strings(document):
        if UNINITIALIZED_TAINT in text:
            failures.append("R9: the config names the uninitialized cloud-provider taint")
            break
    if "node-taint" in document:
        taints = document["node-taint"]
        if not isinstance(taints, list):
            failures.append("R9: `node-taint` is not a list")
        else:
            for index, entry in enumerate(taints):
                if entry not in REVIEWED_TAINTS:
                    failures.append(f"R9: `node-taint` entry {index} is not a reviewed taint")
    if "node-label" in document:
        labels = document["node-label"]
        if not isinstance(labels, list):
            failures.append("R9: `node-label` is not a list")
        else:
            for index, entry in enumerate(labels):
                if not (isinstance(entry, str) and entry.startswith(REVIEWED_LABEL_PREFIXES)):
                    failures.append(f"R9: `node-label` entry {index} does not start with a reviewed prefix")

    # R10: the etcd S3 keys are all there or all absent; values are never printed
    present = [key for key in ETCD_S3_KEYS if key in document]
    if present and len(present) != len(ETCD_S3_KEYS):
        failures.append("R10: the `etcd-s3*` keys are not a complete set")
    elif present:
        if document["etcd-s3"] is not True:
            failures.append("R10: `etcd-s3` is not the boolean true")
        for key in ETCD_S3_KEYS[1:]:
            value = document[key]
            if not isinstance(value, str) or not value.strip():
                failures.append(f"R10: `{key}` is empty")
    return failures


def run_rendered(args) -> list[str]:
    context = load_context(args.register_file, args.hosts_file)
    check_expected(args.node_name, args.node_ip, context)
    document, findings = parse_rendered(read_input(args.file))
    return findings + check_rendered(args.role, document, args.node_name, args.node_ip, context)


def parse_show(text: str) -> dict[str, list[str]]:
    """`systemctl show` text: every `Key=Value` line, repeated keys kept in order."""
    properties: dict[str, list[str]] = {}
    for line in text.splitlines():
        match = SHOW_LINE.fullmatch(line.rstrip("\r"))
        if match:
            properties.setdefault(match.group(1), []).append(match.group(2))
    return properties


def exec_commands(values: list[str]) -> list[str]:
    """`ExecStart`-style properties as normalised command strings (`-` prefix when errors are ignored)."""
    commands = []
    for value in values:
        match = ARGV.search(value)
        if not match:
            commands.append("<unparsable>")
            continue
        ignore = "ignore_errors=yes" in value
        commands.append(("-" if ignore else "") + match.group(1).strip())
    return commands


def check_env_text(role: str, name: str, text: str, join_url: str) -> list[str]:
    failures: list[str] = []
    seen: set[str] = set()
    for number, raw in enumerate(text.splitlines(), 1):
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        match = ENV_LINE.fullmatch(line)
        if not match:
            failures.append(f"R8: environment file {clip(name)} line {number} is not NAME=value")
            continue
        variable, value = match.group(1), match.group(2).strip().strip("\"'")
        if variable in seen:
            failures.append(f"R8: environment file {clip(name)} sets {clip(variable)} twice")
        seen.add(variable)
        if variable not in ENV_NAMES[role]:
            failures.append(f"R8: environment file {clip(name)} sets {clip(variable)}, which is not a reviewed variable")
        elif variable == "K3S_URL" and value != join_url:
            failures.append(f"R8: environment file {clip(name)} sets K3S_URL to something other than the join URL")
    return failures


def check_override_text(text: str) -> list[str]:
    failures: list[str] = []
    for number, raw in enumerate(text.splitlines(), 1):
        line = raw.strip()
        if not line or line.startswith(("#", ";")) or line == "[Service]":
            continue
        directive = line.split("=", 1)[0].strip() if "=" in line else ""
        if directive not in OVERRIDE_DIRECTIVES or line.endswith("\\"):
            failures.append(f"R8: {REVIEWED_DROPIN} line {number} is not a reviewed directive")
    return failures


def scan_node_text(label: str, text: str) -> list[str]:
    """No identity flag, `--config`, `K3S_CONFIG_FILE` or other `K3S_*`/`INSTALL_K3S_*` name in a unit or
    drop-in file (environment belongs in the environment files)."""
    failures: list[str] = []
    for match in IDENTITY_FLAG.finditer(text):
        failures.append(f"R8: {label} names {clip(match.group(0))}, which can set node identity")
    for match in K3S_NAME.finditer(text):
        failures.append(f"R8: {label} names {clip(match.group(0))}")
    for line in text.splitlines():
        if line.strip().startswith("Environment="):
            failures.append(f"R8: {label} sets Environment=")
            break
    return list(dict.fromkeys(failures))


def check_host(args, context: RenderContext) -> list[str]:
    role = args.role
    unit = UNIT_NAMES[role]
    failures: list[str] = []

    # config.yaml and the absence of config.yaml.d
    document, findings = parse_rendered(read_input(args.config))
    failures += findings + check_rendered(role, document, args.node_name, args.node_ip, context)
    if not args.config_dir_absent:
        failures.append("R8: `config.yaml.d` was not shown to be absent")

    # systemctl show
    properties = parse_show(read_input(args.show))
    for key in ("NeedDaemonReload", "FragmentPath", "DropInPaths", "ExecStart", "Environment",
                "EnvironmentFiles", "DefaultEnvironment"):
        if key not in properties:
            failures.append(f"R8: the `systemctl show` text has no {key}")
    single = {key: values[0] for key, values in properties.items() if len(values) == 1}
    for key, values in properties.items():
        if key not in REPEATED_SHOW_PROPERTIES and len(values) > 1:
            failures.append(f"R8: the `systemctl show` text repeats {key}")
    if single.get("NeedDaemonReload", "no") != "no":
        failures.append("R8: the unit needs a daemon-reload, so `systemctl show` is stale")
    if "FragmentPath" in single and single["FragmentPath"] != f"/etc/systemd/system/{unit}.service":
        failures.append("R8: the unit file is not the installer's `/etc/systemd/system` unit")
    starts = exec_commands(properties.get("ExecStart", []))
    if starts != [f"{K3S_BINARY} {role}"]:
        failures.append(f"R8: `ExecStart` is not exactly `k3s {role}`")
    for command in exec_commands(properties.get("ExecStartPre", [])):
        if command not in REVIEWED_EXEC_START_PRE:
            failures.append("R8: `ExecStartPre` has an entry that is not reviewed")
    reviewed_paths = {f"/etc/systemd/system/{unit}.service.d/{REVIEWED_DROPIN}"} | set(REVIEWED_DISTRO_DROPINS)
    for path in single.get("DropInPaths", "").split():
        if path not in reviewed_paths:
            failures.append(f"R8: the unit loads a drop-in that is not reviewed: {clip(path)}")
    if single.get("Environment", "").strip() != "":
        failures.append("R8: the unit sets Environment=")
    for text in (single.get("DefaultEnvironment", ""),):
        for match in K3S_NAME.finditer(text):
            failures.append(f"R8: the manager default environment names {clip(match.group(0))}")

    # the drop-in directory on disk: only *.conf files count, because systemd loads only those
    if args.dropin_dir_listing is None:
        failures.append("R8: the drop-in directory listing was not given")
    else:
        names = {line.strip() for line in read_input(args.dropin_dir_listing).splitlines() if line.strip()}
        if {name for name in names if name.endswith(".conf")} != {REVIEWED_DROPIN}:
            failures.append("R8: the `*.conf` files in the unit's drop-in directory are not exactly the reviewed one")

    # unit file and drop-ins
    if args.unit is None:
        failures.append("R8: the unit file was not given")
    else:
        failures += scan_node_text("the unit file", read_input(args.unit))
    given = {}
    for entry in args.dropin or []:
        name, _, location = entry.partition("=")
        if not location or name in given:
            raise InputError("--dropin must be NAME=PATH, once per name")
        given[name] = location
    for name, location in sorted(given.items()):
        text = read_input(location)
        if name == REVIEWED_DROPIN:
            failures += check_override_text(text)
        else:
            failures.append(f"R8: drop-in {clip(name)} is not the reviewed one")
        failures += scan_node_text(f"drop-in {clip(name)}", text)

    # environment files: each is read only when the unit lists it
    listed = {}
    value = " ".join(properties.get("EnvironmentFiles", []))  # one line per file in `systemctl show`
    for match in ENV_FILE_ENTRY.finditer(value):
        listed[match.group(1)] = match.group(2)
    if value.strip() and not listed:
        failures.append("R8: the `EnvironmentFiles` value could not be read")
    provided = {}
    for entry in args.env_file or []:
        name, _, location = entry.partition("=")
        if not location or name in provided:
            raise InputError("--env-file must be NAME=PATH, once per name")
        provided[name] = location
    join_url = context.agent_url()
    for name, optional in sorted(listed.items()):
        if name in provided:
            failures += check_env_text(role, name, read_input(provided[name]), join_url)
        elif optional == "no":
            failures.append(f"R8: the required environment file {clip(name)} was not given")
    for name in sorted(set(provided) - set(listed)):
        failures.append(f"R8: environment file {clip(name)} was given but the unit does not load it")
    return failures


def run_host(args) -> list[str]:
    context = load_context(args.register_file, args.hosts_file)
    check_expected(args.node_name, args.node_ip, context)
    return check_host(args, context)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--repo", type=pathlib.Path, default=REPO, help=argparse.SUPPRESS)
    sub = parser.add_subparsers(dest="mode", required=True)
    sub.add_parser("static", help="check the k3s templates and ansible/ (checks 1-3, 12-14)")
    live = sub.add_parser("live", help="check a node list against the inventory (checks 5-8)")
    live.add_argument("--kube-system", type=pathlib.Path, required=True,
                      help="kubectl get namespace kube-system -o json")
    live.add_argument("--nodes", type=pathlib.Path, required=True, help="kubectl get nodes -o json")
    live.add_argument("--leases", type=pathlib.Path, default=None,
                      help="kubectl -n kube-node-lease get leases -o json (adds checks 9 and 10; needs --now)")
    live.add_argument("--now", type=int, default=None, help="epoch seconds read on a cluster host (with --leases)")
    for name, helptext in (("rendered", "judge one rendered k3s config (rules R1-R7, R9, R10)"),
                           ("host", "judge the files on one node (rule R8 and the rendered rules)")):
        node = sub.add_parser(name, help=helptext)
        node.add_argument("--role", choices=("server", "agent"), required=True)
        node.add_argument("--node-name", required=True)
        node.add_argument("--node-ip", required=True)
        node.add_argument("--register-file", type=pathlib.Path, default=None,
                          help="default: ansible/inventory/production/group_vars/all.yml of --repo")
        node.add_argument("--hosts-file", type=pathlib.Path, default=None,
                          help="default: ansible/inventory/production/hosts.yml of --repo")
        if name == "rendered":
            node.add_argument("--file", default="-", help="the rendered config, or - for standard input")
        else:
            node.add_argument("--config", required=True, help="config.yaml content, or - for standard input")
            node.add_argument("--config-dir-absent", action="store_true",
                              help="the caller found no config.yaml.d (omitting it is a finding)")
            node.add_argument("--unit", default=None, help="the unit file content")
            node.add_argument("--dropin", action="append", help="NAME=PATH of a drop-in file's content")
            node.add_argument("--dropin-dir-listing", default=None, help="file names in the drop-in directory")
            node.add_argument("--env-file", action="append", help="NAME=PATH of an environment file's content")
            node.add_argument("--show", required=True, help="`systemctl show` text, or - for standard input")
    args = parser.parse_args(argv)
    if args.mode in ("rendered", "host"):
        args.register_file = args.register_file or args.repo / GROUP_VARS_FILE
        args.hosts_file = args.hosts_file or args.repo / HOSTS_FILE
    try:
        if args.mode == "static":
            failures = run_static(args.repo)
        elif args.mode == "rendered":
            failures = run_rendered(args)
        elif args.mode == "host":
            failures = run_host(args)
        else:
            failures = run_live(args.repo, args.kube_system, args.nodes, args.leases, args.now)
    except InputError as exc:
        print(f"INPUT ERROR: {exc}", file=sys.stderr)
        return 2
    except (RecursionError, AttributeError, TypeError, KeyError, ValueError) as exc:
        print(f"INPUT ERROR: unexpected input shape ({type(exc).__name__})", file=sys.stderr)
        return 2
    for failure in failures:
        print(safe_text(f"FAIL: {failure}"))
    if failures:
        print(f"node identity {args.mode}: FAIL ({len(failures)} finding(s))")
        return 1
    print(f"node identity {args.mode}: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
