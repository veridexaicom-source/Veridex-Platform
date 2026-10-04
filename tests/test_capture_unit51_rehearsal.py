import importlib.util
import pathlib

spec = importlib.util.spec_from_file_location(
    "cap", pathlib.Path(__file__).resolve().parents[1] / "scripts" / "capture-unit51-rehearsal.py")
cap = importlib.util.module_from_spec(spec)
spec.loader.exec_module(cap)

KEY = cap.ANNOTATION_KEY
GOOD = f"--- a/d.yaml\n+++ b/d.yaml\n@@ -1 +1,3 @@\n+        # note\n+        {KEY}: \"x\"\n"


def test_annotation_only_diff_passes():
    assert cap.diff_is_annotation_only(GOOD)[0]


def test_image_change_is_refused():
    d = GOOD + "-        image: a@sha256:1\n+        image: a@sha256:2\n"
    ok, bad = cap.diff_is_annotation_only(d)
    assert not ok and len(bad) == 2


def test_other_annotation_is_refused():
    assert not cap.diff_is_annotation_only("+        other.io/x: y\n")[0]


def summary(**kw):
    s = dict(completed=True, desired=2, min_available=2, min_ready_endpoints=2, restart_delta=0,
             max_quota_used=8, quota_hard=16, final_sync="Synced", final_health="Healthy",
             generation_before=14, generation_after=15, hash_before="a", hash_after="b")
    s.update(kw)
    return s


def failed(s, h=None):
    return [c for c, p, _ in cap.judge(s, h) if not p]


def test_clean_rollout_passes():
    assert failed(summary()) == []


def test_each_failure_is_caught():
    for kw in (dict(completed=False), dict(min_available=1), dict(min_ready_endpoints=0),
               dict(restart_delta=1), dict(max_quota_used=16), dict(final_health="Degraded"),
               dict(generation_after=14)):
        assert failed(summary(**kw)), kw


def test_revert_must_restore_hash():
    assert failed(summary(hash_after="b"), "a")
    assert failed(summary(hash_after="a"), "a") == []


def test_rollout_complete_requires_observed_generation():
    dep = {"metadata": {"generation": 3}, "spec": {"replicas": 2},
           "status": {"observedGeneration": 2, "updatedReplicas": 2, "replicas": 2, "availableReplicas": 2, "readyReplicas": 2}}
    assert not cap.rollout_complete(dep)
    dep["status"]["observedGeneration"] = 3
    assert cap.rollout_complete(dep)
