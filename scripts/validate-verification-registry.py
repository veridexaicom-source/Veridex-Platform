#!/usr/bin/env python3
"""Fail-closed offline validator for the verification registry (VR-1).

Checks the registry, its companion anchors and the generated dashboard against
the invariants in docs/Engineering Documents/verification-registry-vr1-plan.md.
It reads repository files and the git object database only: no cluster, no
network, no GitHub. Any ambiguity, stale hash or conflicting authority is an
error, never a warning.
"""

from __future__ import annotations

import argparse
import importlib.util
import re
import subprocess
import sys
from pathlib import Path

_HERE = Path(__file__).resolve().parent
_spec = importlib.util.spec_from_file_location("verification_generator", _HERE / "generate-verification-dashboard.py")
gen = importlib.util.module_from_spec(_spec)
sys.modules["verification_generator"] = gen
_spec.loader.exec_module(gen)  # type: ignore[union-attr]

EXPECTED_TOTAL = 102
EXPECTED_DISPOSITIONS = {"ACTIVE": 93, "DEFERRED": 2, "WITHDRAWN": 7}
OPEN_STATES = {"IN_PROGRESS", "BLOCKED", "REOPENED"}
LEDGER_PATH = "docs/evidence/gate-ledger.md"
UNAVAILABLE_REASONS = ("UNAPPROVED_PACKET", "PARTIAL_PACKET", "NO_TABLE")
STATUS_WORDS = {
    "IN_PROGRESS": r"(?i)not closed|in[ -]progress",
    "BLOCKED": r"(?i)\b(?:not a closure|blocked)\b",
    "REOPENED": r"(?i)re-?open",
}
DIRECTION_WORDS = {"WITHDRAWN": r"(?i)drop|withdr|not adopted|removed", "DEFERRED": r"(?i)defer"}
ANCHOR_ID_RE = re.compile(r"^U[0-9]{3}-[A-Z_]+-[1-9][0-9]{0,2}$")
COMPONENT_ID_RE = re.compile(r"^U[0-9]{3}-C[1-9][0-9]{0,3}$")
RATIFICATION_DIR = "docs/evidence/verification-registry-vr1/ratifications/"
RATIFICATION_KEYS = {"record", "record_sha256", "commit"}
OWNER_RE = re.compile(r"^repository owner(?: \([^()]{1,120}\))?$")
NEGATION_BEFORE_RE = re.compile(r"(?i)\b(?:not|never|no longer|nor|without|isn't|wasn't|un)\s*$")
SHA256_RE = re.compile(r"^[0-9a-f]{64}$")
GIT_ID_RE = re.compile(r"^[0-9a-f]{40}$")
CLOSURE_PATH_RE = re.compile(r"^docs/evidence/unit-([0-9]+(?:-[0-9]+)?)/closure(?:-[0-9]{4}-[0-9]{2}-[0-9]{2})?\.md$")
AUTHORITY_FOR_LOCATOR = {
    "unit_closure_path": "closure_record",
    "gate_ledger_entry": "ledger_entry",
    "status_record": "status_record",
    "owner_decision": "owner_decision",
}
REGISTRY_KEYS = {"schema", "sequence_authority", "units"}
AUTHORITY_KEYS = {"repository_revision", "path", "blob", "last_commit"}
UNIT_KEYS = {
    "id", "position", "name", "disposition", "state", "governing_plan", "governing_deliverable",
    "required_maturity", "component_inventory", "anchors", "limitations", "revalidation_triggers",
}
INVENTORY_KEYS = {"classification", "complete", "authority", "packets", "components", "unavailable_reason", "unavailable_note"}
COMPONENT_KEYS = {"id", "name", "owner"}
ANCHOR_KEYS = {
    "schema", "anchor_id", "unit_id", "state", "authority_kind", "source", "locator", "historical",
    "historical_reason", "decision", "approval_ref", "approved_by", "ratified", "ratification", "supersedes",
}
SOURCE_KEYS = {"path", "hash_scope", "sha256"}
LOCATOR_KEYS = {
    "unit_closure_path": {"kind", "path", "covered_units"},
    "gate_ledger_entry": {"kind", "entry", "closure_record", "closure_record_sha256", "unit_mapping"},
    "status_record": {"kind", "path", "heading", "state_quote"},
    "owner_decision": {"kind", "decision_id", "owner_instruction", "decision_terms", "builder_proposed", "unit_binding"},
}


def _keys(where: str, obj: object, allowed: set[str], errors: list[str], required: set[str] | None = None) -> bool:
    if not isinstance(obj, dict):
        errors.append(f"{where}: must be a mapping")
        return False
    unknown = set(obj) - allowed
    missing = (allowed if required is None else required) - set(obj)
    if unknown:
        errors.append(f"{where}: unknown keys {sorted(map(str, unknown))}")
    if missing:
        errors.append(f"{where}: missing keys {sorted(missing)}")
    return not unknown and not missing


def _is_int(value: object) -> bool:
    return type(value) is int


def _text(where: str, value: object, errors: list[str]) -> bool:
    if not isinstance(value, str) or not value.strip():
        errors.append(f"{where}: must be a non-empty string")
        return False
    return True


