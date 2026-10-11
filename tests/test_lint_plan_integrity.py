import importlib.util
from pathlib import Path

import pytest

SPEC = importlib.util.spec_from_file_location(
    "lint_plan_integrity", Path("scripts/lint-plan-integrity.py")
)
assert SPEC is not None and SPEC.loader is not None
lint_plan_integrity = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(lint_plan_integrity)

PLAN = Path("docs/Engineering Documents/enterprise-ingestion-service-plan.md")
pytestmark = pytest.mark.skipif(not PLAN.is_file(), reason="ingestion plan not present")


def mutated(old: str, new: str) -> list[str]:
    text = lint_plan_integrity.load_plan(PLAN)
    assert old in text, f"mutation anchor missing: {old!r}"
    return lint_plan_integrity.check_text(text.replace(old, new, 1))


def test_plan_is_consistent() -> None:
    assert lint_plan_integrity.check(PLAN) == []


def test_non_plan_is_ignored(tmp_path: Path) -> None:
    other = tmp_path / "notes.md"
    other.write_text("# Notes\n", encoding="utf-8")
    assert lint_plan_integrity.check(other) == []


def test_undefined_dependency_fails() -> None:
    errors = mutated("| D3-D8 |\n| D10 |", "| D3-D8, D999 |\n| D10 |")
    assert any("undefined D999" in e for e in errors)


def test_later_phase_dependency_fails() -> None:
    errors = mutated("| ingestion service/store | D16, D99 |", "| ingestion service/store | D16, D99, D60 |")
    assert any("later phase" in e for e in errors)


def test_cycle_fails() -> None:
    errors = mutated("| this plan + `docs/architecture/ingestion-service-architecture.md` | None |",
                     "| this plan + `docs/architecture/ingestion-service-architecture.md` | D2 |")
    assert any("cycle" in e for e in errors)


def test_missing_gate_fails() -> None:
    text = lint_plan_integrity.load_plan(PLAN)
    kept = [line for line in text.splitlines() if not line.startswith("| EG30 |")]
    errors = lint_plan_integrity.check_text("\n".join(kept))
    assert any("EG30: missing" in e for e in errors)


def test_invalid_proof_class_fails() -> None:
    errors = mutated("| Source audit | static |", "| Source audit | vibes |")
    assert any("vibes" in e for e in errors)


def test_dangling_reference_fails() -> None:
    errors = mutated("Complete D4 and classify", "Complete D4 and EG999 classify")
    assert any("EG999" in e for e in errors)


def test_unphased_deliverable_fails() -> None:
    errors = mutated("D9-D17, D99-D100, D104.\n", "D9-D17, D99-D100.\n")
    assert any("D104: not assigned to any phase" in e for e in errors)


def test_broken_invariant_numbering_fails() -> None:
    errors = mutated("\n14. Every document", "\n15. Every document")
    assert any("invariants are not numbered" in e for e in errors)


def test_gate_citing_later_phase_fails() -> None:
    errors = mutated("| D1, D5-D8 |\n| EG3 |", "| D1, D5-D8, D60 |\n| EG3 |")
    assert any("later phase" in e for e in errors)


def test_uncovered_deliverable_fails() -> None:
    errors = mutated("| D99-D100, D104 |\n| EG65 |", "| D99-D100 |\n| EG65 |")
    assert "D104: not cited as evidence by any exit gate" in errors


def test_scope_and_deliverables_disagreement_fails() -> None:
    errors = mutated("In: D9-D17, D99-D100, D104. Out:", "In: D9-D17, D99-D100. Out:")
    assert any("scope 'In:' and Deliverables disagree on D104" in e for e in errors)


def copy_plan(tmp_path: Path) -> Path:
    import shutil

    docs = tmp_path / "docs"
    docs.mkdir()
    shutil.copy(PLAN, docs / PLAN.name)
    shutil.copytree(PLAN.with_name(PLAN.stem + "-phases"), docs / (PLAN.stem + "-phases"))
    return docs / PLAN.name


