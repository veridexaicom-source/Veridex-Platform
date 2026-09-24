#!/usr/bin/env python3
"""Isolated clean-rebuild proof of the app-of-apps wave ordering.

    python scripts/test-argocd-app-ordering-isolated.py              # all scenarios
    python scripts/test-argocd-app-ordering-isolated.py --only rule  # one scenario
    python scripts/test-argocd-app-ordering-isolated.py --keep       # leave containers up

The rule under test is ansible/roles/argocd-bootstrap/files/application-health.lua
(docs/operations/argocd-app-of-apps-ordering.md). Each scenario starts a
throwaway k3s (the cluster's pinned version, by digest) in Docker, installs
Argo CD from the role's pinned, sha256-checked install manifest, and points a
`root` Application at a local Git server holding a copy of the root's wave
shape:

    wave 0  cluster-namespaces  Namespaces + a Deployment that is slow to
                                become Available (stands in for a slow wave 0)
    wave 1  wave6-safeguards    ResourceQuota + LimitRange in a wave-0
                                namespace, CreateNamespace=false
    wave 2  workload            a ConfigMap in that namespace

Scenarios:

  control  No rule. Must reproduce the gap: wave6-safeguards is created
           before cluster-namespaces is Available. If it does not, the rule
           scenario would prove nothing, so the run fails.
  rule     The rule applied exactly as the role applies it (server-side
           apply, field manager veridex-app-health, one key, trailing newline
           stripped). Each wave's Application is created only after the
           previous wave is Synced and Healthy; no sync needs a retry.
  held     The rule, with wave 0 broken (never Ready, goes Degraded). The
           root must wait, not fail; a new commit to the root must not be
           applied while it waits (the ASSUMED trade-off in the doc); after a
           fix commit the root must finish by itself and then apply the
           queued commit.

Proof class: isolated. Real Argo CD 3.5.3 sync code on the real pinned
Kubernetes version, not the production cluster. Needs Docker able to run a
privileged container and internet access for image pulls.
"""

from __future__ import annotations

import argparse
import datetime as dt
import hashlib
import json
import pathlib
import subprocess
import sys
import tempfile
import time
import urllib.request

import yaml

REPO = pathlib.Path(__file__).resolve().parents[1]
ROLE = REPO / "ansible/roles/argocd-bootstrap"
LUA = ROLE / "files/application-health.lua"
DEFAULTS = yaml.safe_load((ROLE / "defaults/main.yml").read_text(encoding="utf-8"))

K3S_IMAGE = "rancher/k3s:v1.36.4-k3s1@sha256:edad48e12bf81c3a09ac1c05c0c0ffaaa22145980b989d6fae84543a76b83657"
GIT_IMAGE = "python:3.11-bookworm@sha256:b99029c95d3d37fb1e4e76d287f7984373dca77c665885986e31b2c95260c13c"
BUSYBOX = "busybox:1.37@sha256:bdf57e528e45e4433820e045b29b4597825a1c9e38353532d90a01445013f82e"
NET = "veridex-argo-proof"
K3S = "veridex-argo-proof-k3s"
GITD = "veridex-argo-proof-git"
HEALTH_KEY = DEFAULTS["argocd_app_health_key"]
FIELD_MANAGER = DEFAULTS["argocd_app_health_field_manager"]
SLOW_SECONDS = 75


# ---------------------------------------------------------------- plumbing

def sh(args, stdin=None, check=False, timeout=600):
    r = subprocess.run(args, input=stdin, capture_output=True, text=True, timeout=timeout)
    if check and r.returncode != 0:
        sys.exit(f"command failed: {' '.join(args)}\n{r.stdout}\n{r.stderr}")
    return r


def kubectl(*args, stdin=None, check=False):
    return sh(["docker", "exec", "-i", K3S, "kubectl", *args], stdin=stdin, check=check)


def log(msg):
    print(f"[{dt.datetime.now(dt.timezone.utc).strftime('%H:%M:%S')}] {msg}", flush=True)


def ts(s):
    return dt.datetime.fromisoformat(s.replace("Z", "+00:00")) if s else None


def dump(*docs):
    return yaml.safe_dump_all(list(docs), sort_keys=False)


