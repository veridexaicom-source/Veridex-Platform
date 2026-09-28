#!/usr/bin/env python3
"""Gate 13 live closure checks that need no credentials and change nothing.

Read-only: the default read-only kubeconfig, the vm-readonly metrics route
and the repository working tree. Prints raw facts, then one `assert <name>:
ok|FAIL` line per invariant; scripts/capture-gate13-evidence.sh reads the
verdict from the saved output.

The acceptance checks G13-C1..C6 are the Go harness
(tools/gate13-minio-acceptance, run by run-gate13.ps1: it needs the MinIO
root credentials and C4 deletes a pod). The checks here cover the rest of
Gate 13's End state and stop condition:

  C7   End state configuration: pinned image, TLS, one erasure set of four
       drives, quota and lifecycle as the server reports them, audit target
       configured (audit events reaching Loki are C12, operator-run)
  C8   heal completes: no drive offline, none healing, after C4/C5
  C9   capacity per Gate 24: not below the safety threshold
  C10  KMS key incident (Gate 22) closed and not regressed
  C11  scheduling per Gate 23, not regressed

Helpers (kubectl, the vm-readonly query, check/FAILED) are Gate 24's, loaded
from scripts/gate24-capacity-checks.py so there is one copy of each.

Usage: python scripts/gate13-closure-checks.py C7..C11
"""
import calendar
import importlib.util
import json
import os
import re
import subprocess
import sys
import time

import yaml

_spec = importlib.util.spec_from_file_location(
    "g24", os.path.join(os.path.dirname(os.path.abspath(__file__)), "gate24-capacity-checks.py"))
g24 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(g24)
check, kubectl, q, FAILED = g24.check, g24.kubectl, g24.q, g24.FAILED

NS = "veridex-object"
LEDGER = "docs/evidence/gate-ledger.md"
DOMAINS = g24.DOMAINS


def sts():
    return json.loads(kubectl("-n", NS, "get", "statefulset", "minio", "-o", "json"))


def container(s):
    cs = [c for c in s["spec"]["template"]["spec"]["containers"] if c["name"] == "minio"]
    return cs[0] if len(cs) == 1 else None


def env(c):
    return {e["name"]: e for e in (c or {}).get("env", [])}


def values(expr):
    return [v for _, v in q(expr)]