def test_phase_file_is_checked_through_its_master(tmp_path: Path) -> None:
    master = copy_plan(tmp_path)
    phase = master.with_name(master.stem + "-phases") / "is-1.md"
    assert lint_plan_integrity.master_for(phase) == master
    assert lint_plan_integrity.check(phase) == []
    phase.write_text(phase.read_text(encoding="utf-8").replace("D9-D17, D99-D100, D104.", "D9-D17.", 1), encoding="utf-8")
    errors = lint_plan_integrity.check(phase)
    assert any("scope 'In:' and Deliverables disagree" in e for e in errors)


def test_missing_phase_file_fails(tmp_path: Path) -> None:
    master = copy_plan(tmp_path)
    (master.with_name(master.stem + "-phases") / "is-4.md").unlink()
    errors = lint_plan_integrity.check(master)
    assert any("D42: not assigned to any phase" in e for e in errors)


def test_template_placeholders_are_ignored(tmp_path: Path) -> None:
    template = tmp_path / "docs" / "templates" / "example-template.md"
    template.parent.mkdir(parents=True)
    template.write_text("# Example Plan\n\n| D1 | [placeholder] | code | owner | path | D99 |\n", encoding="utf-8")
    assert lint_plan_integrity.check(template) == []


def as_prefix(text: str, prefix: str) -> str:
    """The same plan with its phases renamed from IS-n to <prefix>-n."""
    return text.replace("# Phase IS-", f"# Phase {prefix}-")


def test_other_phase_prefix_is_accepted() -> None:
    # A plan for another unit uses its own prefix (e.g. TA) and is held to
    # every rule exactly as the ingestion plan is.
    text = as_prefix(lint_plan_integrity.load_plan(PLAN), "TA")
    assert "# Phase IS-" not in text
    assert lint_plan_integrity.check_text(text) == []


def test_rules_still_apply_under_another_prefix() -> None:
    text = as_prefix(lint_plan_integrity.load_plan(PLAN), "TA")
    anchor = "| ingestion service/store | D16, D99 |"
    assert anchor in text
    errors = lint_plan_integrity.check_text(text.replace(anchor, "| ingestion service/store | D16, D99, D60 |", 1))
    assert any("later phase" in e and "(TA-" in e for e in errors)


def test_mixed_phase_prefixes_fail() -> None:
    text = lint_plan_integrity.load_plan(PLAN).replace("# Phase IS-1", "# Phase TA-1", 1)
    errors = lint_plan_integrity.check_text(text)
    assert any("more than one prefix: IS, TA" in e for e in errors)


def test_phase_files_with_another_prefix_are_loaded(tmp_path: Path) -> None:
    master = copy_plan(tmp_path)
    phases = master.with_name(master.stem + "-phases")
    for f in sorted(phases.glob("is-*.md")):
        f.write_text(as_prefix(f.read_text(encoding="utf-8"), "TA"), encoding="utf-8")
        f.rename(phases / f.name.replace("is-", "ta-", 1))
    master.write_text(as_prefix(master.read_text(encoding="utf-8"), "TA"), encoding="utf-8")
    assert not list(phases.glob("is-*.md"))
    assert lint_plan_integrity.check(master) == []
    # Removing a renamed phase file is still caught, so the files really are read.
    (phases / "ta-4.md").unlink()
    assert any("D42: not assigned to any phase" in e for e in lint_plan_integrity.check(master))


# ---------------------------------------------------------------------------
# Enterprise File Manager source traceability (sequential build plan v2,
# Sections 8.6 and 8.7, and the unit-sequence addendum).
#
# The identifier sets below are copied from two read-only source documents that
# live outside this repository, so the tests cannot read them. They are the
# regression guard: dropping or double-assigning a source identifier, citing a
# unit that does not exist, losing a preview security assertion, weakening a
# parent gate, or claiming an ordering the addendum does not give, fails here.
# `fm_errors` is pure (document text in, error list out), so the same checks run
# on the real documents and on the deliberately broken copies below.
# ---------------------------------------------------------------------------
import re

