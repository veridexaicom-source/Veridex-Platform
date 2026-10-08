#!/usr/bin/env python3
"""Reject vLAN host addresses written outside the address register (unit 11 D2).

    python3 scripts/lint-address-register.py

Plan: docs/Engineering Documents/unit-11-node-identity-plan.md (D2, EG2; rules 9-11
in section 8.4). .claude/CLAUDE.md section 2: every address on the netcup vLAN is
assigned by us and defined only in the address register
(ansible/inventory/production/group_vars/all.yml) and
ansible/inventory/production/hosts.yml. A copy anywhere else drifts silently when the
register changes.

Rule 9   A dotted IPv4 literal inside the register's private_network_cidr, not
         written as a network (`a.b.c.d/nn`), in any tracked file outside docs/ and
         the two register files, fails unless the allowlist names that file and
         literal.
Rule 10  An allowlist entry fails when it has no reason, names a file that is not a
         test file, names a literal outside the network, repeats another entry, or
         no longer matches its file (no stale or blanket entries).
Rule 11  If private_network_cidr cannot be read from the register, the lint fails.

docs/ is excluded: it holds dated evidence and history that quote live addresses.
Allowlist: scripts/address-register-allowlist.txt, one `path<TAB>literal<TAB>reason`
per line; `#` starts a comment line. Exit 0 pass, 1 fail. Read-only.
"""

from __future__ import annotations

import argparse
import ipaddress
import pathlib
import re
import subprocess
import sys

REPO = pathlib.Path(__file__).resolve().parents[1]
GROUP_VARS = "ansible/inventory/production/group_vars/all.yml"
HOSTS = "ansible/inventory/production/hosts.yml"
ALLOWLIST = "scripts/address-register-allowlist.txt"
EXCLUDED_FILES = {GROUP_VARS, HOSTS, ALLOWLIST}
EXCLUDED_PREFIXES = ("docs/",)
IPV4 = re.compile(r"(?<![\d.])(\d{1,3}(?:\.\d{1,3}){3})(?!\.?\d)(?!/\d)")
CIDR_LINE = re.compile(r'(?m)^private_network_cidr:\s*"?([0-9./]+)"?\s*$')


def is_test_file(path: str) -> bool:
    name = path.rsplit("/", 1)[-1]
    return (path.startswith("tests/") or name.startswith("test_") or name.endswith("_test.py")
            or name.endswith("_test.go"))


def register_network(repo: pathlib.Path) -> tuple[ipaddress.IPv4Network | None, list[str]]:
    """Rule 11."""
    try:
        text = (repo / GROUP_VARS).read_text(encoding="utf-8")
    except (OSError, UnicodeError) as exc:
        return None, [f"rule 11: cannot read {GROUP_VARS}: {exc}"]
    found = CIDR_LINE.findall(text)
    if len(found) != 1:
        return None, [f"rule 11: {GROUP_VARS} has {len(found)} private_network_cidr lines, expected 1"]
    try:
        return ipaddress.IPv4Network(found[0]), []
    except ValueError as exc:
        return None, [f"rule 11: private_network_cidr {found[0]!r} is not a network: {exc}"]


def literals_in(text: str, network: ipaddress.IPv4Network) -> list[tuple[int, str]]:
    """(line number, literal) for every host literal inside the network."""
    hits = []
    for lineno, line in enumerate(text.splitlines(), 1):
        for match in IPV4.finditer(line):
            try:
                address = ipaddress.IPv4Address(match.group(1))
            except ValueError:
                continue
            if address in network:
                hits.append((lineno, match.group(1)))
    return hits


def tracked_files(repo: pathlib.Path) -> list[str]:
    out = subprocess.run(["git", "-C", str(repo), "ls-files", "-z"], capture_output=True, check=True).stdout
    return sorted(f for f in out.decode("utf-8").split("\0") if f)


def read_text(repo: pathlib.Path, path: str) -> str | None:
    """File text, or None for binary or unreadable files."""
    try:
        data = (repo / path).read_bytes()
    except OSError:
        return None
    # PowerShell writes UTF-16 with a byte-order mark; its NUL bytes are not binary.
    if data.startswith((b"\xff\xfe", b"\xfe\xff")):
        try:
            return data.decode("utf-16")
        except UnicodeDecodeError:
            return None
    if b"\0" in data:
        return None
    try:
        return data.decode("utf-8")
    except UnicodeDecodeError:
        return None


def load_allowlist(repo: pathlib.Path, network: ipaddress.IPv4Network) -> tuple[set[tuple[str, str]], list[str]]:
    """Rule 10 (structure). Returns the (path, literal) pairs and the failures."""
    entries: set[tuple[str, str]] = set()
    failures: list[str] = []
    try:
        text = (repo / ALLOWLIST).read_text(encoding="utf-8")
    except FileNotFoundError:
        return entries, failures
    except (OSError, UnicodeError) as exc:
        return entries, [f"rule 10: cannot read {ALLOWLIST}: {exc}"]
    for lineno, raw in enumerate(text.splitlines(), 1):
        if not raw.strip() or raw.lstrip().startswith("#"):
            continue
        where = f"{ALLOWLIST}:{lineno}"
        parts = raw.split("\t")
        if len(parts) != 3 or not all(p.strip() for p in parts):
            failures.append(f"rule 10: {where}: need `path<TAB>literal<TAB>reason`, all non-empty")
            continue
        path, literal, reason = (p.strip() for p in parts)
        if len(set(re.findall(r"[a-z]+", reason.lower()))) < 3:
            failures.append(f"rule 10: {where}: reason must be at least three distinct words")
        if not is_test_file(path):
            failures.append(f"rule 10: {where}: {path} is not a test file; read the address from the register")
        try:
            in_net = ipaddress.IPv4Address(literal) in network
        except ValueError:
            in_net = False
        if not in_net:
            failures.append(f"rule 10: {where}: {literal!r} is not a host address inside {network}")
        if (path, literal) in entries:
            failures.append(f"rule 10: {where}: duplicate entry")
        entries.add((path, literal))
    return entries, failures


def check(repo: pathlib.Path) -> list[str]:
    network, failures = register_network(repo)
    if network is None:
        return failures
    allowed, failures = load_allowlist(repo, network)
    used: set[tuple[str, str]] = set()
    files = tracked_files(repo)
    present = set(files)
    for path in files:
        if path in EXCLUDED_FILES or path.startswith(EXCLUDED_PREFIXES):
            continue
        text = read_text(repo, path)
        if text is None:
            continue
        for lineno, literal in literals_in(text, network):
            if (path, literal) in allowed:
                used.add((path, literal))
            else:
                failures.append(f"rule 9: {path}:{lineno}: {literal} is a vLAN address outside the register")
    for path, literal in sorted(allowed - used):
        reason = "file is not tracked" if path not in present else "literal no longer appears"
        failures.append(f"rule 10: stale allowlist entry {path} {literal}: {reason}")
    return failures


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--repo", type=pathlib.Path, default=REPO, help=argparse.SUPPRESS)
    args = parser.parse_args(argv)
    try:
        failures = check(args.repo)
    except (OSError, subprocess.CalledProcessError) as exc:
        failures = [f"cannot list tracked files: {exc}"]
    for failure in failures:
        print(f"FAIL: {failure}")
    if failures:
        print(f"address register lint: FAIL ({len(failures)} finding(s)); see {ALLOWLIST} and plan rules 9-11")
        return 1
    print("address register lint: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
