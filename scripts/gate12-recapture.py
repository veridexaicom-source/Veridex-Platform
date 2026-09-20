#!/usr/bin/env python3
"""Gate 12 timestamped recapture of the static checks. READ-ONLY by construction.

    python scripts/gate12-recapture.py                       # default kubectl context
    python scripts/gate12-recapture.py --kubeconfig FILE     # any identity that can read
    python scripts/gate12-recapture.py --out DIR

Read-only is enforced in code, not by convention:
  * every kubectl call goes through k(), which refuses any verb outside READ_VERBS
    (get, logs, api-resources, version, and `config view` restricted to jsonpath),
    and refuses --as, --as-group, --token and --raw-config style flags;
  * the script never calls ssh, never writes to the cluster, and only reads git;
  * `--self-check` (also run on every invocation) scans this file's own source for
    mutating kubectl verbs and exits non-zero if one appears.
It writes only under --out (default docs/evidence/gates/gate-12/recapture-<UTC>/).

What it deliberately cannot do read-only: it cannot exec into a pod, so it cannot
re-run `sha256sum -c` on a volume, and it cannot create a pod to do so. Checksum and
write-continuity results are therefore re-derived from the committed raw writer logs
and the recorded outputs, and reported as such.

Exit status: 0 all PASS, 1 any FAIL, 3 no FAIL but some check BLOCKED (identity lacks
read access) or NOT EXERCISED.
"""

import argparse
import datetime
import hashlib
import json
import pathlib
import re
import subprocess
import sys

REPO = pathlib.Path(__file__).resolve().parents[1]
EXPECT_UID = "d7d8a462-c503-49ed-a1e0-899f372f9465"
PLAN = "docs/Engineering Documents/Initial Stages Plan.txt"
NS = "longhorn-system"
STORAGE_NODES = {"veridex-agent-1", "veridex-agent-2", "veridex-server-3"}
MERGED = {"e0be742": "PR #107 disable and mask multipathd",
          "3277119": "PR #106 manager cannot write RBAC objects"}
READ_VERBS = {"get", "logs", "api-resources", "version"}
BAD_FLAGS = ("--as", "--as-group", "--token", "--raw-config")
# Mutating kubectl verbs the self-check looks for inside k(...) calls in this file.
MUTATING = ("apply", "create", "delete", "patch", "replace", "exec", "cp", "label",
            "annotate", "scale", "rollout", "port-forward", "edit", "drain", "cordon",
            "uncordon", "taint", "set", "run", "expose", "auth")

KUBECONFIG = None
EVIDENCE_REF = "origin/docs/gate-12-acceptance-evidence"
EV_DIR = "docs/evidence/gates/gate-12"
NOW = datetime.datetime.now(datetime.timezone.utc)


def k(*args):
    """Run kubectl with a read verb only. Returns (rc, stdout, stderr)."""
    if not args:
        raise SystemExit("k(): no arguments")
    verb = args[0]
    if verb == "config":
        if args[1:3] != ("view", "--minify") or not any(a.startswith("-o") for a in args) \
                or "--raw" in args or not any("jsonpath" in a for a in args):
            raise SystemExit("k(): only `config view --minify -o jsonpath=...` is allowed")
    elif verb not in READ_VERBS:
        raise SystemExit(f"k(): refusing non-read kubectl verb {verb!r}")
    for a in args:
        if a in BAD_FLAGS or any(a.startswith(f + "=") for f in BAD_FLAGS):
            raise SystemExit(f"k(): refusing flag {a!r}")
    cmd = ["kubectl"] + (["--kubeconfig", KUBECONFIG] if KUBECONFIG else []) + list(args)
    p = subprocess.run(cmd, capture_output=True, text=True, timeout=90)
    return p.returncode, p.stdout, p.stderr


def git(*args):
    return subprocess.run(["git", "-C", str(REPO), *args], capture_output=True, text=True).stdout.strip()


def ev_files(pattern_dir):
    """Committed evidence files under EV_DIR/pattern_dir at EVIDENCE_REF (read-only `git ls-tree`)."""
    out = git("ls-tree", "-r", "--name-only", EVIDENCE_REF, f"{EV_DIR}/{pattern_dir}")
    return [x for x in out.splitlines() if x]


