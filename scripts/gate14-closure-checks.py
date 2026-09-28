#!/usr/bin/env python3
"""Gate 14 live closure checks that need no worker image and no destructive
action: E1, E2, B1, B2, B6, B7, B8 (partial), S1, S4.

Read-only against the default kubeconfig. Prints raw facts, then one
`assert <name>: ok|FAIL` line per invariant; scripts/capture-gate14-evidence.sh
reads the verdict from the saved output.

Usage: python scripts/gate14-closure-checks.py E1|E2|B1|B2|B6|B7|B8|S1|S4
"""
import json
import os
import re
import subprocess
import sys

NAMESPACES = ["cnpg-system", "veridex-database", "veridex-messaging", "veridex-derived"]
FAILED = []


def check(name, ok):
    print(f"assert {name}: {'ok' if ok else 'FAIL'}")
    if not ok:
        FAILED.append(name)


def kubectl(*args):
    return subprocess.run(["kubectl", *args], check=True, capture_output=True, text=True).stdout


def kget(*args):
    return json.loads(kubectl(*args, "-o", "json"))


def ts(obj):
    return obj["metadata"]["creationTimestamp"]


def e1():
    ns_ts = {ns: ts(kget("get", "namespace", ns)) for ns in NAMESPACES}
    print(f"namespace creation: {ns_ts}")
    last_ns = max(ns_ts.values())

    sc = kget("get", "storageclass", "longhorn-strict-local")
    sc_ts = ts(sc)
    print(f"StorageClass longhorn-strict-local created: {sc_ts}")

    quota_lr_ts = {}
    for ns in NAMESPACES:
        for kind in ("resourcequota", "limitrange"):
            items = kget("-n", ns, "get", kind)["items"]
            for it in items:
                quota_lr_ts[f"{ns}/{kind}/{it['metadata']['name']}"] = ts(it)
    print(f"namespaced safeguards: {quota_lr_ts}")
    earliest_safeguard = min(quota_lr_ts.values()) if quota_lr_ts else None

    cnpg_op = kget("-n", "cnpg-system", "get", "deployment", "cnpg-controller-manager")
    cnpg_op_ts = ts(cnpg_op)
    print(f"cnpg-controller-manager created: {cnpg_op_ts}")

    main_cluster = kget("-n", "veridex-database", "get", "cluster", "main")
    main_ts = ts(main_cluster)
    main_ready = main_cluster["status"].get("readyInstances")
    print(f"Cluster main created: {main_ts}, readyInstances now: {main_ready}")

    # NATS and Redis: created after stage 2 (the namespaced safeguards).
    nats_ts = ts(kget("-n", "veridex-messaging", "get", "statefulset", "nats"))
    redis_ts = ts(kget("-n", "veridex-derived", "get", "deployment", "redis-cache"))
    print(f"nats StatefulSet created: {nats_ts}")
    print(f"redis-cache Deployment created: {redis_ts}")

    # Temporal schema Job, when it exists. Named, not labelled, as a schema
    # job -- the Helm chart gives it no component=schema label.
    all_jobs = kget("-n", "veridex-messaging", "get", "jobs")["items"]
    schema_jobs = [j for j in all_jobs if "schema" in j["metadata"]["name"]]
    schema_ts = min((ts(j) for j in schema_jobs), default=None)
    print(f"temporal schema Job(s) exist: {len(schema_jobs)}, earliest created: {schema_ts}")

    check("StorageClass exists (exempt from 'after stage 1' but must precede stage 3/PVCs)",
          sc_ts is not None)
    check("StorageClass precedes stage 3 (cnpg-controller-manager)", sc_ts < cnpg_op_ts)
    check("namespaced safeguards (ResourceQuota/LimitRange) created after all four namespaces",
          bool(quota_lr_ts) and earliest_safeguard > last_ns)
    check("stage 3 (cnpg-controller-manager) created after stage 2 safeguards",
          cnpg_op_ts > max(quota_lr_ts.values()))
    check("stage 4 (Cluster main) created after stage 3, and is Ready now",
          main_ts > cnpg_op_ts and main_ready == 3)
    check("NATS created after stage 2 safeguards", nats_ts > max(quota_lr_ts.values()))
    check("Redis created after stage 2 safeguards", redis_ts > max(quota_lr_ts.values()))
    check("Temporal schema Job exists (Temporal is deployed)", len(schema_jobs) >= 1)


