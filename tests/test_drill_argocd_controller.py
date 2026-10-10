import datetime
import hashlib
import importlib.util
import json
import os
import pathlib
import signal
import sys

import pytest

spec = importlib.util.spec_from_file_location(
    "drill", pathlib.Path(__file__).resolve().parents[1] / "scripts" / "drill-argocd-controller.py")
d = importlib.util.module_from_spec(spec)
spec.loader.exec_module(d)

REAL_CLOCK = d.Clock
UTC = datetime.timezone.utc
T0 = datetime.datetime(2026, 10, 9, 12, 0, 0, tzinfo=UTC)
OLD = T0 - datetime.timedelta(days=1)
MAIN = "f" * 40
DRIFT = ("configmap", "drill-target")
TRACK = "policy-test:/ConfigMap:veridex-policy-test/drill-target"


def iso(t):
    return t.strftime("%Y-%m-%dT%H:%M:%SZ")


class FakeCluster:
    """Small simulation of the Argo CD control plane. Time moves only through sleep().

    Options switch on one failure each, so a test can show the harness notices it.
    """

    def __init__(self, uid=d.EXPECTED_UID, fail_scale0=False, heal=True, ready_after=20, heal_after=10,
                 stuck_running=False, mutate_workload=False, delete_noop=False, stale_reconcile=False,
                 unsynced_after=False, manual_op=False, stale_op=False, resource_change=False,
                 pvc_deleting=False, drift_delete_noop=False, restore_noop=False, restore_flaky=False,
                 drift_delete_fails=False, delete_pod_fails=False, op_lag=3, reconciled_before_return=False,
                 restore_ready_after=None, slow_scale0_s=0, op_phase="Succeeded", op_during_outage=False,
                 interrupt_on_scale1=False, pod_read_error=False, drift_read_error=False, scale_down_on_pod_delete=False, server_offset=0,
                 on_apps_read=None, sts_extra_bumps=0, mutate_on_scale=False):
        self.now = T0
        self.uid = uid
        self.replicas = 1
        self.ctl_up_at = T0 - datetime.timedelta(hours=1)
        self.pod_gone_at = None
        self.ctl_uid = "ctl-0"
        self.n = 0
        self.target_exists = True
        self.returned_at = None
        self.calls = []
        self.scale1_calls = 0
        self.__dict__.update(heal=heal, ready_after=ready_after, heal_after=heal_after, fail_scale0=fail_scale0,
                             stuck_running=stuck_running, mutate_workload=mutate_workload, delete_noop=delete_noop,
                             stale_reconcile=stale_reconcile, unsynced_after=unsynced_after, manual_op=manual_op,
                             stale_op=stale_op, resource_change=resource_change, pvc_deleting=pvc_deleting,
                             drift_delete_noop=drift_delete_noop, restore_noop=restore_noop,
                             restore_flaky=restore_flaky, drift_delete_fails=drift_delete_fails,
                             delete_pod_fails=delete_pod_fails, op_lag=op_lag,
                             reconciled_before_return=reconciled_before_return,
                             restore_ready_after=restore_ready_after, slow_scale0_s=slow_scale0_s,
                             op_phase=op_phase, op_during_outage=op_during_outage,
                             interrupt_on_scale1=interrupt_on_scale1, pod_read_error=pod_read_error,
                             drift_read_error=drift_read_error, scale_down_on_pod_delete=scale_down_on_pod_delete,
                             server_offset=server_offset, on_apps_read=on_apps_read)
        self.ctl_created = T0 - datetime.timedelta(hours=1)
        self.interrupted = False
        self.deploy_gen = 1
        self.sts_gen = 1  # a real API server bumps generation on each spec change (scale)
        self.sts_extra_bumps = sts_extra_bumps
        self.mutate_on_scale = mutate_on_scale
        self.on_delete_drift = None

    def srv(self, when):
        """A time as the API server reports it: its clock may differ from the local one."""
        return iso(when + datetime.timedelta(seconds=self.server_offset))

    def clock(self):
        return REAL_CLOCK(sleep=self.sleep, now=lambda: self.now)

    def sleep(self, s):
        self.now += datetime.timedelta(seconds=s)

    def _new_pod(self, ready_after=None):
        self.n += 1
        self.ctl_uid = f"ctl-{self.n}"
        self.ctl_created = self.now
        self.ctl_up_at = self.now + datetime.timedelta(seconds=self.ready_after if ready_after is None else ready_after)
        self.returned_at = self.ctl_up_at

    def controller_exists(self):
        if self.replicas == 0:
            return self.stuck_running or (self.pod_gone_at is not None and self.now < self.pod_gone_at)
        return True

    def controller_ready(self):
        if self.replicas == 0:
            return self.controller_exists()
        return self.now >= self.ctl_up_at

    def back(self):
        return self.returned_at is not None and self.replicas == 1 and self.now >= self.returned_at

    def healed(self):
        return self.heal and self.back() and self.now >= self.returned_at + datetime.timedelta(seconds=self.heal_after)

    def handle(self, argv):
        self.calls.append(argv)
        if argv[:2] == ["delete", "pod"]:
            if self.delete_pod_fails:
                return 1, "", "forbidden"
            if self.scale_down_on_pod_delete:
                self.replicas = 0  # something else scaled the controller down during E1
            if not self.delete_noop:
                self._new_pod()
                if self.mutate_workload:
                    self.deploy_gen += 1
                self.sleep(30)  # kubectl delete waits for the termination grace period
            return 0, "", ""
        if argv[:2] == ["scale", "statefulset"]:
            n = int(argv[-1].split("=")[1])
            if n == 0:
                if self.fail_scale0:
                    return 1, "", "forbidden"
                self.replicas = 0
                self.sts_gen += 1 + self.sts_extra_bumps
                if self.mutate_on_scale:
                    self.deploy_gen += 1
                self.pod_gone_at = self.now + datetime.timedelta(seconds=5)
                self.sleep(self.slow_scale0_s)  # a slow API call
            else:
                self.scale1_calls += 1
                if self.interrupt_on_scale1 and not self.interrupted:
                    self.interrupted = True
                    signal.raise_signal(signal.SIGINT)  # a second Ctrl-C while the restore is running
                if self.restore_noop or (self.restore_flaky and self.scale1_calls == 1):
                    return 0, "", ""
                if self.replicas == 0:
                    self.replicas = 1
                    self.sts_gen += 1
                    self._new_pod(self.restore_ready_after)
            return 0, "", ""
        if argv[0] == "delete":
            if self.on_delete_drift:
                self.on_delete_drift()
            if self.drift_delete_fails:
                return 1, "", "boom"
            if not self.drift_delete_noop:
                self.target_exists = False
            return 0, "", ""
        if argv[:2] == ["get", "namespace"]:
            return 0, json.dumps({"metadata": {"uid": self.uid}}), ""
        if argv[:2] == ["get", "pod"] and argv[2] == d.CONTROLLER_POD:
            if self.pod_read_error:
                return 124, "", "kubectl timed out after 30 s"
            if not self.controller_exists():
                return 1, "", "NotFound"
            return 0, json.dumps(self._pod(d.CONTROLLER_POD, "argocd", self.ctl_uid, self.controller_ready(),
                                           created=self.ctl_created, ready_at=self.ctl_up_at)), ""
        if argv[:2] == ["get", "pods"]:
            items = [self._pod("echo", "veridex-policy-test", "u1", True),
                     self._pod("job-pod", "veridex-policy-test", "u2", True, owner="Job")]
            if self.controller_exists():
                items.append(self._pod(d.CONTROLLER_POD, "argocd", self.ctl_uid, self.controller_ready(),
                                       created=self.ctl_created, ready_at=self.ctl_up_at))
            return 0, json.dumps({"items": items}), ""
        if argv[:2] == ["get", "persistentvolumeclaims"]:
            meta = {"namespace": "veridex-database", "name": "data-0", "uid": "pvc-1"}
            if self.pvc_deleting and self.back():
                meta["deletionTimestamp"] = iso(self.now)
            return 0, json.dumps({"items": [{"metadata": meta}]}), ""
        if argv[0] == "get" and argv[1] in ("deployments", "statefulsets", "daemonsets"):
            items = []
            if argv[1] == "statefulsets":
                items = [{"kind": "StatefulSet", "metadata": {"namespace": "argocd", "name": d.CONTROLLER_STS,
                                                              "generation": self.sts_gen}}]
            if argv[1] == "deployments":
                items = [{"kind": "Deployment", "metadata": {"namespace": "x", "name": "web", "generation": self.deploy_gen}}]
            return 0, json.dumps({"items": items}), ""
        if argv[:2] == ["get", "statefulset"]:
            return 0, json.dumps({"spec": {"replicas": self.replicas, "serviceName": "c"}}), ""
        if argv[:2] == ["get", "applications.argoproj.io"]:
            if self.on_apps_read and self.back():
                self.on_apps_read()
            return 0, json.dumps({"items": [self._app(i) for i in range(d.EXPECTED_APPS)]}), ""
        if argv[0] == "get" and argv[1] == DRIFT[0]:
            if self.drift_read_error:
                return 124, "", "kubectl timed out after 30 s"
            exists = self.target_exists or self.healed()
            if self.healed():
                self.target_exists = True
            if not exists:
                return 1, "", 'Error from server (NotFound): configmaps "drill-target" not found'
            return 0, json.dumps({"metadata": {"name": DRIFT[1], "annotations": {
                "argocd.argoproj.io/tracking-id": TRACK}}}), ""
        raise AssertionError(f"fake cluster: unhandled {argv}")

    def _pod(self, name, ns, uid, ready, owner=None, created=None, ready_at=None):
        meta = {"name": name, "namespace": ns, "uid": uid, "creationTimestamp": self.srv(created or OLD)}
        if owner:
            meta["ownerReferences"] = [{"kind": owner}]
        return {"metadata": meta, "spec": {"nodeName": "veridex-agent-1"},
                "status": {"conditions": [{"type": "Ready", "status": "True" if ready else "False",
                                           "lastTransitionTime": self.srv(ready_at or OLD)}]}}

    def _app(self, i):
        name = "policy-test" if i == 0 else f"app-{i}"
        back = self.back()
        reconciled = iso(OLD) if self.stale_reconcile else self.srv(self.ctl_up_at - datetime.timedelta(seconds=5)) if (
            self.reconciled_before_return and self.returned_at) else (
            self.srv(max(self.ctl_up_at, self.now - datetime.timedelta(seconds=1))) if self.controller_ready()
            else iso(OLD))
        phase, finished = "Succeeded", iso(OLD)
        if self.op_during_outage:
            finished = self.srv(T0 + datetime.timedelta(seconds=30))
        elif not (self.stale_op or not self.returned_at):
            object_back = self.returned_at + datetime.timedelta(seconds=self.heal_after)
            done = object_back + datetime.timedelta(seconds=self.op_lag)
            if self.now >= done:
                phase, finished = self.op_phase, self.srv(done)
            elif self.now >= object_back:
                phase, finished = "Running", None  # the object exists, the operation is not recorded yet
        sync = "OutOfSync" if (self.unsynced_after and back and i == 3) else "Synced"
        extra = 1 if (self.resource_change and back) else 0
        return {"metadata": {"name": name},
                "status": {"sync": {"status": sync, "revision": MAIN}, "health": {"status": "Healthy"},
                           "reconciledAt": reconciled,
                           "resources": [{"status": "Synced"}] * (3 + extra),
                           "operationState": {"phase": phase, "finishedAt": finished,
                                              "operation": {"initiatedBy": {"automated": not self.manual_op}}}}}


