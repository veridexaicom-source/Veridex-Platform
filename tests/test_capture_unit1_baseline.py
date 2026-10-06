import importlib.util
import json
import pathlib
import subprocess

import pytest

spec = importlib.util.spec_from_file_location(
    "cap1", pathlib.Path(__file__).resolve().parents[1] / "scripts" / "capture-unit1-baseline.py")
cap = importlib.util.module_from_spec(spec)
spec.loader.exec_module(cap)


# ---------------------------------------------------------------- read-only guard

@pytest.mark.parametrize("args", [
    ("delete", "ns", "x"),
    ("apply", "-f", "x.yaml"),
    ("get", "secrets", "-A"),
    ("get", "secret/db-creds", "-n", "x"),
    ("get", "Secrets.v1"),
    ("get", "pods,secrets", "-A"),
    ("get", "cm", "-n", "x"),
    ("get", "configmaps", "-A"),
    ("get", "pods", "--as=admin"),
    ("get", "pods", "--as", "admin"),
    ("get", "pods", "--token", "t"),
    ("get", "--raw", "/api/v1/secrets"),
    ("get", "pods", "--kubeconfig=/tmp/x"),
    ("config", "view", "--raw"),
    ("config", "use-context", "other"),
    ("config",),
    (),
])
def test_guard_refuses(args):
    with pytest.raises(SystemExit):
        cap.check_args(args)


@pytest.mark.parametrize("args", [
    ("get", "nodes", "-o", "json"),
    ("get", "applications.argoproj.io", "-A", "-o", "json"),
    ("get", cap.WORKLOAD_KINDS, "-A", "-o", "json"),
    ("version", "-o", "json"),
    ("config", "current-context"),
])
def test_guard_allows_reads(args):
    cap.check_args(args)


def test_self_test_passes():
    assert cap.self_test() == 0


def test_context_mismatch_aborts_and_writes_nothing(tmp_path, monkeypatch):
    def fake_run(cmd, **kw):
        return subprocess.CompletedProcess(cmd, 0, stdout="not-the-cluster-uid", stderr="")
    monkeypatch.setattr(cap.subprocess, "run", fake_run)
    assert cap.main(["--out", str(tmp_path)]) == 2
    assert list(tmp_path.iterdir()) == []


def test_unreachable_cluster_aborts(tmp_path, monkeypatch):
    def fake_run(cmd, **kw):
        return subprocess.CompletedProcess(cmd, 1, stdout="", stderr="connection refused")
    monkeypatch.setattr(cap.subprocess, "run", fake_run)
    assert cap.main(["--out", str(tmp_path)]) == 2
    assert list(tmp_path.iterdir()) == []


# ---------------------------------------------------------------- summarisers

def test_nodes_summary():
    doc = {"items": [{
        "metadata": {"name": "veridex-server-1",
                     "labels": {"node-role.kubernetes.io/control-plane": "true",
                                "node-role.kubernetes.io/etcd": "true", "other": "x"}},
        "spec": {"taints": [{"key": "node.cloudprovider.kubernetes.io/uninitialized",
                             "effect": "NoSchedule"}]},
        "status": {"conditions": [{"type": "Ready", "status": "True"}],
                   "nodeInfo": {"kubeletVersion": "v1.33.4+k3s1", "osImage": "Ubuntu",
                                "containerRuntimeVersion": "containerd://2"}}}]}
    (row,) = cap.summarise_nodes(doc)
    assert row["roles"] == ["control-plane", "etcd"]
    assert row["ready"] is True
    assert row["taints"] == ["node.cloudprovider.kubernetes.io/uninitialized:NoSchedule"]


def test_not_ready_node_is_reported():
    doc = {"items": [{"metadata": {"name": "n"}, "status": {
        "conditions": [{"type": "Ready", "status": "Unknown"}]}}]}
    assert cap.summarise_nodes(doc)[0]["ready"] is False


def test_storageclass_default_flag():
    doc = {"items": [
        {"metadata": {"name": "longhorn", "annotations": {
            "storageclass.kubernetes.io/is-default-class": "true"}}, "provisioner": "driver.longhorn.io"},
        {"metadata": {"name": "other"}, "provisioner": "x"}]}
    rows = {r["name"]: r for r in cap.summarise_storageclasses(doc)}
    assert rows["longhorn"]["default"] and not rows["other"]["default"]


