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
   plan row names is committed and hashed in that row. The manifest also pins
   the rows (O49, O50) and the wording-file digests they carry, so removing a
   superseding row, or a forged row vouching for a changed pinned file, fails.
   A new wording file named by a new row is not blocked; it is a visible change
   under CODEOWNERS paths.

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
MAX_BYTES = 1_000_000  # a larger input is an error, never skipped
# Plan section 8.9 check 4 (revision 0.8.6) names the plan ID the ledger rows
# O49 and O50 carry. The phase ID AGENT-CONTRACT-AC-1 appears in no ledger row.
PLAN_ID_TEXT = "AGENT-CONTRACT-PLAN"
PLAN_ID = re.compile(r"(?<![\w-])" + re.escape(PLAN_ID_TEXT) + r"(?![\w-])")
# The ledger rows that vouch for the wording files, pinned here as well as in the manifest:
# row -> (wording file, SHA-256 of the file, SHA-256 of the whole normalised ledger row).
# The manifest's ledger_rows must equal this set, and the whole row text is pinned, so editing a
# row's decision text, or moving a pin to a forged row, needs a reviewed change to this script.
PINNED_ROWS = {
    "O49": ("lf-wording.md", "2f436587bed5ad1d80bc88b8349ad13dc667549994bdffc34d4059b77ac29d5f", "3329b941995e568661887c55ceb97dacc5429aa1ca8af95fdf3a95bb203ecea9"),
    "O50": ("lf-wording-5.md", "2868329fc73f848b985e12074e6de2caa1a725c677a1979ae649ae1bac896e1f", "0d44cc34bd4e1a41fe377712263a8836c94703bc88c98be3fbc011db5fbee7f6"),
}
# A floor the manifest alone cannot lower: these sentences' sections and exact texts
# (SHA-256) are pinned here, so dropping, blanking or moving one needs a reviewed script change.
FLOOR = {
    "section-0-on-conflict": ("## 0. Precedence (the contract's own ordering)", "119322c73d753abd0dd0b20c38e221562f34398e38088d11c4f70d38f31c0f2f"),
    "section-12-required-before-proceeding": ("## 12. High-Risk Operations", "fabe9e5255a556a31518c09ad0ebd07ba4400e542147e40bf32acc28da5fb03f"),
    "section-12-platform-allowlist": ("## 12. High-Risk Operations", "0799a8155d77d35f527c0e45752976ec415d0bd32e9dd3886d02ad4fa8821e5d"),
    "section-12-standing-reads-only": ("## 12. High-Risk Operations", "fc146268d2c0bfff962012e01803253f6d75a9b3b061e9e78abea9c35169c8fb"),
    "section-15-no-bypass": ("## 15. Prohibited", "865c258e14b8c6d7c0edbc9e63055f76b10af435751233ad502dbdccf4dedd9c"),
    "od3-definitions": ("## 4. Core Engineering Principles", "4f925d69c081b26948ef2f71c12b58f08baf35a0124efcdb3524ebf449f34cef"),
    "od3-rule-1": ("## 4. Core Engineering Principles", "6a600a4a5fe0aafca31bd655c4bf0571732c3872c405eb8f76d3378aa27e531b"),
    "od3-rule-2": ("## 4. Core Engineering Principles", "b4d7297fb562cd58acdb6d8b8d3c85facf95718c8718cd5852ae6f4042bf7bce"),
    "od3-rule-2-relayed-text": ("## 4. Core Engineering Principles", "f2126f43d767be21d74a582a326237282a3a9658bd9bfdd04fda2ae31862a8dc"),
    "od3-rule-3": ("## 4. Core Engineering Principles", "0623b2c1cde4008e75f27974f32587eba7bb6ea9a5cd2fd49528ad7a03f94dc8"),
    "od3-rule-4": ("## 4. Core Engineering Principles", "6053c46a379c61e3ea2d79cbf9347d2390c230e294014b3a8643b8f0fa02e1ce"),
    "od3-rule-5": ("## 4. Core Engineering Principles", "501a301c03bfee6937eab65a5140af91d8b6497ab3cca2fee7f5c01a3d9b956e"),
    "section-8-cluster-admin-carve-out": ("## 8. Security & Multi-Tenancy", "9704e540cbe4f4018580cd8edab345e64d4a64716522657ee7e2d45a6e83cd8f"),
    "section-9-cnpg-single-restore": ("## 9. Reliability & Disaster Recovery", "c67f87056cfb92697c97fe7107ca55a6a47497ea9e230dfcb71fed76c11abf67"),
    "section-9-cilium-restarts": ("## 9. Reliability & Disaster Recovery", "b0c25ed311769517fd256b49346fff38d456a4900fd54db3a2bd2f8ed99909c3"),
    "section-12-mutation": ("## 12. High-Risk Operations", "c60713cfad27a4005b13f29ed616c81a845e9d39cd4f6d107f8c6aff4f35e5b4"),
    "section-12-credentialed-and-tenant-reads": ("## 12. High-Risk Operations", "aa44f54bb5f60aaba3ad6dd7ae3f62b5b8f2e3c997e3ff048a5b4d6b208f30ce"),
    "section-12-tenant-data-scope": ("## 12. High-Risk Operations", "bedb8695371b824fc2be5c936e094d3572d4e25ad3b61607b075bd1e59af390a"),
    "od9-standing-reads": ("## 12. High-Risk Operations", "1202f99d4258fe22bc31b2c984d00217316c4cf43cf90ba5f5f67e4d56eafe36"),
    "od9-stop-on-discovery": ("## 12. High-Risk Operations", "61d50c648381a25649b5a0e8a0d9178f6af0beca497b45ca3a2b2817a5ec9745"),
    "section-15-cnpg-single-restore": ("## 15. Prohibited", "5c255cb7494a8f5d1dfae355a89c688b10d2777a167d6cb55073d829f36a42b7"),
    "section-15-cilium-restarts": ("## 15. Prohibited", "0107f8affb5e8a82b9afc2f7e91d41b56554b301e0b555c370ac8443c5c804cb"),
    "glossary-owner-authorization": ("## 16. Glossary", "4888ec46959eb057ff61b3f77f2e1a9c5f50e92dfb1c20ef2f3e04e983ace3da"),
    "o48-governing-decisions": ("## Governing Decisions", "09733a18c63eb11d4061e8110e68f2748fbeb13ab96d3f94bf4d8b742ad8cec9"),
    "o86-lead-in": ("## Governing Decisions", "bf8c387c8171fd7b1a0cc7dfa2fb92e383c1e9f7f10f7eee9b14c41c144394ab"),
    "o86-step-1": ("## Governing Decisions", "8e2d7ee38a32539ace5f74c45ecb372b744d843f0093a70592628a1a3573b3ea"),
    "o86-step-2": ("## Governing Decisions", "1d29292ad93641b1a88e17bd33de3d7ba6f85d9eb3106003b8f349c5fe413ed9"),
    "o86-append-only": ("## Governing Decisions", "e6e0b99efa569b0c10c6f5ea2fb638159d05b0fa8d1b3d64166372ce13fd4ff8"),
    "o86-never-replaces-owner-authorization": ("## Governing Decisions", "f768ad89cc2d6ed8d37b601191e21e6e2a6add5d107578e4a27c61ef9925a645"),
    "o86-rows-up-to-o78": ("## Governing Decisions", "3bab445a4c354e2a9cf909c10e7cb7d7ea62096ceccfb571c37b810756902163"),
    "o86-roles-owner-human-only": ("## Agent Roles Are Tool-Neutral", "8293549b5081164b59cce3f63d67c62c9cef140b3c148712523ba3dbd8f3c007"),
    "o86-roles-owner-row": ("## Agent Roles Are Tool-Neutral", "4f3585a26b70046fb64fc05febb63afd7ebf44dd815eb19e2c3f223534113c92"),
    "o86-roles-no-self-approval": ("## Agent Roles Are Tool-Neutral", "f956e98e45d8e4311b4f65a7f43e59c0f0ec250f01534c397f379900bdb94ff4"),
    "o86-roles-only-owner-authorizes": ("## Agent Roles Are Tool-Neutral", "ad4cb5f08148eb726c3454a29cd0c124a37c75675836947ca3ac944de48ec79f"),
    "agent-merge-no-bypass-flags": ("## Agent Merges During App Build", "a7d7a8b86704e327774a20b390574ed5e1e6f7902419ce60f45b50a68109c250"),
    "agent-merge-row-limits": ("## Agent Merges During App Build", "3838ae20baab3782afac454611b67a311c217e4929ccdb799c2b7fef6d0f641b"),
    "agent-merge-halt": ("## Agent Merges During App Build", "1800d627288bfd2470e4aac5bd0611c2600135b9baf4857779311960b2d29f80"),
    "agent-merge-owner-edits-section": ("## Agent Merges During App Build", "a3b07621bf900ae81f5089b447b0581b4b2e051c5c55deca97fc09b20fa34267"),
    "agent-merge-section-12-exception": ("## 12. High-Risk Operations", "bbd0345f3dbbd2bcff88ddfd794c476f66a1e1436d0d8dc9d705215bddbc0add"),
    "agent-merge-not-an-approval": ("## Agent Roles Are Tool-Neutral", "ccc5a672ba4947b5f3e1cf6df609c3dcb89d3fcc05109344fb4f69c68e59db45"),
    "agent-merge-not-a-draft": ("## Agent Merges During App Build", "ed62d49dda896982c30668aea1531b9c627a64aee512120341367d90092042b3"),
    "agent-merge-success-on-head": ("## Agent Merges During App Build", "912706ca4209dabd90b7388987a6e8091d846d15935a5f0861cd9b723dee2a95"),
    "agent-merge-section-12-mutation": ("## 12. High-Risk Operations", "802e85fda67723a6ee57823aa4d5e7caecca2bd554bcf52946af8ce3e5ace089"),
    "o91-decision-ledger-rows": ("## Governing Decisions", "0c17f5916b34a28b1a44fe17acb1b96ead8cba14aec94ab84b3ff59dae8c7650"),
}
HIDDEN = re.compile(r"<!--.*?-->|^```.*?^```|^~~~.*?^~~~", re.DOTALL | re.MULTILINE)
NUMBERED = [f"## {n}. " for n in range(17)]
LAST_SECTION = "## Governing Principle"
PLACEHOLDER = re.compile(
    r"\b(?:TODO|TBD|FIXME|XXX|PLACEHOLDER)\b|lorem ipsum|\[(?:insert|placeholder|todo)\b|<(?:insert|placeholder)\b|\{\{|\}\}",
    re.IGNORECASE,
)
# AGENTS.md may use only the Markdown subset below. Anything else is refused, so no form of
# markup can hide, strike out or demote a pinned sentence. Every pattern is anchored or
# stops at the next bracket, so the check is linear in the size of the input.
# To use a new character or construct, change this validator in a reviewed change.
ALLOWED_NON_ASCII = "\u2013\u2014\u2192\u2264\u00a7"  # en dash, em dash, arrow, <=, section sign
DISALLOWED_CHARACTER = re.compile(r"[^\x20-\x7e\n" + ALLOWED_NON_ASCII + r"]|[<>~$\\]")
DISALLOWED_SEQUENCE = (
    (re.compile(r"&[A-Za-z0-9#]+;"), "character references"),
    (re.compile(r"`{2}"), "code fences and double-backtick code spans"),
    (re.compile(r"!\["), "images"),
    (re.compile(r"\](?!\([A-Za-z0-9_./#-]+\))"), "a ']' that does not end a plain link (a link title or reference)"),
    (re.compile(r"\[(?![^\[\]]*\]\([A-Za-z0-9_./#-]+\))"), "a '[' that does not start a plain link"),
)
# Text after a list marker (or at the start of a paragraph) must not itself start with another
# marker: "1. 1.     text" or "1. # x" would nest a code block or heading inside the item.
TEXT_START = r"(?:[A-Za-z`(\[]|\*\*[^*\s]|[0-9](?![0-9]{0,8}[.)](?: |$)))"
HEADING_TEXT_START = r"(?:[A-Za-z0-9`(\[]|\*\*[^*\s])"
PROSE_LINE = re.compile(r" {0,3}(?:(?:- |[0-9]{1,9}[.)] )?" + TEXT_START + r".*)|#{2,6} " + HEADING_TEXT_START + r".*")
TABLE_LINE = re.compile(r"\|(?:[^|\n]*\|)+")
TABLE_DELIMITER = re.compile(r"\|(?: ?:?-{3,}:? ?\|)+")
MAX_REPORTED = 20
VERSION = re.compile(r"^\*\*Version:\*\* (\d+)\.(\d+)\b", re.MULTILINE)
LEDGER_ROW = re.compile(r"^\| O\d+ \|", re.MULTILINE)
WORDING_NAME = re.compile(r"lf-wording(?:-\d+)?\.md")


