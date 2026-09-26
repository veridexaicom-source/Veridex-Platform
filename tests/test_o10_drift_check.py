"""Tests for the scheduled O10 drift check (P1, G14-B11).

The guard objects are built from the committed policy file, so these tests
also fail if the check's constants drift from what the cluster renders. Each
attack case changes one thing an intruder or a bad merge could change and
requires the check to fail and name it.
"""

from __future__ import annotations

import copy
import importlib.util
import json
import unittest
from datetime import datetime, timedelta, timezone
from pathlib import Path
from unittest import mock

import yaml

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("drift_check", ROOT / "tools/o10-drift-check/drift_check.py")
DC = importlib.util.module_from_spec(SPEC)
assert SPEC.loader
SPEC.loader.exec_module(DC)
CHECKER = DC.load_checker()

POLICY_FILE = ROOT / "kubernetes/cluster/policies/o10-network-policy-deferral.yaml"
COMMITTED = [d for d in yaml.safe_load_all(POLICY_FILE.read_text(encoding="utf-8")) if d]
CM = json.loads((ROOT / "tests/fixtures/argocd-cm-2026-09-22.json").read_text(encoding="utf-8"))
APP = json.loads((ROOT / "tests/fixtures/guard-application-2026-09-22.json").read_text(encoding="utf-8"))
PROJ = yaml.safe_load((ROOT / "gitops/projects/veridex.yaml").read_text(encoding="utf-8"))
NOW = datetime(2026, 9, 25, 12, 0, tzinfo=timezone.utc)
ADM = "/apis/admissionregistration.k8s.io/v1"


def live_state():
    """Path -> object, as the API server would serve a healthy cluster."""
    objs = {}
    resources = []
    for doc in COMMITTED:
        obj = copy.deepcopy(doc)
        obj["metadata"]["annotations"] = {"argocd.argoproj.io/tracking-id": "cluster-policies:x"}
        plural = "validatingadmissionpolicies" if doc["kind"] == DC.VAP else "validatingadmissionpolicybindings"
        if doc["kind"] == DC.VAP:
            obj["status"] = {"typeChecking": {}}
        objs[f"{ADM}/{plural}/{doc['metadata']['name']}"] = obj
        resources.append({"group": "admissionregistration.k8s.io", "kind": doc["kind"],
                          "name": doc["metadata"]["name"], "status": "Synced", "version": "v1"})
    app = copy.deepcopy(APP)
    app["status"]["sync"]["status"] = "Synced"
    app["status"]["reconciledAt"] = (NOW - timedelta(seconds=60)).isoformat().replace("+00:00", "Z")
    app["status"]["resources"] = resources
    objs["/api/v1/namespaces/argocd/configmaps/argocd-cm"] = copy.deepcopy(CM)
    objs["/apis/argoproj.io/v1alpha1/namespaces/argocd/applications/cluster-policies"] = app
    objs["/apis/argoproj.io/v1alpha1/namespaces/argocd/appprojects/veridex"] = copy.deepcopy(PROJ)
    objs["/api/v1/namespaces/kube-system"] = {"metadata": {"uid": "d7d8a462-test"}}
    for ns in DC.COVERED_NAMESPACES:
        objs[f"/apis/networking.k8s.io/v1/namespaces/{ns}/networkpolicies"] = {"items": []}
        objs[f"/apis/cilium.io/v2/namespaces/{ns}/ciliumnetworkpolicies"] = {"items": []}
    return objs


class FakeApi:
    def __init__(self, objs, error=None):
        self.objs, self.error = objs, error

    def get(self, path):
        if self.error and self.error in path:
            raise RuntimeError(f"GET {path}: HTTP 403")
        return copy.deepcopy(self.objs.get(path))


def guard(objs, kind, name):
    plural = "validatingadmissionpolicies" if kind == DC.VAP else "validatingadmissionpolicybindings"
    return objs[f"{ADM}/{plural}/{name}"]


def app(objs):
    return objs["/apis/argoproj.io/v1alpha1/namespaces/argocd/applications/cluster-policies"]


