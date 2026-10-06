import copy
import datetime
import hashlib
import importlib.util
import json
import pathlib
import subprocess

import pytest

spec = importlib.util.spec_from_file_location(
    "cap89", pathlib.Path(__file__).resolve().parents[1] / "scripts" / "capture-units-8-9-hubble.py")
cap = importlib.util.module_from_spec(spec)
spec.loader.exec_module(cap)

UTC = datetime.timezone.utc
NOW = datetime.datetime(2026, 10, 6, 14, 0, 0, tzinfo=UTC)
NODES = ["veridex-agent-1", "veridex-agent-2", "veridex-server-1", "veridex-server-2", "veridex-server-3"]


def ts(minutes_ago):
    return (NOW - datetime.timedelta(minutes=minutes_ago)).strftime("%Y-%m-%dT%H:%M:%SZ")


def pod(name, node, ready=True, terminated_minutes_ago=None, restarts=0):
    last = {}
    if terminated_minutes_ago is not None:
        last = {"terminated": {"finishedAt": ts(terminated_minutes_ago)}}
    return {"metadata": {"name": name}, "spec": {"nodeName": node},
            "status": {"conditions": [{"type": "Ready", "status": "True" if ready else "False"}],
                       "containerStatuses": [{"name": "c", "ready": ready,
                                              "restartCount": restarts, "lastState": last}]}}


def ds(n):
    return {"spec": {"selector": {"matchLabels": {"k8s-app": "x"}}},
            "status": {"desiredNumberScheduled": n, "numberReady": n}}


def slices(nodes, ready=True):
    return {"items": [{"endpoints": [{"nodeName": n, "conditions": {"ready": ready}} for n in nodes]}]}


def job(name="policy-test-hubble-1", minutes_ago=3, ok=True):
    cond = "Complete" if ok else "Failed"
    status = {"conditions": [{"type": cond, "status": "True"}], "startTime": ts(minutes_ago + 3)}
    if ok:
        status.update(completionTime=ts(minutes_ago), succeeded=1)
    return {"metadata": {"name": name}, "status": status}


GOOD_LOG = "\n".join([
    json.dumps({"flow": {"verdict": "FORWARDED", "node_name": "veridex-agent-1"}}),
    json.dumps({"flow": {"verdict": "DROPPED", "node_name": "veridex-agent-2",
                         "drop_reason_desc": "POLICY_DENIED"}}),
    "diagnostic: unfiltered POLICY_DENIED drops in the last 3m: 2",
    cap.PASS_MARKER,
])


def good():
    return {
        "node_names": list(NODES),
        "cilium_ds": ds(5), "cilium_pods": {"items": [pod(f"c{i}", n) for i, n in enumerate(NODES)]},
        "envoy_ds": ds(5), "envoy_pods": {"items": [pod(f"e{i}", n) for i, n in enumerate(NODES)]},
        "peer_slices": slices(NODES),
        "relay_deploy": {"spec": {"replicas": 1, "selector": {"matchLabels": {"k8s-app": "hubble-relay"}}},
                         "status": {"readyReplicas": 1}},
        "relay_pods": {"items": [pod("relay", "veridex-agent-1", terminated_minutes_ago=600, restarts=3)]},
        "relay_slices": slices(["veridex-agent-1"]),
        "hubble_job": job(), "hubble_log": GOOD_LOG,
    }


def result(data):
    checks = cap.evaluate(data, NOW)
    return checks, cap.verdict(checks, {}, {})


def test_good_cluster_passes_both_units():
    checks, v = result(good())
    assert v["result"] == "PASS" and v["unit8"] == "PASS" and v["unit9"] == "PASS"
    assert len(checks) == 7
    flow = checks["U8-4 flow visibility through hubble-relay"]
    assert flow["flow_nodes"] == ["veridex-agent-1", "veridex-agent-2"]
    assert flow["verdicts"] == {"DROPPED": 1, "FORWARDED": 1}


# ---------------------------------------------------------------- each check fails on its own

def mutate(fn):
    d = copy.deepcopy(good())
    fn(d)
    return result(d)