class FakeKube(d.Kube):
    def __init__(self, cluster, breakglass="/bg", drift=DRIFT, bg_cluster=None):
        super().__init__("ctx", breakglass, drift)
        self.cluster, self.bg_cluster = cluster, bg_cluster
        self.timeouts, self.bg_calls = [], []

    def _run(self, cmd):
        argv = list(cmd[1:])
        self.timeouts.append(self.timeout)
        if argv[0] == "--kubeconfig":
            target = self.bg_cluster or self.cluster
            if argv[2:4] == ["config", "current-context"]:
                return 0, "bg-ctx\n", ""
            assert argv[2] == "--context" and argv[3] == "bg-ctx", f"break-glass call without its pinned context: {argv}"
            self.bg_calls.append(argv[4:])
            return target.handle(argv[4:])
        assert argv[0] == "--context", argv
        assert argv[2] not in ("delete", "scale"), f"mutation sent through the read-only context: {argv}"
        return self.cluster.handle(argv[2:])


def make(**kw):
    c = FakeCluster(**kw)
    k = FakeKube(c)
    k.verify_breakglass()
    return c, k


def run_e2(k, c, **kw):
    return d.run_e2(k, c.clock(), lambda: MAIN, "policy-test", **kw)


def run_e1(k, c):
    return d.run_e1(k, c.clock(), lambda: MAIN)


# ---------------------------------------------------------------- guards

@pytest.mark.parametrize("args", [
    ("delete", "pod", "other-pod", "-n", "argocd"),
    ("delete", "pod", d.CONTROLLER_POD, "-n", "kube-system"),
    ("scale", "statefulset", d.CONTROLLER_STS, "-n", "argocd", "--replicas=2"),
    ("scale", "statefulset", d.CONTROLLER_STS, "--replicas=0", "-n", "argocd"),
    ("scale", "deployment", "argocd-server", "-n", "argocd", "--replicas=0"),
    ("delete", "namespace", "veridex-policy-test"),
    ("delete", "configmap", "other", "-n", "veridex-policy-test"),
    ("delete", "configmap", "drill-target", "-n", "veridex-auth"),
    ("delete", "cm", "drill-target", "-n", "veridex-policy-test"),
    ("patch", "statefulset", d.CONTROLLER_STS, "-n", "argocd", "-p", "{}"),
    ("exec", "-n", "argocd", d.CONTROLLER_POD, "--", "sh"),
])
def test_mutation_guard_refuses(args):
    with pytest.raises(d.Refused):
        d.check_mutation(args, DRIFT)


def test_mutation_guard_allows_exactly_three():
    d.check_mutation(("delete", "pod", d.CONTROLLER_POD, "-n", "argocd"), None)
    d.check_mutation(("scale", "statefulset", d.CONTROLLER_STS, "-n", "argocd", "--replicas=0"), None)
    d.check_mutation(("scale", "statefulset", d.CONTROLLER_STS, "-n", "argocd", "--replicas=1"), None)
    d.check_mutation(("delete", "configmap", "drill-target", "-n", "veridex-policy-test"), DRIFT)
    with pytest.raises(d.Refused):
        d.check_mutation(("delete", "configmap", "drill-target", "-n", "veridex-policy-test"), None)