class ConstantsMatchCommittedGuard(unittest.TestCase):
    def test_guard_names(self):
        names = {d["metadata"]["name"] for d in COMMITTED}
        self.assertEqual(names, set(DC.GUARD_NAMES))
        for n in DC.GUARD_NAMES:
            self.assertEqual({"ValidatingAdmissionPolicy", "ValidatingAdmissionPolicyBinding"},
                             {d["kind"] for d in COMMITTED if d["metadata"]["name"] == n})

    def test_covered_namespaces(self):
        binding = next(d for d in COMMITTED if d["kind"] == DC.VAPB and d["metadata"]["name"] == DC.NAMESPACED_GUARD)
        values = binding["spec"]["matchResources"]["namespaceSelector"]["matchExpressions"][0]["values"]
        self.assertEqual(set(values), set(DC.COVERED_NAMESPACES))

    def test_committed_guard_is_what_the_check_requires(self):
        for d in COMMITTED:
            if d["kind"] == DC.VAP:
                self.assertEqual("Fail", d["spec"]["failurePolicy"])
            else:
                self.assertEqual(["Deny"], d["spec"]["validationActions"])
                self.assertEqual(d["metadata"]["name"], d["spec"]["policyName"])


class Evaluate(unittest.TestCase):
    def run_check(self, objs, error=None):
        fails, drifted, _ = DC.evaluate(FakeApi(objs, error), CHECKER, NOW)
        return fails, drifted

    def assertFailsWith(self, objs, needle, error=None):
        fails, drifted = self.run_check(objs, error)
        self.assertTrue(any(needle in f for f in fails), f"{needle!r} not in {fails}")
        return drifted

    def test_healthy_cluster_passes(self):
        self.assertEqual(([], set()), self.run_check(live_state()))

    def test_absent_cmd_params_configmap_passes(self):
        # Live 2026-09-25: the ConfigMap exists with no data; absent means defaults.
        objs = live_state()
        objs.pop("/api/v1/namespaces/argocd/configmaps/argocd-cmd-params-cm", None)
        self.assertEqual([], self.run_check(objs)[0])

    # ---------------------------------------------------------- attacks

    def test_deleted_policy(self):
        for kind in (DC.VAP, DC.VAPB):
            with self.subTest(kind=kind):
                objs = live_state()
                plural = "validatingadmissionpolicies" if kind == DC.VAP else "validatingadmissionpolicybindings"
                del objs[f"{ADM}/{plural}/{DC.NAMESPACED_GUARD}"]
                drifted = self.assertFailsWith(objs, f"{kind} {DC.NAMESPACED_GUARD}: missing")
                self.assertIn(f"{kind}/{DC.NAMESPACED_GUARD}", drifted)

    def test_failure_policy_ignore(self):
        objs = live_state()
        guard(objs, DC.VAP, DC.NAMESPACED_GUARD)["spec"]["failurePolicy"] = "Ignore"
        self.assertFailsWith(objs, "failurePolicy is 'Ignore'")

    def test_validations_emptied(self):
        objs = live_state()
        guard(objs, DC.VAP, DC.NAMESPACED_GUARD)["spec"]["validations"] = []
        self.assertFailsWith(objs, "has no validations")

    def test_binding_switched_to_warn_or_audit(self):
        for actions in (["Warn"], ["Audit"], ["Deny", "Warn"], []):
            with self.subTest(actions=actions):
                objs = live_state()
                guard(objs, DC.VAPB, DC.NAMESPACED_GUARD)["spec"]["validationActions"] = actions
                self.assertFailsWith(objs, "validationActions is")

    def test_binding_points_at_another_policy(self):
        objs = live_state()
        guard(objs, DC.VAPB, DC.NAMESPACED_GUARD)["spec"]["policyName"] = "veridex-o10-host-only-clusterwide-policy"
        self.assertFailsWith(objs, "binds policy")

    def test_namespace_dropped_from_selector(self):
        objs = live_state()
        expr = guard(objs, DC.VAPB, DC.NAMESPACED_GUARD)["spec"]["matchResources"]["namespaceSelector"]["matchExpressions"][0]
        expr["values"] = [v for v in expr["values"] if v != "veridex-database"]
        self.assertFailsWith(objs, "no longer selects namespaces ['veridex-database']")

    def test_selector_operator_flipped_to_not_in(self):
        objs = live_state()
        guard(objs, DC.VAPB, DC.NAMESPACED_GUARD)["spec"]["matchResources"]["namespaceSelector"]["matchExpressions"][0]["operator"] = "NotIn"
        self.assertFailsWith(objs, "no longer selects namespaces")

    def test_type_checking_warning(self):
        objs = live_state()
        guard(objs, DC.VAP, DC.NAMESPACED_GUARD)["status"]["typeChecking"] = {
            "expressionWarnings": [{"fieldRef": "spec.validations[0].expression", "warning": "x"}]}
        self.assertFailsWith(objs, "type-checking warnings")

    def test_suppression_annotation(self):
        objs = live_state()
        guard(objs, DC.VAP, DC.NAMESPACED_GUARD)["metadata"]["annotations"][
            "argocd.argoproj.io/compare-options"] = "IgnoreExtraneous"
        drifted = self.assertFailsWith(objs, "argocd.argoproj.io/compare-options is not allowed")
        self.assertIn(f"{DC.VAP}/{DC.NAMESPACED_GUARD}", drifted)

    def test_argo_reports_guard_object_out_of_sync(self):
        # Any field edit Argo CD sees against Git (B10 proves it cannot be told
        # to ignore the guard kinds).
        objs = live_state()
        for r in app(objs)["status"]["resources"]:
            if r["kind"] == DC.VAP and r["name"] == DC.NAMESPACED_GUARD:
                r["status"] = "OutOfSync"
        self.assertFailsWith(objs, "Argo CD reports 'OutOfSync'")

    def test_guard_object_missing_from_argo_resources(self):
        objs = live_state()
        app(objs)["status"]["resources"] = app(objs)["status"]["resources"][1:]
        self.assertFailsWith(objs, "Argo CD reports None")

    def test_application_out_of_sync(self):
        objs = live_state()
        app(objs)["status"]["sync"]["status"] = "OutOfSync"
        self.assertFailsWith(objs, "sync status is 'OutOfSync'")

    def test_stale_reconcile(self):
        objs = live_state()
        app(objs)["status"]["reconciledAt"] = (NOW - timedelta(seconds=601)).isoformat()
        self.assertFailsWith(objs, "Argo CD is not comparing the guard with Git")

    def test_missing_reconcile_time(self):
        objs = live_state()
        del app(objs)["status"]["reconciledAt"]
        self.assertFailsWith(objs, "has no reconciledAt")

    def test_application_deleted(self):
        objs = live_state()
        del objs["/apis/argoproj.io/v1alpha1/namespaces/argocd/applications/cluster-policies"]
        self.assertFailsWith(objs, "Application argocd/cluster-policies is missing")

    def test_self_heal_disabled(self):
        objs = live_state()
        app(objs)["spec"]["syncPolicy"]["automated"]["selfHeal"] = False
        self.assertFailsWith(objs, "self-heal is not enabled")

    def test_argocd_cm_ignores_guard_kinds(self):
        objs = live_state()
        objs["/api/v1/namespaces/argocd/configmaps/argocd-cm"]["data"][
            "resource.customizations.ignoreDifferences.admissionregistration.k8s.io_ValidatingAdmissionPolicy"] = \
            "jsonPointers:\n- /spec\n"
        self.assertFailsWith(objs, "ignoreDifferences")

    def test_argocd_cm_deleted(self):
        objs = live_state()
        del objs["/api/v1/namespaces/argocd/configmaps/argocd-cm"]
        self.assertFailsWith(objs, "argocd-cm is missing")

    def test_network_policy_slipped_in(self):
        for kind, path in (("NetworkPolicy", "/apis/networking.k8s.io/v1/namespaces/veridex-database/networkpolicies"),
                           ("CiliumNetworkPolicy", "/apis/cilium.io/v2/namespaces/veridex-database/ciliumnetworkpolicies")):
            with self.subTest(kind=kind):
                objs = live_state()
                objs[path] = {"items": [{"metadata": {"name": "allow-all"}}]}
                self.assertFailsWith(objs, f"1 {kind}(s) exist in veridex-database")

    def test_policy_api_not_served_is_not_a_pass(self):
        objs = live_state()
        del objs["/apis/cilium.io/v2/namespaces/cnpg-system/ciliumnetworkpolicies"]
        self.assertFailsWith(objs, "CiliumNetworkPolicy API not served for namespace cnpg-system")

    def test_read_denied_is_a_fail_not_a_pass(self):
        # e.g. its RBAC was narrowed: the guard state is unknown, so it pages.
        self.assertFailsWith(live_state(), "check could not complete", error="argocd-cm")



