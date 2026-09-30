#!/usr/bin/env python3
"""Gate 24 live checks (MinIO capacity policy), one per acceptance item.

Read-only: the default read-only kubeconfig, the vm-readonly metrics route,
and the repository working tree. Prints raw facts, then one `assert <name>:
ok|FAIL` line per invariant; scripts/capture-gate24-evidence.sh reads the
verdict from the saved output.

Called through Python rather than `kubectl get --raw` in Git Bash on
purpose: MSYS rewrites a PromQL argument containing "/" (for example
mountpoint="/") into a Windows path, and the query then silently returns
zero series. subprocess passes the argument untouched.

Usage: python scripts/gate24-capacity-checks.py C1..C9
"""
import json
import re
import subprocess
import sys
import urllib.parse

import yaml

POLICY = "docs/data-plane/minio-capacity-policy.md"
RULES_FILE = "kubernetes/infrastructure/monitoring/vmalert-deployment.yaml"
VM = "/api/v1/namespaces/monitoring/services/vm-readonly:http/proxy/api/v1/query?query="
GIB = 1024 ** 3
DOMAINS = ["veridex-agent-1", "veridex-agent-2", "veridex-server-1", "veridex-server-2"]

# The capacity figures the policy states (sec. 2-5). Each is asserted to
# appear verbatim in the policy AND in the live rule, so neither can drift
# without a check failing.
WARN, CRIT, STOP = 180 * GIB, 225 * GIB, 240 * GIB
MAX_OBJECTS = 2_000_000
MIN_FREE_ONE_LOSS = 25 * GIB
PV_CAP = "150Gi"

# The deployed quorum rule, whole (vmalert-deployment.yaml).
QUORUM_EXPR = (
    "max(minio_cluster_drive_online_total) < 3\n"
    'or sum(max by (pod) (kube_pod_status_ready{namespace="veridex-object", pod=~"minio-[0-9]+", condition="true"})) < 3\n'
    "or sum(\n"
    '  absent(kube_pod_status_ready{namespace="veridex-object", pod=~"minio-[0-9]+", condition="true"})\n'
    "  and on() (up{job=\"kube-state-metrics\"} == 1)\n"
    '  and on() (count(kube_pod_status_ready{namespace!="veridex-object", condition="true"}) > 0)\n'
    ")"
)

FAILED = []


def check(name, ok):
    print(f"assert {name}: {'ok' if ok else 'FAIL'}")
    if not ok:
        FAILED.append(name)


def kubectl(*args):
    return subprocess.run(["kubectl", *args], check=True, capture_output=True, text=True).stdout


def q(expr):
    """Instant query; returns [(labels, float)]. Raises on an API error."""
    raw = kubectl("get", "--raw", VM + urllib.parse.quote(expr, safe=""))
    d = json.loads(raw)
    if d.get("status") != "success":
        raise RuntimeError(f"query failed: {expr}")
    return [(r["metric"], float(r["value"][1])) for r in d["data"]["result"]]


def one(expr):
    """A query that must yield one value per MinIO server, all identical."""
    vals = {v for _, v in q(expr)}
    return vals.pop() if len(vals) == 1 else None


def policy():
    with open(POLICY, encoding="utf-8") as f:
        return f.read()


def minio_group(rules_yml):
    for g in yaml.safe_load(rules_yml)["groups"]:
        if g["name"] == "minio":
            return {r["alert"]: r for r in g["rules"]}
    return {}


def live_rules():
    raw = kubectl("-n", "monitoring", "get", "configmap", "vmalert-rules", "-o", "json")
    return minio_group(json.loads(raw)["data"]["rules.yml"])


def repo_rules():
    with open(RULES_FILE, encoding="utf-8") as f:
        for doc in yaml.safe_load_all(f):
            if doc and doc.get("kind") == "ConfigMap" and doc["metadata"]["name"] == "vmalert-rules":
                return minio_group(doc["data"]["rules.yml"])
    return {}