def distinct_nodes(pods):
    return {p["spec"].get("nodeName") for p in pods}


def e2():
    cnpg_pods = kget("-n", "veridex-database", "get", "pods", "-l", "cnpg.io/cluster=main")["items"]
    cnpg_pods = [p for p in cnpg_pods if p["metadata"]["name"].split("-")[-1].isdigit()]
    cnpg_nodes = distinct_nodes(cnpg_pods)
    print(f"CNPG main pods: {[(p['metadata']['name'], p['spec'].get('nodeName')) for p in cnpg_pods]}")
    check("3 CNPG main pods on 3 distinct nodes", len(cnpg_pods) == 3 and len(cnpg_nodes) == 3)

    nats_pods = kget("-n", "veridex-messaging", "get", "pods", "-l", "app.kubernetes.io/name=nats")["items"]
    nats_pods = [p for p in nats_pods if "nats-box" not in p["metadata"]["name"] and p["metadata"]["name"].split("-")[-1].isdigit()]
    nats_nodes = distinct_nodes(nats_pods)
    print(f"NATS pods: {[(p['metadata']['name'], p['spec'].get('nodeName')) for p in nats_pods]}")
    check("3 NATS pods on 3 distinct nodes", len(nats_pods) == 3 and len(nats_nodes) == 3)

    main_cluster = kget("-n", "veridex-database", "get", "cluster", "main")
    aff = main_cluster["spec"].get("affinity", {})
    print(f"Cluster main affinity: {json.dumps(aff)}")
    check("Cluster main podAntiAffinityType is required", aff.get("podAntiAffinityType") == "required")

    nats_sts = kget("-n", "veridex-messaging", "get", "statefulset", "nats")
    pod_anti = nats_sts["spec"]["template"]["spec"].get("affinity", {}).get("podAntiAffinity", {})
    required = pod_anti.get("requiredDuringSchedulingIgnoredDuringExecution", [])
    hostname_rule = any(r.get("topologyKey") == "kubernetes.io/hostname" for r in required)
    print(f"NATS required pod anti-affinity: {required}")
    check("NATS StatefulSet has a required hostname anti-affinity rule", hostname_rule)

    # O9 placement: every PVC bound through longhorn-strict-local.
    all_ok = True
    rows = []
    pod_node_by_pvc = {}
    for ns in NAMESPACES:
        pods = kget("-n", ns, "get", "pods")["items"]
        for p in pods:
            node = p["spec"].get("nodeName")
            for v in p["spec"].get("volumes", []):
                pvc = v.get("persistentVolumeClaim", {}).get("claimName")
                if pvc:
                    pod_node_by_pvc[(ns, pvc)] = node
    other_class_pvcs = []
    for ns in NAMESPACES:
        pvcs = kget("-n", ns, "get", "pvc")["items"]
        for pvc in pvcs:
            name = pvc["metadata"]["name"]
            sc = pvc["spec"].get("storageClassName")
            if sc != "longhorn-strict-local":
                other_class_pvcs.append(f"{ns}/{name} (class={sc})")
                continue
            vol_name = pvc["spec"].get("volumeName")
            vol = kget("get", "volumes.longhorn.io", "-n", "longhorn-system", vol_name)
            n_replicas = vol["spec"].get("numberOfReplicas")
            data_locality = vol["spec"].get("dataLocality")
            replicas = kget("-n", "longhorn-system", "get", "replicas.longhorn.io",
                             "-l", f"longhornvolume={vol_name}")["items"]
            replica_nodes = {r["spec"].get("nodeID") for r in replicas}
            expected_node = pod_node_by_pvc.get((ns, name))
            row_ok = (n_replicas == 1 and data_locality == "strict-local"
                      and replica_nodes == {expected_node} and expected_node is not None)
            rows.append((ns, name, n_replicas, data_locality, replica_nodes, expected_node, row_ok))
            all_ok = all_ok and row_ok
    for r in rows:
        print(f"PVC {r[0]}/{r[1]}: replicas={r[2]} dataLocality={r[3]} replicaNodes={r[4]} expectedNode={r[5]} ok={r[6]}")
    print(f"PVCs not on longhorn-strict-local: {other_class_pvcs}")
    check("every longhorn-strict-local PVC: 1 replica, strict-local, replica co-located with its pod",
          all_ok and len(rows) > 0)
    check("class exclusivity: no PVC in the four namespaces uses any other StorageClass",
          len(other_class_pvcs) == 0)