def git_blob_text(repo_root: Path, revision: str, path: str, blob: str) -> tuple[str | None, str | None]:
    """Read the addendum from the git object database, never from the working tree."""
    try:
        resolved = subprocess.run(
            ["git", "rev-parse", f"{revision}:{path}"], cwd=repo_root, capture_output=True, text=True, check=False
        )
        if resolved.returncode != 0:
            return None, f"EC1: cannot resolve {revision}:{path} (shallow clone or wrong revision?)"
        if resolved.stdout.strip() != blob:
            return None, f"EC1: blob mismatch: git has {resolved.stdout.strip()}, registry records {blob}"
        shown = subprocess.run(
            ["git", "cat-file", "blob", blob], cwd=repo_root, capture_output=True, check=False
        )
        if shown.returncode != 0:
            return None, f"EC1: cannot read blob {blob}"
        return gen.normalize(shown.stdout.decode("utf-8")), None
    except (OSError, UnicodeError) as exc:
        return None, f"EC1: cannot read git object database: {exc}"


def source_digest(repo_root: Path, source: dict, locator: dict, errors: list[str], where: str) -> None:
    """Recompute an anchor's hash from its separate source file."""
    try:
        text = gen.read_source(repo_root, source["path"])
    except gen.RegistryError as exc:
        errors.append(f"{where}: {exc}")
        return
    scope = source.get("hash_scope")
    if scope == "file":
        actual = gen.sha256_text(text)
    elif scope == "ledger_row":
        row = gen.ledger_row(text, str(locator.get("decision_id") or locator.get("entry")))
        if row is None:
            errors.append(f"{where}: ledger row not found exactly once")
            return
        actual = gen.sha256_text(row)
    else:
        errors.append(f"{where}: hash_scope must be 'file' or 'ledger_row'")
        return
    if source.get("sha256") != actual:
        errors.append(f"INV8 {where}: anchor hash is stale (source {source['path']} has {actual})")


def check_ratification(repo_root: Path, anchor: dict, errors: list[str], where: str) -> None:
    """A ratified anchor needs a committed, hash-bound ratification record that names it.

    This raises the cost of a casual flip of the flag. It cannot prove who wrote the
    record: that is the job of CODEOWNERS review, which covers the record's folder.
    """
    ratification = anchor.get("ratification")
    if anchor.get("ratified") is not True:
        if ratification is not None:
            errors.append(f"{where}: an unratified anchor must have ratification: null")
        return
    if not _keys(f"{where}.ratification", ratification, RATIFICATION_KEYS, errors):
        return
    if not OWNER_RE.match(str(anchor["approved_by"])):
        errors.append(f"{where}: a ratified anchor must be approved by 'repository owner' (optionally with a name in brackets)")
    record = ratification["record"]
    if not isinstance(record, str) or not record.startswith(RATIFICATION_DIR) or not record.endswith(".md"):
        errors.append(f"{where}: ratification record must be a .md file under {RATIFICATION_DIR}")
        return
    try:
        text = gen.read_source(repo_root, record)
    except gen.RegistryError as exc:
        errors.append(f"{where}: {exc}")
        return
    if ratification["record_sha256"] != gen.sha256_text(text):
        errors.append(f"INV8 {where}: ratification record hash is stale")
    lines = [line.strip() for line in gen.strip_code(text).split("\n")]
    if "Ratified by: repository owner" not in lines:
        errors.append(f"{where}: ratification record lacks the line 'Ratified by: repository owner'")
    if f"Anchor: {anchor['anchor_id']}" not in lines:
        errors.append(f"{where}: ratification record does not list 'Anchor: {anchor['anchor_id']}'")
    commit = ratification["commit"]
    if not isinstance(commit, str) or not GIT_ID_RE.match(commit):
        errors.append(f"{where}: ratification commit must be a 40-character git id")
    else:
        try:
            found = subprocess.run(["git", "cat-file", "-e", f"{commit}^{{commit}}"], cwd=repo_root, capture_output=True, check=False)
        except OSError:
            found = None
        if found is None or found.returncode != 0:
            errors.append(f"{where}: ratification commit {commit} is not in this repository")


def check_closure(repo_root: Path, path: str, unit_id: int, covered: list, errors: list[str], where: str) -> None:
    match = CLOSURE_PATH_RE.match(path)
    if not match:
        errors.append(f"INV10 {where}: closure path must be docs/evidence/unit-<N>/closure*.md: {path}")
        return
    try:
        text = gen.read_source(repo_root, path)
    except gen.RegistryError as exc:
        errors.append(f"INV10 {where}: {exc}")
        return
    parsed = gen.parse_closure(text)
    if not parsed["closed_line"]:
        errors.append(f"INV10 {where}: closure record has no '**Closed:**' line")
    if parsed["failures"]:
        errors.append(f"INV10 {where}: closure record carries a failing verdict marker {parsed['failures']}")
    if not parsed["units"]:
        errors.append(f"INV10 {where}: closure record title does not identify its units")
    if unit_id not in parsed["units"]:
        errors.append(f"INV10 {where}: closure record does not identify unit {unit_id}")
    if (not isinstance(covered, list) or not all(_is_int(n) for n in covered) or len(set(covered)) != len(covered)
            or set(covered) != parsed["units"]):
        errors.append(f"INV10 {where}: covered_units {covered} must equal the units the record names {sorted(parsed['units'])}")
    folder = {int(n) for n in match.group(1).split("-")}
    if folder != parsed["units"]:
        errors.append(f"INV10 {where}: folder units {sorted(folder)} must equal the units the record names {sorted(parsed['units'])}")