V2_PLAN = Path("docs/Engineering Documents/sequential-service-build-plan-v2.md")
ADDENDUM = Path("docs/Engineering Documents/sequential-build-unit-sequence-addendum.md")
FM = pytest.mark.skipif(
    not (V2_PLAN.is_file() and ADDENDUM.is_file()), reason="sequential plan v2 not present"
)

GAPS = {f"F{n}" for n in range(1, 34)}
OBJECTIVES = {f"O-0{n}" for n in range(6)}
TASK_COUNTS = {0: 4, 1: 6, 2: 9, 3: 9, 4: 5, 5: 7}
TASKS = {f"T-0{o}.{t}" for o, n in TASK_COUNTS.items() for t in range(1, n + 1)}
DELIVERABLES = {f"D-0{o}.{t}.1" for o, n in TASK_COUNTS.items() for t in range(1, n + 1)}
GATE_COUNTS = {"A": 4, "B": 4, "C": 5, "D": 4, "E": 4, "F": 2}
GATES = {f"EG-{w}{n}" for w, c in GATE_COUNTS.items() for n in range(1, c + 1)}
WITHDRAWN = {16, 17, 18, 23, 35, 36, 37}
DEFERRED = {21, 22}  # no execution position until an ADR adopts them
INACTIVE = WITHDRAWN | DEFERRED

# Ordering claims the addendum makes for this scope: (earlier unit, later unit).
ADDENDUM_ORDER = [(56, 58), (53, 57), (54, 57), (75, 57), (48, 79), (48, 80), (61, 79)]
# Phrases that carry a security or decision-status assertion; whitespace-normalized.
REQUIRED_PHRASES = (
    "virus scan before conversion",
    "read-only source access",
    "macros disabled",
    "no network egress",
    "unit 56 is verified",
    "supersedes the legal-hold part",
    "lock release never clears a legal hold",
    "candidate constraints",
    "not an owner decision until the gate ledger records it",
)
# Owners that must not drift: a unit that is cited, exists, and is still wrong.
# Each is either security-critical (T-05.1 needs the unit 56 malware scan) or was
# omitted once before (F30). Keys are the first identifier in the row.
EXPECTED_OWNERS = {"F30": 61, "F9": 79, "F28": 87, "F24": 57, "F18": 51, "T-05.3": 57, "T-05.1": 56, "T-05.4": 93, "T-03.1": 98}
# Parent gates that must name the source-gate crosswalk they now carry.
CROSSWALKED_PARENTS = ("EG6", "EG7", "EG8")


def flat(text: str) -> str:
    return " ".join(text.split())


def fm_section(plan: str) -> str:
    start = plan.index("### 8.6 Enterprise File Manager Capability Integration")
    return plan[start : plan.index("\n## 9. ", start)]


def table_rows(block: str) -> list[list[str]]:
    rows = []
    for line in block.splitlines():
        if line.startswith("|") and not set(line.replace("|", "").strip()) <= {"-", " ", ":"}:
            rows.append([c.strip() for c in line.strip().strip("|").split("|")])
    return rows


def numbered_ids(text: str) -> set[str]:
    """Every source identifier in text, with a-b ranges (T, D, EG, F) expanded."""
    found: set[str] = set()
    for m in re.finditer(r"\b(T-0\d)\.(\d)(?:-(?:T-0\d)\.(\d))?", text):
        for n in range(int(m.group(2)), int(m.group(3) or m.group(2)) + 1):
            found.add(f"{m.group(1)}.{n}")
    for m in re.finditer(r"\b(D-0\d)\.(\d)\.1(?:-(?:D-0\d)\.(\d)\.1)?", text):
        for n in range(int(m.group(2)), int(m.group(3) or m.group(2)) + 1):
            found.add(f"{m.group(1)}.{n}.1")
    for m in re.finditer(r"\bEG-([A-F])(\d)(?:-EG-([A-F])(\d))?", text):
        if m.group(3) is None or m.group(3) == m.group(1):
            for n in range(int(m.group(2)), int(m.group(4) or m.group(2)) + 1):
                found.add(f"EG-{m.group(1)}{n}")
        else:
            found.update({f"EG-{m.group(1)}{m.group(2)}", f"EG-{m.group(3)}{m.group(4)}"})
    found.update(re.findall(r"\bO-0\d\b", text))
    for m in re.finditer(r"(?<![\w-])F(\d+)(?:-F(\d+))?\b", text):
        for n in range(int(m.group(1)), int(m.group(2) or m.group(1)) + 1):
            found.add(f"F{n}")
    return found


