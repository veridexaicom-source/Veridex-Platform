"""Tests for the VR-1 verification registry (plan EG1-EG21).

Every check is exercised both ways: the committed registry must pass, and each
mutation of it must be rejected for the stated reason. Offline: reads the
repository and its git object database only.
"""

from __future__ import annotations

import copy
import os
import importlib.util
import re
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
REGISTRY = ROOT / "docs/verification/units.yaml"
DASHBOARD = ROOT / "docs/verification/README.md"


def _load(name: str, filename: str):
    spec = importlib.util.spec_from_file_location(name, ROOT / "scripts" / filename)
    module = importlib.util.module_from_spec(spec)
    sys.modules[name] = module
    spec.loader.exec_module(module)  # type: ignore[union-attr]
    return module


gen = _load("vr_generator", "generate-verification-dashboard.py")
val = _load("vr_validator", "validate-verification-registry.py")

CLOSED_LINE = '**Closed:** 2026-10-09, on the repository owner\'s instruction ("close unit 99").'
BASE_REGISTRY = gen.load_registry(REGISTRY)
BASE_ANCHORS = gen.load_anchors(REGISTRY.parent / "anchors")
AUTHORITY = BASE_REGISTRY["sequence_authority"]
ADDENDUM_TEXT, _problem = val.git_blob_text(ROOT, AUTHORITY["repository_revision"], AUTHORITY["path"], AUTHORITY["blob"])


def check(registry=None, anchors=None, dashboard=None, working=None):
    return val.validate(
        copy.deepcopy(BASE_REGISTRY if registry is None else registry),
        copy.deepcopy(BASE_ANCHORS if anchors is None else anchors),
        ROOT,
        addendum_text=ADDENDUM_TEXT,
        dashboard_text=dashboard,
        working_addendum=working,
    )


def unit(registry, uid):
    return next(u for u in registry["units"] if u["id"] == uid)


def mutated(fn):
    registry, anchors = copy.deepcopy(BASE_REGISTRY), copy.deepcopy(BASE_ANCHORS)
    fn(registry, anchors)
    return check(registry, anchors)


def has(errors, fragment):
    return any(fragment in e for e in errors)


class CommittedRegistry(unittest.TestCase):
    def test_committed_registry_and_dashboard_pass(self):
        self.assertEqual([], check(dashboard=DASHBOARD.read_text(encoding="utf-8"), working=None))

    def test_ec1_blob_is_readable_and_matches(self):
        self.assertIsNotNone(ADDENDUM_TEXT, _problem)
        self.assertEqual(len(gen.parse_addendum(ADDENDUM_TEXT)["active"]), 93)

    def test_counts_and_disposition_sets(self):  # EG1, EG2, EG3
        units = BASE_REGISTRY["units"]
        self.assertEqual([u["id"] for u in units], sorted(range(1, 103)))
        by = lambda d: sorted(u["id"] for u in units if u["disposition"] == d)
        self.assertEqual(len(by("ACTIVE")), 93)
        self.assertEqual(by("DEFERRED"), [21, 22])
        self.assertEqual(by("WITHDRAWN"), [16, 17, 18, 23, 35, 36, 37])

    def test_unit_51_is_blocked_not_closed(self):
        self.assertEqual(unit(BASE_REGISTRY, 51)["state"], "BLOCKED")

    def test_units_3_and_11_stay_open(self):
        for uid in (3, 11):
            self.assertEqual(unit(BASE_REGISTRY, uid)["state"], "IN_PROGRESS")

    def test_closed_set(self):
        closed = sorted(u["id"] for u in BASE_REGISTRY["units"] if u["state"] == "CLOSED")
        self.assertEqual(closed, [1, 2, 4, 5, 6, 7, 8, 9, 10, 12])


class InventoryMutations(unittest.TestCase):
    def test_missing_unit_rejected(self):  # EG1
        self.assertTrue(has(mutated(lambda r, a: r["units"].pop()), "INV1"))

    def test_duplicate_unit_rejected(self):  # EG1
        self.assertTrue(has(mutated(lambda r, a: r["units"].append(copy.deepcopy(r["units"][0]))), "INV1"))

    def test_disposition_count_rejected(self):  # EG2
        def mut(r, a):
            unit(r, 21)["disposition"] = "ACTIVE"

        errors = mutated(mut)
        self.assertTrue(has(errors, "INV2") or has(errors, "EG3"))

    def test_disposition_differs_from_addendum(self):  # EG3
        def mut(r, a):
            u = unit(r, 22)
            u["disposition"], u["state"] = "WITHDRAWN", "WITHDRAWN"

        self.assertTrue(has(mutated(mut), "EG3"))

    def test_position_and_name_must_match_addendum(self):  # EG3
        def mut(r, a):
            unit(r, 5)["position"] = 99
            unit(r, 6)["name"] = "Renamed"

        errors = mutated(mut)
        self.assertTrue(has(errors, "position 99"))
        self.assertTrue(has(errors, "name differs"))

    def test_component_owned_twice_rejected(self):  # EG4
        def mut(r, a):
            unit(r, 2)["component_inventory"]["components"][0]["id"] = "U001-C1"

        self.assertTrue(has(mutated(mut), "INV4"))

    def test_component_owner_must_be_containing_unit(self):  # EG4
        def mut(r, a):
            unit(r, 2)["component_inventory"]["components"][0]["owner"] = 3

        self.assertTrue(has(mutated(mut), "INV4"))

    def test_machine_readable_must_match_packet(self):  # EG5
        def mut(r, a):
            unit(r, 11)["component_inventory"]["components"].pop()

        self.assertTrue(has(mutated(mut), "EG5"))

    def test_machine_readable_cannot_cite_unparseable_packet(self):  # EG5
        def mut(r, a):
            unit(r, 11)["component_inventory"]["authority"] = "docs/Engineering Documents/temporal-worker-service-plan.md"

        self.assertTrue(has(mutated(mut), "EG5"))

    def test_provisional_component_must_be_unit_name(self):  # EG5
        def mut(r, a):
            unit(r, 2)["component_inventory"]["components"][0]["name"] = "Something else"

        self.assertTrue(has(mutated(mut), "EG5"))

    def test_unavailable_cannot_claim_completeness(self):  # EG6
        def mut(r, a):
            unit(r, 52)["component_inventory"]["complete"] = True

        self.assertTrue(has(mutated(mut), "INV5"))

    def test_unavailable_cannot_list_components(self):  # EG6
        def mut(r, a):
            unit(r, 52)["component_inventory"]["components"] = [{"id": "U052-C1", "name": "x", "owner": 52}]

        self.assertTrue(has(mutated(mut), "INV5"))

    def test_provisional_cannot_disclaim_completeness(self):
        def mut(r, a):
            unit(r, 2)["component_inventory"]["complete"] = False

        self.assertTrue(has(mutated(mut), "complete: true"))

    def test_unknown_registry_keys_rejected(self):  # INV14: no current-state fields can be added
        def mut(r, a):
            unit(r, 1)["current_maturity"] = {"Verified": "Yes"}

        self.assertTrue(has(mutated(mut), "unknown keys"))

    def test_withdrawn_unit_cannot_be_closed(self):
        def mut(r, a):
            unit(r, 17)["state"] = "CLOSED"

        self.assertTrue(has(mutated(mut), "INV3"))


class AnchorMutations(unittest.TestCase):
    def test_anchor_inside_source_directory_rejected(self):  # EG7
        def mut(r, a):
            a["U001-CLOSED-1"]["source"]["path"] = "docs/verification/units.yaml"
            a["U001-CLOSED-1"]["locator"]["path"] = "docs/verification/units.yaml"

        self.assertTrue(has(mutated(mut), "INV7"))

    def test_path_escape_rejected(self):  # EG7 / safety
        def mut(r, a):
            a["U001-CLOSED-1"]["source"]["path"] = "../outside.md"

        self.assertTrue(has(mutated(mut), "must be normalized") or has(mutated(mut), "escapes the repository"))

    def test_backslash_path_rejected(self):
        def mut(r, a):
            a["U001-CLOSED-1"]["source"]["path"] = r"docs\evidence\unit-1\closure.md"

        self.assertTrue(has(mutated(mut), "repository-relative"))

    def test_boolean_unit_id_rejected(self):  # INV1
        def mut(r, a):
            unit(r, 1)["id"] = True

        self.assertTrue(has(mutated(mut), "integers"))

    def test_absolute_path_rejected(self):
        def mut(r, a):
            a["U001-CLOSED-1"]["source"]["path"] = "C:/Windows/win.ini"

        self.assertTrue(has(mutated(mut), "repository-relative"))

    def test_stale_hash_rejected(self):  # EG8
        def mut(r, a):
            a["U001-CLOSED-1"]["source"]["sha256"] = "0" * 64

        self.assertTrue(has(mutated(mut), "INV8"))

    def test_stale_ledger_row_hash_rejected(self):  # EG8
        def mut(r, a):
            a["U017-WITHDRAWN-1"]["source"]["sha256"] = "f" * 64

        self.assertTrue(has(mutated(mut), "INV8"))

    def test_ledger_hash_is_per_row_so_appends_do_not_break_it(self):  # EG8
        ledger = gen.read_source(ROOT, "docs/evidence/gate-ledger.md")
        row = gen.ledger_row(ledger, "O43")
        self.assertEqual(gen.sha256_text(row), BASE_ANCHORS["U017-WITHDRAWN-1"]["source"]["sha256"])
        self.assertEqual(gen.ledger_row(ledger + "\n| O999 | x | y | z | w |\n", "O43"), row)

    def test_crlf_does_not_change_hashes(self):  # EG8 (Windows checkouts)
        self.assertEqual(gen.sha256_text("a\r\nb\r\n"), gen.sha256_text("a\nb\n"))

    def test_closed_without_anchor_rejected(self):  # EG9
        def mut(r, a):
            unit(r, 1)["anchors"] = []

        self.assertTrue(has(mutated(mut), "INV9"))

    def test_closed_with_anchor_for_other_state_rejected(self):  # EG9
        def mut(r, a):
            unit(r, 51)["state"] = "CLOSED"

        self.assertTrue(has(mutated(mut), "INV9"))

    def test_not_started_with_anchor_rejected(self):  # EG9
        def mut(r, a):
            unit(r, 1)["state"] = "NOT_STARTED"

        self.assertTrue(has(mutated(mut), "INV9"))

    def test_orphan_anchor_rejected(self):  # EG9
        def mut(r, a):
            extra = copy.deepcopy(a["U001-CLOSED-1"])
            extra["anchor_id"] = "U001-CLOSED-2"
            extra["_file"] = "u001-closed-2.anchor.yaml"
            a["U001-CLOSED-2"] = extra

        self.assertTrue(has(mutated(mut), "not cited by any unit"))

    def test_anchor_for_another_unit_rejected(self):  # EG9
        def mut(r, a):
            unit(r, 2)["anchors"] = ["U001-CLOSED-1"]

        self.assertTrue(has(mutated(mut), "INV9"))

    def test_multi_unit_closure_must_name_every_unit(self):  # EG10
        def mut(r, a):
            a["U008-CLOSED-1"]["locator"]["covered_units"] = [8]

        self.assertTrue(has(mutated(mut), "covered_units"))

    def test_multi_unit_closure_cannot_support_unlisted_unit(self):  # EG10
        def mut(r, a):
            unit(r, 12)["anchors"] = ["U012-CLOSED-1"]
            a["U012-CLOSED-1"]["source"]["path"] = "docs/evidence/unit-8-9/closure.md"
            a["U012-CLOSED-1"]["locator"]["path"] = "docs/evidence/unit-8-9/closure.md"
            a["U012-CLOSED-1"]["source"]["sha256"] = a["U008-CLOSED-1"]["source"]["sha256"]
            a["U012-CLOSED-1"]["locator"]["covered_units"] = [8, 9]

        self.assertTrue(has(mutated(mut), "does not identify unit 12"))

    def test_closure_path_pattern_enforced(self):  # EG10
        def mut(r, a):
            a["U001-CLOSED-1"]["source"]["path"] = "docs/evidence/unit-51/exit-gate-status.md"
            a["U001-CLOSED-1"]["locator"]["path"] = "docs/evidence/unit-51/exit-gate-status.md"

        self.assertTrue(has(mutated(mut), "closure path must be"))

    def test_closure_parser(self):  # EG10
        good = "# Units 8 and 9 (x): closure\n\n" + CLOSED_LINE + "\n| a | **PASS** |\n"
        self.assertEqual(gen.parse_closure(good), {"units": {8, 9}, "closed_line": True, "failures": []})
        self.assertEqual(gen.parse_closure("# Units 3-5 closure\n")["units"], set())  # ranges are never expanded
        self.assertEqual(gen.parse_closure("# Unit 4 (Root): closure\n")["units"], {4})
        self.assertFalse(gen.parse_closure("# Unit 4 closure\n\nNo closed line.\n")["closed_line"])
        self.assertTrue(gen.parse_closure("# Unit 4\n**Closed:** x\n| r | **FAIL** |\n")["failures"])
        self.assertTrue(gen.parse_closure("# Unit 4\n**Closed:** x\n| r | **Not met** |\n")["failures"])

    def _closure_errors(self, body: str, unit_id: int = 99, covered=None) -> list[str]:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "docs/evidence/unit-99").mkdir(parents=True)
            (root / "docs/evidence/unit-99/closure.md").write_text(body, encoding="utf-8")
            errors: list[str] = []
            val.check_closure(root, "docs/evidence/unit-99/closure.md", unit_id, [99] if covered is None else covered, errors, "fixture")
            return errors

    def test_closure_semantics_through_the_validator(self):  # EG10
        self.assertEqual(self._closure_errors("# Unit 99 (Thing): closure\n\n" + CLOSED_LINE + "\n"), [])
        self.assertTrue(has(self._closure_errors("# Unit 99 (Thing): closure\n\nNo closed line.\n"), "Closed"))
        self.assertTrue(has(self._closure_errors("# Unit 99 (Thing): closure\n\n**Closed:** x\n| r | **FAIL** |\n"), "failing verdict"))
        self.assertTrue(has(self._closure_errors("# Thing closure\n\n**Closed:** x\n"), "title does not identify"))
        self.assertTrue(has(self._closure_errors("# Unit 98 (Other): closure\n\n**Closed:** x\n"), "does not identify unit 99"))
        self.assertTrue(has(self._closure_errors("# Unit 99 closure\n\n**Closed:** x\n", covered=[99, 100]), "covered_units"))

    def test_status_record_cannot_close(self):  # EG11
        def mut(r, a):
            unit(r, 51)["state"] = "CLOSED"
            a["U051-BLOCKED-1"]["state"] = "CLOSED"

        errors = mutated(mut)
        self.assertTrue(has(errors, "INV11"))

    def test_owner_decision_cannot_close(self):  # EG11
        def mut(r, a):
            unit(r, 17)["state"] = "CLOSED"
            unit(r, 17)["disposition"] = "ACTIVE"
            a["U017-WITHDRAWN-1"]["state"] = "CLOSED"

        self.assertTrue(has(mutated(mut), "INV11"))

    def test_closure_record_cannot_support_open_state(self):  # EG11
        def mut(r, a):
            unit(r, 1)["state"] = "IN_PROGRESS"
            a["U001-CLOSED-1"]["state"] = "IN_PROGRESS"

        self.assertTrue(has(mutated(mut), "INV12"))

    def test_status_record_cannot_withdraw(self):  # EG11
        def mut(r, a):
            unit(r, 51)["state"] = "WITHDRAWN"
            a["U051-BLOCKED-1"]["state"] = "WITHDRAWN"

        self.assertTrue(has(mutated(mut), "INV12"))

    def test_authority_kind_must_match_locator(self):  # EG11
        def mut(r, a):
            a["U051-BLOCKED-1"]["authority_kind"] = "closure_record"

        self.assertTrue(has(mutated(mut), "INV12"))

    def test_status_heading_must_exist(self):
        def mut(r, a):
            a["U003-IN_PROGRESS-1"]["locator"]["heading"] = "No such heading"

        self.assertTrue(has(mutated(mut), "heading"))

    def test_historical_flag_and_approval_fields_required(self):  # EG12
        for field, value in (("historical", False), ("historical_reason", ""), ("decision", ""),
                             ("approval_ref", ""), ("approved_by", " ")):
            with self.subTest(field=field):
                def mut(r, a, field=field, value=value):
                    a["U001-CLOSED-1"][field] = value

                self.assertTrue(has(mutated(mut), "INV13"), field)

    def test_ratified_cannot_name_pending_approver(self):  # EG12
        def mut(r, a):
            a["U051-BLOCKED-1"]["ratified"] = True

        self.assertTrue(has(mutated(mut), "ratification"))

    def test_missing_anchor_key_rejected(self):  # EG12
        def mut(r, a):
            del a["U001-CLOSED-1"]["approved_by"]

        self.assertTrue(has(mutated(mut), "missing keys"))

    def test_anchor_file_name_must_match_id(self):
        def mut(r, a):
            a["U001-CLOSED-1"]["_file"] = "other.anchor.yaml"

        self.assertTrue(has(mutated(mut), "file name"))