def test_applications_single_and_multi_source():
    doc = {"items": [
        {"metadata": {"name": "b", "namespace": "argocd"},
         "spec": {"project": "p", "source": {"repoURL": "r", "path": "x", "targetRevision": "main"},
                  "destination": {"namespace": "d"}},
         "status": {"sync": {"status": "Synced", "revision": "abc"}, "health": {"status": "Healthy"}}},
        {"metadata": {"name": "a", "namespace": "argocd"},
         "spec": {"sources": [{"repoURL": "r2", "chart": "c"}]}, "status": {}}]}
    rows = cap.summarise_applications(doc)
    assert [r["name"] for r in rows] == ["a", "b"]
    assert rows[0]["path"] == "c" and rows[0]["sync"] is None
    assert rows[1]["health"] == "Healthy" and rows[1]["revision"] == "abc"


def test_workloads_kinds_and_digest_flag():
    pinned = "ghcr.io/x/y@sha256:" + "a" * 64
    doc = {"items": [
        {"kind": "Deployment", "metadata": {"name": "d", "namespace": "n"},
         "spec": {"replicas": 2, "template": {"spec": {
             "initContainers": [{"image": pinned}], "containers": [{"image": pinned}]}}},
         "status": {"readyReplicas": 1}},
        {"kind": "DaemonSet", "metadata": {"name": "ds", "namespace": "n"},
         "spec": {"template": {"spec": {"containers": [{"image": "busybox:1.36"}]}}},
         "status": {"desiredNumberScheduled": 5, "numberReady": 5}},
        {"kind": "CronJob", "metadata": {"name": "cj", "namespace": "n"},
         "spec": {"jobTemplate": {"spec": {"template": {"spec": {
             "containers": [{"image": pinned}]}}}}}},
        {"kind": "StatefulSet", "metadata": {"name": "s", "namespace": "n"},
         "spec": {"replicas": 1, "template": {"spec": {"containers": [{"image": pinned}]}}},
         "status": {}}]}
    rows = {r["name"]: r for r in cap.summarise_workloads(doc)}
    assert rows["d"]["desired"] == 2 and rows["d"]["ready"] == 1 and rows["d"]["images"] == [pinned]
    assert rows["d"]["allImagesDigestPinned"] is True
    assert rows["ds"]["desired"] == 5 and rows["ds"]["allImagesDigestPinned"] is False
    assert rows["cj"]["desired"] is None and rows["cj"]["images"] == [pinned]
    assert rows["s"]["ready"] == 0


def test_verdict_fails_on_any_error():
    assert cap.verdict({"a.json": "x"}, {})["result"] == "PASS"
    assert cap.verdict({"a.json": "x"}, {"crds": "boom"})["result"] == "FAIL"


# ---------------------------------------------------------------- end to end with a fake kubectl

def test_full_capture_with_fake_kubectl(tmp_path, monkeypatch):
    replies = {
        ("config", "current-context"): "veridex-netcup\n",
        ("get", "namespace", "kube-system"): cap.EXPECTED_UID,
        ("version",): json.dumps({"serverVersion": {"gitVersion": "v1.33.4+k3s1"}}),
        ("get", "nodes"): json.dumps({"items": []}),
        ("get", "namespaces"): json.dumps({"items": []}),
        ("get", "customresourcedefinitions"): json.dumps({"items": []}),
        ("get", "storageclasses"): json.dumps({"items": []}),
        ("get", "applications.argoproj.io"): json.dumps({"items": []}),
        ("get", cap.WORKLOAD_KINDS): json.dumps({"items": []}),
    }
    seen = []

    def fake_run(cmd, **kw):
        if cmd[0] == "git":
            return subprocess.CompletedProcess(cmd, 0, stdout="", stderr="")
        seen.append(tuple(cmd[1:]))
        args = tuple(cmd[3:]) if cmd[1] == "--context" else tuple(cmd[1:])
        for key, out in replies.items():
            if args[:len(key)] == key:
                return subprocess.CompletedProcess(cmd, 0, stdout=out, stderr="")
        return subprocess.CompletedProcess(cmd, 1, stdout="", stderr="unexpected")
    monkeypatch.setattr(cap.subprocess, "run", fake_run)

    assert cap.main(["--out", str(tmp_path)]) == 0
    (run,) = list(tmp_path.iterdir())
    names = sorted(p.name for p in run.iterdir())
    assert names == sorted(["identity.json", "version.json", "nodes.json", "namespaces.json",
                            "crds.json", "storageclasses.json", "argocd-applications.json",
                            "workloads.json", "verdict.json"])
    v = json.loads((run / "verdict.json").read_text())
    assert v["result"] == "PASS" and len(v["files_sha256"]) == 8
    # every recorded hash matches the bytes on disk (no newline translation)
    import hashlib
    for name, digest in v["files_sha256"].items():
        data = (run / name).read_bytes()
        assert b"\r" not in data
        assert hashlib.sha256(data).hexdigest() == digest
    assert json.loads((run / "version.json").read_text())["k3s"] == "v1.33.4+k3s1"
    # the context is resolved once, then pinned on every later call
    assert seen[0] == ("config", "current-context")
    assert all(a[:2] == ("--context", "veridex-netcup") for a in seen[1:])
    assert all(a[2] in cap.READ_VERBS for a in seen[1:])
    assert json.loads((run / "identity.json").read_text())["context"] == "veridex-netcup"