@pytest.mark.parametrize("args", [
    ("get", "secrets", "-n", "argocd"), ("get", "secret/x", "-n", "argocd"), ("get", "pods,secrets", "-A"),
    ("get", "-n", "argocd", "secrets"), ("get", "-A", "secret"), ("get", "-n", "argocd", "Secrets.v1"),
    ("get", "pods", "--as=admin"), ("get", "pods", "--as", "admin"), ("get", "--raw", "/api"),
    ("get", "pods", "--token=x"), ("get", "pods", "--kubeconfig=/x"), ("get", "pods", "--user=x"),
    ("get", "pods", "--server=https://x"), ("get", "pods", "-s", "https://x"), ("get", "pods", "--cluster=x"),
    ("get", "pods", "--insecure-skip-tls-verify"), ("get", "pods", "--client-key=/k"), ("delete", "pod", "x"),
    ("logs", "x"), ("apply", "-f", "x"), (),
])
def test_read_guard_refuses(args):
    with pytest.raises(d.Refused):
        d.check_read(args)


def test_read_guard_allows_the_reads_the_harness_makes():
    for a in [("get", "pods", "-A", "-o", "json"), ("get", "namespace", "kube-system", "-o", "json"),
              ("get", "pod", d.CONTROLLER_POD, "-n", "argocd", "-o", "json"), ("version",),
              ("get", "persistentvolumeclaims", "-A", "-o", "json")]:
        d.check_read(a)


@pytest.mark.parametrize("target", ["secret/x", "namespace/x", "pvc/x", "deployment/x", "application/x", "noslash",
                                    "configmap/", "configmap/a/b", "configmap/-x", "node/x", "role/x",
                                    "service/x", "cronjob/x", "cm/x"])
def test_drift_target_refused(target):
    with pytest.raises(d.Refused):
        d.parse_drift_target(target)


def test_drift_target_allowed():
    assert d.parse_drift_target("ConfigMap/x") == ("configmap", "x")


# ---------------------------------------------------------------- break-glass identity

def test_mutation_needs_a_verified_breakglass():
    c = FakeCluster()
    k = FakeKube(c)
    with pytest.raises(d.Refused):
        k.mutate("delete", "pod", d.CONTROLLER_POD, "-n", "argocd")
    with pytest.raises(d.Refused):
        FakeKube(c, breakglass=None).mutate("delete", "pod", d.CONTROLLER_POD, "-n", "argocd")
    assert not any(a[0] in ("delete", "scale") for a in c.calls)


def test_breakglass_pointing_at_another_cluster_is_refused():
    read_cluster, other = FakeCluster(), FakeCluster(uid="some-other-cluster")
    k = FakeKube(read_cluster, bg_cluster=other)
    with pytest.raises(d.Refused):
        k.verify_breakglass()
    with pytest.raises(d.Refused):
        k.mutate("scale", "statefulset", d.CONTROLLER_STS, "-n", "argocd", "--replicas=0")
    assert not any(a[0] in ("delete", "scale") for a in other.calls + read_cluster.calls)


def test_breakglass_unreadable_or_garbage_is_refused():
    c = FakeCluster()
    k = FakeKube(c)
    k._run = lambda cmd: (1, "", "no such file")
    with pytest.raises(d.Refused):
        k.verify_breakglass()
    k._run = lambda cmd: (0, "not json", "")
    with pytest.raises(d.Refused):
        k.verify_breakglass()


# ---------------------------------------------------------------- helpers

def snap(**over):
    base = {"main_sha": "a", "generations": ["x:1"], "pod_uids": ["p:1"], "pvcs": ["ns/p:1:live"],
            "resource_counts": {"app": 3}}
    base.update(over)
    return base


def test_compare_snapshots():
    a = snap()
    assert d.compare_snapshots(a, dict(a))["result"] == "PASS"
    assert d.compare_snapshots(a, snap(generations=["x:2"]))["result"] == "FAIL"
    assert d.compare_snapshots(a, snap(pod_uids=[]))["result"] == "FAIL"
    assert d.compare_snapshots(a, snap(pvcs=["ns/p:1:deleting"]))["result"] == "FAIL"
    assert d.compare_snapshots(a, snap(pvcs=[]))["result"] == "FAIL"
    assert d.compare_snapshots(a, snap(resource_counts={"app": 2}))["result"] == "FAIL"
    assert d.compare_snapshots(a, snap(resource_counts={"app": 3, "new": 1}))["result"] == "FAIL"
    assert d.compare_snapshots(a, snap(main_sha="b"))["result"] == "INVALID"
    assert d.compare_snapshots(snap(main_sha=""), snap(main_sha=""))["result"] == "INVALID"


def test_stable_pod_uids_and_pvc_states():
    c = FakeCluster()
    assert d.stable_pod_uids(json.loads(c.handle(["get", "pods", "-A"])[1])) == ["veridex-policy-test/echo:u1"]
    c.pvc_deleting, c.returned_at, c.replicas = True, T0 - datetime.timedelta(minutes=1), 1
    assert d.pvc_states(json.loads(c.handle(["get", "persistentvolumeclaims", "-A"])[1])) == \
        ["veridex-database/data-0:pvc-1:deleting"]


def test_summarize_apps_counts_resource_level_out_of_sync():
    apps = {"items": [{"metadata": {"name": "a"}, "status": {
        "sync": {"status": "Synced"}, "health": {"status": "Healthy"},
        "resources": [{"status": "Synced"}, {"status": "OutOfSync"}]}}]}
    s = d.summarize_apps(apps)["a"]
    assert s["outOfSyncResources"] == 1 and s["resourceCount"] == 2


@pytest.mark.parametrize("ann,app", [
    (TRACK, "policy-test"),
    ("other:/ConfigMap:veridex-policy-test/drill-target", "other"),
])
def test_drift_tracked_by_accepts(ann, app):
    assert d.drift_tracked_by(ann, "configmap", "drill-target") == app


@pytest.mark.parametrize("ann", ["", "garbage", "policy-test:/Service:veridex-policy-test/drill-target",
                                 "policy-test:/ConfigMap:veridex-policy-test/other",
                                 "policy-test:/ConfigMap:veridex-auth/drill-target",
                                 ":/ConfigMap:veridex-policy-test/drill-target", "a:b:c:d"])
def test_drift_tracked_by_rejects(ann):
    assert d.drift_tracked_by(ann, "configmap", "drill-target") is None


def test_preflight_catches_each_precondition():
    c, k = make()
    base = d.snapshot(k, MAIN, c.now)

    def run(s=None, uid=d.EXPECTED_UID, main=MAIN, present=True, tracked="policy-test", n=d.EXPECTED_APPS):
        return d.preflight_checks(s or base, n, uid, main, present, tracked, "policy-test")

    assert all(v["pass"] for v in run().values())

    def mod(path, value):
        s = json.loads(json.dumps(base))
        path(s, value)
        return s

    assert not run(mod(lambda s, v: s.update(controller_ready=v), False))["controller_ready"]["pass"]
    assert not run(mod(lambda s, v: s.update(sts_replicas=v), 0))["controller_ready"]["pass"]
    assert not run(mod(lambda s, v: s["apps"]["app-1"].update(sync=v), "OutOfSync"))["all_synced_healthy"]["pass"]
    assert not run(mod(lambda s, v: s["apps"]["app-1"].update(health=v), "Degraded"))["all_synced_healthy"]["pass"]
    assert not run(mod(lambda s, v: s["apps"]["app-1"].update(outOfSyncResources=v), 1))["nothing_out_of_sync"]["pass"]
    assert not run(mod(lambda s, v: s["apps"]["app-1"].update(opRunning=v), True))["no_operation_running"]["pass"]
    assert not run(mod(lambda s, v: s["apps"]["app-1"].update(revision=v), "e" * 40))["one_revision_equal_main"]["pass"]
    assert not run(mod(lambda s, v: s.update(pvcs=v), ["ns/p:1:deleting"]))["no_pvc_deleting"]["pass"]
    assert not run(uid="wrong")["target_uid"]["pass"]
    assert not run(main="0" * 40)["one_revision_equal_main"]["pass"]
    assert not run(main="")["one_revision_equal_main"]["pass"]
    assert not run(tracked="other-app")["drift_target_tracked"]["pass"]
    assert not run(tracked=None)["drift_target_tracked"]["pass"]
    assert not run(present=False)["drift_target_present"]["pass"]
    assert not run(n=27)["app_count"]["pass"]
    assert not run(mod(lambda s, v: s["apps"].pop("app-1"), None))["app_count"]["pass"]
    assert not run(mod(lambda s, v: s.update(apps=v), {}))["all_synced_healthy"]["pass"]


