#!/usr/bin/env python3
"""Fail when the operating contract loses or gains text without review.

Plan AGENT-CONTRACT-PLAN deliverable 6 (section 8.9). The manifest
docs/governance/agent-contract-manifest.json holds the SHA-256 of every part
of AGENTS.md (the header, each section) and of both CLAUDE.md files, plus
required sentences copied from the reviewed merged text. Four checks:

1. AGENTS.md has the declared parts in order, sections 0-16 and the Governing
   Principle in order, and no placeholder text.
2. Every required sentence is present, as an exact substring, in its section.
3. Every part and both CLAUDE.md files hash to the manifest value.
4. While AGENTS.md declares a v2+ contract, the gate ledger has a row naming
   the plan with the SHA-256 of lf-wording.md, and every lf-wording-<n>.md a
   plan row names is committed and hashed in that row.

An intentional contract change edits the manifest in the same reviewed change:
`--write-manifest` refreshes the hashes, and fails if a required sentence is
missing or a section is not declared. Reads the repository only; standard
library only.
"""

from __future__ import annotations

import hashlib
import json
from pathlib import Path
import re
import sys


ROOT = Path(__file__).resolve().parents[1]
AGENTS = "AGENTS.md"
HASHED_FILES = (".claude/CLAUDE.md", "CLAUDE.md")
MANIFEST = "docs/governance/agent-contract-manifest.json"
LEDGER = "docs/evidence/gate-ledger.md"
WORDING_DIR = "docs/evidence/agent-contract-ac-1"
HEADER = "(header)"
# Plan section 8.9 names the phase ID AGENT-CONTRACT-AC-1; the ledger rows
# O49 and O50 name the plan ID AGENT-CONTRACT-PLAN. Either identifies the plan.
PLAN_IDS = ("AGENT-CONTRACT-AC-1", "AGENT-CONTRACT-PLAN")
NUMBERED = [f"## {n}. " for n in range(17)]
LAST_SECTION = "## Governing Principle"
PLACEHOLDER = re.compile(
    r"\b(?:TODO|TBD|FIXME|XXX|PLACEHOLDER)\b|lorem ipsum|\[(?:insert|placeholder|todo)\b|<(?:insert|placeholder)\b|\{\{|\}\}",
    re.IGNORECASE,
)
VERSION = re.compile(r"^\*\*Version:\*\* (\d+)\.(\d+)\b", re.MULTILINE)
LEDGER_ROW = re.compile(r"^\| O\d+ \|", re.MULTILINE)
WORDING_NAME = re.compile(r"lf-wording(?:-\d+)?\.md")


class ContractError(Exception):
    pass


def read(relative: str) -> str:
    path = ROOT / relative
    if path.is_symlink() or not path.is_file():
        raise ContractError(f"{relative}: missing or not a regular file")
    try:
        text = path.read_bytes().decode("utf-8")
    except UnicodeDecodeError as exc:
        raise ContractError(f"{relative}: not valid UTF-8 ({exc})") from exc
    return text.replace("\r\n", "\n").replace("\r", "\n")


def normalise(text: str) -> str:
    """Plan section 8.3 split rule: LF, no trailing whitespace, no trailing blank lines."""
    return "\n".join(line.rstrip() for line in text.split("\n")).rstrip("\n")


def sha256(text: str) -> str:
    return hashlib.sha256(normalise(text).encode("utf-8")).hexdigest()


def split(text: str) -> list[tuple[str, str]]:
    """The header, then one part per line starting with '## '; '###' stays inside its section."""
    parts: list[tuple[str, list[str]]] = [(HEADER, [])]
    for line in text.split("\n"):
        if line.startswith("## "):
            parts.append((line.rstrip(), [line]))
        else:
            parts[-1][1].append(line)
    return [(heading, "\n".join(lines)) for heading, lines in parts]


def strict_json(pairs: list[tuple[str, object]]) -> dict:
    keys = [key for key, _ in pairs]
    duplicates = sorted({key for key in keys if keys.count(key) > 1})
    if duplicates:
        raise ContractError(f"{MANIFEST}: duplicate keys {duplicates}")
    return dict(pairs)


def load_manifest() -> dict:
    try:
        manifest = json.loads(read(MANIFEST), object_pairs_hook=strict_json)
    except json.JSONDecodeError as exc:
        raise ContractError(f"{MANIFEST}: invalid JSON ({exc})") from exc
    if not isinstance(manifest, dict) or manifest.get("schema") != 1:
        raise ContractError(f"{MANIFEST}: expected an object with \"schema\": 1")
    for key, kind in (("parts", list), ("files", dict), ("required_sentences", list)):
        if not isinstance(manifest.get(key), kind):
            raise ContractError(f"{MANIFEST}: \"{key}\" must be a {kind.__name__}")
    for part in manifest["parts"]:
        if not isinstance(part, dict) or not all(isinstance(part.get(k), str) for k in ("heading", "declared_by", "sha256")):
            raise ContractError(f"{MANIFEST}: every part needs string heading, declared_by and sha256")
    for entry in manifest["required_sentences"]:
        if not isinstance(entry, dict) or not all(isinstance(entry.get(k), str) and entry[k] for k in ("id", "section", "text")):
            raise ContractError(f"{MANIFEST}: every required sentence needs non-empty id, section and text")
    ids = [entry["id"] for entry in manifest["required_sentences"]]
    if len(ids) != len(set(ids)):
        raise ContractError(f"{MANIFEST}: required-sentence ids must be unique")
    if sorted(manifest["files"]) != sorted(HASHED_FILES):
        raise ContractError(f"{MANIFEST}: \"files\" must hash exactly {list(HASHED_FILES)}")
    return manifest