def unit_numbers(cell: str) -> set[int]:
    found: set[int] = set()
    for m in re.finditer(r"\b(\d{1,3})(?:-(\d{1,3}))?\b", cell):
        found.update(range(int(m.group(1)), int(m.group(2) or m.group(1)) + 1))
    return found


def addendum_units(addendum: str) -> dict[int, int]:
    """Active unit ID -> execution position, from the addendum's first table."""
    rows = re.findall(r"^\|\s*(\d+)\s*\|\s*(\d+)\s*\|[^|]+\|\s*D\d+\s*\|", addendum, re.M)
    return {int(unit): int(pos) for pos, unit in rows}


def fm_errors(plan: str, addendum: str) -> list[str]:
    errors: list[str] = []
    try:
        section = fm_section(plan)
    except ValueError:
        return ["Sections 8.6 and 8.7 are missing"]

    def between(start: str, end: str) -> str:
        head, found, rest = section.partition(start)
        if not found or end not in rest:
            errors.append(f"structure marker missing: {start!r} ... {end!r}")
            return ""
        return rest.split(end)[0]

    gap_table = between("Every source gap F1-F33 appears in exactly one row.", "**Rules carried over")
    objectives = between("#### 8.7.1", "#### 8.7.2")
    tasks = between("#### 8.7.3", "**Preview security rule")
    gates = between("#### 8.7.4", "#### 8.7.5")
    if errors:
        return errors
    units = addendum_units(addendum)

    seen: dict[str, int] = {}
    for row in table_rows(gap_table)[1:]:
        for gap in numbered_ids(row[0]):
            seen[gap] = seen.get(gap, 0) + 1
    errors += [f"gap {g} is not assigned" for g in sorted(GAPS - set(seen))]
    errors += [f"gap {g} is assigned {c} times" for g, c in sorted(seen.items()) if c != 1]
    errors += [f"unknown gap {g}" for g in sorted(set(seen) - GAPS)]

    owned = {
        "objective": (OBJECTIVES, {i for r in table_rows(objectives)[1:] for i in numbered_ids(r[0])}),
        "task": (TASKS, {i for r in table_rows(tasks)[1:] for i in numbered_ids(r[0])}),
        "deliverable": (DELIVERABLES, {i for r in table_rows(tasks)[1:] for i in numbered_ids(r[1])}),
        "gate": (GATES, {i for r in table_rows(gates)[1:] for i in numbered_ids(r[0])}),
    }
    for label, (expected, present) in owned.items():
        errors += [f"{label} {i} has no row" for i in sorted(expected - present)]
        errors += [f"{label} {i} is unknown" for i in sorted(present - expected)]

    for block, column in ((gap_table, 2), (objectives, 2), (tasks, 3)):
        for row in table_rows(block)[1:]:
            cited = unit_numbers(re.sub(r"[A-Za-z]\d+|\bUnit\b", " ", row[column]))
            errors += [f"withdrawn unit {u} cited: {row[column]}" for u in sorted(cited & INACTIVE)]
            errors += [f"unknown unit {u} cited: {row[column]}" for u in sorted(cited - set(units) - INACTIVE)]

    for key, unit in EXPECTED_OWNERS.items():
        owner_rows = [r for b, c in ((gap_table, 2), (tasks, 3)) for r in table_rows(b)[1:] if key in numbered_ids(r[0])]
        if not owner_rows:
            errors.append(f"{key} has no row to check its owner")
        for row in owner_rows:
            column = 2 if key.startswith("F") else 3
            if unit not in unit_numbers(re.sub(r"[A-Za-z]\d+|\bUnit\b", " ", row[column])):
                errors.append(f"{key} must cite unit {unit}: {row[column]}")

    defined_gates = {int(n) for n in re.findall(r"^\|\s*EG(\d+)\s*\|", plan, re.M)}
    for low, high in re.findall(r"\bEG(\d+)(?:-EG(\d+))?\b", section):
        if not set(range(int(low), int(high or low) + 1)) <= defined_gates:
            errors.append(f"undefined parent gate EG{low}-EG{high or low}")

    text = flat(section).lower()
    errors += [f"required phrase lost: {p}" for p in REQUIRED_PHRASES if p not in text]

    for parent in CROSSWALKED_PARENTS:
        row = next((line for line in plan.splitlines() if line.startswith(f"| {parent} |")), "")
        if "Section 8.7.4" not in row:
            errors.append(f"parent gate {parent} does not name Section 8.7.4")

    for earlier, later in ADDENDUM_ORDER:
        if not (earlier in units and later in units and units[earlier] < units[later]):
            errors.append(f"addendum must place unit {earlier} before unit {later}")
    if not INACTIVE.isdisjoint(units):
        errors.append("withdrawn unit appears in the active sequence")
    return errors