def install_manifest() -> pathlib.Path:
    url = DEFAULTS["argocd_install_manifest_url"].replace("{{ argocd_version }}", DEFAULTS["argocd_version"])
    cache = pathlib.Path(tempfile.gettempdir()) / f"argocd-install-v{DEFAULTS['argocd_version']}.yaml"
    if not cache.exists():
        with urllib.request.urlopen(url, timeout=60) as r:
            cache.write_bytes(r.read())
    got = hashlib.sha256(cache.read_bytes()).hexdigest()
    if got != DEFAULTS["argocd_install_manifest_sha256"]:
        cache.unlink()
        sys.exit(f"install manifest sha256 {got} != pinned {DEFAULTS['argocd_install_manifest_sha256']}")
    return cache


def teardown():
    sh(["docker", "rm", "-f", K3S, GITD])
    sh(["docker", "network", "rm", NET])


# ---------------------------------------------------------------- git server

CGI = "#!/bin/sh\nexec git http-backend\n"


def start_git() -> str:
    sh(["docker", "run", "-d", "--name", GITD, "--network", NET,
        "-e", "GIT_PROJECT_ROOT=/srv/repos", "-e", "GIT_HTTP_EXPORT_ALL=1",
        # http.server runs CGI as `nobody`; the repo is root-owned.
        "-e", "GIT_CONFIG_COUNT=1", "-e", "GIT_CONFIG_KEY_0=safe.directory", "-e", "GIT_CONFIG_VALUE_0=*",
        GIT_IMAGE, "sleep", "infinity"], check=True)
    setup = ("set -e; mkdir -p /srv/cgi-bin /srv/repos /work; "
             f"printf '%s' '{CGI}' > /srv/cgi-bin/git; chmod +x /srv/cgi-bin/git; "
             "git init -q --bare -b main /srv/repos/proof.git; "
             "git init -q -b main /work; cd /work; "
             "git config user.email proof@invalid; git config user.name proof; "
             "git remote add origin /srv/repos/proof.git")
    sh(["docker", "exec", GITD, "sh", "-c", setup], check=True)
    subprocess.Popen(["docker", "exec", "-d", "-w", "/srv", GITD, "python", "-m", "http.server", "--cgi", "8000"])
    ip = sh(["docker", "inspect", "-f", f'{{{{(index .NetworkSettings.Networks "{NET}").IPAddress}}}}', GITD],
            check=True).stdout.strip()
    return f"http://{ip}:8000/cgi-bin/git/proof.git"


def commit(files: dict[str, str | None], message: str) -> str:
    """Write (or delete, for None) files in the work tree, commit, push."""
    with tempfile.TemporaryDirectory() as d:
        for rel, body in files.items():
            if body is None:
                sh(["docker", "exec", GITD, "rm", "-f", f"/work/{rel}"], check=True)
                continue
            p = pathlib.Path(d) / rel
            p.parent.mkdir(parents=True, exist_ok=True)
            p.write_text(body, encoding="utf-8", newline="\n")
        sh(["docker", "cp", f"{d}/.", f"{GITD}:/work/"], check=True)
    sh(["docker", "exec", "-w", "/work", GITD, "sh", "-c",
        f"git add -A && git commit -q -m '{message}' && git push -q origin main"], check=True)
    return sh(["docker", "exec", "-w", "/work", GITD, "git", "rev-parse", "HEAD"], check=True).stdout.strip()


# ---------------------------------------------------------------- fixture

def child_app(name, wave, url, path, extra_sync=None, prune=True):
    auto = {"selfHeal": True}
    if prune:
        auto["prune"] = True
    spec = {"project": "default",
            "source": {"repoURL": url, "targetRevision": "main", "path": path},
            "destination": {"server": "https://kubernetes.default.svc", "namespace": "argocd"},
            "syncPolicy": {"automated": auto}}
    if extra_sync:
        spec["syncPolicy"]["syncOptions"] = extra_sync
    return {"apiVersion": "argoproj.io/v1alpha1", "kind": "Application",
            "metadata": {"name": name, "namespace": "argocd",
                         "annotations": {"argocd.argoproj.io/sync-wave": str(wave)}},
            "spec": spec}


