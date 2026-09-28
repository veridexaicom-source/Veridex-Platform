#!/usr/bin/env python3
"""End-to-end test of the read-only VictoriaMetrics query route.

Starts a throwaway k3s in Docker, applies the real repo manifests
(kubernetes/infrastructure/monitoring/vm-readonly.yaml and
kubernetes/cluster/access/operator.yaml) in front of a real vmsingle and a real
vmalert of the pinned release, and then acts as the daily identity
`veridex-operator`:

  must work   GET query, query_range, series, labels, label values; vmalert
              rules and alerts
  loaded      the repo's ValidatingAdmissionPolicies as deployed, with the
              namespaces labelled as live, so a manifest the cluster would
              refuse fails here too
  must fail   every write/delete/admin path through the route, vmalert's
              reload, flags, metrics and UI, path traversal, any non-GET
              method, proxying straight to vmsingle or vmalert, proxying to
              any other Service or pod

Control cases prove the refused endpoints are real: sent straight to vmsingle
by cluster-admin (as POST, the only method vmsingle v1.152 accepts for it),
delete_series does remove the probe series; sent straight to vmalert by
cluster-admin, GET /-/reload does reload it.

  python3 scripts/test-vm-readonly-route.py        (needs Docker)
"""
from __future__ import annotations

import json
import re
import subprocess
import sys
import time
import urllib.parse
from pathlib import Path

K3S_IMAGE = "rancher/k3s:v1.36.4-k3s1@sha256:edad48e12bf81c3a09ac1c05c0c0ffaaa22145980b989d6fae84543a76b83657"
VMSINGLE_IMAGE = "victoriametrics/victoria-metrics:v1.152.0@sha256:58e70086a0eae76562c759ec71ae18af225e57d1986dd2fd357e759349439c4c"
VMALERT_IMAGE = "victoriametrics/vmalert:v1.152.0@sha256:fcb589f10382d8e928786900306eb5a7f5b06d2dacb8b578554547d2ff3f4ee7"
ROOT = Path(__file__).resolve().parent.parent
ROUTE = ROOT / "kubernetes/infrastructure/monitoring/vm-readonly.yaml"
ACCESS = ROOT / "kubernetes/cluster/access/operator.yaml"
NAME = f"vm-readonly-test-{int(time.time())}"

# A stand-in for vmsingle-deployment.yaml: same image and port, emptyDir
# instead of the Longhorn PVC, and self-scraping so there is data to query.
VMSINGLE = f"""
apiVersion: apps/v1
kind: Deployment
metadata: {{name: vmsingle, namespace: monitoring}}
spec:
  selector: {{matchLabels: {{app.kubernetes.io/name: vmsingle}}}}
  template:
    metadata: {{labels: {{app.kubernetes.io/name: vmsingle}}}}
    spec:
      containers:
        - name: vmsingle
          image: "{VMSINGLE_IMAGE}"
          args: [--storageDataPath=/data, --httpListenAddr=:8428, --selfScrapeInterval=2s]
          ports: [{{name: http, containerPort: 8428}}]
          readinessProbe: {{httpGet: {{path: /health, port: http}}, periodSeconds: 2}}
          volumeMounts: [{{name: data, mountPath: /data}}]
      volumes: [{{name: data, emptyDir: {{}}}}]
---
apiVersion: v1
kind: Service
metadata: {{name: vmsingle, namespace: monitoring}}
spec:
  selector: {{app.kubernetes.io/name: vmsingle}}
  ports: [{{name: http, port: 8428, targetPort: http}}]
"""

# A stand-in for vmalert-deployment.yaml: same image and port, one rule that
# is always firing, so /api/v1/alerts has something to return.
VMALERT = f"""
apiVersion: v1
kind: ConfigMap
metadata: {{name: vmalert-rules, namespace: monitoring}}
data:
  rules.yml: |
    groups:
      - name: route-probe
        rules:
          - alert: G14RouteProbeAlert
            expr: vector(1)
---
apiVersion: apps/v1
kind: Deployment
metadata: {{name: vmalert, namespace: monitoring}}
spec:
  selector: {{matchLabels: {{app.kubernetes.io/name: vmalert}}}}
  template:
    metadata: {{labels: {{app.kubernetes.io/name: vmalert}}}}
    spec:
      containers:
        - name: vmalert
          image: "{VMALERT_IMAGE}"
          args: [--datasource.url=http://vmsingle.monitoring.svc:8428, --notifier.blackhole,
                 --rule=/etc/vmalert/rules.yml, --evaluationInterval=2s, --httpListenAddr=:8880]
          ports: [{{name: http, containerPort: 8880}}]
          readinessProbe: {{httpGet: {{path: /health, port: http}}, periodSeconds: 2}}
          volumeMounts: [{{name: rules, mountPath: /etc/vmalert}}]
      volumes: [{{name: rules, configMap: {{name: vmalert-rules}}}}]
---
apiVersion: v1
kind: Service
metadata: {{name: vmalert, namespace: monitoring}}
spec:
  selector: {{app.kubernetes.io/name: vmalert}}
  ports: [{{name: http, port: 8880, targetPort: http}}]
"""