LIVE_GUARD = json.loads((ROOT / "tests/fixtures/o10-guard-live-2026-09-26.json").read_text(encoding="utf-8"))["items"]


class GuardContentMatchesGit(unittest.TestCase):
    """Tier 2 review 2026-09-26, finding 1: the live form must compare every
    field the committed file sets, not trust Argo CD's Synced status. In each
    attack Argo CD still reports every guard object Synced."""

    def run_check(self, objs):
        return DC.evaluate(FakeApi(objs), CHECKER, NOW)[0]

    def with_live_objects(self):
        objs = live_state()
        for o in LIVE_GUARD:
            guard(objs, o["kind"], o["metadata"]["name"]).clear()
            guard(objs, o["kind"], o["metadata"]["name"]).update(copy.deepcopy(o))
        return objs

    def assertDrift(self, mutate, kind=DC.VAP, name=DC.NAMESPACED_GUARD, needle="differs from Git"):
        objs = self.with_live_objects()
        mutate(guard(objs, kind, name)["spec"])
        fails = self.run_check(objs)
        self.assertTrue(any(needle in f and name in f for f in fails), fails)

    def test_real_live_objects_with_server_defaults_pass(self):
        self.assertEqual([], self.run_check(self.with_live_objects()))

    def test_deny_expression_neutered(self):
        self.assertDrift(lambda s: s["validations"][0].update(expression="true"))

    def test_cilium_resources_dropped(self):
        def m(s):
            for r in s["matchConstraints"]["resourceRules"]:
                r["resources"] = [x for x in r["resources"] if "cilium" not in x]
        self.assertDrift(m)

    def test_update_operation_dropped(self):
        def m(s):
            for r in s["matchConstraints"]["resourceRules"]:
                r["operations"] = ["CREATE"]
        self.assertDrift(m)

    def test_resource_rule_removed(self):
        self.assertDrift(lambda s: s["matchConstraints"]["resourceRules"].pop())

    def test_validation_message_changed(self):
        self.assertDrift(lambda s: s["validations"][0].update(message="allowed"))

    def test_match_conditions_added(self):
        self.assertDrift(lambda s: s.update(matchConditions=[{"name": "never", "expression": "false"}]))

    def test_server_default_field_with_other_value(self):
        self.assertDrift(lambda s: s["matchConstraints"].update(matchPolicy="Exact"))

    def test_scope_narrowed(self):
        self.assertDrift(lambda s: s["matchConstraints"]["resourceRules"][0].update(scope="Cluster"))

    def test_object_selector_added(self):
        self.assertDrift(lambda s: s["matchConstraints"].update(objectSelector={"matchLabels": {"x": "y"}}))

    def test_binding_namespace_selector_narrowed_by_match_labels(self):
        self.assertDrift(lambda s: s["matchResources"]["namespaceSelector"].update(matchLabels={"nope": "1"}),
                         kind=DC.VAPB)

    def test_binding_namespace_removed_from_values(self):
        self.assertDrift(lambda s: s["matchResources"]["namespaceSelector"]["matchExpressions"][0]["values"].pop(),
                         kind=DC.VAPB)

    def test_binding_extra_validation_action(self):
        self.assertDrift(lambda s: s.update(validationActions=["Deny", "Audit"]), kind=DC.VAPB)

    def test_every_guard_object_is_compared(self):
        for o in LIVE_GUARD:
            objs = self.with_live_objects()
            guard(objs, o["kind"], o["metadata"]["name"])["spec"]["x-injected"] = True
            fails = self.run_check(objs)
            self.assertTrue(any(o["metadata"]["name"] in f and "differs from Git" in f for f in fails),
                            (o["kind"], o["metadata"]["name"], fails))

    def test_missing_committed_file_fails_closed(self):
        with mock.patch.dict("os.environ", {"O10_GUARD_FILE": str(ROOT / "no-such-file.yaml")}):
            fails = DC.evaluate(FakeApi(live_state()), CHECKER, NOW)[0]
        self.assertTrue(any("could not complete" in f for f in fails), fails)

    def test_committed_file_missing_an_object_fails_closed(self):
        committed = DC.load_committed_guard()
        committed.pop(next(iter(committed)))
        fails = DC.evaluate(FakeApi(live_state()), CHECKER, NOW, committed)[0]
        self.assertTrue(any("not the six guard objects" in f for f in fails), fails)