def c7():
    s = sts()
    c = container(s)
    args = (c or {}).get("args", [])
    image = (c or {}).get("image", "")
    print(f"image: {image}")
    print(f"args: {args}")
    check("one minio container in the pod template", c is not None)
    check("image pinned by sha256 digest", "@sha256:" in image and len(image.split("@sha256:")[1]) == 64)
    pods = json.loads(kubectl("-n", NS, "get", "pods", "-l", "app.kubernetes.io/name=minio", "-o", "json"))["items"]
    ids = sorted({cs.get("imageID", "").split("@")[-1] for p in pods for cs in p["status"].get("containerStatuses", [])})
    print(f"running image digests: {ids}")
    check("all four pods run the pinned digest",
          len(pods) == 4 and ids == [image.split("@")[-1]])

    # TLS: every peer URL is https, certificates are loaded from the mounted
    # Secret, and cert-manager reports both certificates Ready.
    peers = [a for a in args if "://" in a]
    check("peer URLs are https only", peers != [] and all(a.startswith("https://") for a in peers))
    check("--certs-dir /opt/minio/certs", "--certs-dir" in args
          and args[args.index("--certs-dir") + 1:args.index("--certs-dir") + 2] == ["/opt/minio/certs"])
    mounts = {m["mountPath"]: m["name"] for m in (c or {}).get("volumeMounts", [])}
    vols = {v["name"]: v for v in s["spec"]["template"]["spec"]["volumes"]}
    cert_vol = vols.get(mounts.get("/opt/minio/certs", ""), {})
    print(f"certs volume: {json.dumps(cert_vol, sort_keys=True)}")
    check("certs dir is mounted from Secret minio-tls",
          "minio-tls" in json.dumps(cert_vol.get("secret", cert_vol.get("projected", {}))))
    certs = json.loads(kubectl("-n", NS, "get", "certificates.cert-manager.io", "-o", "json"))["items"]
    ready = {x["metadata"]["name"]: [k["status"] for k in x.get("status", {}).get("conditions", [])
                                     if k["type"] == "Ready"] for x in certs}
    print(f"certificates Ready: {ready}")
    check("certificates minio-ca and minio-tls Ready=True",
          ready.get("minio-ca") == ["True"] and ready.get("minio-tls") == ["True"])
    print("metrics scrape reaches MinIO only over verified TLS: see C9 (Gate 24 C9 asserts it)")

    # Erasure coding: one pool, one set, four drives online, and a write
    # quorum that survives losing one of them.
    sets = {(m.get("pool"), m.get("set")) for m, _ in q("minio_cluster_health_erasure_set_online_drives")}
    online = g24.one("minio_cluster_health_erasure_set_online_drives")
    wq = g24.one("minio_cluster_health_erasure_set_write_quorum")
    rq = g24.one("minio_cluster_health_erasure_set_read_quorum")
    print(f"erasure sets: {sorted(sets)}; online drives={online} write_quorum={wq} read_quorum={rq}")
    check("exactly one erasure set (one server set)", len(sets) == 1)
    check("four drives online in the set", online == 4)
    # Exact values, not just "<= 3" / "< 4": those looser bounds would also
    # admit EC:1 (write quorum 3, read quorum 3 -- no parity), which is not
    # the erasure layout the plan requires on four drives. Four drives at
    # EC:2 is exactly write quorum 3, read quorum 2. Tightened after the
    # Tier 1 review of this check, 2026-09-27.
    check("write quorum is exactly 3 of 4 (EC:2, one loss tolerated)", wq == 3)
    check("read quorum is exactly 2 of 4 (EC:2 parity, not EC:1)", rq == 2)

    # Quota and lifecycle: the bucket-policy CronJob reads both back from the
    # server in the same run, so its newest successful log is applied state.
    jobs = json.loads(kubectl("-n", NS, "get", "jobs", "-o", "json"))["items"]
    done = sorted((j for j in jobs if any(o.get("name") == "minio-bucket-policy" for o in j["metadata"].get("ownerReferences", []))
                   and j.get("status", {}).get("succeeded")),
                  key=lambda j: j["status"].get("completionTime", ""))
    check("minio-bucket-policy has a succeeded Job", bool(done))
    if done:
        j = done[-1]
        ct = j["status"]["completionTime"]
        age = time.time() - calendar.timegm(time.strptime(ct, "%Y-%m-%dT%H:%M:%SZ"))
        # mc draws its tables in UTF-8 box characters; the Windows default
        # code page cannot decode them, so this read names its encoding.
        log = subprocess.run(["kubectl", "-n", NS, "logs", f"job/{j['metadata']['name']}"], check=True,
                             capture_output=True, encoding="utf-8").stdout
        print(f"newest succeeded job: {j['metadata']['name']} completed {ct} ({age:.0f} s ago)")
        print(log)
        check("newest succeeded job completed within 15 minutes", 0 <= age <= 900)
        # Exact values, not just that some quota and some rule exist:
        # tightened after the Tier 1 review of this check, 2026-09-27.
        check("server reports a hard quota of exactly 5.0 GiB on gate13-acceptance",
              "Bucket `gate13-acceptance` has hard quota of 5.0 GiB" in log)
        check("server reports lifecycle rule expire-acceptance-objects-7d, Enabled, 7 days",
              any("expire-acceptance-objects-7d" in l and "Enabled" in l and re.search(r"\b7\b", l)
                  for l in log.splitlines()))

    # Audit: the target is configured in the environment on the live spec.
    e = env(c)
    ae = e.get("MINIO_AUDIT_WEBHOOK_ENABLE", {}).get("value")
    ep = e.get("MINIO_AUDIT_WEBHOOK_ENDPOINT", {}).get("value", "")
    print(f"audit webhook: enable={ae} endpoint={ep}")
    check("audit webhook enabled to fluent-bit-audit",
          ae == "on" and ep.startswith("http://fluent-bit-audit.monitoring.svc"))


def c8():
    total = g24.one("minio_cluster_drive_total")
    online = g24.one("minio_cluster_drive_online_total")
    offline = g24.one("minio_cluster_drive_offline_total")
    healing = values("minio_cluster_health_erasure_set_healing_drives")
    peak = values("max_over_time(minio_cluster_health_erasure_set_healing_drives[3h])")
    offpeak = values("max_over_time(minio_cluster_drive_offline_total[3h])")
    print(f"drives total={total} online={online} offline={offline}")
    print(f"healing drives now (per server): {healing}")
    print(f"peak healing drives, last 3h (per server): {peak}")
    print(f"peak offline drives, last 3h (per server): {offpeak}")
    ready = values('kube_pod_status_ready{namespace="veridex-object", pod=~"minio-[0-9]+", condition="true"}')
    print(f"pods ready (kube-state-metrics): {ready}")
    check("all four drives online, none offline", total == 4 and online == 4 and offline == 0)
    check("no drive healing on any server", len(healing) == 4 and all(v == 0 for v in healing))
    check("four MinIO pods Ready", len(ready) == 4 and all(v == 1 for v in ready))
    firing = q('ALERTS{alertname=~"MinIO.*", alertstate="firing"}')
    print(f"MinIO alerts firing: {[m.get('alertname') for m, _ in firing]}")
    check("no MinIO alert firing", firing == [])