# ---------------------------------------------------------------- E1

def test_e1_passes_on_healthy_recovery():
    c, k = make()
    r = run_e1(k, c)
    assert r["result"] == "PASS" and r["ready"] and r["reconciled"] and r["all_green_after"]
    assert k.mutations == ["delete pod argocd-application-controller-0 -n argocd"]


def test_e1_ready_time_counts_from_the_delete():
    c, k = make(ready_after=100)
    r = run_e1(k, c)
    assert r["result"] == "PASS" and r["ready_s"] >= 100


def test_e1_fails_when_controller_is_slow():
    c, k = make(ready_after=400)
    r = run_e1(k, c)
    assert r["result"] == "FAIL" and not r["ready"]


def test_e1_fails_when_ready_but_over_limit():
    c, k = make(ready_after=125)
    assert run_e1(k, c)["result"] == "FAIL"


def test_e1_fails_when_the_pod_was_not_replaced():
    c, k = make(delete_noop=True)
    assert run_e1(k, c)["result"] == "FAIL"


def test_e1_fails_when_delete_fails():
    c, k = make(delete_pod_fails=True)
    r = run_e1(k, c)
    assert r["result"] == "FAIL" and "delete failed" in r["reason"]


def test_e1_fails_when_reconciliation_does_not_resume():
    c, k = make(stale_reconcile=True)
    r = run_e1(k, c)
    assert r["result"] == "FAIL" and not r["reconciled"]


def test_e1_fails_when_an_app_is_not_green_afterwards():
    c, k = make(unsynced_after=True)
    r = run_e1(k, c)
    assert r["result"] == "FAIL" and not r["all_green_after"]


@pytest.mark.parametrize("opt,key", [("mutate_workload", "generation_changes"), ("pvc_deleting", "pvc_changes"),
                                     ("resource_change", "resource_count_changes")])
def test_e1_fails_on_collateral_change(opt, key):
    c, k = make(**{opt: True})
    r = run_e1(k, c)
    assert r["result"] == "FAIL" and r["eg3"][key]


def test_e1_invalid_when_main_moves():
    c, k = make()
    shas = iter([MAIN])
    r = d.run_e1(k, c.clock(), lambda: next(shas, "1" * 40))
    assert r["result"] == "INVALID"


# ---------------------------------------------------------------- E2

def test_e2_passes_and_restores():
    c, k = make()
    r = run_e2(k, c)
    assert r["result"] == "PASS", r
    assert r["outage_s"] <= d.OUTAGE_CAP_S and c.replicas == 1 and r["repair_by_automation"]
    assert r["drift_absent_during_outage"] and r["restored"]
    assert k.mutations[0].endswith("--replicas=0") and k.mutations[-1].endswith("--replicas=1")
    assert k.mutations[1] == "delete configmap drill-target -n veridex-policy-test"


def test_e2_outage_never_exceeds_the_cap_even_with_a_huge_dwell():
    c, k = make()
    r = run_e2(k, c, dwell_s=10_000)
    assert r["outage_s"] <= d.OUTAGE_CAP_S and r["result"] == "PASS"


def test_e2_dwell_counts_time_already_spent():
    c, k = make()
    r = run_e2(k, c, dwell_s=d.OUTAGE_CAP_S - 30)
    assert r["outage_s"] <= d.OUTAGE_CAP_S - d.RESTORE_MARGIN_S + 10


def test_e2_aborts_without_touching_drift_when_controller_never_stops():
    c, k = make(stuck_running=True)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and "still running" in r["reason"] and r["restored"]
    assert not any(a[0] == "delete" for a in c.calls)


def test_e2_fails_when_drift_was_not_actually_removed():
    c, k = make(drift_delete_noop=True)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and not r["drift_absent_during_outage"] and r["restored"]


def test_e2_fails_when_drift_delete_fails_and_restores():
    c, k = make(drift_delete_fails=True)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and r["restored"] and c.replicas == 1


def test_e2_fails_when_drift_is_not_repaired():
    c, k = make(heal=False)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and not r["drift_repaired"]


def test_e2_fails_when_the_repair_was_manual():
    c, k = make(manual_op=True)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and not r["repair_by_automation"]


def test_e2_fails_when_the_repairing_operation_is_stale():
    c, k = make(stale_op=True)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and not r["repair_by_automation"]


def test_e2_fails_when_an_app_is_not_green_afterwards():
    c, k = make(unsynced_after=True)
    assert run_e2(k, c)["result"] == "FAIL"


def test_e2_fails_on_collateral_change():
    c, k = make(pvc_deleting=True)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and r["eg3"]["pvc_changes"]


def test_e2_scale_to_zero_failure_still_restores_and_fails():
    c, k = make(fail_scale0=True)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and r["restored"]
    assert not any(a[0] == "delete" for a in c.calls)


def test_e2_restores_on_unexpected_exception():
    c, k = make()
    c.on_delete_drift = lambda: (_ for _ in ()).throw(OSError("network down"))
    r = run_e2(k, c)
    assert r["restored"] and c.replicas == 1 and "OSError" in r["reason"] and r["result"] == "FAIL"


def test_e2_restores_on_interrupt_and_reraises():
    c, k = make()
    c.on_delete_drift = lambda: (_ for _ in ()).throw(KeyboardInterrupt("signal 15"))
    with pytest.raises(KeyboardInterrupt):
        run_e2(k, c)
    assert c.replicas == 1


def test_e2_failed_restore_is_loud_and_fails(capsys):
    c, k = make(restore_noop=True)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and not r["restored"]
    assert c.scale1_calls == d.RESTORE_ATTEMPTS


def test_e2_failed_restore_message_names_the_command(capsys):
    c, k = make(restore_noop=True)
    run_e2(k, c)
    err = capsys.readouterr().err
    assert "RESTORE FAILED" in err and "--replicas=1" in err


def test_restore_retries_until_confirmed():
    c, k = make(restore_flaky=True)
    c.replicas = 0
    assert d.restore_controller(k, c.clock()) and c.replicas == 1 and c.scale1_calls == 2


def test_restore_is_idempotent():
    c, k = make()
    assert d.restore_controller(k, c.clock()) and d.restore_controller(k, c.clock()) and c.replicas == 1


def test_e2_uses_a_short_kubectl_timeout_only_during_the_outage():
    c, k = make()
    k.timeouts.clear()
    run_e2(k, c)
    assert k.timeout == d.KUBECTL_TIMEOUT_S
    assert d.OUTAGE_KUBECTL_TIMEOUT_S in k.timeouts and d.KUBECTL_TIMEOUT_S in k.timeouts


# ---------------------------------------------------------------- end state