def load_fm() -> tuple[str, str]:
    return V2_PLAN.read_text(encoding="utf-8"), ADDENDUM.read_text(encoding="utf-8")


def cut(pattern: str, repl: str = "x"):
    return lambda plan, add: (re.sub(pattern, repl, plan, flags=re.M), add)


def cut_row(pattern: str, target: str = "plan"):
    def mutate(plan: str, add: str) -> tuple[str, str]:
        if target == "plan":
            return re.sub(pattern + r".*\n", "", plan, flags=re.M), add
        return plan, re.sub(pattern + r".*\n", "", add, flags=re.M)

    return mutate


def swap_units(plan: str, add: str) -> tuple[str, str]:
    row56 = re.search(r"^\| (\d+) \| 56 \|", add, re.M)
    row58 = re.search(r"^\| (\d+) \| 58 \|", add, re.M)
    add = add.replace(row56.group(0), "| 9999 | 56 |", 1).replace(row58.group(0), f"| {row56.group(1)} | 58 |", 1)
    return plan, add.replace("| 9999 | 56 |", f"| {row58.group(1)} | 56 |", 1)


FM_MUTATIONS = {
    "drop F30": cut_row(r"^\| F30 \|"),
    "assign F4 twice": cut(r"(?<=\| )F18(?= \| SAML)", "F4, F18"),
    "cite withdrawn unit 36": cut(r"(?<=\| )57 File Manager(?= \| D7 / EG7 \| Adopted)", "57 File Manager, 36"),
    "cite unknown unit 999": cut(r"(?<=\| )61 OCR Service(?= \| D7)", "999 OCR Service"),
    "drop macros assertion": cut(r"macros\s+disabled"),
    "drop no-egress assertion": cut(r"no\s+network\s+egress"),
    "drop unit 56 gate on preview": cut(r"unit\s+56\s+is\s+Verified"),
    "drop legal-hold separation": cut(r"supersedes\s+the\s+legal-hold\s+part"),
    "claim decisions ratified": cut(r"candidate\s+constraints"),
    "drop EG-D3 row": cut_row(r"^\| EG-D3 \|"),
    "drop task T-05.7": cut_row(r"^\| T-05\.7 \|"),
    "drop objective O-04": cut_row(r"^\| O-04 "),
    "undefined parent gate": cut(r"\| 57 \| EG7 \|", "| 57 | EG99 |"),
    "weaken EG7 crosswalk": cut(r"(?<=file-operation, browser, share, notification, preview, and duplicate-detection tests \()Section 8\.7\.4"),
    "remove the task crosswalk heading": cut(r"#### 8\.7\.3 Task and deliverable crosswalk"),
    "remove section 8.6": cut(r"### 8\.6 Enterprise File Manager Capability Integration"),
    "move duplicate detection away from unit 57": cut(r"(?<=authoritative checksums \| )57(?= \| EG7)", "67"),
    "remap F30 to the wrong unit": cut(r"(?<=\| )61 OCR Service(?= \| D7)", "57 OCR Service"),
    "drop the malware-scan owner from T-05.1": cut(r"\| 58, 56 \| EG7 \|", "| 58 | EG7 |"),
    "reverse 56/58 order": swap_units,
    "drop unit 75 from addendum": cut_row(r"^\| \d+ \| 75 \|", target="addendum"),
}