def check_anchor(repo_root: Path, anchor: dict, errors: list[str], unit_names: dict[int, str] | None = None,
                 superseded: bool = False) -> None:
    aid = anchor.get("anchor_id", "?")
    where = f"anchor {aid}"
    if not _keys(where, anchor, ANCHOR_KEYS | {"_file"}, errors, ANCHOR_KEYS):
        return
    if anchor["schema"] != gen.ANCHOR_SCHEMA:
        errors.append(f"{where}: schema must be {gen.ANCHOR_SCHEMA}")
    if not isinstance(aid, str) or not ANCHOR_ID_RE.match(aid):
        errors.append(f"{where}: anchor_id must look like U<unit>-<STATE>-<n>")
    elif _is_int(anchor.get("unit_id")) and isinstance(anchor.get("state"), str):
        if not aid.startswith(f"U{anchor['unit_id']:03d}-{anchor['state']}-"):
            errors.append(f"{where}: anchor_id must start with U{anchor['unit_id']:03d}-{anchor['state']}- to match its unit and state")
    if anchor["_file"] != f"{str(aid).lower()}.anchor.yaml":
        errors.append(f"{where}: file name {anchor['_file']} must be <anchor_id>.anchor.yaml in lowercase")
    if anchor["historical"] is not True:
        errors.append(f"INV13 {where}: every VR-1 anchor must set historical: true")
    for field in ("historical_reason", "decision", "approval_ref", "approved_by"):
        _text(f"INV13 {where}.{field}", anchor[field], errors)
    if isinstance(anchor["historical_reason"], str) and (
        "historical" not in anchor["historical_reason"].lower()
        or re.search(r"(?i)\bnot historical\b|\bcurrent\b", anchor["historical_reason"])
    ):
        errors.append(f"INV13 {where}: historical_reason must say why the evidence is historical")
    if not isinstance(anchor["ratified"], bool):
        errors.append(f"{where}: ratified must be true or false")
    else:
        check_ratification(repo_root, anchor, errors, where)
    if not _is_int(anchor["unit_id"]):
        errors.append(f"{where}: unit_id must be an integer")
    if anchor["state"] not in gen.UNIT_STATES or anchor["state"] == "NOT_STARTED":
        errors.append(f"INV9 {where}: anchored state must be one of the asserted states, got {anchor['state']!r}")
    if anchor["supersedes"] is not None and not isinstance(anchor["supersedes"], str):
        errors.append(f"{where}: supersedes must be null or an anchor id")

    source, locator = anchor["source"], anchor["locator"]
    if not _keys(f"{where}.source", source, SOURCE_KEYS, errors):
        return
    if not isinstance(locator, dict) or locator.get("kind") not in LOCATOR_KEYS:
        errors.append(f"{where}.locator.kind must be one of {sorted(LOCATOR_KEYS)}")
        return
    kind = locator["kind"]
    if not _keys(f"{where}.locator", locator, LOCATOR_KEYS[kind], errors):
        return
    if anchor["authority_kind"] != AUTHORITY_FOR_LOCATOR[kind]:
        errors.append(f"INV12 {where}: authority_kind {anchor['authority_kind']!r} does not match locator {kind}")
    if not isinstance(source["sha256"], str) or not SHA256_RE.match(source["sha256"]):
        errors.append(f"{where}.source.sha256 must be 64 lowercase hex characters")
    if isinstance(source["path"], str):
        try:
            resolved = gen.safe_path(repo_root, source["path"]).relative_to(repo_root.resolve()).as_posix().lower()
        except (gen.RegistryError, ValueError) as exc:
            errors.append(f"INV7 {where}: {exc}")
            return
        if resolved.startswith("docs/verification/") or resolved == "docs/verification":
            errors.append(f"INV7 {where}: source {resolved} must not live in docs/verification (anchors are separate from sources)")

    # INV11/INV12: which authority may support which state.
    state = anchor["state"]
    if state == "CLOSED" and kind not in {"unit_closure_path", "gate_ledger_entry"}:
        errors.append(f"INV11 {where}: {kind} can never support CLOSED")
    if kind == "status_record" and state not in OPEN_STATES:
        errors.append(f"INV12 {where}: status_record supports only {sorted(OPEN_STATES)}")
    if kind == "owner_decision" and state not in {"DEFERRED", "WITHDRAWN"}:
        errors.append(f"INV12 {where}: owner_decision supports only DEFERRED or WITHDRAWN here (the plan's 'bounded open state' is not implemented)")
    if kind in {"unit_closure_path", "gate_ledger_entry"} and state != "CLOSED":
        errors.append(f"INV12 {where}: a closure record supports only CLOSED")
    if state in {"DEFERRED", "WITHDRAWN"} and kind != "owner_decision":
        errors.append(f"INV12 {where}: {state} needs an owner_decision")

    if source.get("path") is None or not isinstance(source["path"], str):
        errors.append(f"{where}.source.path must be a string")
        return
    # A superseded anchor is history: its source may legitimately have changed, so its
    # content and hash are not re-checked. Everything structural still is, and the source
    # must still exist.
    content = not superseded
    try:
        gen.read_source(repo_root, source["path"])
    except gen.RegistryError as exc:
        errors.append(f"{where}: {exc}")
        return
    if content:
        source_digest(repo_root, source, locator, errors, where)

    unit_id = anchor["unit_id"]
    if kind in {"unit_closure_path", "status_record"} and not source["path"].endswith(".md"):
        errors.append(f"{where}: a {kind} source must be a Markdown record")
    if kind in {"owner_decision", "gate_ledger_entry"} and source["path"] != LEDGER_PATH:
        errors.append(f"EG13 {where}: a {kind} source must be {LEDGER_PATH}, not {source['path']}")
    if kind == "unit_closure_path":
        if locator["path"] != source["path"]:
            errors.append(f"INV10 {where}: locator.path must equal source.path")
        if source.get("hash_scope") != "file":
            errors.append(f"{where}: closure anchors hash the whole file")
        if not CLOSURE_PATH_RE.match(str(locator["path"])):
            errors.append(f"INV10 {where}: closure path must be docs/evidence/unit-<N>/closure[-<date>].md: {locator['path']}")
        elif content:
            check_closure(repo_root, str(locator["path"]), unit_id, locator["covered_units"], errors, where)
    elif kind == "gate_ledger_entry":
        mapping = locator["unit_mapping"]
        if not isinstance(mapping, list) or not all(_is_int(n) for n in mapping) or unit_id not in mapping:
            errors.append(f"INV10 {where}: gate-to-unit mapping must be a list of integers that includes unit {unit_id}")
        if source.get("hash_scope") != "ledger_row":
            errors.append(f"{where}: ledger anchors hash the cited row")
        if content:
            try:
                row = gen.ledger_row(gen.read_source(repo_root, source["path"]), str(locator["entry"]))
                if row is None:
                    errors.append(f"INV10 {where}: ledger entry {locator['entry']} not found exactly once")
                elif str(locator["closure_record"]) not in row:
                    errors.append(f"INV10 {where}: ledger entry {locator['entry']} does not link {locator['closure_record']}")
                record = gen.read_source(repo_root, str(locator["closure_record"]))
                if locator["closure_record_sha256"] != gen.sha256_text(record):
                    errors.append(f"INV8 {where}: closure_record_sha256 is stale")
            except gen.RegistryError as exc:
                errors.append(f"{where}: {exc}")
            check_closure(repo_root, str(locator["closure_record"]), unit_id, mapping if isinstance(mapping, list) else [], errors, where)
    elif kind == "status_record":
        if locator["path"] != source["path"]:
            errors.append(f"{where}: locator.path must equal source.path")
        if CLOSURE_PATH_RE.match(source["path"]):
            errors.append(f"INV11 {where}: a closure record cannot serve as a status record")
        if unit_id not in gen.heading_units(str(locator["heading"])):
            errors.append(f"INV12 {where}: heading {locator['heading']!r} does not name unit {unit_id} (ranges do not count)")
        if content:
            check_status_quote(repo_root, anchor, errors, where)
    elif kind == "owner_decision":
        if source.get("hash_scope") != "ledger_row":
            errors.append(f"{where}: decision anchors hash the cited ledger row")
        if content:
            check_decision(repo_root, anchor, errors, where, (unit_names or {}).get(unit_id))