class DecisionAttribution(unittest.TestCase):
    def test_owner_instruction_must_be_quoted_verbatim(self):  # EG13
        def mut(r, a):
            a["U017-WITHDRAWN-1"]["locator"]["owner_instruction"] = "drop everything"

        self.assertTrue(has(mutated(mut), "verbatim"))

    def test_builder_text_must_be_disclosed(self):  # EG13
        def mut(r, a):
            a["U016-WITHDRAWN-1"]["locator"]["builder_proposed"] = []

        self.assertTrue(has(mutated(mut), "does not disclose"))

    def test_undisclosed_label_cannot_be_invented(self):  # EG13
        def mut(r, a):
            a["U035-WITHDRAWN-1"]["locator"]["builder_proposed"] = ["a made up description of reasons"]

        self.assertTrue(has(mutated(mut), "no 'Builder-proposed' label"))

    def test_builder_text_cannot_be_the_owner_instruction(self):  # EG13
        def mut(r, a):
            quote = a["U016-WITHDRAWN-1"]["locator"]["owner_instruction"]
            a["U016-WITHDRAWN-1"]["locator"]["builder_proposed"] = [quote]

        self.assertTrue(has(mutated(mut), "same text"))

    def test_decision_terms_must_appear(self):  # EG13
        def mut(r, a):
            a["U021-DEFERRED-1"]["locator"]["decision_terms"] = ["units 99 and 100 are deferred"]

        self.assertTrue(has(mutated(mut), "decision term"))

    def test_real_decisions_keep_the_distinction(self):  # EG13
        for aid in ("U016-WITHDRAWN-1", "U017-WITHDRAWN-1", "U021-DEFERRED-1"):
            self.assertTrue(BASE_ANCHORS[aid]["locator"]["builder_proposed"], aid)
        self.assertEqual(BASE_ANCHORS["U035-WITHDRAWN-1"]["locator"]["builder_proposed"], [])


class Authority(unittest.TestCase):
    def test_blob_mismatch_rejected(self):  # EC1
        _, problem = val.git_blob_text(ROOT, AUTHORITY["repository_revision"], AUTHORITY["path"], "0" * 40)
        self.assertIn("blob mismatch", problem)

    def test_unknown_revision_rejected(self):  # EC1
        _, problem = val.git_blob_text(ROOT, "1" * 40, AUTHORITY["path"], AUTHORITY["blob"])
        self.assertIn("cannot resolve", problem)

    def test_shadowing_working_copy_rejected(self):  # EC1
        shadow = ADDENDUM_TEXT.replace("| 3 | 11 | Node identity", "| 3 | 99 | Node identity")
        self.assertTrue(has(check(working=shadow), "shadowing"))

    def test_working_copy_prose_change_is_tolerated(self):  # EC1: only the tables are authority
        edited = ADDENDUM_TEXT + "\nAn added unit-register row.\n"
        self.assertFalse(has(check(working=edited), "shadowing"))

    def test_duplicate_yaml_key_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "dup.yaml"
            path.write_text("a: 1\na: 2\n", encoding="utf-8")
            with self.assertRaises(gen.RegistryError):
                gen.load_yaml(path)

    def test_path_traversal_helper(self):
        for bad in ("../x", "/etc/passwd", "C:/x", "", "a/../../x", "./x", "docs/./x", "a//b", "a/../b"):
            with self.subTest(path=bad), self.assertRaises(gen.RegistryError):
                gen.safe_path(ROOT, bad)


FIXTURE_CLOSURE = """# Unit 99 (Thing): closure

**Closed:** 2026-10-09, fixture.

## Capability maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Thing | Yes | Yes | N/A (ansible-owned; alternative: role tests) | N/A | Yes | No | `Verified` | `Running` | x |

## Evidence Manifest

| Evidence |
| --- |
| fixture |
"""


class HistoricalDerivation(unittest.TestCase):
    def test_canonical_tables_are_parsed(self):  # EG15
        rows = gen.derive_historical_maturity(FIXTURE_CLOSURE)
        self.assertEqual(
            rows["Thing"],
            ("Yes (historical)", "Yes (historical)", "N/A (historical; ansible-owned; alternative: role tests)",
             "UNKNOWN", "Yes (historical)", "No"),
        )

    def test_bare_na_is_unknown(self):  # INV18
        self.assertEqual(gen.derive_historical_maturity(FIXTURE_CLOSURE)["Thing"][3], "UNKNOWN")

    def test_missing_tables_yield_none(self):  # EG16
        self.assertIsNone(gen.derive_historical_maturity("# Unit 4 closure\n\n| a | b |\n"))
        self.assertIsNone(gen.derive_historical_maturity(FIXTURE_CLOSURE.replace("## Evidence Manifest", "## Something else")))

    def test_ambiguous_tables_yield_none(self):  # EG16
        self.assertIsNone(gen.derive_historical_maturity(FIXTURE_CLOSURE + "\n## Capability maturity\n"))
        self.assertIsNone(gen.derive_historical_maturity(FIXTURE_CLOSURE.replace("| Thing |", "| Thing |", 1) + "\n## Evidence Manifest\n"))

    def test_duplicate_capability_row_yields_none(self):  # EG16
        row = "| Thing | Yes | Yes | N/A | N/A | Yes | No | `Verified` | `Running` | x |\n"
        self.assertIsNone(gen.derive_historical_maturity(FIXTURE_CLOSURE.replace("\n## Evidence Manifest", row + "\n## Evidence Manifest")))

    def test_real_closures_have_no_canonical_tables(self):  # EG16: nothing is inferred
        for unit_row in BASE_REGISTRY["units"]:
            if unit_row["state"] != "CLOSED":
                continue
            for aid in unit_row["anchors"]:
                path = BASE_ANCHORS[aid]["locator"]["path"]
                self.assertIsNone(gen.derive_historical_maturity(gen.read_source(ROOT, path)), path)

    def test_historical_maturity_never_reaches_current_view(self):  # EG17
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "docs/evidence/unit-99").mkdir(parents=True)
            (root / "docs/evidence/unit-99/closure.md").write_text(FIXTURE_CLOSURE, encoding="utf-8")
            registry = {
                "sequence_authority": {"repository_revision": "a" * 40, "path": "p", "blob": "b" * 40},
                "units": [{
                    "id": 99, "position": 1, "name": "Thing", "disposition": "ACTIVE", "state": "CLOSED",
                    "component_inventory": {"classification": "UNEXPANDED_PROVISIONAL",
                                            "components": [{"id": "U099-C1", "name": "Thing", "owner": 99}]},
                    "anchors": ["A"], "limitations": [],
                }],
            }
            anchors = {"A": {"anchor_id": "A", "unit_id": 99, "state": "CLOSED", "ratified": False,
                             "locator": {"kind": "unit_closure_path", "path": "docs/evidence/unit-99/closure.md"},
                             "source": {"path": "docs/evidence/unit-99/closure.md", "sha256": "0" * 64}}}
            text = gen.render(registry, anchors, root)
        current = text.split("## Current-state maturity")[1].split("## Historical maturity")[0]
        historical = text.split("## Historical maturity")[1].split("## Anchors")[0]
        self.assertNotIn("(historical)", current)
        self.assertNotIn("Yes", current)
        self.assertIn("Yes (historical)", historical)

    def test_committed_current_view_is_all_unknown(self):  # EG17
        text = DASHBOARD.read_text(encoding="utf-8")
        current = text.split("## Current-state maturity")[1].split("## Historical maturity")[0]
        for line in current.splitlines():
            if re.match(r"^\| \d+ \|", line):
                self.assertEqual(set(gen.table_cells(line)[2:]), {"UNKNOWN"}, line)


class Dashboard(unittest.TestCase):
    def test_every_component_shows_six_states(self):  # EG14
        text = DASHBOARD.read_text(encoding="utf-8")
        for title, nxt in (("## Current-state maturity", "## Historical maturity"), ("## Historical maturity", "## Anchors")):
            section = text.split(title)[1].split(nxt)[0]
            rows = [gen.table_cells(l) for l in section.splitlines() if re.match(r"^\| \d+ \|", l)]
            active = [u for u in BASE_REGISTRY["units"] if u["disposition"] == "ACTIVE"]
            expected = sum(max(1, len(u["component_inventory"]["components"])) for u in active)
            self.assertEqual(len(rows), expected, title)
            for row in rows:
                self.assertEqual(len(row), 2 + len(gen.MATURITY_STATES), row)

    def test_header_names_all_six_states(self):  # EG14
        text = DASHBOARD.read_text(encoding="utf-8")
        self.assertIn("| Unit | Component | Specified | Coded | Declared | Reconciled | Running | Verified |", text)

    def test_generation_is_deterministic(self):  # EG18
        first = gen.build(REGISTRY, ROOT)
        second = gen.build(REGISTRY, ROOT)
        self.assertEqual(first, second)
        self.assertEqual(first, gen.normalize(DASHBOARD.read_text(encoding="utf-8")))

    def test_cli_regenerates_byte_identically(self):  # EG18
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp) / "README.md"
            subprocess.run([sys.executable, str(ROOT / "scripts/generate-verification-dashboard.py"), "--registry", str(REGISTRY),
                            "--output", str(out)], check=True, capture_output=True)
            self.assertEqual(out.read_bytes(), DASHBOARD.read_bytes())

    def test_drift_by_one_byte_rejected(self):  # EG18
        text = DASHBOARD.read_text(encoding="utf-8")
        self.assertTrue(has(check(dashboard=text.replace("CLOSED (historical)", "CLOSED (current)", 1)), "INV19"))
        self.assertTrue(has(check(dashboard=text + " "), "INV19"))

    def test_crlf_dashboard_is_accepted(self):  # Windows checkouts
        text = DASHBOARD.read_text(encoding="utf-8").replace("\n", "\r\n")
        self.assertFalse(has(check(dashboard=text), "INV19"))

    def test_hand_edited_state_in_dashboard_rejected(self):  # INV19
        text = DASHBOARD.read_text(encoding="utf-8")
        edited = text.replace("| 51 | 42 | Auth Service | ACTIVE | BLOCKED (historical)", "| 51 | 42 | Auth Service | ACTIVE | CLOSED (historical)")
        self.assertNotEqual(text, edited)
        self.assertTrue(has(check(dashboard=edited), "INV19"))

    def test_dashboard_labels_every_state_historical(self):  # INV13
        text = DASHBOARD.read_text(encoding="utf-8")
        for line in text.split("## Historical status")[1].split("## Limitations")[0].splitlines():
            cells = gen.table_cells(line) if re.match(r"^\| \d+ \|", line) else None
            if cells and "no VR-1 anchor" not in cells[4]:
                self.assertIn("(historical)", cells[4], line)

    def test_dashboard_is_not_a_plan_to_the_plan_linters(self):
        for script in ("lint-plan-template.py", "lint-plan-integrity.py"):
            done = subprocess.run([sys.executable, str(ROOT / "scripts" / script), str(DASHBOARD)], capture_output=True, text=True)
            self.assertEqual(done.returncode, 0, done.stderr)


def working_bash() -> str | None:
    """A bash that runs scripts. On Windows PATH, `bash` can be the WSL launcher, which fails."""
    import os

    candidates = [os.environ.get("BASH"), "C:/Program Files/Git/bin/bash.exe", shutil.which("bash")]
    for candidate in candidates:
        if not candidate or not Path(candidate).exists():
            continue
        try:
            done = subprocess.run([candidate, "-c", "echo ok"], capture_output=True, text=True, timeout=20)
        except (OSError, subprocess.SubprocessError):
            continue
        if done.returncode == 0 and done.stdout.strip() == "ok":
            return candidate
    return None


BASH = working_bash()


def codeowners_owner(path: str, text: str):
    owner = None
    for raw in text.splitlines():
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        pattern, *owners = line.split()
        regex = re.escape(pattern.lstrip("/")).replace(r"\*\*", ".*").replace(r"\*", "[^/]*")
        regex = regex + (".*" if pattern.endswith("/") else "")
        anchored = pattern.startswith("/") or "/" in pattern.rstrip("/")
        if re.fullmatch(regex if anchored else f"(?:.*/)?{regex}", path) and owners:
            owner = owners
    return owner