def ev_text(path):
    """Contents of a committed evidence file at EVIDENCE_REF (read-only `git show`)."""
    r = subprocess.run(["git", "-C", str(REPO), "show", f"{EVIDENCE_REF}:{path}"], capture_output=True)
    if r.returncode != 0:
        raise SystemExit(f"cannot read {path} at {EVIDENCE_REF}")
    return r.stdout.decode("utf-8")


def kj(*args):
    rc, out, err = k(*args, "-o", "json")
    if rc != 0:
        return None, err.strip().splitlines()[-1] if err.strip() else f"rc={rc}"
    return json.loads(out), None


class Check:
    def __init__(self, cid, title):
        self.cid, self.title, self.result, self.lines, self.cmds = cid, title, "PASS", [], []

    def cmd(self, c): self.cmds.append(c)
    def note(self, s): self.lines.append(s)
    def fail(self, s): self.result = "FAIL"; self.lines.append("FAIL: " + s)
    def block(self, s):
        if self.result == "PASS": self.result = "BLOCKED"
        self.lines.append("BLOCKED: " + s)
    def not_exercised(self, s):
        if self.result == "PASS": self.result = "NOT EXERCISED"
        self.lines.append("NOT EXERCISED: " + s)


def self_check():
    c = Check("SC", "read-only self-check of this script")
    src = pathlib.Path(__file__).read_text(encoding="utf-8")
    calls = re.findall(r"\bk\(\s*\"([a-z-]+)\"", src) + re.findall(r"\bkj\(\s*\"([a-z-]+)\"", src)
    bad = sorted({v for v in calls if v in MUTATING or v not in READ_VERBS | {"config"}})
    c.cmd("regex over this file's k(...)/kj(...) call sites")
    c.note(f"kubectl verbs used: {sorted(set(calls))}")
    if bad:
        c.fail(f"non-read kubectl verbs used: {bad}")
    if re.search(r"\bssh\b\s*\(|subprocess\.run\(\[\s*\"ssh\"", src):
        c.fail("script invokes ssh")
    c.note("k() whitelists: " + ", ".join(sorted(READ_VERBS)) + " and `config view --minify -o jsonpath`")
    return c


def identity():
    c = Check("R0", "target identity, repository state and merged changes")
    rc, uid, err = k("get", "namespace", "kube-system", "-o", "jsonpath={.metadata.uid}")
    c.cmd("kubectl get namespace kube-system -o jsonpath={.metadata.uid}")
    _, srv, _ = k("config", "view", "--minify", "-o", "jsonpath={.clusters[0].cluster.server}")
    c.note(f"api server: {srv}"); c.note(f"kube-system uid: {uid.strip() or err.strip()}")
    if uid.strip() != EXPECT_UID:
        c.fail(f"wrong cluster: expected {EXPECT_UID}")
    head = git("rev-parse", "HEAD")
    c.note(f"repo HEAD: {head}   branch: {git('branch', '--show-current')}")
    for sha, what in MERGED.items():
        ok = subprocess.run(["git", "-C", str(REPO), "merge-base", "--is-ancestor", sha, "HEAD"]).returncode == 0
        c.cmd(f"git merge-base --is-ancestor {sha} HEAD")
        c.note(f"{sha} ({what}) is an ancestor of HEAD: {ok}")
        if not ok:
            c.fail(f"{sha} not contained in HEAD")
    pc = git("log", "-1", "--format=%H", "--", PLAN)
    blob = subprocess.run(["git", "-C", str(REPO), "show", f"{pc}:{PLAN}"], capture_output=True).stdout
    c.note(f"plan_commit: {pc}   plan_sha256 (from git): {hashlib.sha256(blob).hexdigest()}")
    if git("status", "--porcelain", "--", PLAN):
        c.fail("plan has uncommitted changes")
    return c, {"uid": uid.strip(), "server": srv, "head": head, "plan_commit": pc,
               "plan_sha256": hashlib.sha256(blob).hexdigest()}


