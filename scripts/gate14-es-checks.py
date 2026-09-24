#!/usr/bin/env python3
"""Gate 14 end-state checks G14-E1..E4 and stop-condition assertions
G14-S1..S4, read-only, with one evidence file per check.

Criteria: docs/evidence/gates/gate-14/acceptance-spec.md (fixed 2026-09-21,
branch feat/gate-14-06-acceptance-spec), with the G14-E1 criterion change of
2026-09-24 (docs/evidence/gates/gate-14/criterion-change-e1-2026-09-24.md). G14-E5 is not here: it needs a
disruptive NATS leader-kill test that does not exist yet.

Uses only the daily READ-ONLY identity: kubectl reads, plus VictoriaMetrics
queries through the vm-readonly route (docs/security/kubectl-access.md). It
never writes to the cluster, and it refuses to run as anything else.

  python scripts/gate14-es-checks.py --out docs/evidence/gates/gate-14 \\
      --c1-evidence docs/evidence/gates/gate-14/g14-c1-<nonce>.txt \\
      --c2-evidence docs/evidence/gates/gate-14/g14-c2-<nonce>.txt \\
      --c4-evidence docs/evidence/gates/gate-14/g14-c4-<nonce>.txt

Exit status: 0 when every E check is PASS and no S assertion triggers,
1 otherwise.
"""
from __future__ import annotations

import argparse
import datetime as dt
import hashlib
import json
import secrets
import subprocess
import sys
import urllib.parse
from pathlib import Path

LEDGER_UID = "d7d8a462-c503-49ed-a1e0-899f372f9465"
READONLY_USER = "system:serviceaccount:veridex-access:veridex-operator"
PLAN = "docs/Engineering Documents/Initial Stages Plan.txt"
NS4 = ["cnpg-system", "veridex-database", "veridex-messaging", "veridex-derived"]
VM = "/api/v1/namespaces/monitoring/services/vm-readonly:http/proxy/api/v1/query?"


class Check:
    def __init__(self, cid: str, title: str):
        self.cid, self.title = cid, title
        self.lines: list[str] = []      # unedited command output
        self.clauses: list[tuple[str, bool, str]] = []
        self.limits: list[str] = []
        self.blocked = ""

    def cmd(self, argv: list[str], out: str) -> None:
        self.lines.append("$ " + " ".join(argv))
        self.lines.append(out.rstrip("\n"))

    def clause(self, name: str, ok: bool, detail: str) -> None:
        self.clauses.append((name, ok, detail))


def run(argv: list[str], check: Check | None = None) -> str:
    r = subprocess.run(argv, capture_output=True, text=True)
    if check is not None:
        check.cmd(argv, r.stdout + (("\nstderr: " + r.stderr) if r.returncode else ""))
    if r.returncode != 0:
        raise RuntimeError(f"{' '.join(argv)}: {r.stderr.strip()}")
    return r.stdout


def kj(check: Check | None, *args: str) -> dict:
    return json.loads(run(["kubectl", *args, "-o", "json"], check))


def vm(check: Check, expr: str) -> list:
    path = VM + urllib.parse.urlencode({"query": expr})
    out = run(["kubectl", "get", "--raw", path], check)
    r = json.loads(out)
    if r.get("status") != "success":
        raise RuntimeError(f"VictoriaMetrics query failed: {expr}")
    return r["data"]["result"]


def vm_at(check: Check, expr: str, at: str) -> list:
    path = VM + urllib.parse.urlencode({"query": expr, "time": at})
    r = json.loads(run(["kubectl", "get", "--raw", path], check))
    if r.get("status") != "success":
        raise RuntimeError(f"VictoriaMetrics query failed: {expr} @ {at}")
    return r["data"]["result"]


def ts(s: str | None) -> dt.datetime | None:
    return dt.datetime.fromisoformat(s.replace("Z", "+00:00")) if s else None


def cond_time(obj: dict, ctype: str) -> str | None:
    for c in obj.get("status", {}).get("conditions", []) or []:
        if c.get("type") == ctype and c.get("status") == "True":
            return c.get("lastTransitionTime")
    return None


