"""Adversarial self-test for scripts/lint-wave6-network-deferral.py (O10).

Each test mutates a copy of the repository the way a real mistake or bypass
would, and asserts the check rejects it. Rerunning the happy path is not the
point; the negative cases are.
"""

from __future__ import annotations

import datetime as dt
import importlib.util
import re
import shutil
import tempfile
import unittest
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location(
    "wave6_deferral", ROOT / "scripts" / "lint-wave6-network-deferral.py"
)
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC.loader
SPEC.loader.exec_module(MODULE)

BEFORE_EXPIRY = dt.datetime(2026, 10, 1, tzinfo=dt.timezone.utc)
AT_EXPIRY = dt.datetime(2026, 10, 31, 23, 59, 59, tzinfo=dt.timezone.utc)
AFTER_EXPIRY = dt.datetime(2026, 11, 1, 0, 0, 0, tzinfo=dt.timezone.utc)
DECLARED = "kubernetes/cluster/network-policy/declared"

DENY_ALL = {
    "apiVersion": "networking.k8s.io/v1",
    "kind": "NetworkPolicy",
    "metadata": {"name": "sneaky-deny"},
    "spec": {"podSelector": {}, "policyTypes": ["Ingress", "Egress"]},
}


def ccnp(name, spec):
    return {"apiVersion": "cilium.io/v2", "kind": "CiliumClusterwideNetworkPolicy",
            "metadata": {"name": name}, "spec": spec}


