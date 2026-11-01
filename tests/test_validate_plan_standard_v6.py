import fnmatch
import importlib.util
import re
import shutil
import sys
from pathlib import Path

import pytest


SPEC = importlib.util.spec_from_file_location(
    "validate_plan_standard_v6", Path("scripts/validate-plan-standard-v6.py")
)
assert SPEC is not None and SPEC.loader is not None
validator = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(validator)


def fixture(tmp_path: Path) -> Path:
    for relative in validator.FILES.values():
        target = tmp_path / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(relative, target)
    return tmp_path


def edit(root: Path, name: str, change) -> None:
    path = root / validator.FILES[name]
    path.write_text(change(path.read_text(encoding="utf-8")), encoding="utf-8", newline="\n")


def activation_row(root: Path) -> str:
    ledger = (root / validator.FILES["ledger"]).read_text(encoding="utf-8")
    return next(line for line in ledger.splitlines() if validator.ACTIVATION_ROW_TEXT in line)


def errors_for(root: Path, needle: str) -> bool:
    return any(needle in error for error in validator.check(root))


def test_repository_bundle_passes() -> None:
    assert validator.check(Path.cwd()) == []


def test_unreadable_file_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    (root / validator.FILES["standard"]).unlink()
    assert errors_for(root, "unreadable UTF-8 file")


@pytest.mark.parametrize("name", sorted(validator.PINS))
def test_pinned_file_mutation_fails_closed(tmp_path: Path, name: str) -> None:
    root = fixture(tmp_path)
    edit(root, name, lambda text: text + "\nmutation\n")
    assert errors_for(root, f"pinned {name} hash changed") or errors_for(root, f"immutable historical {name} hash changed")


@pytest.mark.parametrize("change", [lambda t: t + " ", lambda t: t.replace("Specified", "Specifled", 1), lambda t: t[:-1]], ids=["space", "one-letter", "last-byte"])
def test_a_one_byte_change_to_the_standard_fails_the_pin(tmp_path: Path, change) -> None:
    root = fixture(tmp_path)
    edit(root, "standard", change)
    assert errors_for(root, f"{validator.FILES['standard']}: pinned standard hash changed")


def test_the_standard_pin_equals_the_file_and_the_adapter_checker_pin() -> None:
    adapter = importlib.util.spec_from_file_location("adapters_for_pin", Path("scripts/check-build-phase-adapters.py"))
    assert adapter is not None and adapter.loader is not None
    module = importlib.util.module_from_spec(adapter)
    adapter.loader.exec_module(module)
    assert validator.sha256(validator.FILES["standard"]) == validator.PINS["standard"] == module.STANDARD_SHA256


def test_missing_packet_section_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit(root, "template", lambda text: text.replace("## 11. Security and Privacy", "## Security and Privacy", 1))
    assert errors_for(root, "exact 16-section scaffold")


def test_decisions_section_out_of_place_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit(root, "template", lambda text: text.replace("\n## Decisions\n", "\n## Choices\n", 1))
    assert errors_for(root, "Decisions section must sit between Document Control and section 1")


def test_planner_model_weakening_of_the_standard_fails_closed(tmp_path: Path) -> None:
    # The standard still carries its own Planner-model rule and the validator still checks it.
    # The guide no longer has one (5.9: any approved model may write a plan), so AGENTS.md is not checked for it.
    root = fixture(tmp_path)
    edit(root, "standard", lambda text: text.replace("The Planner role\n  MUST run on", "The Planner role\n  SHOULD run on", 1))
    assert errors_for(root, "missing required text: The Planner role MUST run on Claude Opus 5.5")


# The guide's required strings (AOG-1 install, guide v0.6 text): the standard-where-silent clause of 1.2 and points 5.8,
# 6.21, 6.22 and 12.3. They are copied here on purpose: a validator that quietly rewrote its own list would differ from
# this table. Each string is a prefix of the whole guide line, so the validator accepts later wording after it.
GUIDE_STRINGS = (
    "the plan standard (`docs/plan-and-phase-standard.md`) where this guide does not address the point",
    "- **5.8** No 16-section scaffold or registry. No separate approval record file: approval is recorded in the PR (2.7, 6.21).",
    "- **6.21** Tier A plan approval follows the required reviews. The agent sends one approval A-item naming the plan, revision label and full 40-character commit SHA, and records the owner's reply under 2.7.",
    "- **6.22** Plan approval authorizes no execution.",
    "- **12.3** Six states, in order: Specified, Coded, Declared, Reconciled, Running, Verified.",
)