def test_capture_failure_is_recorded_not_hidden(tmp_path, monkeypatch):
    def fake_run(cmd, **kw):
        if cmd[0] == "git":
            return subprocess.CompletedProcess(cmd, 0, stdout="", stderr="")
        args = tuple(cmd[3:]) if cmd[1] == "--context" else tuple(cmd[1:])
        if args == ("config", "current-context"):
            return subprocess.CompletedProcess(cmd, 0, stdout="ctx", stderr="")
        if args[:3] == ("get", "namespace", "kube-system"):
            return subprocess.CompletedProcess(cmd, 0, stdout=cap.EXPECTED_UID, stderr="")
        if args[:2] == ("get", "customresourcedefinitions"):
            return subprocess.CompletedProcess(cmd, 1, stdout="", stderr="forbidden")
        if args[0] == "version":
            return subprocess.CompletedProcess(cmd, 0, stdout="{}", stderr="")
        return subprocess.CompletedProcess(cmd, 0, stdout='{"items": []}', stderr="")
    monkeypatch.setattr(cap.subprocess, "run", fake_run)

    assert cap.main(["--out", str(tmp_path)]) == 1
    (run,) = list(tmp_path.iterdir())
    v = json.loads((run / "verdict.json").read_text())
    assert v["result"] == "FAIL" and "forbidden" in v["errors"]["crds"]
    assert not (run / "crds.json").exists()


def test_existing_evidence_dir_is_never_overwritten(tmp_path, monkeypatch):
    fixed = cap.datetime.datetime(2026, 10, 5, 12, 0, 0, tzinfo=cap.datetime.timezone.utc)

    class FrozenDT(cap.datetime.datetime):
        @classmethod
        def now(cls, tz=None):
            return fixed
    monkeypatch.setattr(cap.datetime, "datetime", FrozenDT)
    existing = tmp_path / "20261005T120000Z"
    existing.mkdir()
    (existing / "verdict.json").write_text("original")

    def fake_run(cmd, **kw):
        if cmd[0] == "git":
            return subprocess.CompletedProcess(cmd, 0, stdout="", stderr="")
        out = "ctx" if "current-context" in cmd else cap.EXPECTED_UID
        return subprocess.CompletedProcess(cmd, 0, stdout=out, stderr="")
    monkeypatch.setattr(cap.subprocess, "run", fake_run)
    assert cap.main(["--out", str(tmp_path)]) == 3
    assert (existing / "verdict.json").read_text() == "original"
    assert [p.name for p in existing.iterdir()] == ["verdict.json"]


def test_kubectl_timeout_aborts_cleanly(tmp_path, monkeypatch):
    def fake_run(cmd, **kw):
        raise subprocess.TimeoutExpired(cmd, 120)
    monkeypatch.setattr(cap.subprocess, "run", fake_run)
    assert cap.main(["--out", str(tmp_path), "--context", "c"]) == 2
    assert list(tmp_path.iterdir()) == []


def test_explicit_context_skips_resolution(monkeypatch, tmp_path):
    seen = []

    def fake_run(cmd, **kw):
        seen.append(cmd)
        return subprocess.CompletedProcess(cmd, 0, stdout="wrong-uid", stderr="")
    monkeypatch.setattr(cap.subprocess, "run", fake_run)
    assert cap.main(["--out", str(tmp_path), "--context", "veridex-netcup"]) == 2
    assert all("current-context" not in c for c in seen)
    assert seen[0][:3] == ["kubectl", "--context", "veridex-netcup"]


def test_mixed_pinned_and_mutable_images_is_not_pinned():
    pinned = "ghcr.io/x/y@sha256:" + "b" * 64
    doc = {"items": [{"kind": "Deployment", "metadata": {"name": "m", "namespace": "n"},
                      "spec": {"replicas": 1, "template": {"spec": {
                          "initContainers": [{"image": "migrate:latest"}],
                          "containers": [{"image": pinned}]}}},
                      "status": {"readyReplicas": 1}}]}
    assert cap.summarise_workloads(doc)[0]["allImagesDigestPinned"] is False