def test_end_state_detects_each_deviation():
    c, k = make()
    base = d.snapshot(k, MAIN)
    assert d.end_state(k, base, lambda: MAIN)["result"] == "PASS"
    altered = dict(base, sts_spec_sha256="different")
    assert d.end_state(k, altered, lambda: MAIN)["result"] == "FAIL"
    c.target_exists, c.heal = False, False
    assert d.end_state(k, base, lambda: MAIN)["result"] == "FAIL"
    c.target_exists, c.heal = True, True
    c.replicas = 0
    assert d.end_state(k, base, lambda: MAIN)["result"] == "FAIL"
    c.replicas = 1
    c.ctl_up_at = T0 + datetime.timedelta(hours=1)
    assert d.end_state(k, base, lambda: MAIN)["result"] == "FAIL"
    c.ctl_up_at = T0 - datetime.timedelta(hours=1)
    c.unsynced_after, c.returned_at = True, T0 - datetime.timedelta(minutes=5)
    assert d.end_state(k, base, lambda: MAIN)["result"] == "FAIL"


# ---------------------------------------------------------------- e1 evidence for e2

def write_e1(tmp_path, result="PASS", started=T0, uid_ok=True, tamper=False, end="PASS", overall="PASS",
             target="configmap/drill-target", app="policy-test"):
    files = {"e1.json": {"result": result, "started": iso(started)},
             "preflight.json": {"checks": {"target_uid": {"pass": uid_ok}}, "drift_target": target, "drift_app": app},
             "end-state.json": {"result": end}, "verdict.json": {"command": "e1", "overall": overall}}
    out = d.write_evidence(tmp_path, files)
    if tamper:
        (out / "e1.json").write_bytes(b'{"result": "PASS", "started": "' + iso(started).encode() + b'", "x": 1}\n')
    return out


def test_e1_evidence_accepts_a_recent_pass(tmp_path, monkeypatch):
    monkeypatch.setattr(d, "utc_now", lambda: T0)
    assert d.check_e1_evidence(write_e1(tmp_path), T0 + datetime.timedelta(hours=1), *TARGET) is None


TARGET = ("configmap/drill-target", "policy-test")


@pytest.mark.parametrize("kw,now_h", [({"result": "FAIL"}, 1), ({"uid_ok": False}, 1), ({"tamper": True}, 1),
                                      ({}, 25), ({"end": "FAIL"}, 1), ({"overall": "FAIL"}, 1),
                                      ({"target": "configmap/other"}, 1), ({"app": "other-app"}, 1),
                                      ({"started": T0 + datetime.timedelta(hours=3)}, 0)])
def test_e1_evidence_rejects(tmp_path, monkeypatch, kw, now_h):
    monkeypatch.setattr(d, "utc_now", lambda: T0)
    assert d.check_e1_evidence(write_e1(tmp_path, **kw), T0 + datetime.timedelta(hours=now_h), *TARGET)


def test_e1_evidence_missing(tmp_path):
    assert d.check_e1_evidence(tmp_path / "nope", T0, *TARGET)


# ---------------------------------------------------------------- CLI

CLI = ["--context", "x", "--drift-target", "configmap/drill-target", "--drift-app", "policy-test"]
LIVE = ["--authorization", "REF", "--breakglass-kubeconfig", "/bg"]


@pytest.fixture
def cli(monkeypatch, tmp_path):
    state = {"cluster": FakeCluster(), "bg": None, "signals": []}

    def factory(ctx, bg, drift):
        return FakeKube(state["cluster"], bg, drift, bg_cluster=state["bg"])

    monkeypatch.setattr(d, "Kube", factory)
    monkeypatch.setattr(d, "git_main_sha", lambda: MAIN)
    monkeypatch.setattr(d, "REPO", tmp_path)
    monkeypatch.setattr(d, "Clock", lambda: state["cluster"].clock())
    monkeypatch.setattr(d, "utc_now", lambda: state["cluster"].now)
    monkeypatch.setattr(d.signal, "signal", lambda sig, h: state["signals"].append(sig))
    state["tmp"] = tmp_path
    return state


def mutated(c):
    return any(a[0] in ("delete", "scale") for a in c.calls)


def evidence(cli_state):
    dirs = list((cli_state["tmp"] / d.DEFAULT_OUT).glob("drill-*"))
    return dirs[0] if dirs else None


def test_cli_exits_2_on_wrong_uid(cli):
    cli["cluster"] = FakeCluster(uid="not-ours")
    assert d.main(["e1", *CLI, *LIVE]) == 2
    assert not mutated(cli["cluster"]) and evidence(cli) is None


def test_cli_exits_2_when_breakglass_points_elsewhere(cli):
    cli["bg"] = FakeCluster(uid="elsewhere")
    assert d.main(["e1", *CLI, *LIVE]) == 2
    assert not mutated(cli["cluster"]) and not mutated(cli["bg"])


def test_cli_failed_preflight_changes_nothing(cli):
    cli["cluster"].target_exists = False
    assert d.main(["e1", *CLI, *LIVE]) == 1
    assert not mutated(cli["cluster"])
    assert (evidence(cli) / "preflight.json").exists() and (evidence(cli) / "verdict.json").exists()


def test_cli_preflight_command_never_mutates(cli):
    assert d.main(["preflight", *CLI]) == 0
    assert not mutated(cli["cluster"]) and cli["signals"] == []


def test_cli_live_commands_need_authorization_and_breakglass(cli):
    assert d.main(["e1", *CLI]) == 2
    assert d.main(["e1", *CLI, "--authorization", "REF"]) == 2
    assert not mutated(cli["cluster"])


def test_cli_e2_needs_valid_e1_evidence(cli, tmp_path):
    assert d.main(["e2", *CLI, *LIVE]) == 2
    assert d.main(["e2", *CLI, *LIVE, "--e1-evidence", str(tmp_path / "missing")]) == 2
    assert not mutated(cli["cluster"])


def test_cli_refuses_forbidden_drift_target(cli):
    assert d.main(["preflight", "--context", "x", "--drift-target", "secret/a", "--drift-app", "p"]) == 2


def test_cli_e1_end_to_end(cli):
    assert d.main(["e1", *CLI, *LIVE]) == 0
    out = evidence(cli)
    verdict = json.loads((out / "verdict.json").read_text())
    assert verdict["overall"] == "PASS" and verdict["end_state"] == "PASS" and verdict["experiment"] == "PASS"
    sums = json.loads((out / "SHA256SUMS.json").read_text())
    assert set(sums) == {"preflight.json", "e1.json", "end-state.json", "verdict.json"}
    assert all(hashlib.sha256((out / n).read_bytes()).hexdigest() == h for n, h in sums.items())
    assert signal.SIGTERM in cli["signals"]
    for name in ("SIGHUP", "SIGBREAK"):  # whichever exists on this platform
        if hasattr(signal, name):
            assert getattr(signal, name) in cli["signals"]


def test_cli_e2_end_to_end_after_e1(cli, monkeypatch):
    e1 = write_e1(cli["tmp"] / "e1ev")
    assert d.main(["e2", *CLI, *LIVE, "--e1-evidence", str(e1)]) == 0
    assert json.loads((evidence(cli) / "verdict.json").read_text())["experiment"] == "PASS"