class ContractError(Exception):
    pass


def read(relative: str) -> str:
    path = ROOT / relative
    if path.is_symlink() or not path.is_file():
        raise ContractError(f"{relative}: missing or not a regular file")
    data = path.read_bytes()
    if len(data) > MAX_BYTES:
        raise ContractError(f"{relative}: larger than {MAX_BYTES} bytes")
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError as exc:
        raise ContractError(f"{relative}: not valid UTF-8 ({exc})") from exc
    return text.replace("\r\n", "\n").replace("\r", "\n")


def normalise(text: str) -> str:
    """Plan section 8.3 split rule: LF, no trailing spaces or tabs, no trailing blank lines.

    Only space and tab are stripped, so an invisible trailing character (NBSP,
    U+2028, form feed) is a change that needs a manifest update.
    """
    return "\n".join(line.rstrip(" \t") for line in text.split("\n")).rstrip("\n")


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
    if not isinstance(manifest, dict) or type(manifest.get("schema")) is not int or manifest["schema"] != 1:
        raise ContractError(f"{MANIFEST}: expected an object with \"schema\": 1")
    for key, kind in (("parts", list), ("files", dict), ("required_sentences", list), ("ledger_rows", list)):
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
    entries = {entry["id"]: entry for entry in manifest["required_sentences"]}
    for floor_id, (section, digest) in FLOOR.items():
        entry = entries.get(floor_id)
        if entry is None or entry["section"] != section or hashlib.sha256(entry["text"].encode("utf-8")).hexdigest() != digest:
            raise ContractError(f"{MANIFEST}: required sentence {floor_id} is part of the script's floor; its section and text cannot change here")
    for row in manifest["ledger_rows"]:
        if not isinstance(row, dict) or not all(isinstance(row.get(k), str) and row[k] for k in ("row", "wording_file", "sha256")):
            raise ContractError(f"{MANIFEST}: every ledger row needs non-empty row, wording_file and sha256")
    pinned_files = {row["wording_file"] for row in manifest["ledger_rows"]}
    for required in ("lf-wording.md", "lf-wording-5.md"):
        if required not in pinned_files:
            raise ContractError(f"{MANIFEST}: ledger_rows must pin {required}")
    expected_pins = {(row, name, digest) for row, (name, digest, _) in PINNED_ROWS.items()}
    actual_pins = {(row["row"], row["wording_file"], row["sha256"]) for row in manifest["ledger_rows"]}
    if actual_pins != expected_pins or len(actual_pins) != len(manifest["ledger_rows"]):
        raise ContractError(f"{MANIFEST}: ledger_rows must equal the rows pinned in the script {sorted(expected_pins)}")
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
    if "<!--" in text:
        errors.append(f"{AGENTS}: HTML comments are not allowed (they can hide text from readers)")
    errors.extend(check_markdown_subset(text))