def rule(name, expr, for_, severity):
    """The live rule, whole: expression, hold time and severity, and that it
    matches the repository text exactly (live == Git, no hand edit)."""
    live, repo = live_rules().get(name), repo_rules().get(name)
    print(f"rule {name}: expr={live and live['expr'].strip()!r} for={live and live.get('for')} "
          f"severity={live and live['labels']['severity']}")
    check(f"{name} live rule exact", bool(live) and live["expr"].strip() == expr
          and live.get("for") == for_ and live["labels"]["severity"] == severity)
    check(f"{name} live == repository", live is not None and live == repo)
    # The policy's monitoring table (sec. 9) names the same severity.
    check(f"{name} policy table states ({severity})", f"`{name}` ({severity})" in policy())
    # Loaded, not just present in the ConfigMap: vmalert exports one
    # last_evaluation_samples series per rule it currently evaluates. The
    # error counter is not used for this -- it keeps series for rule ids
    # that a reload has since replaced.
    loaded = q(f'vmalert_alerting_rules_last_evaluation_samples{{group="minio",alertname="{name}"}}')
    errs = q(f'increase(vmalert_alerting_rules_errors_total{{group="minio",alertname="{name}"}}[1h])')
    print(f"rule {name}: loaded_in_vmalert={len(loaded)} errors_1h={sum(v for _, v in errs)}")
    check(f"{name} loaded by vmalert once, 0 errors in 1h", len(loaded) == 1 and all(v == 0 for _, v in errs))
    firing = q(f'ALERTS{{alertname="{name}"}}')
    print(f"rule {name}: ALERTS series now={len(firing)}")
    return live


def boundary(name, live, target, fires, quiet):
    """Boundary test of the DEPLOYED rule, not a rewritten one: the live
    expression is evaluated three times over the live series -- as is (must
    be quiet on the healthy set), with `target` replaced by the value on the
    firing side of the threshold (must return series), and by the adjacent
    value on the quiet side (must not). The two values are one unit apart
    (a drive, a byte, an object, or exactly the ratio threshold), and the
    comparison and threshold are left untouched, so a wrong operator
    (`>` for `>=`, `<=` for `<`), a moved threshold or a join that matches
    nothing all fail. What it does not prove: that the real metric moves
    when a drive fails; Gate 13 (G13-C4/C5) exercised that with a real
    instance loss."""
    if not live:
        # No live rule: fail every sub-check rather than query an empty
        # expression, whose answer would depend on the query API.
        for sub in ("boundary target occurs once in the live rule", "quiet on healthy set",
                    "fires on the firing side", "quiet on the adjacent quiet side"):
            check(f"{name} {sub}", False)
        return []
    expr = live["expr"].strip()
    check(f"{name} boundary target occurs once in the live rule", expr.count(target) == 1)
    h = q(expr)
    f = q(expr.replace(target, fires))
    n = q(expr.replace(target, quiet))
    print(f"boundary {name}: healthy={len(h)}  fires[{fires}]={len(f)}  quiet[{quiet}]={len(n)} series")
    check(f"{name} quiet on healthy set", len(h) == 0)
    check(f"{name} fires on the firing side", len(f) > 0)
    check(f"{name} quiet on the adjacent quiet side", len(n) == 0)
    return f


def pinned(metric, value):
    """The metric's own series (labels, joins, max()) with its value pinned."""
    return f"({metric} * 0 + {value})"


def threshold_check(name, label, level, gib_text, value, for_):
    p = policy()
    usage = one("minio_cluster_usage_total_bytes")
    print(f"policy states: {gib_text} / {value} bytes, level {level}")
    print(f"live object bytes: {usage} ({usage / GIB:.3f} GiB), headroom {(value - usage) / GIB:.1f} GiB")
    # One table row: level, GiB figure and byte value together, so a
    # shuffled table cannot pass on substrings found in different rows.
    # Bold markers are emphasis only and are ignored.
    check("policy threshold row (level, GiB, bytes) as one row",
          f"| {label} | {level} | {gib_text} | `{value}` |" in p.replace("**", ""))
    check("threshold ordering warning < critical < write-stop <= 80% of 300 GiB (arithmetic)",
          WARN < CRIT < STOP <= 0.8 * 300 * GIB)
    expr = f"minio_cluster_usage_total_bytes >= {value}"
    live = rule(name, expr, for_, level)
    check("live object bytes reported by all 4 servers", usage is not None
          and len(q("minio_cluster_usage_total_bytes")) == 4)
    m = "minio_cluster_usage_total_bytes"
    boundary(name, live, m, pinned(m, value), pinned(m, value - 1))


def c1():
    threshold_check("MinIOCapacityWarning", "Warning", "P2", "180 GiB (60%)", WARN, "15m")


def c2():
    threshold_check("MinIOCapacityCritical", "Critical", "P2", "225 GiB (75%)", CRIT, "15m")


def c3():
    threshold_check("MinIOCapacityWriteStop", "Write-stop / escalation", "P1", "240 GiB (80%)", STOP, "5m")
    check("policy states write-stop action", "Stop accepting new writes. Page the on-call." in policy())