def test_cli_interrupt_writes_partial_evidence_and_restores(cli, monkeypatch):
    e1 = write_e1(cli["tmp"] / "e1ev")
    cli["cluster"].on_delete_drift = lambda: (_ for _ in ()).throw(KeyboardInterrupt("signal 15"))
    assert d.main(["e2", *CLI, *LIVE, "--e1-evidence", str(e1)]) == 130
    out = [p for p in (cli["tmp"] / d.DEFAULT_OUT).glob("drill-*")][0]
    doc = json.loads((out / "e2.json").read_text())
    assert doc["result"] == "ERROR" and doc["restored"] is True and doc["drift_deleted"] is False
    assert "before" in doc and doc["outage_s"] > 0
    assert cli["cluster"].replicas == 1
    assert (out / "end-state.json").exists() and (out / "verdict.json").exists()


def test_cli_unexpected_error_still_records_evidence(cli):
    orig = cli["cluster"].handle
    cli["cluster"].handle = lambda argv: (_ for _ in ()).throw(OSError("api gone")) if (
        argv[:2] == ["get", "applications.argoproj.io"] and cli["cluster"].returned_at) else orig(argv)
    assert d.main(["e1", *CLI, *LIVE]) == 1
    out = evidence(cli)
    assert json.loads((out / "e1.json").read_text())["result"] == "ERROR"
    assert json.loads((out / "verdict.json").read_text())["overall"] == "FAIL"


def test_evidence_never_overwrites(tmp_path, monkeypatch):
    monkeypatch.setattr(d, "utc_now", lambda: T0)
    out = d.write_evidence(tmp_path, {"a.json": {"x": 1}})
    sums = json.loads((out / "SHA256SUMS.json").read_text())
    assert sums["a.json"] == hashlib.sha256((out / "a.json").read_bytes()).hexdigest()
    with pytest.raises(SystemExit):
        d.write_evidence(tmp_path, {"a.json": {"x": 1}})


def test_git_main_sha_failure_raises(monkeypatch):
    class P:
        returncode, stdout = 1, ""
    monkeypatch.setattr(d.subprocess, "run", lambda *a, **k: P())
    with pytest.raises(RuntimeError):
        d.git_main_sha()


# ---------------------------------------------------------------- gaps found by mutation testing and Tier 2 review

def test_e1_fails_when_ready_inside_the_wait_but_over_the_limit():
    # kubectl delete returns after the 30 s grace, so the wait window starts 30 s after the delete was issued.
    c, k = make(ready_after=140)
    r = run_e1(k, c)
    assert r["ready"] and r["ready_s"] > d.READY_LIMIT_S and r["result"] == "FAIL"


def test_reconciled_and_green_are_never_vacuous():
    assert not d.reconciled_after({}, T0)
    assert not d.all_green({})
    assert not d.all_green({"a": {"sync": "Synced", "health": "Degraded"}})
    assert not d.all_green({"a": {"sync": "OutOfSync", "health": "Healthy"}})
    assert d.all_green({"a": {"sync": "Synced", "health": "Healthy"}})


def test_summarize_apps_reads_a_running_operation():
    apps = {"items": [{"metadata": {"name": "a"}, "status": {"operationState": {"phase": "Running"}}}]}
    assert d.summarize_apps(apps)["a"]["opRunning"] is True


def test_preflight_refuses_an_unreadable_main_even_if_revisions_are_blank():
    c, k = make()
    s = d.snapshot(k, "")
    for a in s["apps"].values():
        a["revision"] = ""
    assert not d.preflight_checks(s, d.EXPECTED_APPS, d.EXPECTED_UID, "", True, "policy-test",
                                  "policy-test")["one_revision_equal_main"]["pass"]


def test_cli_exits_2_on_wrong_uid_even_when_breakglass_is_right(cli):
    cli["cluster"] = FakeCluster(uid="not-ours")
    cli["bg"] = FakeCluster()
    assert d.main(["e1", *CLI, *LIVE]) == 2
    assert not mutated(cli["cluster"]) and not mutated(cli["bg"])


def test_cli_refuses_a_live_run_without_authorization_even_with_breakglass(cli):
    assert d.main(["e1", *CLI, "--breakglass-kubeconfig", "/bg"]) == 2
    assert not mutated(cli["cluster"])


def test_cli_overall_fails_when_end_state_fails(cli, monkeypatch):
    monkeypatch.setattr(d, "end_state", lambda *a, **k: {"result": "FAIL"})
    assert d.main(["e1", *CLI, *LIVE]) == 1
    assert json.loads((evidence(cli) / "verdict.json").read_text())["overall"] == "FAIL"


def test_e2_fails_when_the_outage_runs_over_the_cap(monkeypatch):
    c, k = make()
    orig = d.restore_controller
    monkeypatch.setattr(d, "restore_controller", lambda kube, clock: (clock.sleep(400), orig(kube, clock))[1])
    r = run_e2(k, c)
    assert r["outage_s"] > d.OUTAGE_CAP_S and r["result"] == "FAIL"


def test_e1_evidence_rejects_a_tampered_preflight(tmp_path, monkeypatch):
    monkeypatch.setattr(d, "utc_now", lambda: T0)
    out = write_e1(tmp_path)
    (out / "preflight.json").write_bytes(b'{"checks": {"target_uid": {"pass": true}}, "x": 1}' + bytes([10]))
    assert "preflight.json" in d.check_e1_evidence(out, T0, *TARGET)


# ---------------------------------------------------------------- Tier 2 round 2 findings

def test_a_second_interrupt_during_the_restore_does_not_abandon_it():
    c, k = make(interrupt_on_scale1=True)
    c.on_delete_drift = lambda: (_ for _ in ()).throw(KeyboardInterrupt("first Ctrl-C"))
    with pytest.raises(KeyboardInterrupt):
        run_e2(k, c)
    assert c.replicas == 1 and c.interrupted
    assert signal.getsignal(signal.SIGINT) is signal.default_int_handler  # handlers put back


def test_an_interrupt_during_a_plain_restore_is_deferred_then_reported():
    c, k = make(interrupt_on_scale1=True)
    c.replicas = 0
    assert d.restore_controller(k, c.clock()) and c.replicas == 1 and k.deferred_interrupt


def test_e2_reports_an_interrupt_that_arrived_only_during_the_restore():
    c, k = make(interrupt_on_scale1=True)
    with pytest.raises(KeyboardInterrupt):
        run_e2(k, c)
    assert c.replicas == 1


def test_restore_survives_garbage_and_os_errors_in_the_confirming_read():
    c, k = make()
    c.replicas = 0
    reads = iter([(0, "not json", ""), (0, json.dumps({"spec": {"replicas": 0}}), "")])
    orig = k.read

    def flaky(*a):
        if a[:2] == ("get", "statefulset"):
            try:
                return next(reads)
            except StopIteration:
                return orig(*a)
        return orig(*a)

    k.read = flaky
    assert d.restore_controller(k, c.clock()) and c.replicas == 1


def test_cli_prints_the_restore_command_when_replicas_end_not_one(cli, capsys):
    cli["cluster"].restore_noop = True
    e1 = write_e1(cli["tmp"] / "e1ev")
    assert d.main(["e2", *CLI, *LIVE, "--e1-evidence", str(e1)]) == 1
    assert "RESTORE FAILED" in capsys.readouterr().err


def test_e2_waits_for_the_operation_record_after_the_object_returns():
    c, k = make(op_lag=12)  # longer than one poll
    r = run_e2(k, c)
    assert r["result"] == "PASS" and r["repair_by_automation"]


def test_e2_fails_when_the_operation_never_succeeds():
    c, k = make(op_phase="Failed")
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and not r["repair_by_automation"]


def test_e2_fails_when_the_only_operation_ran_during_the_outage():
    c, k = make(op_during_outage=True)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and not r["repair_by_automation"]