# ---------------------------------------------------------------- E1
def e1() -> Check:
    c = Check("G14-E1", "dependency order")
    t: dict[str, dt.datetime] = {}
    for ns in NS4:
        t[f"namespace/{ns}"] = ts(kj(c, "get", "namespace", ns)["metadata"]["creationTimestamp"])
    stage2 = {}
    for ns in NS4:
        for kind in ("resourcequota", "limitrange"):
            stage2[f"{kind}/{ns}/wave6-baseline"] = ts(kj(c, "-n", ns, "get", kind, "wave6-baseline")["metadata"]["creationTimestamp"])
    stage2["storageclass/longhorn-strict-local"] = ts(kj(c, "get", "storageclass", "longhorn-strict-local")["metadata"]["creationTimestamp"])
    op = kj(c, "-n", "cnpg-system", "get", "deployment", "cnpg-controller-manager")
    op_created, op_avail = ts(op["metadata"]["creationTimestamp"]), ts(cond_time(op, "Available"))
    main = kj(c, "-n", "veridex-database", "get", "clusters.postgresql.cnpg.io", "main")
    main_created = ts(main["metadata"]["creationTimestamp"])
    jobs = kj(c, "-n", "veridex-messaging", "get", "jobs")["items"]
    schema = [j for j in jobs if j["metadata"]["name"] == "temporal-schema"]
    nats = ts(kj(c, "-n", "veridex-messaging", "get", "statefulset", "nats")["metadata"]["creationTimestamp"])
    redis = ts(kj(c, "-n", "veridex-derived", "get", "deployment", "redis-cache")["metadata"]["creationTimestamp"])

    ns_ready = max(t.values())
    # Criterion change 2026-09-24 (criterion-change-e1-2026-09-24.md): only
    # stage 2's namespaced objects must follow stage 1; the cluster-scoped
    # StorageClass is exempt from that clause but must precede stage 3.
    namespaced = {k: v for k, v in stage2.items() if not k.startswith("storageclass/")}
    clusterwide = {k: v for k, v in stage2.items() if k.startswith("storageclass/")}
    early = {k: v for k, v in namespaced.items() if v < ns_ready}
    c.clause("stage 2 namespaced safeguards started after stage 1 (namespaces)",
             not early,
             "namespaces created by %s; namespaced stage-2 objects created earlier: %s" % (
                 ns_ready.isoformat(), {k: v.isoformat() for k, v in early.items()} or "none"))
    late_sc = {k: v for k, v in clusterwide.items() if v >= op_created}
    c.clause("stage 2 cluster-scoped StorageClass existed before stage 3 (exempt from 'after stage 1')",
             not late_sc,
             "StorageClass created %s; stage 3 created %s" % (
                 {k: v.isoformat() for k, v in clusterwide.items()}, op_created.isoformat()))
    c.clause("stage 3 (cnpg-controller-manager) started after stage 2",
             op_created >= max(stage2.values()),
             f"operator created {op_created.isoformat()}; last stage-2 object {max(stage2.values()).isoformat()}")
    c.clause("stage 4 (Cluster main) started after stage 3 was Healthy",
             op_avail is not None and main_created >= op_avail,
             f"operator Available {op_avail and op_avail.isoformat()}; main created {main_created.isoformat()}")
    if schema:
        sc = ts(schema[0]["metadata"]["creationTimestamp"])
        # main's first Ready time is not kept by the API (its Ready condition
        # has transitioned since), so readiness before stage 5 is read from
        # VictoriaMetrics: all 3 instances up and the primary streaming to 2
        # replicas at the last scrape before the schema Job was created.
        at = (sc - dt.timedelta(seconds=60)).strftime("%Y-%m-%dT%H:%M:%SZ")
        up = vm_at(c, 'cnpg_collector_up{cnpg_cluster="main"}', at)
        streaming = vm_at(c, 'cnpg_pg_replication_streaming_replicas{cnpg_cluster="main"}', at)
        n_up = sum(1 for r in up if r["value"][1] == "1")
        n_stream = max((float(r["value"][1]) for r in streaming), default=0)
        c.clause("stage 4 (main) Ready before stage 5 (Temporal schema Job) started",
                 n_up == 3 and n_stream == 2,
                 f"at {at} (schema Job created {sc.isoformat()}): instances up={n_up}/3, primary streaming replicas={n_stream:.0f}/2")
    else:
        c.limits.append("Temporal schema Job not found; stage 5 not evaluated")
    c.clause("NATS and Redis created after stage 2",
             nats >= max(stage2.values()) and redis >= max(stage2.values()),
             f"nats {nats.isoformat()}, redis {redis.isoformat()}, last stage-2 {max(stage2.values()).isoformat()}")
    c.limits.append("ordering held by Argo CD retry, not by design: root-app sync waves order Application objects only "
                    "(no Application health check is configured), see open-remediation-register.md")
    return c