def slow_deployment(ready: bool):
    """Available only after SLOW_SECONDS (ready) or never, going Degraded
    after its progress deadline (not ready)."""
    probe = (["sh", "-c", f"test $(( $(date +%s) - $(stat -c %Y /tmp/start) )) -ge {SLOW_SECONDS}"]
             if ready else ["false"])
    return {"apiVersion": "apps/v1", "kind": "Deployment",
            "metadata": {"name": "slow", "namespace": "proof-slow"},
            "spec": {"replicas": 1, "progressDeadlineSeconds": 30 if not ready else 600,
                     "selector": {"matchLabels": {"app": "slow"}},
                     "template": {"metadata": {"labels": {"app": "slow"}},
                                  "spec": {"terminationGracePeriodSeconds": 1,
                                           "containers": [{
                                               "name": "slow", "image": BUSYBOX,
                                               "command": ["sh", "-c", "touch /tmp/start; exec sleep 86400"],
                                               "readinessProbe": {"exec": {"command": probe},
                                                                  "periodSeconds": 3},
                                               "resources": {"requests": {"cpu": "10m", "memory": "16Mi"},
                                                             "limits": {"cpu": "50m", "memory": "32Mi"}}}]}}}}


def fixture(url, wave0_ready: bool) -> dict[str, str]:
    ns = lambda n: {"apiVersion": "v1", "kind": "Namespace", "metadata": {"name": n}}
    return {
        "root/cluster-namespaces.yaml": dump(child_app("cluster-namespaces", 0, url, "children/namespaces", prune=False)),
        "root/wave6-safeguards.yaml": dump(child_app("wave6-safeguards", 1, url, "children/safeguards",
                                                     extra_sync=["CreateNamespace=false"])),
        "root/workload.yaml": dump(child_app("workload", 2, url, "children/workload")),
        "children/namespaces/namespaces.yaml": dump(ns("proof-wave6"), ns("proof-slow"), slow_deployment(wave0_ready)),
        "children/safeguards/safeguards.yaml": dump(
            {"apiVersion": "v1", "kind": "ResourceQuota", "metadata": {"name": "quota", "namespace": "proof-wave6"},
             "spec": {"hard": {"pods": "4", "limits.cpu": "1", "limits.memory": "1Gi"}}},
            {"apiVersion": "v1", "kind": "LimitRange", "metadata": {"name": "limits", "namespace": "proof-wave6"},
             "spec": {"limits": [{"type": "Container", "default": {"cpu": "100m", "memory": "64Mi"},
                                  "defaultRequest": {"cpu": "10m", "memory": "16Mi"}}]}}),
        "children/workload/workload.yaml": dump(
            {"apiVersion": "v1", "kind": "ConfigMap", "metadata": {"name": "workload", "namespace": "proof-wave6"},
             "data": {"k": "v"}}),
    }


def root_app(url):
    return {"apiVersion": "argoproj.io/v1alpha1", "kind": "Application",
            "metadata": {"name": "root", "namespace": "argocd"},
            "spec": {"project": "default",
                     "source": {"repoURL": url, "targetRevision": "main", "path": "root",
                                "directory": {"recurse": True}},
                     "destination": {"server": "https://kubernetes.default.svc", "namespace": "argocd"},
                     "syncPolicy": {"automated": {"prune": True, "selfHeal": True}}}}


# ---------------------------------------------------------------- cluster

