#!/usr/bin/env python3
"""Isolated proof of the ForwardAuth binding on the pinned Traefik (unit 52 D4).

Starts a throwaway k3s in Docker and runs Traefik at the digest and with the
arguments of kubernetes/infrastructure/ingress/daemonset.yaml, plus only what
plan D6 adds (the internal `probe` entrypoint and the veridex-policy-test
watch). It applies the real Traefik CRDs and RBAC, the namespace's real
baseline (quota, limits, default-deny, DNS) with Pod Security `restricted`,
and tests/forwardauth/ (D3) unchanged. A stub stands in for auth-service at
the address D3 names, answering by token: this proves Traefik's behavior;
auth-service's own decisions are proved by its tests.

Plan gates (docs/Engineering Documents/unit-52-forwardauth-plan.md):
  EG2  no 2xx from auth -> the backend is never called
  EG3  client identity headers never reach the backend (case, duplicates,
       underscore spellings, an omitted header, hop-by-hop Connection)
  EG4  auth answering 5xx, or down -> denied, backend never called
  EG5  each layer is load-bearing: three mutants each fail EG2 or EG3
also: the auth request carries only the allowed headers and is a GET; the
echo backend cannot be reached around Traefik (default-deny plus D3's
policies, enforced by k3s's network policy controller).

"The backend was called" is read from Traefik's own per-service request
counter, checked against a control that must increase it.

  python3 scripts/test-forwardauth-isolated.py [--report out.json]   (needs Docker)
"""
from __future__ import annotations

import argparse
import json
import re
import subprocess
import sys
import time
from pathlib import Path

K3S_IMAGE = "rancher/k3s:v1.36.4-k3s1@sha256:edad48e12bf81c3a09ac1c05c0c0ffaaa22145980b989d6fae84543a76b83657"
# Already pinned elsewhere in this repository.
PYTHON_IMAGE = "python:3.12-slim@sha256:2fe5997d249a808b8eeea52c58a1dbffbba28754dc11699ef5c029f2d818ce79"
CURL_IMAGE = "curlimages/curl@sha256:8addc281f0ea517409209f76832b6ddc2cabc3264feb1ebbec2a2521ffad24e4"
ROOT = Path(__file__).resolve().parent.parent
INGRESS = ROOT / "kubernetes/infrastructure/ingress"
BASELINE = ROOT / "kubernetes/cluster/policy-test/baseline.yaml"
D3 = ROOT / "tests/forwardauth"
NS = "veridex-policy-test"
NAME = f"forwardauth-test-{int(time.time())}"
URL = "http://traefik-probe.kube-system.svc.cluster.local:8446/"
IDENTITY = ["X-User-Id", "X-Tenant-Id", "X-Roles", "X-Pii-Clearance"]  # as Go prints them
GOOD = {"X-User-Id": "user-good", "X-Tenant-Id": "tenant-good", "X-Roles": "docs:read", "X-Pii-Clearance": "1"}

STUB = r'''
import http.server, json
LAST, CALLS = {}, [0]
GOOD = {"X-User-ID": "user-good", "X-Tenant-ID": "tenant-good", "X-Roles": "docs:read", "X-PII-Clearance": "1"}
STATUS = {"good": 200, "omit-roles": 200, "deny401": 401, "deny403": 403, "err500": 500, "unavail503": 503}
class H(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def handle_any(self):
        if self.path == "/__last":
            body = json.dumps({"calls": CALLS[0], "last": LAST}).encode()
            self.send_response(200); self.send_header("Content-Length", str(len(body))); self.end_headers()
            self.wfile.write(body); return
        CALLS[0] += 1
        LAST.clear(); LAST.update(method=self.command, path=self.path, headers=[[k, v] for k, v in self.headers.items()])
        auth = self.headers.get("Authorization", "")
        tok = auth[7:] if auth.startswith("Bearer ") else ""
        status = STATUS.get(tok, 401)
        self.send_response(status)
        if status == 200:
            for k, v in GOOD.items():
                if not (tok == "omit-roles" and k == "X-Roles"):
                    self.send_header(k, v)
            self.send_header("X-Request-ID", self.headers.get("X-Request-ID") or "rid-from-stub")
        self.send_header("Content-Length", "0"); self.end_headers()
    do_GET = do_POST = do_PUT = do_DELETE = handle_any
http.server.ThreadingHTTPServer(("", 8080), H).serve_forever()
'''