def longhorn():
    checks = []
    nodes, e1 = kj("get", "nodes.longhorn.io", "-n", NS)
    vols, e2 = kj("get", "volumes.longhorn.io", "-n", NS)
    reps, e3 = kj("get", "replicas.longhorn.io", "-n", NS)
    pods, e4 = kj("get", "pods", "-n", NS)

    c1 = Check("C1", "Pinned Longhorn uses declared disks and at least three eligible nodes")
    c1.cmd("kubectl get nodes.longhorn.io,pods -n longhorn-system -o json")
    if pods is not None:
        imgs = sorted({ct["image"] for p in pods["items"] for ct in p["spec"]["containers"] if "longhorn-manager" in ct["image"] or "longhorn-ui" in ct["image"]})
        c1.note(f"manager/ui images: {imgs}")
        if not imgs or any(not i.endswith("v1.12.1") for i in imgs):
            c1.fail("manager/ui image is not v1.12.1")
    if nodes is None:
        c1.block(f"cannot read nodes.longhorn.io: {e1}")
    else:
        have = {}
        for n in nodes["items"]:
            name = n["metadata"]["name"]; disks = n["spec"].get("disks") or {}
            st = n["status"].get("diskStatus") or {}
            have[name] = disks
            for did, d in disks.items():
                cond = {x["type"]: x["status"] for x in (st.get(did, {}).get("conditions") or [])}
                c1.note(f"{name}: disk {did} path={d.get('path')} allowScheduling={d.get('allowScheduling')} Ready={cond.get('Ready')} Schedulable={cond.get('Schedulable')}")
                if d.get("path") != "/var/lib/longhorn/" or cond.get("Ready") != "True" or cond.get("Schedulable") != "True":
                    c1.fail(f"{name} disk {did} not Ready/Schedulable at /var/lib/longhorn/")
        with_disks = {n for n, d in have.items() if d}
        c1.note(f"nodes with disks: {sorted(with_disks)}; expected exactly {sorted(STORAGE_NODES)}")
        if with_disks != STORAGE_NODES:
            c1.fail("disk-holding nodes differ from the declared storage nodes")
        if len(with_disks) < 3:
            c1.fail("fewer than three eligible domains")
    checks.append(c1)

    c2 = Check("C2", "Replica anti-affinity works")
    c2.cmd("kubectl get volumes.longhorn.io,replicas.longhorn.io -n longhorn-system -o json")
    if vols is None or reps is None:
        c2.block(f"cannot read volumes/replicas: {e2 or e3}")
    else:
        by = {}
        for r in reps["items"]:
            by.setdefault(r["spec"]["volumeName"], []).append(r["spec"].get("nodeID") or "")
        for v in vols["items"]:
            name = v["metadata"]["name"]; want = v["spec"]["numberOfReplicas"]
            placed = [n for n in by.get(name, []) if n]
            dup = len(placed) != len(set(placed))
            c2.note(f"{name}: requested {want}, placed on {sorted(placed)}{'  DUPLICATE NODE' if dup else ''}")
            if dup:
                c2.fail(f"{name} has two replicas on one node")
        c2.note("static check over existing volumes; the adversarial 4-replica-on-3-nodes case ran once (see drill evidence) and is not repeatable read-only")
    checks.append(c2)

    c5 = Check("C5", "Preflight: Longhorn node conditions")
    c5.cmd("kubectl get nodes.longhorn.io -n longhorn-system -o json")
    if nodes is None:
        c5.block(f"cannot read nodes.longhorn.io: {e1}")
    else:
        want = ("Ready", "Schedulable", "Multipathd", "KernelModulesLoaded", "RequiredPackages")
        for n in sorted(nodes["items"], key=lambda x: x["metadata"]["name"]):
            cond = {x["type"]: x["status"] for x in n["status"]["conditions"]}
            row = {t: cond.get(t) for t in want}
            c5.note(f"{n['metadata']['name']}: {row}")
            for t, v in row.items():
                if v != "True":
                    c5.fail(f"{n['metadata']['name']} {t}={v}")
        c5.note("longhornctl check preflight is NOT run by this script (it deploys a temporary DaemonSet); see the separate preflight evidence")
    checks.append(c5)
    return checks


