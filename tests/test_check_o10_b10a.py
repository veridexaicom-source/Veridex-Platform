"""Tests for B10-A (guard recovery-or-alert) and B10-B (global timeout safety).

Owner decision O11 (docs/evidence/gate-ledger.md, 2026-09-22). Argo CD
semantics are v3.5.3, verified from source (see scripts/check-o10-argocd-
config.py). The guard Application fixture is the live cluster-policies
Application read 2026-09-22; the AppProject is the repository's
gitops/projects/veridex.yaml (repository evidence, not a live read).
"""

from __future__ import annotations

import copy
import importlib.util
import json
import shutil
import tempfile
import unittest
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("b10", ROOT / "scripts" / "check-o10-argocd-config.py")
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC.loader
SPEC.loader.exec_module(MODULE)

CM = json.loads((ROOT / "tests/fixtures/argocd-cm-2026-09-22.json").read_text(encoding="utf-8"))
APP = json.loads((ROOT / "tests/fixtures/guard-application-2026-09-22.json").read_text(encoding="utf-8"))
PROJ = yaml.safe_load((ROOT / "gitops/projects/veridex.yaml").read_text(encoding="utf-8"))
REASON = "The 600-second guard recovery-or-alert objective is not yet demonstrated end to end."


def params(**data):
    return {"apiVersion": "v1", "kind": "ConfigMap",
            "metadata": {"name": "argocd-cmd-params-cm", "namespace": "argocd"}, "data": data}


GOOD_P1_RECORD = (
    "```yaml\ncheck: G14-B11 (P1, scheduled drift check)\nresult: PASS\n```\n\n"
    "Test page delivered after 240 s. Fields: "
    + ", ".join(sorted(MODULE.P1_REQUIRED_ALERT_FIELDS))
    + ". O10DriftCheckMissed fired when the CronJob was suspended.\n"
)