def start_cluster(with_rule: bool, manifest: pathlib.Path):
    teardown()
    sh(["docker", "network", "create", NET], check=True)
    sh(["docker", "run", "-d", "--privileged", "--name", K3S, "--network", NET, K3S_IMAGE, "server",
        "--disable=traefik,servicelb,metrics-server,local-storage"], check=True)
    for _ in range(120):
        if kubectl("get", "--raw", "/readyz").stdout.strip() == "ok":
            break
        time.sleep(2)
    else:
        sys.exit("k3s API server never became ready")
    sh(["docker", "cp", str(manifest), f"{K3S}:/tmp/install.yaml"], check=True)
    for i in range(10):
        if kubectl("create", "namespace", "argocd").returncode == 0 or kubectl("get", "ns", "argocd").returncode == 0:
            break
        time.sleep(3)
    for i in range(10):
        # Same command as the role: server-side, force-conflicts.
        r = kubectl("apply", "-n", "argocd", "-f", "/tmp/install.yaml", "--server-side", "--force-conflicts")
        if r.returncode == 0:
            break
        time.sleep(6)
    else:
        sys.exit(f"Argo CD install failed: {r.stderr[-800:]}")
    for dep in ("argocd-repo-server", "argocd-redis", "argocd-server"):
        kubectl("-n", "argocd", "rollout", "status", f"deploy/{dep}", "--timeout=600s", check=True)
    kubectl("-n", "argocd", "rollout", "status", "statefulset/argocd-application-controller",
            "--timeout=600s", check=True)
    if with_rule:
        apply_rule()
    log(f"cluster up (rule {'applied' if with_rule else 'absent'})")


def apply_rule():
    """What the role's three tasks do: render one key, diff, server-side apply
    with the role's field manager and without --force-conflicts."""
    cm = {"apiVersion": "v1", "kind": "ConfigMap", "metadata": {"name": "argocd-cm", "namespace": "argocd"},
          "data": {HEALTH_KEY: LUA.read_text(encoding="utf-8").rstrip("\n")}}
    body = yaml.safe_dump(cm, width=4096)
    kubectl("apply", "-f", "-", "--server-side", f"--field-manager={FIELD_MANAGER}", stdin=body, check=True)
    live = json.loads(kubectl("-n", "argocd", "get", "cm", "argocd-cm", "-o", "json", check=True).stdout)
    if live["data"].get(HEALTH_KEY) != cm["data"][HEALTH_KEY]:
        sys.exit("argocd-cm does not hold the rule byte for byte after apply")
    d = kubectl("diff", "-f", "-", "--server-side", f"--field-manager={FIELD_MANAGER}", stdin=body)
    if d.returncode != 0:
        sys.exit(f"a second apply would change argocd-cm (not idempotent): {d.stdout}{d.stderr}")


def get(kind, name, ns="argocd"):
    r = kubectl("-n", ns, "get", kind, name, "-o", "json")
    return json.loads(r.stdout) if r.returncode == 0 else None


def app_state(name):
    a = get("applications.argoproj.io", name)
    if a is None:
        return None
    st = a.get("status", {})
    op = st.get("operationState") or {}
    return {"created": a["metadata"]["creationTimestamp"],
            "health": (st.get("health") or {}).get("status"), "sync": (st.get("sync") or {}).get("status"),
            "phase": op.get("phase"), "message": op.get("message", ""), "retryCount": op.get("retryCount", 0),
            "startedAt": op.get("startedAt"), "finishedAt": op.get("finishedAt"),
            "history": len(st.get("history") or [])}


def done(s):
    return s and s["health"] == "Healthy" and s["sync"] == "Synced" and s["phase"] not in (None, "Running")


def refresh(name):
    kubectl("-n", "argocd", "annotate", "applications.argoproj.io", name,
            "argocd.argoproj.io/refresh=hard", "--overwrite")


def available_at():
    d = get("deployment", "slow", "proof-slow")
    for c in (d or {}).get("status", {}).get("conditions", []):
        if c["type"] == "Available" and c["status"] == "True":
            return c["lastTransitionTime"]
    return None


class Watch:
    """Polls the root and children; records what the root said while waiting."""

    def __init__(self):
        self.root_messages: list[str] = []
        self.root_phases: set[str] = set()
        self.first_seen: dict[str, str] = {}

    def tick(self):
        r = app_state("root")
        if r:
            self.root_phases.add(r["phase"] or "none")
            if r["message"] and (not self.root_messages or self.root_messages[-1] != r["message"]):
                self.root_messages.append(r["message"])
        for n in ("cluster-namespaces", "wave6-safeguards", "workload", "late-marker"):
            if n not in self.first_seen and app_state(n):
                self.first_seen[n] = dt.datetime.now(dt.timezone.utc).isoformat()
        return r

    def until(self, pred, budget, what):
        end = time.time() + budget
        while time.time() < end:
            r = self.tick()
            if pred(r):
                return r
            time.sleep(2)
        sys.exit(f"timed out after {budget}s waiting for {what}; root messages: {self.root_messages[-5:]}")