@FM
def test_file_manager_traceability_is_complete() -> None:
    plan, addendum = load_fm()
    assert fm_errors(plan, addendum) == []


@FM
@pytest.mark.parametrize("name", sorted(FM_MUTATIONS))
def test_file_manager_guard_catches_broken_documents(name: str) -> None:
    plan, addendum = load_fm()
    broken_plan, broken_addendum = FM_MUTATIONS[name](plan, addendum)
    assert (broken_plan, broken_addendum) != (plan, addendum), f"mutation {name!r} changed nothing"
    assert fm_errors(broken_plan, broken_addendum), f"guard missed: {name}"


def test_canonical_standard_placeholders_are_ignored() -> None:
    standard = Path("docs/plan-and-phase-standard.md")
    assert standard.is_file()
    assert lint_plan_integrity.check(standard) == []


def test_canonical_table_widths_are_accepted() -> None:
    text = lint_plan_integrity.load_plan(PLAN)
    deliverable = next(line for line in text.splitlines() if line.startswith("| D1 |"))
    gate = next(line for line in text.splitlines() if line.startswith("| EG1 |"))
    canonical_deliverable = "| " + " | ".join(
        lint_plan_integrity.cells(deliverable)
        + ["A", "L", "Test Author", "tests", "Specified", "EG1", "evidence", "rollback", "closed"]
    ) + " |"
    gate_cells = lint_plan_integrity.cells(gate)
    canonical_gate = (
        f"| EG1 | assertion | {gate_cells[5]} | Specified | command | {gate_cells[3]} | threshold | evidence | revision change | PASS |"
    )
    mutated_text = text.replace(deliverable, canonical_deliverable, 1).replace(gate, canonical_gate, 1)
    errors = lint_plan_integrity.check_text(mutated_text)
    assert not any("columns" in error or "proof class" in error for error in errors)


def test_noncanonical_table_widths_fail() -> None:
    text = lint_plan_integrity.load_plan(PLAN)
    deliverable = next(line for line in text.splitlines() if line.startswith("| D1 |"))
    broken = "| " + " | ".join(lint_plan_integrity.cells(deliverable) + ["unexpected"]) + " |"
    errors = lint_plan_integrity.check_text(text.replace(deliverable, broken, 1))
    assert any("expected legacy 6 or canonical 15 columns" in error for error in errors)


def test_rows_inside_fence_do_not_affect_integrity() -> None:
    text = lint_plan_integrity.load_plan(PLAN)
    fenced = text + "\n```markdown\n| D999 | fake | code | owner | path | None |\n| EG999 | fake | test | static | pass | D999 |\n```\n"
    assert lint_plan_integrity.check_text(fenced) == lint_plan_integrity.check_text(text)


def compact_plan(deliverable_rows: str) -> str:
    return f"""# Compact Unit

| Field | Value |
| --- | --- |
| Profile | `Compact` |

## 3. Deliverables

| ID | Outcome | Owner | Type/path | Dependencies | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
{deliverable_rows}

## 6. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | works | D1 | Verified | test | unit | pass | evidence | revision | PASS |
"""


def test_compact_integrity_accepts_one_deliverable() -> None:
    text = compact_plan("| D1 | works | team | code/path | None | tests | Verified | EG1 | evidence | revert | done |")
    assert lint_plan_integrity.check_text(text) == []


