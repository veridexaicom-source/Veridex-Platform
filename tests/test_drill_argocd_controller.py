import datetime
import importlib.util
import json
import pathlib

import pytest

spec = importlib.util.spec_from_file_location(
    "drill", pathlib.Path(__file__).resolve().parents[1] / "scripts" / "drill-argocd-controller.py")
d = importlib.util.module_from_spec(spec)
spec.loader.exec_module(d)

UTC = datetime.timezone.utc
T0 = datetime.datetime(2026, 10, 9, 12, 0, 0, tzinfo=UTC)
MAIN = "f" * 40
REAL_CLOCK = d.Clock
DRIFT = ("configmap", "drill-target")


def iso(t):
    return t.strftime("%Y-%m-%dT%H:%M:%SZ")


class FakeCluster:
    """Tiny simulation of the Argo CD control plane. Time moves only through sleep()."""

    def __init__(self, uid=d.EXPECTED_UID, fail_scale0=False, heal=True, ready_after=20, heal_after=10,
                 stuck_controller=False, mutate_workload_on_restart=False):
        self.now = T0
        self.uid = uid
        self.replicas = 1
        self.ctl_up_at = T0 - datetime.timedelta(hours=1)  # pod ready since
        self.ctl_down = False
        self.target_exists = True
        self.heal, self.ready_after, self.heal_after = heal, ready_after, heal_after
        self.fail_scale0, self.stuck = fail_scale0, stuck_controller
        self.mutate_workload = mutate_workload_on_restart
        self.deploy_gen = 1
        self.returned_at = None
        self.calls = []

    # clock
    def clock(self):
        return REAL_CLOCK(sleep=self.sleep, now=lambda: self.now)

    def sleep(self, s):
        self.now += datetime.timedelta(seconds=s)

    # state
    def controller_ready(self):
        if self.replicas == 0 or self.stuck and self.returned_at:
            return False
        return self.now >= self.ctl_up_at

    def reconciled_at(self):
        if not self.controller_ready():
            return iso(T0 - datetime.timedelta(hours=1))
        return iso(max(self.ctl_up_at, self.now - datetime.timedelta(seconds=1)))

    def healed(self):
        return self.heal and self.returned_at and self.now >= self.returned_at + datetime.timedelta(seconds=self.heal_after)

    def handle(self, argv):
        self.calls.append(argv)
        if argv[:2] == ["delete", "pod"]:
            self.ctl_up_at = self.now + datetime.timedelta(seconds=self.ready_after)
            self.returned_at = self.ctl_up_at
            if self.mutate_workload:
                self.deploy_gen += 1
            return 0, "", ""
        if argv[:2] == ["scale", "statefulset"]:
            n = int(argv[-1].split("=")[1])
            if n == 0:
                if self.fail_scale0:
                    return 1, "", "forbidden"
                self.replicas = 0
            elif self.replicas == 0:
                self.replicas = 1
                self.ctl_up_at = self.now + datetime.timedelta(seconds=self.ready_after)
                self.returned_at = self.ctl_up_at
            return 0, "", ""
        if argv[0] == "delete":
            self.target_exists = False
            return 0, "", ""
        if argv[:2] == ["get", "namespace"]:
            return 0, json.dumps({"metadata": {"uid": self.uid}}), ""
        if argv[:2] == ["get", "pod"] and argv[2] == d.CONTROLLER_POD:
            return 0, json.dumps(self._pod(d.CONTROLLER_POD, "argocd", "ctl", self.controller_ready())), ""
        if argv[:2] == ["get", "pods"]:
            items = [self._pod("echo", "veridex-policy-test", "u1", True),
                     self._pod("job-pod", "veridex-policy-test", "u2", True, owner="Job")]
            if self.replicas:
                items.append(self._pod(d.CONTROLLER_POD, "argocd", "ctl", self.controller_ready()))
            return 0, json.dumps({"items": items}), ""
        if argv[0] == "get" and argv[1] in ("deployments", "statefulsets", "daemonsets"):
            items = []
            if argv[1] == "deployments":
                items = [{"kind": "Deployment", "metadata": {"namespace": "x", "name": "web", "generation": self.deploy_gen}}]
            return 0, json.dumps({"items": items}), ""
        if argv[:2] == ["get", "statefulset"]:
            return 0, json.dumps({"spec": {"replicas": self.replicas, "serviceName": "c"}}), ""
        if argv[:2] == ["get", "applications.argoproj.io"]:
            return 0, json.dumps({"items": [self._app(i) for i in range(d.EXPECTED_APPS)]}), ""
        if argv[0] == "get" and argv[1] == DRIFT[0]:
            exists = self.target_exists or self.healed()
            if self.healed():
                self.target_exists = True
            return (0, json.dumps({"metadata": {"name": DRIFT[1], "annotations": {
                "argocd.argoproj.io/tracking-id": "policy-test:/ConfigMap:ns/drill-target"}}}), "") if exists else (1, "", "NotFound")
        raise AssertionError(f"fake cluster: unhandled {argv}")

    def _pod(self, name, ns, uid, ready, owner=None):
        meta = {"name": name, "namespace": ns, "uid": uid}
        if owner:
            meta["ownerReferences"] = [{"kind": owner}]
        return {"metadata": meta, "spec": {"nodeName": "veridex-agent-1"},
                "status": {"conditions": [{"type": "Ready", "status": "True" if ready else "False"}]}}

    def _app(self, i):
        finished = iso(self.returned_at + datetime.timedelta(seconds=self.heal_after)) if self.returned_at else iso(T0 - datetime.timedelta(days=1))
        return {"metadata": {"name": f"app-{i}" if i else "policy-test"},
                "status": {"sync": {"status": "Synced", "revision": MAIN}, "health": {"status": "Healthy"},
                           "reconciledAt": self.reconciled_at(),
                           "operationState": {"phase": "Succeeded", "finishedAt": finished,
                                              "operation": {"initiatedBy": {"automated": True}}}}}


