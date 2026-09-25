"""Adversarial self-test for scripts/check-o10-argocd-config.py (acceptance check G14-B10).

The baseline fixture is the live argocd-cm `data`, read with the read-only
identity on 2026-09-22 (tests/fixtures/argocd-cm-2026-09-22.json). Each test
adds one way Argo CD's global configuration could hide a change to the O10
guard and asserts the check fails.
"""

from __future__ import annotations

import copy
import importlib.util
import json
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("b10", ROOT / "scripts" / "check-o10-argocd-config.py")
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC.loader
SPEC.loader.exec_module(MODULE)

BASE = json.loads((ROOT / "tests/fixtures/argocd-cm-2026-09-22.json").read_text(encoding="utf-8"))
IRU = "resource.customizations.ignoreResourceUpdates."
VAP = "admissionregistration.k8s.io_ValidatingAdmissionPolicy"


class B10Tests(unittest.TestCase):
    def cm(self, **data):
        c = copy.deepcopy(BASE)
        c["data"].update(data)
        return c

    def fails(self, cm):
        return MODULE.check_argocd_cm(cm)[0]

    def assertFails(self, cm, needle):
        f = self.fails(cm)
        self.assertTrue(any(needle in x for x in f), f"{needle!r} not in {f}")

    # ---------------------------------------------------------- baseline

    def test_observed_live_config_passes(self):
        fails, allowed, _ = MODULE.check_argocd_cm(copy.deepcopy(BASE))
        self.assertEqual([], fails)
        # The observed .all /status rule is recorded as ALLOWED, not ignored.
        self.assertTrue(any(IRU + "all" in a and "/status" in a for a in allowed), allowed)

    # ------------------------------------------ ignoreResourceUpdates (.all)

    def test_all_rule_ignoring_spec_fails(self):
        self.assertFails(self.cm(**{IRU + "all": "jsonPointers:\n- /status\n- /spec\n"}), "jsonPointer '/spec'")

    def test_all_rule_ignoring_whole_object_fails(self):
        self.assertFails(self.cm(**{IRU + "all": "jsonPointers:\n- /\n"}), "jsonPointer '/'")

    def test_all_rule_ignoring_metadata_fails(self):
        self.assertFails(self.cm(**{IRU + "all": "jsonPointers:\n- /metadata\n"}), "jsonPointer '/metadata'")

    def test_all_rule_ignoring_annotations_fails(self):
        self.assertFails(self.cm(**{IRU + "all": "jsonPointers:\n- /metadata/annotations\n"}), "/metadata/annotations")

    def test_all_rule_with_computed_jq_fails(self):
        rule = "jqPathExpressions:\n- '.spec | select(.x)'\n"
        self.assertFails(self.cm(**{IRU + "all": rule}), "not a plain path to a runtime field")

    def test_all_rule_with_recursive_jq_fails(self):
        self.assertFails(self.cm(**{IRU + "all": "jqPathExpressions:\n- '..'\n"}), "not a plain path")

    def test_all_rule_with_quoted_annotation_jq_fails(self):
        rule = "jqPathExpressions:\n- '.metadata.annotations.\"argocd.argoproj.io/sync-options\"'\n"
        self.assertFails(self.cm(**{IRU + "all": rule}), "not a plain path")

    def test_all_rule_with_unknown_field_fails(self):
        rule = "jsonPointers:\n- /status\nmanagedFieldsManagers:\n- kube-controller-manager\n"
        self.assertFails(self.cm(**{IRU + "all": rule}), "are not modelled")

    def test_all_rule_unparsable_fails(self):
        self.assertFails(self.cm(**{IRU + "all": "jsonPointers: [/status\n"}), "unparsable YAML")

    def test_status_subpath_and_resource_version_allowed(self):
        rule = "jsonPointers:\n- /status/conditions\n- /metadata/resourceVersion\njqPathExpressions:\n- .status.typeChecking\n"
        self.assertEqual([], self.fails(self.cm(**{IRU + "all": rule})))

    # ----------------------------------- ignoreResourceUpdates (kind-specific)

    def test_kind_specific_rule_ignoring_spec_fails(self):
        self.assertFails(self.cm(**{IRU + VAP: "jsonPointers:\n- /spec/validations\n"}), "/spec/validations")

    def test_binding_rule_ignoring_spec_fails(self):
        self.assertFails(self.cm(**{IRU + VAP + "Binding": "jsonPointers:\n- /spec\n"}), "jsonPointer '/spec'")

    def test_wildcard_group_rule_fails(self):
        self.assertFails(self.cm(**{IRU + "*_ValidatingAdmissionPolicy": "jsonPointers:\n- /spec\n"}), "/spec")

    def test_kind_specific_status_rule_allowed(self):
        self.assertEqual([], self.fails(self.cm(**{IRU + VAP: "jsonPointers:\n- /status\n"})))

    def test_unrelated_kind_rule_ignoring_spec_is_not_a_guard_failure(self):
        self.assertEqual([], self.fails(self.cm(**{IRU + "apps_Deployment": "jsonPointers:\n- /spec\n"})))

    # --- focused review V1-V5 -----------------------------------------------

    def test_v1_reconciliation_keys_are_now_modelled_not_silently_passed(self):
        # O11: timeout.reconciliation feeds the B10-A missed-watch fallback
        # (tests/test_check_o10_b10a.py). A malformed value still FAILs.
        self.assertFails(self.cm(**{"timeout.reconciliation": "24 hours"}), "is not a Go duration")
        self.assertFails(self.cm(**{"timeout.hard.reconciliation": "180"}), "is not a Go duration")
        self.assertEqual([], self.fails(self.cm(**{"timeout.reconciliation": "180s",
                                                   "timeout.reconciliation.jitter": "30s"})))

    def test_v1_instance_label_key_fails(self):
        # Changes resource tracking: Argo CD could stop recognising the guard as its own.
        self.assertFails(self.cm(**{"application.instanceLabelKey": "other"}), "application.instanceLabelKey")

    def test_v1_any_unknown_key_fails(self):
        self.assertFails(self.cm(**{"some.future.setting": "true"}), "not modelled by B10")

    def test_known_type_fields_for_guard_fails(self):
        key = "resource.customizations.knownTypeFields." + VAP
        self.assertFails(self.cm(**{key: "- field: spec\n  type: string\n"}), "knownTypeFields covers the guard kinds")

    def test_health_customization_is_not_a_drift_setting(self):
        key = "resource.customizations.health." + VAP
        self.assertEqual([], self.fails(self.cm(**{key: "hs = {}\nreturn hs\n"})))

    def test_v2_parent_traversal_pointer_fails(self):
        self.assertFails(self.cm(**{IRU + "all": "jsonPointers:\n- /status/../spec\n"}), "'/status/../spec'")

    def test_v2_trailing_slash_pointer_fails(self):
        self.assertFails(self.cm(**{IRU + "all": "jsonPointers:\n- /status/\n"}), "'/status/'")

    def test_v2_prefix_lookalike_pointer_fails(self):
        self.assertFails(self.cm(**{IRU + "all": "jsonPointers:\n- /statusX\n"}), "'/statusX'")

    def test_v2_escaped_slash_is_one_token(self):
        # "~1" is an escaped "/" inside one token, so this stays under /status.
        self.assertEqual([], self.fails(self.cm(**{IRU + "all": "jsonPointers:\n- /status/a~1b\n"})))

    def test_v3_non_list_pointers_fail_cleanly(self):
        f = self.fails(self.cm(**{IRU + "all": "jsonPointers: /spec\n"}))
        self.assertEqual(1, len(f), f)
        self.assertIn("jsonPointers is not a list", f[0])

    def test_v5_non_string_value_fails_cleanly(self):
        self.assertFails(self.cm(**{IRU + "all": True}), "value is not a string")

    # ---------------------------------------------------- diff suppression

    def test_ignore_differences_for_guard_fails(self):
        self.assertFails(self.cm(**{"resource.customizations.ignoreDifferences." + VAP: "jsonPointers:\n- /status\n"}),
                         "ignoreDifferences covers the guard kinds")

    def test_ignore_differences_all_fails(self):
        self.assertFails(self.cm(**{"resource.customizations.ignoreDifferences.all": "jsonPointers:\n- /status\n"}),
                         "ignoreDifferences covers the guard kinds")

    def test_exclusion_of_admission_group_fails(self):
        c = self.cm()
        c["data"]["resource.exclusions"] += "- apiGroups:\n  - admissionregistration.k8s.io\n  kinds:\n  - ValidatingAdmissionPolicy\n"
        self.assertFails(c, "excludes the guard kinds")

    def test_exclusion_by_wildcards_fails(self):
        c = self.cm()
        c["data"]["resource.exclusions"] += "- apiGroups: ['*']\n  kinds: ['*']\n  clusters: ['*']\n"
        self.assertFails(c, "excludes the guard kinds")

    def test_inclusions_leaving_guard_out_fails(self):
        self.assertFails(self.cm(**{"resource.inclusions": "- apiGroups: [apps]\n  kinds: ['*']\n"}),
                         "does not include the guard kinds")

    def test_inclusions_with_guard_passes(self):
        self.assertEqual([], self.fails(self.cm(**{"resource.inclusions": "- apiGroups: ['*']\n  kinds: ['*']\n"})))

    def test_unknown_compareoptions_fails(self):
        self.assertFails(self.cm(**{"resource.compareoptions": "ignoreDifferencesOnResourceUpdates: true\n"}),
                         "not known to be limited")

    def test_status_only_compareoptions_allowed(self):
        self.assertEqual([], self.fails(self.cm(**{"resource.compareoptions": "ignoreResourceStatusField: all\n"})))

    def test_legacy_combined_customizations_fails(self):
        legacy = "admissionregistration.k8s.io/ValidatingAdmissionPolicy:\n  ignoreDifferences: |\n    jsonPointers:\n    - /spec\n"
        self.assertFails(self.cm(**{"resource.customizations": legacy}), "legacy ignore settings cover the guard kinds")

    def test_wrong_configmap_fails(self):
        c = self.cm()
        c["metadata"]["name"] = "argocd-cmd-params-cm"
        self.assertFails(c, "not the argocd-cm ConfigMap")

    # ------------------------------------------- per-object annotation

    def guard_list(self, annotations=None):
        items = []
        for kind in ("ValidatingAdmissionPolicy", "ValidatingAdmissionPolicyBinding"):
            md = {"name": "veridex-o10-deny-namespaced-network-policy"}
            if annotations:
                md["annotations"] = annotations
            items.append({"kind": kind, "metadata": md})
        return {"kind": "List", "items": items}

    def test_guard_objects_without_annotations_pass(self):
        self.assertEqual([], MODULE.check_guard_objects(self.guard_list())[0])

    def test_ignore_resource_updates_annotation_on_guard_fails(self):
        f = MODULE.check_guard_objects(self.guard_list({"argocd.argoproj.io/ignore-resource-updates": "true"}))[0]
        self.assertTrue(any("argocd.argoproj.io/ignore-resource-updates" in x for x in f), f)

    def test_tracking_id_on_guard_passes(self):
        # Argo CD always writes it; live on every guard object (2026-09-25).
        f = MODULE.check_guard_objects(self.guard_list({
            "argocd.argoproj.io/tracking-id": "cluster-policies:admissionregistration.k8s.io/x:/y",
            "kubectl.kubernetes.io/last-applied-configuration": "{}"}))[0]
        self.assertEqual([], f)

    def test_unmodelled_argocd_annotation_on_guard_fails(self):
        for a in ("argocd.argoproj.io/sync-wave", "argocd.argoproj.io/compare-options",
                  "argocd.argoproj.io/hook", "argocd.argoproj.io/refresh"):
            f = MODULE.check_guard_objects(self.guard_list({"argocd.argoproj.io/tracking-id": "x", a: "1"}))[0]
            self.assertTrue(any(a in x for x in f), (a, f))

    def test_missing_guard_objects_fail(self):
        f = MODULE.check_guard_objects({"kind": "List", "items": []})[0]
        self.assertTrue(any("no veridex-o10-* guard objects" in x for x in f), f)


if __name__ == "__main__":
    unittest.main()