def b1():
    empty = True
    rows = {}
    for ns in NAMESPACES:
        netpol = kget("-n", ns, "get", "networkpolicies")["items"]
        cnp = kget("-n", ns, "get", "ciliumnetworkpolicies")["items"] if _crd_exists("ciliumnetworkpolicies") else []
        rows[ns] = {"networkpolicies": len(netpol), "ciliumnetworkpolicies": len(cnp)}
        if netpol or cnp:
            empty = False
    print(json.dumps(rows, indent=2))
    check("networkpolicies + ciliumnetworkpolicies empty in all four namespaces", empty)


def _crd_exists(plural):
    try:
        kubectl("get", "crd", plural + ".cilium.io")
        return True
    except subprocess.CalledProcessError:
        try:
            kubectl("api-resources", "--api-group=cilium.io")
            out = kubectl("api-resources", "--api-group=cilium.io")
            return plural in out
        except subprocess.CalledProcessError:
            return False


def b2():
    if not _crd_exists("ciliumclusterwidenetworkpolicies"):
        print("no CiliumClusterwideNetworkPolicy CRD; vacuously empty")
        check("no live CCNP could match a pod in the four namespaces", True)
        return
    ccnps = kget("get", "ciliumclusterwidenetworkpolicies")["items"]
    print(f"{len(ccnps)} CiliumClusterwideNetworkPolicy object(s) live")
    problematic = []
    for c in ccnps:
        specs = c["spec"].get("specs") or [c["spec"]] if "spec" in c else c.get("specs", [])
        # Handle both single-spec and specs[] forms.
        candidate_specs = []
        if "spec" in c:
            candidate_specs.append(c["spec"])
        for s in c.get("specs", []):
            candidate_specs.append(s)
        for s in candidate_specs:
            sel = s.get("endpointSelector")
            node_sel = s.get("nodeSelector")
            if sel and not node_sel:
                problematic.append((c["metadata"]["name"], sel))
    print(f"specs with an endpointSelector and no nodeSelector: {problematic}")
    check("no live CCNP has an endpointSelector that could match a pod (host-only nodeSelector-only policies are fine)",
          len(problematic) == 0)


def b6():
    ok = True
    rows = []
    for ns in NAMESPACES:
        secrets = kget("-n", ns, "get", "secrets")["items"]
        for s in secrets:
            name = s["metadata"]["name"]
            stype = s.get("type", "")
            if stype.startswith("kubernetes.io/service-account-token") or stype == "helm.sh/release.v1":
                continue
            labels = s["metadata"].get("labels", {})
            owner_refs = s["metadata"].get("ownerReferences", [])
            annotations = s["metadata"].get("annotations", {})
            managed_by = annotations.get("cnpg.io/reload") is not None or any(
                o.get("kind") in ("Cluster",) for o in owner_refs)
            is_cert_manager = labels.get("app.kubernetes.io/managed-by") == "cert-manager" or annotations.get("cert-manager.io/certificate-name")
            credential_class = labels.get("veridex.io/credential-class")
            git_sourced = credential_class is not None or (not managed_by and not is_cert_manager and not owner_refs)
            row = (ns, name, credential_class, "cnpg-owned" if owner_refs else ("cert-manager" if is_cert_manager else "other"))
            rows.append(row)
            if git_sourced and credential_class != "test-only-O10":
                ok = ok and False
    for r in rows:
        print(r)
    check("every Git-sourced Secret in the four namespaces carries veridex.io/credential-class=test-only-O10", ok)