@pytest.mark.parametrize("label,fn,check,unit", [
    ("envoy missing on a node",
     lambda d: d["envoy_pods"]["items"].pop(), "U8-2 cilium-envoy on every node", "unit8"),
    ("envoy not ready on a node",
     lambda d: d["envoy_pods"]["items"][0]["status"]["conditions"][0].update(status="False"),
     "U8-2 cilium-envoy on every node", "unit8"),
    ("agent DaemonSet short of nodes",
     lambda d: d["cilium_ds"]["status"].update(numberReady=4), "U8-1 cilium agent on every node", "unit8"),
    ("extra node with no agent",
     lambda d: d["node_names"].append("veridex-agent-3"), "U8-1 cilium agent on every node", "unit8"),
    ("hubble-peer missing a node",
     lambda d: d.update(peer_slices=slices(NODES[:4])), "U8-3 hubble-peer ready on every node", "unit8"),
    ("hubble-peer five endpoints but one node missing",
     lambda d: d.update(peer_slices=slices(NODES[:4] + [NODES[0]])),
     "U8-3 hubble-peer ready on every node", "unit8"),
    ("hubble-peer endpoints not ready",
     lambda d: d.update(peer_slices=slices(NODES, ready=False)),
     "U8-3 hubble-peer ready on every node", "unit8"),
    ("hubble job failed",
     lambda d: d.update(hubble_job=job(ok=False)), "U8-4 flow visibility through hubble-relay", "unit8"),
    ("hubble job stale",
     lambda d: d.update(hubble_job=job(minutes_ago=40)), "U8-4 flow visibility through hubble-relay", "unit8"),
    ("no hubble job",
     lambda d: d.update(hubble_job=None), "U8-4 flow visibility through hubble-relay", "unit8"),
    ("log has no pass marker",
     lambda d: d.update(hubble_log=GOOD_LOG.replace(cap.PASS_MARKER, "")),
     "U8-4 flow visibility through hubble-relay", "unit8"),
    ("marker only inside other text",
     lambda d: d.update(hubble_log=GOOD_LOG.replace(cap.PASS_MARKER, "not " + cap.PASS_MARKER)),
     "U8-4 flow visibility through hubble-relay", "unit8"),
    ("no DROPPED flow",
     lambda d: d.update(hubble_log="\n".join(l for l in GOOD_LOG.splitlines() if "DROPPED" not in l)),
     "U8-4 flow visibility through hubble-relay", "unit8"),
    ("relay not ready",
     lambda d: d["relay_deploy"]["status"].update(readyReplicas=0), "U9-1 hubble-relay replicas ready", "unit9"),
    ("relay scaled to zero",
     lambda d: (d["relay_deploy"]["spec"].update(replicas=0), d["relay_deploy"]["status"].update(readyReplicas=0)),
     "U9-1 hubble-relay replicas ready", "unit9"),
    ("relay endpoint not ready",
     lambda d: d.update(relay_slices=slices(["veridex-agent-1"], ready=False)),
     "U9-2 hubble-relay ready endpoint", "unit9"),
    ("relay has no endpoints",
     lambda d: d.update(relay_slices={"items": []}), "U9-2 hubble-relay ready endpoint", "unit9"),
    ("relay restarted 10 minutes ago",
     lambda d: d.update(relay_pods={"items": [pod("relay", "n", terminated_minutes_ago=10)]}),
     "U9-3 hubble-relay not crash-looping", "unit9"),
    ("relay container not ready",
     lambda d: d.update(relay_pods={"items": [pod("relay", "n", ready=False)]}),
     "U9-3 hubble-relay not crash-looping", "unit9"),
    ("no relay pods",
     lambda d: d.update(relay_pods={"items": []}), "U9-3 hubble-relay not crash-looping", "unit9"),
])
def test_each_failure_is_caught(label, fn, check, unit):
    checks, v = mutate(fn)
    assert checks[check]["pass"] is False, label
    assert v[unit] == "FAIL" and v["result"] == "FAIL", label


def test_newest_finished_job_wins_over_older_success():
    older_ok = job("j-old", minutes_ago=8, ok=True)
    newer_fail = job("j-new", minutes_ago=3, ok=False)
    running = {"metadata": {"name": "j-running"}, "status": {"active": 1, "startTime": ts(1)}}
    picked = cap.latest_finished_job({"items": [older_ok, newer_fail, running]})
    assert picked["metadata"]["name"] == "j-new"


def test_selector_refuses_match_expressions():
    with pytest.raises(ValueError):
        cap.selector_string({"spec": {"selector": {"matchExpressions": [{"key": "a"}]}}})
    with pytest.raises(ValueError):
        cap.selector_string({"spec": {"selector": {"matchLabels": {"a": "1"},
                                                   "matchExpressions": [{"key": "b"}]}}})
    with pytest.raises(ValueError):
        cap.selector_string({"spec": {"selector": {}}})
    assert cap.selector_string({"spec": {"selector": {"matchLabels": {"b": "2", "a": "1"}}}}) == "a=1,b=2"


def test_endpoint_addresses_are_not_kept():
    s = {"items": [{"endpoints": [{"addresses": ["10.2.0.11"], "nodeName": "n1",
                                   "conditions": {"ready": True}}]}]}
    assert "10.2.0.11" not in json.dumps(cap.endpointslice_summary(s))


def test_verdict_fails_on_capture_error_or_missing_checks():
    checks, _ = result(good())
    assert cap.verdict(checks, {}, {"capture": "boom"})["result"] == "FAIL"
    partial = dict(list(checks.items())[:6])
    assert cap.verdict(partial, {}, {})["result"] == "FAIL"
    assert cap.verdict({}, {}, {})["result"] == "FAIL"


# ---------------------------------------------------------------- guard and main

@pytest.mark.parametrize("args", [
    ("exec", "cilium-x", "--", "hubble", "observe"), ("port-forward", "svc/hubble-relay"),
    ("get", "secrets"), ("get", "secret/hubble-relay-client-certs"), ("get", "cm"),
    ("logs", "x", "--as=admin"), ("get", "--raw", "/api"), ("config", "view"), (),
])
def test_guard_refuses(args):
    with pytest.raises(SystemExit):
        cap.check_args(args)