def test_a_slow_scale_to_zero_leaves_no_time_for_the_drift_and_aborts():
    c, k = make(slow_scale0_s=250)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and "no time left" in r["reason"] and r["restored"]
    assert not any(a[0] == "delete" for a in c.calls)


def test_the_down_wait_stops_at_the_deadline():
    c, k = make(stuck_running=True, slow_scale0_s=d.OUTAGE_CAP_S - d.RESTORE_MARGIN_S - 5)  # 5 s of budget left
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and "still running" in r["reason"]
    assert r["outage_s"] <= d.OUTAGE_CAP_S - d.RESTORE_MARGIN_S + 30  # not the full 60 s wait


def test_the_margin_covers_four_slow_calls():
    # drift delete, absent check, scale to 1, confirming read can all follow the deadline check
    assert d.RESTORE_MARGIN_S >= 4 * d.OUTAGE_KUBECTL_TIMEOUT_S


@pytest.mark.parametrize("opt", ["pod_read_error", "drift_read_error"])
def test_a_read_error_is_not_taken_as_proof_of_an_outage(opt):
    c, k = make(**{opt: True})
    r = run_e2(k, c)
    assert r["result"] in ("FAIL", "ERROR") and r["restored"] and "cannot" in (r["reason"] or "")
    assert r["result"] != "PASS"


def test_dwell_outside_the_allowed_range_is_refused(cli):
    for dwell in ("-1", str(d.MAX_DWELL_S + 1)):
        assert d.main(["e1", *CLI, *LIVE, "--dwell", dwell]) == 2
    assert not mutated(cli["cluster"])


def test_e1_requires_a_reconcile_after_the_controller_returned():
    c, k = make(reconciled_before_return=True)
    r = run_e1(k, c)
    assert r["result"] == "FAIL" and not r["reconciled"]


def test_e2_fails_when_the_controller_never_becomes_ready_again():
    c, k = make(restore_ready_after=500)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and not r["ready"]


def test_every_mutation_names_the_pinned_breakglass_context():
    c, k = make()
    run_e1(k, c)
    assert k.bg_calls and k.bg_context == "bg-ctx"


def test_breakglass_is_verified_again_right_before_each_experiment():
    c, k = make()
    seen = []
    orig = k.verify_breakglass
    k.verify_breakglass = lambda: (seen.append(1), orig())[1]
    run_e1(k, c)
    run_e2(k, c)
    assert len(seen) == 2


def test_preflight_clock_and_reconcile_age_checks():
    c, k = make()
    base = d.snapshot(k, MAIN, c.now)

    def chk(**over):
        s = dict(base, **over)
        return d.preflight_checks(s, d.EXPECTED_APPS, d.EXPECTED_UID, MAIN, True, "policy-test",
                                  "policy-test")["clock_and_reconcile_age"]["pass"]

    assert chk()
    assert not chk(min_reconcile_age_s=-300)  # server time ahead of this machine
    assert not chk(max_reconcile_age_s=d.MAX_RECONCILE_AGE_S + 1)
    assert not chk(min_reconcile_age_s=None, max_reconcile_age_s=None)


def test_the_kubectl_timeout_reaches_subprocess(monkeypatch):
    seen = {}

    class R:
        returncode, stdout, stderr = 0, "{}", ""

    monkeypatch.setattr(d.subprocess, "run", lambda cmd, **kw: (seen.update(kw), R())[1])
    k = d.Kube("ctx", "/bg", DRIFT)
    k.timeout = 7
    k.read("get", "pods", "-A")
    assert seen["timeout"] == 7
    assert all(seen.get(key) == value for key, value in d._child_kwargs().items())  # own process group


def test_real_kube_mutation_command_line_uses_kubeconfig_and_context(monkeypatch):
    calls = []

    class R:
        returncode, stdout, stderr = 0, json.dumps({"metadata": {"uid": d.EXPECTED_UID}}), ""

    def run(cmd, **kw):
        calls.append(cmd)
        r = R()
        if cmd[3:5] == ["config", "current-context"]:
            r.stdout = "bg-ctx\n"
        return r

    monkeypatch.setattr(d.subprocess, "run", run)
    k = d.Kube("readctx", "/bg", DRIFT)
    k.verify_breakglass()
    k.mutate("delete", "pod", d.CONTROLLER_POD, "-n", "argocd")
    assert calls[-1][:5] == ["kubectl", "--kubeconfig", "/bg", "--context", "bg-ctx"]
    k.read("get", "pods", "-A")
    assert calls[-1][:3] == ["kubectl", "--context", "readctx"]


@pytest.mark.parametrize("args", [("get", "pods", "-shttps://evil"), ("get", "-f", "https://evil/x.yaml"),
                                  ("get", "-k", "dir"), ("get", "--filename=x")])
def test_read_guard_blocks_more_redirecting_forms(args):
    with pytest.raises(d.Refused):
        d.check_read(args)


def test_breakglass_without_a_current_context_is_refused():
    c = FakeCluster()
    k = FakeKube(c)
    k._run = lambda cmd: (0, "\n", "")
    with pytest.raises(d.Refused):
        k.verify_breakglass()


def test_cli_prints_the_restore_command_when_e1_ends_with_the_controller_down(cli, capsys):
    cli["cluster"].scale_down_on_pod_delete = True  # no restore step runs in E1, so only main can warn
    assert d.main(["e1", *CLI, *LIVE]) == 1
    assert "RESTORE FAILED" in capsys.readouterr().err


# ---------------------------------------------------------------- Tier 2 round 3 findings

def test_every_kubectl_child_runs_in_its_own_process_group():
    kw = d._child_kwargs()
    if sys.platform == "win32":
        assert kw == {"creationflags": __import__("subprocess").CREATE_NEW_PROCESS_GROUP}
    else:
        assert kw == {"start_new_session": True}


@pytest.mark.skipif(os.name == "nt", reason="process groups are a POSIX notion; Windows is covered by the flag test")
def test_a_real_kubectl_child_is_in_a_different_process_group(tmp_path, monkeypatch):
    script = tmp_path / "fakekubectl.py"
    script.write_text("import os; print(os.getpgid(0) == os.getpgid(os.getppid()))")
    monkeypatch.setattr(d, "KUBECTL", [sys.executable, str(script)])
    k = d.Kube("ctx", "/bg", DRIFT)
    rc, out, _ = k.read("get", "pods")
    assert rc == 0 and out.strip() == "False"


@pytest.mark.skipif(os.name == "nt", reason="needs POSIX process groups")
def test_a_terminal_ctrl_c_to_the_group_does_not_kill_the_kubectl_child(tmp_path):
    # A terminal sends SIGINT to the whole foreground process group. The scenario runs in its own session so the
    # signal cannot reach pytest or its parent shell; the kubectl child sits in yet another group and survives.
    import subprocess
    import time
    script = pathlib.Path(__file__).resolve().parents[1] / "scripts" / "drill-argocd-controller.py"
    slow = tmp_path / "slowkubectl.py"
    slow.write_text("import time; time.sleep(1.5); print('applied')")
    driver = tmp_path / "driver.py"
    driver.write_text(
        "import importlib.util, sys\n"
        f"spec = importlib.util.spec_from_file_location('drill', {str(script)!r})\n"
        "d = importlib.util.module_from_spec(spec); spec.loader.exec_module(d)\n"
        f"d.KUBECTL = [sys.executable, {str(slow)!r}]\n"
        "k = d.Kube('ctx', '/bg', None)\n"
        "print('ready', flush=True)\n"
        "with d.deferred_signals(k):\n"
        "    rc, out, _ = k.read('get', 'pods')\n"
        "print(rc, out.strip(), k.deferred_interrupt)\n")
    proc = subprocess.Popen([sys.executable, str(driver)], stdout=subprocess.PIPE, text=True, start_new_session=True)
    try:
        assert proc.stdout.readline().strip() == "ready"
        time.sleep(0.4)
        os.killpg(proc.pid, signal.SIGINT)  # what Ctrl-C at the terminal does
        out, _ = proc.communicate(timeout=30)
    finally:
        proc.kill()
    assert out.strip() == "0 applied True"


