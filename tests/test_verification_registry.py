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

    def test_counts_and_disposition_sets(self):  # EG1, EG2, EG3
        units = BASE_REGISTRY["units"]
        self.assertEqual([u["id"] for u in units], sorted(range(1, 103)))
        by = lambda d: sorted(u["id"] for u in units if u["disposition"] == d)
        self.assertEqual(len(by("ACTIVE")), 93)
        self.assertEqual(by("DEFERRED"), [21, 22])
        self.assertEqual(by("WITHDRAWN"), [16, 17, 18, 23, 35, 36, 37])

    def test_unit_51_is_blocked_not_closed(self):
        self.assertEqual(unit(BASE_REGISTRY, 51)["state"], "BLOCKED")

    def test_closed_set(self):
        closed = sorted(u["id"] for u in BASE_REGISTRY["units"] if u["state"] == "CLOSED")
        self.assertEqual(closed, [1, 2, 4, 5, 6, 7, 8, 9, 10, 12])


class InventoryMutations(unittest.TestCase):
    def test_missing_unit_rejected(self):  # EG1
        self.assertTrue(has(mutated(lambda r, a: r["units"].pop()), "INV1"))

    def test_duplicate_unit_rejected(self):  # EG1
        self.assertTrue(has(mutated(lambda r, a: r["units"].append(copy.deepcopy(r["units"][0]))), "INV1"))

    def test_disposition_differs_from_addendum(self):  # EG3
        def mut(r, a):
            u = unit(r, 22)
            u["disposition"], u["state"] = "WITHDRAWN", "WITHDRAWN"

        self.assertTrue(has(mutated(mut), "EG3"))

    def test_component_owned_twice_rejected(self):  # EG4
        def mut(r, a):
            unit(r, 2)["component_inventory"]["components"][0]["id"] = "U001-C1"

        self.assertTrue(has(mutated(mut), "INV4"))

    def test_machine_readable_must_match_packet(self):  # EG5
        def mut(r, a):
            unit(r, 11)["component_inventory"]["components"].pop()

        self.assertTrue(has(mutated(mut), "EG5"))

    def test_unavailable_cannot_claim_completeness(self):  # EG6
        def mut(r, a):
            unit(r, 52)["component_inventory"]["complete"] = True

        self.assertTrue(has(mutated(mut), "INV5"))

    def test_withdrawn_or_deferred_unit_keeps_its_decision_state(self):  # INV3
        def withdrawn_dropped(r, a):
            unit(r, 16).update(state="NOT_STARTED", anchors=[])
            del a["U016-WITHDRAWN-1"]

        def deferred_dropped(r, a):
            unit(r, 21).update(state="NOT_STARTED", anchors=[])
            del a["U021-DEFERRED-1"]

        def active_withdrawn(r, a):
            unit(r, 5).update(state="WITHDRAWN")

        self.assertTrue(has(mutated(withdrawn_dropped), "INV3"))
        self.assertTrue(has(mutated(deferred_dropped), "INV3"))
        self.assertTrue(has(mutated(active_withdrawn), "INV3"))

    def test_unknown_registry_keys_rejected(self):  # INV14: no current-state fields can be added
        def mut(r, a):
            unit(r, 1)["current_maturity"] = {"Verified": "Yes"}

        self.assertTrue(has(mutated(mut), "unknown keys"))

class AnchorMutations(unittest.TestCase):
    def test_anchor_inside_source_directory_rejected(self):  # EG7
        def mut(r, a):
            a["U001-CLOSED-1"]["source"]["path"] = "docs/verification/units.yaml"
            a["U001-CLOSED-1"]["locator"]["path"] = "docs/verification/units.yaml"

        self.assertTrue(has(mutated(mut), "INV7"))

    def test_stale_hash_rejected(self):  # EG8
        def mut(r, a):
            a["U001-CLOSED-1"]["source"]["sha256"] = "0" * 64

        self.assertTrue(has(mutated(mut), "INV8"))

    def test_stale_ledger_row_hash_rejected(self):  # EG8
        def mut(r, a):
            a["U017-WITHDRAWN-1"]["source"]["sha256"] = "f" * 64

        self.assertTrue(has(mutated(mut), "INV8"))

    def test_crlf_does_not_change_hashes(self):  # EG8 (Windows checkouts)
        self.assertEqual(gen.sha256_text("a\r\nb\r\n"), gen.sha256_text("a\nb\n"))

    def test_closed_without_anchor_rejected(self):  # EG9
        def mut(r, a):
            unit(r, 1)["anchors"] = []

        self.assertTrue(has(mutated(mut), "INV9"))

    def test_orphan_anchor_rejected(self):  # EG9
        def mut(r, a):
            extra = copy.deepcopy(a["U001-CLOSED-1"])
            extra["anchor_id"] = "U001-CLOSED-2"
            extra["_file"] = "u001-closed-2.anchor.yaml"
            a["U001-CLOSED-2"] = extra

        self.assertTrue(has(mutated(mut), "not cited by any unit"))

    def test_multi_unit_closure_must_name_every_unit(self):  # EG10
        def mut(r, a):
            a["U008-CLOSED-1"]["locator"]["covered_units"] = [8]

        self.assertTrue(has(mutated(mut), "covered_units"))

    def _closure_errors(self, body: str, unit_id: int = 99, covered=None) -> list[str]:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "docs/evidence/unit-99").mkdir(parents=True)
            (root / "docs/evidence/unit-99/closure.md").write_text(body, encoding="utf-8")
            errors: list[str] = []
            val.check_closure(root, "docs/evidence/unit-99/closure.md", unit_id, [99] if covered is None else covered, errors, "fixture")
            return errors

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

    def test_authority_kind_must_match_locator(self):  # EG11
        def mut(r, a):
            a["U051-BLOCKED-1"]["authority_kind"] = "closure_record"

        self.assertTrue(has(mutated(mut), "INV12"))

    def test_historical_flag_and_approval_fields_required(self):  # EG12
        for field, value in (("historical", False), ("historical_reason", ""), ("decision", ""),
                             ("approval_ref", ""), ("approved_by", " ")):
            with self.subTest(field=field):
                def mut(r, a, field=field, value=value):
                    a["U001-CLOSED-1"][field] = value

                self.assertTrue(has(mutated(mut), "INV13"), field)

