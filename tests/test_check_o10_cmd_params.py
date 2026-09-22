"""Tests for B10 rule 5: argocd-cmd-params-cm self-heal timing and processor counts.

Semantics under test are those of Argo CD v3.5.3 (see the block comment in
scripts/check-o10-argocd-config.py). The live argocd-cmd-params-cm has NOT
been read yet; nothing here claims it passes live.
"""

from __future__ import annotations

import importlib.util
import re
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("b10", ROOT / "scripts" / "check-o10-argocd-config.py")
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC.loader
SPEC.loader.exec_module(MODULE)

T = "controller.self.heal.timeout.seconds"
B = "controller.self.heal.backoff.timeout.seconds"
F = "controller.self.heal.backoff.factor"
C = "controller.self.heal.backoff.cap.seconds"
SP = "controller.status.processors"
OP = "controller.operation.processors"
ST = "controller.sync.timeout.seconds"
# The default sync timeout (0) is unbounded and FAILs; tests of other rules
# supply a bounded one so they test only what they name.
OK_SYNC = {"controller.sync.timeout.seconds": "180"}


def cm(**data):
    return {"apiVersion": "v1", "kind": "ConfigMap",
            "metadata": {"name": "argocd-cmd-params-cm", "namespace": "argocd"}, "data": data}


def ok(**data):
    """A ConfigMap with a bounded sync timeout plus the given settings."""
    return cm(**{**OK_SYNC, **data})