def test_compact_integrity_rejects_multiple_deliverables() -> None:
    rows = "\n".join(
        (
            "| D1 | first | team | code/a | None | tests | Verified | EG1 | evidence | revert | done |",
            "| D2 | second | team | code/b | D1 | tests | Verified | EG1 | evidence | revert | done |",
        )
    )
    errors = lint_plan_integrity.check_text(compact_plan(rows))
    assert any("exactly one deliverable" in e for e in errors)


PARENT_ROWS = "| Parent plan/register | docs/parent-plan.md |\n| Parent identifiers | `Parent D7 / EG9` |"


def child_plan(dependency: str, parent_rows: str = PARENT_ROWS) -> str:
    text = compact_plan(f"| D1 | works | team | code/path | {dependency} | tests | Verified | EG1 | evidence | revert | done |")
    return text.replace("| Profile | `Compact` |", "| Profile | `Compact` |\n" + parent_rows, 1) if parent_rows else text


def test_compact_child_may_cite_parent_deliverables() -> None:
    assert lint_plan_integrity.check_text(child_plan("parent:D6")) == []


def test_compact_child_unqualified_missing_dependency_still_fails() -> None:
    assert any("D6" in e for e in lint_plan_integrity.check_text(child_plan("D6")))


# N1: parent: handling is compact-only, anchored, and needs a declared parent
def test_n1_parent_refs_do_not_hide_dangling_references_in_full_plans() -> None:
    text = lint_plan_integrity.load_plan(PLAN)
    row = next(line for line in text.splitlines() if line.startswith("| D4 |"))
    cells = lint_plan_integrity.cells(row)
    cells[5] = cells[5] + ", parent:D999"
    broken = "| " + " | ".join(cells) + " |"
    assert any("D999" in e for e in lint_plan_integrity.check_text(text.replace(row, broken, 1)))
    assert any("EG999" in e for e in lint_plan_integrity.check_text(text + "\nSee parent:EG999.\n"))
    assert any("EG999" in e for e in lint_plan_integrity.check_text(text + "\nSee nonparent:EG999.\n"))
    assert any("D999" in e for e in lint_plan_integrity.check_text(text + "\n| Parent identifiers | D999 EG999 |\n"))


def test_n1_parent_prefix_must_be_anchored() -> None:
    errors = lint_plan_integrity.check_text(child_plan("nonparent:D6"))
    assert any("D6" in e for e in errors)


@pytest.mark.parametrize("register", ("None", "[reference or `None`]", "parent plan", ""))
def test_n1_parent_refs_need_a_declared_parent_path(register: str) -> None:
    rows = f"| Parent plan/register | {register} |\n| Parent identifiers | `Parent D7 / EG9` |"
    assert any("Parent plan/register" in e for e in lint_plan_integrity.check_text(child_plan("parent:D6", rows)))


def test_n1_parent_refs_need_an_identifier_mapping() -> None:
    rows = "| Parent plan/register | docs/parent-plan.md |\n| Parent identifiers | None |"
    assert any("Parent identifiers" in e for e in lint_plan_integrity.check_text(child_plan("parent:D6", rows)))
    assert any("Parent identifiers" in e for e in lint_plan_integrity.check_text(child_plan("None", PARENT_ROWS.replace("Parent D7 / EG9", "whatever"))))
    assert any("Parent plan/register" in e for e in lint_plan_integrity.check_text(child_plan("parent:D6", "")))


# N6 (integrity side): the deliverables table holds exactly one D1 row
@pytest.mark.parametrize("row_id", ("D-2", "D1a", "D2"))
def test_n6_integrity_hidden_second_deliverable_fails(row_id: str) -> None:
    text = child_plan("None")
    row = next(line for line in text.splitlines() if line.startswith("| D1 |"))
    errors = lint_plan_integrity.check_text(text.replace(row, row + "\n" + row.replace("| D1 |", f"| {row_id} |", 1), 1))
    assert any("exactly one deliverable" in e for e in errors), errors


def test_n6_integrity_only_non_d_rows_still_fails() -> None:
    text = child_plan("None")
    row = next(line for line in text.splitlines() if line.startswith("| D1 |"))
    assert any("exactly one deliverable" in e for e in lint_plan_integrity.check_text(text.replace(row, row.replace("| D1 |", "| D-1 |", 1), 1)))