def c9():
    # Gate 24's own checks, unchanged: each asserts its alert is quiet on the
    # live set, i.e. usage is below that threshold, plus one-node-loss
    # headroom and the offline/quorum/healing monitoring.
    for sub in ("C1", "C2", "C3", "C4", "C9"):
        r = subprocess.run([sys.executable, "scripts/gate24-capacity-checks.py", sub],
                           capture_output=True, text=True)
        print(f"==== gate24-capacity-checks.py {sub} (exit {r.returncode})")
        print(r.stdout.rstrip())
        if r.stderr.strip():
            print(r.stderr.rstrip())
        check(f"Gate 24 {sub} still holds (exit 0, 'checks failed: 0')",
              r.returncode == 0 and r.stdout.rstrip().endswith("checks failed: 0"))
    usage = g24.one("minio_cluster_usage_total_bytes")
    print(f"object bytes {usage} ({(usage or 0) / g24.GIB:.3f} GiB); warning at {g24.WARN / g24.GIB:.0f} GiB")
    check("usage below the warning threshold", usage is not None and usage < g24.WARN)


def ledger_rows(table):
    with open(LEDGER, encoding="utf-8") as f:
        text = f.read()
    part = text.split(f"## {table}", 1)[1].split("\n## ", 1)[0]
    return [l for l in part.splitlines() if l.startswith("| ") and not l.startswith("| ---")]


def c10():
    closed = [r for r in ledger_rows("Closed gates") if r.startswith("| 22 |")]
    reopened = [r for r in ledger_rows("Reopen log") if r.split("|")[2].strip() == "22"]
    print(f"ledger Gate 22 rows: {len(closed)}; reopen rows: {len(reopened)}")
    for r in closed:
        print(r[:200])
    check("Gate 22 has a closed-gate row", len(closed) == 1)
    check("Gate 22 not reopened", reopened == [])
    s = sts()
    e = env(container(s))
    ref = e.get("MINIO_KMS_SECRET_KEY", {}).get("valueFrom", {}).get("secretKeyRef", {})
    lit = "value" in e.get("MINIO_KMS_SECRET_KEY", {})
    print(f"MINIO_KMS_SECRET_KEY from secretKeyRef {ref.get('name')}/{ref.get('key')}, literal={lit}")
    print(f"MINIO_KMS_AUTO_ENCRYPTION={e.get('MINIO_KMS_AUTO_ENCRYPTION', {}).get('value')}")
    st = s["status"]
    print(f"replicas={st.get('replicas')} ready={st.get('readyReplicas')} updated={st.get('updatedReplicas')} "
          f"current={st.get('currentRevision')} update={st.get('updateRevision')}")
    check("KMS key from Secret minio-kms-key, never a literal",
          ref == {"name": "minio-kms-key", "key": "kmsSecretKey"} and not lit)
    check("auto-encryption on", e.get("MINIO_KMS_AUTO_ENCRYPTION", {}).get("value") == "on")
    # The wiring check above proves the env var's source; it does not rule
    # out MINIO_KMS_SECRET_KEY_FILE, MINIO_CONFIG_ENV_FILE or envFrom also
    # supplying a key, and it does not prove the committed Secret source is
    # actually SOPS-encrypted rather than, say, a plaintext manifest with a
    # misleading name. Both gaps named by the Tier 1 review of this check,
    # 2026-09-27.
    #
    # A substring count ("ENC[" and "sops:" appear at least twice") was tried
    # first and rejected by the genuine Tier 2 review of the fix, 2026-09-27:
    # a plaintext kmsSecretKey alongside an untouched sops: metadata block
    # still totals 2, so that version would have passed exactly the leak it
    # exists to catch. This parses the YAML instead and checks the specific
    # SOPS invariants: every value under stringData/data is the SOPS AES256
    # ciphertext form (never plaintext), the mac is present in the same
    # form, and both .sops.yaml recipients (not just some recipients) each
    # decrypt one age block.
    kms_file = "kubernetes/platform/object-storage/minio-kms-key.enc.yaml"
    enc_pattern = re.compile(r"^ENC\[AES256_GCM,data:.+,iv:.+,tag:.+,type:\w+\]$")
    sops_recipients = set()
    if os.path.exists(kms_file):
        with open(kms_file, encoding="utf-8") as f:
            doc = yaml.safe_load(f) or {}
        leaves = list((doc.get("stringData") or {}).values()) + list((doc.get("data") or {}).values())
        leaves_encrypted = bool(leaves) and all(isinstance(v, str) and enc_pattern.match(v) for v in leaves)
        mac = ((doc.get("sops") or {}).get("mac")) or ""
        mac_encrypted = bool(enc_pattern.match(mac))
        sops_recipients = {a.get("recipient") for a in (doc.get("sops") or {}).get("age", []) if a.get("enc")}
    else:
        leaves, leaves_encrypted, mac_encrypted = [], False, False
    with open(".sops.yaml", encoding="utf-8") as f:
        sops_cfg = yaml.safe_load(f)
    declared_recipients = set(sops_cfg["creation_rules"][0]["age"].split(","))
    print(f"{kms_file}: {len(leaves)} data/stringData leaf(s), all SOPS-ciphertext={leaves_encrypted}, "
          f"mac SOPS-ciphertext={mac_encrypted}")
    print(f"sops.age recipients: {sorted(sops_recipients)}")
    print(f".sops.yaml declared recipients: {sorted(declared_recipients)}")
    other_env = any(k in e for k in ("MINIO_KMS_SECRET_KEY_FILE", "MINIO_CONFIG_ENV_FILE"))
    has_envfrom = bool(container(s).get("envFrom"))
    print(f"other KMS env var present={other_env}; envFrom present={has_envfrom}")
    check("minio-kms-key.enc.yaml: every data/stringData value is SOPS ciphertext", leaves_encrypted)
    check("minio-kms-key.enc.yaml: sops.mac is SOPS ciphertext", mac_encrypted)
    check("minio-kms-key.enc.yaml: encrypted to exactly both .sops.yaml recipients",
          sops_recipients == declared_recipients and len(declared_recipients) >= 2)
    check("no alternate KMS key source (no MINIO_KMS_SECRET_KEY_FILE/MINIO_CONFIG_ENV_FILE, no envFrom)",
          not other_env and not has_envfrom)
    check("all four pods on the current revision",
          st.get("replicas") == st.get("readyReplicas") == st.get("updatedReplicas") == 4
          and st.get("currentRevision") == st.get("updateRevision"))