def check_markdown_subset(text: str) -> list[str]:
    errors: list[str] = []
    line_starts = [0]
    for match in re.finditer("\n", text):
        line_starts.append(match.end())

    def line_number(offset: int) -> int:
        low, high = 0, len(line_starts)
        while high - low > 1:
            middle = (low + high) // 2
            if line_starts[middle] <= offset:
                low = middle
            else:
                high = middle
        return low + 1

    for match in DISALLOWED_CHARACTER.finditer(text):
        errors.append(f"{AGENTS}:{line_number(match.start())}: character U+{ord(match.group(0)):04X} is not in the allowed set (invisible, markup or HTML characters)")
        if len(errors) >= MAX_REPORTED:
            return errors
    for pattern, name in DISALLOWED_SEQUENCE:
        for match in pattern.finditer(text):
            errors.append(f"{AGENTS}:{line_number(match.start())}: {name} are not allowed (they can hide or visually delete text); use plain text and plain inline links")
            if len(errors) >= MAX_REPORTED:
                return errors
    if errors:
        return errors
    lines = text.split("\n")
    in_table = False
    width = 0
    for number, line in enumerate(lines, 1):
        if line.startswith("|"):
            first = not in_table
            if first:
                width = line.count("|")
            if not TABLE_LINE.fullmatch(line):
                errors.append(f"{AGENTS}:{number}: table row must start and end with '|' and use no other markup")
            elif first:
                if number > 1 and lines[number - 2] != "":
                    errors.append(f"{AGENTS}:{number}: a table must follow a blank line")
                if number >= len(lines) or not TABLE_DELIMITER.fullmatch(lines[number]) or width != lines[number].count("|"):
                    errors.append(f"{AGENTS}:{number}: a table needs a delimiter row with the same number of cells as its header")
            elif line.count("|") != width:
                errors.append(f"{AGENTS}:{number}: table row has {line.count('|') - 1} cells, its header has {width - 1} (extra cells are hidden from readers)")
            in_table = True
        else:
            if in_table and line != "":
                errors.append(f"{AGENTS}:{number}: a table must be followed by a blank line")
            in_table = False
            title = number == 1 and line.startswith("# ") and PROSE_LINE.fullmatch("#" + line) is not None
            if line != "" and not title and not PROSE_LINE.fullmatch(line):
                errors.append(f"{AGENTS}:{number}: line shape is not allowed (use a '## ' to '###### ' heading, '- ' or 'N. ' item (one space after the marker), or plain text starting with a letter, a digit that is not a list marker, backtick, '(', '[' (plain link) or bold; indent at most 3 spaces; no '|'; the title '# ' only on line 1)")
        if line.count("`") % 2:
            errors.append(f"{AGENTS}:{number}: an odd number of backticks can turn following lines into one code span; close the span on the same line")
        if "|" in line and not line.startswith("|"):
            errors.append(f"{AGENTS}:{number}: '|' is allowed only in table rows")
        if len(errors) >= MAX_REPORTED:
            break
    return errors[:MAX_REPORTED]