def check_status_quote(repo_root: Path, anchor: dict, errors: list[str], where: str) -> None:
    """The quote must sit in the cited heading's own section and say the asserted state, not deny it."""
    locator, source, state = anchor["locator"], anchor["source"], anchor["state"]
    try:
        text = gen.read_source(repo_root, source["path"])
    except gen.RegistryError as exc:
        errors.append(f"{where}: {exc}")
        return
    section = gen.heading_section(text, str(locator["heading"]))
    if section is None:
        errors.append(f"{where}: heading {locator['heading']!r} not found in {source['path']}")
        return
    quote = locator["state_quote"]
    if not _text(f"INV12 {where}.state_quote", quote, errors):
        return
    if len(quote.strip()) < 12:
        errors.append(f"INV12 {where}: state_quote is too short to be evidence (12 characters minimum)")
    elif quote not in section:
        errors.append(f"INV12 {where}: state_quote is not in the section under heading {locator['heading']!r}")
    else:
        pattern = STATUS_WORDS.get(state)
        found = re.search(pattern, quote) if pattern else None
        if not found:
            errors.append(f"INV12 {where}: state_quote does not say {state} (expected a phrase matching {pattern})")
        elif NEGATION_BEFORE_RE.search(quote[max(0, found.start() - 24) : found.start()]):
            errors.append(f"INV12 {where}: state_quote is negated, so it cannot support {state}")
        elif re.search(
            r"(?i)\b(?:never|no longer|nor|without|wasn't|isn't|was not|were not|did not|does not|any more|anymore|"
            r"should not|shall not|must not|cannot|can't|won't|will not|may not|not be)\b",
            quote,
        ):
            errors.append(f"INV12 {where}: state_quote is negated, so it cannot support {state}")
        elif re.search(r"(?i)(?<!not )\bclosed\b", quote):
            errors.append(f"INV12 {where}: state_quote asserts something is closed, so it cannot support {state}")