# ---------------------------------------------------------------- E2 / S4
def placement(c: Check) -> dict:
    # Large cluster-wide listings: the commands are recorded, the full JSON
    # is not (the judged fields are written into each clause).
    cmds = [["get", "pods", "-A"], ["get", "pvc", "-A"],
            ["-n", "longhorn-system", "get", "volumes.longhorn.io"], ["-n", "longhorn-system", "get", "replicas.longhorn.io"]]
    for a in cmds:
        c.lines.append("$ kubectl " + " ".join(a) + " -o json   (output not retained)")
    pods, pvcs, vols_l, reps = (kj(None, *a)["items"] for a in cmds)
    vols = {v["metadata"]["name"]: v for v in vols_l}
    return {"pods": pods, "pvcs": pvcs, "vols": vols, "reps": reps}


def ready(p: dict) -> bool:
    return any(x.get("type") == "Ready" and x.get("status") == "True" for x in p["status"].get("conditions", []) or [])


def e2(data: dict, c: Check) -> Check:
    pods = data["pods"]
    groups = {
        "CNPG main": [p for p in pods if p["metadata"].get("labels", {}).get("cnpg.io/cluster") == "main"
                      and p["metadata"]["labels"].get("cnpg.io/podRole") == "instance"],
        "NATS": [p for p in pods if p["metadata"]["namespace"] == "veridex-messaging"
                 and p["metadata"].get("labels", {}).get("app.kubernetes.io/name") == "nats"],
    }
    for name, ps in groups.items():
        nodes = [p["spec"].get("nodeName") for p in ps if ready(p)]
        c.clause(f"spread: {name} 3 ready pods on 3 distinct nodes", len(nodes) == 3 and len(set(nodes)) == 3, f"nodes={nodes}")
    cl = kj(c, "-n", "veridex-database", "get", "clusters.postgresql.cnpg.io", "main")
    aff = cl["spec"].get("affinity", {})
    c.clause("required rule: Cluster main podAntiAffinityType=required", aff.get("podAntiAffinityType") == "required",
             f"affinity={json.dumps(aff)}")
    sts = kj(c, "-n", "veridex-messaging", "get", "statefulset", "nats")
    req = (sts["spec"]["template"]["spec"].get("affinity", {}).get("podAntiAffinity", {})
           .get("requiredDuringSchedulingIgnoredDuringExecution", []))
    c.clause("required rule: NATS required hostname anti-affinity",
             any(r.get("topologyKey") == "kubernetes.io/hostname" for r in req), f"required={json.dumps(req)}")

    use = {}
    for p in pods:
        if p["metadata"]["namespace"] in NS4 and p["status"].get("phase") == "Running":
            for v in p["spec"].get("volumes", []) or []:
                if "persistentVolumeClaim" in v:
                    use[(p["metadata"]["namespace"], v["persistentVolumeClaim"]["claimName"])] = p["spec"].get("nodeName")
    bad, other_class, n = [], [], 0
    for pvc in data["pvcs"]:
        ns = pvc["metadata"]["namespace"]
        if ns not in NS4:
            continue
        n += 1
        sc, pv = pvc["spec"].get("storageClassName"), pvc["spec"].get("volumeName")
        if sc != "longhorn-strict-local":
            other_class.append(f"{ns}/{pvc['metadata']['name']}={sc}")
            continue
        r = [x for x in data["reps"] if x["spec"].get("volumeName") == pv and not x["metadata"].get("deletionTimestamp")]
        v = data["vols"].get(pv, {}).get("spec", {})
        node = use.get((ns, pvc["metadata"]["name"]))
        if not (len(r) == 1 and r[0]["spec"].get("nodeID") == node and v.get("dataLocality") == "strict-local"):
            bad.append(f"{ns}/{pvc['metadata']['name']} replicas={[x['spec'].get('nodeID') for x in r]} pod-node={node} locality={v.get('dataLocality')}")
    c.clause("O9 placement: every strict-local PVC has 1 replica on its pod's node, dataLocality strict-local",
             n > 0 and not bad, f"{n} PVCs; failing: {bad or 'none'}")
    c.clause("class exclusivity: no PVC in the four namespaces uses another StorageClass", not other_class,
             f"other classes: {other_class or 'none'}")
    return c