class Enforcement(unittest.TestCase):
    def test_codeowners_covers_governed_paths(self):  # EG19
        text = (ROOT / ".github/CODEOWNERS").read_text(encoding="utf-8")
        governed = [
            "docs/verification/units.yaml", "docs/verification/README.md",
            "scripts/generate-verification-dashboard.py", "scripts/validate-verification-registry.py",
            "tests/test_verification_registry.py",
        ] + sorted(str(p.relative_to(ROOT)).replace("\\", "/") for p in (REGISTRY.parent / "anchors").glob("*.anchor.yaml"))
        self.assertGreater(len(governed), 20)
        for path in governed:
            self.assertTrue(codeowners_owner(path, text), f"{path} has no CODEOWNERS owner")

    def test_codeowners_matcher_rejects_uncovered_paths(self):  # EG19 (the check can fail)
        text = (ROOT / ".github/CODEOWNERS").read_text(encoding="utf-8")
        self.assertIsNone(codeowners_owner("docs/unowned/file.md", text))
        self.assertIsNone(codeowners_owner("docs/verification-other/x", text))

    @unittest.skipUnless(BASH and shutil.which("git"), "needs a working bash and git")
    def test_classifier_selects_verification_job(self):  # EG20
        script = (ROOT / ".github/scripts/classify-ci-changes.sh").read_text(encoding="utf-8")

        def classify(changed: str) -> dict[str, str]:
            with tempfile.TemporaryDirectory() as tmp:
                work = Path(tmp)
                (work / ".github/scripts").mkdir(parents=True)
                (work / ".github/scripts/classify-ci-changes.sh").write_text(script, encoding="utf-8", newline="\n")
                git = ["git", "-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"]
                subprocess.run(git + ["init", "-q"], cwd=work, check=True)
                (work / "seed.txt").write_text("seed", encoding="utf-8")
                subprocess.run(git + ["add", "-A"], cwd=work, check=True)
                subprocess.run(git + ["commit", "-qm", "base"], cwd=work, check=True)
                base = subprocess.run(["git", "rev-parse", "HEAD"], cwd=work, check=True, capture_output=True, text=True).stdout.strip()
                target = work / changed
                target.parent.mkdir(parents=True, exist_ok=True)
                target.write_text("x", encoding="utf-8")
                subprocess.run(git + ["add", "-A"], cwd=work, check=True)
                subprocess.run(git + ["commit", "-qm", "change"], cwd=work, check=True)
                env = {"PATH": __import__("os").environ["PATH"], "EVENT_NAME": "pull_request", "PR_BASE": base,
                       "HEAD_SHA": "HEAD", "GITHUB_OUTPUT": "out.txt"}
                subprocess.run([BASH, ".github/scripts/classify-ci-changes.sh"], cwd=work, env=env, check=True, capture_output=True)
                lines = (work / "out.txt").read_text(encoding="utf-8").split()
                result = dict(item.split("=", 1) for item in lines)
                result["verification"] = "true" if "verification=true" in lines else "false"
                return result

        for path in ("docs/verification/anchors/u999.anchor.yaml", "docs/verification/units.yaml",
                     "scripts/validate-verification-registry.py", "tests/test_verification_registry.py",
                     "docs/evidence/unit-1/closure.md", "docs/Engineering Documents/anything.md", ".github/CODEOWNERS"):
            with self.subTest(path=path):
                self.assertEqual(classify(path)["verification"], "true")
        with self.subTest(path="unrelated"):
            self.assertEqual(classify("apps/site/index.html")["verification"], "false")

    def test_ci_runs_the_validator_when_selected(self):  # EG21 (wiring)
        workflow = yaml.safe_load((ROOT / ".github/workflows/ci.yml").read_text(encoding="utf-8"))
        steps = workflow["jobs"]["fast-validation"]["steps"]
        step = next(s for s in steps if "validate-verification-registry.py" in s.get("run", ""))
        self.assertIn("steps.filter.outputs.verification == 'true'", step["if"])
        self.assertIn("steps.filter.outputs.all == 'true'", step["if"])
        self.assertIn("--dashboard docs/verification/README.md", step["run"])
        self.assertIn("tests/test_verification_registry.py", step["run"])
        text = (ROOT / ".github/scripts/classify-ci-changes.sh").read_text(encoding="utf-8")
        self.assertIn("verification)", text.split("keys=(")[1].split("\n")[0] + ")")

    def test_validator_cli_rejects_known_bad_registry(self):  # EG21
        validator = str(ROOT / "scripts/validate-verification-registry.py")
        good = subprocess.run([sys.executable, validator, "--registry", str(REGISTRY), "--dashboard", str(DASHBOARD)],
                              capture_output=True, text=True)
        self.assertEqual(good.returncode, 0, good.stderr)
        with tempfile.TemporaryDirectory() as tmp:
            bad_dir = Path(tmp) / "docs/verification"
            shutil.copytree(REGISTRY.parent, bad_dir)
            registry = bad_dir / "units.yaml"
            original = registry.read_text(encoding="utf-8")
            tampered = original.replace("state: BLOCKED", "state: CLOSED", 1)
            self.assertNotEqual(original, tampered)
            registry.write_text(tampered, encoding="utf-8")
            bad = subprocess.run([sys.executable, validator, "--registry", str(registry), "--repo-root", str(ROOT)],
                                 capture_output=True, text=True)
        self.assertEqual(bad.returncode, 1)
        self.assertIn("INV9", bad.stderr)

    def test_validator_cli_rejects_unreadable_registry(self):  # EG21
        with tempfile.TemporaryDirectory() as tmp:
            registry = Path(tmp) / "docs/verification/units.yaml"
            registry.parent.mkdir(parents=True)
            registry.write_text("schema: [unterminated\n", encoding="utf-8")
            done = subprocess.run([sys.executable, str(ROOT / "scripts/validate-verification-registry.py"), "--registry", str(registry),
                                   "--repo-root", str(ROOT)], capture_output=True, text=True)
            self.assertEqual(done.returncode, 1)


class TierTwoRound1(unittest.TestCase):
    """One negative test per attack the round 1 reviewer ran (A1-A15)."""

    def test_a1_decision_source_pinned_to_the_ledger(self):
        def mut(r, a):
            a["U016-WITHDRAWN-1"]["source"]["path"] = "docs/evidence/unit-1/closure.md"

        self.assertTrue(has(mutated(mut), "must be docs/evidence/gate-ledger.md"))

    def test_a2_decision_must_name_the_unit(self):
        def mut(r, a):
            row = gen.ledger_row(gen.read_source(ROOT, "docs/evidence/gate-ledger.md"), "O43")
            a["U016-WITHDRAWN-1"]["locator"]["decision_id"] = "O43"
            a["U016-WITHDRAWN-1"]["locator"]["decision_terms"] = ["units 17 and 18"]
            a["U016-WITHDRAWN-1"]["locator"]["owner_instruction"] = a["U017-WITHDRAWN-1"]["locator"]["owner_instruction"]
            a["U016-WITHDRAWN-1"]["locator"]["builder_proposed"] = a["U017-WITHDRAWN-1"]["locator"]["builder_proposed"]
            a["U016-WITHDRAWN-1"]["source"]["sha256"] = gen.sha256_text(row)

        self.assertTrue(has(mutated(mut), "no decision term says unit 16 is withdrawn"))

    def test_a3_builder_text_cannot_satisfy_decision_terms(self):
        def mut(r, a):
            a["U021-DEFERRED-1"]["locator"]["decision_terms"] = ["decide before the unit 98 external-route gate"]

        self.assertTrue(has(mutated(mut), "owner-decided part"))

    def test_a4_registry_cannot_be_an_anchor_source(self):
        for bad in ("./docs/verification/units.yaml", "docs/evidence/../verification/units.yaml", "Docs/Verification/units.yaml"):
            with self.subTest(path=bad):
                def mut(r, a, bad=bad):
                    a["U001-CLOSED-1"]["source"]["path"] = bad
                    a["U001-CLOSED-1"]["locator"]["path"] = bad

                self.assertTrue(mutated(mut))
                self.assertTrue(has(mutated(mut), "INV7") or has(mutated(mut), "cannot read source"))

    def test_a4_comment_or_fenced_line_is_not_a_heading(self):
        self.assertFalse(gen.has_heading("```\n# Unit 3 x\n```\n", "Unit 3 x"))
        self.assertFalse(gen.has_heading("#Unit 3 x\n", "Unit 3 x"))
        self.assertTrue(gen.has_heading("## Unit 3 x\n", "Unit 3 x"))

    def test_a4_status_and_closure_sources_must_be_markdown(self):
        def mut(r, a):
            a["U003-IN_PROGRESS-1"]["source"]["path"] = "scripts/requirements-lint.txt"
            a["U003-IN_PROGRESS-1"]["locator"]["path"] = "scripts/requirements-lint.txt"

        self.assertTrue(has(mutated(mut), "Markdown record"))

    def test_a5_failing_verdicts_are_rejected(self):
        helper = AnchorMutations()._closure_errors
        for body in (
            "# Unit 99 (T): closure\n\n**Closed:** 2026-10-09, ok\n\n**Verdict:** FAIL\n",
            "# Unit 99 (T): closure\n\n**Closed:** 2026-10-09, ok\n\nVerdict: FAIL\n",
            "# Unit 99 (T): closure\n\n**Closed:** no, see verdict\n",
            "# Unit 99 (T): closure\n\n**Closed:** 2026-10-09 not really\n",
            "# Unit 99 (T): closure\n\n**Closed:** soon\n",
            "# Unit 99 (T): closure\n\n**Closed:** 2026-10-09\n\n| Check | Result |\n| a | FAIL |\n",
        ):
            with self.subTest(body=body):
                self.assertTrue(helper(body), body)

    def test_a5_real_closures_still_pass(self):
        for uid, anchor in BASE_ANCHORS.items():
            if anchor["state"] == "CLOSED":
                text = gen.read_source(ROOT, anchor["locator"]["path"])
                parsed = gen.parse_closure(text)
                self.assertTrue(parsed["closed_line"] and not parsed["failures"], uid)

    def test_a6_conflicting_anchors_rejected(self):
        def mut(r, a):
            other = copy.deepcopy(a["U003-IN_PROGRESS-1"])
            other.update(anchor_id="U003-BLOCKED-1", state="BLOCKED", _file="u003-blocked-1.anchor.yaml")
            a["U003-BLOCKED-1"] = other
            unit(r, 3)["anchors"].append("U003-BLOCKED-1")

        self.assertTrue(has(mutated(mut), "INV20"))

    def test_a7_superseded_anchor_cannot_support_a_state(self):
        def mut(r, a):
            newer = copy.deepcopy(a["U003-IN_PROGRESS-1"])
            newer.update(anchor_id="U003-IN_PROGRESS-2", supersedes="U003-IN_PROGRESS-1", _file="u003-in_progress-2.anchor.yaml")
            a["U003-IN_PROGRESS-2"] = newer

        errors = mutated(mut)
        self.assertTrue(has(errors, "superseded by U003-IN_PROGRESS-2") or has(errors, "INV20"))

    def test_a7_supersession_stays_within_one_unit(self):
        def mut(r, a):
            a["U001-CLOSED-1"]["supersedes"] = "U002-CLOSED-1"

        self.assertTrue(has(mutated(mut), "same unit"))

    def test_a8_status_heading_must_name_the_unit(self):
        def mut(r, a):
            moved = copy.deepcopy(a["U003-IN_PROGRESS-1"])
            moved.update(anchor_id="U052-IN_PROGRESS-1", unit_id=52, _file="u052-in_progress-1.anchor.yaml")
            a["U052-IN_PROGRESS-1"] = moved
            unit(r, 52).update(state="IN_PROGRESS", anchors=["U052-IN_PROGRESS-1"])

        self.assertTrue(has(mutated(mut), "does not name unit 52"))

    def test_a9_ledger_closure_needs_a_linked_row_and_a_bound_record(self):
        closure = "docs/evidence/unit-12/closure.md"

        def mut(r, a):
            a["U012-CLOSED-1"].update(
                authority_kind="ledger_entry",
                source={"path": "docs/evidence/gate-ledger.md", "hash_scope": "ledger_row",
                        "sha256": gen.sha256_text(gen.ledger_row(gen.read_source(ROOT, "docs/evidence/gate-ledger.md"), "O5"))},
                locator={"kind": "gate_ledger_entry", "entry": "O5", "closure_record": closure,
                         "closure_record_sha256": "0" * 64, "unit_mapping": [12]},
            )

        errors = mutated(mut)
        self.assertTrue(has(errors, "does not link"))
        self.assertTrue(has(errors, "closure_record_sha256 is stale"))

    def test_a11_inventory_reason_is_cross_checked(self):
        def hide_parseable(r, a):
            unit(r, 15)["component_inventory"]["unavailable_reason"] = "NO_TABLE"

        def call_approved_unapproved(r, a):
            unit(r, 3)["component_inventory"]["unavailable_reason"] = "UNAPPROVED_PACKET"

        def bad_reason(r, a):
            unit(r, 3)["component_inventory"]["unavailable_reason"] = "BECAUSE"

        def no_note(r, a):
            unit(r, 3)["component_inventory"]["unavailable_note"] = ""

        self.assertTrue(has(mutated(hide_parseable), "NO_TABLE"))
        self.assertTrue(has(mutated(call_approved_unapproved), "APPROVED"))
        self.assertTrue(has(mutated(bad_reason), "unavailable_reason"))
        self.assertTrue(has(mutated(no_note), "unavailable_note"))

    def test_a12_machine_readable_needs_the_units_approved_packet(self):
        def unapproved(r, a):
            unit(r, 11)["component_inventory"]["authority"] = "docs/Engineering Documents/unit-15-sops-age-plan.md"

        errors = mutated(unapproved)
        self.assertTrue(has(errors, "not an APPROVED packet"))
        self.assertTrue(has(errors, "does not name unit 11"))

    def test_a14_manifest_must_be_a_real_section_with_a_table(self):
        fenced = FIXTURE_CLOSURE.replace("## Evidence Manifest", "```\n## Evidence Manifest\n```")
        self.assertIsNone(gen.derive_historical_maturity(fenced))
        self.assertIsNone(gen.derive_historical_maturity(FIXTURE_CLOSURE.replace("| Evidence |\n| --- |\n", "no table\n")))
        self.assertIsNotNone(gen.derive_historical_maturity(FIXTURE_CLOSURE))

    def test_a14_dashboard_note_follows_the_derivation(self):
        text = DASHBOARD.read_text(encoding="utf-8")
        self.assertIn("so historical maturity is UNKNOWN", text)
        for u in BASE_REGISTRY["units"]:
            self.assertNotIn("Limitation", "\n".join(u["limitations"]))
            self.assertFalse(any("no canonical Capability maturity table" in t for t in u["limitations"]))

    def test_a15_booleans_are_not_integers(self):
        def covered(r, a):
            a["U001-CLOSED-1"]["locator"]["covered_units"] = [True]

        def position(r, a):
            unit(r, 1)["position"] = True

        def owner(r, a):
            unit(r, 1)["component_inventory"]["components"][0]["owner"] = True

        self.assertTrue(has(mutated(covered), "covered_units"))
        self.assertTrue(has(mutated(position), "position"))
        self.assertTrue(has(mutated(owner), "INV4"))

    def test_a8b_status_record_must_say_what_the_anchor_asserts(self):
        def reopen(r, a):
            unit(r, 51)["state"] = "REOPENED"
            a["U051-BLOCKED-1"]["state"] = "REOPENED"

        def foreign_quote(r, a):
            a["U051-BLOCKED-1"]["locator"]["state_quote"] = "this sentence is not in the file"

        def empty_quote(r, a):
            a["U051-BLOCKED-1"]["locator"]["state_quote"] = ""

        self.assertTrue(has(mutated(reopen), "does not say REOPENED"))
        self.assertTrue(has(mutated(foreign_quote), "state_quote is not in the section"))
        self.assertTrue(has(mutated(empty_quote), "state_quote"))

    def test_a12_provisional_inventory_is_rejected_when_a_packet_exists(self):
        def mut(r, a):
            unit(r, 15)["component_inventory"] = {
                "classification": "UNEXPANDED_PROVISIONAL", "complete": True,
                "authority": "docs/Engineering Documents/sequential-build-unit-sequence-addendum.md",
                "components": [{"id": "U015-C1", "name": unit(r, 15)["name"], "owner": 15}],
            }

        self.assertTrue(has(mutated(mut), "cannot be UNEXPANDED_PROVISIONAL"))

    def test_a12_listed_packets_must_cover_the_discovered_ones(self):
        def mut(r, a):
            unit(r, 15)["component_inventory"]["packets"] = ["docs/Engineering Documents/unit-52-forwardauth-plan.md"]

        self.assertTrue(has(mutated(mut), "exists but is not listed"))

    def test_a15_advisor_text_is_not_the_owner_instruction(self):
        def mut(r, a):
            for uid in (35, 36, 37):
                a[f"U0{uid}-WITHDRAWN-1"]["locator"]["owner_instruction"] = "Velero: not adopted."

        self.assertTrue(has(mutated(mut), "decider cell or follow the 'Owner instruction' label"))

    def test_a16_no_control_characters_in_this_file(self):
        self.assertNotIn("\x08", Path(__file__).read_text(encoding="utf-8"))

    def test_o5_is_attributed_as_delegated_not_instructed(self):  # finding 6
        for uid in (35, 36, 37):
            anchor = BASE_ANCHORS[f"U0{uid}-WITHDRAWN-1"]
            self.assertEqual(anchor["locator"]["owner_instruction"], "adopting the resolution proposed there")
            self.assertIn("delegated", anchor["approved_by"])
            self.assertEqual(anchor["locator"]["unit_binding"], "name:Velero")
        row = gen.ledger_row(gen.read_source(ROOT, "docs/evidence/gate-ledger.md"), "O5")
        self.assertIn("delegating the call to best-practice advice", row)

    def test_limitation_text_matches_sources(self):  # findings 12, 13
        lims11 = " ".join(unit(BASE_REGISTRY, 11)["limitations"])
        self.assertIn("draft awaiting approval", lims11)
        self.assertNotIn("plan approved", lims11)
        for uid in (17, 18):
            text = " ".join(unit(BASE_REGISTRY, uid)["limitations"])
            self.assertNotIn("revisit", text)
            self.assertNotIn("defer", text)

    def test_classifier_runs_when_the_yaml_pin_changes(self):
        script = (ROOT / ".github/scripts/classify-ci-changes.sh").read_text(encoding="utf-8")
        for path in ("scripts/requirements-lint.txt", "scripts/lint-plan-template.py", "scripts/lint-plan-integrity.py"):
            self.assertIn(f'"$path" == {path}', script.split("hit[verification]=1")[0].rsplit("\n", 1)[-1])