class Wave6DeferralTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)
        for part in ("gitops", "kubernetes"):
            shutil.copytree(ROOT / part, self.root / part)
        shutil.copytree(ROOT / "docs" / "architecture", self.root / "docs" / "architecture")
        (self.root / "docs" / "evidence").mkdir(parents=True)
        # These tests exercise O10's machinery, which applies only while O10
        # is active. Gate 33 closed on 2026-09-28 and ended O10 in the real
        # ledger, so the copy drops Gate 33's closed row (and any Gate 15
        # row, which O10 forbids) to represent the O10-active ledger. The
        # machinery must keep working: reverting Gate 33's closure makes O10
        # active again. test_real_ledger_has_ended_o10 covers the real state.
        # A later decision row may quote the phrase "closes O10" in prose (row
        # O86 does); the lint reads any such row as closing O10, so the
        # O10-era copy drops those rows too (never O10's own row). No real
        # row has closed O10.
        ledger = (ROOT / "docs" / "evidence" / "gate-ledger.md").read_text(encoding="utf-8")
        kept = [
            line for line in ledger.split("\n")
            if not re.match(r"^\| (33|15) \|", line)
            and not (re.match(r"^\| O(?!10 )\d+ \|", line) and "closes O10" in line)
        ]
        (self.root / "docs" / "evidence" / "gate-ledger.md").write_text("\n".join(kept), encoding="utf-8")
        # O19 (2026-09-28) removed the O10 guard from the repository. The
        # O10-era tree these tests model had it at its original path, rendered
        # by cluster-policies, so the archived copy is put back there.
        shutil.copy(ROOT / "tests" / "fixtures" / "o10-guard-2026-09-28.yaml",
                    self.root / "kubernetes" / "cluster" / "policies" / "o10-network-policy-deferral.yaml")
        # veridex-derived (2026-09-28) and veridex-messaging (2026-10-03) were
        # enforced after O19 by moving their declared policies into
        # wave6-safeguards; in the O10-era tree they were only declared.
        for ns in ("veridex-derived", "veridex-messaging"):
            declared = self.root / "kubernetes" / "cluster" / "network-policy" / "declared" / ns
            declared.mkdir(parents=True, exist_ok=True)
            for p in sorted((self.root / "kubernetes" / "cluster" / "wave6-safeguards").glob(f"{ns}-netpol-*.yaml")):
                shutil.move(str(p), str(declared / p.name.replace(f"{ns}-netpol-", "")))
        # O19 also removed the deferred-O10 annotation from the four O10
        # namespaces; the O10-era tree carried it.
        for ns in MODULE.COVERED:
            path = self.root / "kubernetes" / "cluster" / "namespaces" / "active" / f"{ns}.yaml"
            doc = yaml.safe_load(path.read_text(encoding="utf-8"))
            doc["metadata"]["annotations"][MODULE.ANNOTATION[0]] = MODULE.ANNOTATION[1]
            path.write_text(yaml.safe_dump(doc, sort_keys=False), encoding="utf-8")

    def tearDown(self):
        self.temp.cleanup()

    def errors(self, now=BEFORE_EXPIRY):
        return MODULE.validate(self.root, now)

    def write(self, relative, docs):
        path = self.root / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(yaml.safe_dump_all(docs, sort_keys=False), encoding="utf-8")

    def append_ledger_row(self, row):
        path = self.root / "docs" / "evidence" / "gate-ledger.md"
        lines = path.read_text(encoding="utf-8").split("\n")
        anchor = max(i for i, line in enumerate(lines) if line.startswith("| O"))
        lines.insert(anchor + 1, row)
        path.write_text("\n".join(lines), encoding="utf-8")

    def append_closed_gate(self, gate):
        path = self.root / "docs" / "evidence" / "gate-ledger.md"
        lines = path.read_text(encoding="utf-8").split("\n")
        anchor = max(i for i, line in enumerate(lines) if line.startswith("| 12 |") or line.startswith("| 32 |"))
        lines.insert(anchor + 1, f"| {gate} | test | D0 | EG0 | 2026-10-01 | x | x | x | x |")
        path.write_text("\n".join(lines), encoding="utf-8")

    def assertRejected(self, needle, now=BEFORE_EXPIRY):
        errors = self.errors(now)
        self.assertTrue(any(needle in e for e in errors), f"{needle!r} not in {errors}")

    # ------------------------------------------------------------ happy path

    def test_repository_passes(self):
        self.assertEqual([], self.errors())

    def test_passes_on_last_second_before_expiry(self):
        self.assertEqual([], self.errors(AT_EXPIRY))

    # ------------------------------------------------------------ ENFORCED

    def test_rejects_declared_policy_copied_into_a_sourced_path(self):
        src = self.root / DECLARED / "veridex-database" / "00-baseline.yaml"
        shutil.copy(src, self.root / "kubernetes/cluster/wave6-safeguards/leak.yaml")
        self.assertRejected("renders NetworkPolicy/default-deny-ingress-egress into veridex-database")

    def test_rejects_policy_that_inherits_the_application_destination(self):
        # No metadata.namespace: Argo would place it in the destination
        # namespace. Self-contained: its own Application and source directory.
        app = yaml.safe_load((self.root / "gitops/infrastructure/wave6-safeguards.yaml").read_text(encoding="utf-8"))
        app["metadata"]["name"] = "inherits-destination"
        app["spec"]["source"]["path"] = "kubernetes/zz-inherit"
        app["spec"]["destination"]["namespace"] = "cnpg-system"
        self.write("gitops/infrastructure/zz-inherit.yaml", [app])
        self.write("kubernetes/zz-inherit/policy.yaml", [DENY_ALL])
        self.assertRejected("into cnpg-system")

    def test_rejects_allow_policy_too(self):
        allow = {**DENY_ALL, "metadata": {"name": "only-an-allow", "namespace": "veridex-derived"},
                 "spec": {"podSelector": {}, "policyTypes": ["Ingress"], "ingress": [{}]}}
        self.write("kubernetes/cluster/wave6-safeguards/allow.yaml", [allow])
        self.assertRejected("only-an-allow")

    def test_rejects_policy_dropped_under_gitops_rendered_by_root(self):
        deny = {**DENY_ALL, "metadata": {"name": "root-rendered", "namespace": "veridex-messaging"}}
        self.write("gitops/platform/nats/policy.yaml", [deny])
        self.assertRejected("root-rendered")

    def test_rejects_application_sourcing_the_declared_directory(self):
        app = yaml.safe_load((self.root / "gitops/infrastructure/wave6-safeguards.yaml").read_text(encoding="utf-8"))
        app["metadata"]["name"] = "enforce-early"
        app["spec"]["source"]["path"] = f"{DECLARED}/veridex-derived"
        self.write("gitops/infrastructure/enforce-early.yaml", [app])
        self.assertRejected("declared-only directory")

    def test_rejects_recursive_application_over_a_parent_of_declared(self):
        app = yaml.safe_load((self.root / "gitops/infrastructure/wave6-safeguards.yaml").read_text(encoding="utf-8"))
        app["metadata"]["name"] = "too-broad"
        app["spec"]["source"]["path"] = "kubernetes/cluster/network-policy"
        app["spec"]["source"]["directory"] = {"recurse": True}
        self.write("gitops/infrastructure/too-broad.yaml", [app])
        self.assertRejected("declared-only directory")

    def test_rejects_ccnp_selecting_every_endpoint(self):
        self.write("kubernetes/cluster/policies/zz-all.yaml", [ccnp("all-pods", {"endpointSelector": {}, "ingress": [{}]})])
        self.assertRejected("CiliumClusterwideNetworkPolicy/all-pods")

    def test_rejects_ccnp_selecting_a_covered_namespace(self):
        sel = {"matchLabels": {"k8s:io.kubernetes.pod.namespace": "veridex-database"}}
        self.write("kubernetes/cluster/policies/zz-db.yaml", [ccnp("db", {"endpointSelector": sel, "ingress": [{}]})])
        self.assertRejected("CiliumClusterwideNetworkPolicy/db")

    def test_rejects_ccnp_notin_that_leaves_a_covered_namespace(self):
        sel = {"matchExpressions": [{"key": "k8s:io.kubernetes.pod.namespace", "operator": "NotIn", "values": ["cnpg-system"]}]}
        self.write("kubernetes/cluster/policies/zz-notin.yaml", [ccnp("notin", {"endpointSelector": sel, "ingress": [{}]})])
        self.assertRejected("CiliumClusterwideNetworkPolicy/notin")

    def test_rejects_ccnp_with_both_node_and_endpoint_selectors(self):
        spec = {"nodeSelector": {}, "endpointSelector": {}, "ingress": [{}]}
        self.write("kubernetes/cluster/policies/zz-both.yaml", [ccnp("both", spec)])
        self.assertRejected("CiliumClusterwideNetworkPolicy/both")

    def test_rejects_ccnp_with_empty_spec(self):
        # Tier 2 review 2026-09-26, second pass, finding 4: `spec: {}` is
        # judged (no selector -> could match), not skipped as absent.
        self.write("kubernetes/cluster/policies/zz-empty.yaml", [ccnp("empty", {})])
        self.assertRejected("CiliumClusterwideNetworkPolicy/empty")

    def test_rejects_ccnp_hidden_in_specs_list(self):
        doc = ccnp("multi", None)
        doc.pop("spec")
        doc["specs"] = [{"nodeSelector": {}, "ingress": [{}]}, {"endpointSelector": {}, "ingress": [{}]}]
        self.write("kubernetes/cluster/policies/zz-multi.yaml", [doc])
        self.assertRejected("CiliumClusterwideNetworkPolicy/multi")

    def test_allows_host_only_ccnp(self):
        self.write("kubernetes/cluster/policies/zz-host.yaml", [ccnp("host-only", {"nodeSelector": {}, "ingress": [{}]})])
        self.assertEqual([], self.errors())

    def test_allows_ccnp_scoped_to_an_uncovered_namespace(self):
        sel = {"matchLabels": {"k8s:io.kubernetes.pod.namespace": "monitoring"}}
        self.write("kubernetes/cluster/policies/zz-mon.yaml", [ccnp("mon", {"endpointSelector": sel, "ingress": [{}]})])
        self.assertEqual([], self.errors())

    def test_fails_closed_on_helm_source(self):
        app = yaml.safe_load((self.root / "gitops/infrastructure/wave6-safeguards.yaml").read_text(encoding="utf-8"))
        app["metadata"]["name"] = "helmy"
        app["spec"]["source"] = {"repoURL": "https://example.invalid", "chart": "x", "targetRevision": "1"}
        self.write("gitops/infrastructure/helmy.yaml", [app])
        self.assertRejected("Helm sources are not modelled")

    def test_fails_closed_on_remote_kustomize_resource(self):
        k = self.root / "kubernetes/platform/object-storage/kustomization.yaml"
        doc = yaml.safe_load(k.read_text(encoding="utf-8"))
        doc["resources"].append("https://example.invalid/policy.yaml")
        k.write_text(yaml.safe_dump(doc, sort_keys=False), encoding="utf-8")
        self.assertRejected("remote resource")

    def test_rejects_policy_moved_into_covered_namespace_by_kustomize(self):
        k = self.root / "kubernetes/platform/object-storage/kustomization.yaml"
        doc = yaml.safe_load(k.read_text(encoding="utf-8"))
        doc["namespace"] = "veridex-database"
        doc["resources"].append("zz-policy.yaml")
        k.write_text(yaml.safe_dump(doc, sort_keys=False), encoding="utf-8")
        elsewhere = {**DENY_ALL, "metadata": {"name": "rewritten", "namespace": "veridex-object"}}
        self.write("kubernetes/platform/object-storage/zz-policy.yaml", [elsewhere])
        self.assertRejected("rewritten into veridex-database")

    # --- generators (R1, Tier 2 review) ----------------------------------

    def ksops_app(self, namespace="veridex-database"):
        """A ksops-plugin Application in a covered namespace, like PRs 3-5."""
        app = yaml.safe_load((self.root / "gitops/infrastructure/wave6-safeguards.yaml").read_text(encoding="utf-8"))
        app["metadata"]["name"] = "zz-ksops"
        app["spec"]["source"]["path"] = "kubernetes/zz-ksops"
        app["spec"]["source"]["plugin"] = {"name": "ksops"}
        app["spec"]["destination"]["namespace"] = namespace
        self.write("gitops/infrastructure/zz-ksops.yaml", [app])
        self.write("kubernetes/zz-ksops/kustomization.yaml", [{
            "apiVersion": "kustomize.config.k8s.io/v1beta1", "kind": "Kustomization",
            "resources": [], "generators": ["gen.yaml"]}])

    def ksops_generator(self, files, **extra):
        gen = {"apiVersion": "viaduct.ai/v1", "kind": "ksops", "metadata": {"name": "g"}, "files": files, **extra}
        self.write("kubernetes/zz-ksops/gen.yaml", [gen])

    def test_rejects_policy_emitted_by_ksops_generator(self):
        # The reviewer's proof of concept: a policy reachable only through
        # generators:, never through resources:.
        self.ksops_app()
        self.ksops_generator(["./policy.enc.yaml"])
        self.write("kubernetes/zz-ksops/policy.enc.yaml", [DENY_ALL])
        self.assertRejected("renders NetworkPolicy/sneaky-deny into veridex-database")

    def test_rejects_generated_policy_whose_file_hides_the_word(self):
        # No text prefilter for generated files: a CCNP selecting everything,
        # in a file that never spells "NetworkPolicy" in plain form, is still
        # parsed. JSON-escaped kind defeats a substring search.
        self.ksops_app()
        self.ksops_generator(["./x.enc.yaml"])
        path = self.root / "kubernetes/zz-ksops/x.enc.yaml"
        path.write_text('{"apiVersion": "cilium.io/v2", "kind": "CiliumClusterwide\u004eetworkPolicy", '
                        '"metadata": {"name": "hidden"}, "spec": {"endpointSelector": {}, "ingress": [{}]}}',
                        encoding="utf-8")
        self.assertRejected("CiliumClusterwideNetworkPolicy/hidden")

    def test_rejects_generated_object_with_encrypted_kind(self):
        self.ksops_app()
        self.ksops_generator(["./opaque.enc.yaml"])
        self.write("kubernetes/zz-ksops/opaque.enc.yaml",
                   [{"apiVersion": "v1", "kind": "ENC[AES256_GCM,data:abc,type:str]", "metadata": {"name": "o"}}])
        self.assertRejected("kind is not readable in plaintext")

    def test_rejects_unknown_generator_kind(self):
        self.ksops_app()
        self.write("kubernetes/zz-ksops/gen.yaml", [{"apiVersion": "builtin", "kind": "ConfigMapGenerator", "metadata": {"name": "c"}}])
        self.assertRejected("is not modelled by this check")

    def test_rejects_unknown_ksops_field(self):
        self.ksops_app()
        self.ksops_generator([], exec={"path": "/bin/sh"})
        self.assertRejected("ksops fields ['exec'] are not modelled")

    def test_generated_policy_respects_kustomize_namespace_rewrite(self):
        self.ksops_app(namespace="site")
        k = self.root / "kubernetes/zz-ksops/kustomization.yaml"
        doc = yaml.safe_load(k.read_text(encoding="utf-8"))
        doc["namespace"] = "veridex-messaging"
        k.write_text(yaml.safe_dump(doc, sort_keys=False), encoding="utf-8")
        self.ksops_generator(["./p.enc.yaml"])
        self.write("kubernetes/zz-ksops/p.enc.yaml", [{**DENY_ALL, "metadata": {"name": "gen-rewritten", "namespace": "site"}}])
        self.assertRejected("gen-rewritten into veridex-messaging")

    def test_allows_ksops_generator_emitting_only_secrets(self):
        self.ksops_app()
        self.ksops_generator(["./s.enc.yaml"])
        self.write("kubernetes/zz-ksops/s.enc.yaml",
                   [{"apiVersion": "v1", "kind": "Secret", "metadata": {"name": "s"}, "stringData": {"k": "ENC[AES256_GCM,data:x,type:str]"}}])
        self.assertEqual([], self.errors())

    # --- List wrappers (Q1, Tier 2 review iteration 2) -------------------

    def listed(self, items, kind="List"):
        return {"apiVersion": "v1", "kind": kind, "items": items}

    def test_rejects_policy_wrapped_in_a_list(self):
        # The reviewer's reproduction: a plain directory-source file.
        pol = {**DENY_ALL, "metadata": {"name": "listed-allow-all", "namespace": "veridex-database"}}
        self.write("kubernetes/cluster/wave6-safeguards/zz-list.yaml", [self.listed([pol])])
        self.assertRejected("NetworkPolicy/listed-allow-all into veridex-database")

    def test_rejects_policy_in_nested_typed_list(self):
        pol = {**DENY_ALL, "metadata": {"name": "nested", "namespace": "veridex-derived"}}
        inner = self.listed([pol], kind="NetworkPolicyList")
        self.write("kubernetes/cluster/wave6-safeguards/zz-nested.yaml", [self.listed([inner])])
        self.assertRejected("NetworkPolicy/nested into veridex-derived")

    def test_rejects_ccnp_wrapped_in_a_list(self):
        self.write("kubernetes/cluster/policies/zz-listed-ccnp.yaml",
                   [self.listed([ccnp("listed-ccnp", {"endpointSelector": {}, "ingress": [{}]})])])
        self.assertRejected("CiliumClusterwideNetworkPolicy/listed-ccnp")

    def test_rejects_policy_wrapped_in_a_list_inside_a_ksops_file(self):
        self.ksops_app()
        self.ksops_generator(["./l.enc.yaml"])
        self.write("kubernetes/zz-ksops/l.enc.yaml", [self.listed([DENY_ALL])])
        self.assertRejected("renders NetworkPolicy/sneaky-deny into veridex-database")

    def test_rejects_malformed_list(self):
        self.write("kubernetes/cluster/wave6-safeguards/zz-bad.yaml",
                   [{"apiVersion": "v1", "kind": "List", "items": "NetworkPolicy"}])
        self.assertRejected("with unusable items")

    def test_rejects_ksops_secret_from(self):
        self.ksops_app()
        self.ksops_generator([], secretFrom=[{"metadata": {"name": "s"}, "type": "Opaque", "files": ["./x"]}])
        self.assertRejected("ksops fields ['secretFrom'] are not modelled")

    def test_list_wrapped_controller_still_needs_an_allow(self):
        deploy = {
            "apiVersion": "apps/v1", "kind": "Deployment",
            "metadata": {"name": "zz-listed-rogue", "namespace": "veridex-messaging"},
            "spec": {"selector": {"matchLabels": {"app": "zz-listed-rogue"}},
                     "template": {"metadata": {"labels": {"app": "zz-listed-rogue"}},
                                  "spec": {"containers": [{"name": "c", "image": "x"}]}}},
        }
        self.write("gitops/platform/nats/listed-rogue.yaml", [self.listed([deploy])])
        self.assertRejected("allow policy selecting Deployment/zz-listed-rogue")

    # --- O10 admission guard: removal or relaxation is visible -------------

    ADMISSION = "kubernetes/cluster/policies/o10-network-policy-deferral.yaml"

    def mutate_admission(self, kind, name, fn):
        path = self.root / self.ADMISSION
        docs = [d for d in yaml.safe_load_all(path.read_text(encoding="utf-8")) if d]
        hit = [d for d in docs if d["kind"] == kind and d["metadata"]["name"] == name]
        self.assertEqual(1, len(hit))
        fn(hit[0])
        path.write_text(yaml.safe_dump_all(docs, sort_keys=False), encoding="utf-8")

    NS = "veridex-o10-deny-namespaced-network-policy"
    CC = "veridex-o10-host-only-clusterwide-policy"
    AD = "veridex-o10-deny-admin-network-policy"

    def test_admission_guard_present_passes(self):
        self.assertEqual([], self.errors())

    def test_rejects_removed_admission_file(self):
        (self.root / self.ADMISSION).unlink()
        self.assertRejected("admission guard must exist")

    def test_rejects_admission_moved_out_of_rendered_path(self):
        src = self.root / self.ADMISSION
        dst = self.root / "kubernetes/cluster/o10-unrendered.yaml"
        dst.write_text(src.read_text(encoding="utf-8"), encoding="utf-8")
        src.unlink()
        self.assertRejected("admission guard must exist")

    def test_rejects_failure_policy_ignore(self):
        self.mutate_admission("ValidatingAdmissionPolicy", self.NS, lambda d: d["spec"].update(failurePolicy="Ignore"))
        self.assertRejected("failurePolicy must be Fail")

    def test_rejects_audit_only_binding(self):
        self.mutate_admission("ValidatingAdmissionPolicyBinding", self.NS, lambda d: d["spec"].update(validationActions=["Audit"]))
        self.assertRejected("validationActions must be exactly [Deny]")

    def test_rejects_warn_added_to_ccnp_binding(self):
        self.mutate_admission("ValidatingAdmissionPolicyBinding", self.CC, lambda d: d["spec"].update(validationActions=["Warn"]))
        self.assertRejected("validationActions must be exactly [Deny]")

    def test_rejects_dropped_namespace(self):
        def drop(d):
            d["spec"]["matchResources"]["namespaceSelector"]["matchExpressions"][0]["values"].remove("veridex-derived")
        self.mutate_admission("ValidatingAdmissionPolicyBinding", self.NS, drop)
        self.assertRejected("namespaceSelector must be exactly")

    def test_rejects_selector_on_removable_annotation_label(self):
        def swap(d):
            d["spec"]["matchResources"]["namespaceSelector"] = {"matchLabels": {"veridex.io/network-enforcement": "deferred-O10"}}
        self.mutate_admission("ValidatingAdmissionPolicyBinding", self.NS, swap)
        self.assertRejected("namespaceSelector must be exactly")

    def test_rejects_object_selector_escape_hatch(self):
        def add_sel(d):
            d["spec"]["matchResources"]["objectSelector"] = {"matchExpressions": [{"key": "o10-exempt", "operator": "DoesNotExist"}]}
        self.mutate_admission("ValidatingAdmissionPolicyBinding", self.NS, add_sel)
        self.assertRejected("matchResources may hold only namespaceSelector")

    def test_rejects_match_conditions_escape_hatch(self):
        self.mutate_admission("ValidatingAdmissionPolicy", self.NS,
                              lambda d: d["spec"].update(matchConditions=[{"name": "x", "expression": "false"}]))
        self.assertRejected("matchConditions is not allowed")

    def test_rejects_delete_being_denied(self):
        self.mutate_admission("ValidatingAdmissionPolicy", self.NS,
                              lambda d: d["spec"]["matchConstraints"]["resourceRules"][0].update(operations=["CREATE", "UPDATE", "DELETE"]))
        self.assertRejected("must match exactly CREATE and UPDATE")

    def test_rejects_update_no_longer_denied(self):
        self.mutate_admission("ValidatingAdmissionPolicy", self.NS,
                              lambda d: d["spec"]["matchConstraints"]["resourceRules"][1].update(operations=["CREATE"]))
        self.assertRejected("must match exactly CREATE and UPDATE")

    def test_rejects_cnp_dropped_from_rules(self):
        self.mutate_admission("ValidatingAdmissionPolicy", self.NS,
                              lambda d: d["spec"]["matchConstraints"]["resourceRules"].pop(1))
        self.assertRejected("must match exactly networkpolicies and ciliumnetworkpolicies")

    def test_rejects_softened_namespaced_expression(self):
        self.mutate_admission("ValidatingAdmissionPolicy", self.NS,
                              lambda d: d["spec"]["validations"][0].update(expression="request.userInfo.username == 'x'"))
        self.assertRejected("exactly one expression 'false'")

    def test_rejects_relaxed_ccnp_expression(self):
        def relax(d):
            d["spec"]["validations"][2]["expression"] = "!has(object.specs) || object.specs.all(s, has(s.nodeSelector))"
        self.mutate_admission("ValidatingAdmissionPolicy", self.CC, relax)
        self.assertRejected("exactly the three host-only expressions")

    def test_rejects_ccnp_binding_narrowed(self):
        self.mutate_admission("ValidatingAdmissionPolicyBinding", self.CC,
                              lambda d: d["spec"].update(matchResources={"objectSelector": {"matchLabels": {"a": "b"}}}))
        self.assertRejected("matchResources is not allowed")

    def test_rejects_admin_rule_narrowed(self):
        self.mutate_admission("ValidatingAdmissionPolicy", self.AD,
                              lambda d: d["spec"]["matchConstraints"]["resourceRules"][0].update(resources=["adminnetworkpolicies"]))
        self.assertRejected("must match exactly policy.networking.k8s.io/*")

    def test_rejects_missing_binding(self):
        path = self.root / self.ADMISSION
        docs = [d for d in yaml.safe_load_all(path.read_text(encoding="utf-8")) if d
                and not (d["kind"] == "ValidatingAdmissionPolicyBinding" and d["metadata"]["name"] == self.CC)]
        path.write_text(yaml.safe_dump_all(docs, sort_keys=False), encoding="utf-8")
        self.assertRejected(f"ValidatingAdmissionPolicyBinding {self.CC} is missing")

    def test_admission_not_required_after_gate_33(self):
        self.append_closed_gate(33)
        (self.root / self.ADMISSION).unlink()
        self.assertEqual([], self.errors())

    # --- round 3: T1 (duplicate guard objects), T2 (escaped kinds) ------

    WEAK_VAP = {
        "apiVersion": "admissionregistration.k8s.io/v1", "kind": "ValidatingAdmissionPolicy",
        "metadata": {"name": "veridex-o10-deny-namespaced-network-policy"},
        "spec": {"failurePolicy": "Fail",
                 "matchConstraints": {"resourceRules": [{"apiGroups": ["networking.k8s.io"], "apiVersions": ["*"],
                                                         "operations": ["CREATE", "UPDATE"], "resources": ["networkpolicies"]}]},
                 "validations": [{"expression": "true"}]},
    }

    def test_rejects_weaker_duplicate_guard_in_same_directory(self):
        # The reviewer's reproduction: CI was green while a live cluster
        # applied this copy and the guard stopped denying.
        self.write("kubernetes/cluster/policies/zz-weaken-o10.yaml", [self.WEAK_VAP])
        self.assertRejected("is also defined in kubernetes/cluster/policies/zz-weaken-o10.yaml")

    def test_rejects_duplicate_guard_rendered_by_another_application(self):
        self.write("kubernetes/cluster/wave6-safeguards/zz-vap.yaml", [self.WEAK_VAP])
        self.assertRejected("rendered by wave6-safeguards")

    def test_rejects_weaker_binding_duplicate(self):
        b = {"apiVersion": "admissionregistration.k8s.io/v1", "kind": "ValidatingAdmissionPolicyBinding",
             "metadata": {"name": "veridex-o10-deny-namespaced-network-policy"},
             "spec": {"policyName": "veridex-o10-deny-namespaced-network-policy", "validationActions": ["Audit"]}}
        self.write("kubernetes/cluster/policies/zz-binding.yaml", [b])
        self.assertRejected("ValidatingAdmissionPolicyBinding veridex-o10-deny-namespaced-network-policy is also defined")

    def test_rejects_duplicate_inside_the_guard_file(self):
        path = self.root / self.ADMISSION
        docs = [d for d in yaml.safe_load_all(path.read_text(encoding="utf-8")) if d]
        docs.append(self.WEAK_VAP)
        path.write_text(yaml.safe_dump_all(docs, sort_keys=False), encoding="utf-8")
        self.assertRejected("is defined 2 times")

    def test_rejects_duplicate_hidden_in_a_list(self):
        self.write("kubernetes/cluster/policies/zz-listed-vap.yaml",
                   [{"apiVersion": "v1", "kind": "List", "items": [self.WEAK_VAP]}])
        self.assertRejected("is also defined in kubernetes/cluster/policies/zz-listed-vap.yaml")

    def test_rejects_duplicate_with_escaped_kind(self):
        # Neither "ValidatingAdmissionPolicy" nor "veridex-o10" appears literally.
        (self.root / "kubernetes/cluster/policies/zz-esc.json").write_text(
            '{"apiVersion": "admissionregistration.k8s.io/v1", "kind": "Validating\\u0041dmissionPolicy", '
            '"metadata": {"name": "\\u0076eridex-o10-deny-namespaced-network-policy"}, '
            '"spec": {"failurePolicy": "Fail", "validations": [{"expression": "true"}]}}', encoding="utf-8")
        self.assertRejected("is also defined in kubernetes/cluster/policies/zz-esc.json")

    def test_rejects_guard_rendered_by_two_applications(self):
        app = yaml.safe_load((self.root / "gitops/infrastructure/cluster-policies.yaml").read_text(encoding="utf-8"))
        app["metadata"]["name"] = "cluster-policies-copy"
        self.write("gitops/infrastructure/zz-cluster-policies-copy.yaml", [app])
        self.assertRejected("is rendered 2 times")

    def test_rejects_guard_application_ignoring_differences(self):
        path = self.root / "gitops/infrastructure/cluster-policies.yaml"
        app = yaml.safe_load(path.read_text(encoding="utf-8"))
        app["spec"]["ignoreDifferences"] = [{"group": "admissionregistration.k8s.io", "kind": "ValidatingAdmissionPolicy",
                                             "jsonPointers": ["/spec/validations"]}]
        path.write_text(yaml.safe_dump(app, sort_keys=False), encoding="utf-8")
        self.assertRejected("must not set ignoreDifferences")

    def test_rejects_guard_application_without_self_heal(self):
        path = self.root / "gitops/infrastructure/cluster-policies.yaml"
        app = yaml.safe_load(path.read_text(encoding="utf-8"))
        app["spec"]["syncPolicy"]["automated"]["selfHeal"] = False
        path.write_text(yaml.safe_dump(app, sort_keys=False), encoding="utf-8")
        self.assertRejected("must have syncPolicy.automated.selfHeal: true")

    def test_rejects_escaped_kind_network_policy_in_plain_file(self):
        # T2: a plain (non-generated) file whose text never contains
        # "NetworkPolicy" but parses to one.
        (self.root / "kubernetes/cluster/wave6-safeguards/zz-escaped.json").write_text(
            '{"apiVersion": "networking.k8s.io/v1", "kind": "Network\\u0050olicy", '
            '"metadata": {"name": "escaped", "namespace": "veridex-database"}, "spec": {"podSelector": {}}}',
            encoding="utf-8")
        self.assertRejected("renders NetworkPolicy/escaped into veridex-database")

    def test_rejects_yaml_escaped_kind_in_plain_file(self):
        (self.root / "kubernetes/cluster/wave6-safeguards/zz-escaped.yaml").write_text(
            'apiVersion: networking.k8s.io/v1\nkind: "Network\\x50olicy"\n'
            'metadata: {name: yaml-escaped, namespace: veridex-messaging}\nspec: {podSelector: {}}\n',
            encoding="utf-8")
        self.assertRejected("renders NetworkPolicy/yaml-escaped into veridex-messaging")

    def test_rejects_line_continued_kind_in_plain_file(self):
        (self.root / "kubernetes/cluster/wave6-safeguards/zz-cont.yaml").write_text(
            'apiVersion: networking.k8s.io/v1\nkind: "Network\\\n  Policy"\n'
            'metadata: {name: continued, namespace: cnpg-system}\nspec: {podSelector: {}}\n',
            encoding="utf-8")
        self.assertRejected("renders NetworkPolicy/continued into cnpg-system")

    # --- round 4: U1 (jsonnet), U2 (malformed skipped), U3 (argocd-cm) ---

    def test_rejects_jsonnet_shadow_guard(self):
        # The reviewer's reproduction.
        (self.root / "kubernetes/cluster/policies/o10-shadow.jsonnet").write_text(
            '[{apiVersion: "admissionregistration.k8s.io/v1", kind: "ValidatingAdmissionPolicy", '
            'metadata: {name: "veridex-o10-deny-namespaced-network-policy"}, '
            'spec: {failurePolicy: "Ignore", validations: [{expression: "true"}]}}]', encoding="utf-8")
        self.assertRejected("Jsonnet is rendered by Argo CD but not modelled")

    def test_rejects_libsonnet_in_rendered_path(self):
        (self.root / "kubernetes/cluster/wave6-safeguards/lib.libsonnet").write_text("{}", encoding="utf-8")
        self.assertRejected("Jsonnet is rendered by Argo CD but not modelled")

    def test_rejects_malformed_yaml_without_needles(self):
        # The reviewer's reproduction: no backslash, no !!, no needle word.
        (self.root / "kubernetes/cluster/policies/o10-garbage.yaml").write_text("foo: [unclosed\n", encoding="utf-8")
        self.assertRejected("cannot parse")

    def test_rejects_malformed_json_in_rendered_path(self):
        (self.root / "kubernetes/cluster/wave6-safeguards/bad.json").write_text('{"kind": ', encoding="utf-8")
        self.assertRejected("cannot parse")

    def test_rejects_application_written_as_json(self):
        # An Application the root app renders from a .json file must be modelled.
        app = yaml.safe_load((self.root / "gitops/infrastructure/wave6-safeguards.yaml").read_text(encoding="utf-8"))
        app["metadata"]["name"] = "json-app"
        app["spec"]["source"]["path"] = "kubernetes/zz-json-app"
        app["spec"]["destination"]["namespace"] = "veridex-database"
        import json as _json
        (self.root / "gitops/infrastructure/zz-json-app.json").write_text(_json.dumps(app), encoding="utf-8")
        self.write("kubernetes/zz-json-app/policy.yaml", [DENY_ALL])
        self.assertRejected("Application json-app renders NetworkPolicy/sneaky-deny into veridex-database")

    def test_rejects_rendered_argocd_cm(self):
        # The reviewer's reproduction: global ignoreDifferences for the guard's kinds.
        cm = {"apiVersion": "v1", "kind": "ConfigMap", "metadata": {"name": "argocd-cm", "namespace": "argocd"},
              "data": {"resource.customizations.ignoreDifferences.admissionregistration.k8s.io_ValidatingAdmissionPolicy":
                       "jsonPointers:\n- /spec/validations\n"}}
        self.write("gitops/infrastructure/argocd-config.yaml", [cm])
        self.assertRejected("renders argocd-cm")

    def test_rejects_rendered_argocd_cm_with_exclusions(self):
        cm = {"apiVersion": "v1", "kind": "ConfigMap", "metadata": {"name": "argocd-cm", "namespace": "argocd"},
              "data": {"resource.exclusions": "- apiGroups: [admissionregistration.k8s.io]\n  kinds: ['*']\n  clusters: ['*']\n"}}
        self.write("kubernetes/cluster/policies/zz-cm.yaml", [cm])
        self.assertRejected("renders argocd-cm")

    def test_rejects_argocd_annotation_on_guard_object(self):
        def ann(d):
            d["metadata"]["annotations"] = {"argocd.argoproj.io/compare-options": "IgnoreExtraneous"}
        self.mutate_admission("ValidatingAdmissionPolicy", self.NS, ann)
        self.assertRejected("annotation argocd.argoproj.io/compare-options is not allowed")

    def test_rejects_ignore_resource_updates_annotation_on_guard(self):
        def ann(d):
            d["metadata"]["annotations"] = {"argocd.argoproj.io/ignore-resource-updates": "true"}
        self.mutate_admission("ValidatingAdmissionPolicyBinding", self.CC, ann)
        self.assertRejected("annotation argocd.argoproj.io/ignore-resource-updates is not allowed")

    def test_rejects_automated_sync_disabled(self):
        path = self.root / "gitops/infrastructure/cluster-policies.yaml"
        app = yaml.safe_load(path.read_text(encoding="utf-8"))
        app["spec"]["syncPolicy"]["automated"]["enabled"] = False
        path.write_text(yaml.safe_dump(app, sort_keys=False), encoding="utf-8")
        self.assertRejected("must not set syncPolicy.automated.enabled: false")

    def test_rejects_deny_sync_window_on_guard_project(self):
        path = self.root / "gitops/projects/veridex.yaml"
        proj = yaml.safe_load(path.read_text(encoding="utf-8"))
        proj["spec"]["syncWindows"] = [{"kind": "deny", "schedule": "* * * * *", "duration": "24h", "applications": ["*"]}]
        path.write_text(yaml.safe_dump(proj, sort_keys=False), encoding="utf-8")
        self.assertRejected("sync window; it can stop the O10 guard's self-heal")

    def test_cache_does_not_hide_a_changed_file(self):
        # Same path, different content between two validations.
        self.assertEqual([], self.errors())
        self.write("kubernetes/cluster/policies/zz-weaken-o10.yaml", [self.WEAK_VAP])
        self.assertRejected("is also defined in kubernetes/cluster/policies/zz-weaken-o10.yaml")

    def test_application_rendered_outside_gitops_fails_closed(self):
        # Review X6: an Application rendered from kubernetes/ would render
        # objects this check never sees.
        app = yaml.safe_load((self.root / "gitops/infrastructure/wave6-safeguards.yaml").read_text(encoding="utf-8"))
        app["metadata"]["name"] = "zz-nested"
        self.write("kubernetes/cluster/wave6-safeguards/zz-nested-app.yaml", [app])
        self.assertRejected("Application rendered outside gitops/ is not modelled")

    def test_appproject_rendered_outside_gitops_fails_closed(self):
        proj = yaml.safe_load((self.root / "gitops/projects/veridex.yaml").read_text(encoding="utf-8"))
        proj["metadata"]["name"] = "zz-shadow"
        self.write("kubernetes/cluster/policies/zz-project.yaml", [proj])
        self.assertRejected("AppProject rendered outside gitops/ is not modelled")

    # ------------------------------------------------------------ DECLARED

    def test_rejects_missing_default_deny(self):
        path = self.root / DECLARED / "veridex-messaging" / "00-baseline.yaml"
        docs = [d for d in yaml.safe_load_all(path.read_text(encoding="utf-8")) if d and d["metadata"]["name"] != "default-deny-ingress-egress"]
        self.write(f"{DECLARED}/veridex-messaging/00-baseline.yaml", docs)
        self.assertRejected("veridex-messaging: DECLARED requires a default-deny")

    def test_rejects_ingress_only_default_deny(self):
        path = self.root / DECLARED / "veridex-derived" / "00-baseline.yaml"
        docs = list(yaml.safe_load_all(path.read_text(encoding="utf-8")))
        docs[0]["spec"]["policyTypes"] = ["Ingress"]
        self.write(f"{DECLARED}/veridex-derived/00-baseline.yaml", docs)
        self.assertRejected("veridex-derived: DECLARED requires a default-deny")

    def test_rejects_dns_to_arbitrary_destination(self):
        path = self.root / DECLARED / "veridex-database" / "00-baseline.yaml"
        docs = list(yaml.safe_load_all(path.read_text(encoding="utf-8")))
        docs[1]["spec"]["egress"][0]["to"] = [{"ipBlock": {"cidr": "0.0.0.0/0"}}]
        self.write(f"{DECLARED}/veridex-database/00-baseline.yaml", docs)
        self.assertRejected("allows port 53 to something other than CoreDNS")

    def test_rejects_uncovered_registered_workload(self):
        # A registered workload in a covered namespace that no declared allow
        # policy selects. Self-contained: registers its own Deployment.
        deploy = {
            "apiVersion": "apps/v1", "kind": "Deployment",
            "metadata": {"name": "zz-uncovered", "namespace": "veridex-derived"},
            "spec": {"selector": {"matchLabels": {"app": "zz-uncovered"}},
                     "template": {"metadata": {"labels": {"app": "zz-uncovered"}},
                                  "spec": {"containers": [{"name": "c", "image": "x"}]}}},
        }
        self.write("kubernetes/zz-uncovered/deployment.yaml", [deploy])
        wmap = self.root / "docs/architecture/workload-namespace-map.yaml"
        doc = yaml.safe_load(wmap.read_text(encoding="utf-8"))
        doc["spec"]["deployedResources"].append({
            "workload": "shared-redis", "kind": "Deployment", "name": "zz-uncovered",
            "namespace": "veridex-derived", "path": "kubernetes/zz-uncovered/deployment.yaml",
        })
        wmap.write_text(yaml.safe_dump(doc, sort_keys=False), encoding="utf-8")
        self.assertRejected("allow policy selecting Deployment/zz-uncovered")

    def test_rejects_unregistered_rendered_controller_without_allow(self):
        # R2: a controller rendered into a covered namespace from gitops/
        # (outside lint-namespace-contract's kubernetes/ scan) and never
        # registered must still need a declared allow policy.
        deploy = {
            "apiVersion": "apps/v1", "kind": "Deployment",
            "metadata": {"name": "zz-rogue", "namespace": "veridex-messaging"},
            "spec": {"selector": {"matchLabels": {"app": "zz-rogue"}},
                     "template": {"metadata": {"labels": {"app": "zz-rogue"}},
                                  "spec": {"containers": [{"name": "c", "image": "x"}]}}},
        }
        self.write("gitops/platform/nats/rogue.yaml", [deploy])
        self.assertRejected("allow policy selecting Deployment/zz-rogue (rendered by root)")

    def test_rejects_non_policy_object_in_declared_dir(self):
        cm = {"apiVersion": "v1", "kind": "ConfigMap", "metadata": {"name": "x", "namespace": "cnpg-system"}}
        self.write(f"{DECLARED}/cnpg-system/99-extra.yaml", [cm])
        self.assertRejected("only NetworkPolicy/CiliumNetworkPolicy belong here")

    def test_rejects_declared_policy_for_wrong_namespace(self):
        path = self.root / DECLARED / "veridex-derived" / "00-baseline.yaml"
        docs = list(yaml.safe_load_all(path.read_text(encoding="utf-8")))
        docs[0]["metadata"]["namespace"] = "site"
        self.write(f"{DECLARED}/veridex-derived/00-baseline.yaml", docs)
        self.assertRejected("policy namespace must be veridex-derived")

    # ------------------------------------------------------------ bounds

    def test_rejects_missing_deferral_annotation(self):
        path = self.root / "kubernetes/cluster/namespaces/active/veridex-derived.yaml"
        doc = yaml.safe_load(path.read_text(encoding="utf-8"))
        doc["metadata"]["annotations"].pop("veridex.io/network-enforcement")
        path.write_text(yaml.safe_dump(doc, sort_keys=False), encoding="utf-8")
        self.assertRejected("must carry veridex.io/network-enforcement")

    def test_rejects_after_expiry(self):
        self.assertRejected("O10 expired", AFTER_EXPIRY)

    def test_renewal_row_extends_expiry(self):
        self.append_ledger_row("| O99 | 2026-10-30 | x | renews O10 until 2026-11-30T23:59:59Z | owner |")
        self.assertEqual([], self.errors(AFTER_EXPIRY))

    def test_renewal_text_in_a_non_decision_row_does_not_count(self):
        path = self.root / "docs" / "evidence" / "gate-ledger.md"
        path.write_text(path.read_text(encoding="utf-8") + "\nnote: renews O10 until 2027-01-01T00:00:00Z\n", encoding="utf-8")
        self.assertRejected("O10 expired", AFTER_EXPIRY)

    def test_rejects_gate_15_closed_while_active(self):
        self.append_closed_gate(15)
        self.assertRejected("Gate 15 has a closed-gate row while O10 is active")

    def test_gate_33_closure_ends_o10(self):
        self.append_closed_gate(33)
        self.write("kubernetes/cluster/wave6-safeguards/enforced.yaml",
                   [{**DENY_ALL, "metadata": {"name": "now-allowed", "namespace": "veridex-database"}}])
        self.assertEqual([], self.errors(AFTER_EXPIRY))

    def test_closing_row_ends_o10(self):
        self.append_ledger_row("| O99 | 2026-10-30 | x | closes O10 | owner |")
        self.assertEqual([], self.errors(AFTER_EXPIRY))

    def test_fixture_represents_o10_active(self):
        # Guards the setUp rewrite: if it stopped stripping, every rejection
        # test above would silently pass for the wrong reason.
        active, _, _ = MODULE.o10_state(self.root, BEFORE_EXPIRY)
        self.assertTrue(active)

    def test_real_ledger_has_ended_o10(self):
        # Gate 33 closed 2026-09-28 (ledger row 33); O10 ends with it.
        active, _, errors = MODULE.o10_state(ROOT, AFTER_EXPIRY)
        self.assertFalse(active)
        self.assertEqual([], errors)


if __name__ == "__main__":
    unittest.main()