def s4(data: dict, c: Check) -> Check:
    pods = data["pods"]
    for name, sel in (("CNPG main", lambda p: p["metadata"].get("labels", {}).get("cnpg.io/cluster") == "main"
                       and p["metadata"]["labels"].get("cnpg.io/podRole") == "instance"),
                      ("NATS", lambda p: p["metadata"]["namespace"] == "veridex-messaging"
                       and p["metadata"].get("labels", {}).get("app.kubernetes.io/name") == "nats")):
        nodes = [p["spec"].get("nodeName") for p in pods if sel(p) and ready(p)]
        c.clause(f"not triggered: no two ready {name} members share a node", len(nodes) == len(set(nodes)), f"nodes={nodes}")
    cl = kj(c, "-n", "veridex-database", "get", "clusters.postgresql.cnpg.io", "main")["spec"].get("affinity", {})
    sts = kj(c, "-n", "veridex-messaging", "get", "statefulset", "nats")["spec"]["template"]["spec"].get("affinity", {}).get("podAntiAffinity", {})
    c.clause("not triggered: main does not rely only on preferred anti-affinity", cl.get("podAntiAffinityType") == "required", f"{cl.get('podAntiAffinityType')}")
    c.clause("not triggered: NATS does not rely only on preferred anti-affinity",
             bool(sts.get("requiredDuringSchedulingIgnoredDuringExecution")), f"required rules={len(sts.get('requiredDuringSchedulingIgnoredDuringExecution', []))}")
    temporal = [d for d in kj(c, "-n", "veridex-messaging", "get", "deployments")["items"]
                if d["metadata"]["name"].startswith("temporal-")]
    reps = {d["metadata"]["name"]: d["spec"].get("replicas") for d in temporal}
    if all(r == 1 for r in reps.values()):
        c.limits.append(f"Temporal Server is not replicated ({reps}), so the spec does not yet include it")
    return c


# ---------------------------------------------------------------- E3
def qty(v: str) -> float:
    units = {"m": 1e-3, "Ki": 2**10, "Mi": 2**20, "Gi": 2**30, "Ti": 2**40, "k": 1e3, "M": 1e6, "G": 1e9}
    for u in sorted(units, key=len, reverse=True):
        if v.endswith(u):
            return float(v[: -len(u)]) * units[u]
    return float(v)