class TierTwoRound2(unittest.TestCase):
    """One negative test per round 2 finding (N1-N12) and per surviving mutant (M6, M7, M14, M18, M25, M26)."""

    BASE = '# Unit 99 (T): closure\n\n' + CLOSED_LINE + '\n'

    def closure_errors(self, extra: str, title: str | None = None, covered=None):
        body = (title + self.BASE.split("\n", 1)[1]) if title else self.BASE
        return AnchorMutations()._closure_errors(body + extra, covered=covered)

    def test_n1_late_failures_and_reopenings_are_rejected(self):
        for extra in (
            "\n**Reopened:** 2026-10-09 later\n", "\n## Verdict\n\nFAIL\n", "\nVerdict \u2014 FAIL\n", "\n**Result:** FAIL\n",
            "\n**Status:** NOT MET\n", "\n| Item | Result |\n| --- | --- |\n| a | Fail |\n", "\n**Closed:** 2026-10-10 not closed\n",
            "\nThe gate failed.\n", "\nThis unit is not closed.\n", "\n**Outcome:** rescinded\n", "\nRescinded: yes\n",
            "\n~~~\n~~~\n**Reopened:** 2026-10-09\n",
        ):
            with self.subTest(extra=extra):
                self.assertTrue(self.closure_errors(extra), extra)

    def test_n1_negation_after_the_word_instruction_is_not_ignored(self):
        body = '# Unit 99 (T): closure\n\n**Closed:** 2026-10-09, on the instruction of nobody; not closed after all.\n'
        self.assertTrue(AnchorMutations()._closure_errors(body))

    def test_n1_title_and_name_negations(self):
        self.assertTrue(self.closure_errors("", title="# Unit 99: closure NOT approved -- rejected\n"))
        self.assertTrue(AnchorMutations()._closure_errors(self.BASE.replace("# Unit 99 (T): closure", "# Unit 99 (T): closure (draft)")))

    def test_n1_hidden_failures_in_code_or_comments_do_not_count_but_cannot_hide_a_closure(self):
        self.assertEqual(self.closure_errors("\n```\nVerdict: FAIL\n```\n<!-- Verdict: FAIL -->\n"), [])
        unclosed = self.BASE + "\n```\n**Closed:** 2026-10-10\n"
        self.assertTrue(has(AnchorMutations()._closure_errors(unclosed), "unclosed code fence"))

    def test_n1_two_closed_lines_rejected(self):
        self.assertTrue(self.closure_errors("\n**Closed:** 2026-10-11, again\n"))

    def test_n2_successor_anchor_replaces_a_stale_one(self):
        registry, anchors = copy.deepcopy(BASE_REGISTRY), copy.deepcopy(BASE_ANCHORS)
        old = anchors["U001-CLOSED-1"]
        old["source"]["sha256"] = "0" * 64  # the source has legitimately changed since
        newer = copy.deepcopy(old)
        newer.update(anchor_id="U001-CLOSED-2", supersedes="U001-CLOSED-1", _file="u001-closed-2.anchor.yaml")
        newer["source"]["sha256"] = BASE_ANCHORS["U001-CLOSED-1"]["source"]["sha256"]
        anchors["U001-CLOSED-2"] = newer
        unit(registry, 1)["anchors"] = ["U001-CLOSED-2"]
        self.assertEqual(check(registry, anchors), [])
        unit(registry, 1)["anchors"] = ["U001-CLOSED-1"]  # the superseded one can no longer support the state
        self.assertTrue(has(check(registry, anchors), "INV20"))

    def test_n2_a_stale_current_anchor_still_fails(self):
        def mut(r, a):
            a["U001-CLOSED-1"]["source"]["sha256"] = "0" * 64

        self.assertTrue(has(mutated(mut), "INV8"))

    def test_n3_decision_binding_attacks(self):
        def with_terms(uid, did, terms, binding="number", quote=None):
            def mut(r, a):
                loc = a[f"U0{uid}-WITHDRAWN-1" if uid not in (21, 22) else f"U0{uid}-DEFERRED-1"]["locator"]
                loc["decision_terms"] = terms
                loc["unit_binding"] = binding
                if quote:
                    loc["owner_instruction"] = quote

            return mut

        self.assertTrue(has(mutated(with_terms(16, "O16", ["units 17 and 18 are dropped"])), "no decision term says unit 16"))
        self.assertTrue(has(mutated(with_terms(16, "O44", ["O16 is a different decision"])), "decision term"))
        self.assertTrue(has(mutated(with_terms(21, "O44", ["units 16 and 23 are dropped"])), "no decision term says unit 21"))
        self.assertTrue(has(mutated(with_terms(21, "O44", ["units 21 and 22 are dropped"])), "no decision term says unit 21"))
        self.assertTrue(has(mutated(with_terms(35, "O5", ["Velero: not adopted."], "name:V")), "unit_binding"))
        self.assertTrue(has(mutated(with_terms(35, "O5", ["Velero: not adopted."], "name:Argo")), "whole word of the addendum"))
        self.assertTrue(has(mutated(with_terms(16, "O44", ["units 16 and 23 are dropped"], quote="drop")), "15 characters"))
        self.assertTrue(has(mutated(with_terms(16, "O44", ["units 16 and 23 are dropped"], quote="Repository owner")), "name of the decider"))

    def test_n3_short_terms_and_builder_items_rejected(self):
        def short_term(r, a):
            a["U016-WITHDRAWN-1"]["locator"]["decision_terms"] = ["dropped"]

        def short_builder(r, a):
            a["U016-WITHDRAWN-1"]["locator"]["builder_proposed"] = ["x"]

        self.assertTrue(has(mutated(short_term), "12 characters"))
        self.assertTrue(has(mutated(short_builder), "20 characters"))

    def test_n3_context_column_is_not_owner_decided(self):
        def mut(r, a):  # O44's context cell mentions "Reflector, CrowdSec, KEDA" etc.
            a["U022-DEFERRED-1"]["locator"]["decision_terms"] = ["After O43, the remaining D3 optional units"]
            a["U022-DEFERRED-1"]["locator"]["unit_binding"] = "number"

        self.assertTrue(has(mutated(mut), "owner-decided"))

    def test_n4_status_record_attacks(self):
        def short(r, a):
            a["U003-IN_PROGRESS-1"]["locator"]["state_quote"] = "Unit"

        def wrong_word(r, a):
            a["U051-BLOCKED-1"]["locator"]["state_quote"] = "Unit 51 (Auth Service) \u2014 exit-gate status"

        def closure_as_status(r, a):
            a["U001-CLOSED-1"].update(state="IN_PROGRESS", authority_kind="status_record")
            a["U001-CLOSED-1"]["locator"] = {"kind": "status_record", "path": "docs/evidence/unit-1/closure.md",
                                             "heading": "Unit 1 (Baseline capture and target-context lock) \u2014 closure",
                                             "state_quote": "Unit 1 (Baseline capture and target-context lock) \u2014 closure"}
            unit(r, 1)["state"] = "IN_PROGRESS"

        self.assertTrue(has(mutated(short), "too short"))
        self.assertTrue(has(mutated(wrong_word), "does not say BLOCKED"))
        self.assertTrue(has(mutated(closure_as_status), "closure record cannot serve as a status record"))

    def test_n4_headings_in_comments_and_tilde_fences_do_not_count(self):
        self.assertFalse(gen.has_heading("<!--\n## Unit 3 x\n-->\n", "Unit 3 x"))
        self.assertFalse(gen.has_heading("~~~\n## Unit 3 x\n~~~\n", "Unit 3 x"))
        self.assertFalse(gen.has_heading("text <!-- ## Unit 3 x --> more\n", "Unit 3 x"))
        self.assertTrue(gen.has_heading("<!-- c -->\n## Unit 3 x\n", "Unit 3 x"))

    def test_n5_packet_discovery_covers_unit_66(self):
        found = val.discover_packets(ROOT)
        self.assertIn(66, found)

        def mut(r, a):
            unit(r, 66)["component_inventory"] = {
                "classification": "UNEXPANDED_PROVISIONAL", "complete": True,
                "authority": "docs/Engineering Documents/sequential-build-unit-sequence-addendum.md",
                "components": [{"id": "U066-C1", "name": unit(r, 66)["name"], "owner": 66}],
            }

        self.assertTrue(has(mutated(mut), "cannot be UNEXPANDED_PROVISIONAL"))

    def test_n5_machine_readable_needs_the_packet_to_name_the_unit_and_be_approved(self):
        def mut(r, a):
            unit(r, 3)["component_inventory"] = {
                "classification": "EXPANDED_MACHINE_READABLE", "complete": True,
                "authority": "docs/Engineering Documents/unit-15-sops-age-plan.md",
                "components": [{"id": "U003-C1", "name": "x", "owner": 3}],
            }

        errors = mutated(mut)
        self.assertTrue(has(errors, "not an APPROVED packet") or has(errors, "does not name unit 3"))

    def test_n6_ranges_ascii_digits_and_duplicates(self):
        self.assertEqual(gen.parse_closure("# Units 1-100 (x): closure\n" + CLOSED_LINE + "\n")["units"], set())
        self.assertEqual(gen.parse_closure("# Units 1 to 102 (x): closure\n" + CLOSED_LINE + "\n")["units"], set())
        self.assertEqual(gen.parse_closure("# Unit \u0661\u0663 (x): closure\n" + CLOSED_LINE + "\n")["units"], set())
        self.assertEqual(gen.parse_closure("# Units 8 and 9 (x): closure\n" + CLOSED_LINE + "\n")["units"], {8, 9})
        self.assertEqual(gen.parse_closure("# Units 1, 2 and 3 (x): closure\n" + CLOSED_LINE + "\n")["units"], {1, 2, 3})
        self.assertTrue(AnchorMutations()._closure_errors("# Unit 99 (x): closure\n\n" + CLOSED_LINE + "\n", covered=[99, 99]))

    def test_n6_folder_units_must_equal_the_record_units(self):  # M7
        def mut(r, a):
            a["U008-CLOSED-1"]["source"]["path"] = "docs/evidence/unit-8-9/closure.md"
            a["U008-CLOSED-1"]["locator"]["path"] = "docs/evidence/unit-8-9/closure.md"
            a["U012-CLOSED-1"]["source"] = copy.deepcopy(a["U008-CLOSED-1"]["source"])

        # Directly: folder 8-9 against a record naming only unit 8.
        errors: list[str] = []
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "docs/evidence/unit-8-9").mkdir(parents=True)
            (root / "docs/evidence/unit-8-9/closure.md").write_text("# Unit 8 (x): closure\n\n" + CLOSED_LINE + "\n", encoding="utf-8")
            val.check_closure(root, "docs/evidence/unit-8-9/closure.md", 8, [8], errors, "fixture")
        self.assertTrue(has(errors, "folder units"))

    def test_n7_large_inputs_stay_fast(self):
        import time

        start = time.time()
        gen.parse_closure("\n" * 80000 + "x\n" * 10)
        gen.parse_closure("# Unit 1: closure\n**Closed:** 2026-10-09\n" + "   \n" * 80000)
        gen.strip_code("```\n" * 8000)
        gen.derive_historical_maturity("## Capability maturity\n" + "|\n" * 50000)
        self.assertLess(time.time() - start, 10)

    def test_n7_oversized_source_is_refused(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "big.md").write_bytes(b"x" * (gen.MAX_SOURCE_BYTES + 1))
            with self.assertRaises(gen.RegistryError):
                gen.read_source(root, "big.md")

    def test_n8_survivors(self):
        # M18: a duplicated ledger row is ambiguous, not "first wins".
        self.assertIsNone(gen.ledger_row("| O1 | a |\n| O1 | b |\n", "O1"))
        self.assertIsNone(gen.ledger_row("| O4 | a |\n", "O43"))  # prefix collision
        # M14: an anchor of another unit cannot be cited.
        def other_unit(r, a):
            a["U002-CLOSED-1"]["unit_id"] = 1

        self.assertTrue(has(mutated(other_unit), "belongs to unit 1") or has(mutated(other_unit), "INV9"))
        # M26: N/A needs a reason AND an alternative.
        self.assertEqual(gen._historical_cell("N/A (ansible-owned)"), "UNKNOWN")
        self.assertEqual(gen._historical_cell("N/A"), "UNKNOWN")
        self.assertTrue(gen._historical_cell("N/A (a reason; alternative: role tests)").startswith("N/A (historical;"))
        # M6: the owner's words must not sit only in builder text.
        def builder_only(r, a):
            a["U016-WITHDRAWN-1"]["locator"]["owner_instruction"] = "cert-manager issues certificates per namespace"

        errors = mutated(builder_only)
        self.assertTrue(has(errors, "decider cell") or has(errors, "builder-proposed text") or has(errors, "verbatim"))
        # M25: a name binding must be a whole word of the unit name.
        def name_binding(r, a):
            a["U035-WITHDRAWN-1"]["locator"]["unit_binding"] = "name:Velero"
            unit(r, 35)["name"] = "Velero CRDs"

        self.assertFalse(has(mutated(name_binding), "whole word of the addendum"))

        def wrong_name(r, a):
            a["U035-WITHDRAWN-1"]["locator"]["unit_binding"] = "name:Longhorn"

        self.assertTrue(has(mutated(wrong_name), "whole word of the addendum") or has(mutated(wrong_name), "name:"))

    def test_n9_supersession_cycles_rejected(self):
        def mut(r, a):
            for first, second in (("U001-CLOSED-8", "U001-CLOSED-9"), ("U001-CLOSED-9", "U001-CLOSED-8")):
                extra = copy.deepcopy(a["U001-CLOSED-1"])
                extra.update(anchor_id=first, supersedes=second, _file=f"{first.lower()}.anchor.yaml")
                a[first] = extra

        self.assertTrue(has(mutated(mut), "supersession cycle"))

    def test_n10_ratification_needs_a_record(self):
        def flag_only(r, a):
            a["U001-CLOSED-1"]["ratified"] = True

        def stray_record(r, a):
            a["U001-CLOSED-1"]["ratification"] = {"record": "x", "record_sha256": "0" * 64, "commit": "0" * 40}

        self.assertTrue(has(mutated(flag_only), "ratification"))
        self.assertTrue(has(mutated(stray_record), "unratified anchor must have ratification: null"))

    def test_n10_ratification_record_checks(self):
        def tmp_repo():
            tmp = Path(tempfile.mkdtemp())
            self.addCleanup(shutil.rmtree, tmp, True)
            subprocess.run(["git", "init", "-q"], cwd=tmp, check=True)
            git = ["git", "-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"]
            record_dir = tmp / val.RATIFICATION_DIR
            record_dir.mkdir(parents=True)
            return tmp, git, record_dir

        tmp, git, record_dir = tmp_repo()
        text = "# Ratification\n\nRatified by: repository owner\nAnchor: U001-CLOSED-1\n"
        (record_dir / "r1.md").write_text(text, encoding="utf-8")
        subprocess.run(git + ["add", "-A"], cwd=tmp, check=True, capture_output=True)
        subprocess.run(git + ["commit", "-qm", "c"], cwd=tmp, check=True, capture_output=True)
        sha = subprocess.run(["git", "rev-parse", "HEAD"], cwd=tmp, check=True, capture_output=True, text=True).stdout.strip()

        def anchor(**changes):
            a = copy.deepcopy(BASE_ANCHORS["U001-CLOSED-1"])
            a.update(ratified=True, approved_by="repository owner (Name)",
                     ratification={"record": val.RATIFICATION_DIR + "r1.md", "record_sha256": gen.sha256_text(text), "commit": sha})
            for key, value in changes.items():
                if key == "ratification_changes":
                    a["ratification"].update(value)
                else:
                    a[key] = value
            return a

        def errors_for(a):
            errors: list[str] = []
            val.check_ratification(tmp, a, errors, "fixture")
            return errors

        self.assertEqual(errors_for(anchor()), [])
        self.assertTrue(has(errors_for(anchor(approved_by="the build agent")), "repository owner"))
        self.assertTrue(has(errors_for(anchor(approved_by="repository owner? no, the agent")), "repository owner"))
        self.assertTrue(has(errors_for(anchor(ratification_changes={"record_sha256": "0" * 64})), "hash is stale"))
        self.assertTrue(has(errors_for(anchor(ratification_changes={"commit": "1" * 40})), "not in this repository"))
        self.assertTrue(has(errors_for(anchor(ratification_changes={"commit": "abc"})), "40-character"))
        self.assertTrue(has(errors_for(anchor(ratification_changes={"record": "docs/x.md"})), "under"))
        self.assertTrue(has(errors_for(anchor(anchor_id="U002-CLOSED-1")), "does not list"))
        (record_dir / "r1.md").write_text(text.replace("Ratified by: repository owner", "Ratified by: someone"), encoding="utf-8")
        bad = anchor(ratification_changes={"record_sha256": gen.sha256_text(text.replace("Ratified by: repository owner", "Ratified by: someone"))})
        self.assertTrue(has(errors_for(bad), "lacks the line"))
        fenced = "```\nRatified by: repository owner\nAnchor: U001-CLOSED-1\n```\n"
        (record_dir / "r1.md").write_text(fenced, encoding="utf-8")
        self.assertTrue(has(errors_for(anchor(ratification_changes={"record_sha256": gen.sha256_text(fenced)})), "lacks the line"))

    def test_n11_canonical_status_is_marked(self):
        text = DASHBOARD.read_text(encoding="utf-8")
        table = text.split("## Historical status")[1].split("## Limitations")[0]
        for line in table.splitlines():
            if re.match(r"^\| \d+ \|", line):
                canon = gen.table_cells(line)[5]
                self.assertTrue("(historical)" in canon or "(no VR-1 anchor)" in canon, line)

    def test_n1_closure_file_names_cannot_say_rejected(self):
        for name in ("closure-rejected.md", "closure-draft.md", "closure.txt", "closures.md"):
            errors = [] if False else None
            from_match = val.CLOSURE_PATH_RE.match(f"docs/evidence/unit-1/{name}")
            self.assertIsNone(from_match, name)
        self.assertTrue(val.CLOSURE_PATH_RE.match("docs/evidence/unit-1/closure.md"))
        self.assertTrue(val.CLOSURE_PATH_RE.match("docs/evidence/unit-8-9/closure-2026-10-08.md"))

    def test_n4_negated_state_quotes_rejected(self):
        def mut(r, a):
            unit(r, 51)["state"] = "REOPENED"
            a["U051-BLOCKED-1"]["state"] = "REOPENED"
            a["U051-BLOCKED-1"]["locator"]["state_quote"] = "This file records status only. It is not a closure."

        self.assertTrue(has(mutated(mut), "does not say REOPENED"))
        self.assertIsNotNone(re.search(r"(?i)\b(?:never|no longer)\b", "Unit 4 was never reopened"))

    def test_survivor_name_binding_needs_a_withdrawal_verb(self):
        def mut(r, a):
            a["U035-WITHDRAWN-1"]["locator"]["decision_terms"] = ["Velero would give PVC data a second"]

        self.assertTrue(has(mutated(mut), "pairs 'Velero' with a withdrawn verb"))

    def test_survivor_negated_state_quote_is_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "docs/notes").mkdir(parents=True)
            text = "# Notes\n\n## Unit 51 status\n\nUnit 51 was never reopened.\n"
            (root / "docs/notes/status.md").write_text(text, encoding="utf-8")
            anchor = copy.deepcopy(BASE_ANCHORS["U051-BLOCKED-1"])
            anchor["state"] = "REOPENED"
            anchor["source"] = {"path": "docs/notes/status.md", "hash_scope": "file", "sha256": gen.sha256_text(text)}
            anchor["locator"] = {"kind": "status_record", "path": "docs/notes/status.md", "heading": "Unit 51 status",
                                 "state_quote": "Unit 51 was never reopened."}
            errors: list[str] = []
            val.check_anchor(root, anchor, errors, {51: "Auth Service"})
            self.assertTrue(has(errors, "is negated"), errors)
            anchor["locator"]["state_quote"] = "Unit 51 was reopened today."
            text2 = text.replace("was never reopened.", "was reopened today.")
            (root / "docs/notes/status.md").write_text(text2, encoding="utf-8")
            anchor["source"]["sha256"] = gen.sha256_text(text2)
            errors = []
            val.check_anchor(root, anchor, errors, {51: "Auth Service"})
            self.assertFalse(has(errors, "is negated") or has(errors, "does not say"), errors)

    def test_n12_component_ids_and_reasons(self):
        def case(r, a):
            unit(r, 1)["component_inventory"]["components"][0]["id"] = "u001-c1"

        def free(r, a):
            unit(r, 1)["component_inventory"]["components"][0]["id"] = "anything"

        def other_unit_prefix(r, a):
            unit(r, 1)["component_inventory"]["components"][0]["id"] = "U002-C9"

        def reason(r, a):
            a["U001-CLOSED-1"]["historical_reason"] = "current"

        for fn in (case, free, other_unit_prefix):
            self.assertTrue(has(mutated(fn), "INV4"), fn.__name__)
        self.assertTrue(has(mutated(reason), "historical_reason"))

    def test_nit_manifest_without_rows_is_not_a_manifest(self):
        self.assertIsNone(gen.derive_historical_maturity(FIXTURE_CLOSURE.replace("| fixture |\n", "")))