class CmdParamsTests(unittest.TestCase):
    def fails(self, c):
        return MODULE.check_cmd_params(c)[0]

    def assertFails(self, c, needle):
        f = self.fails(c)
        self.assertTrue(any(needle in x for x in f), f"{needle!r} not in {f}")

    def assertPasses(self, c):
        self.assertEqual([], self.fails(c))

    # ------------------------------------------------ the pin these semantics rest on

    def test_semantics_pinned_to_the_deployed_argocd_version(self):
        text = (ROOT / "ansible/roles/argocd-bootstrap/defaults/main.yml").read_text(encoding="utf-8")
        pinned = re.search(r'^argocd_version:\s*"?([^"\s]+)"?', text, re.M).group(1)
        self.assertEqual(MODULE.ARGOCD_VERSION, pinned,
                         "Argo CD version changed: re-derive the cmd-params semantics from its source first")

    # ------------------------------------------------ missing ConfigMap / keys -> defaults

    def test_missing_configmap_uses_defaults(self):
        # Defaults apply. The self-heal defaults are within bounds (2s x3,
        # capped at 300s), but the default sync timeout is 0 = no timeout,
        # which is unbounded, so upstream defaults FAIL B10 (review W1).
        fails, _, notes = MODULE.check_cmd_params(None)
        self.assertTrue(any("absent" in n for n in notes))
        self.assertEqual(1, len(fails), fails)
        self.assertIn("controller.sync.timeout.seconds: 0 (the default)", fails[0])
        self.assertEqual(300, MODULE.worst_case_wait(0, 2, 3, 300))

    def test_missing_keys_use_defaults(self):
        fails, allowed, notes = MODULE.check_cmd_params(ok(**{"server.insecure": "true"}))
        self.assertEqual([], fails)
        self.assertTrue(any("480s" in a for a in allowed), allowed)  # 300s self-heal + 180s sync timeout
        for key in (T, B, F, C, SP, OP):
            self.assertTrue(any(key in n and "default" in n for n in notes), key)

    def test_unrelated_keys_are_not_failed(self):
        self.assertPasses(ok(**{"server.insecure": "true", "reposerver.parallelism.limit": "0"}))

    # ------------------------------------------------ normal / default values

    def test_explicit_defaults_pass(self):
        self.assertPasses(ok(**{T: "0", B: "2", F: "3", C: "300", SP: "20", OP: "10"}))

    def test_fixed_timeout_mode_within_objective_passes(self):
        self.assertPasses(ok(**{B: "0", T: "120"}))

    def test_cap_at_objective_passes_only_without_sync_timeout_headroom_used(self):
        # 600s self-heal + any sync timeout exceeds the combined objective.
        self.assertFails(ok(**{C: "600"}), "combined worst-case recovery 780s")
        self.assertPasses(cm(**{C: "300", ST: "300"}))

    # ------------------------------------------------ extremely large values

    def test_huge_fixed_timeout_fails(self):
        self.assertFails(cm(**{B: "0", T: "86400"}), "exceeds the 600s objective")

    def test_huge_initial_backoff_fails(self):
        # The first delay is never capped, so a large initial backoff is a large wait.
        self.assertFails(cm(**{B: "3600", C: "300"}), "exceeds the 600s objective")

    def test_huge_cap_fails(self):
        self.assertFails(cm(**{C: "86400"}), "exceeds the 600s objective")

    def test_huge_factor_fails(self):
        self.assertFails(cm(**{F: "1000"}), "exceeds 10")

    def test_max_int32_everywhere_fails(self):
        big = "2147483647"
        self.assertFails(cm(**{T: big, B: big, F: big, C: big}), "exceeds")

    # ------------------------------------------------ zero, per the exact setting

    def test_zero_self_heal_timeout_means_no_wait_and_passes(self):
        self.assertPasses(ok(**{B: "0", T: "0"}))

    def test_zero_backoff_timeout_switches_to_fixed_timeout(self):
        # Backoff off: the fixed timeout is what bounds the wait, and the cap
        # (even 0, "no cap") no longer matters.
        self.assertEqual(30, MODULE.worst_case_wait(30, 0, 3, 0))
        self.assertPasses(ok(**{B: "0", T: "30", C: "0"}))
        self.assertFails(cm(**{B: "0", T: "601"}), "exceeds the 600s objective")

    def test_zero_cap_with_growing_factor_is_unbounded_and_fails(self):
        self.assertFails(cm(**{C: "0"}), "no cap")

    def test_zero_cap_with_constant_factor_passes(self):
        # factor 0 or 1: the delay never grows, so no cap is needed.
        self.assertPasses(ok(**{C: "0", F: "1"}))
        self.assertPasses(ok(**{C: "0", F: "0"}))

    def test_zero_factor_keeps_the_initial_delay(self):
        self.assertEqual(2, MODULE.worst_case_wait(0, 2, 0, 300))

    def test_zero_status_processors_fails(self):
        self.assertFails(cm(**{SP: "0"}), "no status reconciliation")

    def test_zero_operation_processors_fails(self):
        self.assertFails(cm(**{OP: "0"}), "no sync or self-heal")

    # ------------------------------------------------ malformed / wrong type

    def test_malformed_values_fail(self):
        # Rejected by Go's strconv.ParseInt(s, 10, 0) too; Argo CD falls back to the default.
        for bad in ("", " 5", "5s", "1e3", "0x10", "3.0", "twenty"):
            with self.subTest(value=bad):
                self.assertFails(ok(**{B: bad}), "not a plain non-negative integer")

    def test_negative_and_out_of_range_values_fail(self):
        # Parsed by Go, then refused by Argo CD's range check (min 0, max MaxInt32).
        for bad in ("-1", "99999999999"):
            with self.subTest(value=bad):
                self.assertFails(ok(**{B: bad}), "not a plain non-negative integer")

    def test_stricter_than_upstream_values_fail(self):
        # Accepted by Go's ParseInt ("+5" -> 5, "007" -> 7) but deliberately
        # refused here: only a plain digit string is accepted as evidence.
        self.assertFails(ok(**{B: "+5"}), "not a plain non-negative integer")

    def test_wrong_type_value_fails(self):
        self.assertFails(cm(**{C: 300}), "value is not a string")

    def test_wrong_configmap_fails(self):
        c = cm()
        c["metadata"]["name"] = "argocd-cm"
        self.assertFails(c, "not the argocd-cmd-params-cm ConfigMap")

    def test_deprecated_cooldown_is_noted_not_failed(self):
        fails, _, notes = MODULE.check_cmd_params(ok(**{"controller.self.heal.backoff.cooldown.seconds": "99999"}))
        self.assertEqual([], fails)
        self.assertTrue(any("has no effect" in n for n in notes))

    # ------------------------------------------------ W2: fixed timeout inert with backoff on

    def test_fixed_timeout_is_inert_while_backoff_is_on(self):
        # The reviewer's reproduction: {T: 700, B: 2} used to FAIL on T.
        fails, _, notes = MODULE.check_cmd_params(ok(**{T: "700", B: "2"}))
        self.assertEqual([], fails)
        self.assertTrue(any("inert while backoff is on" in n for n in notes))

    def test_fixed_timeout_is_bounded_when_backoff_is_off(self):
        self.assertFails(ok(**{T: "700", B: "0"}), "700s exceeds the 600s objective")

    # ------------------------------------------------ W1: sync timeout

    def test_zero_sync_timeout_is_unbounded_and_fails(self):
        self.assertFails(cm(**{ST: "0"}), "no operation timeout")

    def test_sync_timeout_counts_toward_the_combined_bound(self):
        self.assertPasses(cm(**{ST: "300"}))                       # 300 + 300 = 600
        self.assertFails(cm(**{ST: "301"}), "combined worst-case recovery 601s")
        self.assertPasses(cm(**{ST: "600", B: "0", T: "0"}))       # fixed 0s + 600s

    def test_malformed_sync_timeout_fails(self):
        self.assertFails(cm(**{ST: "10m"}), "not a plain non-negative integer")

    # ------------------------------------------------ backoff arithmetic

    def test_worst_case_matches_wait_backoff_sequence(self):
        # wait.Backoff with Duration 2s, Factor 3: 2, 6, 18, 54, 162, 486, ...
        # The cap replaces the next value once it would exceed the cap.
        self.assertEqual(300, MODULE.worst_case_wait(0, 2, 3, 300))    # ..., 162, 300
        self.assertEqual(200, MODULE.worst_case_wait(0, 2, 3, 200))    # ..., 162, 200
        self.assertEqual(486, MODULE.worst_case_wait(0, 2, 3, 486))    # exactly reaches 486
        self.assertEqual(162, MODULE.worst_case_wait(0, 2, 3, 300, attempts=5))  # only 5 attempts

    def test_first_delay_is_not_capped(self):
        self.assertEqual(500, MODULE.worst_case_wait(0, 500, 3, 300))

    def test_no_cap_growth_is_unbounded(self):
        self.assertIsNone(MODULE.worst_case_wait(0, 2, 3, 0))

    def test_overflow_is_detected_not_wrapped(self):
        # Go's Duration is int64 nanoseconds; beyond that the result is not a
        # delay anyone can rely on. The emulation must say "unbounded".
        self.assertIsNone(MODULE.worst_case_wait(0, 2147483647, 2147483647, 2147483647))

    def test_bounds_keep_arithmetic_far_from_overflow(self):
        # Largest values the bounds allow: initial 600s, factor 10, cap 600s.
        w = MODULE.worst_case_wait(0, 600, 10, 600)
        self.assertEqual(600, w)

    def test_combined_bound_cannot_be_bypassed(self):
        # Every in-bound combination yields a worst case within the objective.
        for b in (0, 1, 2, 300, 600):
            for f in (0, 1, 2, 3, 10):
                for c in (0, 1, 300, 600):
                    for t in (0, 600):
                        with self.subTest(t=t, b=b, f=f, c=c):
                            for s in (1, 180, 600):
                                fails = self.fails(cm(**{T: str(t), B: str(b), F: str(f), C: str(c), ST: str(s)}))
                                w = MODULE.worst_case_wait(t, b, f, c)
                                if not fails:
                                    self.assertIsNotNone(w)
                                    self.assertLessEqual(w + s, MODULE.MAX_SELF_HEAL_WAIT_SECONDS)