def check_decision(repo_root: Path, anchor: dict, errors: list[str], where: str, unit_name: str | None = None) -> None:
    """EG13: the owner's instruction stays distinct from builder-proposed text."""
    locator, source = anchor["locator"], anchor["source"]
    try:
        row = gen.ledger_row(gen.read_source(repo_root, source["path"]), str(locator["decision_id"]))
    except gen.RegistryError as exc:
        errors.append(f"{where}: {exc}")
        return
    if row is None:
        errors.append(f"EG13 {where}: decision {locator['decision_id']} not found exactly once")
        return
    quote = locator["owner_instruction"]
    if not _text(f"EG13 {where}.owner_instruction", quote, errors):
        return
    if len(quote.strip()) < 15:
        errors.append(f"EG13 {where}: owner_instruction must be at least 15 characters")
    if quote not in row:
        errors.append(f"EG13 {where}: owner_instruction is not quoted verbatim in the ledger row")
    cells = gen.table_cells(row)
    if len(cells) < 5:
        errors.append(f"EG13 {where}: ledger row {locator['decision_id']} does not have the 5 expected columns")
        return
    decision_cell, last_cell = cells[3], cells[-1]
    marker = decision_cell.find("Builder-proposed")
    owner_zone = (decision_cell[:marker] if marker >= 0 else decision_cell) + " " + last_cell
    unit_id = anchor["unit_id"]
    state = anchor["state"]
    direction = DIRECTION_WORDS.get(state)
    terms = locator["decision_terms"]
    if not isinstance(terms, list) or not terms or not all(isinstance(t, str) and len(t.strip()) >= 12 for t in terms):
        errors.append(f"EG13 {where}: decision_terms must be a non-empty list of strings of at least 12 characters")
    else:
        for term in terms:
            if term not in owner_zone:
                errors.append(f"EG13 {where}: decision term {term!r} is not in the owner-decided part of the ledger row")
        binding = locator["unit_binding"]
        if direction is None:
            errors.append(f"EG13 {where}: an owner_decision supports only DEFERRED or WITHDRAWN here")
        elif binding == "number":
            pattern = rf"(?i)^units?\s+(?:[0-9]+\s*(?:,|and|&)\s*)*{unit_id}(?![0-9])"
            if not any(len(t) <= 120 and re.search(pattern, t) and re.search(direction, t) for t in terms):
                errors.append(f"EG13 {where}: no decision term says unit {unit_id} is {state.lower()} (needs 'unit(s) ... {unit_id}' and a matching verb)")
        elif isinstance(binding, str) and binding.startswith("name:") and len(binding) >= 9:
            term = binding[5:]
            word = rf"(?<![A-Za-z0-9]){re.escape(term)}(?![A-Za-z0-9])"
            if not unit_name or not re.search(word, unit_name):
                errors.append(f"EG13 {where}: {term!r} is not a whole word of the addendum unit name {unit_name!r}")
            if not any(len(t) <= 80 and re.match(rf"(?i)^\**{re.escape(term)}\b", t) and re.search(direction, t) for t in terms):
                errors.append(f"EG13 {where}: no decision term pairs {term!r} with a {state.lower()} verb")
        else:
            errors.append(f"EG13 {where}: unit_binding must be 'number' or 'name:<term of 4+ characters>'")
    builder = locator["builder_proposed"]
    if not isinstance(builder, list) or not all(isinstance(t, str) and len(t.strip()) >= 20 for t in builder):
        errors.append(f"EG13 {where}: builder_proposed must be a list of descriptions of at least 20 characters")
        return
    if builder and marker < 0:
        errors.append(f"EG13 {where}: builder_proposed is listed but the ledger row has no 'Builder-proposed' label")
    if marker >= 0 and not builder:
        errors.append(f"EG13 {where}: the ledger row labels builder-proposed text that the anchor does not disclose")
    if quote.strip() in last_cell.strip().split(",", 1)[0]:
        errors.append(f"EG13 {where}: owner_instruction is only the name of the decider, not an instruction")
    labelled = re.findall(r"\*\*Owner instruction:\*\*(.*?)(?=\*\*|$)", decision_cell)
    if quote not in last_cell and not any(quote in text for text in labelled):
        errors.append(f"EG13 {where}: owner_instruction must be in the decider cell or follow the 'Owner instruction' label")
    if marker >= 0 and quote in decision_cell[marker:] and quote not in last_cell:
        errors.append(f"EG13 {where}: owner_instruction appears only inside builder-proposed text")
    for item in builder:
        if quote and item.strip() == quote.strip():
            errors.append(f"EG13 {where}: the same text is listed as owner instruction and builder-proposed")