def e3(data: dict) -> Check:
    c = Check("G14-E3", "resource budgets")
    missing = []
    for p in data["pods"]:
        if p["metadata"]["namespace"] not in NS4:
            continue
        for kind in ("initContainers", "containers"):
            for ct in p["spec"].get(kind, []) or []:
                r = ct.get("resources", {})
                for f in ("requests", "limits"):
                    for res in ("cpu", "memory"):
                        if res not in (r.get(f) or {}):
                            missing.append(f"{p['metadata']['namespace']}/{p['metadata']['name']}:{ct['name']} {f}.{res}")
    c.clause("every container and init container has CPU and memory requests and limits", not missing,
             f"missing: {missing or 'none'}")
    at = []
    for ns in NS4:
        rq = kj(c, "-n", ns, "get", "resourcequota", "wave6-baseline")
        hard, used = rq["status"].get("hard", {}), rq["status"].get("used", {})
        for k, h in hard.items():
            if qty(h) > 0 and qty(used.get(k, "0")) >= qty(h):
                at.append(f"{ns} {k} {used.get(k)}/{h}")
    c.clause("every ResourceQuota used is below hard", not at, f"at or over hard: {at or 'none'}")

    NS = 'namespace=~"' + "|".join(NS4) + '"'
    key = lambda m: (m["namespace"], m["pod"], m.get("container", ""))
    ws = f'container_memory_working_set_bytes{{{NS},container!="",container!="POD"}}'
    peak = {key(x["metric"]): float(x["value"][1]) for x in vm(c, f"max_over_time({ws}[1h])")}
    samples = [float(x["value"][1]) for x in vm(c, f"count_over_time({ws}[1h])")]
    req, lim = {}, {}
    for pre in ("kube_pod_container", "kube_pod_init_container"):
        req.update({key(x["metric"]): float(x["value"][1]) for x in vm(c, f'{pre}_resource_requests{{{NS},resource="memory"}}')})
        lim.update({key(x["metric"]): float(x["value"][1]) for x in vm(c, f'{pre}_resource_limits{{{NS},resource="memory"}}')})
    restarts = [x for pre in ("kube_pod_container", "kube_pod_init_container")
                for x in vm(c, f"increase({pre}_status_restarts_total{{{NS}}}[1h]) > 0.5")]
    oom = [x for pre in ("kube_pod_container", "kube_pod_init_container")
           for x in vm(c, f'{pre}_status_last_terminated_reason{{{NS},reason="OOMKilled"}}')]
    c.clause("1-hour soak: no container OOMKilled", not oom, f"OOMKilled series: {len(oom)}")
    c.clause("1-hour soak: no restart count increased", not restarts,
             f"containers with restarts: {[key(x['metric']) for x in restarts] or 'none'}")
    covered = [k for k in peak if k in lim]
    uncovered = [k for k in peak if k not in lim]
    c.clause("1-hour soak: peak working set recorded against request and limit for every running container",
             bool(covered) and not uncovered and min(samples or [0]) >= 50,
             f"{len(covered)} containers; without request/limit series: {uncovered or 'none'}; samples per series {min(samples or [0]):.0f}-{max(samples or [0]):.0f}")
    M = 2**20
    c.lines.append("\n--- peak working set, last 1 h (reported, not judged) ---")
    for k in sorted(covered):
        p = peak[k]
        c.lines.append(f"{k[0]}/{k[1]}:{k[2]:<22} peak {p/M:6.0f} MiB  req {req[k]/M:6.0f} MiB ({p/req[k]:4.0%})  lim {lim[k]/M:6.0f} MiB ({p/lim[k]:4.0%})")
    c.limits.append("the soak hour was ordinary traffic, not load; peaks size budgets, they do not prove headroom under work")
    return c


# ---------------------------------------------------------------- E4 / S1-S3
def evidence_result(path: str | None) -> str:
    if not path:
        return "MISSING"
    for line in Path(path).read_text().splitlines():
        if line.startswith("result: "):
            return line.split(": ", 1)[1].strip()
    return "UNKNOWN"


def e4(c1: str | None) -> Check:
    c = Check("G14-E4", "backups")
    now = dt.datetime.now(dt.timezone.utc)
    recent = []
    for b in kj(c, "-n", "veridex-database", "get", "backups.postgresql.cnpg.io")["items"]:
        s, spec = b.get("status", {}), b["spec"]
        stopped = ts(s.get("stoppedAt"))
        if spec.get("cluster", {}).get("name") == "main" and s.get("phase") == "completed" \
                and spec.get("method") == "plugin" and stopped and now - stopped <= dt.timedelta(hours=24):
            recent.append(f"{b['metadata']['name']} stoppedAt {s.get('stoppedAt')}")
    c.clause("main-nightly produced a completed plugin Backup within 24 h", bool(recent), f"{recent or 'none'}")
    r = evidence_result(c1)
    c.clause("G14-C1 passed", r == "PASS", f"{c1}: result {r}")
    c.limits.append("scope per spec: CNPG only; Redis has no backup by design; NATS JetStream backup is an open owner question")
    return c