def c11():
    r = subprocess.run([sys.executable, "scripts/verify-minio-topology.py"], capture_output=True, text=True)
    print(f"==== verify-minio-topology.py (exit {r.returncode})\n{(r.stdout + r.stderr).rstrip()}")
    check("CI topology guard passes on the tested commit", r.returncode == 0)
    s = sts()
    spec = s["spec"]
    aff = spec["template"]["spec"].get("affinity", {})
    anti = aff.get("podAntiAffinity", {})
    node = aff.get("nodeAffinity", {})
    keys = [t.get("topologyKey") for t in anti.get("requiredDuringSchedulingIgnoredDuringExecution", [])]
    exprs = [x for t in node.get("requiredDuringSchedulingIgnoredDuringExecution", {}).get("nodeSelectorTerms", [])
             for x in t.get("matchExpressions", [])]
    print(f"replicas={spec.get('replicas')} policy={spec.get('podManagementPolicy')}")
    print(f"required anti-affinity keys={keys} preferred anti={anti.get('preferredDuringSchedulingIgnoredDuringExecution')}")
    print(f"required node expressions={exprs} preferred node={node.get('preferredDuringSchedulingIgnoredDuringExecution')}")
    check("four replicas", spec.get("replicas") == 4)
    check("required hostname anti-affinity, no preferred rule",
          keys == ["kubernetes.io/hostname"] and not anti.get("preferredDuringSchedulingIgnoredDuringExecution"))
    check("required node affinity on veridex.io/storage-domain=minio, no preferred rule",
          {"key": "veridex.io/storage-domain", "operator": "In", "values": ["minio"]} in exprs
          and not node.get("preferredDuringSchedulingIgnoredDuringExecution"))
    labelled = sorted(n["metadata"]["name"] for n in json.loads(
        kubectl("get", "nodes", "-l", "veridex.io/storage-domain=minio", "-o", "json"))["items"])
    pods = json.loads(kubectl("-n", NS, "get", "pods", "-l", "app.kubernetes.io/name=minio", "-o", "json"))["items"]
    placed = sorted(p["spec"].get("nodeName", "") for p in pods)
    print(f"labelled nodes: {labelled}\npod nodes: {placed}")
    check("exactly the four domains labelled", labelled == DOMAINS)
    check("one pod on each labelled domain", placed == DOMAINS)
    pdb = json.loads(kubectl("-n", NS, "get", "pdb", "minio", "-o", "json"))
    print(f"pdb minAvailable={pdb['spec'].get('minAvailable')} disruptionsAllowed={pdb['status'].get('disruptionsAllowed')}")
    check("PDB minAvailable 3", pdb["spec"].get("minAvailable") == 3)


if __name__ == "__main__":
    fn = {f"C{i}": globals()[f"c{i}"] for i in range(7, 12)}.get(sys.argv[1] if len(sys.argv) > 1 else "")
    if not fn:
        sys.exit("usage: gate13-closure-checks.py C7..C11")
    fn()
    print(f"checks failed: {len(FAILED)}")
    sys.exit(1 if FAILED else 0)