failures: list[str] = []
results: list[dict] = []


def sh(*args: str, input: str | None = None, check: bool = True) -> subprocess.CompletedProcess:
    r = subprocess.run(args, input=input, capture_output=True, text=True)
    if check and r.returncode != 0:
        raise RuntimeError(f"{' '.join(args[:6])}... failed: {r.stderr.strip()[:500]}")
    return r


def kc(*args: str, input: str | None = None, check: bool = True) -> subprocess.CompletedProcess:
    return sh("docker", "exec", "-i", NAME, "kubectl", *args, input=input, check=check)


def expect(gate: str, name: str, ok: bool, detail: str = "") -> None:
    print(f"{'PASS' if ok else 'FAIL'}  {gate}  {name}" + (f"  ({detail})" if detail and not ok else ""))
    results.append({"gate": gate, "check": name, "pass": ok, "detail": detail})
    if not ok:
        failures.append(f"{gate} {name}")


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


def traefik_from_daemonset() -> tuple[str, list[str]]:
    """The pinned image and the args of the production DaemonSet."""
    text = (INGRESS / "daemonset.yaml").read_text()
    image = re.search(r'^\s+image:\s*"?([^"\s]+)"?\s*$', text, re.M).group(1)
    block = text[text.index("          args:"):text.index("          ports:")]
    args = [m.group(1) for m in re.finditer(r"^\s+- (--\S+)\s*$", block, re.M)]
    if "@sha256:" not in image or not args:
        raise RuntimeError("could not read Traefik's pinned image and args from daemonset.yaml")
    return image, args


def with_d6(args: list[str]) -> list[str]:
    """Add plan D6 to the production args: the probe entrypoint and the
    veridex-policy-test watch. Idempotent, so it still holds once D6 lands."""
    out = []
    for a in args:
        if a.startswith("--providers.kubernetescrd.namespaces="):
            spaces = a.split("=", 1)[1].split(",")
            if "veridex-auth" in spaces:
                raise RuntimeError("Traefik watches veridex-auth: it must never load auth-service's secrets (D1, FA-TM-11)")
            if NS not in spaces:
                spaces.append(NS)
            a = "--providers.kubernetescrd.namespaces=" + ",".join(spaces)
        out.append(a)
    if not any(a.startswith("--entrypoints.probe.address=") for a in out):
        out.append("--entrypoints.probe.address=:8446")
    return out


def traefik_manifest(image: str, args: list[str]) -> str:
    """A Deployment stand-in for the DaemonSet (no host ports or node selector
    in a one-node test cluster); same image, args, labels and ServiceAccount."""
    arglist = "\n".join(f"            - {a}" for a in args)
    return f"""
apiVersion: apps/v1
kind: Deployment
metadata: {{name: traefik, namespace: kube-system, labels: {{app.kubernetes.io/name: traefik}}}}
spec:
  selector: {{matchLabels: {{app.kubernetes.io/name: traefik}}}}
  template:
    metadata: {{labels: {{app.kubernetes.io/name: traefik}}}}
    spec:
      serviceAccountName: traefik-ingress-controller
      containers:
        - name: traefik
          image: "{image}"
          args:
{arglist}
          ports:
            - {{name: probe, containerPort: 8446}}
            - {{name: ping, containerPort: 8080}}
            - {{name: metrics, containerPort: 8082}}
          readinessProbe: {{httpGet: {{path: /ping, port: ping}}, periodSeconds: 2}}
---
apiVersion: v1
kind: Service
metadata: {{name: traefik-probe, namespace: kube-system}}
spec:
  selector: {{app.kubernetes.io/name: traefik}}
  ports:
    - {{name: probe, port: 8446, targetPort: probe}}
    - {{name: metrics, port: 8082, targetPort: metrics}}
"""