class CommandLineTests(unittest.TestCase):
    def run_cli(self, *extra):
        import subprocess
        return subprocess.run([sys.executable, str(ROOT / "scripts/check-o10-argocd-config.py"),
                               "--argocd-cm", str(ROOT / "tests/fixtures/argocd-cm-2026-09-22.json"), *extra],
                              capture_output=True, text=True)

    def test_b10_fails_until_cmd_params_is_supplied(self):
        # The live argocd-cmd-params-cm has not been read: B10 must not pass.
        r = self.run_cli()
        self.assertEqual(1, r.returncode)
        self.assertIn("argocd-cmd-params-cm not supplied", r.stdout)
        self.assertIn("G14-B10: FAIL", r.stdout)

    def test_b10_fails_on_upstream_defaults_because_sync_timeout_is_unbounded(self):
        # With no argocd-cmd-params-cm every default applies, including the
        # unbounded sync timeout, so B10 FAILs on an untouched Argo CD.
        r = self.run_cli("--argocd-cmd-params-cm", "absent")
        self.assertEqual(1, r.returncode, r.stdout)
        self.assertIn("controller.sync.timeout.seconds: 0 (the default)", r.stdout)

    def test_b10_passes_on_observed_argocd_cm_with_bounded_cmd_params(self):
        import json as _json
        import tempfile
        with tempfile.TemporaryDirectory() as d:
            p = Path(d) / "params.json"
            p.write_text(_json.dumps(cm(**{ST: "180"})), encoding="utf-8")
            r = self.run_cli("--argocd-cmd-params-cm", str(p))
        self.assertEqual(0, r.returncode, r.stdout)
        self.assertIn("G14-B10: PASS", r.stdout)


class WebhookInventoryTests(unittest.TestCase):
    def test_both_webhook_kinds_classified_exactly_once(self):
        import yaml
        inv = yaml.safe_load((ROOT / "docs/security/network-policy-api-inventory.yaml").read_text(encoding="utf-8"))
        for kind in ("MutatingWebhookConfiguration", "ValidatingWebhookConfiguration"):
            with self.subTest(kind=kind):
                hits = [a for a in inv["apis"] if a["kind"] == kind]
                self.assertEqual(1, len(hits))
                self.assertEqual("admissionregistration.k8s.io", hits[0]["group"])
                self.assertEqual("admission-control", hits[0]["class"])
                self.assertIn("material residual risk", hits[0]["reason"])


if __name__ == "__main__":
    unittest.main()