def check_structure(parts: list[tuple[str, str]], text: str, manifest: dict, errors: list[str]) -> None:
    headings = [heading for heading, _ in parts]
    declared = [part["heading"] for part in manifest["parts"]]
    if headings != declared:
        errors.append(f"{AGENTS}: parts {headings} do not match the manifest's declared parts {declared}, in order")
    numbered = [h for h in headings if re.match(r"## \d+\. ", h)]
    expected = [next((h for h in numbered if h.startswith(prefix)), prefix + "...") for prefix in NUMBERED]
    if numbered != expected:
        errors.append(f"{AGENTS}: sections 0-16 must each appear once, in order; found {numbered}")
    if headings[-1] != LAST_SECTION:
        errors.append(f"{AGENTS}: '{LAST_SECTION}' must be the last section")
    if headings[0] != HEADER or not parts[0][1].startswith("# Repository Operating Contract\n"):
        errors.append(f"{AGENTS}: the header must start with the title line")
    for match in PLACEHOLDER.finditer(text):
        errors.append(f"{AGENTS}: placeholder text '{match.group(0)}'")


def check_sentences(parts: list[tuple[str, str]], manifest: dict, errors: list[str]) -> None:
    sections = dict(parts)
    for entry in manifest["required_sentences"]:
        body = sections.get(entry["section"])
        if body is None:
            errors.append(f"required sentence {entry['id']}: section '{entry['section']}' is missing")
        elif entry["text"] not in body:
            errors.append(f"required sentence {entry['id']}: not present in '{entry['section']}'")


def check_hashes(parts: list[tuple[str, str]], manifest: dict, errors: list[str]) -> None:
    pinned = {part["heading"]: part["sha256"] for part in manifest["parts"]}
    for heading, body in parts:
        if heading in pinned and sha256(body) != pinned[heading]:
            errors.append(f"{AGENTS}: '{heading}' changed; review it and update the manifest in the same change")
    for relative in HASHED_FILES:
        if sha256(read(relative)) != manifest["files"][relative]:
            errors.append(f"{relative}: changed; review it and update the manifest in the same change")


def check_ledger(header: str, errors: list[str]) -> None:
    version = VERSION.search(header)
    if version is None:
        errors.append(f"{AGENTS}: the header declares no '**Version:** N.M'")
        return
    if int(version.group(1)) < 2:
        return
    ledger = read(LEDGER)
    rows = [line for line in ledger.split("\n") if LEDGER_ROW.match(line) and any(p in line for p in PLAN_IDS)]
    if not rows:
        errors.append(f"{LEDGER}: no decision row names the plan ({' or '.join(PLAN_IDS)})")
        return
    named = {name for row in rows for name in WORDING_NAME.findall(row)}
    if "lf-wording.md" not in named:
        errors.append(f"{LEDGER}: no plan row names lf-wording.md")
    for name in sorted(named):
        relative = f"{WORDING_DIR}/{name}"
        try:
            digest = hashlib.sha256((ROOT / relative).read_bytes()).hexdigest() if not (ROOT / relative).is_symlink() else None
        except OSError:
            digest = None
        if digest is None:
            errors.append(f"{relative}: named by a plan row but missing or not a regular file")
        elif not any(name in row and digest in row for row in rows):
            errors.append(f"{relative}: its SHA-256 {digest} is not in a plan row that names it")


def run_checks() -> list[str]:
    errors: list[str] = []
    try:
        manifest = load_manifest()
        text = read(AGENTS)
        parts = split(text)
        check_structure(parts, text, manifest, errors)
        check_sentences(parts, manifest, errors)
        check_hashes(parts, manifest, errors)
        check_ledger(parts[0][1], errors)
    except ContractError as exc:
        errors.append(str(exc))
    return errors


def write_manifest() -> list[str]:
    """Refresh hashes in place; never adds a section or drops a sentence."""
    errors: list[str] = []
    try:
        manifest = load_manifest()
        parts = split(read(AGENTS))
        declared = {part["heading"]: part for part in manifest["parts"]}
        undeclared = [heading for heading, _ in parts if heading not in declared]
        if undeclared:
            errors.append(f"{AGENTS}: undeclared parts {undeclared}; add each to the manifest with its declared_by first")
        check_sentences(parts, manifest, errors)
        if errors:
            return errors
        manifest["parts"] = [
            {"heading": heading, "declared_by": declared[heading]["declared_by"], "sha256": sha256(body)} for heading, body in parts
        ]
        manifest["files"] = {relative: sha256(read(relative)) for relative in HASHED_FILES}
        (ROOT / MANIFEST).write_bytes((json.dumps(manifest, indent=2, ensure_ascii=False) + "\n").encode("utf-8"))
    except ContractError as exc:
        errors.append(str(exc))
    return errors


def main(argv: list[str] | None = None) -> int:
    args = sys.argv[1:] if argv is None else argv
    if args not in ([], ["--write-manifest"]):
        print("usage: check-agent-contract.py [--write-manifest]", file=sys.stderr)
        return 2
    errors = write_manifest() if args else run_checks()
    if errors:
        print("Agent contract check failed:", file=sys.stderr)
        print("\n".join(f"- {error}" for error in errors), file=sys.stderr)
        return 1
    print("Agent contract manifest written." if args else "Agent contract check passed.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