# ---------------------------------------------------------------- scenarios

def run_ordered(with_rule: bool, manifest) -> dict:
    start_cluster(with_rule, manifest)
    url = start_git()
    rev = commit(fixture(url, wave0_ready=True), "fixture")
    kubectl("apply", "-f", "-", stdin=dump(root_app(url)), check=True)
    w = Watch()
    # Without the rule the root finishes at once; wait for everything to settle.
    w.until(lambda r: done(r) and done(app_state("workload")) and done(app_state("cluster-namespaces")),
            900, "root and all children Synced + Healthy")
    ns, sg, wl, root = (app_state(n) for n in ("cluster-namespaces", "wave6-safeguards", "workload", "root"))
    avail = available_at()
    return {"revision": rev, "root": root, "cluster-namespaces": ns, "wave6-safeguards": sg, "workload": wl,
            "slow_available_at": avail, "root_messages": w.root_messages, "root_phases": sorted(w.root_phases)}


def check_control(r) -> list[tuple[str, bool, str]]:
    sg_created, avail = ts(r["wave6-safeguards"]["created"]), ts(r["slow_available_at"])
    return [("gap reproduced: wave6-safeguards created before wave 0 was Available",
             sg_created < avail, f"created {sg_created:%H:%M:%S}, wave 0 Available {avail:%H:%M:%S}")]


def check_rule(r) -> list[tuple[str, bool, str]]:
    ns, sg, wl, root = r["cluster-namespaces"], r["wave6-safeguards"], r["workload"], r["root"]
    avail = ts(r["slow_available_at"])
    waited = any("waiting for healthy state of argoproj.io/Application/cluster-namespaces" in m
                 for m in r["root_messages"])
    return [
        ("wave6-safeguards created only after wave 0 was Available",
         ts(sg["created"]) >= avail, f"created {ts(sg['created']):%H:%M:%S}, wave 0 Available {avail:%H:%M:%S}"),
        ("workload created only after wave6-safeguards finished syncing",
         ts(wl["created"]) >= ts(sg["finishedAt"]),
         f"created {ts(wl['created']):%H:%M:%S}, wave 1 finished {ts(sg['finishedAt']):%H:%M:%S}"),
        ("root reported waiting on cluster-namespaces", waited, "; ".join(r["root_messages"][:3])),
        ("wave6-safeguards first sync succeeded, no retry",
         sg["phase"] == "Succeeded" and not sg["retryCount"] and sg["history"] == 1,
         f"phase {sg['phase']}, retryCount {sg['retryCount']}, history {sg['history']}"),
        ("root sync succeeded with no retry", root["phase"] == "Succeeded" and not root["retryCount"],
         f"phase {root['phase']}, retryCount {root['retryCount']}"),
        ("root never Failed", "Failed" not in r["root_phases"] and "Error" not in r["root_phases"],
         f"phases seen {r['root_phases']}"),
    ]