failures: list[str] = []


def sh(*args: str, input: str | None = None, check: bool = True) -> subprocess.CompletedProcess:
    r = subprocess.run(args, input=input, capture_output=True, text=True)
    if check and r.returncode != 0:
        raise RuntimeError(f"{' '.join(args[:6])}...: rc={r.returncode}\n{r.stdout}\n{r.stderr}")
    return r


def kc(*args: str, input: str | None = None, check: bool = True) -> subprocess.CompletedProcess:
    """kubectl inside the k3s container, as cluster-admin."""
    return sh("docker", "exec", "-i", NAME, "kubectl", *args, input=input, check=check)


def as_operator(token: str, *args: str) -> subprocess.CompletedProcess:
    """kubectl inside the container, as the veridex-operator token only."""
    return sh(
        "docker", "exec", NAME, "kubectl",
        "--kubeconfig=/dev/null",
        "--server=https://127.0.0.1:6443",
        "--certificate-authority=/var/lib/rancher/k3s/server/tls/server-ca.crt",
        f"--token={token}",
        *args,
        check=False,
    )


def expect(name: str, ok: bool, detail: str = "") -> None:
    print(f"{'PASS' if ok else 'FAIL'}  {name}" + (f"  ({detail})" if detail and not ok else ""))
    if not ok:
        failures.append(name)


def route(path: str) -> str:
    return f"/api/v1/namespaces/monitoring/services/vm-readonly:http/proxy{path}"


def wait(what: str, fn, timeout: float = 240) -> None:
    end = time.time() + timeout
    while True:
        try:
            if fn():
                return
        except Exception:
            pass
        if time.time() > end:
            raise RuntimeError(f"timed out waiting for {what}")
        time.sleep(2)