class TierTwoRound3(unittest.TestCase):
    """One negative test per round 3 finding, and per class of surviving mutant."""

    def closure_errors(self, body: str, covered=None):
        return AnchorMutations()._closure_errors(body, covered=covered)

    TITLE = "# Unit 99 (T): closure\n\n"

    def test_f1_superseded_anchor_keeps_structural_checks(self):
        def forged(r, a):
            fake = copy.deepcopy(a["U003-IN_PROGRESS-1"])
            fake.update(anchor_id="U003-CLOSED-1", state="CLOSED", ratified=True, _file="u003-closed-1.anchor.yaml")
            fake["source"]["sha256"] = "1" * 64
            a["U003-CLOSED-1"] = fake
            a["U003-IN_PROGRESS-1"]["supersedes"] = "U003-CLOSED-1"

        errors = mutated(forged)
        self.assertTrue(has(errors, "INV11") or has(errors, "ratification"), errors)

        def vanished_source(r, a):
            fake = copy.deepcopy(a["U003-IN_PROGRESS-1"])
            fake.update(anchor_id="U003-IN_PROGRESS-0", _file="u003-in_progress-0.anchor.yaml")
            fake["source"]["path"] = "docs/evidence/does-not-exist.md"
            fake["locator"]["path"] = "docs/evidence/does-not-exist.md"
            a["U003-IN_PROGRESS-0"] = fake
            a["U003-IN_PROGRESS-1"]["supersedes"] = "U003-IN_PROGRESS-0"

        self.assertTrue(has(mutated(vanished_source), "cannot read source"))

    def test_f1_dashboard_marks_superseded_anchors(self):
        registry, anchors = copy.deepcopy(BASE_REGISTRY), copy.deepcopy(BASE_ANCHORS)
        newer = copy.deepcopy(anchors["U001-CLOSED-1"])
        newer.update(anchor_id="U001-CLOSED-2", supersedes="U001-CLOSED-1")
        anchors["U001-CLOSED-2"] = newer
        unit(registry, 1)["anchors"] = ["U001-CLOSED-2"]
        text = gen.render(registry, anchors, ROOT)
        old_row = next(line for line in text.splitlines() if line.startswith("| `U001-CLOSED-1`"))
        self.assertTrue(old_row.rstrip().endswith("| U001-CLOSED-2 |"), old_row)
        self.assertIn("| Superseded by |", text)
        self.assertIn("| Anchors with a recorded ratification (structure checked, author not verified) | 0 |", text)
        self.assertIn("## What this registry does not prove", text)
        self.assertNotIn("| yes |", text)

    def test_f1_a_superseded_chain_must_end_in_a_cited_anchor(self):
        def mut(r, a):
            extra = copy.deepcopy(a["U001-CLOSED-1"])
            extra.update(anchor_id="U001-CLOSED-7", supersedes="U001-CLOSED-8", _file="u001-closed-7.anchor.yaml")
            old = copy.deepcopy(a["U001-CLOSED-1"])
            old.update(anchor_id="U001-CLOSED-8", _file="u001-closed-8.anchor.yaml")
            a["U001-CLOSED-7"], a["U001-CLOSED-8"] = extra, old

        self.assertTrue(has(mutated(mut), "not superseded by a cited one"))

    def test_f3_closure_variants_the_reviewer_got_through(self):
        bad = [
            "Overall verdict: FAIL", "Final result: FAIL", "1. Verdict: FAIL", "Closure verdict: not met",
            "Unit 99 has been reopened.", "## Reopened", "Verdict\n-------\nFAIL", "Verdict\n=======\nFAIL",
            "| Item | Result |\n| --- | --- |\n| a | **Pending** |", "| Item | Status |\n| --- | --- |\n| a | Partial |",
            "| Item | Outcome |\n| --- | --- |\n| a | Open |", "**Not Met**", "Status: open",
            "Verdict: F\u0430IL", "Verdict: \uff26\uff21\uff29\uff2c", "Verdict: FA\u200bIL", "Verdict: F&#65;IL",
            "`x` ```FAIL```\n**Reopened:** 2026-10-10", "<!-- unclosed\n**Reopened:** 2026-10-10",
            "text <!-- unclosed\n**Reopened:** 2026-10-10", "    ```\n**Reopened:** 2026-10-10",
            "```\nnever closed\n", "~~~\nnever closed\n",
        ]
        for extra in bad:
            with self.subTest(extra=extra):
                self.assertTrue(self.closure_errors(self.TITLE + CLOSED_LINE + "\n\n" + extra + "\n"), extra)

    def test_f3_the_closed_line_and_title_have_one_positive_form(self):
        for closed in (
            '**Closed:** 2026-10-09 (draft), on the repository owner\'s instruction ("x y z").',
            '**Closed:** 2026-10-09 (provisional)',
            '**Closed:** 2026-10-09, pending owner approval.',
            '**Closed:** 2026-99-99, on the repository owner\'s instruction ("close unit 99").',
            '**Closed:** 2026-10-09, on the owner\'s instruction ("close unit 99").',
            '**Closed:** 2026-10-09, on the repository owner\'s instruction ("").',
        ):
            with self.subTest(closed=closed):
                self.assertTrue(self.closure_errors(self.TITLE + closed + "\n"), closed)
        for title in ("# Unit 99 (T): closure (superseded)", "# Unit 99 (T) VOID: closure", "# Units 1-100 (T): closure",
                      "# Unit 99: closure", "Unit 99 (T): closure"):
            with self.subTest(title=title):
                self.assertTrue(self.closure_errors(title + "\n\n" + CLOSED_LINE + "\n"), title)
        self.assertEqual(self.closure_errors(self.TITLE + CLOSED_LINE + "\n"), [])

    def test_f3_fences_follow_commonmark(self):
        ok = self.TITLE + CLOSED_LINE + "\n\n   ```\nVerdict: FAIL\n   ```\n"
        self.assertEqual(self.closure_errors(ok), [])  # 3-space indent is still a fence
        indented = self.TITLE + CLOSED_LINE + "\n\n    ```\n**Reopened:** 2026-10-10\n"
        self.assertTrue(self.closure_errors(indented))  # 4 spaces is a code block, not a fence
        inline = self.TITLE + CLOSED_LINE + "\n\n```FAIL``` text\n**Reopened:** 2026-10-10\n"
        self.assertTrue(self.closure_errors(inline))

    def test_f3_unicode_normalisation(self):
        text, problems = gen.normalize_for_matching("F\u200bA\u0456L \uff26\uff21\uff29\uff2c F&#65;IL")
        self.assertIn("FAIL", text)
        self.assertTrue(problems)  # the Cyrillic i
        self.assertEqual(gen.normalize_for_matching("plain text\ttab\n")[1], [])

    def test_f4_status_quotes_are_bound_to_the_unit_and_section(self):
        def case(heading, quote, state, body):
            with tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                (root / "docs/notes").mkdir(parents=True)
                (root / "docs/notes/status.md").write_text(body, encoding="utf-8")
                anchor = copy.deepcopy(BASE_ANCHORS["U051-BLOCKED-1"])
                anchor["state"] = state
                anchor["anchor_id"] = f"U051-{state}-1"
                anchor["_file"] = f"u051-{state.lower()}-1.anchor.yaml"
                anchor["source"] = {"path": "docs/notes/status.md", "hash_scope": "file", "sha256": gen.sha256_text(body)}
                anchor["locator"] = {"kind": "status_record", "path": "docs/notes/status.md", "heading": heading, "state_quote": quote}
                errors: list[str] = []
                val.check_anchor(root, anchor, errors, {51: "Auth Service"})
                return errors

        body = ("# Notes\\n\\n## Unit 51 (Auth Service): status\\n\\nIt is not a closure of this unit.\\n\\n"
                "## Unit 11 (Node identity): status\\n\\nUnit 11 is not a closure either, and is not closed.\\n").replace("\\n", "\n")
        self.assertEqual(case("Unit 51 (Auth Service): status", "It is not a closure of this unit.", "BLOCKED", body), [])
        wrong_section = case("Unit 51 (Auth Service): status", "Unit 11 is not a closure either, and is not closed.", "BLOCKED", body)
        self.assertTrue(has(wrong_section, "not in the section"), wrong_section)
        self.assertTrue(has(case("Units 3-12 summary", "It is not a closure of this unit.", "BLOCKED", body), "does not name unit 51"))
        negated = body.replace("It is not a closure of this unit.", "It was never so: it is not a closure of this unit.")
        self.assertTrue(has(case("Unit 51 (Auth Service): status", "It was never so: it is not a closure of this unit.", "BLOCKED", negated), "negated"))
        denied = body.replace("It is not a closure of this unit.", "Unit 51 is not in progress any more.")
        self.assertTrue(has(case("Unit 51 (Auth Service): status", "Unit 51 is not in progress any more.", "IN_PROGRESS", denied), "negated"))
        blocked_word = body.replace("It is not a closure of this unit.", "Unit 51 is not blocked any more.")
        self.assertTrue(has(case("Unit 51 (Auth Service): status", "Unit 51 is not blocked any more.", "BLOCKED", blocked_word), "negated"))

    def test_f4_headings_never_expand_ranges(self):
        self.assertEqual(gen.heading_units("Units 3-12: closure summary"), set())
        self.assertEqual(gen.heading_units("Units 3 to 12"), set())
        self.assertEqual(gen.heading_units("Units 3 and 11 (x)"), {3, 11})
        self.assertEqual(gen.heading_units("Unit 3 (x)"), {3})

    def test_f5_name_binding_needs_a_sentence_that_starts_with_the_name(self):
        row = gen.ledger_row(gen.read_source(ROOT, "docs/evidence/gate-ledger.md"), "O5")
        cells = gen.table_cells(row)
        zone = cells[3] + " " + cells[-1]
        at = zone.index("controller")
        sliced = zone[max(0, at - 30): at + 50]

        def mut(r, a):
            a["U036-WITHDRAWN-1"]["locator"]["decision_terms"] = [sliced]
            a["U036-WITHDRAWN-1"]["locator"]["unit_binding"] = "name:controller"

        self.assertTrue(has(mutated(mut), "pairs 'controller'"))
        long_term = "Velero: not adopted. " + "x" * 80

        def long(r, a):
            a["U035-WITHDRAWN-1"]["locator"]["decision_terms"] = [long_term]

        self.assertTrue(mutated(long))

    def test_f6_escaped_pipes_do_not_shift_columns(self):
        self.assertEqual(gen.table_cells("| a | b \\| c | d |"), ["a", "b | c", "d"])
        self.assertEqual(gen.table_cells("|a|b|"), ["a", "b"])
        self.assertEqual(gen.cell("a|b"), "a\\|b")
        row = "| O99 | 2026-10-09 | context \\| with pipe | **Owner instruction:** units 99 and 98 are dropped | Repository owner, instruction: \"drop 99 and 98\" |"
        self.assertEqual(len(gen.table_cells(row)), 5)

    def test_f7_supersession_cannot_fork(self):
        def mut(r, a):
            for name in ("U001-CLOSED-2", "U001-CLOSED-3"):
                extra = copy.deepcopy(a["U001-CLOSED-1"])
                extra.update(anchor_id=name, supersedes="U001-CLOSED-1", _file=f"{name.lower()}.anchor.yaml")
                a[name] = extra
            unit(r, 1)["anchors"] = ["U001-CLOSED-2", "U001-CLOSED-3"]

        self.assertTrue(has(mutated(mut), "must not fork"))

    def test_f9_nulls_and_nits(self):
        def null_anchors(r, a):
            unit(r, 1)["anchors"] = None

        def missing_plan(r, a):
            unit(r, 1)["governing_plan"] = "docs/Engineering Documents/no-such-plan.md"

        def current_reason(r, a):
            a["U001-CLOSED-1"]["historical_reason"] = "not historical; current"

        def zero_component(r, a):
            unit(r, 1)["component_inventory"]["components"][0]["id"] = "U001-C0"

        def padded_component(r, a):
            unit(r, 1)["component_inventory"]["components"][0]["id"] = "U001-C01"

        self.assertTrue(mutated(null_anchors))
        self.assertTrue(has(mutated(missing_plan), "governing_plan"))
        self.assertTrue(has(mutated(current_reason), "historical_reason"))
        self.assertTrue(has(mutated(zero_component), "INV4"))
        self.assertTrue(has(mutated(padded_component), "INV4"))

    def test_f8_classifier_selects_on_plan_linter_changes(self):
        script = (ROOT / ".github/scripts/classify-ci-changes.sh").read_text(encoding="utf-8")
        line = next(l for l in script.splitlines() if "hit[verification]=1" in l)
        for path in ("scripts/lint-plan-template.py", "scripts/lint-plan-integrity.py", "docs/plan-and-phase-standard.md"):
            self.assertIn(path, line)

    def test_f4b_open_states_cannot_quote_something_closed_or_forbidden(self):
        def case(state, quote):
            with tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                (root / "docs/notes").mkdir(parents=True)
                body = f"# Notes\n\n## Unit 51 status\n\n{quote}\n"
                (root / "docs/notes/s.md").write_text(body, encoding="utf-8")
                anchor = copy.deepcopy(BASE_ANCHORS["U051-BLOCKED-1"])
                anchor["state"] = state
                anchor["anchor_id"] = f"U051-{state}-1"
                anchor["_file"] = f"u051-{state.lower()}-1.anchor.yaml"
                anchor["source"] = {"path": "docs/notes/s.md", "hash_scope": "file", "sha256": gen.sha256_text(body)}
                anchor["locator"] = {"kind": "status_record", "path": "docs/notes/s.md", "heading": "Unit 51 status", "state_quote": quote}
                errors: list[str] = []
                val.check_anchor(root, anchor, errors, {51: "Auth Service"})
                return errors

        self.assertTrue(case("IN_PROGRESS", "Gate 26 is not closed, but unit 51 is CLOSED."))
        self.assertTrue(case("REOPENED", "Unit 51 should not be reopened."))
        self.assertTrue(case("REOPENED", "Unit 51 must not be reopened here."))
        self.assertEqual(case("REOPENED", "Unit 51 was reopened on the owner's say-so."), [])
        self.assertEqual(case("IN_PROGRESS", "Unit 51 is not closed: work is in progress."), [])

    def test_f9b_free_text_cannot_break_the_dashboard(self):
        for text in ("a <!-- b", "a > b", "a\nb"):
            with self.subTest(text=text):
                def mut(r, a, text=text):
                    unit(r, 1)["limitations"].append(text)

                self.assertTrue(has(mutated(mut), "free text must not contain"))

        def empty_triggers(r, a):
            unit(r, 1)["revalidation_triggers"] = []

        self.assertTrue(has(mutated(empty_triggers), "at least one trigger"))

    def test_f9c_a_combined_closure_needs_every_covered_unit_closed(self):
        def mut(r, a):
            unit(r, 9).update(state="NOT_STARTED", anchors=[])
            del a["U009-CLOSED-1"]

        self.assertTrue(has(mutated(mut), "covers unit 9, which the registry does not assert"))

    def test_survivors_round3_validator_rules(self):
        def with_addendum(text):
            return val.validate(copy.deepcopy(BASE_REGISTRY), copy.deepcopy(BASE_ANCHORS), ROOT, addendum_text=text)

        # R13: the addendum must list exactly 93 active units
        lines = ADDENDUM_TEXT.split("\n")
        index = next(i for i, l in enumerate(lines) if l.startswith("| 93 | 102 |"))
        short = "\n".join(lines[:index] + lines[index + 1:])
        self.assertTrue(has(with_addendum(short), "addendum lists 92 active units"))
        # R14: a unit cannot be both active and withdrawn
        marker_line = next(i for i, l in enumerate(lines) if l.startswith("## Ordering constraints represented"))
        row = "| 5 | Namespaces and security labels | Withdrawn by gate-ledger decision O5 |"
        both = "\n".join(lines[:marker_line - 2] + [row] + lines[marker_line - 2:])
        self.assertTrue(has(with_addendum(both), "both active and withdrawn/deferred"))

        # R30: git ids must be 40 hex characters
        def bad_id(r, a):
            r["sequence_authority"]["repository_revision"] = "zzz"

        self.assertTrue(has(mutated(bad_id), "40-character git id"))

        # R29: the governing deliverable must match the addendum
        def deliverable(r, a):
            unit(r, 5)["governing_deliverable"] = "D9"

        self.assertTrue(has(mutated(deliverable), "governing deliverable differs"))

        # R11/R12: a withdrawn unit has no position, deliverable or required maturity
        def position(r, a):
            unit(r, 17)["position"] = 5

        def dlv(r, a):
            unit(r, 17)["governing_deliverable"] = "D3"

        def maturity(r, a):
            unit(r, 17)["required_maturity"] = "Verified"

        self.assertTrue(has(mutated(position), "no execution position"))
        self.assertTrue(has(mutated(dlv), "no execution position or deliverable"))
        self.assertTrue(has(mutated(maturity), "no required maturity"))

        # R10: unavailable_* fields belong to EXPANDED_UNAVAILABLE only
        def stray(r, a):
            unit(r, 2)["component_inventory"]["unavailable_reason"] = "NO_TABLE"

        self.assertTrue(has(mutated(stray), "belong to EXPANDED_UNAVAILABLE only"))

        # R15: component order is part of the packet's content
        def reorder(r, a):
            comps = unit(r, 11)["component_inventory"]["components"]
            comps[0]["name"], comps[1]["name"] = comps[1]["name"], comps[0]["name"]

        self.assertTrue(has(mutated(reorder), "components differ from the packet table"))

        # R23: a ledger-entry anchor hashes the cited row, not the whole file
        def ledger_scope(r, a):
            a["U012-CLOSED-1"].update(
                authority_kind="ledger_entry",
                source={"path": "docs/evidence/gate-ledger.md", "hash_scope": "file", "sha256": "0" * 64},
                locator={"kind": "gate_ledger_entry", "entry": "O5", "closure_record": "docs/evidence/unit-12/closure.md",
                         "closure_record_sha256": "0" * 64, "unit_mapping": [12]},
            )

        self.assertTrue(has(mutated(ledger_scope), "ledger anchors hash the cited row"))

        # R24: a decision anchor hashes the cited row
        def decision_scope(r, a):
            a["U017-WITHDRAWN-1"]["source"]["hash_scope"] = "file"

        self.assertTrue(has(mutated(decision_scope), "decision anchors hash the cited ledger row"))

    def test_survivor_derive_rejects_a_heading_between_title_and_table(self):
        body = FIXTURE_CLOSURE.replace("## Capability maturity\n", "## Capability maturity\n\n## Something else\n")
        self.assertIsNone(gen.derive_historical_maturity(body))

    def test_survivors_round4_mutants(self):
        # a plain "not" before the state phrase is a negation on its own
        def case(state, quote):
            with tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                (root / "docs/notes").mkdir(parents=True)
                body = f"# Notes\n\n## Unit 51 status\n\n{quote}\n"
                (root / "docs/notes/s.md").write_text(body, encoding="utf-8")
                anchor = copy.deepcopy(BASE_ANCHORS["U051-BLOCKED-1"])
                anchor["state"] = state
                anchor["anchor_id"] = f"U051-{state}-1"
                anchor["_file"] = f"u051-{state.lower()}-1.anchor.yaml"
                anchor["source"] = {"path": "docs/notes/s.md", "hash_scope": "file", "sha256": gen.sha256_text(body)}
                anchor["locator"] = {"kind": "status_record", "path": "docs/notes/s.md", "heading": "Unit 51 status", "state_quote": quote}
                errors: list[str] = []
                val.check_anchor(root, anchor, errors, {51: "Auth Service"})
                return errors

        self.assertTrue(has(case("IN_PROGRESS", "Unit 51 is not in progress."), "negated"))
        self.assertEqual(case("IN_PROGRESS", "Unit 51 is in progress."), [])

        # a superseded closure anchor still needs a well-formed closure path
        def superseded_bad_path(r, a):
            old = copy.deepcopy(a["U001-CLOSED-1"])
            old.update(anchor_id="U001-CLOSED-0", _file="u001-closed-0.anchor.yaml")
            old["source"]["path"] = "docs/evidence/unit-51/exit-gate-status.md"
            old["locator"]["path"] = "docs/evidence/unit-51/exit-gate-status.md"
            a["U001-CLOSED-0"] = old
            a["U001-CLOSED-1"]["supersedes"] = "U001-CLOSED-0"

        errors = mutated(superseded_bad_path)
        self.assertTrue(has(errors, "closure path must be"), errors)

        # the title is a failure of its own, not only a side effect of "no units"
        self.assertTrue(any("title" in f for f in gen.parse_closure("# Unit 99: closure\n\n" + CLOSED_LINE + "\n")["failures"]))

        # an inline ```x``` is ordinary text: it must not open a fence that hides later lines
        inline = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n```FAIL``` x\n**Reopened:** 2026-10-10\n```\n"
        self.assertTrue(AnchorMutations()._closure_errors(inline))
        self.assertTrue(any("Reopened" in f for f in gen.parse_closure(inline)["failures"]))

    def test_round4_correction_path_for_combined_closures(self):  # N5
        def reopen_unit_8(r, a):
            successor = copy.deepcopy(a["U003-IN_PROGRESS-1"])
            successor.update(anchor_id="U008-REOPENED-1", unit_id=8, state="REOPENED", _file="u008-reopened-1.anchor.yaml")
            successor["locator"] = {"kind": "status_record", "path": "docs/notes/s.md", "heading": "Unit 8 status",
                                    "state_quote": "Unit 8 was reopened."}
            a["U008-REOPENED-1"] = successor
            a["U008-CLOSED-1"]["supersedes"] = None
            unit(r, 8).update(state="REOPENED", anchors=["U008-REOPENED-1"])
            a["U008-REOPENED-1"]["supersedes"] = "U008-CLOSED-1"

        errors = mutated(reopen_unit_8)
        self.assertFalse(has(errors, "covers unit 8"), errors)  # unit 9's valid closure no longer fails

    def test_round4_a_shared_closure_cannot_leave_a_unit_unasserted(self):  # N5, N6
        def mut(r, a):
            unit(r, 9).update(state="NOT_STARTED", anchors=[])
            del a["U009-CLOSED-1"]

        self.assertTrue(has(mutated(mut), "which the registry does not assert"))

        def ledger(r, a):
            a["U008-CLOSED-1"].update(
                authority_kind="ledger_entry",
                source={"path": "docs/evidence/gate-ledger.md", "hash_scope": "ledger_row", "sha256": "0" * 64},
                locator={"kind": "gate_ledger_entry", "entry": "O5", "closure_record": "docs/evidence/unit-8-9/closure.md",
                         "closure_record_sha256": "0" * 64, "unit_mapping": [8, 9]},
            )
            unit(r, 9).update(state="NOT_STARTED", anchors=[])
            del a["U009-CLOSED-1"]

        self.assertTrue(has(mutated(ledger), "which the registry does not assert"))

    def test_round4_unit_55_is_not_called_provisional(self):  # N7
        inventory = unit(BASE_REGISTRY, 55)["component_inventory"]
        self.assertEqual(inventory["classification"], "EXPANDED_UNAVAILABLE")
        self.assertEqual(inventory["unavailable_reason"], "UNAPPROVED_PACKET")

    def test_round4_indented_comment_is_not_a_comment(self):  # N8
        body = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n    <!--\nVerdict: FAIL\n    -->\n"
        self.assertTrue(AnchorMutations()._closure_errors(body))
        ok = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n   <!--\nVerdict: FAIL\n   -->\n"
        self.assertEqual(AnchorMutations()._closure_errors(ok), [])

    def test_round4_anchor_ids_are_plain(self):  # N9
        for bad in ("U001-CLOSED-1` **CURRENT: Verified** `x", "U001-CLOSED-1|x", "u001-closed-1", "U001-CLOSED-0", "U1-CLOSED-1"):
            with self.subTest(anchor_id=bad):
                def mut(r, a, bad=bad):
                    a["U001-CLOSED-1"]["anchor_id"] = bad
                    a["U001-CLOSED-1"]["_file"] = f"{bad.lower()}.anchor.yaml"

                self.assertTrue(has(mutated(mut), "anchor_id must look like"), bad)

    def test_round4_dashboard_records_but_does_not_assert_ratification(self):
        text = DASHBOARD.read_text(encoding="utf-8")
        self.assertIn("| Ratification record | Superseded by |", text)
        self.assertNotIn("| Ratified |", text)
        self.assertIn("Ratification is established by the owner's approval of the pull request", text)
        registry, anchors = copy.deepcopy(BASE_REGISTRY), copy.deepcopy(BASE_ANCHORS)
        anchors["U001-CLOSED-1"].update(ratified=True, ratification={"record": "docs/evidence/verification-registry-vr1/ratifications/r1.md",
                                                                      "record_sha256": "0" * 64, "commit": "0" * 40})
        rendered = gen.render(registry, anchors, ROOT)
        self.assertIn("`r1.md` (unverified)", rendered)
        self.assertIn("recorded ratification (structure checked, author not verified) | 1 |", rendered)

    def test_round4_limits_section_is_generated(self):
        text = DASHBOARD.read_text(encoding="utf-8")
        for phrase in ("It cannot show that a closure record is true", "never for", "UNKNOWN` until VR-3", "Other wording can pass",
                       "Whether an approved packet covers a whole unit"):
            self.assertIn(phrase, text)

    def test_round4_survivors(self):
        # M04: a fence needs at most three spaces of indent
        indented = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n    ```\nVerdict: FAIL\n```\n"
        self.assertTrue(any("FAIL" in f for f in gen.parse_closure(indented)["failures"]))
        # M05: an inline comment that never closes is reported, not silently cut
        inline = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\nnote <!-- Verdict: FAIL\n"
        self.assertTrue(AnchorMutations()._closure_errors(inline))
        # M36: a heading inside a fence is not a heading
        self.assertIsNone(gen.heading_section("```\n## H\nquote text here\n```\n", "H"))
        self.assertIsNotNone(gen.heading_section("## H\nquote text here\n", "H"))
        # M03: a longer fence is not closed by a shorter one
        nested = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n````\ncode\n```\nVerdict: FAIL\n````\n"
        self.assertEqual(AnchorMutations()._closure_errors(nested), [])
        # M14: a name term must start with the name; M34: a number term has a length cap
        row = gen.ledger_row(gen.read_source(ROOT, "docs/evidence/gate-ledger.md"), "O5")
        cells = gen.table_cells(row)
        zone = cells[3] + " " + cells[-1]
        at = zone.index("Velero")
        mid = zone[max(0, at - 20): at + 40]

        def not_starting(r, a):
            a["U035-WITHDRAWN-1"]["locator"]["decision_terms"] = [mid]

        self.assertTrue(has(mutated(not_starting), "pairs 'Velero'"))
        row44 = gen.ledger_row(gen.read_source(ROOT, "docs/evidence/gate-ledger.md"), "O44")
        cells44 = gen.table_cells(row44)
        zone44 = cells44[3] + " " + cells44[-1]
        start = zone44.index("units 16 and 23 are dropped")
        long_term = zone44[start: start + 200]
        self.assertGreater(len(long_term), 120)

        def too_long(r, a):
            a["U016-WITHDRAWN-1"]["locator"]["decision_terms"] = [long_term]

        self.assertTrue(has(mutated(too_long), "no decision term says unit 16"))

    def test_round5_honest_records_are_not_rejected(self):  # findings 1 and 4
        base = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n"
        for body in (
            "- Result: PASS 7 of 7; one residual risk stays open",
            "## Verdict\n\nPASS. Residual risks remain open",
            "Decision on gate 26: blocked until the tier review.",
            "| Risk | Note |\n| --- | --- |\n| a | Open |\n",
            "Measured latency was 850 \u00b5s.",
            "Closed-loop test passed.",
            "## Status of follow-ups\n\nA follow-up is pending.",
        ):
            with self.subTest(body=body):
                self.assertEqual(AnchorMutations()._closure_errors(base + body + "\n"), [], body)

    def test_round5_failures_still_rejected(self):
        base = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n"
        for body in (
            "Verdict: NO-GO", "EG3 did not pass.", "Unit 99 was re-opened.", "## Reopening", "The owner later rescinded this closure.",
            "is no longer considered closed", "open again", "Exit gates: 3 of 7 met; 4 not passed",
            "| Item | Result |\n| --- | --- |\n| a | Open |\n", "| Item | Result |\n| --- | --- |\n| a | failed: timeout |\n", "Status: open", "Status: pending",
            "Overall verdict: FAIL", "Result: 3 of 7 failed",
        ):
            with self.subTest(body=body):
                self.assertTrue(AnchorMutations()._closure_errors(base + body + "\n"), body)

    def test_round5_blocked_status_quotes(self):  # finding 1
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "docs/notes").mkdir(parents=True)
            quote = "Unit 13 is blocked until the Route 53 credential is issued."
            body = f"# Notes\n\n## Unit 13 (cert-manager): blocked\n\n{quote}\n"
            (root / "docs/notes/s.md").write_text(body, encoding="utf-8")
            anchor = copy.deepcopy(BASE_ANCHORS["U051-BLOCKED-1"])
            anchor.update(unit_id=13, anchor_id="U013-BLOCKED-1", _file="u013-blocked-1.anchor.yaml")
            anchor["source"] = {"path": "docs/notes/s.md", "hash_scope": "file", "sha256": gen.sha256_text(body)}
            anchor["locator"] = {"kind": "status_record", "path": "docs/notes/s.md", "heading": "Unit 13 (cert-manager): blocked", "state_quote": quote}
            errors: list[str] = []
            val.check_anchor(root, anchor, errors, {13: "cert-manager CRDs/controller"})
            self.assertEqual(errors, [])
            anchor["locator"]["state_quote"] = "Unit 13 is not blocked any more."
            body2 = body.replace(quote, "Unit 13 is not blocked any more.")
            (root / "docs/notes/s.md").write_text(body2, encoding="utf-8")
            anchor["source"]["sha256"] = gen.sha256_text(body2)
            errors = []
            val.check_anchor(root, anchor, errors, {13: "cert-manager CRDs/controller"})
            self.assertTrue(has(errors, "negated"))

    def test_round5_owner_decision_supports_only_deferred_or_withdrawn(self):  # finding 2
        def mut(r, a):
            unit(r, 21)["state"] = "BLOCKED"
            a["U021-DEFERRED-1"]["state"] = "BLOCKED"

        errors = mutated(mut)
        self.assertTrue(has(errors, "owner_decision supports only DEFERRED or WITHDRAWN"), errors)
        self.assertIn("bounded open state", DASHBOARD.read_text(encoding="utf-8"))

    def test_round5_maturity_note_follows_matched_components(self):  # finding 3
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "docs/evidence/unit-99").mkdir(parents=True)
            (root / "docs/evidence/unit-99/closure.md").write_text(FIXTURE_CLOSURE, encoding="utf-8")
            anchors = {"A": {"anchor_id": "A", "state": "CLOSED",
                             "locator": {"kind": "unit_closure_path", "path": "docs/evidence/unit-99/closure.md"}}}

            def note(component):
                unit_row = {"anchors": ["A"], "component_inventory": {"components": [{"name": component}]}}
                return gen.maturity_source_note(root, unit_row, anchors)

            self.assertIn("derived from the closure record's own tables", note("Thing"))
            self.assertIn("no row matches a registry component", note("Something else"))
        self.assertIn("has no canonical Capability maturity table", gen.maturity_source_note(
            ROOT, unit(BASE_REGISTRY, 1), BASE_ANCHORS))

    def test_round5_unit_3_limitation_is_dated(self):  # finding 6
        text = " ".join(unit(BASE_REGISTRY, 3)["limitations"])
        self.assertIn("As of the status record of 2026-10-08", text)
        self.assertNotIn("is not authorized", text)

    def test_round5_survivors(self):  # finding 7
        # M10: a two-hop correction (closed -> reopened -> closed again) is valid
        registry, anchors = copy.deepcopy(BASE_REGISTRY), copy.deepcopy(BASE_ANCHORS)
        mid = copy.deepcopy(anchors["U001-CLOSED-1"])
        mid.update(anchor_id="U001-CLOSED-2", supersedes="U001-CLOSED-1")
        last = copy.deepcopy(anchors["U001-CLOSED-1"])
        last.update(anchor_id="U001-CLOSED-3", supersedes="U001-CLOSED-2")
        anchors["U001-CLOSED-2"], anchors["U001-CLOSED-3"] = mid, last
        unit(registry, 1)["anchors"] = ["U001-CLOSED-3"]
        for name in ("U001-CLOSED-2", "U001-CLOSED-3"):
            anchors[name]["_file"] = f"{name.lower()}.anchor.yaml"
        self.assertEqual(check(registry, anchors), [])
        unit(registry, 1)["anchors"] = ["U001-CLOSED-2"]  # a superseded middle link cannot be cited
        self.assertTrue(has(check(registry, anchors), "INV20") or has(check(registry, anchors), "superseded"))
        # M11: a folder naming one unit cannot hold a record that names two
        errors: list[str] = []
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "docs/evidence/unit-8").mkdir(parents=True)
            (root / "docs/evidence/unit-8/closure.md").write_text(
                "# Units 8 and 9 (x): closure\n\n" + CLOSED_LINE + "\n", encoding="utf-8")
            val.check_closure(root, "docs/evidence/unit-8/closure.md", 8, [8, 9], errors, "fixture")
        self.assertTrue(has(errors, "folder units"))
        # M37: a setext heading is a heading
        self.assertIsNotNone(gen.heading_section("Unit 3 status\n-------------\nquote text here\n", "Unit 3 status"))
        # M14: 'current' is rejected anywhere in historical_reason
        def reason(r, a):
            a["U001-CLOSED-1"]["historical_reason"] = "historical record, shown as the current view"

        self.assertTrue(has(mutated(reason), "historical_reason"))
        # M18: any line that looks like a Closed line counts
        base = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n"
        for extra in ("closed: 2026-10-10", "Closed on 2026-10-10", "> **Closed:** 2026-10-10 again"):
            self.assertTrue(AnchorMutations()._closure_errors(base + extra + "\n"), extra)
        # M19: Greek lookalikes are rejected like Cyrillic ones
        self.assertTrue(any("lookalike" in f or "imitate" in f for f in gen.parse_closure(base + "\u0391\u0399L\n")["failures"]))
        # M22: an N/A reason cannot hide a semicolon
        self.assertEqual(gen._historical_cell("N/A (a; b; alternative: c)"), "UNKNOWN")
        # M25: a superseded anchor is not counted as a recorded ratification
        reg2, anc2 = copy.deepcopy(BASE_REGISTRY), copy.deepcopy(BASE_ANCHORS)
        newer = copy.deepcopy(anc2["U001-CLOSED-1"])
        newer.update(anchor_id="U001-CLOSED-2", supersedes="U001-CLOSED-1")
        anc2["U001-CLOSED-1"].update(ratified=True, ratification={"record": "docs/evidence/verification-registry-vr1/ratifications/r.md",
                                                                     "record_sha256": "0" * 64, "commit": "0" * 40})
        anc2["U001-CLOSED-2"] = newer
        unit(reg2, 1)["anchors"] = ["U001-CLOSED-2"]
        self.assertIn("recorded ratification (structure checked, author not verified) | 0 |", gen.render(reg2, anc2, ROOT))

    def test_round6_honest_wording_in_names_headings_and_prose(self):  # finding 1
        base = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n"
        honest = (
            "| Check | Result |\n| --- | --- |\n| Failover test | **PASS** |\n",
            "| Failure | Effect |\n| --- | --- |\n| a | b |\n",
            "| Check | Result |\n| --- | --- |\n| Invalid token is refused | PASS |\n",
            "| Check | Result |\n| --- | --- |\n| Incomplete multipart uploads are aborted | PASS |\n",
            "| Check | Result |\n| --- | --- |\n| Void check | PASS |\n",
            "| Check | Expected | Result |\n| --- | --- | --- |\n| x | Rejected (403) | PASS |\n",
            "| Check | Result |\n| --- | --- |\n| Fail one storage node | **PASS** |\n",
            "## Rejected alternatives\n\ntext\n",
            "## Superseded evidence\n\ntext\n",
            "State store failover was exercised and passed.",
            "- Withdrawn PR #500 was reviewed.",
            "Failures are injected one at a time.",
        )
        for body in honest:
            with self.subTest(body=body):
                self.assertEqual(AnchorMutations()._closure_errors(base + body + "\n"), [], body)

    def test_round6_failure_words_still_count_where_a_result_is_stated(self):
        base = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n"
        for body in (
            "| Check | Result |\n| --- | --- |\n| a | Failed |\n",
            "| Check | Status |\n| --- | --- |\n| a | rejected |\n",
            "| Check | Outcome |\n| --- | --- |\n| a | Pending |\n",
            "Result: 3 of 7 failed", "Verdict: invalid", "**FAILED**", "## Rejected", "## Failed",
            "## Verdict\n\nFAILED\n", "Status: blocked",
        ):
            with self.subTest(body=body):
                self.assertTrue(AnchorMutations()._closure_errors(base + body + "\n"), body)

    def test_round6_hard_wrapped_closed_is_not_a_second_closed_line(self):  # finding 2
        base = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n"
        self.assertEqual(AnchorMutations()._closure_errors(base + "closed by the repair in #512.\nclosed 2026-09-28)\n"), [])
        for extra in ("Closed: 2026-10-10", "closed on 2026-10-10", "**Closed:** 2026-10-10"):
            self.assertTrue(AnchorMutations()._closure_errors(base + extra + "\n"), extra)

    def test_round6_anchor_id_matches_unit_and_state(self):  # finding 3
        def wrong_state(r, a):
            moved = copy.deepcopy(a["U008-CLOSED-1"])
            moved.update(anchor_id="U008-CLOSED-2", state="REOPENED", _file="u008-closed-2.anchor.yaml", supersedes="U008-CLOSED-1")
            a["U008-CLOSED-2"] = moved
            unit(r, 8).update(state="REOPENED", anchors=["U008-CLOSED-2"])

        def wrong_unit(r, a):
            a["U002-CLOSED-1"]["anchor_id"] = "U003-CLOSED-1"
            a["U002-CLOSED-1"]["_file"] = "u003-closed-1.anchor.yaml"

        self.assertTrue(has(mutated(wrong_state), "to match its unit and state"))
        self.assertTrue(has(mutated(wrong_unit), "to match its unit and state"))

    def test_round6_packet_discovery_needs_a_heading_that_begins_with_the_unit(self):  # finding 4
        loose = gen.packet_units_loose
        self.assertEqual(loose("# Plan\n\n## Depends on Unit 66 (Temporal workers) and Units 53-54\n"), set())
        self.assertEqual(loose("# Plan\n\n## Unit 66 (\"Temporal Workers\"), Stage F\n"), {66})
        self.assertEqual(loose("# Units 53\u201354 \u2014 Outbox\n"), {53, 54})
        self.assertEqual(loose("# Phase AUTH-1 \u2014 Unit 51 Exit-Gate Items\n"), {51})
        self.assertEqual(loose("# Notes\n\nUnit 12 is mentioned in prose.\n"), set())

    def test_round6_survivors(self):  # finding 5
        # number binding: "units 21 and 22" must not bind unit 2
        def binds_unit_2(r, a):
            a["U021-DEFERRED-1"]["unit_id"] = 2
            a["U021-DEFERRED-1"]["anchor_id"] = "U002-DEFERRED-1"
            a["U021-DEFERRED-1"]["_file"] = "u002-deferred-1.anchor.yaml"

        errors: list[str] = []
        anchor = copy.deepcopy(BASE_ANCHORS["U021-DEFERRED-1"])
        anchor.update(unit_id=2, anchor_id="U002-DEFERRED-1", _file="u002-deferred-1.anchor.yaml")
        val.check_decision(ROOT, anchor, errors, "fixture", "Architecture reconciliation decision")
        self.assertTrue(has(errors, "no decision term says unit 2 is deferred"), errors)
        # nested subsection: a quote in a deeper heading is outside the cited section
        text = "# Notes\n\n## Unit 51 status\n\nIntro line.\n\n### Unit 51 detail\n\nUnit 51 is not a closure here.\n\n## Other\n"
        section = gen.heading_section(text, "Unit 51 status")
        self.assertIn("not a closure", section)  # a nested subsection belongs to its parent section
        self.assertNotIn("Other", section)
        sibling = "# Notes\n\n## Unit 51 status\n\nIntro.\n\n## Unit 11 status\n\nUnit 11 is not a closure either.\n"
        self.assertNotIn("Unit 11", gen.heading_section(sibling, "Unit 51 status"))
        # re-opened spelling supports REOPENED
        self.assertTrue(re.search(val.STATUS_WORDS["REOPENED"], "Unit 8 was re-opened."))

    def test_round7_ratification_count_and_value_gap(self):
        anchors = {"A": {"ratified": True, "supersedes": None}, "B": {"ratified": True, "supersedes": "A"},
                   "C": {"ratified": False, "supersedes": None}}
        self.assertEqual(val.recorded_ratifications(anchors), 1)  # A is superseded by B
        base = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n"
        honest = "Result: the measured latency stayed flat while the invalid token was refused as expected.\n"
        self.assertEqual(AnchorMutations()._closure_errors(base + honest), [])
        self.assertTrue(AnchorMutations()._closure_errors(base + "Result: 3 of 7 failed\n"))

    def test_round8_ledger_entry_supports_only_closed(self):
        def mut(r, a):
            a["U012-CLOSED-1"].update(
                state="REOPENED", authority_kind="ledger_entry",
                source={"path": "docs/evidence/gate-ledger.md", "hash_scope": "ledger_row", "sha256": "0" * 64},
                locator={"kind": "gate_ledger_entry", "entry": "O5", "closure_record": "docs/evidence/unit-12/closure.md",
                         "closure_record_sha256": "0" * 64, "unit_mapping": [12]})
            unit(r, 12)["state"] = "REOPENED"

        self.assertTrue(has(mutated(mut), "a closure record supports only CLOSED"))

    def test_round8_gap_tests(self):
        def dangling(r, a):
            unit(r, 1)["anchors"] = ["U001-CLOSED-1", "U001-CLOSED-9"]

        self.assertTrue(has(mutated(dangling), "does not exist"))

        def other_path(r, a):
            a["U003-IN_PROGRESS-1"]["locator"]["path"] = "docs/evidence/unit-51/exit-gate-status.md"

        self.assertTrue(has(mutated(other_path), "locator.path must equal source.path"))

        def maturity(r, a):
            unit(r, 5)["required_maturity"] = "Coded"

        self.assertTrue(has(mutated(maturity), "require maturity Verified"))
        text = DASHBOARD.read_text(encoding="utf-8")
        for phrase in ("never a gate closure", "Default state: blocked", "Open items: none.", "supports only `CLOSED`"):
            self.assertIn(phrase, text)

    def test_round9_second_table_uses_its_own_header(self):  # M22
        base = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n"
        two = ("| Evidence | Where |\n| --- | --- |\n| a | b |\n\nText between.\n\n"
               "| # | Item | Status |\n| --- | --- | --- |\n| 1 | x | Failed |\n")
        self.assertTrue(AnchorMutations()._closure_errors(base + two))
        fine = two.replace("Failed", "PASS")
        self.assertEqual(AnchorMutations()._closure_errors(base + fine), [])

    def test_round9_small_limits(self):  # M18, M51, M17, M19
        short = "# Unit 99 (T): closure\n\n**Closed:** 2026-10-09, on the repository owner's instruction (\"ok\").\n"
        self.assertTrue(AnchorMutations()._closure_errors(short))
        base = "# Unit 99 (T): closure\n\n" + CLOSED_LINE + "\n\n"
        self.assertTrue(AnchorMutations()._closure_errors(base + "## Not closed\n"))
        # a longer fence is closed only by an equal or longer one; a longer closer also closes
        self.assertEqual(AnchorMutations()._closure_errors(base + "```\ncode\n````\ntext\n"), [])
        # a one-dash line under text is not a setext underline
        self.assertEqual(gen._atx_lines(["Text", "-"])[1], "-")
        self.assertEqual(gen._atx_lines(["Text", "---"])[0], "## Text")
        self.assertEqual(gen._atx_lines(["Text", "--"])[0], "## Text")

    def test_round9_validator_guards(self):  # M4, M8, M60, M24
        text = "# R\n\nRatified by: repository owner\nAnchor: U001-CLOSED-1\n"
        with tempfile.TemporaryDirectory() as rtmp:
            repo = Path(rtmp)
            (repo / val.RATIFICATION_DIR).mkdir(parents=True)
            (repo / val.RATIFICATION_DIR / "x.md").write_text(text, encoding="utf-8")
            git = ["git", "-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"]
            subprocess.run(["git", "init", "-q"], cwd=repo, check=True)
            subprocess.run(git + ["add", "-A"], cwd=repo, check=True, capture_output=True)
            subprocess.run(git + ["commit", "-qm", "c"], cwd=repo, check=True, capture_output=True)
            tree = subprocess.run(["git", "rev-parse", "HEAD^{tree}"], cwd=repo, capture_output=True, text=True).stdout.strip()
            head = subprocess.run(["git", "rev-parse", "HEAD"], cwd=repo, capture_output=True, text=True).stdout.strip()

            def ratified(commit):
                a = copy.deepcopy(BASE_ANCHORS["U001-CLOSED-1"])
                a.update(ratified=True, approved_by="repository owner")
                a["ratification"] = {"record": val.RATIFICATION_DIR + "x.md", "record_sha256": gen.sha256_text(text), "commit": commit}
                errors: list[str] = []
                val.check_ratification(repo, a, errors, "fixture")
                return errors

            self.assertEqual(ratified(head), [])
            self.assertTrue(has(ratified(tree), "not in this repository"))
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "docs/evidence").mkdir(parents=True)
            (root / "docs/evidence/gate-ledger.md").write_text("| O99 | 2026-10-09 | ctx |\n", encoding="utf-8")
            a = copy.deepcopy(BASE_ANCHORS["U016-WITHDRAWN-1"])
            a["locator"]["decision_id"] = "O99"
            errors: list[str] = []
            val.check_decision(root, a, errors, "fixture", "Reflector")
            self.assertTrue(has(errors, "5 expected columns"), errors)
        long_term = "Velero: not adopted. " + "x" * 70

        def cap(r, an):
            an["U035-WITHDRAWN-1"]["locator"]["decision_terms"] = [long_term]

        self.assertTrue(has(mutated(cap), "no decision term pairs"))
        short_row = FIXTURE_CLOSURE.replace(
            "| Thing | Yes | Yes | N/A (ansible-owned; alternative: role tests) | N/A | Yes | No | `Verified` | `Running` | x |",
            "| Thing | Yes |")
        self.assertNotEqual(short_row, FIXTURE_CLOSURE)
        self.assertIsNone(gen.derive_historical_maturity(short_row))

    @unittest.skipUnless(BASH and shutil.which("git"), "needs a working bash and git")
    def test_round9_classifier_sees_renames_out_of_the_watched_set(self):
        script = (ROOT / ".github/scripts/classify-ci-changes.sh").read_text(encoding="utf-8")
        with tempfile.TemporaryDirectory() as tmp:
            work = Path(tmp)
            (work / ".github/scripts").mkdir(parents=True)
            (work / ".github/scripts/classify-ci-changes.sh").write_text(script, encoding="utf-8", newline="\n")
            (work / "docs/evidence/unit-1").mkdir(parents=True)
            (work / "docs/evidence/unit-1/closure.md").write_text("# x\n", encoding="utf-8")
            git = ["git", "-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"]
            subprocess.run(["git", "init", "-q"], cwd=work, check=True)
            subprocess.run(git + ["add", "-A"], cwd=work, check=True, capture_output=True)
            subprocess.run(git + ["commit", "-qm", "base"], cwd=work, check=True, capture_output=True)
            base = subprocess.run(["git", "rev-parse", "HEAD"], cwd=work, check=True, capture_output=True, text=True).stdout.strip()
            (work / "archive").mkdir()
            subprocess.run(["git", "mv", "docs/evidence/unit-1/closure.md", "archive/closure.md"], cwd=work, check=True)
            subprocess.run(git + ["commit", "-qm", "move out"], cwd=work, check=True, capture_output=True)
            env = {"PATH": os.environ["PATH"], "EVENT_NAME": "pull_request", "PR_BASE": base, "HEAD_SHA": "HEAD", "GITHUB_OUTPUT": "out.txt"}
            subprocess.run([BASH, ".github/scripts/classify-ci-changes.sh"], cwd=work, env=env, check=True, capture_output=True)
            self.assertIn("verification=true", (work / "out.txt").read_text(encoding="utf-8").split())

    def test_round10_unmatched_maturity_rows_never_leak_into_a_component(self):  # M71
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "docs/evidence/unit-99").mkdir(parents=True)
            (root / "docs/evidence/unit-99/closure.md").write_text(FIXTURE_CLOSURE, encoding="utf-8")
            anchors = {"A": {"anchor_id": "A", "state": "CLOSED",
                             "locator": {"kind": "unit_closure_path", "path": "docs/evidence/unit-99/closure.md"}}}
            unit_row = {"state": "CLOSED", "anchors": ["A"], "component_inventory": {"components": [{"name": "Something else"}]}}
            self.assertEqual(gen.component_maturity(root, unit_row, anchors, "Something else"), ("UNKNOWN",) * 6)
            self.assertEqual(gen.component_maturity(root, unit_row, anchors, "Thing")[0], "Yes (historical)")

    def test_survivor_classes(self):
        # duplicate anchor ids across files
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            (directory / "a.anchor.yaml").write_text("anchor_id: X\\n".replace("\\n", "\n"), encoding="utf-8")
            (directory / "b.anchor.yaml").write_text("anchor_id: X\\n".replace("\\n", "\n"), encoding="utf-8")
            with self.assertRaises(gen.RegistryError):
                gen.load_anchors(directory)
        # historical must be exactly true, not merely truthy
        def truthy(r, a):
            a["U001-CLOSED-1"]["historical"] = "yes"

        self.assertTrue(has(mutated(truthy), "historical: true"))
        # supersedes an unknown anchor
        def unknown(r, a):
            a["U001-CLOSED-1"]["supersedes"] = "NOPE-1"

        self.assertTrue(has(mutated(unknown), "unknown anchor"))
        # hash scope
        def closure_scope(r, a):
            a["U001-CLOSED-1"]["source"]["hash_scope"] = "ledger_row"

        def decision_scope(r, a):
            a["U017-WITHDRAWN-1"]["source"]["hash_scope"] = "file"

        self.assertTrue(has(mutated(closure_scope), "ledger_row") or has(mutated(closure_scope), "whole file") or mutated(closure_scope))
        self.assertTrue(has(mutated(decision_scope), "hash the cited ledger row"))
        self.assertTrue(has(mutated(closure_scope), "whole file"))
        # locator path must equal source path
        def locator_path(r, a):
            a["U001-CLOSED-1"]["locator"]["path"] = "docs/evidence/unit-2/closure.md"

        self.assertTrue(has(mutated(locator_path), "locator.path must equal source.path"))
        # schema strings
        def anchor_schema(r, a):
            a["U001-CLOSED-1"]["schema"] = "other/1"

        def registry_schema(r, a):
            r["schema"] = "other/1"

        self.assertTrue(has(mutated(anchor_schema), "schema must be"))
        self.assertTrue(has(mutated(registry_schema), "schema must be"))
        # a symlink may not lead out of the repository
        with tempfile.TemporaryDirectory() as tmp, tempfile.TemporaryDirectory() as outside:
            root = Path(tmp)
            (Path(outside) / "secret.md").write_text("x", encoding="utf-8")
            try:
                os.symlink(outside, root / "link", target_is_directory=True)
            except (OSError, NotImplementedError):
                self.skipTest("cannot create symlinks here")
            with self.assertRaises(gen.RegistryError):
                gen.safe_path(root, "link/secret.md")


if __name__ == "__main__":
    unittest.main()