def s1(c: Check) -> Check:
    inst = kj(c, "-n", "veridex-database", "get", "clusters.postgresql.cnpg.io", "main")["spec"].get("instances")
    c.clause("not triggered: Cluster main has >= 3 instances (no two-instance risk record needed)", (inst or 0) >= 3, f"spec.instances={inst}")
    return c


def s2(data: dict, c4: str | None, c: Check) -> Check:
    rp = [p for p in data["pods"] if p["metadata"]["namespace"] == "veridex-derived"
          and p["metadata"].get("labels", {}).get("app.kubernetes.io/name") == "redis-cache"]
    pvcs = [v["persistentVolumeClaim"]["claimName"] for p in rp for v in p["spec"].get("volumes", []) or [] if "persistentVolumeClaim" in v]
    c.clause("not triggered: the Redis pod has no PVC", not pvcs, f"PVCs={pvcs}")
    conf = kj(c, "-n", "veridex-derived", "get", "configmap", "redis-cache-config")["data"]["redis.conf"]
    lines = [l.strip() for l in conf.splitlines() if l.strip().startswith(("save", "appendonly"))]
    c.clause('not triggered: save "" and appendonly no', 'save ""' in lines and "appendonly no" in lines and len(lines) == 2, f"{lines}")
    refs = []
    for p in data["pods"]:
        if p["metadata"]["namespace"] in NS4 and p["metadata"].get("labels", {}).get("app.kubernetes.io/name") not in ("redis-cache", "gate14-data-worker"):
            if "redis-cache" in json.dumps(p["spec"]):
                refs.append("pod " + p["metadata"]["namespace"] + "/" + p["metadata"]["name"])
    for ns in NS4:
        for cm in kj(c, "-n", ns, "get", "configmaps")["items"]:
            if cm["metadata"]["name"] != "redis-cache-config" and "redis-cache" in json.dumps(cm.get("data", {})):
                refs.append(f"configmap {ns}/{cm['metadata']['name']}")
    c.clause("not triggered: no other pod or ConfigMap in the four namespaces references redis-cache", not refs, f"{refs or 'none'}")
    r = evidence_result(c4)
    c.clause("not triggered: G14-C4 passed", r == "PASS", f"{c4}: result {r}")
    c.limits.append("Secrets are not read (the read-only identity cannot, by design), so a Secret referencing redis-cache is not excluded")
    return c


def s3(c2: str | None, c: Check) -> Check:
    r = evidence_result(c2)
    body = Path(c2).read_text() if c2 else ""
    c.clause("not triggered: G14-C2 passed", r == "PASS", f"{c2}: result {r}")
    c.clause("not triggered: C2 passed with marker A present", "PASS  marker A present" in body, "C2 evidence clause 'marker A present'")
    return c