def storage_class():
    c = Check("C4", "Default StorageClass selection is deliberate")
    c.cmd("kubectl get storageclass,pvc -A -o json")
    scs, e = kj("get", "storageclass")
    if scs is None:
        c.block(f"cannot read storageclass: {e}"); return c
    defaults = [s["metadata"]["name"] for s in scs["items"]
                if (s["metadata"].get("annotations") or {}).get("storageclass.kubernetes.io/is-default-class") == "true"]
    c.note(f"storage classes: {[s['metadata']['name'] for s in scs['items']]}; default class(es): {defaults or 'none'}")
    if defaults:
        c.fail(f"a default StorageClass exists: {defaults}")
    pvcs, e = kj("get", "pvc", "-A")
    if pvcs is not None:
        nodef = [p for p in pvcs["items"] if p["metadata"]["name"] == "acc-nodefault"]
        for p in nodef:
            c.note(f"adversarial PVC acc-nodefault (no storageClassName): phase={p['status'].get('phase')}")
            if p["status"].get("phase") != "Pending":
                c.fail("PVC without a class is not Pending")
        if not nodef:
            c.not_exercised("fixture PVC acc-nodefault is gone, so the no-default behaviour cannot be re-observed")
    return c


def c3():
    c = Check("C3", "MinIO paths are excluded")
    c.cmd("kubectl get pv,pods -A -o json")
    pvs, e = kj("get", "pv")
    if pvs is None:
        c.block(f"cannot read pv: {e}"); return c
    lh = [p for p in pvs["items"] if p["spec"].get("csi", {}).get("driver") == "driver.longhorn.io"]
    minio_pv = [p["metadata"]["name"] for p in lh if "minio" in json.dumps(p["spec"].get("claimRef", {})).lower()]
    ns, _ = kj("get", "namespace")
    minio_ns = [n["metadata"]["name"] for n in (ns or {"items": []})["items"] if "minio" in n["metadata"]["name"]]
    c.note(f"Longhorn PVs: {len(lh)}, all in namespaces {sorted({p['spec']['claimRef']['namespace'] for p in lh})}")
    c.note(f"MinIO-claimed Longhorn PVs: {minio_pv or 'none'}; namespaces with 'minio' in the name: {minio_ns or 'none'}")
    if minio_pv:
        c.fail(f"MinIO is backed by Longhorn: {minio_pv}")
    c.not_exercised("no MinIO deployment exists, so exclusion cannot be shown behaviourally; deferred to Gate 13")
    return c


def rbac():
    c = Check("RBAC", "The Longhorn manager cannot write RBAC objects (effective rules, computed from live objects)")
    c.cmd("kubectl get clusterrole longhorn-role; kubectl get role longhorn -n longhorn-system; kubectl get clusterrolebinding,rolebinding -A")
    cr, e1 = kj("get", "clusterrole", "longhorn-role")
    ro, e2 = kj("get", "role", "longhorn", "-n", NS)
    crb, e3 = kj("get", "clusterrolebinding")
    rb, e4 = kj("get", "rolebinding", "-n", NS)
    if cr is None or ro is None or crb is None:
        c.block(f"cannot read RBAC objects: {e1 or e2 or e3}"); return c
    RB = {"roles", "rolebindings", "clusterroles", "clusterrolebindings"}
    for label, obj in (("ClusterRole longhorn-role", cr), ("Role longhorn", ro)):
        for r in obj["rules"]:
            if "rbac.authorization.k8s.io" in r.get("apiGroups", []) and RB & set(r.get("resources", [])):
                c.note(f"{label}: {r['resources']} verbs {r['verbs']}")
                if not set(r["verbs"]) <= {"get", "list", "watch"}:
                    c.fail(f"{label} can write {r['resources']}: {r['verbs']}")
            if "*" in r.get("verbs", []):
                if label.startswith("Role "):
                    # veridex-deny-wildcard-roles governs namespaced Roles in longhorn-system.
                    c.fail(f"{label} still has a wildcard verb on {r.get('resources')}")
                else:
                    # Upstream operator rights on non-RBAC resources, retained on purpose
                    # (documented residual trust in docs/architecture/longhorn.md).
                    c.note(f"info: {label} keeps a wildcard verb on non-RBAC resources {r.get('resources')[:4]}")
        c.note(f"{label}: no bind/escalate/impersonate verbs: {not any(v in ('bind','escalate','impersonate') for r in obj['rules'] for v in r['verbs'])}")
        if any(v in ("bind", "escalate", "impersonate") for r in obj["rules"] for v in r["verbs"]):
            c.fail(f"{label} grants bind/escalate/impersonate")
    for b in crb["items"] + ((rb or {"items": []})["items"]):
        subs = [s for s in b.get("subjects") or [] if s.get("namespace") == NS]
        if b["roleRef"]["name"] == "cluster-admin" and subs:
            c.fail(f"{b['metadata']['name']} binds cluster-admin to {subs}")
    bound = [f"{b['kind'] if 'kind' in b else 'binding'}:{b['metadata']['name']}" for b in crb["items"] if b["roleRef"]["name"] == "longhorn-role"]
    c.note(f"ClusterRoleBindings to longhorn-role: {bound}")
    c.note("effective-permission matrix is computed from the rules above; `kubectl auth can-i --as` needs impersonation and is not used")
    return c


