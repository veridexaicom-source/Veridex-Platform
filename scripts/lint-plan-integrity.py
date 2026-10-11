#!/usr/bin/env python3
"""Check that a numbered plan's deliverables, gates, and phases agree.

Applies only to plans that carry a deliverable table (rows starting `| D1 |`).
Checks ID continuity, dependency validity and order, gate evidence, phase
ownership, invariant numbering, and dangling references in prose.
"""

from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from lint_plan_common import lint_view, parse_tables, section, sections, skeleton, split_cells  # noqa: E402

ROOT = Path(__file__).resolve().parents[1]

PROOF_CLASSES = {"static", "unit", "integration", "isolated_runtime", "live_runtime"}
ID_RE = re.compile(r"\b(EG|D)(\d+)(?:\s*-\s*(?:EG|D)(\d+))?\b")
D_ROW_RE = re.compile(r"^ {0,3}\|\s*D(\d+)\s*\|")
EG_ROW_RE = re.compile(r"^ {0,3}\|\s*EG(\d+)\s*\|")
# A phase heading is `# Phase <PREFIX>-<n>`: the ingestion plan uses IS, other
# plans their own short prefix. One plan uses one prefix.
PHASE_RE = re.compile(r"(?m)^# Phase ([A-Z]{2,6})-(\d+)\b")
PHASE_FILE_RE = re.compile(r"^[a-z]{2,6}-(\d+)$")


def without_fenced_code(text: str) -> str:
    return lint_view(text)


def cells(line: str) -> list[str]:
    return split_cells(line)


PARENT_REF_RE = re.compile(r"(?<![\w:])parent:[ \t]*(?:D|EG)\d+(?:[ \t]*-[ \t]*(?:D|EG)?\d+)?")


def expand(cell: str, kind: str, errors: list[str], where: str) -> set[int]:
    found: set[int] = set()
    for match in ID_RE.finditer(cell):
        if match.group(1) != kind:
            continue
        start = int(match.group(2))
        end = int(match.group(3)) if match.group(3) else start
        if end < start:
            errors.append(f"{where}: reversed range {match.group(0)}")
            continue
        found.update(range(start, end + 1))
    return found


def section_body(block: str, heading: str) -> str:
    match = re.search(rf"(?ms)^## \d+\. {re.escape(heading)}\s*$(.*?)(?=^## |\Z)", block)
    return match.group(1) if match else ""


def parent_ids(parent: Path) -> tuple[set[int], set[int]]:
    """Deliverable and Exit Gate numbers declared by a parent plan (master plus its phase files)."""
    body = lint_view(load_plan(parent))
    return (
        {int(n) for n in re.findall(r"(?m)^ {0,3}\|\s*D(\d+)\s*\|", body)},
        {int(n) for n in re.findall(r"(?m)^ {0,3}\|\s*EG(\d+)\s*\|", body)},
    )