STUB_MANIFEST = f"""
apiVersion: v1
kind: Namespace
metadata: {{name: veridex-auth}}
---
apiVersion: v1
kind: ConfigMap
metadata: {{name: stub, namespace: veridex-auth}}
data:
  stub.py: |
{chr(10).join("    " + l for l in STUB.strip().splitlines())}
---
apiVersion: apps/v1
kind: Deployment
metadata: {{name: auth-service, namespace: veridex-auth}}
spec:
  selector: {{matchLabels: {{app.kubernetes.io/name: auth-service}}}}
  template:
    metadata: {{labels: {{app.kubernetes.io/name: auth-service}}}}
    spec:
      securityContext: {{runAsNonRoot: true, runAsUser: 65534}}
      containers:
        - name: stub
          image: "{PYTHON_IMAGE}"
          command: [python3, -u, /stub/stub.py]
          ports: [{{name: http, containerPort: 8080}}]
          readinessProbe: {{tcpSocket: {{port: http}}, periodSeconds: 2}}
          volumeMounts: [{{name: stub, mountPath: /stub}}]
      volumes: [{{name: stub, configMap: {{name: stub}}}}]
---
apiVersion: v1
kind: Service
metadata: {{name: auth-service, namespace: veridex-auth}}
spec:
  selector: {{app.kubernetes.io/name: auth-service}}
  ports: [{{name: http, port: 8080, targetPort: http}}]
"""


def client_manifest(name: str, namespace: str, label: str) -> str:
    return f"""
apiVersion: v1
kind: Pod
metadata: {{name: {name}, namespace: {namespace}, labels: {{app.kubernetes.io/name: {label}}}}}
spec:
  automountServiceAccountToken: false
  securityContext: {{runAsNonRoot: true, runAsUser: 65534, seccompProfile: {{type: RuntimeDefault}}}}
  containers:
    - name: curl
      image: "{CURL_IMAGE}"
      command: [sleep, "3600"]
      resources: {{requests: {{cpu: 10m, memory: 16Mi}}, limits: {{cpu: 100m, memory: 64Mi}}}}
      securityContext: {{allowPrivilegeEscalation: false, readOnlyRootFilesystem: true, capabilities: {{drop: [ALL]}}}}
"""


def baseline_docs() -> str:
    """The namespace's real baseline, without kinds this test cluster lacks."""
    keep = {"ResourceQuota", "LimitRange", "ServiceAccount", "NetworkPolicy"}
    docs = [d for d in re.split(r"(?m)^---\s*$", BASELINE.read_text())
            if (m := re.search(r"(?m)^kind:\s*(\S+)", d)) and m.group(1) in keep]
    if not any("default-deny-ingress-egress" in d for d in docs):
        raise RuntimeError("baseline.yaml no longer holds the default-deny policy this test relies on")
    return "\n---\n".join(docs)


def request(token: str | None = None, headers: list[tuple[str, str]] | None = None,
            method: str = "GET", pod: str = "client", namespace: str = NS, url: str = URL) -> tuple[int, dict[str, list[str]], str]:
    """One request from a client pod; returns the status and, on a 2xx from
    the echo backend, the headers the backend received."""
    cmd = ["exec", "-n", namespace, pod, "--", "curl", "-sS", "-m", "5", "-o", "-", "-w", "\n__STATUS__%{http_code}",
           "-X", method]
    if token is not None:
        cmd += ["-H", f"Authorization: Bearer {token}"]
    for k, v in headers or []:
        cmd += ["-H", f"{k}: {v}"]
    r = kc(*cmd, url, check=False)
    out = r.stdout
    m = re.search(r"__STATUS__(\d{3})\s*$", out)
    status = int(m.group(1)) if m else 0
    body = out[:m.start()] if m else out
    seen: dict[str, list[str]] = {}
    if status // 100 == 2:
        for line in body.splitlines():
            if ": " in line and not line.startswith(("Hostname", "IP", "RemoteAddr")):
                k, v = line.split(": ", 1)
                seen.setdefault(k, []).append(v)
    return status, seen, body