def test_eleven_column_rows_are_compact_only() -> None:
    text = child_plan("None").replace("| Profile | `Compact` |", "| Profile | `Full` |", 1)
    row = next(line for line in text.splitlines() if line.startswith("| D1 |"))
    legacy = "| D2 | works | code | team | path | None |"
    assert any("11 only in a compact packet" in e for e in lint_plan_integrity.check_text(text.replace(row, row + "\n" + legacy, 1)))


# ---------------------------------------------------------------------------
# Tier 2 review 3 (M2, M5, M6)
# ---------------------------------------------------------------------------
ROOT = Path.cwd()
REAL_PARENT = "docs/plan-and-phase-standard.md"


def test_m2_indented_row_counts_as_a_deliverable() -> None:
    text = child_plan("None")
    row = next(line for line in text.splitlines() if line.startswith("| D1 |"))
    errors = lint_plan_integrity.check_text(text.replace(row, row + "\n   " + row.replace("| D1 |", "| D2 |", 1), 1))
    assert any("exactly one deliverable" in e for e in errors), errors


def test_m5_a_bad_d1_row_still_reports_its_error() -> None:
    text = child_plan("None")
    row = next(line for line in text.splitlines() if line.startswith("| D1 |"))
    bad = row.rstrip("|").rstrip() + " | extra |"
    errors = lint_plan_integrity.check_text(text.replace(row, bad, 1))
    assert any("columns" in e for e in errors), errors


def test_m5_escaped_pipe_stays_inside_its_cell() -> None:
    text = child_plan("None")
    row = next(line for line in text.splitlines() if line.startswith("| D1 |"))
    ok = row.replace("| tests |", "| tests a\\|b |", 1)
    assert ok != row
    assert lint_plan_integrity.check_text(text.replace(row, ok, 1)) == []


@pytest.fixture()
def parent_with_ids(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> str:
    """A real parent plan inside the repository root, so the register path is repository-relative."""
    parent = Path("docs") / "evidence" / "_tmp_parent_plan_for_tests.md"
    parent.parent.mkdir(parents=True, exist_ok=True)
    parent.write_text("# Parent\n\n| D6 | a | b | c | d | None |\n| D7 | a | b | c | d | None |\n| EG9 | a | b | static | e | PASS |\n", encoding="utf-8")
    yield parent.as_posix()
    parent.unlink()


def test_m6_parent_references_resolve_against_the_parent(parent_with_ids: str) -> None:
    rows = f"| Parent plan/register | {parent_with_ids} |\n| Parent identifiers | `Parent D7 / EG9` |"
    assert lint_plan_integrity.check_text(child_plan("parent:D6", rows), ROOT) == []
    errors = lint_plan_integrity.check_text(child_plan("parent:D12345", rows), ROOT)
    assert any("D12345 is not declared" in e for e in errors), errors
    errors = lint_plan_integrity.check_text(child_plan("parent:D6", rows.replace("D7 / EG9", "D999 / EG999")), ROOT)
    assert any("D999" in e for e in errors) and any("EG999" in e for e in errors), errors


@pytest.mark.parametrize("register", ("docs/evidence/ghost-plan.md", "docs/Engineering Documents/also-missing.md"))
def test_m6_missing_parent_plan_fails(register: str) -> None:
    rows = f"| Parent plan/register | {register} |\n| Parent identifiers | `Parent D7 / EG9` |"
    assert any("does not exist" in e for e in lint_plan_integrity.check_text(child_plan("parent:D6", rows), ROOT))


@pytest.mark.parametrize("register", ("../../nonexistent/ghost.md", "/etc/passwd.md", "docs/../../x.md"))
def test_m6_parent_path_must_stay_inside_the_repository(register: str) -> None:
    rows = f"| Parent plan/register | {register} |\n| Parent identifiers | `Parent D7 / EG9` |"
    assert any("repository-relative" in e for e in lint_plan_integrity.check_text(child_plan("parent:D6", rows), ROOT))