def compact_integrity_errors(text: str, root: Path | None = None) -> list[str]:
    """Rules only a compact packet is held to: one D1 row, and parent references that resolve to a real parent."""
    errors: list[str] = []
    rows = []
    for header, body in parse_tables(section(text, "## 3. Deliverables")):
        if header and header[0] == "ID":
            rows.extend(body)
    if sections(text, "## 3. Deliverables") != 1 or len(rows) != 1 or rows[0][0] != "D1":
        errors.append("compact profile must contain exactly one deliverable, with ID D1, in the Deliverables table")

    labelled = {skeleton(r[0]): r for _h, body in parse_tables(text) for r in body if r}
    register = labelled.get(skeleton("Parent plan/register"), ["", ""])[1].strip(" `") if skeleton("Parent plan/register") in labelled else ""
    mapping = labelled.get(skeleton("Parent identifiers"), ["", ""])[1].strip(" `") if skeleton("Parent identifiers") in labelled else ""
    has_parent = bool(re.fullmatch(r"[A-Za-z0-9_./ -]+\.md", register)) and not register.startswith(("/", "..")) and ".." not in register.split("/")
    mapped = mapping.lower() not in {"", "none"}
    mapping_ids = re.fullmatch(r"Parent D(\d+) / EG(\d+)", mapping)
    if mapped and not mapping_ids:
        errors.append("Parent identifiers must be 'Parent D<n> / EG<n>' or None")
    body = "\n".join(line for line in text.split("\n") if skeleton(line.lstrip(" |")).startswith("parent identifiers") is False)
    refs = PARENT_REF_RE.findall(body)
    if (refs or mapped) and not has_parent:
        errors.append("parent references require 'Parent plan/register' to name a repository-relative parent plan path (a .md file)")
    if refs and not mapped:
        errors.append("parent: references require a 'Parent identifiers' mapping (not None)")
    if root is not None and has_parent and (refs or mapped):
        parent = root / register
        if not parent.is_file():
            errors.append(f"Parent plan/register {register} does not exist")
        else:
            try:
                have_d, have_eg = parent_ids(parent)
            except (OSError, UnicodeError) as exc:
                errors.append(f"cannot read parent plan {register}: {exc}")
                have_d, have_eg = set(), set()
            wanted_d = {int(m) for ref in refs for m in re.findall(r"D(\d+)", ref)}
            wanted_eg = {int(m) for ref in refs for m in re.findall(r"EG(\d+)", ref)}
            if mapping_ids:
                wanted_d.add(int(mapping_ids.group(1)))
                wanted_eg.add(int(mapping_ids.group(2)))
            errors += [f"parent deliverable D{n} is not declared in {register}" for n in sorted(wanted_d - have_d)]
            errors += [f"parent Exit Gate EG{n} is not declared in {register}" for n in sorted(wanted_eg - have_eg)]
    return errors