def check_sentences(parts: list[tuple[str, str]], manifest: dict, errors: list[str]) -> None:
    # With an HTML comment present the contract already fails (check_structure), so the
    # stripping regex, quadratic on an unclosed comment, is skipped.
    sections = dict(parts)
    for entry in manifest["required_sentences"]:
        body = sections.get(entry["section"])
        if body is None:
            errors.append(f"required sentence {entry['id']}: section '{entry['section']}' is missing")
        elif entry["text"] not in (body if "<!--" in body else HIDDEN.sub("", body)):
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
    rows = [line for line in ledger.split("\n") if LEDGER_ROW.match(line) and PLAN_ID.search(line)]
    if not rows:
        errors.append(f"{LEDGER}: no decision row names the plan ({PLAN_ID_TEXT})")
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


def check_pinned_rows(errors: list[str]) -> None:
    lines = read(LEDGER).split("\n")
    for row, (wording_file, digest, line_digest) in PINNED_ROWS.items():
        matches = [line for line in lines if line.startswith(f"| {row} |")]
        relative = f"{WORDING_DIR}/{wording_file}"
        if len(matches) != 1:
            errors.append(f"{LEDGER}: pinned row {row} must appear exactly once, found {len(matches)}")
        elif not (PLAN_ID.search(matches[0]) and wording_file in matches[0] and digest in matches[0]):
            errors.append(f"{LEDGER}: row {row} must name the plan, {wording_file} and {digest}")
        elif sha256(matches[0]) != line_digest:
            errors.append(f"{LEDGER}: row {row} text changed; the whole row is pinned in the script")
        path = ROOT / relative
        if path.is_symlink() or not path.is_file():
            errors.append(f"{relative}: pinned by row {row} but missing or not a regular file")
        elif hashlib.sha256(path.read_bytes()).hexdigest() != digest:
            errors.append(f"{relative}: does not match the SHA-256 pinned for row {row}")


DECLARED_ROW = re.compile(r"O\d+")
DECLARED_PLAN = re.compile(r"[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+")


def check_declared_by(manifest: dict, errors: list[str]) -> None:
    """Each part's declared_by is a ledger row that exists exactly once, or a plan ID."""
    lines = read(LEDGER).split("\n")
    for part in manifest["parts"]:
        declared = part["declared_by"]
        if DECLARED_ROW.fullmatch(declared):
            found = sum(1 for line in lines if line.startswith(f"| {declared} |"))
            if found != 1:
                errors.append(f"{MANIFEST}: {part['heading']} is declared by {declared}, which appears {found} times in {LEDGER}")
        elif not DECLARED_PLAN.fullmatch(declared):
            errors.append(f"{MANIFEST}: {part['heading']} declared_by '{declared}' is neither a ledger row nor a plan ID")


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
        check_pinned_rows(errors)
        check_declared_by(manifest, errors)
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