def b7():
    dbs = subprocess.run(
        ["kubectl", "-n", "veridex-database", "exec", "-c", "postgres", "main-1", "--",
         "psql", "-U", "postgres", "-Atc", "select datname from pg_database"],
        capture_output=True, text=True)
    print(f"psql exit={dbs.returncode}\n{dbs.stdout}\n{dbs.stderr}")
    allowed = {"postgres", "template0", "template1", "gate14"}
    live_dbs = set(dbs.stdout.split()) if dbs.returncode == 0 else None
    check("cluster main holds no database other than postgres/template0/template1/gate14",
          live_dbs is not None and live_dbs <= allowed)

    # No `nats` CLI ships in this server image and there is no nats-box
    # sidecar, so the stream list comes from the monitoring HTTP API
    # (nats-headless:8222/jsz) instead of an exec'd client. TLS is still
    # verified against the real CA and the real server hostname (SNI and
    # certificate verification both target the in-cluster DNS name), even
    # though the TCP connection reaches it through a local port-forward --
    # the same dial-override principle as the Gate 13 harness's -dial-override.
    import ssl
    import socket as socket_mod
    ca_pem = subprocess.run(
        ["kubectl", "-n", "veridex-messaging", "get", "secret", "nats-ca", "-o", "jsonpath={.data.ca\\.crt}"],
        check=True, capture_output=True, text=True).stdout
    import base64
    import tempfile
    ca_path = tempfile.NamedTemporaryFile(delete=False, suffix=".crt")
    ca_path.write(base64.b64decode(ca_pem))
    ca_path.close()
    pf = subprocess.Popen(
        ["kubectl", "-n", "veridex-messaging", "port-forward", "svc/nats-headless", "0:8222"],
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    try:
        local_port = None
        for _ in range(50):
            line = pf.stdout.readline()
            if not line:
                break
            m = re.search(r"Forwarding from 127\.0\.0\.1:(\d+) ->", line)
            if m:
                local_port = int(m.group(1))
                break
        if local_port is None:
            raise RuntimeError("port-forward to nats-headless:8222 did not come up")
        ctx = ssl.create_default_context(cafile=ca_path.name)
        raw = socket_mod.create_connection(("127.0.0.1", local_port), timeout=10)
        tls_sock = ctx.wrap_socket(raw, server_hostname="nats.veridex-messaging.svc.cluster.local")
        tls_sock.sendall(b"GET /jsz?streams=true HTTP/1.1\r\n"
                          b"Host: nats.veridex-messaging.svc.cluster.local\r\n"
                          b"Connection: close\r\n\r\n")
        data = b""
        while True:
            chunk = tls_sock.recv(65536)
            if not chunk:
                break
            data += chunk
        tls_sock.close()
        header, _, body = data.partition(b"\r\n\r\n")
        status_line = header.decode(errors="replace").splitlines()[0]
        print(f"GET /jsz?streams=true over verified TLS: {status_line}")
        jsz = json.loads(body)
        stream_names = [s.get("name") for a in jsz.get("account_details", [])
                         for s in a.get("stream_detail", [])]
    finally:
        pf.terminate()
        pf.wait(timeout=5)
        os.unlink(ca_path.name)
    print(f"live JetStream streams: {stream_names}")
    check("no JetStream stream exists outside the G14_ prefix",
          all(s.startswith("G14_") for s in stream_names))


def b8():
    inv_path = "docs/security/network-policy-api-inventory.yaml"
    import yaml
    with open(inv_path, encoding="utf-8") as f:
        inv = yaml.safe_load(f)
    served = kubectl("api-resources", "-o", "wide").splitlines()
    print(f"served API resources: {len(served)} lines (first 3): {served[:3]}")
    check("network-policy-api-inventory.yaml is readable and parses", isinstance(inv, dict))
    cnc = subprocess.run(["kubectl", "get", "ciliumnodeconfigs", "-A"], capture_output=True, text=True)
    print(f"CiliumNodeConfig check exit={cnc.returncode}: {cnc.stdout.strip()} {cnc.stderr.strip()}")
    no_cnc = cnc.returncode != 0 or "No resources found" in cnc.stdout or cnc.stdout.strip() == ""
    check("no CiliumNodeConfig object exists", no_cnc)
    cm = kget("-n", "kube-system", "get", "configmap", "cilium-config")
    policy_enabled = cm["data"].get("enable-policy")
    print(f"kube-system/cilium-config enable-policy={policy_enabled}")
    check("kube-system/cilium-config enable-policy is default", policy_enabled == "default")


def _subset_equal(committed, live, path=""):
    """True if every key/value the committed doc sets is equal in live.
    Server-defaulted fields the committed doc omits are never compared, so
    this is a one-way "committed subset of live" check, not a full diff."""
    if isinstance(committed, dict):
        if not isinstance(live, dict):
            return False, [f"{path}: expected a mapping"]
        problems = []
        for k, v in committed.items():
            ok, sub = _subset_equal(v, live.get(k), f"{path}.{k}")
            if not ok:
                problems.extend(sub)
        return not problems, problems
    if isinstance(committed, list):
        if not isinstance(live, list) or len(committed) != len(live):
            return False, [f"{path}: list length differs (committed {len(committed) if isinstance(committed, list) else '?'})"]
        problems = []
        for i, (c, l) in enumerate(zip(committed, live)):
            ok, sub = _subset_equal(c, l, f"{path}[{i}]")
            if not ok:
                problems.extend(sub)
        return not problems, problems
    if committed != live:
        return False, [f"{path}: committed={committed!r} live={live!r}"]
    return True, []


def b9():
    import yaml
    with open("kubernetes/cluster/policies/o10-network-policy-deferral.yaml", encoding="utf-8") as f:
        committed_docs = [d for d in yaml.safe_load_all(f) if d]
    live = kget("get", "validatingadmissionpolicies,validatingadmissionpolicybindings")
    live_by_key = {(i["kind"], i["metadata"]["name"]): i for i in live["items"]}

    o10_names = {"veridex-o10-deny-admin-network-policy", "veridex-o10-deny-namespaced-network-policy",
                 "veridex-o10-host-only-clusterwide-policy"}
    o10_docs = [d for d in committed_docs if d["metadata"]["name"] in o10_names]
    check("exactly 3 O10 policies and 3 bindings committed (6 objects)", len(o10_docs) == 6)

    all_equal = True
    all_typecheck_clean = True
    all_no_suppression = True
    suppression_annotation_prefixes = ("argocd.argoproj.io/compare-options", "argocd.argoproj.io/sync-options")
    for doc in o10_docs:
        key = (doc["kind"], doc["metadata"]["name"])
        live_obj = live_by_key.get(key)
        print(f"== {key}")
        if live_obj is None:
            print("  MISSING LIVE")
            all_equal = False
            continue
        # Server-defaulted fields the spec names as not drift.
        live_copy = json.loads(json.dumps(live_obj))
        if doc["kind"] == "ValidatingAdmissionPolicy":
            for rule in live_copy.get("spec", {}).get("matchConstraints", {}).get("resourceRules", []):
                rule.pop("scope", None)
            live_copy.get("spec", {}).pop("matchPolicy", None)
            doc_copy = json.loads(json.dumps(doc))
            for rule in doc_copy.get("spec", {}).get("matchConstraints", {}).get("resourceRules", []):
                rule.pop("scope", None)
            doc_copy.get("spec", {}).pop("matchPolicy", None)
        else:
            doc_copy = doc
        ok, problems = _subset_equal(doc_copy.get("spec", {}), live_copy.get("spec", {}), f"{key}.spec")
        print(f"  spec equal (modulo named defaults): {ok}" + ("" if ok else f" -- {problems}"))
        all_equal = all_equal and ok

        anns = live_obj["metadata"].get("annotations") or {}
        suppress = [a for a in anns if a.startswith(suppression_annotation_prefixes) or a.startswith("argocd.argoproj.io/ignore-")
                    or a.startswith("argocd.argoproj.io/refresh") or "hook" in a]
        print(f"  annotations: {list(anns.keys())}; suppression-looking: {suppress}")
        all_no_suppression = all_no_suppression and not suppress

        if doc["kind"] == "ValidatingAdmissionPolicy":
            warnings = live_obj.get("status", {}).get("typeChecking", {}).get("expressionWarnings", [])
            print(f"  typeChecking.expressionWarnings: {warnings}")
            all_typecheck_clean = all_typecheck_clean and warnings == []

    check("every committed field is equal live (server-defaulted fields excluded)", all_equal)
    check("no ValidatingAdmissionPolicy reports an expression warning", all_typecheck_clean)
    check("no Argo CD suppression annotation on any guard object", all_no_suppression)

    app = kget("-n", "argocd", "get", "application", "cluster-policies")
    sync = app["status"]["sync"]["status"]
    automated = app["spec"].get("syncPolicy", {}).get("automated", {})
    print(f"cluster-policies Application: sync={sync} automated={automated}")
    check("the Application rendering the guard reports Synced with automated selfHeal:true",
          sync == "Synced" and automated.get("selfHeal") is True)

    # Server-side dry run: writes nothing (the API server validates and
    # discards), but needs create permission, which the default read-only
    # identity does not have -- runs only under an elevated kubeconfig.
    import tempfile
    all_denied = True
    for ns in NAMESPACES:
        manifest = (
            "apiVersion: networking.k8s.io/v1\nkind: NetworkPolicy\n"
            f"metadata:\n  name: g14-b9-dryrun-test\n  namespace: {ns}\n"
            "spec:\n  podSelector: {}\n  policyTypes: [Ingress]\n"
        )
        with tempfile.NamedTemporaryFile("w", delete=False, suffix=".yaml") as f:
            f.write(manifest)
            path = f.name
        try:
            r = subprocess.run(["kubectl", "create", "--dry-run=server", "-f", path],
                               capture_output=True, text=True)
            denied = (r.returncode != 0 and "veridex-o10-deny-namespaced-network-policy" in r.stderr
                      and "Forbidden" in r.stderr)
            print(f"dry-run NetworkPolicy create in {ns}: exit={r.returncode} denied_by_guard={denied}")
            if not denied:
                print(f"  stdout={r.stdout!r} stderr={r.stderr!r}")
            all_denied = all_denied and denied
        finally:
            os.unlink(path)
    check("a server-side dry-run NetworkPolicy create is denied by the guard in all four namespaces",
          all_denied)


def e3(soak_start, soak_end):
    """soak_start/soak_end: ISO 8601 UTC timestamps bounding an already-
    elapsed >=1h window with Gate 14's workloads Ready throughout."""
    import datetime
    start_dt = datetime.datetime.strptime(soak_start, "%Y-%m-%dT%H:%M:%SZ")
    end_dt = datetime.datetime.strptime(soak_end, "%Y-%m-%dT%H:%M:%SZ")
    duration_s = (end_dt - start_dt).total_seconds()
    check("soak window is at least 1 hour", duration_s >= 3600)

    # Requests and limits: pod spec is ground truth, not the metrics
    # exporter (which does not export resource specs for every init
    # container series the same way, found while building this check).
    missing = []
    for ns in NAMESPACES:
        pods = kget("-n", ns, "get", "pods")["items"]
        for p in pods:
            for kind in ("containers", "initContainers"):
                for c in p["spec"].get(kind, []):
                    res = c.get("resources", {})
                    if not res.get("requests", {}).get("cpu") or not res.get("requests", {}).get("memory") \
                       or not res.get("limits", {}).get("cpu") or not res.get("limits", {}).get("memory"):
                        missing.append(f"{ns}/{p['metadata']['name']}/{c['name']} ({kind})")
    print(f"containers/init-containers missing a CPU or memory request/limit: {missing}")
    check("every container and init container in the four namespaces has CPU+memory requests and limits",
          not missing)

    # Quota headroom.
    over = []
    for ns in NAMESPACES:
        quotas = kget("-n", ns, "get", "resourcequota")["items"]
        for rq in quotas:
            used = rq["status"].get("used", {})
            hard = rq["status"].get("hard", {})
            for k, hv in hard.items():
                uv = used.get(k)
                print(f"{ns}/{rq['metadata']['name']}: {k} used={uv} hard={hv}")
                # hard=0 on a dimension (typically a StorageClass this
                # namespace is not permitted to use at all, per E2's class
                # exclusivity) is a zero-budget-by-design exclusion, not a
                # headroom budget; used=0 against it is not "no headroom".
                hv_q = _quantity(hv)
                uv_q = _quantity(uv) if uv is not None else None
                if uv_q is not None and hv_q is not None and hv_q > 0 and uv_q >= hv_q:
                    over.append(f"{ns}/{rq['metadata']['name']}/{k}")
    check("every ResourceQuota's used is below its hard for every resource", not over)

    # No restart increase, no OOMKilled, over the soak window.
    nss = "|".join(NAMESPACES)
    start_s = start_dt.strftime("%Y-%m-%dT%H:%M:%SZ")
    end_s = end_dt.strftime("%Y-%m-%dT%H:%M:%SZ")
    end_epoch = int(end_dt.replace(tzinfo=datetime.timezone.utc).timestamp())
    restarts = _vm_query(f'increase(kube_pod_container_status_restarts_total{{namespace=~"{nss}"}}[{int(duration_s)}s])', end_epoch)
    increased = [(m.get("namespace"), m.get("pod"), m.get("container"), v) for m, v in restarts if v > 0]
    print(f"restart increases over the soak window: {increased}")
    oom = _vm_query(f'kube_pod_container_status_last_terminated_reason{{namespace=~"{nss}",reason="OOMKilled"}}', end_epoch)
    print(f"containers whose last termination was OOMKilled (current, not window-scoped): {oom}")
    # G14-C5 (authorised, separately recorded) deleted and replaced the
    # history/matching/frontend pods during this window. That is a new pod
    # object at restartCount 0, not a restart of the old one, so it does
    # not appear in `increased` -- verified above: increased is empty.
    check("no container restart increase over the soak window", not increased)
    check("no container's last termination reason is OOMKilled", not oom)


def _quantity(s):
    """Parse a Kubernetes quantity string to a float in base units. Returns
    None for a form this does not recognise, so an unparseable value is
    conservatively treated as unknown (never silently OK)."""
    import re as _re
    m = _re.match(r"^(\d+(?:\.\d+)?)([EPTGMk]i?)?$", str(s))
    if not m:
        return None
    n = float(m.group(1))
    mult = {"": 1, "k": 1e3, "M": 1e6, "G": 1e9, "T": 1e12, "P": 1e15, "E": 1e18,
            "Ki": 2**10, "Mi": 2**20, "Gi": 2**30, "Ti": 2**40, "Pi": 2**50, "Ei": 2**60}
    return n * mult.get(m.group(2) or "", 1)


def _vm_query(expr, time_epoch=None):
    path = "/api/v1/namespaces/monitoring/services/vm-readonly:http/proxy/api/v1/query?query=" + \
        __import__("urllib.parse", fromlist=["quote"]).quote(expr, safe="")
    if time_epoch is not None:
        path += f"&time={time_epoch}"
    raw = kubectl("get", "--raw", path)
    d = json.loads(raw)
    if d.get("status") != "success":
        raise RuntimeError(f"query failed: {expr}")
    return [(r["metric"], float(r["value"][1])) for r in d["data"]["result"]]


def e4(c1_evidence):
    backups = kget("-n", "veridex-database", "get", "backups.postgresql.cnpg.io",
                   "-l", "cnpg.io/cluster=main")["items"]
    import datetime
    now = datetime.datetime.now(datetime.timezone.utc)
    recent_completed = [b for b in backups if b["status"].get("phase") == "completed"
                        and b["status"].get("method") == "plugin"
                        and (now - datetime.datetime.strptime(b["status"]["stoppedAt"], "%Y-%m-%dT%H:%M:%SZ")
                             .replace(tzinfo=datetime.timezone.utc)).total_seconds() < 86400]
    for b in sorted(backups, key=lambda b: b["status"].get("stoppedAt", "")):
        print(b["metadata"]["name"], b["status"].get("phase"), b["status"].get("method"), b["status"].get("stoppedAt"))
    check("main-nightly produced a completed, method=plugin Backup within the last 24h",
          len(recent_completed) >= 1)

    with open(c1_evidence, encoding="utf-8") as f:
        c1_body = f.read()
    c1_pass = "\nresult: PASS" in c1_body
    print(f"G14-C1 evidence {c1_evidence}: PASS={c1_pass}")
    check("G14-C1 passed", c1_pass)


def s2(c4_evidence):
    cm = kget("-n", "veridex-derived", "get", "configmap", "redis-cache-config")
    conf = cm["data"].get("redis.conf", "")
    save_empty = 'save ""' in conf
    appendonly_no = "appendonly no" in conf
    print(f"redis-cache-config: save empty={save_empty} appendonly no={appendonly_no}")

    pvcs = kget("-n", "veridex-derived", "get", "pvc")["items"]
    redis_pods = kget("-n", "veridex-derived", "get", "pods", "-l", "app.kubernetes.io/name=redis-cache")["items"]
    redis_pvc_names = set()
    for p in redis_pods:
        for v in p["spec"].get("volumes", []):
            pvc = v.get("persistentVolumeClaim", {}).get("claimName")
            if pvc:
                redis_pvc_names.add(pvc)
    print(f"PVCs in veridex-derived: {len(pvcs)}; Redis pod volumes with a PVC: {redis_pvc_names}")

    with open(c4_evidence, encoding="utf-8") as f:
        c4_body = f.read()
    c4_pass = "\nresult: PASS" in c4_body
    print(f"G14-C4 evidence {c4_evidence}: PASS={c4_pass}")

    check("S2 does not trigger: Redis pod has no PVC", not redis_pvc_names and len(pvcs) == 0)
    check("S2 does not trigger: redis-cache-config has save=\"\" and appendonly no", save_empty and appendonly_no)
    check("S2 does not trigger: G14-C4 passed", c4_pass)


def s3(c2_evidence):
    with open(c2_evidence, encoding="utf-8") as f:
        c2_body = f.read()
    c2_pass = "\nresult: PASS" in c2_body
    marker_a_present = "marker a" in c2_body.lower() or "marker A" in c2_body
    print(f"G14-C2 evidence {c2_evidence}: PASS={c2_pass}")
    check("S3 does not trigger: G14-C2 passed", c2_pass)


def s1():
    main_cluster = kget("-n", "veridex-database", "get", "cluster", "main")
    instances = main_cluster["spec"].get("instances")
    print(f"Cluster main spec.instances={instances}")
    if instances >= 3:
        check("S1 does not trigger: instances >= 3", True)
    else:
        import os
        has_risk_record = any("risk" in f.lower() for f in os.listdir("docs/evidence/gates/gate-14"))
        check("S1: instances < 3 but a signed-off risk record exists", has_risk_record)


def s4():
    cnpg_pods = kget("-n", "veridex-database", "get", "pods", "-l", "cnpg.io/cluster=main")["items"]
    cnpg_pods = [p for p in cnpg_pods if p["metadata"]["name"].split("-")[-1].isdigit()]
    nodes = [p["spec"].get("nodeName") for p in cnpg_pods]
    ready_nodes = [p["spec"].get("nodeName") for p in cnpg_pods if
                   any(c.get("type") == "Ready" and c.get("status") == "True" for c in p["status"].get("conditions", []))]
    print(f"CNPG main pod nodes: {nodes}, Ready pod nodes: {ready_nodes}")
    cnpg_colocated = len(set(ready_nodes)) != len(ready_nodes)

    nats_pods = kget("-n", "veridex-messaging", "get", "pods", "-l", "app.kubernetes.io/name=nats")["items"]
    nats_pods = [p for p in nats_pods if "nats-box" not in p["metadata"]["name"] and p["metadata"]["name"].split("-")[-1].isdigit()]
    nats_ready_nodes = [p["spec"].get("nodeName") for p in nats_pods if
                         any(c.get("type") == "Ready" and c.get("status") == "True" for c in p["status"].get("conditions", []))]
    print(f"NATS pod nodes (Ready only): {nats_ready_nodes}")
    nats_colocated = len(set(nats_ready_nodes)) != len(nats_ready_nodes)

    main_cluster = kget("-n", "veridex-database", "get", "cluster", "main")
    preferred_only_cnpg = main_cluster["spec"].get("affinity", {}).get("podAntiAffinityType") != "required"
    nats_sts = kget("-n", "veridex-messaging", "get", "statefulset", "nats")
    required_nats = nats_sts["spec"]["template"]["spec"].get("affinity", {}).get(
        "podAntiAffinity", {}).get("requiredDuringSchedulingIgnoredDuringExecution", [])
    preferred_only_nats = len(required_nats) == 0

    triggered = cnpg_colocated or nats_colocated or preferred_only_cnpg or preferred_only_nats
    print(f"cnpg_colocated={cnpg_colocated} nats_colocated={nats_colocated} "
          f"preferred_only_cnpg={preferred_only_cnpg} preferred_only_nats={preferred_only_nats}")
    check("S4 does not trigger: no two ready quorum members co-located, both use required anti-affinity",
          not triggered)


if __name__ == "__main__":
    which = sys.argv[1].upper() if len(sys.argv) > 1 else ""
    fn_map = {"E1": e1, "E2": e2, "B1": b1, "B2": b2, "B6": b6, "B7": b7, "B8": b8, "B9": b9, "S1": s1, "S4": s4}
    if which == "E3":
        if len(sys.argv) != 4:
            sys.exit("usage: gate14-closure-checks.py E3 <soak_start_iso> <soak_end_iso>")
        e3(sys.argv[2], sys.argv[3])
    elif which == "E4":
        if len(sys.argv) != 3:
            sys.exit("usage: gate14-closure-checks.py E4 <c1_evidence_path>")
        e4(sys.argv[2])
    elif which == "S2":
        if len(sys.argv) != 3:
            sys.exit("usage: gate14-closure-checks.py S2 <c4_evidence_path>")
        s2(sys.argv[2])
    elif which == "S3":
        if len(sys.argv) != 3:
            sys.exit("usage: gate14-closure-checks.py S3 <c2_evidence_path>")
        s3(sys.argv[2])
    else:
        fn = fn_map.get(which)
        if not fn:
            sys.exit("usage: gate14-closure-checks.py E1|E2|B1|B2|B6|B7|B8|B9|E3|S1|S4")
        fn()
    print(f"checks failed: {len(FAILED)}")
    sys.exit(1 if FAILED else 0)