def check_text(text: str, root: Path | None = None) -> list[str]:
    text = without_fenced_code(text)
    errors: list[str] = []
    lines = text.splitlines()
    compact = bool(re.search(r"(?m)^ {0,3}\| Profile \| `Compact` \|\s*$", text))

    deliverables: dict[int, set[int]] = {}
    for line in lines:
        match = D_ROW_RE.match(line)
        if not match:
            continue
        number = int(match.group(1))
        row = cells(line)
        if number in deliverables:
            errors.append(f"D{number}: duplicate deliverable row")
        if len(row) not in ({6, 11, 15} if compact else {6, 15}):
            errors.append(
                f"D{number}: expected legacy 6 or canonical 15 columns"
                + (" (11 only in a compact packet)" if not compact else ", or compact 11")
                + f", found {len(row)}"
            )
            continue
        dependency_cell = row[4] if len(row) == 11 else row[5]
        # A compact child cites parent deliverables as `parent:D<n>`; those live in the parent's namespace.
        if compact:
            dependency_cell = PARENT_REF_RE.sub(" ", dependency_cell)
        deliverables[number] = expand(dependency_cell, "D", errors, f"D{number} depends-on")
    if not deliverables:
        return errors + compact_integrity_errors(text, root) if compact else []
    if compact:
        errors.extend(compact_integrity_errors(text, root))

    gates: dict[int, tuple[str, set[int]]] = {}
    for line in lines:
        match = EG_ROW_RE.match(line)
        if not match:
            continue
        number = int(match.group(1))
        row = cells(line)
        if number in gates:
            errors.append(f"EG{number}: duplicate gate row")
        if len(row) not in {6, 10}:
            errors.append(f"EG{number}: expected legacy 6 or canonical 10 columns, found {len(row)}")
            continue
        proof = row[3] if len(row) == 6 else row[5]
        if proof not in PROOF_CLASSES:
            errors.append(f"EG{number}: proof class '{proof}' is not one of {sorted(PROOF_CLASSES)}")
        evidence_cell = row[5] if len(row) == 6 else row[2]
        gates[number] = (proof, expand(evidence_cell, "D", errors, f"EG{number} evidence"))

    max_d, max_eg = max(deliverables), max(gates, default=0)
    for number in range(1, max_d + 1):
        if number not in deliverables:
            errors.append(f"D{number}: missing; deliverable IDs must be contiguous")
    for number in range(1, max_eg + 1):
        if number not in gates:
            errors.append(f"EG{number}: missing; gate IDs must be contiguous")

    for number, deps in deliverables.items():
        for dep in sorted(deps):
            if dep == number:
                errors.append(f"D{number}: depends on itself")
            elif dep not in deliverables:
                errors.append(f"D{number}: depends on undefined D{dep}")
    for number, (_, evidence) in gates.items():
        for ref in sorted(evidence):
            if ref not in deliverables:
                errors.append(f"EG{number}: evidence cites undefined D{ref}")

    # Cycles.
    state: dict[int, int] = {}

    def visit(node: int, trail: list[int]) -> None:
        if state.get(node) == 2:
            return
        if state.get(node) == 1:
            errors.append("dependency cycle: " + " -> ".join(f"D{n}" for n in trail + [node]))
            return
        state[node] = 1
        for dep in sorted(deliverables.get(node, ())):
            if dep in deliverables and dep != node:
                visit(dep, trail + [node])
        state[node] = 2

    for number in sorted(deliverables):
        visit(number, [])

    # Phase ownership.
    starts = list(PHASE_RE.finditer(text))
    prefixes = sorted({start.group(1) for start in starts})
    if len(prefixes) > 1:
        errors.append("phases use more than one prefix: " + ", ".join(prefixes))
    prefix = prefixes[0] if prefixes else "IS"
    d_phase: dict[int, int] = {}
    eg_phase: dict[int, int] = {}
    if compact:
        d_phase = {number: 0 for number in deliverables}
        eg_phase = {number: 0 for number in gates}
    for index, start in enumerate(starts):
        phase = int(start.group(2))
        end = starts[index + 1].start() if index + 1 < len(starts) else len(text)
        block = text[start.start():end]
        scope = re.search(r"(?m)^In:\s*(.*?)\.\s+Out:", section_body(block, "Scope") + " ", re.S)
        if scope:
            declared = expand(scope.group(1), "D", errors, f"Phase {prefix}-{phase} scope")
            listed = expand(section_body(block, "Deliverables"), "D", [], "")
            if declared != listed:
                errors.append(
                    f"Phase {prefix}-{phase}: scope 'In:' and Deliverables disagree on "
                    + ", ".join(f"D{n}" for n in sorted(declared ^ listed))
                )
        for ref in expand(section_body(block, "Deliverables"), "D", errors, f"Phase {prefix}-{phase} deliverables"):
            if ref in d_phase:
                errors.append(f"D{ref}: listed in both Phase {prefix}-{d_phase[ref]} and {prefix}-{phase}")
            d_phase[ref] = phase
        for ref in expand(section_body(block, "Exit Gates"), "EG", errors, f"Phase {prefix}-{phase} gates"):
            if ref in eg_phase:
                errors.append(f"EG{ref}: listed in both Phase {prefix}-{eg_phase[ref]} and {prefix}-{phase}")
            eg_phase[ref] = phase
    if not starts and not compact:
        errors.append("no '# Phase <PREFIX>-n' sections found (for example '# Phase IS-0')")
    for number in deliverables:
        if number not in d_phase:
            errors.append(f"D{number}: not assigned to any phase")
    for number in gates:
        if number not in eg_phase:
            errors.append(f"EG{number}: not assigned to any phase")

    # Dependencies may only point at the same or an earlier phase.
    for number, deps in deliverables.items():
        for dep in deps:
            if number in d_phase and dep in d_phase and d_phase[dep] > d_phase[number]:
                errors.append(
                    f"D{number} ({prefix}-{d_phase[number]}) depends on D{dep} ({prefix}-{d_phase[dep]}), a later phase"
                )

    # Gate evidence must come from the gate's phase or earlier, and touch its own phase.
    covered: set[int] = set()
    for number, (_, evidence) in gates.items():
        covered |= evidence
        if number not in eg_phase:
            continue
        phases = {d_phase[ref] for ref in evidence if ref in d_phase}
        if any(p > eg_phase[number] for p in phases):
            errors.append(f"EG{number} ({prefix}-{eg_phase[number]}) cites evidence from a later phase")
        if phases and eg_phase[number] not in phases:
            errors.append(f"EG{number} ({prefix}-{eg_phase[number]}) cites no deliverable from its own phase")
    for number in deliverables:
        if number not in covered:
            errors.append(f"D{number}: not cited as evidence by any exit gate")

    # Invariants.
    if not compact:
        # The plan-wide invariants are the ones before the first phase heading.
        invariants = section_body(text[: starts[0].start()] if starts else text, "Invariants")
        numbers = [int(n) for n in re.findall(r"(?m)^(\d+)\. ", invariants)]
        if numbers != list(range(1, len(numbers) + 1)):
            errors.append(f"invariants are not numbered 1..N in order: {numbers}")

    # Dangling references anywhere in prose.
    # In a compact packet, parent identifiers live in the parent plan's namespace, not this packet's.
    own_ids = text
    if compact:
        own_ids = PARENT_REF_RE.sub(" ", re.sub(r"(?m)^\| Parent identifiers \|.*$", "", text))
    for match in ID_RE.finditer(own_ids):
        kind, first, last = match.group(1), int(match.group(2)), match.group(3)
        limit = max_d if kind == "D" else max_eg
        for value in (first, int(last) if last else first):
            if value > limit or value < 1:
                errors.append(f"reference {match.group(0)} points outside {kind}1-{kind}{limit}")
                break

    return sorted(set(errors))