class B10ATests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = Path(self.tmp.name)
        for rel in ("p1/delivery.md", "p1/missed-run.md", "b10b/cert.md", "b10b/cnpg.md",
                    "b10b/hooks.md", "b10b/retry.md"):
            (self.root / rel).parent.mkdir(parents=True, exist_ok=True)
            (self.root / rel).write_text(GOOD_P1_RECORD if rel.startswith("p1/") else "record", encoding="utf-8")

    def tearDown(self):
        self.tmp.cleanup()

    def p1(self, **over):
        ev = {
            "alert_delivery_test": {"record": "p1/delivery.md", "delivered_within_seconds": 240,
                                    "severity": "high", "destination": "ops-pager", "destination_monitored": True},
            "alert_fields_verified": sorted(MODULE.P1_REQUIRED_ALERT_FIELDS),
            "missed_run_test": {"record": "p1/missed-run.md", "passed": True},
        }
        for k, v in over.items():
            ev[k] = v
        return ev

    def b10b(self):
        return {"cert_manager_root_cause": "b10b/cert.md", "cnpg_m1_m4": "b10b/cnpg.md",
                "hook_and_wave_durations": "b10b/hooks.md", "retry_policy_inventory": "b10b/retry.md"}

    def run_a(self, cm=None, cp=None, app=None, proj=None, p1=None, b10b=None):
        return MODULE.check_b10a(cm or copy.deepcopy(CM), cp, app or copy.deepcopy(APP),
                                 proj or copy.deepcopy(PROJ), p1, b10b, str(self.root))

    def assertHas(self, items, needle):
        self.assertTrue(any(needle in x for x in items), f"{needle!r} not in {items}")

    # ------------------------------------------------ observed state

    def test_observed_state_fails_with_the_stated_reason(self):
        lines, fails = self.run_a()
        self.assertHas(fails, REASON)
        self.assertHas(fails, "P1 alert-delivery evidence not supplied")

    def test_live_absence_of_retry_policy_is_the_autosync_builtin_default(self):
        # The live guard Application has no spec.syncPolicy.retry. In v3.5.3
        # an automated sync then runs with RetryStrategy{Limit: 5} and the
        # built-in 5s x2 3m backoff (review X3), which is exactly the
        # 2026-09-17 incident's 10, 20, 40, 80, 160 s sequence.
        self.assertNotIn("retry", APP["spec"]["syncPolicy"])
        lines, _ = self.run_a()
        self.assertHas(lines, "auto-sync built-in default (no spec.syncPolicy.retry): retries 5, "
                              "waits [10, 20, 40, 80, 160] (sum 310s)")

    def test_explicit_limit_zero_means_no_retries(self):
        app = copy.deepcopy(APP)
        app["spec"]["syncPolicy"]["retry"] = {"limit": 0}
        lines, _ = self.run_a(app=app)
        self.assertHas(lines, "spec.syncPolicy.retry sets Limit 0")

    # ------------------------------------------------ deletion vs failed apply

    def test_deletion_drift_restores_through_self_heal(self):
        lines, _ = self.run_a()
        self.assertHas(lines, "scenario D1 drift, watch event seen      : restore sync starts <= 300s")
        self.assertHas(lines, "scenario D2 drift, watch event missed    : restore sync starts <= 480s")

    def test_deletion_drift_restoration_is_not_claimed_verified(self):
        # Review X4: "restored and verified" -- the sync starting is not
        # verification; only a live G14-B9 run (P1) verifies it.
        lines, _ = self.run_a()
        self.assertHas(lines, "NOT verified -- restoration is verified only by a live G14-B9 run (P1)")
        self.assertHas(lines, "D (drift): restoration is not verified without P1's live G14-B9 check")

    def test_failed_apply_is_not_guaranteed_after_builtin_retries(self):
        lines, _ = self.run_a()
        self.assertHas(lines, "never after the last one (auto-sync will not start a new sync to the same revision)")
        self.assertHas(lines, "F (failed apply): automatic restoration cannot be guaranteed")

    def test_failed_apply_with_retry_policy_reports_schedule_but_still_needs_alert(self):
        app = copy.deepcopy(APP)
        app["spec"]["syncPolicy"]["retry"] = {"limit": 5, "backoff": {"duration": "10s", "factor": 2, "maxDuration": "3m"}}
        lines, _ = self.run_a(app=app)
        # retry k waits min(10s * 2^k, 3m): 20, 40, 80, 160, 180
        self.assertHas(lines, "spec.syncPolicy.retry: retries 5, waits [20, 40, 80, 160, 180] (sum 480s)")
        self.assertHas(lines, "F (failed apply): automatic restoration cannot be guaranteed")

    def test_retry_backoff_omitted_fields_use_argocd_defaults(self):
        app = copy.deepcopy(APP)
        app["spec"]["syncPolicy"]["retry"] = {"limit": 3}
        lines, _ = self.run_a(app=app)
        self.assertHas(lines, "waits [10, 20, 40]")

    def test_retry_refresh_is_reported(self):
        app = copy.deepcopy(APP)
        app["spec"]["syncPolicy"]["retry"] = {"limit": 2, "refresh": True}
        lines, _ = self.run_a(app=app)
        self.assertHas(lines, "refresh=True")

    def test_unlimited_retries_are_reported_as_unlimited(self):
        app = copy.deepcopy(APP)
        app["spec"]["syncPolicy"]["retry"] = {"limit": -1}
        lines, _ = self.run_a(app=app)
        self.assertHas(lines, "retries unlimited")

    def test_malformed_retry_policy_fails(self):
        app = copy.deepcopy(APP)
        app["spec"]["syncPolicy"]["retry"] = {"limit": 3, "backoff": {"duration": "ten seconds"}}
        _, fails = self.run_a(app=app)
        self.assertHas(fails, "spec.syncPolicy.retry could not be evaluated")

    # ------------------------------------------------ periodic reconciliation fallback

    def test_disabled_periodic_reconciliation_makes_missed_watch_unbounded(self):
        cm = copy.deepcopy(CM)
        cm["data"]["timeout.reconciliation"] = "0"
        lines, _ = self.run_a(cm=cm)
        self.assertHas(lines, "D2 drift, watch event missed    : NOT bounded (periodic reconciliation disabled)")

    def test_long_reconciliation_pushes_missed_watch_past_objective(self):
        cm = copy.deepcopy(CM)
        cm["data"]["timeout.reconciliation"] = "10m"
        lines, _ = self.run_a(cm=cm)
        self.assertHas(lines, "restore sync starts <= 960s")
        self.assertHas(lines, "D2 exceeds 600s")

    # ------------------------------------------------ preconditions

    def test_self_heal_disabled_fails(self):
        app = copy.deepcopy(APP)
        app["spec"]["syncPolicy"]["automated"]["selfHeal"] = False
        _, fails = self.run_a(app=app)
        self.assertHas(fails, "self-heal is not enabled")

    def test_automated_sync_absent_fails(self):
        app = copy.deepcopy(APP)
        del app["spec"]["syncPolicy"]["automated"]
        _, fails = self.run_a(app=app)
        self.assertHas(fails, "automated sync is not enabled")

    def test_automated_enabled_false_fails(self):
        app = copy.deepcopy(APP)
        app["spec"]["syncPolicy"]["automated"]["enabled"] = False
        _, fails = self.run_a(app=app)
        self.assertHas(fails, "automated sync is disabled")

    def test_application_ignore_differences_fails(self):
        app = copy.deepcopy(APP)
        app["spec"]["ignoreDifferences"] = [{"group": "admissionregistration.k8s.io", "kind": "ValidatingAdmissionPolicy",
                                             "jsonPointers": ["/spec"]}]
        _, fails = self.run_a(app=app)
        self.assertHas(fails, "Application spec.ignoreDifferences is set")

    def test_deny_sync_window_fails(self):
        proj = copy.deepcopy(PROJ)
        proj["spec"]["syncWindows"] = [{"kind": "deny", "schedule": "0 * * * *", "duration": "1h",
                                        "applications": ["cluster-policies"]}]
        _, fails = self.run_a(proj=proj)
        self.assertHas(fails, "deny window")

    def test_allow_sync_window_fails(self):
        proj = copy.deepcopy(PROJ)
        proj["spec"]["syncWindows"] = [{"kind": "allow", "schedule": "0 2 * * *", "duration": "1h",
                                        "applications": ["*"]}]
        _, fails = self.run_a(proj=proj)
        self.assertHas(fails, "allow window")

    def test_window_with_no_selectors_matches_nothing(self):
        # Review X7: Argo CD's SyncWindows.Matches matches nothing when no
        # applications, clusters or namespaces are set.
        proj = copy.deepcopy(PROJ)
        proj["spec"]["syncWindows"] = [{"kind": "deny", "schedule": "* * * * *", "duration": "24h"}]
        _, fails = self.run_a(proj=proj)
        self.assertFalse(any("window" in f for f in fails), fails)

    def test_window_matching_by_namespace_glob(self):
        proj = copy.deepcopy(PROJ)
        proj["spec"]["syncWindows"] = [{"kind": "deny", "schedule": "* * * * *", "duration": "1h",
                                        "namespaces": ["argo*"]}]
        _, fails = self.run_a(proj=proj)
        self.assertHas(fails, "deny window")

    def test_window_and_operator_requires_every_selector(self):
        proj = copy.deepcopy(PROJ)
        proj["spec"]["syncWindows"] = [{"kind": "deny", "schedule": "* * * * *", "duration": "1h",
                                        "applications": ["cluster-policies"], "namespaces": ["nope"],
                                        "andOperator": True}]
        _, fails = self.run_a(proj=proj)
        self.assertFalse(any("window" in f for f in fails), fails)

    def test_window_of_unknown_kind_fails_closed(self):
        proj = copy.deepcopy(PROJ)
        proj["spec"]["syncWindows"] = [{"kind": "maybe", "schedule": "* * * * *", "duration": "1h",
                                        "applications": ["*"]}]
        _, fails = self.run_a(proj=proj)
        self.assertHas(fails, "unknown kind")

    def test_deny_window_for_another_application_does_not_fail(self):
        proj = copy.deepcopy(PROJ)
        proj["spec"]["syncWindows"] = [{"kind": "deny", "schedule": "0 * * * *", "duration": "1h",
                                        "applications": ["site"]}]
        _, fails = self.run_a(proj=proj)
        self.assertFalse(any("deny window" in f for f in fails), fails)

    # ------------------------------------------------ alert branch (P1)

    def test_valid_p1_evidence_satisfies_the_alert_branch(self):
        lines, fails = self.run_a(p1=self.p1())
        self.assertEqual([], fails)
        self.assertHas(lines, "alert branch: P1 evidence shows delivery within 600s")

    def test_p1_delivery_after_600s_fails(self):
        _, fails = self.run_a(p1=self.p1(alert_delivery_test={**self.p1()["alert_delivery_test"],
                                                              "delivered_within_seconds": 601}))
        self.assertHas(fails, "alert delivery not shown within 600s")
        self.assertHas(fails, REASON)

    def test_p1_generation_without_delivery_fails(self):
        d = dict(self.p1()["alert_delivery_test"])
        del d["delivered_within_seconds"]
        _, fails = self.run_a(p1=self.p1(alert_delivery_test=d))
        self.assertHas(fails, "delivery, not generation, must complete in time")

    def test_p1_low_severity_fails(self):
        _, fails = self.run_a(p1=self.p1(alert_delivery_test={**self.p1()["alert_delivery_test"], "severity": "warning"}))
        self.assertHas(fails, "is not high or critical")

    def test_p1_unmonitored_destination_fails(self):
        _, fails = self.run_a(p1=self.p1(alert_delivery_test={**self.p1()["alert_delivery_test"],
                                                              "destination_monitored": False}))
        self.assertHas(fails, "not shown to be monitored")

    def test_p1_missing_actionable_fields_fail(self):
        for missing in sorted(MODULE.P1_REQUIRED_ALERT_FIELDS):
            with self.subTest(field=missing):
                fields = sorted(MODULE.P1_REQUIRED_ALERT_FIELDS - {missing})
                _, fails = self.run_a(p1=self.p1(alert_fields_verified=fields))
                self.assertHas(fails, missing)

    def test_p1_missed_run_test_not_passed_fails(self):
        _, fails = self.run_a(p1=self.p1(missed_run_test={"record": "p1/missed-run.md", "passed": False}))
        self.assertHas(fails, "missed-run detection not shown")

    def test_p1_nan_or_infinite_delivery_time_fails(self):
        # Review X1: NaN compares false both ways and slipped through.
        for bad in (float("nan"), float("inf"), float("-inf")):
            with self.subTest(value=bad):
                _, fails = self.run_a(p1=self.p1(alert_delivery_test={**self.p1()["alert_delivery_test"],
                                                                      "delivered_within_seconds": bad}))
                self.assertHas(fails, "alert delivery not shown within 600s")

    def test_p1_string_or_bool_delivery_time_fails(self):
        for bad in ("240", True):
            with self.subTest(value=bad):
                _, fails = self.run_a(p1=self.p1(alert_delivery_test={**self.p1()["alert_delivery_test"],
                                                                      "delivered_within_seconds": bad}))
                self.assertHas(fails, "alert delivery not shown within 600s")

    # Tier 2 review 2026-09-26, finding 2: the manifest's claims must be in its records.
    def write(self, rel, text):
        (self.root / rel).write_text(text, encoding="utf-8")

    def test_p1_record_not_a_pass_fails(self):
        self.write("p1/delivery.md", GOOD_P1_RECORD.replace("result: PASS", "result: FAIL"))
        _, fails = self.run_a(p1=self.p1())
        self.assertHas(fails, "not a G14-B11 PASS record")

    def test_p1_record_of_another_check_fails(self):
        self.write("p1/delivery.md", GOOD_P1_RECORD.replace("check: G14-B11", "check: G14-B9"))
        _, fails = self.run_a(p1=self.p1())
        self.assertHas(fails, "not a G14-B11 PASS record")

    def test_p1_delivery_time_not_in_record_fails(self):
        _, fails = self.run_a(p1=self.p1(alert_delivery_test={**self.p1()["alert_delivery_test"],
                                                              "delivered_within_seconds": 24}))
        self.assertHas(fails, "is not stated in record")

    def test_p1_delivery_time_prefix_does_not_count(self):
        self.write("p1/delivery.md", GOOD_P1_RECORD.replace("240 s", "1240 s"))
        _, fails = self.run_a(p1=self.p1())
        self.assertHas(fails, "is not stated in record")

    def test_p1_field_not_named_in_record_fails(self):
        f = sorted(MODULE.P1_REQUIRED_ALERT_FIELDS)[0]
        self.write("p1/delivery.md", GOOD_P1_RECORD.replace(f, "x"))
        _, fails = self.run_a(p1=self.p1())
        self.assertHas(fails, f"alert field {f}")

    def test_p1_missed_run_record_without_alert_fails(self):
        self.write("p1/missed-run.md", GOOD_P1_RECORD.replace("O10DriftCheckMissed", "something"))
        _, fails = self.run_a(p1=self.p1())
        self.assertHas(fails, "does not show O10DriftCheckMissed")

    def test_p1_record_outside_the_repository_fails(self):
        # Review X2: absolute paths and '..' escaped the repository root.
        outside = Path(self.tmp.name).parent / "outside-record.md"
        outside.write_text("x", encoding="utf-8")
        try:
            for rec in (str(outside), "../outside-record.md", "p1/../../outside-record.md"):
                with self.subTest(record=rec):
                    _, fails = self.run_a(p1=self.p1(alert_delivery_test={**self.p1()["alert_delivery_test"],
                                                                          "record": rec}))
                    self.assertHas(fails, "alert delivery test record")
        finally:
            outside.unlink()

    def test_p1_record_that_is_a_directory_fails(self):
        _, fails = self.run_a(p1=self.p1(missed_run_test={"record": "p1", "passed": True}))
        self.assertHas(fails, "missed-run test record 'p1' not found")

    def test_p1_record_file_must_exist(self):
        (self.root / "p1/delivery.md").unlink()
        _, fails = self.run_a(p1=self.p1())
        self.assertHas(fails, "alert delivery test record 'p1/delivery.md' not found")

    # ------------------------------------------------ B10-B

    def test_zero_sync_timeout_needs_alert_but_not_b10b(self):
        lines, fails = self.run_a(p1=self.p1())
        self.assertHas(lines, "S (stalled operation): no sync timeout")
        self.assertFalse(any("B10-B" in f for f in fails), fails)

    def test_nonzero_sync_timeout_without_b10b_evidence_fails(self):
        _, fails = self.run_a(cp=params(**{"controller.sync.timeout.seconds": "300"}), p1=self.p1())
        self.assertHas(fails, "a nonzero global sync timeout is set without the evidence B10-B requires")

    def test_nonzero_sync_timeout_with_complete_b10b_evidence_passes(self):
        lines, fails = self.run_a(cp=params(**{"controller.sync.timeout.seconds": "300"}), p1=self.p1(), b10b=self.b10b())
        self.assertEqual([], fails)
        self.assertHas(lines, "terminated after 300s")

    def test_each_b10b_input_is_required(self):
        for key in MODULE.B10B_INPUTS:
            with self.subTest(missing=key):
                ev = self.b10b()
                del ev[key]
                _, fails = self.run_a(cp=params(**{"controller.sync.timeout.seconds": "300"}), p1=self.p1(), b10b=ev)
                self.assertHas(fails, f"B10-B input {key} missing")


    # ------------------------------------------------ live form (P1, G14-B11)

    def run_live(self, cp=None, app=None):
        return MODULE.check_b10a(copy.deepcopy(CM), cp, app or copy.deepcopy(APP), copy.deepcopy(PROJ),
                                 None, None, str(self.root), live=True)

    def test_live_form_passes_observed_state_without_repository_evidence(self):
        lines, fails = self.run_live()
        self.assertEqual([], fails)
        self.assertHas(lines, "P1 evidence is repository evidence; not evaluated in the live form")

    def test_live_form_still_fails_when_self_heal_is_off(self):
        app = copy.deepcopy(APP)
        app["spec"]["syncPolicy"]["automated"]["selfHeal"] = False
        _, fails = self.run_live(app=app)
        self.assertHas(fails, "self-heal is not enabled")

    def test_live_form_still_fails_on_application_ignore_differences(self):
        app = copy.deepcopy(APP)
        app["spec"]["ignoreDifferences"] = [{"group": "admissionregistration.k8s.io", "kind": "*"}]
        _, fails = self.run_live(app=app)
        self.assertHas(fails, "Application spec.ignoreDifferences is set")

    def test_live_form_fails_closed_on_nonzero_sync_timeout(self):
        # B10-B's evidence is repository evidence; the live form cannot see it,
        # so a nonzero timeout is refused rather than assumed evidenced.
        _, fails = self.run_live(cp=params(**{"controller.sync.timeout.seconds": "300"}))
        self.assertHas(fails, "controller.sync.timeout.seconds is 300, not 0")


class GoDurationTests(unittest.TestCase):
    def test_accepts_go_durations(self):
        # Review X8: Go also accepts a leading-dot fraction and both mu signs.
        for raw, secs in (("0", 0), ("120s", 120), ("3m", 180), ("1h30m", 5400), ("1.5m", 90), ("500ms", 0.5),
                          (".5s", 0.5), ("1.s", 1), ("5\u00b5s", 5e-6), ("5\u03bcs", 5e-6)):
            with self.subTest(raw=raw):
                self.assertAlmostEqual(secs, MODULE.parse_go_duration(raw))

    def test_rejects_what_go_rejects(self):
        for raw in ("120", "", " 3m", "3 m", "3M", "-1s", "1d", "3m ", "abc", "1h-1m", "1e3s", ".s", "s"):
            with self.subTest(raw=raw):
                self.assertIsNone(MODULE.parse_go_duration(raw))


if __name__ == "__main__":
    unittest.main()