@pytest.mark.parametrize("offset", [-50, 50])
def test_a_skewed_server_clock_does_not_change_the_verdicts(offset):
    c, k = make(server_offset=offset)
    assert run_e1(k, c)["result"] == "PASS"
    c, k = make(server_offset=offset)
    assert run_e2(k, c)["result"] == "PASS"


@pytest.mark.parametrize("offset", [-50, 0, 50])
def test_an_old_reconcile_never_counts_whatever_the_skew(offset):
    c, k = make(reconciled_before_return=True, server_offset=offset)
    assert run_e1(k, c)["result"] == "FAIL"


@pytest.mark.parametrize("offset", [-50, 0, 50])
def test_an_operation_from_the_outage_never_counts_whatever_the_skew(offset):
    c, k = make(op_during_outage=True, server_offset=offset)
    assert run_e2(k, c)["result"] == "FAIL"


def test_the_last_restore_attempt_does_not_sleep_before_the_loud_message():
    c, k = make(restore_noop=True)
    c.replicas = 0
    clock = c.clock()
    start = c.now
    assert not d.restore_controller(k, clock)
    assert (c.now - start).total_seconds() == d.POLL_S * 1 + d.POLL_S * 2  # between attempts only


def test_a_first_try_restore_never_sleeps():
    c, k = make()
    c.replicas = 0
    start = c.now
    assert d.restore_controller(k, c.clock())
    assert c.now == start


def test_an_interrupt_after_the_restore_keeps_the_partial_record(cli):
    e1 = write_e1(cli["tmp"] / "e1ev")
    fired = []

    def once():
        if not fired:
            fired.append(1)
            raise KeyboardInterrupt("Ctrl-C after the restore")

    cli["cluster"].on_apps_read = once
    assert d.main(["e2", *CLI, *LIVE, "--e1-evidence", str(e1)]) == 130
    doc = json.loads((evidence(cli) / "e2.json").read_text())
    assert doc["result"] == "ERROR" and doc["restored"] is True and doc["drift_absent_during_outage"] is True
    assert "before" in doc and doc["outage_s"] > 0


def test_an_interrupt_during_the_post_restore_checks_is_not_swallowed():
    c, k = make(on_apps_read=lambda: (_ for _ in ()).throw(KeyboardInterrupt("Ctrl-C")))
    with pytest.raises(KeyboardInterrupt):
        run_e2(k, c)
    assert c.replicas == 1


def test_e1_evidence_that_is_malformed_is_refused_not_a_crash(tmp_path, monkeypatch):
    monkeypatch.setattr(d, "utc_now", lambda: T0)
    out = d.write_evidence(tmp_path / "a", {"e1.json": ["not", "an", "object"],
                                            "preflight.json": {"checks": {"target_uid": {"pass": True}},
                                                               "drift_target": TARGET[0], "drift_app": TARGET[1]},
                                            "end-state.json": {"result": "PASS"},
                                            "verdict.json": {"command": "e1", "overall": "PASS"}})
    assert d.check_e1_evidence(out, T0, *TARGET)
    out = d.write_evidence(tmp_path / "b", {"e1.json": {"result": "PASS", "started": "garbage"},
                                            "preflight.json": {"checks": {"target_uid": {"pass": True}},
                                                               "drift_target": TARGET[0], "drift_app": TARGET[1]},
                                            "end-state.json": {"result": "PASS"},
                                            "verdict.json": {"command": "e1", "overall": "PASS"}})
    assert d.check_e1_evidence(out, T0, *TARGET)


# ---- E2 controller generation allowance: exactly +2 on the controller StatefulSet, nothing else

CTL = "StatefulSet/argocd/argocd-application-controller"


def test_e2_passes_when_only_the_controller_generation_rose_by_two():
    c, k = make()
    r = run_e2(k, c)
    assert r["result"] == "PASS" and r["eg3"]["generation_changes"] == []


def test_compare_allows_exactly_two_on_the_controller_only():
    a = snap(generations=[f"{CTL}:1", "x:1"])
    assert d.compare_snapshots(a, snap(generations=[f"{CTL}:3", "x:1"]), 2)["result"] == "PASS"
    assert d.compare_snapshots(a, a, 2)["result"] == "PASS"  # no rise is no change, not a collateral change
    for gen in (2, 4, 5):  # one short, one extra, many extra
        assert d.compare_snapshots(a, snap(generations=[f"{CTL}:{gen}", "x:1"]), 2)["result"] == "FAIL", gen
    assert d.compare_snapshots(a, snap(generations=[f"{CTL}:3", "x:2"]), 2)["result"] == "FAIL"  # other object too
    assert d.compare_snapshots(a, snap(generations=["x:1"]), 2)["result"] == "FAIL"  # controller entry vanished
    assert d.compare_snapshots(a, snap(generations=[f"{CTL}:3", f"{CTL}:3", "x:1"]), 2)["result"] == "FAIL"


def test_compare_still_rejects_the_controller_bump_when_no_allowance_is_given():
    a = snap(generations=[f"{CTL}:1"])
    assert d.compare_snapshots(a, snap(generations=[f"{CTL}:3"]))["result"] == "FAIL"  # E1 and default
    assert d.compare_snapshots(a, snap(generations=[f"{CTL}:3"]), 0)["result"] == "FAIL"


def test_allowance_does_not_cover_look_alike_objects():
    a = snap(generations=["StatefulSet/argocd/argocd-application-controller-2:1"])
    b = snap(generations=["StatefulSet/argocd/argocd-application-controller-2:3"])
    assert d.compare_snapshots(a, b, 2)["result"] == "FAIL"
    a = snap(generations=["Deployment/argocd/argocd-application-controller:1"])
    b = snap(generations=["Deployment/argocd/argocd-application-controller:3"])
    assert d.compare_snapshots(a, b, 2)["result"] == "FAIL"


def test_e2_fails_when_the_controller_generation_rose_more_than_two():
    c, k = make(sts_extra_bumps=1)  # something else edited the StatefulSet spec during the window
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and r["eg3"]["generation_changes"]


def test_e2_still_fails_on_another_workload_change():
    c, k = make(mutate_on_scale=True)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and r["eg3"]["generation_changes"]


def test_e1_does_not_get_the_allowance():
    c, k = make()
    r = run_e1(k, c)
    assert r["eg3"]["generation_changes"] == []  # a pod delete does not change the StatefulSet generation


def test_allowance_rejects_a_missing_generation_and_a_colon_in_the_name():
    a = snap(generations=[f"{CTL}:1"])
    assert d.compare_snapshots(a, snap(generations=[f"{CTL}:None"]), 2)["result"] == "FAIL"
    a = snap(generations=["StatefulSet/argocd/argocd-application-controller:x:1"])
    assert d.compare_snapshots(a, snap(generations=["StatefulSet/argocd/argocd-application-controller:x:3"]), 2)["result"] == "FAIL"


def test_e2_scale0_failure_shows_no_generation_change_and_fails():
    c, k = make(fail_scale0=True)
    r = run_e2(k, c)
    assert r["result"] == "FAIL" and r["eg3"]["generation_changes"] == []