def test_self_test_passes():
    assert cap.self_test() == 0


def test_identity_mismatch_writes_nothing(tmp_path, monkeypatch):
    monkeypatch.setattr(cap.subprocess, "run",
                        lambda cmd, **kw: subprocess.CompletedProcess(cmd, 0, stdout="other", stderr=""))
    assert cap.main(["--out", str(tmp_path), "--context", "c"]) == 2
    assert list(tmp_path.iterdir()) == []


def fake_cluster(data, monkeypatch, fail_on=None):
    """Answer the script's kubectl reads from a fixture."""
    job_doc = data["hubble_job"]

    def run(cmd, **kw):
        args = tuple(cmd[3:]) if cmd[1] == "--context" else tuple(cmd[1:])
        out = None
        if fail_on and fail_on in args:
            return subprocess.CompletedProcess(cmd, 1, stdout="", stderr="forbidden")
        if args[:3] == ("get", "namespace", "kube-system"):
            out = cap.EXPECTED_UID
        elif args[:2] == ("get", "nodes"):
            out = json.dumps({"items": [{"metadata": {"name": n}} for n in data["node_names"]]})
        elif args[:3] == ("get", "daemonset", "cilium"):
            out = json.dumps(data["cilium_ds"])
        elif args[:3] == ("get", "daemonset", "cilium-envoy"):
            out = json.dumps(data["envoy_ds"])
        elif args[:2] == ("get", "deployment"):
            out = json.dumps(data["relay_deploy"])
        elif args[:2] == ("get", "endpointslices"):
            out = json.dumps(data["peer_slices"] if "kubernetes.io/service-name=hubble-peer" in args
                             else data["relay_slices"])
        elif args[:2] == ("get", "jobs"):
            out = json.dumps({"items": [job_doc] if job_doc else []})
        elif args[:2] == ("get", "pods") and POLICY in args:
            out = json.dumps({"items": [{"metadata": {"name": "hubble-pod"}}]})
        elif args[:2] == ("get", "pods"):
            sel = args[args.index("-l") + 1]
            key = "relay_pods" if "hubble-relay" in sel else "envoy_pods" if "envoy" in sel else "cilium_pods"
            out = json.dumps(data[key])
        elif args[0] == "logs":
            out = data["hubble_log"]
        if out is None:
            return subprocess.CompletedProcess(cmd, 1, stdout="", stderr=f"unexpected {args}")
        return subprocess.CompletedProcess(cmd, 0, stdout=out, stderr="")
    monkeypatch.setattr(cap.subprocess, "run", run)


POLICY = cap.POLICY_NS


def frozen(monkeypatch):
    class FrozenDT(cap.datetime.datetime):
        @classmethod
        def now(cls, tz=None):
            return NOW
    monkeypatch.setattr(cap.datetime, "datetime", FrozenDT)


def test_full_run_passes_and_hashes_match(tmp_path, monkeypatch):
    d = good()
    d["envoy_ds"] = {"spec": {"selector": {"matchLabels": {"k8s-app": "cilium-envoy"}}},
                     "status": {"desiredNumberScheduled": 5, "numberReady": 5}}
    fake_cluster(d, monkeypatch)
    frozen(monkeypatch)
    assert cap.main(["--out", str(tmp_path), "--context", "veridex-netcup"]) == 0
    (run,) = list(tmp_path.iterdir())
    v = json.loads((run / "verdict.json").read_text())
    assert v["result"] == "PASS" and set(v["files_sha256"]) == {"identity.json", "checks.json"}
    for name, digest in v["files_sha256"].items():
        data = (run / name).read_bytes()
        assert b"\r" not in data and hashlib.sha256(data).hexdigest() == digest


def test_full_run_records_a_read_failure(tmp_path, monkeypatch):
    fake_cluster(good(), monkeypatch, fail_on="endpointslices")
    frozen(monkeypatch)
    assert cap.main(["--out", str(tmp_path), "--context", "c"]) == 1
    (run,) = list(tmp_path.iterdir())
    v = json.loads((run / "verdict.json").read_text())
    assert v["result"] == "FAIL" and "forbidden" in v["errors"]["capture"]


def test_existing_output_is_never_overwritten(tmp_path, monkeypatch):
    fake_cluster(good(), monkeypatch)
    frozen(monkeypatch)
    existing = tmp_path / NOW.strftime("%Y%m%dT%H%M%SZ")
    existing.mkdir()
    (existing / "verdict.json").write_text("original")
    assert cap.main(["--out", str(tmp_path), "--context", "c"]) == 3
    assert (existing / "verdict.json").read_text() == "original"


def test_clock_skew_tolerance_is_bounded():
    assert cap.job_result(job(minutes_ago=-1), NOW, 15)["recent"] is True
    assert cap.job_result(job(minutes_ago=-5), NOW, 15)["recent"] is False
    assert cap.job_result(job(minutes_ago=16), NOW, 15)["recent"] is False