def check_inventory(repo_root: Path, unit: dict, addendum_path: str, addendum_name: str | None, errors: list[str],
                    seen_components: dict[str, int]) -> None:
    uid = unit["id"]
    where = f"unit {uid} component_inventory"
    inv = unit["component_inventory"]
    if not _keys(where, inv, INVENTORY_KEYS, errors, {"classification", "complete", "components"}):
        return
    classification = inv["classification"]
    if classification not in gen.CLASSIFICATIONS:
        errors.append(f"{where}: classification must be one of {gen.CLASSIFICATIONS}")
        return
    components = inv["components"]
    if not isinstance(components, list):
        errors.append(f"{where}: components must be a list")
        return
    if not isinstance(inv["complete"], bool):
        errors.append(f"{where}: complete must be true or false")
    for comp in components:
        if not _keys(f"{where} component", comp, COMPONENT_KEYS, errors):
            continue
        cid = comp["id"]
        if not isinstance(cid, str) or not COMPONENT_ID_RE.match(cid) or not cid.startswith(f"U{uid:03d}-"):
            errors.append(f"INV4 component {cid!r}: id must look like U{uid:03d}-C<n>")
            continue
        if cid in seen_components:
            errors.append(f"INV4 component {cid}: owned by both unit {seen_components[cid]} and unit {uid}")
        seen_components[cid] = uid
        if not _is_int(comp["owner"]) or comp["owner"] != uid:
            errors.append(f"INV4 component {cid}: owner {comp['owner']} is not the containing unit {uid}")
        _text(f"{where} component {cid} name", comp["name"], errors)
    names = [c.get("name") for c in components if isinstance(c, dict)]

    if classification == "EXPANDED_UNAVAILABLE":
        if inv["complete"] is not False:
            errors.append(f"INV5 {where}: an unavailable inventory must not claim completeness")
        if components:
            errors.append(f"INV5 {where}: an unavailable inventory must list no components")
        packets = inv.get("packets")
        reason = inv.get("unavailable_reason")
        if reason not in UNAVAILABLE_REASONS:
            errors.append(f"EG5 {where}: unavailable_reason must be one of {UNAVAILABLE_REASONS}")
        _text(f"EG5 {where}.unavailable_note", inv.get("unavailable_note"), errors)
        if not isinstance(packets, list) or not packets:
            errors.append(f"{where}: an unavailable inventory must name the packet(s) that exist")
            return
        for packet in packets:
            try:
                text = gen.read_source(repo_root, packet)
            except gen.RegistryError as exc:
                errors.append(f"{where}: {exc}")
                continue
            approved = gen.packet_status(text) == "APPROVED"
            rows = gen.parse_capability_rows(text)
            if reason == "UNAPPROVED_PACKET" and approved:
                errors.append(f"EG5 {where}: {packet} is APPROVED, so it cannot be called unapproved")
            if reason == "NO_TABLE" and rows:
                errors.append(f"EG5 {where}: {packet} has a parseable capability table, so it cannot be called NO_TABLE")
        return
    if "unavailable_reason" in inv or "unavailable_note" in inv:
        errors.append(f"EG5 {where}: unavailable_* fields belong to EXPANDED_UNAVAILABLE only")

    if inv["complete"] is not True:
        errors.append(f"{where}: {classification} claims completeness and must set complete: true")
    authority = inv.get("authority")
    if not _text(f"{where}.authority", authority, errors):
        return
    if classification == "UNEXPANDED_PROVISIONAL":
        if authority != addendum_path:
            errors.append(f"EG5 {where}: provisional inventories cite the sequence addendum")
        if names != [addendum_name]:
            errors.append(f"EG5 {where}: the one provisional component must be the addendum unit name {addendum_name!r}, got {names}")
    else:
        try:
            packet_text = gen.read_source(repo_root, authority)
            parsed = gen.parse_capability_rows(packet_text)
        except gen.RegistryError as exc:
            errors.append(f"EG5 {where}: {exc}")
            return
        if gen.packet_status(packet_text) != "APPROVED":
            errors.append(f"EG5 {where}: {authority} is not an APPROVED packet")
        if uid not in gen.packet_units(packet_text):
            errors.append(f"EG5 {where}: {authority} does not name unit {uid} in its title")
        if not parsed:
            errors.append(f"EG5 {where}: no parseable Capability Maturity table in {authority}")
        elif names != parsed:
            errors.append(f"EG5 {where}: components differ from the packet table: registry {names} vs packet {parsed}")


def discover_packets(repo_root: Path) -> dict[int, list[str]]:
    """Map unit numbers to the engineering documents whose title names them."""
    found: dict[int, list[str]] = {}
    directory = repo_root / "docs" / "Engineering Documents"
    if not directory.is_dir():
        return found
    for path in sorted(directory.glob("*.md")):
        try:
            text = path.read_text(encoding="utf-8")
        except (OSError, UnicodeError):
            continue
        for number in gen.packet_units_loose(text):
            found.setdefault(number, []).append(path.relative_to(repo_root).as_posix())
    return found