class DecisionAttribution(unittest.TestCase):
    def test_owner_instruction_must_be_quoted_verbatim(self):  # EG13
        def mut(r, a):
            a["U017-WITHDRAWN-1"]["locator"]["owner_instruction"] = "drop everything"

        self.assertTrue(has(mutated(mut), "verbatim"))

    def test_builder_text_must_be_disclosed(self):  # EG13
        def mut(r, a):
            a["U016-WITHDRAWN-1"]["locator"]["builder_proposed"] = []

        self.assertTrue(has(mutated(mut), "does not disclose"))

class Authority(unittest.TestCase):
    def test_blob_mismatch_rejected(self):  # EC1
        _, problem = val.git_blob_text(ROOT, AUTHORITY["repository_revision"], AUTHORITY["path"], "0" * 40)
        self.assertIn("blob mismatch", problem)

    def test_shadowing_working_copy_rejected(self):  # EC1
        shadow = ADDENDUM_TEXT.replace("| 3 | 11 | Node identity", "| 3 | 99 | Node identity")
        self.assertTrue(has(check(working=shadow), "shadowing"))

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

    def test_missing_tables_yield_none(self):  # EG16
        self.assertIsNone(gen.derive_historical_maturity("# Unit 4 closure\n\n| a | b |\n"))
        self.assertIsNone(gen.derive_historical_maturity(FIXTURE_CLOSURE.replace("## Evidence Manifest", "## Something else")))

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

    def test_o5_is_attributed_as_delegated_not_instructed(self):  # finding 6
        for uid in (35, 36, 37):
            anchor = BASE_ANCHORS[f"U0{uid}-WITHDRAWN-1"]
            self.assertEqual(anchor["locator"]["owner_instruction"], "adopting the resolution proposed there")
            self.assertIn("delegated", anchor["approved_by"])
            self.assertEqual(anchor["locator"]["unit_binding"], "name:Velero")
        row = gen.ledger_row(gen.read_source(ROOT, "docs/evidence/gate-ledger.md"), "O5")
        self.assertIn("delegating the call to best-practice advice", row)

class TierTwoRound2(unittest.TestCase):
    """One negative test per round 2 finding (N1-N12) and per surviving mutant (M6, M7, M14, M18, M25, M26)."""

    BASE = '# Unit 99 (T): closure\n\n' + CLOSED_LINE + '\n'

    def closure_errors(self, extra: str, title: str | None = None, covered=None):
        body = (title + self.BASE.split("\n", 1)[1]) if title else self.BASE
        return AnchorMutations()._closure_errors(body + extra, covered=covered)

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

    def test_n7_large_inputs_stay_fast(self):
        import time

        start = time.time()
        gen.parse_closure("\n" * 80000 + "x\n" * 10)
        gen.parse_closure("# Unit 1: closure\n**Closed:** 2026-10-09\n" + "   \n" * 80000)
        gen.strip_code("```\n" * 8000)
        gen.derive_historical_maturity("## Capability maturity\n" + "|\n" * 50000)
        self.assertLess(time.time() - start, 10)

    def test_n9_supersession_cycles_rejected(self):
        def mut(r, a):
            for first, second in (("U001-CLOSED-8", "U001-CLOSED-9"), ("U001-CLOSED-9", "U001-CLOSED-8")):
                extra = copy.deepcopy(a["U001-CLOSED-1"])
                extra.update(anchor_id=first, supersedes=second, _file=f"{first.lower()}.anchor.yaml")
                a[first] = extra

        self.assertTrue(has(mutated(mut), "supersession cycle"))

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

    def test_f7_supersession_cannot_fork(self):
        def mut(r, a):
            for name in ("U001-CLOSED-2", "U001-CLOSED-3"):
                extra = copy.deepcopy(a["U001-CLOSED-1"])
                extra.update(anchor_id=name, supersedes="U001-CLOSED-1", _file=f"{name.lower()}.anchor.yaml")
                a[name] = extra
            unit(r, 1)["anchors"] = ["U001-CLOSED-2", "U001-CLOSED-3"]

        self.assertTrue(has(mutated(mut), "must not fork"))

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

    def test_round8_ledger_entry_supports_only_closed(self):
        def mut(r, a):
            a["U012-CLOSED-1"].update(
                state="REOPENED", authority_kind="ledger_entry",
                source={"path": "docs/evidence/gate-ledger.md", "hash_scope": "ledger_row", "sha256": "0" * 64},
                locator={"kind": "gate_ledger_entry", "entry": "O5", "closure_record": "docs/evidence/unit-12/closure.md",
                         "closure_record_sha256": "0" * 64, "unit_mapping": [12]})
            unit(r, 12)["state"] = "REOPENED"

        self.assertTrue(has(mutated(mut), "a closure record supports only CLOSED"))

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

if __name__ == "__main__":
    unittest.main()