def test_the_validator_requires_exactly_the_five_guide_strings() -> None:
    assert validator.REQUIRED["agents"] == GUIDE_STRINGS
    joined = "\n".join(validator.REQUIRED["agents"])
    # The old contract's expectations are gone: a Planner row naming Opus 5.5, the "yes" sentence, the approval-record
    # merge sentences, and the Maturity Register section no longer exist in the guide.
    for stale in ("| Planner |", "Opus 5.5", "Replies such as", "never qualify", "## Maturity Register", "owner-approval-"):
        assert stale not in joined, stale


@pytest.mark.parametrize("snippet", GUIDE_STRINGS)
def test_each_guide_string_is_present_in_the_real_guide_and_removing_it_fails(tmp_path: Path, snippet: str) -> None:
    guide = Path("AGENTS.md").read_text(encoding="utf-8")
    assert snippet in re.sub(r"\s+", " ", guide)
    root = fixture(tmp_path)
    pattern = r"\s+".join(re.escape(word) for word in snippet.split())
    edit(root, "agents", lambda text: re.sub(pattern, "REMOVED", text))
    assert errors_for(root, f"{validator.FILES['agents']}: missing required text: {snippet}")


@pytest.mark.parametrize("snippet", GUIDE_STRINGS)
def test_each_guide_string_fails_when_weakened_in_place(tmp_path: Path, snippet: str) -> None:
    root = fixture(tmp_path)
    word = next(w for w in re.findall(r"[A-Za-z]{4,}", snippet) if w not in {"plan", "guide", "this", "standard"})
    edit(root, "agents", lambda text: text.replace(snippet, snippet.replace(word, word + "x", 1), 1))
    assert errors_for(root, f"missing required text: {snippet}")


def test_template_without_a_fence_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit(root, "template", lambda text: text.replace("```markdown", "```text"))
    assert errors_for(root, "packet template fence is missing")


@pytest.mark.parametrize(
    ("name", "snippet"),
    [(name, snippet) for name, snippets in validator.REQUIRED.items() for snippet in snippets],
)
def test_every_required_text_is_enforced(tmp_path: Path, name: str, snippet: str) -> None:
    root = fixture(tmp_path)
    pattern = r"\s+".join(re.escape(word) for word in snippet.split())  # the text may be wrapped
    edit(root, name, lambda text: re.sub(pattern, "REMOVED", text))
    assert errors_for(root, f"missing required text: {snippet}")