def validate(registry: dict, anchors: dict[str, dict], repo_root: Path, addendum_text: str | None = None,
             dashboard_text: str | None = None, working_addendum: str | None = None) -> list[str]:
    """Return every violation. An empty list means the registry is valid."""
    errors: list[str] = []
    if not _keys("registry", registry, REGISTRY_KEYS, errors):
        return errors
    if registry["schema"] != gen.REGISTRY_SCHEMA:
        errors.append(f"registry: schema must be {gen.REGISTRY_SCHEMA}")
    authority = registry["sequence_authority"]
    if not _keys("sequence_authority", authority, AUTHORITY_KEYS, errors):
        return errors
    for field in ("repository_revision", "blob", "last_commit"):
        if not isinstance(authority[field], str) or not GIT_ID_RE.match(authority[field]):
            errors.append(f"sequence_authority.{field} must be a 40-character git id")
    if errors:
        return errors

    if addendum_text is None:
        addendum_text, problem = git_blob_text(repo_root, authority["repository_revision"], authority["path"], authority["blob"])
        if problem:
            errors.append(problem)
            return errors
    addendum = gen.parse_addendum(addendum_text)
    if working_addendum is None:
        try:
            working_addendum = gen.read_source(repo_root, authority["path"])
        except gen.RegistryError:
            working_addendum = None
    if working_addendum is not None and gen.parse_addendum(working_addendum) != addendum:
        errors.append("EC1: the working-tree addendum differs from the approved blob (shadowing or an unapproved successor); validate from a clean checkout")

    units = registry["units"]
    if not isinstance(units, list):
        return errors + ["registry.units must be a list"]
    ids = [u.get("id") for u in units if isinstance(u, dict)]
    if any(not _is_int(i) for i in ids):
        errors.append("INV1: unit ids must be integers")
    if len(units) != EXPECTED_TOTAL or len(set(ids)) != len(ids):
        errors.append(f"INV1: expected exactly {EXPECTED_TOTAL} unique unit ids, found {len(units)} units and {len(set(ids))} unique ids")
    if sorted(i for i in ids if isinstance(i, int)) != list(range(1, EXPECTED_TOTAL + 1)):
        errors.append("INV1: unit ids must be exactly 1..102")

    expected_active = {unit_id: (pos, name, dlv) for pos, unit_id, name, dlv in addendum["active"]}
    expected_other = {unit_id: ("DEFERRED" if disp.startswith("Deferred") else "WITHDRAWN", name) for unit_id, (name, disp) in addendum["other"].items()}
    if len(addendum["active"]) != EXPECTED_DISPOSITIONS["ACTIVE"]:
        errors.append(f"EC1: addendum lists {len(addendum['active'])} active units, expected 93")
    if overlap := set(expected_active) & set(expected_other):
        errors.append(f"INV3: addendum lists units both active and withdrawn/deferred: {sorted(overlap)}")

    superseded: dict[str, str] = {}
    for aid, a in anchors.items():
        sup = a.get("supersedes")
        if isinstance(sup, str):
            if sup in superseded:
                errors.append(f"INV20 anchor {aid}: {sup} is already superseded by {superseded[sup]} (supersession must not fork)")
            superseded[sup] = aid
    unit_names = {u["id"]: u["name"] for u in units if isinstance(u, dict) and _is_int(u.get("id")) and isinstance(u.get("name"), str)}
    discovered = discover_packets(repo_root)
    counts = {d: 0 for d in gen.DISPOSITIONS}
    seen_components: dict[str, int] = {}
    anchor_owner: dict[str, int] = {}
    for unit in units:
        if not _keys(f"unit {unit.get('id', '?') if isinstance(unit, dict) else '?'}", unit, UNIT_KEYS, errors):
            continue
        uid = unit["id"]
        where = f"unit {uid}"
        if unit["disposition"] not in gen.DISPOSITIONS:
            errors.append(f"INV3 {where}: disposition must be one of {gen.DISPOSITIONS}")
            continue
        counts[unit["disposition"]] += 1
        if unit["state"] not in gen.UNIT_STATES:
            errors.append(f"{where}: state must be one of {gen.UNIT_STATES}")
            continue
        for field in ("name", "governing_plan"):
            _text(f"{where}.{field}", unit[field], errors)
        for field in ("limitations", "revalidation_triggers", "anchors"):
            if not isinstance(unit[field], list) or not all(isinstance(t, str) and t for t in unit[field]):
                errors.append(f"{where}.{field} must be a list of strings")
        if not isinstance(unit["anchors"], list):
            continue
        if isinstance(unit["revalidation_triggers"], list) and not unit["revalidation_triggers"]:
            errors.append(f"{where}.revalidation_triggers must name at least one trigger")
        free_text = [unit["name"], *(unit["limitations"] if isinstance(unit["limitations"], list) else []),
                     *(unit["revalidation_triggers"] if isinstance(unit["revalidation_triggers"], list) else [])]
        inventory_names = [c.get("name") for c in (unit["component_inventory"].get("components") or [])
                           if isinstance(unit["component_inventory"], dict) and isinstance(c, dict)] if isinstance(unit["component_inventory"], dict) else []
        for text in free_text + inventory_names:
            if isinstance(text, str) and re.search(r"[<>\r\n]", text):
                errors.append(f"{where}: free text must not contain '<', '>' or line breaks (it is rendered into the dashboard): {text[:40]!r}")
        try:
            gen.read_source(repo_root, unit["governing_plan"])
        except gen.RegistryError as exc:
            errors.append(f"{where}: governing_plan {exc}")
        addendum_name = None
        if unit["disposition"] == "ACTIVE":
            if uid not in expected_active:
                errors.append(f"EG3 {where}: not active in the addendum")
            else:
                pos, addendum_name, dlv = expected_active[uid]
                if not _is_int(unit["position"]) or unit["position"] != pos:
                    errors.append(f"EG3 {where}: position {unit['position']} differs from the addendum ({pos})")
                if unit["name"] != addendum_name:
                    errors.append(f"EG3 {where}: name differs from the addendum ({addendum_name!r})")
                if unit["governing_deliverable"] != dlv:
                    errors.append(f"EG3 {where}: governing deliverable differs from the addendum ({dlv})")
            if unit["state"] in {"DEFERRED", "WITHDRAWN"}:
                errors.append(f"INV3 {where}: an active unit cannot be {unit['state']}")
            if unit["required_maturity"] != "Verified":
                errors.append(f"{where}: active units require maturity Verified")
        else:
            if expected_other.get(uid, (None,))[0] != unit["disposition"]:
                errors.append(f"EG3 {where}: disposition {unit['disposition']} differs from the addendum")
            else:
                addendum_name = expected_other[uid][1]
                if unit["name"] != addendum_name:
                    errors.append(f"EG3 {where}: name differs from the addendum ({addendum_name!r})")
            if unit["position"] is not None or unit["governing_deliverable"] is not None:
                errors.append(f"INV3 {where}: a {unit['disposition']} unit has no execution position or deliverable")
            if unit["state"] != unit["disposition"]:
                errors.append(f"INV3 {where}: state must equal disposition {unit['disposition']}")
            if unit["required_maturity"] is not None:
                errors.append(f"{where}: a {unit['disposition']} unit has no required maturity")

        check_inventory(repo_root, unit, authority["path"], addendum_name, errors, seen_components)
        found = discovered.get(uid, [])
        inv = unit.get("component_inventory")
        if found and isinstance(inv, dict):
            if inv.get("classification") == "UNEXPANDED_PROVISIONAL":
                errors.append(f"EG5 {where}: packet {found[0]} exists, so the inventory cannot be UNEXPANDED_PROVISIONAL")
            elif inv.get("classification") == "EXPANDED_UNAVAILABLE":
                for path in found:
                    if path not in (inv.get("packets") or []):
                        errors.append(f"EG5 {where}: packet {path} exists but is not listed")

        # INV9: every non-NOT_STARTED state has a valid, matching anchor.
        if unit["state"] == "NOT_STARTED":
            if unit["anchors"]:
                errors.append(f"INV9 {where}: NOT_STARTED must not cite anchors")
        else:
            matching = [a for a in unit["anchors"] if a in anchors and anchors[a].get("unit_id") == uid and anchors[a].get("state") == unit["state"]]
            if not matching:
                errors.append(f"INV9 {where}: state {unit['state']} has no anchor asserting it")
            for aid in unit["anchors"]:
                if aid in anchors and anchors[aid].get("state") != unit["state"]:
                    errors.append(f"INV20 {where}: anchor {aid} asserts {anchors[aid].get('state')}, conflicting with state {unit['state']}")
                if aid in superseded:
                    errors.append(f"INV20 {where}: anchor {aid} is superseded by {superseded[aid]} and cannot support the state")
        for aid in unit["anchors"]:
            if aid not in anchors:
                errors.append(f"INV9 {where}: anchor {aid} does not exist")
            elif aid in anchor_owner:
                errors.append(f"INV9 {where}: anchor {aid} is cited by units {anchor_owner[aid]} and {uid}")
            else:
                anchor_owner[aid] = uid
                if anchors[aid].get("unit_id") != uid:
                    errors.append(f"INV9 {where}: anchor {aid} belongs to unit {anchors[aid].get('unit_id')}")

    for disposition, expected in EXPECTED_DISPOSITIONS.items():
        if counts[disposition] != expected:
            errors.append(f"INV2: expected {expected} {disposition} units, found {counts[disposition]}")
    for aid in sorted(set(anchors) - set(anchor_owner)):
        head = aid
        hops = 0
        while head in superseded and hops <= len(anchors):
            head, hops = superseded[head], hops + 1
        if head not in anchor_owner:
            errors.append(f"INV9: anchor {aid} is not cited by any unit and is not superseded by a cited one")

    unit_state = {u["id"]: u.get("state") for u in units if isinstance(u, dict) and _is_int(u.get("id"))}
    for anchor in anchors.values():
        locator = anchor.get("locator")
        covered_list = None
        if isinstance(locator, dict):
            if locator.get("kind") == "unit_closure_path":
                covered_list = locator.get("covered_units")
            elif locator.get("kind") == "gate_ledger_entry":
                covered_list = locator.get("unit_mapping")
        if anchor.get("state") == "CLOSED" and anchor.get("anchor_id") not in superseded and isinstance(covered_list, list):
            for covered_unit in covered_list:
                # Another unit on a shared record may have moved on (for example been reopened through a
                # successor anchor), but it must never be left unasserted while this record closes it.
                if unit_state.get(covered_unit) in (None, "NOT_STARTED"):
                    errors.append(f"INV10 anchor {anchor.get('anchor_id')}: covers unit {covered_unit}, which the registry does not assert")
    for anchor in anchors.values():
        check_anchor(repo_root, anchor, errors, unit_names, superseded=anchor.get("anchor_id") in superseded)
    for aid, anchor in anchors.items():
        sup = anchor.get("supersedes")
        if isinstance(sup, str):
            if sup not in anchors:
                errors.append(f"anchor {aid}: supersedes unknown anchor {sup}")
            elif anchors[sup].get("unit_id") != anchor.get("unit_id") or sup == aid:
                errors.append(f"INV20 anchor {aid}: may supersede only another anchor of the same unit")
    for start in anchors:
        seen_chain = {start}
        cursor = anchors[start].get("supersedes")
        while isinstance(cursor, str) and cursor in anchors:
            if cursor in seen_chain:
                errors.append(f"INV20 anchor {start}: supersession cycle through {cursor}")
                break
            seen_chain.add(cursor)
            cursor = anchors[cursor].get("supersedes")

    if dashboard_text is not None and not errors:
        try:
            expected_dashboard = gen.render(registry, {k: v for k, v in anchors.items()}, repo_root)
        except (gen.RegistryError, KeyError, TypeError) as exc:
            errors.append(f"INV19: cannot regenerate the dashboard: {exc}")
        else:
            if gen.normalize(dashboard_text) != expected_dashboard:
                errors.append("INV19: docs/verification/README.md differs from the regenerated dashboard; run scripts/generate-verification-dashboard.py")
    return errors