def c4():
    p = policy()
    check("policy states 25 GiB per surviving domain", "at least 25 GiB free" in p)
    wq = one("minio_cluster_health_erasure_set_write_quorum")
    online = one("minio_cluster_drive_online_total")
    total = one("minio_cluster_drive_total")
    print(f"drives total={total} online={online} write_quorum={wq}")
    check("all drives online now (no pre-existing degradation)", online is not None and online == total)
    check("one-node loss keeps write quorum (drives-1 >= write quorum)",
          None not in (wq, total) and total - 1 >= wq)
    # Set-wide slack the write-stop threshold guarantees, per drive. At EC:2
    # over 4 drives each drive holds half the object bytes' raw footprint
    # spread over 4 -> object_bytes*2/4. At write-stop that is 120 GiB of the
    # 150 GiB cap, leaving 30 GiB >= the 25 GiB minimum.
    per_drive_at_stop = STOP * 2 / 4
    print(f"per-drive raw use at write-stop: {per_drive_at_stop / GIB:.0f} GiB of 150 GiB cap")
    # Arithmetic from the policy's own constants: it cannot fail on live
    # state. A heal at volume under one-node loss is not exercised (sec. 4).
    check("write-stop leaves >= 25 GiB free per drive within the cap (arithmetic, not exercised under load)",
          150 * GIB - per_drive_at_stop >= MIN_FREE_ONE_LOSS)
    fs = {m["node"]: v for m, v in q('node_filesystem_avail_bytes{mountpoint="/"}') if m.get("node") in DOMAINS}
    for n in DOMAINS:
        print(f"filesystem free {n}: {fs.get(n, 0) / GIB:.1f} GiB")
    check("every domain filesystem has >= 25 GiB free now",
          len(fs) == 4 and all(v >= MIN_FREE_ONE_LOSS for v in fs.values()))


def c5():
    p = policy()
    check("policy states 2,000,000 objects", "2,000,000 objects" in p)
    objs = one("minio_cluster_usage_object_total")
    inodes = {m["node"]: v for m, v in q('node_filesystem_files_free{mountpoint="/"}') if m.get("node") in DOMAINS}
    low = min(inodes.values()) if len(inodes) == 4 else 0
    print(f"live objects: {objs}; smallest free inodes: {low:.0f} ({min(inodes, key=inodes.get) if inodes else '?'})")
    print(f"ceiling at the policy's ASSUMED ~3 inodes/object: {low / 3:.0f}")
    check("2,000,000 is below the inode ceiling on the smallest domain", low / 3 > MAX_OBJECTS)
    expr = f"minio_cluster_usage_object_total >= {MAX_OBJECTS}"
    live = rule("MinIOObjectCountHigh", expr, "30m", "P2")
    m = "minio_cluster_usage_object_total"
    boundary("MinIOObjectCountHigh", live, m, pinned(m, MAX_OBJECTS), pinned(m, MAX_OBJECTS - 1))


def c6():
    p = policy()
    check("policy states the 30-minute healing objective",
          "a single-instance heal completes within 30 minutes" in p)
    expr = "max(minio_cluster_health_erasure_set_healing_drives) > 0"
    live = rule("MinIOHealingBacklog", expr, "30m", "P2")
    m = "minio_cluster_health_erasure_set_healing_drives"
    boundary("MinIOHealingBacklog", live, m, pinned(m, 1), pinned(m, 0))


def c7():
    p = policy()
    check("policy states expansion by a new server pool", "new server pool" in p)
    check("policy forbids expanding by PV capacity alone", "Never** expand by raising the PV `capacity` alone" in p)
    pools = {m.get("pool") for m, _ in q("minio_cluster_health_erasure_set_online_drives")}
    sets = {(m.get("pool"), m.get("set")) for m, _ in q("minio_cluster_health_erasure_set_online_drives")}
    nodes = kubectl("get", "nodes", "-o", "jsonpath={.items[*].metadata.name}").split()
    print(f"pools={sorted(pools)} sets={sorted(sets)} nodes={len(nodes)} {sorted(nodes)}")
    check("live layout is one pool, one set (procedure starts from it)", pools == {"0"} and sets == {("0", "0")})
    args = json.dumps(json.loads(kubectl("-n", "veridex-object", "get", "sts", "minio", "-o", "json"))
                      ["spec"]["template"]["spec"]["containers"][0].get("args", []))
    print(f"server args: {args}")
    check("server args name exactly one expansion ({0...3})", len(re.findall(r"\{0\.\.\.3\}", args)) == 1)