# ---------------------------------------------------------------- output
def header(c: Check, a, ident: str, result: str, code: int, now: dt.datetime, nonce: str) -> str:
    lim = "; ".join(c.limits) or "none identified"
    return "\n".join([
        "gate: 14", f"check: {c.cid}", f"captured_utc: {now.strftime('%Y-%m-%dT%H:%M:%SZ')}",
        f"repo_commit: {a.repo_commit}", f"plan_commit: {a.plan_commit}", f"plan_sha256: {a.plan_sha256}",
        f"target_identity: {ident}", "captured_by: agent",
        f"command: python scripts/gate14-es-checks.py --out {a.out} --checks {a.checks} (read-only identity {READONLY_USER})",
        f"exit_status: {code}", "proof_class: live", f"result: {result}", f"limitations: {lim}", f"run_nonce: {nonce}",
        "", c.title, "", "--- clauses ---",
        *[f"{'PASS' if ok else 'FAIL'}  {n}  ({d})" for n, ok, d in c.clauses],
        "", "--- unedited output ---", *c.lines, ""])


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    ap.add_argument("--c1-evidence"); ap.add_argument("--c2-evidence"); ap.add_argument("--c4-evidence")
    ap.add_argument("--checks", default="E1,E2,E3,E4,S1,S2,S3,S4",
                    help="comma-separated subset, e.g. E1 (default: all)")
    a = ap.parse_args()
    # Evidence names the commit it was produced from, so that commit must be
    # the code that ran: refuse uncommitted changes to this script.
    if run(["git", "status", "--porcelain", "--", "scripts/gate14-es-checks.py"]).strip():
        print("refusing to run: scripts/gate14-es-checks.py has uncommitted changes, "
              "so repo_commit would not name the code that ran", file=sys.stderr)
        return 1
    a.repo_commit = run(["git", "rev-parse", "HEAD"]).strip()
    a.plan_commit = run(["git", "log", "-1", "--format=%H", "--", PLAN]).strip()
    a.plan_sha256 = hashlib.sha256(subprocess.run(["git", "show", f"{a.plan_commit}:{PLAN}"], capture_output=True, check=True).stdout).hexdigest()

    who = json.loads(run(["kubectl", "auth", "whoami", "-o", "json"]))["status"]["userInfo"]["username"]
    if who != READONLY_USER:
        print(f"refusing to run as {who}: this script uses the read-only identity only", file=sys.stderr)
        return 1
    uid = json.loads(run(["kubectl", "get", "namespace", "kube-system", "-o", "json"]))["metadata"]["uid"]
    server = run(["kubectl", "config", "view", "--minify", "-o", "jsonpath={.clusters[0].cluster.server}"]).strip()
    ident = f"kube-system namespace UID {uid}; API {server}; identity {who}"
    if uid != LEDGER_UID:
        print(f"wrong cluster: {uid}", file=sys.stderr)
        return 1

    now = dt.datetime.now(dt.timezone.utc)
    nonce = now.strftime("%Y%m%dT%H%M%SZ") + "-" + secrets.token_hex(4)
    want = {x.strip().upper() for x in a.checks.split(",") if x.strip()}
    unknown = want - {"E1", "E2", "E3", "E4", "S1", "S2", "S3", "S4"}
    if unknown or not want:
        print(f"--checks: unknown {sorted(unknown)}", file=sys.stderr)
        return 1
    shared = Check("shared", "")
    data = placement(shared) if want & {"E2", "E3", "S2", "S4"} else {}
    builders = {
        "E1": lambda: e1(),
        "E2": lambda: e2(data, Check("G14-E2", "anti-affinity and placement")),
        "E3": lambda: e3(data),
        "E4": lambda: e4(a.c1_evidence),
        "S1": lambda: s1(Check("G14-S1", "two-instance database accepted as fully HA without risk record")),
        "S2": lambda: s2(data, a.c4_evidence, Check("G14-S2", "durable dependency on Redis")),
        "S3": lambda: s3(a.c2_evidence, Check("G14-S3", "missing WAL restore")),
        "S4": lambda: s4(data, Check("G14-S4", "quorum members co-located")),
    }
    checks = [builders[k]() for k in ("E1", "E2", "E3", "E4", "S1", "S2", "S3", "S4") if k in want]
    for c in checks:
        if c.cid in ("G14-E2", "G14-E3", "G14-S2", "G14-S4"):
            c.lines = shared.lines + c.lines

    Path(a.out).mkdir(parents=True, exist_ok=True)
    worst = 0
    for c in checks:
        allok = all(ok for _, ok, _ in c.clauses) and c.clauses
        if c.cid.startswith("G14-S"):
            result = "NOT_TRIGGERED" if allok else "TRIGGERED"
        else:
            result = "PASS" if allok else "FAIL"
        code = 0 if allok else 1
        worst = max(worst, code)
        path = Path(a.out) / f"{c.cid.lower()}-{nonce.lower()}.txt"
        path.write_text(header(c, a, ident, result, code, now, nonce), encoding="utf-8", newline="\n")
        print(f"{c.cid} {result} -> {path}")
    return worst


if __name__ == "__main__":
    sys.exit(main())
