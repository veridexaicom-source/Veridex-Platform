"""Adversarial self-test for the judges in scripts/gate14-b-checks.py."""

from __future__ import annotations

import importlib.util
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("gate14_b_checks", ROOT / "scripts" / "gate14-b-checks.py")
M = importlib.util.module_from_spec(SPEC)
assert SPEC.loader
SPEC.loader.exec_module(M)

NS_KEY = "k8s:io.kubernetes.pod.namespace"


def passed(c):
    return bool(c.clauses) and all(ok for _, ok, _ in c.clauses)


def obj(name, ns=None, kind="X", spec=None, **extra):
    md = {"name": name}
    if ns:
        md["namespace"] = ns
    return {"kind": kind, "metadata": md, "spec": spec or {}, **extra}


class B1(unittest.TestCase):
    def test_empty_passes(self):
        c = M.Check("B1", "")
        M.judge_b1(c, {ns: [] for ns in M.NS4})
        self.assertTrue(passed(c))

    def test_one_policy_anywhere_fails(self):
        for ns in M.NS4:
            c = M.Check("B1", "")
            lists = {n: [] for n in M.NS4}
            lists[ns] = [obj("allow-dns", ns, "CiliumNetworkPolicy")]
            M.judge_b1(c, lists)
            self.assertFalse(passed(c), ns)

    def test_unread_namespace_fails(self):
        c = M.Check("B1", "")
        M.judge_b1(c, {ns: [] for ns in M.NS4[1:]})
        self.assertFalse(passed(c))


class B2(unittest.TestCase):
    def judge(self, *ccnps):
        c = M.Check("B2", "")
        M.judge_b2(c, list(ccnps))
        return passed(c)

    def test_host_only_passes(self):
        self.assertTrue(self.judge(obj("host", spec={"nodeSelector": {}, "ingress": []})))

    def test_empty_endpoint_selector_fails(self):
        self.assertFalse(self.judge(obj("all", spec={"endpointSelector": {}})))

    def test_endpoint_and_node_selector_fails(self):
        self.assertFalse(self.judge(obj("both", spec={"endpointSelector": {}, "nodeSelector": {}})))

    def test_selector_naming_covered_namespace_fails(self):
        self.assertFalse(self.judge(obj("db", spec={"endpointSelector": {"matchLabels": {NS_KEY: "veridex-database"}}})))

    def test_selector_excluding_covered_passes(self):
        self.assertTrue(self.judge(obj("site", spec={"endpointSelector": {"matchLabels": {NS_KEY: "veridex-site"}}})))

    def test_bad_entry_hidden_in_specs_fails(self):
        self.assertFalse(self.judge(obj("sneaky", spec={"nodeSelector": {}},
                                        specs=[{"nodeSelector": {}}, {"endpointSelector": {"matchLabels": {"app": "x"}}}])))

    def test_notin_that_leaves_one_covered_fails(self):
        sel = {"matchExpressions": [{"key": NS_KEY, "operator": "NotIn", "values": list(M.NS4[:3])}]}
        self.assertFalse(self.judge(obj("notin", spec={"endpointSelector": sel})))

    def test_empty_spec_is_judged_not_skipped(self):
        # Tier 2 review, second pass, finding 4.
        self.assertFalse(self.judge(obj("empty", spec={})))

    def test_no_ccnps_passes(self):
        self.assertTrue(self.judge())


class B8(unittest.TestCase):
    CFG = {"data": {"enable-policy": "default"}}

    def judge(self, lint=(), cnc=(), cfg=None, steering=None):
        c = M.Check("B8", "")
        M.judge_b8(c, list(lint), list(cnc), cfg if cfg is not None else self.CFG, steering or {})
        return passed(c)

    def test_clean_passes(self):
        self.assertTrue(self.judge(steering={"ingresses.networking.k8s.io": [obj("site", "veridex-site")]}))

    def test_lint_error_fails(self):
        self.assertFalse(self.judge(lint=["served API x/y is not classified"]))

    def test_node_config_fails(self):
        self.assertFalse(self.judge(cnc=[obj("always", "kube-system", "CiliumNodeConfig")]))

    def test_enable_policy_always_or_missing_fails(self):
        self.assertFalse(self.judge(cfg={"data": {"enable-policy": "always"}}))
        self.assertFalse(self.judge(cfg={"data": {}}))

    def test_steering_in_covered_namespace_fails(self):
        self.assertFalse(self.judge(steering={"middlewares.traefik.io": [obj("m", "veridex-derived")]}))

    def test_steering_routing_to_covered_service_fails(self):
        route = obj("r", "veridex-site", spec={"routes": [{"services": [{"name": "nats", "namespace": "veridex-messaging"}]}]})
        self.assertFalse(self.judge(steering={"ingressroutes.traefik.io": [route]}))

    def test_steering_by_service_dns_name_fails(self):
        route = obj("r", "veridex-site", spec={"backend": "main-rw.veridex-database.svc"})
        self.assertFalse(self.judge(steering={"ingressroutes.traefik.io": [route]}))

    def test_served_but_unreadable_steering_fails(self):
        self.assertFalse(self.judge(steering={"ingressroutes.traefik.io": "served but not readable: forbidden"}))


class B10(unittest.TestCase):
    APP = {"spec": {"syncPolicy": {"automated": {"prune": True, "selfHeal": True}}}, "status": {"sync": {"status": "Synced"}}}

    def judge(self, rc=0, out="note: x\nG14-B10: PASS\n", app=None):
        c = M.Check("B10", "")
        M.judge_b10(c, rc, out, app or self.APP)
        return passed(c)

    def test_pass(self):
        self.assertTrue(self.judge())

    def test_checker_fail_line_fails(self):
        self.assertFalse(self.judge(out="G14-B10: FAIL\n"))

    def test_pass_text_not_last_line_fails(self):
        self.assertFalse(self.judge(out="G14-B10: PASS\nFAIL: late finding\n"))

    def test_nonzero_exit_fails(self):
        self.assertFalse(self.judge(rc=1))

    def test_empty_output_fails(self):
        self.assertFalse(self.judge(out=""))

    def test_out_of_sync_fails(self):
        app = {"spec": self.APP["spec"], "status": {"sync": {"status": "OutOfSync"}}}
        self.assertFalse(self.judge(app=app))

    def test_self_heal_off_fails(self):
        app = {"spec": {"syncPolicy": {"automated": {"prune": True}}}, "status": self.APP["status"]}
        self.assertFalse(self.judge(app=app))


if __name__ == "__main__":
    unittest.main()