class FakeKube(d.Kube):
    def __init__(self, cluster, breakglass="/dev/null", drift=DRIFT):
        super().__init__("ctx", breakglass, drift)
        self.cluster = cluster

    def _run(self, cmd):
        argv = [a for a in cmd[1:]]
        if argv[0] in ("--context", "--kubeconfig"):
            argv = argv[2:]
        return self.cluster.handle(argv)


def make(**kw):
    c = FakeCluster(**kw)
    return c, FakeKube(c)


# ---------------------------------------------------------------- guards

@pytest.mark.parametrize("args", [
    ("delete", "pod", "other-pod", "-n", "argocd"),
    ("delete", "pod", d.CONTROLLER_POD, "-n", "kube-system"),
    ("scale", "statefulset", d.CONTROLLER_STS, "-n", "argocd", "--replicas=2"),
    ("scale", "deployment", "argocd-server", "-n", "argocd", "--replicas=0"),
    ("delete", "namespace", "veridex-policy-test"),
    ("delete", "configmap", "other", "-n", "veridex-policy-test"),
    ("delete", "configmap", "drill-target", "-n", "veridex-auth"),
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
    with pytest.raises(d.Refused):  # a drift target is only allowed when declared
        d.check_mutation(("delete", "configmap", "drill-target", "-n", "veridex-policy-test"), None)


@pytest.mark.parametrize("args", [
    ("get", "secrets", "-n", "argocd"), ("get", "secret/x", "-n", "argocd"), ("get", "pods,secrets", "-A"),
    ("get", "pods", "--as=admin"), ("get", "pods", "--as", "admin"), ("get", "--raw", "/api"),
    ("get", "pods", "--token=x"), ("get", "pods", "--kubeconfig=/x"), ("delete", "pod", "x"),
    ("logs", "x"), ("apply", "-f", "x"),
])
def test_read_guard_refuses(args):
    with pytest.raises(d.Refused):
        d.check_read(args)


@pytest.mark.parametrize("target", ["secret/x", "namespace/x", "pvc/x", "deployment/x", "application/x", "noslash",
                                    "configmap/", "configmap/a/b", "configmap/-x", "node/x", "role/x"])
def test_drift_target_refused(target):
    with pytest.raises(d.Refused):
        d.parse_drift_target(target)


def test_drift_target_allowed():
    assert d.parse_drift_target("ConfigMap/x") == ("configmap", "x")


def test_mutation_needs_breakglass():
    c = FakeCluster()
    with pytest.raises(d.Refused):
        FakeKube(c, breakglass=None).mutate("delete", "pod", d.CONTROLLER_POD, "-n", "argocd")
    assert c.calls == []


# ---------------------------------------------------------------- helpers

def test_compare_snapshots_flags_changes_and_main_move():
    a = {"main_sha": "a", "generations": ["x:1"], "pod_uids": ["p:1"]}
    assert d.compare_snapshots(a, dict(a))["result"] == "PASS"
    assert d.compare_snapshots(a, {**a, "generations": ["x:2"]})["result"] == "FAIL"
    assert d.compare_snapshots(a, {**a, "pod_uids": []})["result"] == "FAIL"
    assert d.compare_snapshots(a, {**a, "main_sha": "b"})["result"] == "INVALID"


def test_stable_pod_uids_skips_job_pods_and_controller():
    c = FakeCluster()
    uids = d.stable_pod_uids(json.loads(c.handle(["get", "pods", "-A"])[1]))
    assert uids == ["veridex-policy-test/echo:u1"]


def test_preflight_catches_each_precondition():
    c, k = make()
    snap = d.snapshot(k, MAIN)

    def run(**over):
        s = json.loads(json.dumps(snap))
        for key, val in over.items():
            s[key] = val
        return d.preflight_checks(s, d.EXPECTED_APPS, d.EXPECTED_UID, MAIN, True, "policy-test", "policy-test")

    assert all(v["pass"] for v in run().values())
    assert not run(controller_ready=False)["controller_ready"]["pass"]
    bad = json.loads(json.dumps(snap["apps"])); bad["app-1"]["sync"] = "OutOfSync"
    assert not run(apps=bad)["all_synced_healthy"]["pass"]
    bad = json.loads(json.dumps(snap["apps"])); bad["app-1"]["outOfSyncResources"] = 1
    assert not run(apps=bad)["nothing_out_of_sync"]["pass"]
    bad = json.loads(json.dumps(snap["apps"])); bad["app-1"]["opRunning"] = True
    assert not run(apps=bad)["no_operation_running"]["pass"]
    assert not d.preflight_checks(snap, d.EXPECTED_APPS, "wrong", MAIN, True, "policy-test", "policy-test")["target_uid"]["pass"]
    assert not d.preflight_checks(snap, d.EXPECTED_APPS, d.EXPECTED_UID, "0" * 40, True, "policy-test", "policy-test")["one_revision_equal_main"]["pass"]
    assert not d.preflight_checks(snap, d.EXPECTED_APPS, d.EXPECTED_UID, MAIN, True, "other-app", "policy-test")["drift_target_tracked"]["pass"]
    assert not d.preflight_checks(snap, d.EXPECTED_APPS, d.EXPECTED_UID, MAIN, False, None, "policy-test")["drift_target_present"]["pass"]


# ---------------------------------------------------------------- experiments

def test_e1_passes_on_healthy_recovery():
    c, k = make()
    r = d.run_e1(k, c.clock(), lambda: MAIN)
    assert r["result"] == "PASS" and r["ready"] and r["reconciled"]
    assert k.mutations == ["delete pod argocd-application-controller-0 -n argocd"]


def test_e1_fails_when_controller_is_slow():
    c, k = make(ready_after=400)
    assert d.run_e1(k, c.clock(), lambda: MAIN)["result"] == "FAIL"


def test_e1_fails_on_collateral_change():
    c, k = make(mutate_workload_on_restart=True)
    r = d.run_e1(k, c.clock(), lambda: MAIN)
    assert r["result"] == "FAIL" and r["eg3"]["generation_changes"]


def test_e1_invalid_when_main_moves():
    c, k = make()
    shas = iter([MAIN, "1" * 40, "1" * 40, "1" * 40])
    r = d.run_e1(k, c.clock(), lambda: next(shas, "1" * 40))
    assert r["result"] == "INVALID"


def test_e2_passes_and_restores():
    c, k = make()
    r = d.run_e2(k, c.clock(), lambda: MAIN, "policy-test")
    assert r["result"] == "PASS", r
    assert r["outage_s"] <= d.OUTAGE_CAP_S and c.replicas == 1 and r["repair_by_automation"]
    assert k.mutations[0].endswith("--replicas=0") and k.mutations[-1].endswith("--replicas=1")


def test_e2_restores_replicas_when_drift_delete_fails():
    c, k = make()
    orig = c.handle
    c.handle = lambda argv: (1, "", "boom") if argv[0] == "delete" else orig(argv)
    r = d.run_e2(k, c.clock(), lambda: MAIN, "policy-test")
    assert r["result"] == "FAIL" and r["restored"] and c.replicas == 1


def test_e2_restores_replicas_on_unexpected_exception():
    c, k = make()
    orig = c.handle

    def boom(argv):
        if argv[0] == "delete":
            raise OSError("network down")
        return orig(argv)

    c.handle = boom
    r = d.run_e2(k, c.clock(), lambda: MAIN, "policy-test")
    assert r["restored"] and c.replicas == 1 and "OSError" in r["reason"]


def test_e2_scale_to_zero_failure_still_runs_restore_and_fails():
    c, k = make(fail_scale0=True)
    r = d.run_e2(k, c.clock(), lambda: MAIN, "policy-test")
    assert r["result"] == "FAIL" and r["restored"]
    assert not any(a[:2] == ["delete", "configmap"] for a in c.calls)


def test_e2_fails_when_drift_is_not_repaired():
    c, k = make(heal=False)
    r = d.run_e2(k, c.clock(), lambda: MAIN, "policy-test")
    assert r["result"] == "FAIL" and not r["drift_repaired"]


def test_e2_dwell_is_capped_below_outage_limit():
    c, k = make()
    r = d.run_e2(k, c.clock(), lambda: MAIN, "policy-test", dwell_s=10_000)
    assert r["outage_s"] <= d.OUTAGE_CAP_S


def test_restore_is_idempotent():
    c, k = make()
    assert d.restore_controller(k) and d.restore_controller(k) and c.replicas == 1


def test_end_state_detects_spec_change_and_wrong_replicas():
    c, k = make()
    snap = d.snapshot(k, MAIN)
    assert d.end_state(k, snap, lambda: MAIN)["result"] == "PASS"
    c.replicas = 0
    assert d.end_state(k, snap, lambda: MAIN)["result"] == "FAIL"


# ---------------------------------------------------------------- CLI and evidence

def test_e1_cli_refuses_without_authorization(capsys):
    assert d.main(["e1", "--context", "x", "--drift-target", "configmap/a", "--drift-app", "p"]) == 2


def test_cli_refuses_forbidden_drift_target():
    assert d.main(["preflight", "--context", "x", "--drift-target", "secret/a", "--drift-app", "p"]) == 2


def test_evidence_never_overwrites(tmp_path, monkeypatch):
    fixed = datetime.datetime(2026, 10, 9, 12, 0, 0, tzinfo=UTC)
    monkeypatch.setattr(d, "utc_now", lambda: fixed)
    out = d.write_evidence(tmp_path, {"a.json": {"x": 1}})
    sums = json.loads((out / "SHA256SUMS.json").read_text())
    assert sums["a.json"] == __import__("hashlib").sha256((out / "a.json").read_bytes()).hexdigest()
    with pytest.raises(SystemExit):
        d.write_evidence(tmp_path, {"a.json": {"x": 1}})


def _patch_cli(monkeypatch, cluster, tmp_path):
    monkeypatch.setattr(d, "Kube", lambda ctx, bg, drift: FakeKube(cluster, bg, drift))
    monkeypatch.setattr(d, "git_main_sha", lambda: MAIN)
    monkeypatch.setattr(d, "REPO", tmp_path)
    monkeypatch.setattr(d, "Clock", lambda: cluster.clock())  # never sleep for real, even under a mutation


def test_cli_exits_2_on_wrong_uid_and_changes_nothing(monkeypatch, tmp_path):
    c = FakeCluster(uid="not-ours")
    _patch_cli(monkeypatch, c, tmp_path)
    rc = d.main(["e2", "--context", "x", "--drift-target", "configmap/drill-target", "--drift-app", "policy-test",
                 "--authorization", "REF", "--breakglass-kubeconfig", "/x"])
    assert rc == 2 and not any(a[0] in ("delete", "scale") for a in c.calls)
    assert not (tmp_path / d.DEFAULT_OUT).exists()


def test_cli_failed_preflight_changes_nothing(monkeypatch, tmp_path):
    c = FakeCluster()
    c.target_exists = False  # drift target absent: EG1 fails
    _patch_cli(monkeypatch, c, tmp_path)
    rc = d.main(["e1", "--context", "x", "--drift-target", "configmap/drill-target", "--drift-app", "policy-test",
                 "--authorization", "REF", "--breakglass-kubeconfig", "/x"])
    assert rc == 1 and not any(a[0] in ("delete", "scale") for a in c.calls)
    assert list((tmp_path / d.DEFAULT_OUT).glob("drill-*/preflight.json"))


def test_cli_preflight_command_never_mutates(monkeypatch, tmp_path):
    c = FakeCluster()
    _patch_cli(monkeypatch, c, tmp_path)
    rc = d.main(["preflight", "--context", "x", "--drift-target", "configmap/drill-target", "--drift-app", "policy-test"])
    assert rc == 0 and not any(a[0] in ("delete", "scale") for a in c.calls)


def test_cli_e1_end_to_end_passes(monkeypatch, tmp_path):
    c = FakeCluster()
    _patch_cli(monkeypatch, c, tmp_path)
    rc = d.main(["e1", "--context", "x", "--drift-target", "configmap/drill-target", "--drift-app", "policy-test",
                 "--authorization", "REF", "--breakglass-kubeconfig", "/x"])
    assert rc == 0