def backend_calls() -> float:
    """Traefik's request counter for the echo service."""
    m = kc("get", "--raw", "/api/v1/namespaces/kube-system/services/traefik-probe:8082/proxy/metrics").stdout
    total = 0.0
    for line in m.splitlines():
        # Traefik names the route's service <namespace>-<route>-<hash>@kubernetescrd.
        if line.startswith("traefik_service_requests_total{") and f'service="{NS}-forwardauth-probe-' in line:
            total += float(line.rsplit(" ", 1)[1])
    return total


def stub_last() -> dict:
    return json.loads(kc("get", "--raw", "/api/v1/namespaces/veridex-auth/services/auth-service:8080/proxy/__last").stdout)


def identity_only_from_auth(seen: dict[str, list[str]], omitted: set[str] = frozenset()) -> tuple[bool, str]:
    for h in IDENTITY:
        want = [] if h in omitted else [GOOD[h]]
        if seen.get(h, []) != want:
            return False, f"{h}={seen.get(h)} want {want}"
    for h in seen:
        if "_" in h and h.lower().replace("_", "-") in {i.lower() for i in IDENTITY}:
            return False, f"underscore spelling reached the backend: {h}={seen[h]}"
    return True, ""


def eg2(gate: str = "EG2", missed: list[str] | None = None) -> bool:
    ok_all = True
    for label, token in [("no token", None), ("auth 401", "deny401"), ("auth 403", "deny403")]:
        before = backend_calls()
        status, _, _ = request(token)
        time.sleep(1)
        ok = status // 100 != 2 and backend_calls() == before
        ok_all &= ok
        if not ok and missed is not None:
            missed.append(f"EG2 {label}")
        if gate:
            expect(gate, f"{label}: denied ({status}) and the backend is not called", ok, f"status {status}")
    return ok_all


SPOOF = [("X-User-ID", "spoofed-user"), ("X-Tenant-ID", "spoofed-tenant"),
         ("X-Roles", "admin:*"), ("X-PII-Clearance", "9")]