def recorded_ratifications(anchors: dict[str, dict]) -> int:
    """Ratification records on current anchors; a superseded anchor's record is history."""
    replaced = {a.get("supersedes") for a in anchors.values() if isinstance(a.get("supersedes"), str)}
    return sum(1 for aid, a in anchors.items() if a.get("ratified") is True and aid not in replaced)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--registry", required=True, type=Path)
    parser.add_argument("--dashboard", type=Path, default=None)
    parser.add_argument("--repo-root", type=Path, default=None)
    args = parser.parse_args()
    try:
        registry = gen.load_registry(args.registry)
        anchors = gen.load_anchors(args.registry.resolve().parent / "anchors")
        root = args.repo_root or args.registry.resolve().parents[2]
        dashboard = args.dashboard.read_text(encoding="utf-8") if args.dashboard else None
    except (gen.RegistryError, OSError, UnicodeError) as exc:
        print(f"Verification registry check failed: {exc}", file=sys.stderr)
        return 1
    errors = validate(registry, anchors, root, dashboard_text=dashboard)
    if errors:
        print("Verification registry check failed:", file=sys.stderr)
        for error in sorted(set(errors)):
            print(f"  - {error}", file=sys.stderr)
        return 1
    recorded = recorded_ratifications(anchors)
    print(f"Verification registry check passed: {len(registry['units'])} units, {len(anchors)} anchors "
          f"({recorded} with a recorded ratification; its author is not verified).")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