def health():
    c = Check("H", "Longhorn workload health, GitOps state and RBAC errors in logs")
    c.cmd("kubectl get pods -n longhorn-system; kubectl get applications -n argocd; kubectl logs <every pod> --all-containers --since=6h")
    pods, e = kj("get", "pods", "-n", NS)
    if pods is None:
        c.block(f"cannot read pods: {e}"); return c
    bad = [p["metadata"]["name"] for p in pods["items"] if p["status"]["phase"] != "Running" or not all(s["ready"] for s in p["status"].get("containerStatuses", []))]
    c.note(f"pods in {NS}: {len(pods['items'])}; not Running/Ready: {bad or 'none'}")
    if bad:
        c.fail(f"pods not Running and Ready: {bad}")
    apps, e = kj("get", "applications.argoproj.io", "-n", "argocd")
    if apps is not None:
        for a in apps["items"]:
            s = f"{a['status']['sync']['status']}/{a['status']['health']['status']}"
            c.note(f"argo {a['metadata']['name']}: {s}")
            if a["metadata"]["name"] == "longhorn" and s != "Synced/Healthy":
                c.fail(f"argo app longhorn is {s}")
    total = 0
    for p in pods["items"]:
        rc, out, _ = k("logs", "-n", NS, p["metadata"]["name"], "--all-containers", "--since=6h")
        total += len(re.findall(r"is forbidden|forbidden:", out, re.I))
    c.note(f"lines matching 'forbidden' in the last 6h across {len(pods['items'])} pods: {total}")
    if total:
        c.fail(f"{total} forbidden lines in Longhorn logs")
    return c


def alerts():
    c = Check("C12a", "Alert rules installed; delivery records present")
    c.cmd("kubectl get configmap vmalert-rules -n monitoring; kubectl logs deploy/alert-sink -n monitoring")
    cm, e = kj("get", "configmap", "vmalert-rules", "-n", "monitoring")
    if cm is None:
        c.block(f"cannot read vmalert-rules: {e}"); return c
    rules = cm["data"]["rules.yml"]
    m = re.search(r"- name: longhorn\n(.*?)(?=\n      - name: |\Z)", rules, re.S)
    grp = m.group(1) if m else ""
    names = re.findall(r"- alert: (\w+)", grp)
    c.note(f"longhorn rule group alerts: {names}")
    for need in ("LonghornVolumeDegraded", "LonghornVolumeFaulted", "LonghornNodeNotReady", "LonghornDiskUsageHigh", "LonghornMetricsMissing"):
        if need not in names:
            c.fail(f"rule {need} missing")
    dm = re.search(r"alert: LonghornVolumeDegraded\n(.*?)(?=\n          - alert:|\Z)", grp, re.S)
    if dm and not re.search(r"for: 1m\b", dm.group(1)):
        c.fail("LonghornVolumeDegraded `for:` is not 1m")
    c.note("LonghornVolumeDegraded for: 1m (unchanged from the merged rule)" if dm and re.search(r"for: 1m\b", dm.group(1)) else "for: could not be read")
    rc, out, err = k("logs", "-n", "monitoring", "deploy/alert-sink", "--since=48h")
    recs = [json.loads(l) for l in out.splitlines() if "LonghornVolumeDegraded" in l and l.startswith("{")]
    for r in recs:
        c.note(f"alert-sink: {r['batch']['status'].upper():8} receiver={r['batch']['receiver']} volume={r['labels'].get('volume')} startsAt={r['startsAt']} delivered={r['ts']}")
    if not recs:
        c.block("no LonghornVolumeDegraded records in the alert-sink log (container log rotated?); the committed raw copy is the record")
    c.note("firing of LonghornVolumeDegraded is exercised; LonghornDiskUsageHigh, LonghornVolumeFaulted, LonghornNodeNotReady and LonghornMetricsMissing are installed and evaluable but not shown to fire")
    return c