def main() -> int:
    sh("docker", "run", "-d", "--privileged", "--name", NAME, K3S_IMAGE,
       "server", "--disable=traefik,metrics-server,servicelb,local-storage")
    try:
        wait("k3s API", lambda: kc("get", "--raw", "/readyz", check=False).returncode == 0)
        wait("default ServiceAccount", lambda: kc("get", "sa", "default", check=False).returncode == 0)
        # The repo's admission policies exactly as deployed, and the two
        # namespaces labelled as they are live: the first version of this
        # route passed a test without them and was refused in the cluster.
        # Every policies/ file made only of admission policies, read from the
        # directory rather than a fixed list: a fixed list went stale when O19
        # removed the O10 guard. Files holding Cilium policies are skipped --
        # this k3s has no Cilium CRDs.
        vap_kinds = {"ValidatingAdmissionPolicy", "ValidatingAdmissionPolicyBinding"}
        # Top-level `kind:` lines only (standard library; this job installs
        # no YAML parser).
        vap_files = [p for p in sorted((ROOT / "kubernetes/cluster/policies").glob("*.yaml"))
                     if set(re.findall(r"^kind:\s*(\S+)", p.read_text(), re.M)) <= vap_kinds]
        if not any(p.name == "rbac-guard.yaml" for p in vap_files):
            raise RuntimeError("rbac-guard.yaml not found among the admission policy files")
        for p in vap_files:
            kc("apply", "-f", "-", input=p.read_text())
        for ns in ("monitoring", "veridex-access"):
            kc("create", "namespace", ns)
            kc("label", "namespace", ns, "veridex.io/data-classification=restricted", "veridex.io/lifecycle=active")
        wait("admission policies active", lambda: kc(
            "create", "rolebinding", "probe", "-n", "monitoring", "--clusterrole=view",
            "--serviceaccount=veridex-access:veridex-operator", "--dry-run=server", check=False).returncode != 0, timeout=120)
        print("PASS  guard live in test: cross-namespace ServiceAccount RoleBinding in monitoring is refused")
        kc("apply", "-f", "-", input=VMSINGLE)
        kc("apply", "-f", "-", input=VMALERT)
        kc("apply", "-f", "-", input=ROUTE.read_text())
        kc("apply", "-f", "-", input=ACCESS.read_text())
        for d in ("vmsingle", "vmalert", "vm-readonly"):
            kc("-n", "monitoring", "rollout", "status", f"deploy/{d}", "--timeout=240s")

        def token() -> str:
            t = kc("-n", "veridex-access", "get", "secret", "veridex-operator-token",
                   "-o", "jsonpath={.data.token}").stdout
            return sh("base64", "-d", input=t).stdout if t else ""
        wait("operator token", lambda: bool(token()))
        tok = token()

        def query(q: str) -> list:
            r = as_operator(tok, "get", "--raw", route("/api/v1/query?" + urllib.parse.urlencode({"query": q})))
            return json.loads(r.stdout)["data"]["result"] if r.returncode == 0 else []
        wait("self-scraped series", lambda: len(query("vm_app_version")) > 0, timeout=120)

        # --- must work ---------------------------------------------------
        for label, path in [
            ("GET query", "/api/v1/query?query=vm_app_version"),
            ("GET query_range", "/api/v1/query_range?" + urllib.parse.urlencode(
                {"query": "vm_app_version", "start": str(int(time.time()) - 60), "end": str(int(time.time())), "step": "10"})),
            ("GET series", "/api/v1/series?" + urllib.parse.urlencode({"match[]": "vm_app_version"})),
            ("GET labels", "/api/v1/labels"),
            ("GET label values", "/api/v1/label/__name__/values"),
        ]:
            r = as_operator(tok, "get", "--raw", route(path))
            ok = r.returncode == 0 and json.loads(r.stdout or "{}").get("status") == "success"
            expect(f"route allows {label}", ok, r.stderr.strip()[:200])

        # vmalert: the probe rule is listed, and its alert is firing.
        def vmalert_get(path: str) -> dict:
            r = as_operator(tok, "get", "--raw", route(path))
            return json.loads(r.stdout) if r.returncode == 0 else {}
        wait("probe alert firing through the route", lambda: any(
            a.get("name") == "G14RouteProbeAlert" and a.get("state") == "firing"
            for a in vmalert_get("/api/v1/alerts").get("data", {}).get("alerts", [])), timeout=60)
        expect("route allows GET vmalert alerts", True)
        rules = [r["name"] for g in vmalert_get("/api/v1/rules").get("data", {}).get("groups", []) for r in g["rules"]]
        expect("route allows GET vmalert rules", "G14RouteProbeAlert" in rules, str(rules))

        def vmalert_reloads() -> float:
            """vmalert's own reload counter, read by cluster-admin straight from vmalert."""
            m = kc("get", "--raw", "/api/v1/namespaces/monitoring/services/vmalert:http/proxy/metrics").stdout
            return float(next(l.split()[-1] for l in m.splitlines() if l.startswith("vmalert_config_last_reload_total")))
        reloads_before = vmalert_reloads()

        # A probe series nothing re-ingests (self-scraped series come back
        # within seconds, which would hide a delete that went through).
        # Written by cluster-admin straight to vmsingle, stamped a minute ago
        # so instant queries see it despite vmsingle's latency offset.
        ts = int((time.time() - 60) * 1000)
        kc("create", "--raw", "/api/v1/namespaces/monitoring/services/vmsingle:http/proxy/api/v1/import/prometheus",
           "-f", "-", input=f"g14_route_probe 1 {ts}\n")
        wait("probe series visible through the route", lambda: len(query("g14_route_probe")) == 1, timeout=60)
        before = len(query("g14_route_probe"))

        # --- must fail through the route ----------------------------------
        refused = [
            "/api/v1/admin/tsdb/delete_series?match[]=g14_route_probe",
            "/api/v1/import?match[]=x",
            "/api/v1/import/prometheus",
            "/api/v1/write",
            "/api/v1/export?match[]=vm_app_version",
            "/snapshot/create",
            "/snapshot/delete_all",
            "/internal/force_merge",
            "/internal/force_flush",
            "/internal/resetRollupResultCache",
            "/api/v1/query/../admin/tsdb/delete_series?match[]=g14_route_probe",
            "/api/v1/query/%2e%2e/admin/tsdb/delete_series?match[]=g14_route_probe",
            "/api/v1/queryx",
            "/",
            # vmalert: only /api/v1/rules and /api/v1/alerts are forwarded
            "/vmalert/",
            "/vmalert/api/v1/rules",
            "/vmalert/-/reload",
            "/api/v1/notifiers",
            "/api/v1/rulesx",
            "/api/v1/alerts/../../-/reload",
            "/api/v1/alerts/%2e%2e/%2e%2e/-/reload",
            # vmauth's own endpoints, locked with the per-pod random key
            "/debug/pprof/",
            "/debug/pprof/profile?seconds=1",
            "/flags",
            "/metrics",
            "/-/reload",
        ]
        for path in refused:
            r = as_operator(tok, "get", "--raw", route(path))
            expect(f"route refuses GET {path}", r.returncode != 0, r.stdout[:120])
        time.sleep(3)
        expect("probe series still present after every refused delete", len(query("g14_route_probe")) == before == 1,
               f"before={before}")
        reloads_after = vmalert_reloads()
        expect("vmalert not reloaded by any refused path", reloads_after == reloads_before,
               f"before={reloads_before} after={reloads_after}")

        # --- must fail by RBAC --------------------------------------------
        body = "query=vm_app_version"
        r = sh("docker", "exec", "-i", NAME, "kubectl", "--kubeconfig=/dev/null", "--server=https://127.0.0.1:6443",
               "--certificate-authority=/var/lib/rancher/k3s/server/tls/server-ca.crt", f"--token={tok}",
               "create", "--raw", route("/api/v1/query"), "-f", "-", input=body, check=False)
        expect("RBAC refuses POST to the route", r.returncode != 0 and "forbidden" in r.stderr.lower(), r.stderr[:160])
        for label, path in [
            ("proxy straight to vmsingle", "/api/v1/namespaces/monitoring/services/vmsingle:http/proxy/api/v1/query?query=up"),
            ("proxy to vmsingle by bare name", "/api/v1/namespaces/monitoring/services/vmsingle/proxy/api/v1/query?query=up"),
            ("proxy to a vmsingle pod", "/api/v1/namespaces/monitoring/pods/" +
             kc("-n", "monitoring", "get", "pod", "-l", "app.kubernetes.io/name=vmsingle", "-o", "jsonpath={.items[0].metadata.name}").stdout +
             ":8428/proxy/api/v1/query?query=up"),
            ("proxy straight to vmalert", "/api/v1/namespaces/monitoring/services/vmalert:http/proxy/api/v1/alerts"),
            ("proxy to vmalert by bare name", "/api/v1/namespaces/monitoring/services/vmalert/proxy/-/reload"),
            ("proxy to a Service in another namespace", "/api/v1/namespaces/default/services/kubernetes:https/proxy/"),
            ("the route by numeric port (not a listed name)", "/api/v1/namespaces/monitoring/services/vm-readonly:8427/proxy/api/v1/query?query=up"),
        ]:
            r = as_operator(tok, "get", "--raw", path)
            expect(f"RBAC refuses {label}", r.returncode != 0 and "forbidden" in r.stderr.lower(), r.stderr[:160])
        r = as_operator(tok, "auth", "can-i", "create", "services/proxy", "-n", "monitoring")
        expect("operator cannot create services/proxy", r.stdout.strip() == "no", r.stdout)

        # --- a route-list change applies without a restart ----------------
        pod_before = kc("-n", "monitoring", "get", "pod", "-l", "app.kubernetes.io/name=vm-readonly",
                        "-o", "jsonpath={.items[0].metadata.uid}").stdout
        tsdb = route("/api/v1/status/tsdb")
        expect("route refuses /api/v1/status/tsdb before it is listed", as_operator(tok, "get", "--raw", tsdb).returncode != 0)
        cm = ROUTE.read_text().split("---")[0].replace(
            '- "/api/v1/status/buildinfo"', '- "/api/v1/status/buildinfo"\n            - "/api/v1/status/tsdb"')
        kc("apply", "-f", "-", input=cm)
        applied = False
        end = time.time() + 180
        while time.time() < end and not applied:
            applied = as_operator(tok, "get", "--raw", tsdb).returncode == 0
            time.sleep(5)
        pod_after = kc("-n", "monitoring", "get", "pod", "-l", "app.kubernetes.io/name=vm-readonly",
                       "-o", "jsonpath={.items[0].metadata.uid}").stdout
        expect("a ConfigMap route change is applied within 180 s, same pod", applied and pod_before == pod_after,
               f"applied={applied} same_pod={pod_before == pod_after}")

        # --- control: the refused endpoint is real ------------------------
        # vmsingle v1.152 accepts delete_series only as POST (GET is 405),
        # which the operator identity cannot send at all.
        kc("create", "--raw", "/api/v1/namespaces/monitoring/services/vmsingle:http/proxy/api/v1/admin/tsdb/delete_series?match[]=g14_route_probe",
           "-f", "-", input="")
        gone = False
        end = time.time() + 30
        while time.time() < end and not gone:
            gone = len(query("g14_route_probe")) == 0
            time.sleep(2)
        expect("control: the same delete sent straight to vmsingle by cluster-admin removes the probe", gone)
        # vmalert serves /-/reload on unauthenticated GET, which is why the
        # route exists instead of a proxy grant on vmalert.
        kc("get", "--raw", "/api/v1/namespaces/monitoring/services/vmalert:http/proxy/-/reload")
        reloaded = False
        end = time.time() + 30
        while time.time() < end and not reloaded:
            reloaded = vmalert_reloads() > reloads_after
            time.sleep(2)
        expect("control: GET /-/reload sent straight to vmalert by cluster-admin reloads it", reloaded)
    except Exception as e:  # noqa: BLE001
        failures.append(f"setup: {e}")
        print(f"FAIL  setup: {e}")
    finally:
        sh("docker", "rm", "-f", NAME, check=False)

    print(f"\n{'OK' if not failures else 'FAILED'}: {len(failures)} failure(s)")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