def master_for(path: Path) -> Path:
    """Map a phase file inside `<plan>-phases/` back to its master plan."""
    if path.parent.name.endswith("-phases"):
        candidate = path.parent.with_name(path.parent.name[: -len("-phases")] + ".md")
        if candidate.is_file():
            return candidate
    return path


def load_plan(path: Path) -> str:
    """Return the master plan text followed by its `<plan>-phases/<prefix>-<n>.md` files."""
    text = path.read_text(encoding="utf-8")
    phases = path.with_name(path.stem + "-phases")
    if phases.is_dir():
        files = sorted(
            (f for f in phases.glob("*.md") if PHASE_FILE_RE.match(f.stem)),
            key=lambda f: int(PHASE_FILE_RE.match(f.stem).group(1)),  # type: ignore[union-attr]
        )
        for file in files:
            text += "\n\n---\n\n" + file.read_text(encoding="utf-8")
    return text


def check(path: Path) -> list[str]:
    if path.name in {"plan-and-phase-standard.md", "planning-standard.md"} or "templates" in path.parts:
        return []  # Standards and compatibility templates contain placeholder IDs.
    try:
        text = load_plan(master_for(path))
    except (OSError, UnicodeError) as exc:
        return [f"cannot read UTF-8 document: {exc}"]
    return check_text(text, ROOT)


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("paths", nargs="*", help="Plan files to inspect")
    args = parser.parse_args()

    failures: dict[Path, list[str]] = {}
    seen: set[Path] = set()
    for raw in args.paths:
        path = master_for(Path(raw))
        if not path.is_file() or path.resolve() in seen:
            continue
        seen.add(path.resolve())
        errors = check(path)
        if errors:
            failures[path] = errors

    if not failures:
        print("Plan integrity check passed.")
        return 0
    print("Plan integrity check failed:", file=sys.stderr)
    for path, errors in failures.items():
        print(f"- {path}", file=sys.stderr)
        for error in errors:
            print(f"  - {error}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    raise SystemExit(main())