EXPECTED_EVIDENCE = [
    "results.md", "verifier-package.md", "drill-node-failure.md", "alert-sustained-degradation.md",
    "capacity-alert-firing.md", "multipathd-disable.md", "preflight-longhornctl.md",
    "rbac-free-operation.md", "acceptance-c2-c6-c8.md",
]
EXPECTED_RAW = [
    "raw/drill-timeline-2026-09-20.jsonl", "raw/drill-writer-counter3.log",
    "raw/alert-test-timeline-2026-09-20.jsonl", "raw/degrade-writer-counter.log",
    "raw/alert-sink-delivered-2026-09-20.jsonl", "raw/capacity-alert-sink-delivered-2026-09-20.jsonl",
    "raw/multipathd-disable-playbook-2026-09-20.txt", "raw/nfs-module-playbook-2026-09-20.txt",
    "raw/longhornctl-check-preflight-2026-09-20.txt",
    "raw/longhornctl-check-preflight-run2-after-nfs-2026-09-20.txt",
    "raw/c6-c8-c2-capture-2026-09-20.txt", "raw/c6c8-capture.sh", "raw/disk-capacity-at-c2-2026-09-20.txt",
]


def completeness():
    """Every evidence file the results cite must actually be committed at the evidence ref.

    Added after an independent verifier found two raw counter logs missing from every commit:
    .gitignore's `*.log` had silently excluded them and nothing noticed.
    """
    c = Check("E", "Evidence completeness at the evidence ref")
    c.cmd(f"git ls-tree -r --name-only {EVIDENCE_REF} {EV_DIR}")
    have = set(git("ls-tree", "-r", "--name-only", EVIDENCE_REF, EV_DIR).splitlines())
    c.note(f"evidence ref: {EVIDENCE_REF} = {git('rev-parse', EVIDENCE_REF)}; {len(have)} files under {EV_DIR}")
    for rel in EXPECTED_EVIDENCE + EXPECTED_RAW:
        if f"{EV_DIR}/{rel}" not in have:
            c.fail(f"missing at the evidence ref: {rel}")
    if not any("/recapture-" in h for h in have):
        c.fail("no recapture-* output directory committed")
    return c


def raw_data():
    c = Check("D", "Write continuity and the raw capture, re-derived from committed raw files")
    c.cmd(f"git show {EVIDENCE_REF}:{EV_DIR}/raw/* (counter logs, timelines, capture output)")
    c.note(f"evidence ref: {EVIDENCE_REF} = {git('rev-parse', EVIDENCE_REF)}")
    have = set(ev_files("raw"))

    def secs(t):
        h, m, x = map(int, t.split(":")); return h * 3600 + m * 60 + x
    counters = [f"{EV_DIR}/raw/drill-writer-counter3.log", f"{EV_DIR}/raw/degrade-writer-counter.log"]
    for f in counters:
        if f not in have:
            c.fail(f"required counter log is not committed: {f}")
            continue
        rows = [l.split() for l in ev_text(f).splitlines() if l.strip()]
        if not rows:
            c.fail(f"{f} is empty")
            continue
        nums = [int(r[0]) for r in rows]; ts = [secs(r[1]) for r in rows]
        gaps = [(ts[i] - ts[i - 1] + 86400) % 86400 for i in range(1, len(ts))]
        ok = nums == list(range(1, len(nums) + 1))
        c.note(f"{pathlib.PurePosixPath(f).name}: {len(nums)} entries, consecutive 1..N: {ok}, largest gap {max(gaps)} s")
        if not ok:
            c.fail(f"{f}: counter not consecutive")
    tl = f"{EV_DIR}/raw/alert-test-timeline-2026-09-20.jsonl"
    if tl not in have:
        c.fail("alert-test timeline is not committed")
    else:
        rows = [json.loads(l) for l in ev_text(tl).splitlines() if l.strip()]
        first = next((r["t"] for r in rows if r["vol"].endswith("degraded")), None)
        fired = next((r["t"] for r in rows if isinstance(r["vmalert"], list) and any(a.startswith("firing") for a in r["vmalert"])), None)
        healed = next((r["t"] for r in rows if r["t"] > (first or "") and r["vol"].endswith("healthy")), None)
        c.note(f"alert test: first degraded row {first}, first firing row {fired}, healthy again {healed}")
        if not (first and fired and healed):
            c.fail("alert-test timeline lacks degraded, firing or healed rows")
    cap = f"{EV_DIR}/raw/c6-c8-c2-capture-2026-09-20.txt"
    if cap not in have:
        c.fail("the scripted C6-C8/C2 capture output is not committed")
    else:
        t = ev_text(cap)
        w = re.search(r"WRITTEN ([0-9a-f]{64}) blob", t)
        r = re.search(r"blob: OK\s+([0-9a-f]{64})  blob", t)
        c.note(f"capture: checksum written {w.group(1)[:12] if w else None}..., checksum verified on the reader {r.group(1)[:12] if r else None}...")
        if not (w and r and w.group(1) == r.group(1)):
            c.fail("the checksum written does not match the checksum verified after the reschedule, or one is missing")
        n = re.search(r"distinct scheduled nodes: (\d+) of (\d+) scheduled replicas", t)
        if not n or n.group(1) != n.group(2) or "(unscheduled)" not in t:
            c.fail("C2 adversarial output does not show distinct nodes plus an unscheduled fourth replica")
        else:
            c.note(f"C2 adversarial: {n.group(1)} of {n.group(2)} scheduled replicas on distinct nodes, plus an unscheduled replica")
    c.not_exercised("checksums of the drill volumes cannot be re-run read-only (no exec, no pod creation); only the raw capture's own written-vs-verified checksum is compared")
    return c