def run_held(manifest) -> list[tuple[str, bool, str]]:
    start_cluster(True, manifest)
    url = start_git()
    files = fixture(url, wave0_ready=False)
    commit(files, "fixture with broken wave 0")
    kubectl("apply", "-f", "-", stdin=dump(root_app(url)), check=True)
    w = Watch()
    w.until(lambda r: (app_state("cluster-namespaces") or {}).get("health") == "Degraded", 600,
            "cluster-namespaces Degraded")
    log("wave 0 Degraded; holding 180 s")
    t_end = time.time() + 180
    while time.time() < t_end:
        w.tick()
        time.sleep(3)
    root = app_state("root")
    results = [
        ("Degraded child: root still Running after 180 s, never Failed",
         root["phase"] == "Running" and not ({"Failed", "Error"} & w.root_phases),
         f"phase {root['phase']}, phases seen {sorted(w.root_phases)}"),
        ("Degraded child: wave6-safeguards not created", app_state("wave6-safeguards") is None,
         "absent" if app_state("wave6-safeguards") is None else "PRESENT"),
    ]
    # The ASSUMED trade-off: a new root commit is not applied while the root is held.
    # Own path and object: sharing workload's ConfigMap would leave one of the
    # two Applications OutOfSync for ever.
    rev2 = commit({"root/late-marker.yaml": dump(child_app("late-marker", 0, url, "children/late")),
                   "children/late/late.yaml": dump(
                       {"apiVersion": "v1", "kind": "ConfigMap", "metadata": {"name": "late", "namespace": "proof-wave6"},
                        "data": {"k": "v"}})},
                  "add late-marker while held")
    refresh("root")
    t_end = time.time() + 150
    while time.time() < t_end:
        w.tick()
        time.sleep(3)
    results.append(("held root does not apply a new commit (150 s after hard refresh)",
                    app_state("late-marker") is None,
                    f"late-marker {'absent' if app_state('late-marker') is None else 'PRESENT'} at {rev2[:7]}"))
    # Recovery: fix wave 0; the root must finish by itself, then take the queued commit.
    fixed = fixture(url, wave0_ready=True)
    commit({"children/namespaces/namespaces.yaml": fixed["children/namespaces/namespaces.yaml"]}, "fix wave 0")
    refresh("cluster-namespaces")
    t_fix = dt.datetime.now(dt.timezone.utc)
    w.until(lambda r: done(app_state("workload")), 900, "workload Synced + Healthy after the fix")
    sg, wl = app_state("wave6-safeguards"), app_state("workload")
    avail = ts(available_at())
    results += [
        ("after the fix: wave6-safeguards created only after wave 0 Available",
         ts(sg["created"]) >= avail and ts(sg["created"]) >= t_fix.replace(microsecond=0),
         f"created {ts(sg['created']):%H:%M:%S}, wave 0 Available {avail:%H:%M:%S}"),
        ("after the fix: workload created only after wave 1 finished",
         ts(wl["created"]) >= ts(sg["finishedAt"]), f"created {ts(wl['created']):%H:%M:%S}"),
    ]
    refresh("root")
    w.until(lambda r: app_state("late-marker") is not None and done(r), 600, "root applies the queued commit")
    root = app_state("root")
    results.append(("root then applied the queued commit and finished",
                    done(root) and not ({"Failed", "Error"} & w.root_phases),
                    f"phase {root['phase']}, phases seen {sorted(w.root_phases)}"))
    return results


def report(name, results) -> bool:
    ok = all(r[1] for r in results)
    print(f"\n== {name}: {'PASS' if ok else 'FAIL'}")
    for what, good, detail in results:
        print(f"  {'ok  ' if good else 'FAIL'} {what} -- {detail}")
    return ok


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--only", choices=["control", "rule", "held"])
    ap.add_argument("--keep", action="store_true", help="leave the last scenario's containers up")
    ap.add_argument("--evidence", help="write the raw observations as JSON here")
    args = ap.parse_args()
    manifest = install_manifest()
    evidence, ok = {"k3s": K3S_IMAGE, "argocd_version": DEFAULTS["argocd_version"],
                    "install_manifest_sha256": DEFAULTS["argocd_install_manifest_sha256"],
                    "rule_sha256": hashlib.sha256(LUA.read_text(encoding="utf-8").rstrip("\n").encode()).hexdigest(),
                    "scenarios": {}}, True
    try:
        for name in (["control", "rule", "held"] if not args.only else [args.only]):
            log(f"scenario {name}")
            if name == "held":
                res = run_held(manifest)
                raw = None
            else:
                raw = run_ordered(name == "rule", manifest)
                res = check_control(raw) if name == "control" else check_rule(raw)
            ok = report(name, res) and ok
            evidence["scenarios"][name] = {"raw": raw, "checks": [{"check": a, "pass": b, "detail": c} for a, b, c in res]}
    finally:
        if args.evidence:
            pathlib.Path(args.evidence).write_text(json.dumps(evidence, indent=2, default=str), encoding="utf-8")
        if not args.keep:
            teardown()
    print(f"\n{'ALL SCENARIOS PASS' if ok else 'FAILED'}")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