def c8():
    p = policy()
    check("policy states the set is sized by its smallest drive", "sizes an erasure set by its smallest drive" in p)
    check("policy forbids unequal PV capacities", "never set unequal PV capacities" in p)
    size = {m["node"]: v for m, v in q('node_filesystem_size_bytes{mountpoint="/"}') if m.get("node") in DOMAINS}
    for n in DOMAINS:
        print(f"filesystem size {n}: {size.get(n, 0) / GIB:.1f} GiB")
    check("domains are unequal (the case the policy covers is real)",
          len(size) == 4 and max(size.values()) > 1.5 * min(size.values()))
    pv = [x for x in json.loads(kubectl("get", "pv", "-o", "json"))["items"]
          if x["spec"].get("storageClassName") == "minio-local"]
    caps = sorted((x["metadata"]["name"], x["spec"]["capacity"]["storage"]) for x in pv)
    print(f"minio PV capacities: {caps}")
    check("four MinIO PVs, all equal at 150Gi", len(caps) == 4 and {c for _, c in caps} == {PV_CAP})
    usable = one("minio_cluster_capacity_usable_total_bytes")
    print(f"MinIO-reported usable: {usable / GIB:.1f} GiB (filesystem-based, not the policy cap)")
    check("MinIO usable > policy 300 GiB, so percentage thresholds would be wrong",
          usable is not None and usable > 300 * GIB)