class Alerting(unittest.TestCase):
    def test_firing_alert_carries_every_p1_field(self):
        a = DC.build_alert(["B9: x"], {"ValidatingAdmissionPolicy/y"}, "uid", "at most 300s", "sync", NOW, True)
        self.assertLessEqual(CHECKER.P1_REQUIRED_ALERT_FIELDS, set(a["annotations"]))
        self.assertEqual("P0", a["labels"]["severity"])
        self.assertEqual("O10GuardDrift", a["labels"]["alertname"])
        ends = datetime.fromisoformat(a["endsAt"].replace("Z", "+00:00"))
        self.assertEqual(DC.ALERT_HOLD_SECONDS, (ends - NOW).total_seconds())

    def test_resolve_has_same_labels_and_ends_now(self):
        firing = DC.build_alert(["x"], set(), "", "", "", NOW, True)
        resolve = DC.build_alert([], set(), "", "", "", NOW, False)
        self.assertEqual(firing["labels"], resolve["labels"])
        self.assertEqual(NOW, datetime.fromisoformat(resolve["endsAt"].replace("Z", "+00:00")))

    def test_long_difference_is_truncated(self):
        a = DC.build_alert(["x" * 10000], set(), "", "", "", NOW, True)
        self.assertLess(len(a["annotations"]["detected_difference"]), DC.ANNOTATION_LIMIT + 50)


