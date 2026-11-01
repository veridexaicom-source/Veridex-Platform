#!/usr/bin/env python3
"""Reject vLAN host addresses written outside the address register (unit 11 D2).

    python3 scripts/lint-address-register.py

Plan: docs/Engineering Documents/unit-11-node-identity-plan.md (D2, EG2; rules 9-11
in section 8.4). .claude/CLAUDE.md section 2: every address on the netcup vLAN is
assigned by us and defined only in the address register
(ansible/inventory/production/group_vars/all.yml) and
ansible/inventory/production/hosts.yml. A copy anywhere else drifts silently when the
register changes.

Rule 9   A dotted IPv4 literal inside the register's private_network_cidr in any
         tracked file outside docs/ and the register files fails unless the allowlist
         names that file and literal. `a.b.c.d/nn` is exempt only when it is a network
         (ip_network strict, prefix below 32): a host address followed by `/16`, and any
         `/32`, is a host address. Files are read as bytes and scanned in up to two views (UTF-8
         with replacement, and, when the file holds NUL bytes, the same with the NULs
         removed so UTF-16 with or without a mark is read), so one stray byte cannot hide a file; every tracked
         file is scanned, whatever its extension (a binary file that happens to hold a dotted number needs an
         allowlist entry like any other). Octets written with leading zeros count.
Rule 10  An allowlist entry fails when it has no reason (at least 20 characters once
         punctuation is removed, and three distinct words of three or more letters), names
         a file that is not in REVIEWED_FIXTURES (exact paths), names a literal outside
         the network, has other than three non-empty tab-separated fields, repeats
         another entry, or no longer matches its file. An unreadable allowlist fails.
Rule 11  If private_network_cidr cannot be read from the register, the lint fails.

docs/ is excluded: it holds dated evidence and history that quote live addresses.
Allowlist: scripts/address-register-allowlist.txt, one `path<TAB>literal<TAB>reason`
per line; `#` starts a comment line. Exit 0 pass, 1 fail. Read-only.

Not covered (a drift guard, not a security boundary): hex, integer, concatenated,
URL-encoded and IPv6 spellings; docs/ content of every file type.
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
MIN_REASON_LENGTH = 20
# The only files whose address literals the allowlist may excuse. Exact paths, not a naming rule:
# adding a fixture is a reviewed change to this list, not a new line in the allowlist alone.
REVIEWED_FIXTURES = frozenset({
    "services/auth-service/internal/config/config_test.go",
    "tests/test_capture_units_8_9_hubble.py",
    "tests/test_lint_agent_lessons.py",
    "tools/gate14-c5-harness/harness_test.go",
})
# Not preceded by a digit or a digit and a dot (so a longer dotted number is not cut), not followed
# by another group; an optional /nn is captured so networks can be told from hosts.
IPV4 = re.compile(r"(?<!\d)(?<!\d\.)(\d{1,3}(?:\.\d{1,3}){3})(?!\.?\d)(?:/(\d{1,2}))?")
CIDR_LINE = re.compile(r'(?m)^private_network_cidr:\s*"?([0-9./]+)"?\s*$')


def is_reviewed_fixture(path: str) -> bool:
    return path in REVIEWED_FIXTURES


def reason_text(reason: str) -> str:
    """The reason with punctuation removed and spaces collapsed, so padding such as
    `aaa bbb ccc.........` cannot reach the minimum length."""
    return " ".join(re.sub(r"[^A-Za-z0-9 ]", "", reason).split())


def safe_text(text: str) -> str:
    """ASCII-only output: a narrow console (Windows cp1252) raises on a fullwidth digit or other
    non-ASCII character in a finding, which would turn a failed lint into a crash."""
    return text.encode("ascii", "backslashreplace").decode("ascii")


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


def is_network_notation(address: ipaddress.IPv4Address, prefix: str | None) -> bool:
    """True for `a.b.c.d/nn` written as a network: no host bits set and a prefix below 32."""
    if prefix is None:
        return False
    try:
        return ipaddress.IPv4Network(f"{address}/{prefix}", strict=True).prefixlen < 32
    except ValueError:
        return False


def literals_in(text: str, network: ipaddress.IPv4Network) -> list[tuple[int, str]]:
    """(line number, literal) for every host literal inside the network."""
    hits = []
    for lineno, line in enumerate(text.splitlines(), 1):
        for match in IPV4.finditer(line):
            octets = match.group(1).split(".")
            if any(int(o) > 255 for o in octets):
                continue
            address = ipaddress.IPv4Address(".".join(str(int(o)) for o in octets))
            if address in network and not is_network_notation(address, match.group(2)):
                hits.append((lineno, match.group(1)))
    return hits


def text_views(data: bytes) -> list[str]:
    """Every reading of a file's bytes that could hide an address from a plain UTF-8 scan."""
    views = [data.decode("utf-8", errors="replace")]
    if b"\0" in data:
        views.append(data.replace(b"\0", b"").decode("utf-8", errors="replace"))
    return views


def tracked_files(repo: pathlib.Path) -> list[str]:
    out = subprocess.run(["git", "-C", str(repo), "ls-files", "-z"], capture_output=True, check=True).stdout
    return sorted(f for f in out.decode("utf-8").split("\0") if f)


def read_bytes(repo: pathlib.Path, path: str) -> bytes | None:
    """File bytes; None for a directory (submodule) or a file deleted from the working tree."""
    target = repo / path
    if target.is_dir() or not target.exists():
        return None
    return target.read_bytes()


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
        if len(reason_text(reason)) < MIN_REASON_LENGTH or len(set(re.findall(r"[a-z]{3,}", reason.lower()))) < 3:
            failures.append(f"rule 10: {where}: reason must be at least {MIN_REASON_LENGTH} characters and three "
                            f"distinct words of three or more letters")
        if not is_reviewed_fixture(path):
            failures.append(f"rule 10: {where}: {path} is not a reviewed fixture path; read the address from the "
                            f"register, or add the fixture to REVIEWED_FIXTURES in a reviewed change")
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
        try:
            data = read_bytes(repo, path)
        except OSError as exc:
            failures.append(f"rule 9: cannot read {path}: {exc.__class__.__name__}")
            continue
        if data is None:
            continue
        hits = {hit for view in text_views(data) for hit in literals_in(view, network)}
        for lineno, literal in sorted(hits):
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
        print(safe_text(f"FAIL: {failure}"))
    if failures:
        print(f"address register lint: FAIL ({len(failures)} finding(s)); see {ALLOWLIST} and plan rules 9-11")
        return 1
    print("address register lint: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