def main():
    global KUBECONFIG, EVIDENCE_REF
    ap = argparse.ArgumentParser()
    ap.add_argument("--kubeconfig"); ap.add_argument("--out"); ap.add_argument("--evidence-ref", default=EVIDENCE_REF); ap.add_argument("--self-check", action="store_true")
    a = ap.parse_args()
    KUBECONFIG = a.kubeconfig; EVIDENCE_REF = a.evidence_ref
    sc = self_check()
    if a.self_check:
        print(sc.result, *sc.lines, sep="\n  "); return 0 if sc.result == "PASS" else 1
    ts = NOW.strftime("%Y%m%dT%H%M%SZ")
    out = pathlib.Path(a.out) if a.out else REPO / "docs/evidence/gates/gate-12" / f"recapture-{ts}"
    out.mkdir(parents=True, exist_ok=True)
    idc, ident = identity()
    checks = [sc, idc] + longhorn() + [storage_class(), c3(), rbac(), health(), alerts(), completeness(), raw_data()]
    hdr = lambda c: (f"```yaml\ngate: 12\ncheck: G12-{c.cid}\ncaptured_utc: {NOW.strftime('%Y-%m-%dT%H:%M:%SZ')}\n"
                     f"repo_commit: {ident['head']}\nplan_commit: {ident['plan_commit']}\nplan_sha256: {ident['plan_sha256']}\n"
                     f"target_identity: kube-system UID {ident['uid']}; API {ident['server']}\ncaptured_by: agent (scripts/gate12-recapture.py)\n"
                     f"command: {'; '.join(c.cmds) or 'n/a'}\nexit_status: {0 if c.result == 'PASS' else 1}\nproof_class: live\nresult: {c.result}\n"
                     f"limitations: see NOT EXERCISED / BLOCKED lines below\n```\n\n")
    rows = []
    for c in checks:
        (out / f"{c.cid}.md").write_text(hdr(c) + f"# {c.title}\n\n" + "\n".join(f"- {l}" for l in c.lines) + "\n", encoding="utf-8", newline="\n")
        rows.append(f"| {c.cid} | {c.title} | **{c.result}** |")
    (out / "SUMMARY.md").write_text(f"# Gate 12 recapture {ts}\n\nrepo HEAD `{ident['head']}`; identity via `{'--kubeconfig' if KUBECONFIG else 'default context'}`.\n\n| Check | Title | Result |\n|---|---|---|\n" + "\n".join(rows) + "\n", encoding="utf-8", newline="\n")
    print("\n".join(rows)); print(f"\nwritten to {out}")
    res = {c.result for c in checks}
    return 1 if "FAIL" in res else (3 if res - {"PASS"} else 0)


if __name__ == "__main__":
    sys.exit(main())