def test_a_rewrap_does_not_hide_a_rule_but_a_change_does(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit(root, "standard", lambda text: text.replace("Tier B pass 4 or 5 needs a\nrecorded owner-approved reason.", "Tier B pass 4 or 5 needs\na recorded owner-approved reason.", 1))
    # The pin catches the rewrap's bytes; the required-text check itself must not.
    assert [e for e in validator.check(root) if "pinned standard hash changed" not in e] == []
    edit(root, "standard", lambda text: text.replace("Tier B pass 4 or 5 needs", "Tier B pass 4 or 5 may need", 1))
    assert errors_for(root, "missing required text: Tier B pass 4 or 5 needs")


def test_activation_or_role_weakening_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit(root, "standard", lambda text: text.replace("an agent MUST NOT merge this activation", "an agent may merge this activation", 1))
    edit(root, "profile", lambda text: text.replace("| Security Reviewer |", "| Security Observer |", 1))
    assert errors_for(root, "agent MUST NOT merge")
    assert errors_for(root, "Security Reviewer")


def test_core_sections_must_be_one_through_twelve(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit(root, "standard", lambda text: text + "\n## 13. Extra\n")
    assert errors_for(root, "core sections must be exactly 1 through 12")


def test_a_proposed_standard_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit(root, "standard", lambda text: text.replace("| Owner | Platform Engineering |", "| Owner | Platform Engineering PROPOSED |", 1))
    assert errors_for(root, "still marks the standard proposed")


STATES = validator.STATES


POINT_12_3 = GUIDE_STRINGS[-1]
STATE_LIST = ", ".join(STATES)
STATE_ORDER_ERROR = "point 12.3 must list the six maturity states in order"


def test_the_real_guide_lists_the_six_states_in_the_validator_order() -> None:
    assert STATES == ("Specified", "Coded", "Declared", "Reconciled", "Running", "Verified")
    assert POINT_12_3 in Path("AGENTS.md").read_text(encoding="utf-8").splitlines()
    assert STATE_LIST in POINT_12_3


def reorder_12_3(*swap: str):
    def mutate(text: str) -> str:
        first, second = swap
        marker = "\0"
        changed = POINT_12_3.replace(first, marker).replace(second, first).replace(marker, second)
        assert changed != POINT_12_3
        return text.replace(POINT_12_3, changed, 1)

    return mutate


@pytest.mark.parametrize(
    "mutate",
    [
        reorder_12_3("Specified", "Coded"),
        reorder_12_3("Reconciled", "Running"),
        reorder_12_3("Specified", "Verified"),
        lambda t: t.replace(POINT_12_3, POINT_12_3.replace("Specified, ", "", 1), 1),
        lambda t: t.replace(POINT_12_3, POINT_12_3.replace(", Verified.", ".", 1), 1),
        lambda t: t.replace(POINT_12_3, POINT_12_3.replace("Verified.", "Verified, Recovered.", 1), 1),
        lambda t: t.replace(POINT_12_3, POINT_12_3.replace("Six states", "Seven states", 1), 1),
        lambda t: t.replace(POINT_12_3, POINT_12_3.replace("Declared, ", "Declared, Declared, ", 1), 1),
        lambda t: t.replace(POINT_12_3, POINT_12_3 + " ", 1),
        lambda t: t.replace(POINT_12_3 + "\n", "", 1),
        lambda t: t.replace(POINT_12_3, "  " + POINT_12_3, 1),
    ],
    ids=[
        "swap-first-two",
        "swap-reconciled-running",
        "swap-ends",
        "state-missing-first",
        "state-missing-last",
        "seventh-state-added",
        "count-word-changed",
        "state-repeated",
        "trailing-space",
        "point-deleted",
        "indented",
    ],
)
def test_point_12_3_with_the_states_changed_fails_closed(tmp_path: Path, mutate) -> None:
    root = fixture(tmp_path)
    edit(root, "agents", mutate)
    assert errors_for(root, STATE_ORDER_ERROR)


def test_a_state_list_in_another_line_does_not_stand_in_for_point_12_3(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit(root, "agents", lambda t: t.replace(POINT_12_3 + "\n", "- **12.3** Maturity states are optional.\n- **12.3.9** " + POINT_12_3[len("- **12.3** "):] + "\n", 1))
    assert errors_for(root, STATE_ORDER_ERROR)


def standard_section_4(root: Path) -> str:
    return validator.section((root / validator.FILES["standard"]).read_text(encoding="utf-8"), "## 4. Capability maturity")


@pytest.mark.parametrize("state", STATES)
def test_a_state_the_standard_defines_twice_fails_closed(tmp_path: Path, state: str) -> None:
    root = fixture(tmp_path)
    row = next(line for line in standard_section_4(root).splitlines() if line.startswith(f"| {state} |"))
    edit(root, "standard", lambda text: text.replace(row + "\n", row + "\n" + row + "\n", 1))
    assert errors_for(root, f"Section 4 must define {state} exactly once")


@pytest.mark.parametrize("state", STATES)
def test_a_state_the_standard_does_not_define_fails_closed(tmp_path: Path, state: str) -> None:
    root = fixture(tmp_path)
    row = next(line for line in standard_section_4(root).splitlines() if line.startswith(f"| {state} |"))
    edit(root, "standard", lambda text: text.replace(row + "\n", "", 1))
    assert errors_for(root, f"Section 4 must define {state} exactly once")


def test_the_standard_section_4_heading_is_what_the_check_reads(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit(root, "standard", lambda text: text.replace("## 4. Capability maturity", "## 4. Capability levels", 1))
    errors = validator.check(root)
    assert sum("exactly once" in e for e in errors) == len(STATES), errors


def test_the_old_comparison_of_meanings_between_guide_and_standard_is_gone(tmp_path: Path) -> None:
    # Guide 1.2 ranks the guide above the standard, and the guide gives no per-state meanings (finding F-08).
    # Rewording a meaning in the standard must therefore not fail on a comparison with the guide; only the pin sees it.
    root = fixture(tmp_path)
    edit(root, "standard", lambda text: text.replace("Desired workloads are available", "Workloads exist", 1))
    errors = validator.check(root)
    assert [e for e in errors if "pinned standard hash changed" not in e] == []
    assert any("pinned standard hash changed" in e for e in errors)


def edit_ledger(root: Path, change) -> None:
    edit(root, "ledger", change)


def replace_row(root: Path, new_row: str) -> None:
    row = activation_row(root)
    edit_ledger(root, lambda text: text.replace(row, new_row, 1))


def test_activation_ledger_row_removal_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    edit_ledger(root, lambda text: text.replace(row + "\n", "", 1))
    assert errors_for(root, "exactly one decision row must activate")


def test_duplicate_activation_ledger_row_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    duplicate = re.sub(r"^\| O\d+ \|", "| O9996 |", row)
    edit_ledger(root, lambda text: text.replace(row + "\n", row + "\n" + duplicate + "\n", 1))
    assert errors_for(root, "found 2")


def test_activation_row_must_have_five_cells(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    cells = validator.table_cells(row)
    replace_row(root, "| " + " | ".join(cells[:2] + cells[3:]) + " |")
    assert errors_for(root, "five cells")


def test_an_unspaced_pipe_that_adds_a_sixth_cell_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    replace_row(root, row.replace("Rollback:", "Rollback|:", 1))
    assert errors_for(root, "five cells")


def test_activation_row_must_directly_follow_the_table(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    edit_ledger(root, lambda text: text.replace(row, "\n" + row, 1))
    assert errors_for(root, "must follow the previous table row directly")


def test_activation_row_inside_a_code_fence_or_comment_does_not_count(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    edit_ledger(root, lambda text: text.replace(row + "\n", "", 1) + "\n```\n" + row + "\n```\n")
    assert errors_for(root, "exactly one decision row must activate")

    root = fixture(tmp_path / "comment")
    row = activation_row(root)
    edit_ledger(root, lambda text: text.replace(row + "\n", "", 1) + "\n<!--\n" + row + "\n-->\n")
    assert errors_for(root, "exactly one decision row must activate")


def test_activation_row_must_not_hide_text_in_an_html_comment(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    replace_row(root, row.replace("Rollback:", "<!-- hidden --> Rollback:", 1))
    assert errors_for(root, "must not contain an HTML comment")


def test_activation_row_must_link_the_pull_request(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit_ledger(root, lambda text: text.replace(validator.ACTIVATION_ROW_PR, "https://example.invalid/pull/728", 1))
    assert errors_for(root, "Decided by cell must link")


def test_a_longer_pull_request_number_is_not_the_link(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    cells = validator.table_cells(row)
    changed = cells[4].replace(validator.ACTIVATION_ROW_PR, validator.ACTIVATION_ROW_PR + "1")
    replace_row(root, row.replace(cells[4], changed, 1))
    assert errors_for(root, "Decided by cell must link")


def test_activation_row_must_stay_owner_only(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    # Edit the activation row itself: an earlier activation row (O90) ends with the same sentence.
    row = activation_row(root)
    replace_row(root, row.replace(validator.ACTIVATION_ROW_END, "An agent may merge it.", 1))
    assert errors_for(root, "must state that it is owner-only")


def test_activation_sentence_must_be_in_the_decision_cell(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    cells = validator.table_cells(row)
    swapped = [cells[0], cells[1], cells[3], cells[2], cells[4]]
    replace_row(root, "| " + " | ".join(swapped) + " |")
    assert errors_for(root, "must be in the Decision cell")


def test_interior_edit_of_the_activation_row_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    assert "2026-12-11" in row
    replace_row(root, row.replace("2026-12-11", "2099-12-11", 1))
    assert errors_for(root, "activation row text changed")


def test_activation_row_must_name_every_profile_role(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    replace_row(root, row.replace("Adversarial Reviewer", "Reviewer", 1))
    assert errors_for(root, "does not name the profile role Adversarial Reviewer")


def test_activation_row_may_not_reuse_an_existing_id(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    replace_row(root, re.sub(r"^\| O\d+ \|", "| O12 |", row))
    assert errors_for(root, "decision row O12 appears 2 times")


def test_later_ledger_rows_do_not_break_the_bundle(tmp_path: Path) -> None:
    # The ledger is append-only, so every later decision lands after the activation row.
    root = fixture(tmp_path)
    row = activation_row(root)
    later = "| O9998 | 2099-01-01 | A later decision. | Context. | Owner. |"
    edit_ledger(root, lambda text: text.replace(row + "\n", row + "\n" + later + "\n", 1))
    assert validator.check(root) == []


def test_the_activation_row_may_take_any_id(tmp_path: Path) -> None:
    # The row takes the next free ID when the owner merges, which another pull request may have used.
    root = fixture(tmp_path)
    row = activation_row(root)
    replace_row(root, re.sub(r"^\| O\d+ \|", "| O9997 |", row))
    assert validator.check(root) == []


def test_a_module_in_scripts_that_shadows_the_standard_library_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    (root / "scripts").mkdir()
    (root / "scripts" / "hashlib.py").write_text("def sha256(*a):\n    pass\n", encoding="utf-8")
    (root / "tests" / "json").mkdir(parents=True)
    assert errors_for(root, "scripts/hashlib.py: shadows the standard library module hashlib")
    assert errors_for(root, "tests/json: shadows the standard library module json")


def test_a_decision_row_that_leaves_a_comment_open_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    ledger = (root / validator.FILES["ledger"]).read_text(encoding="utf-8").splitlines()
    previous = ledger[ledger.index(row) - 1]
    edit_ledger(root, lambda text: text.replace(previous, previous + " <!--", 1))
    assert errors_for(root, "must not leave an HTML comment open")


@pytest.mark.parametrize("opener", ["```", "~~~", "<!--"])
def test_a_ledger_that_ends_inside_a_fence_or_comment_fails_closed(tmp_path: Path, opener: str) -> None:
    root = fixture(tmp_path)
    edit_ledger(root, lambda text: text + "\n" + opener + "\n")
    assert errors_for(root, "unclosed")


def test_a_tilde_fence_hides_a_decision_row_only_while_it_is_balanced(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    edit_ledger(root, lambda text: text.replace(row + "\n", "", 1) + "\n~~~\n" + row + "\n~~~\n")
    assert errors_for(root, "exactly one decision row must activate")


def test_an_extension_module_that_shadows_the_standard_library_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    (root / "scripts").mkdir(exist_ok=True)
    (root / "scripts" / "hashlib.abi3.so").write_bytes(b"")
    (root / "json.py").write_text("", encoding="utf-8")
    assert errors_for(root, "scripts/hashlib.abi3.so: shadows the standard library module hashlib")
    assert errors_for(root, "./json.py: shadows the standard library module json")


@pytest.mark.parametrize("fence", ["    ```", "```", "~~~"])
def test_a_decision_row_the_parser_would_skip_is_refused(tmp_path: Path, fence: str) -> None:
    root = fixture(tmp_path)
    edit_ledger(root, lambda text: text + "\n" + fence + "\n| O9990 | 2026-10-21 | x | y | z |\n" + fence + "\n")
    assert errors_for(root, "sit inside a code fence or HTML comment")


@pytest.mark.parametrize("indent", ["", " ", "   "])
def test_an_indented_duplicate_decision_row_is_still_a_duplicate(tmp_path: Path, indent: str) -> None:
    root = fixture(tmp_path)
    edit_ledger(root, lambda text: text + "\n" + indent + "| O90 | 2026-10-21 | x | y | z |\n")
    assert errors_for(root, "decision row O90 appears 2 times")


def run_main(monkeypatch, capsys, root: Path) -> tuple[int, str]:
    monkeypatch.setattr(sys, "argv", ["validate-plan-standard-v6.py", "--root", str(root)])
    code = validator.main()
    return code, capsys.readouterr().out


def test_command_line_exit_codes(tmp_path: Path, monkeypatch, capsys) -> None:
    good = fixture(tmp_path / "good")
    code, out = run_main(monkeypatch, capsys, good)
    assert (code, out) == (0, "Standard 9.0.0 activation bundle passed.\n")

    bad = fixture(tmp_path / "bad")
    edit(bad, "archive", lambda text: text + "\nmutation\n")
    code, out = run_main(monkeypatch, capsys, bad)
    assert code == 1 and out.startswith("Standard 9.0.0 validation failed:") and "archive hash changed" in out


def code_owned(path: str) -> bool:
    for line in Path(".github/CODEOWNERS").read_text(encoding="utf-8").splitlines():
        if not line.strip() or line.startswith("#"):
            continue
        pattern = line.split()[0].lstrip("/")
        if (pattern.endswith("/") and path.startswith(pattern)) or fnmatch.fnmatch(path, pattern):
            return True
    return False


def test_bundle_validator_and_its_tests_are_code_owned() -> None:
    # Standard 7.0.0 Section 8: independent ownership review for the standard, validators and adapters.
    governed = [relative.as_posix() for relative in validator.FILES.values()]
    governed += [
        "scripts/validate-plan-standard-v6.py",
        "tests/test_validate_plan_standard_v6.py",
        "tests/test_lint_plan_template.py",
        "tests/test_lint_plan_integrity.py",
        "tests/test_lint_pr_governance.py",
        "scripts/requirements-plan-tests.txt",
        "scripts/requirements-lint.txt",
        "scripts/lint-wave6-network-deferral.py",
        "tests/test_wave6_network_deferral.py",
    ]
    assert [path for path in governed if not code_owned(path)] == []


def ci_step(name: str) -> str:
    workflow = Path(".github/workflows/ci.yml").read_text(encoding="utf-8")
    blocks = [block for block in workflow.split("\n      - name: ") if block.startswith(name)]
    assert len(blocks) == 1, name
    return blocks[0]


def test_ci_runs_the_bundle_validator_isolated_and_blocking() -> None:
    step = ci_step("Validate Standard 6.0.0 activation bundle")
    assert "run: python3 -I scripts/validate-plan-standard-v6.py" in step
    assert "steps.filter.outputs.all == 'true' || steps.filter.outputs.plan == 'true'" in step
    assert "continue-on-error" not in step


def test_ci_runs_this_test_file_in_the_plan_job() -> None:
    step = ci_step("Unit-test the plan linters and ingestion contracts")
    assert "tests/test_validate_plan_standard_v6.py" in step
    assert "steps.filter.outputs.plan == 'true'" in step


@pytest.mark.parametrize("text", sorted(validator.PRIOR_ACTIVATION_ROWS))
def test_an_edit_to_an_earlier_activation_row_fails_closed(tmp_path: Path, text: str) -> None:
    # Row O90 holds exceptions B, C and D; extending an expiry must fail CI.
    root = fixture(tmp_path)
    row = next(line for line in (root / validator.FILES["ledger"]).read_text(encoding="utf-8").splitlines() if text in line)
    assert "2026-11-02" in row
    edit_ledger(root, lambda ledger: ledger.replace(row, row.replace("2026-11-02", "2027-11-02", 1), 1))
    assert errors_for(root, "its terms are pinned")


@pytest.mark.parametrize("text", sorted(validator.PRIOR_ACTIVATION_ROWS))
def test_an_earlier_activation_row_removed_or_duplicated_fails_closed(tmp_path: Path, text: str) -> None:
    root = fixture(tmp_path)
    row = next(line for line in (root / validator.FILES["ledger"]).read_text(encoding="utf-8").splitlines() if text in line)
    edit_ledger(root, lambda ledger: ledger.replace(row + "\n", "", 1))
    assert errors_for(root, "found 0")
    root = fixture(tmp_path / "dup")
    edit_ledger(root, lambda ledger: ledger + "\n" + re.sub(r"^\| O\d+ \|", "| O9995 |", row) + "\n")
    assert errors_for(root, "found 2")


@pytest.mark.parametrize("text", sorted(validator.PRIOR_ACTIVATION_ROWS))
def test_an_earlier_activation_row_renumbered_or_moved_fails_closed(tmp_path: Path, text: str) -> None:
    root = fixture(tmp_path)
    row = next(line for line in (root / validator.FILES["ledger"]).read_text(encoding="utf-8").splitlines() if text in line)
    edit_ledger(root, lambda ledger: ledger.replace(row, re.sub(r"^\| O\d+ \|", "| O9000 |", row), 1))
    assert errors_for(root, "its terms are pinned")
    root = fixture(tmp_path / "moved")
    edit_ledger(root, lambda ledger: ledger.replace(row + "\n", "", 1) + "\nA paragraph.\n\n" + row + "\n")
    assert errors_for(root, "must follow the previous table row directly")


@pytest.mark.parametrize(
    "restored",
    [
        "Changes to this standard are batched into at most one activation per UTC\ncalendar month.",
        "At most one activation per UTC calendar month is allowed.",
    ],
)
def test_restoring_the_monthly_activation_limit_fails_closed(tmp_path: Path, restored: str) -> None:
    # Standard 9.0.0 Section 12 removed the monthly limit; writing it back, even rewrapped, must fail.
    root = fixture(tmp_path)
    edit(root, "standard", lambda t: t.replace("Rollback of an activated standard", restored + "\n\nRollback of an activated standard", 1))
    assert errors_for(root, "removed rule restored")


def test_the_seven_zero_zero_archive_is_immutable(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit(root, "archive_7", lambda t: t + "\n")
    assert errors_for(root, "immutable historical archive_7 hash changed")