class ExitCodes(unittest.TestCase):
    def run_main(self, objs, post_error=None):
        posted = []

        def post(alert):
            if post_error:
                raise post_error
            posted.append(alert)

        with mock.patch.object(DC, "Api", lambda: FakeApi(objs)), \
                mock.patch.object(DC, "post_alert", post), \
                mock.patch("builtins.print"):
            code = DC.main([])
        return code, posted

    def test_pass_resolves_and_exits_zero(self):
        # main() uses the real clock; give the fixture a fresh reconcile.
        objs = live_state()
        app(objs)["status"]["reconciledAt"] = datetime.now(timezone.utc).isoformat()
        code, posted = self.run_main(objs)
        self.assertEqual(0, code)
        self.assertEqual(1, len(posted))
        self.assertNotIn("annotations", posted[0])

    def test_drift_posts_and_exits_one(self):
        objs = live_state()
        guard(objs, DC.VAP, DC.NAMESPACED_GUARD)["spec"]["failurePolicy"] = "Ignore"
        code, posted = self.run_main(objs)
        self.assertEqual(1, code)
        self.assertIn("failurePolicy", posted[0]["annotations"]["detected_difference"])
        self.assertEqual("kube-system UID d7d8a462-test (https://kubernetes.default.svc)",
                         posted[0]["annotations"]["cluster_identity"])

    def test_undeliverable_drift_exits_two(self):
        objs = live_state()
        guard(objs, DC.VAP, DC.NAMESPACED_GUARD)["spec"]["failurePolicy"] = "Ignore"
        self.assertEqual(2, self.run_main(objs, RuntimeError("connection refused"))[0])

    def test_undeliverable_resolve_is_still_a_pass(self):
        objs = live_state()
        app(objs)["status"]["reconciledAt"] = datetime.now(timezone.utc).isoformat()
        self.assertEqual(0, self.run_main(objs, RuntimeError("connection refused"))[0])


if __name__ == "__main__":
    unittest.main()