def c9():
    reload_ok = q("vmalert_config_last_reload_successful")
    loaded = {m["alertname"] for m, _ in q('vmalert_alerting_rules_last_evaluation_samples{group="minio"}')}
    in_cm = set(live_rules())
    print(f"vmalert last reload successful: {[v for _, v in reload_ok]}; "
          f"rules loaded={len(loaded)} in ConfigMap={len(in_cm)}")
    check("vmalert reload successful and loaded MinIO rules == ConfigMap rules",
          [v for _, v in reload_ok] == [1.0] and loaded == in_cm and len(in_cm) > 0)
    up = q('up{job="minio"}')
    print(f"minio scrape targets: {len(up)}, up: {sum(v for _, v in up):.0f}")
    check("4 MinIO targets scraped, all up", len(up) == 4 and all(v == 1 for _, v in up))
    cfg = json.loads(kubectl("-n", "monitoring", "get", "configmap", "vmagent-scrape-config", "-o", "json"))["data"]
    job = next((j for v in cfg.values() for j in (yaml.safe_load(v) or {}).get("scrape_configs", [])
                if j.get("job_name") == "minio"), None)
    print(f"live minio scrape job: {json.dumps(job, sort_keys=True)}")
    tls = (job or {}).get("tls_config", {})
    check("scrape is HTTPS with CA verification, no insecure_skip_verify",
          bool(job) and job.get("scheme") == "https" and tls.get("ca_file") and not tls.get("insecure_skip_verify"))
    # Offline drives, write quorum, healing backlog (the plan's three), plus
    # scrape health so a blind monitor is itself alerted.
    m = "minio_cluster_drive_offline_total"
    live = rule("MinIODrivesOffline", "minio_cluster_drive_offline_total > 0", "2m", "P2")
    boundary("MinIODrivesOffline", live, m, pinned(m, 1), pinned(m, 0))
    # Two drives lost must fire; one lost keeps write quorum and must not.
    # Set-wide, not per server: the per-series rule paged P0 on 2026-09-27
    # when one restarted pod exported a two-drive view while the set held
    # quorum (Gate 13 G13-FINDING-1). Each branch is boundary-tested alone.
    live = rule("MinIOWriteQuorumLost", QUORUM_EXPR, "1m", "P0")
    m = "minio_cluster_drive_online_total"
    boundary("MinIOWriteQuorumLost", live, m, pinned(m, 2), pinned(m, 3))
    # The 2026-09-27 case on live series: ONE real server's series pinned to
    # 2, the others left as they are. Must stay quiet.
    inst = sorted(x.get("instance", "") for x, _ in q(m))
    one_wrong = f'({m}{{instance!="{inst[0]}"}} or ({m}{{instance="{inst[0]}"}} * 0 + 2))' if inst else m
    n = q(live["expr"].strip().replace(m, one_wrong)) if live and inst else [None]
    print(f"one-server-wrong {inst[:1]}: {len(n)} series")
    check("MinIOWriteQuorumLost quiet when one server alone reports 2 drives", bool(inst) and len(n) == 0)
    # Readiness branch alone, drive metric untouched: fewer than three Ready
    # (a sum of 0/1 series) fires, three does not.
    r = 'sum(max by (pod) (kube_pod_status_ready{namespace="veridex-object", pod=~"minio-[0-9]+", condition="true"}))'
    boundary("MinIOWriteQuorumLost (readiness)", live, r, f"({r} * 0 + 2)", f"({r} * 0 + 3)")
    # No MinIO pod-ready series at all (StatefulSet deleted/pruned, every
    # pod unschedulable), kube-state-metrics itself verifiably up (live,
    # queried below) -> branch 3 MUST fire. This is I1 from the Tier 2
    # review of this fix: sum() over an empty selector is empty, not 0, so
    # without branch 3 a full outage paged only MinIOPodCountLow (P2, 5m).
    # `up{job="kube-state-metrics"}` carries no namespace label, so this
    # substitution never touches it -- it stays the real live series.
    gone = q(live["expr"].strip().replace('namespace="veridex-object"', 'namespace="no-such-namespace"')) if live else [None]
    ksm_up = q('up{job="kube-state-metrics"} == 1')
    print(f"pod-series-gone MinIOWriteQuorumLost: {len(gone)} series; kube-state-metrics up: {len(ksm_up)} series")
    check("kube-state-metrics is up for this test to be conclusive", len(ksm_up) >= 1)
    check("MinIOWriteQuorumLost fires when every MinIO pod-ready series is gone but monitoring is up",
          bool(live) and len(gone) == 1)
    # The converse (kube-state-metrics itself down) cannot be exercised live
    # without disrupting the monitoring stack; it is covered only by the
    # unit test (tests/vmalert/minio-write-quorum.test.yml, cases 6 and 10).
    # That outage pages on its own through KubeStateMetricsDown (P0,
    # tests/vmalert/kube-state-metrics.test.yml).
    live = rule("MinIOHealingBacklog", "max(minio_cluster_health_erasure_set_healing_drives) > 0", "30m", "P2")
    m = "minio_cluster_health_erasure_set_healing_drives"
    boundary("MinIOHealingBacklog", live, m, pinned(m, 1), pinned(m, 0))
    fs_expr = ('(\n  node_filesystem_avail_bytes{mountpoint="/"}\n  / node_filesystem_size_bytes{mountpoint="/"}\n'
               ') < 0.15\nand on(node)\nkube_node_labels{label_veridex_io_storage_domain="minio"}')
    live = rule("MinIODomainFilesystemLow", fs_expr, "10m", "P1")
    # Free space pinned to just under 15%, and to exactly 15%, of each
    # node's real size: `< 0.15` must fire on the first and not the second
    # (verified live: (size*0.15)/size evaluates to exactly 0.15 here), so
    # `<=` or a moved threshold fails. The storage-domain join still has to
    # match for anything to fire.
    avail, size = 'node_filesystem_avail_bytes{mountpoint="/"}', 'node_filesystem_size_bytes{mountpoint="/"}'
    tripped = boundary("MinIODomainFilesystemLow", live, avail,
                       f"({size} * (0.15 - 1e-9))", f"({size} * 0.15)")
    check("filesystem alert covers exactly the 4 MinIO domains (not veridex-server-3)",
          sorted(x["node"] for x, _ in tripped) == DOMAINS)
    live = rule("MinIOMetricsMissing", "absent(minio_cluster_drive_online_total)", "15m", "P2")
    # Renaming the metric proves the deployed absent() fires for a series
    # that does not exist. It does not break the real scrape, so it does not
    # prove this metric would disappear if scraping broke.
    m = "minio_cluster_drive_online_total"
    if live:
        expr = live["expr"].strip()
        h, gone = q(expr), q(expr.replace(m, m + "_series_gone"))
    else:
        h, gone = [None], []
    print(f"absent-test MinIOMetricsMissing: healthy={len(h)} series, with series gone={len(gone)}")
    check("MinIOMetricsMissing quiet while metrics flow", len(h) == 0)
    check("MinIOMetricsMissing fires when the series are gone", len(gone) == 1)


if __name__ == "__main__":
    fn = {f"C{i}": globals()[f"c{i}"] for i in range(1, 10)}.get(sys.argv[1] if len(sys.argv) > 1 else "")
    if not fn:
        sys.exit("usage: gate24-capacity-checks.py C1..C9")
    fn()
    print(f"checks failed: {len(FAILED)}")
    sys.exit(1 if FAILED else 0)