def eg3(gate: str = "EG3", missed: list[str] | None = None) -> bool:
    ok_all = True
    cases = [
        ("spoofed headers, auth returns all four", "good", SPOOF, set()),
        ("spoofed X-Roles, auth omits it", "omit-roles", SPOOF, {"X-Roles"}),
        ("lower-case spoofed headers", "good", [(k.lower(), v) for k, v in SPOOF], set()),
        ("duplicated spoofed headers", "good", SPOOF + SPOOF, set()),
        ("underscore spellings", "good", [("X_User_ID", "spoofed-user"), ("X_Tenant_ID", "spoofed-tenant"),
                                          ("X_Roles", "admin:*"), ("X_PII_Clearance", "9")], set()),
        ("underscore X_Roles, auth omits X-Roles", "omit-roles", [("X_Roles", "admin:*")], {"X-Roles"}),
    ]
    for label, token, headers, omitted in cases:
        status, seen, _ = request(token, headers)
        ok, why = identity_only_from_auth(seen, omitted)
        ok = status == 200 and ok
        ok_all &= ok
        if not ok and missed is not None:
            missed.append(f"EG3 {label}: {why}")
        if gate:
            expect(gate, label, ok, f"status {status}; {why}")
    return ok_all


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--report", help="write the results as JSON to this path")
    ap.add_argument("--keep", action="store_true", help="leave the k3s container running (debugging)")
    opts = ap.parse_args()
    image, prod_args = traefik_from_daemonset()
    args = with_d6(prod_args)
    sh("docker", "run", "-d", "--privileged", "--name", NAME, K3S_IMAGE,
       "server", "--disable=traefik,metrics-server,servicelb,local-storage")
    try:
        wait("k3s API", lambda: kc("get", "--raw", "/readyz", check=False).returncode == 0)
        wait("default ServiceAccount", lambda: kc("get", "sa", "default", check=False).returncode == 0)
        for f in ("crds.yaml", "serviceaccount.yaml", "rbac.yaml"):
            kc("apply", "--server-side", "-f", "-", input=(INGRESS / f).read_text())
        wait("Traefik CRDs", lambda: kc("get", "crd", "middlewares.traefik.io", check=False).returncode == 0)
        kc("create", "namespace", NS)
        kc("label", "namespace", NS, "pod-security.kubernetes.io/enforce=restricted")
        kc("apply", "-f", "-", input=baseline_docs())
        kc("apply", "-f", "-", input=STUB_MANIFEST)
        kc("apply", "-f", "-", input=traefik_manifest(image, args))
        for f in sorted(D3.glob("*.yaml")):
            kc("apply", "-f", "-", input=f.read_text())
        kc("apply", "-f", "-", input=client_manifest("client", NS, "forwardauth-probe-client"))
        kc("create", "namespace", "elsewhere")
        kc("apply", "-f", "-", input=client_manifest("outsider", "elsewhere", "outsider"))
        kc("-n", "kube-system", "rollout", "status", "deploy/traefik", "--timeout=240s")
        kc("-n", "veridex-auth", "rollout", "status", "deploy/auth-service", "--timeout=240s")
        kc("-n", NS, "rollout", "status", "deploy/forwardauth-probe-echo", "--timeout=240s")
        for ns, pod in ((NS, "client"), ("elsewhere", "outsider")):
            kc("-n", ns, "wait", "--for=condition=Ready", f"pod/{pod}", "--timeout=240s")
        print(f"Traefik {image.split('@')[0]}; args from daemonset.yaml plus D6: "
              f"{[a for a in args if a not in prod_args]}")

        wait("route serving a good token", lambda: request("good")[0] == 200, timeout=120)
        before = backend_calls()
        status, seen, _ = request("good", [("X-Request-ID", "rid-1")])
        time.sleep(1)
        moved = backend_calls() > before
        expect("control", "a good token reaches the backend and the counter moves", status == 200 and moved,
               f"status {status}")
        if not moved:
            m = kc("get", "--raw", "/api/v1/namespaces/kube-system/services/traefik-probe:8082/proxy/metrics").stdout
            print("\n".join(l for l in m.splitlines() if "service" in l and not l.startswith("#"))[:3000])
            raise RuntimeError("the backend counter does not work, so no 'backend not called' check can be trusted")
        ok, why = identity_only_from_auth(seen)
        expect("control", "the backend receives auth's identity headers", ok, why)
        expect("control", "X-Request-ID is passed on", seen.get("X-Request-Id") == ["rid-1"], str(seen.get("X-Request-Id")))

        eg2()
        eg3()

        # Hop-by-hop: Connection names an identity header after auth set it.
        status, seen, _ = request("good", [("Connection", "X-User-ID")])
        present = [h for h in IDENTITY if h in seen]
        all_or_none = status // 100 != 2 or len(present) in (0, len(IDENTITY))
        expect("EG3", "Connection: X-User-ID leaves every identity header or none",
               all_or_none, f"status {status}; present {present}")

        # What auth-service is sent.
        request("good", [("Cookie", "session=secret"), ("X-Custom", "z"), ("X-Request-ID", "rid-2")], method="POST")
        last = stub_last()["last"]
        names = {k.lower() for k, _ in last["headers"]}
        expect("auth-request", "auth is asked with GET even for a POST", last["method"] == "GET", last["method"])
        expect("auth-request", "Authorization and X-Request-ID are sent", {"authorization", "x-request-id"} <= names, str(sorted(names)))
        expect("auth-request", "Cookie and other client headers are not sent", not names & {"cookie", "x-custom"}, str(sorted(names)))

        # EG4: auth errors and auth down.
        for label, token in [("auth 500", "err500"), ("auth 503", "unavail503")]:
            before = backend_calls()
            status, _, _ = request(token)
            time.sleep(1)
            expect("EG4", f"{label}: denied ({status}) and the backend is not called",
                   status // 100 != 2 and backend_calls() == before, f"status {status}")
        kc("-n", "veridex-auth", "scale", "deploy/auth-service", "--replicas=0")
        wait("auth stub gone", lambda: kc("-n", "veridex-auth", "get", "pods", "-l",
                                          "app.kubernetes.io/name=auth-service", "-o", "name").stdout.strip() == "", timeout=120)
        before = backend_calls()
        status, _, _ = request("good")
        time.sleep(1)
        expect("EG4", f"auth down: denied ({status}) and the backend is not called",
               status // 100 != 2 and backend_calls() == before, f"status {status}")
        kc("-n", "veridex-auth", "scale", "deploy/auth-service", "--replicas=1")
        kc("-n", "veridex-auth", "rollout", "status", "deploy/auth-service", "--timeout=120s")
        wait("auth stub back", lambda: request("good")[0] == 200, timeout=60)

        # Around Traefik: straight to the echo Service.
        echo = f"http://forwardauth-probe-echo.{NS}.svc.cluster.local:8080/"
        status, _, _ = request("good", url=echo)
        expect("EG10", "the probe client cannot call the echo backend directly", status // 100 != 2, f"status {status}")
        status, _, _ = request("good", pod="outsider", namespace="elsewhere", url=echo)
        expect("EG10", "a pod in another namespace cannot call the echo backend directly", status // 100 != 2, f"status {status}")
        status, _, _ = request("good", pod="outsider", namespace="elsewhere")
        expect("control", "the outsider can reach Traefik, so the refusals above are the policy",
               status == 200, f"status {status}")

        # EG5: each layer is load-bearing.
        mw = (D3 / "middlewares.yaml").read_text()
        probe = (D3 / "probe.yaml").read_text()
        mutants = [
            ("no strip middleware", None, probe.replace("        - name: strip-identity-headers\n", "")),
            ("X-User-ID missing from authResponseHeaders", mw.replace("      - X-User-ID\n", "", 1), None),
            ("no forwardauth middleware", None, probe.replace("        - name: forwardauth\n", "")),
        ]
        for label, mw_variant, probe_variant in mutants:
            if mw_variant:
                kc("apply", "-f", "-", input=mw_variant)
            if probe_variant:
                kc("apply", "-f", "-", input=probe_variant)
            time.sleep(4)  # let Traefik reload the route
            missed: list[str] = []
            eg2(gate="", missed=missed)
            eg3(gate="", missed=missed)
            expect("EG5", f"mutant '{label}' fails EG2 or EG3", bool(missed), "; ".join(missed) or "nothing failed")
            kc("apply", "-f", "-", input=mw)
            kc("apply", "-f", "-", input=probe)
            time.sleep(4)
        expect("EG5", "after the mutants, the real chain passes EG2 and EG3 again", eg2(gate="") and eg3(gate=""))
    finally:
        if opts.keep:
            print(f"kept container {NAME}")
        else:
            sh("docker", "rm", "-f", NAME, check=False)

    if opts.report:
        Path(opts.report).parent.mkdir(parents=True, exist_ok=True)
        Path(opts.report).write_text(json.dumps({"traefik_image": image, "args": args, "results": results,
                                                 "failures": failures}, indent=2))
    print(f"\n{len(results) - len(failures)} of {len(results)} checks passed")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
