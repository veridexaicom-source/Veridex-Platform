#!/usr/bin/env python3
"""Reproduce kubernetes/platform/workflow/temporal/temporal.yaml from the pinned chart.

    python gitops/vendor/temporal/render.py            # rewrite the manifest
    python gitops/vendor/temporal/render.py --check    # exit 1 if it differs

Needs Docker (helm runs in the same digest-pinned container
gitops/vendor/nats/render.py uses, with no network) and PyYAML. The chart
tarball is fetched from its GitHub release and its sha256 is checked before
anything is rendered.

Values live in values.yaml next to this file. What this script adds:
  1. Every image pinned by digest: temporalio/server and temporalio/admin-tools
     1.31.2, the chart's appVersion (v1.31.3, a security release, has no
     published image yet; see VERSION), and temporalio/ui 2.52.0, the chart's
     default web image.
  2. `helm template --skip-tests`.
  3. metadata.namespace set on every object, as for NATS.
  4. The schema Job stripped of its Helm pre-install hook annotations (Argo
     CD does not run Helm hooks) and given sync-wave -1 as an ORDINARY
     resource -- not an Argo CD hook. Live-verified 2026-09-23: an Argo hook
     of any declared type runs as its own pass, before every ordinary
     resource regardless of the ordinary resource's own sync-wave, so a
     wave -2 ServiceAccount never gets created while a wave -1 hook is still
     pending -- sync-wave only orders resources *within* the same category
     (hook or ordinary), never a hook against a plain resource. The chart's
     own namespace Job avoids this the same way: an ordinary resource, not a
     hook. Argo's built-in Job health check (Healthy = Complete) gates the
     next wave exactly as a hook's own completion would, so nothing but the
     ordering mechanism changes. 00-serviceaccount.yaml sits at wave -2 and
     the server Deployments at the default wave 0, so Argo creates the
     ServiceAccount, runs the schema Job to completion, then starts the
     server. Unlike a hook, a plain Job cannot be replaced if its spec ever
     changes (Jobs are immutable); accepted for now since O10 is test data
     only, tracked as a limitation for the next chart bump.
  6. When UI_PROXY_IMAGE is set: the web UI's Temporal token proxy
     (client-auth plan TA-2, D11; web_token_proxy below). Off (None) until
     the worker image that carries /ui-token-proxy is published, so the
     render is unchanged until then.

Asserted on the output, so an upstream change of shape stops here:
  - no NetworkPolicy of any kind (O10), no Secret (the database password comes
    only from temporal-db-credentials.enc.yaml), no Ingress and no admin-tools
    Deployment;
  - every image pinned by digest;
  - every server Deployment's pods carry veridex.io/db-client=temporal, the
    label the `temporal` CNPG Cluster's declared network policy admits; the
    web UI's pods do not (it never talks to PostgreSQL);
  - web UI: exactly one Deployment, behind a ClusterIP Service only (it is
    published by a Traefik route, never a NodePort or LoadBalancer); it mounts
    only ca.crt of the frontend certificate Secret and verifies the frontend
    certificate (TEMPORAL_TLS_ENABLE_HOST_VERIFICATION=true -- the UI's
    default skips verification);
  - Pod Security `restricted` on every pod and container: runAsNonRoot,
    RuntimeDefault seccomp, no privilege escalation, all capabilities dropped;
  - both datastores in the rendered server config use TLS and point at the
    `temporal` Cluster;
  - the schema Job is an ORDINARY resource (no Argo CD hook annotation) at a
    sync-wave after the ServiceAccount and Secret and before every other
    object;
  - frontend TLS: the server config names the frontend certificate, key and
    CA; every server Deployment mounts the temporal-frontend-tls Secret as a
    whole directory (no subPath, so renewals arrive); the namespace Job
    mounts only its ca.crt and has the CLI's CA variable; nothing mounts the
    temporal-ca Secret (the CA private key).
  - internode mTLS (client-auth plan TA-1): the server config requires client
    certificates internode and names the internode certificate, key, CA and
    serverName; every server Deployment mounts the whole
    temporal-internode-tls Secret at /etc/temporal/tls/internode (no
    subPath); the schema Job and the web UI never reference it.
"""

import argparse
import copy
import hashlib
import pathlib
import re
import subprocess
import sys
import textwrap
import tempfile
import urllib.request

import yaml

CHART_VERSION = "1.6.0"
CHART_URL = (
    "https://github.com/temporalio/helm-charts/releases/download/"
    f"temporal-{CHART_VERSION}/temporal-{CHART_VERSION}.tgz"
)
CHART_SHA256 = "4ea557365bca72e635ae82fc4a93d586df238946e5d5a19eb32a8a24748449f9"
HELM_IMAGE = (
    "alpine/helm:3.19.0@sha256:"
    "aef9b56f64e866207d9591d0abd8f6d767b36aadd12edf68f8a719716d9d29c9"
)
SERVER_TAG = "1.31.2@sha256:b5ecdb8282bededae2a10c36e8d862e27d0bc2d247fc73c5416025997ab4a1da"
ADMINTOOLS_TAG = "1.31.2@sha256:dbc5fcd6ee8f0f4d808bf765af9a87dea9d8a283abfdcfbd2fc148496ba66107"
WEB_TAG = "2.52.0@sha256:fc47cd8202c98ed868745fd9f2f011585232676d08da621b9a6d7bc4653c17aa"
SETS = {
    "server.image.repository": "temporalio/server",
    "server.image.tag": SERVER_TAG,
    "admintools.image.repository": "temporalio/admin-tools",
    "admintools.image.tag": ADMINTOOLS_TAG,
    "web.image.repository": "temporalio/ui",
    "web.image.tag": WEB_TAG,
}
NAMESPACE = "veridex-messaging"
RELEASE = "temporal"
KUBE_VERSION = "1.36.4"
DB_HOST = "temporal-rw.veridex-database.svc.cluster.local:5432"
DB_LABEL = ("veridex.io/db-client", "temporal")
SCHEMA_JOB = "temporal-schema"
SCHEMA_WAVE = -1
NAMESPACE_JOB_PREFIX = "temporal-namespace-"
TLS_SECRET = "temporal-frontend-tls"
INTERNODE_SECRET = "temporal-internode-tls"
INTERNODE_DIR = "/etc/temporal/tls/internode"
CA_SECRET = "temporal-ca"
CA_VOLUME = "frontend-ca"
CLI_CA_ENV = "TEMPORAL_TLS_SERVER_CA_CERT_PATH"
WEB = "temporal-web"
IFE = "temporal-internal-frontend"
# Client-auth plan TA-2, D11: the web UI's token proxy. The chart cannot add
# a sidecar or give the UI its own ServiceAccount, so web_token_proxy does.
# Set UI_PROXY_IMAGE to the veridex-temporal-worker digest published by
# .github/workflows/temporal-worker.yml from a commit that contains
# cmd/ui-token-proxy; None leaves the web UI exactly as the chart renders it.
UI_PROXY_IMAGE = "ghcr.io/veridexaicom-source/veridex-temporal-worker@sha256:3ba2793b82046aaaa7bddd244f91f768f1138f057126bbeb7c524582fd5a20c8"
UI_PROXY_CONTAINER = "ui-token-proxy"
WEB_SA = "temporal-web"
UI_PORT = 8081
AUTH_CLIENT_LABEL = ("veridex.io/auth-client", "true")
UI_TOKEN_URL = "http://auth-service.veridex-auth.svc.cluster.local:8080/v1/workload/temporal-token"
UI_TOKEN_DIR = "/var/run/secrets/veridex-auth"
UI_TOKEN_VOLUME = "veridex-auth-token"
# With the proxy, the UI's token is read-only (temporal-system:read,
# auth-service; ledger O25), so the UI hides write actions it could not use,
# and opens on `veridex`.
WEB_PROXY_ENV = {
    "TEMPORAL_UI_PORT": str(UI_PORT),
    "TEMPORAL_DEFAULT_NAMESPACE": "veridex",
    "TEMPORAL_DISABLE_WRITE_ACTIONS": "true",
}
WEB_ENV = {
    "TEMPORAL_ADDRESS": "temporal-frontend.veridex-messaging.svc:7233",
    "TEMPORAL_TLS_CA": "/etc/temporal/tls/ca/ca.crt",
    "TEMPORAL_TLS_SERVER_NAME": "temporal-frontend.veridex-messaging.svc",
    "TEMPORAL_TLS_ENABLE_HOST_VERIFICATION": "true",
}

HERE = pathlib.Path(__file__).resolve().parent
REPO = HERE.parents[2]
OUT = REPO / "kubernetes" / "platform" / "workflow" / "temporal" / "temporal.yaml"
HEADER = f"""\
# GENERATED by gitops/vendor/temporal/render.py from {CHART_URL}
# sha256 {CHART_SHA256} with gitops/vendor/temporal/values.yaml.
# Do not edit by hand: change values.yaml or render.py and re-render.
"""


def fetch():
    with urllib.request.urlopen(CHART_URL, timeout=60) as resp:  # noqa: S310
        body = resp.read()
    got = hashlib.sha256(body).hexdigest()
    if got != CHART_SHA256:
        sys.exit(f"chart sha256 mismatch: expected {CHART_SHA256}, got {got}")
    return body


def helm_template(chart: bytes) -> str:
    with tempfile.TemporaryDirectory() as tmp:
        tmpdir = pathlib.Path(tmp)
        (tmpdir / "chart.tgz").write_bytes(chart)
        (tmpdir / "values.yaml").write_text((HERE / "values.yaml").read_text(encoding="utf-8"), encoding="utf-8")
        sets = []
        for key, value in SETS.items():
            sets += ["--set", f"{key}={value}"]
        cmd = [
            "docker", "run", "--rm", "--network", "none",
            "-v", f"{tmpdir}:/work:ro", HELM_IMAGE,
            "template", RELEASE, "/work/chart.tgz",
            "--namespace", NAMESPACE, "--kube-version", KUBE_VERSION,
            "--skip-tests", "-f", "/work/values.yaml", *sets,
        ]
        res = subprocess.run(cmd, capture_output=True, text=True, check=False)
        if res.returncode != 0:
            sys.exit(f"helm template failed:\n{res.stderr}")
        return res.stdout


def schema_as_ordinary_resource(docs):
    """Strip the chart's Helm pre-install hook off the schema Job and give it a
    plain sync-wave instead (see 4. above -- not an Argo CD hook)."""
    for d in docs:
        if d["kind"] == "Job" and d["metadata"]["name"] == SCHEMA_JOB:
            ann = d["metadata"].get("annotations") or {}
            if "pre-install" not in ann.get("helm.sh/hook", ""):
                sys.exit(f"{SCHEMA_JOB} is no longer a Helm pre-install hook upstream; revisit render.py")
            ann = {k: v for k, v in ann.items() if not k.startswith("helm.sh/hook")}
            ann["argocd.argoproj.io/sync-wave"] = str(SCHEMA_WAVE)
            d["metadata"]["annotations"] = ann
            return
    sys.exit(f"{SCHEMA_JOB} Job not rendered")


def namespace_job_tls(docs):
    """Give the namespace Job the CA-only volume its mounts refer to, then
    name it by content (see 5. above). Gate ledger O28 dropped the Job
    (server.config.namespaces.create: false), so today there is none."""
    jobs = [d for d in docs if d["kind"] == "Job" and d["metadata"]["name"].startswith(NAMESPACE_JOB_PREFIX)]
    if not jobs:
        return
    if len(jobs) != 1:
        sys.exit(f"expected at most one namespace Job, found {len(jobs)}")
    job = jobs[0]
    spec = job["spec"]["template"]["spec"]
    if spec.get("volumes"):
        sys.exit("the chart now declares volumes on the namespace Job; revisit render.py")
    spec["volumes"] = [
        {"name": CA_VOLUME, "secret": {"secretName": TLS_SECRET, "items": [{"key": "ca.crt", "path": "ca.crt"}]}}
    ]
    creators = [c for c in spec.get("initContainers", []) if c["name"].startswith("create-")]
    if not creators:
        sys.exit("namespace Job has no create-<namespace> init containers; revisit render.py")
    for c in creators:
        c.setdefault("env", []).append({"name": CLI_CA_ENV, "value": "/etc/temporal/tls/ca/ca.crt"})
        c.setdefault("volumeMounts", []).append({"name": CA_VOLUME, "mountPath": "/etc/temporal/tls/ca", "readOnly": True})
    digest = hashlib.sha256(
        yaml.safe_dump(job["spec"]["template"], sort_keys=True).encode()
    ).hexdigest()[:8]
    name = f"{NAMESPACE_JOB_PREFIX}{CHART_VERSION.replace('.', '-')}-{digest}"
    job["metadata"]["name"] = name
    job["spec"]["template"]["metadata"]["name"] = name


def web_token_proxy(docs):
    """Put ui-token-proxy in front of the web UI, in the same pod (D11).

    The proxy takes the UI's port name `http` (8080), which the chart's
    Service targets and the probes use; the UI moves to 8081, reachable only
    inside the pod (the temporal-web network policy admits 8081 to kubelet
    probes alone). The pod runs as its own ServiceAccount, temporal-web,
    which auth-service maps to temporal-system:read (O25), and projects a token for
    auth-service into the proxy container only.
    """
    if UI_PROXY_IMAGE is None:
        return
    web = next(d for d in docs if d["kind"] == "Deployment" and d["metadata"]["name"] == WEB)
    template = web["spec"]["template"]
    spec = template["spec"]
    if len(spec["containers"]) != 1:
        sys.exit(f"Deployment/{WEB} no longer has exactly one container upstream; revisit web_token_proxy")
    ui = spec["containers"][0]
    if [p.get("name") for p in ui.get("ports") or []] != ["http"] or ui["ports"][0].get("containerPort") != 8080:
        sys.exit(f"Deployment/{WEB}'s UI container no longer serves http on 8080 upstream; revisit web_token_proxy")
    for probe in ("livenessProbe", "readinessProbe"):
        body = ui.get(probe) or {}
        target = body.get("tcpSocket") or body.get("httpGet") or {}
        if target.get("port") != "http":
            sys.exit(f"Deployment/{WEB}'s {probe} no longer targets port http upstream; revisit web_token_proxy")
        target["port"] = "ui"
    ui["ports"] = [{"name": "ui", "containerPort": UI_PORT, "protocol": "TCP"}]
    env = [e for e in ui.get("env") or [] if e["name"] not in WEB_PROXY_ENV]
    env += [{"name": k, "value": v} for k, v in WEB_PROXY_ENV.items()]
    ui["env"] = env
    spec["containers"].append({
        "name": UI_PROXY_CONTAINER,
        "image": UI_PROXY_IMAGE,
        "imagePullPolicy": "IfNotPresent",
        "command": ["/ui-token-proxy"],
        "env": [
            {"name": "UI_PROXY_LISTEN", "value": ":8080"},
            {"name": "UI_PROXY_UPSTREAM", "value": f"http://127.0.0.1:{UI_PORT}"},
            {"name": "TEMPORAL_AUTH_TOKEN_URL", "value": UI_TOKEN_URL},
            {"name": "TEMPORAL_AUTH_SA_TOKEN_FILE", "value": f"{UI_TOKEN_DIR}/token"},
        ],
        "ports": [{"name": "http", "containerPort": 8080, "protocol": "TCP"}],
        # Through the proxy to the UI's /healthz, so ready means both are up.
        "readinessProbe": {"httpGet": {"path": "/healthz", "port": "http"}, "initialDelaySeconds": 5},
        "livenessProbe": {"tcpSocket": {"port": "http"}, "initialDelaySeconds": 5},
        # Fits the wave6-baseline quota with the UI (see values.yaml).
        "resources": {"requests": {"cpu": "10m", "memory": "16Mi"}, "limits": {"cpu": "100m", "memory": "64Mi"}},
        # A copy, not a reference: shared objects would be dumped as YAML
        # anchors and aliases.
        "securityContext": {
            **copy.deepcopy(ui.get("securityContext") or {}),
            "readOnlyRootFilesystem": True,
        },
        "volumeMounts": [{"name": UI_TOKEN_VOLUME, "mountPath": UI_TOKEN_DIR, "readOnly": True}],
    })
    # A projected token with audience veridex-auth: the API server refuses
    # it; it proves the pod's identity to auth-service only. 600s is the
    # Kubernetes minimum.
    spec.setdefault("volumes", []).append({
        "name": UI_TOKEN_VOLUME,
        "projected": {"sources": [{"serviceAccountToken": {"audience": "veridex-auth", "expirationSeconds": 600, "path": "token"}}]},
    })
    spec["serviceAccountName"] = WEB_SA
    spec["automountServiceAccountToken"] = False
    template["metadata"].setdefault("labels", {})[AUTH_CLIENT_LABEL[0]] = AUTH_CLIENT_LABEL[1]


# Client-auth plan TA-4 (owner decision "a", 2026-10-04): history, matching
# and the internal frontend check their own rpc port over loopback, inside
# the container, instead of the kubelet dialling the pod IP. On this cluster
# Cilium intermittently resolves the kubelet's probe source as `world`
# (kubernetes/cluster/policies/argocd-health-probes.yaml), which is the only
# reason 7234/7235/7236 admit `world`; with no kubelet traffic to those ports
# that admission can go (TA-4b). Same check as the chart's tcpSocket probe --
# the port accepts a connection -- made with the image's BusyBox nc
# (verified in temporalio/server:1.31.2 as uid 1000 on a read-only root: an
# open port exits 0, a closed one 1). The frontend keeps its tcpSocket probes
# (7233 keeps `world`, plan section 3.3 of TA-4).
LOOPBACK_PROBED = ("temporal-history", "temporal-matching", "temporal-internal-frontend")
NC = "/usr/bin/nc"


def loopback_probe(port, initial_delay=None):
    probe = {"exec": {"command": [NC, "-z", "-w", "2", "127.0.0.1", str(port)]}, "timeoutSeconds": 5}
    if initial_delay is not None:
        probe["initialDelaySeconds"] = initial_delay
    return probe


def loopback_probes(docs):
    for name in LOOPBACK_PROBED:
        dep = next((d for d in docs if d["kind"] == "Deployment" and d["metadata"]["name"] == name), None)
        if dep is None:
            sys.exit(f"Deployment/{name} not rendered; revisit loopback_probes")
        spec = dep["spec"]["template"]["spec"]
        if len(spec["containers"]) != 1:
            sys.exit(f"Deployment/{name} no longer has one container upstream; revisit loopback_probes")
        c = spec["containers"][0]
        rpc = [p["containerPort"] for p in c.get("ports") or [] if p.get("name") == "rpc"]
        if len(rpc) != 1:
            sys.exit(f"Deployment/{name} has no single rpc port upstream; revisit loopback_probes")
        for kind in ("livenessProbe", "readinessProbe"):
            probe = c.get(kind) or {}
            if (probe.get("tcpSocket") or {}).get("port") != "rpc" or set(probe) - {"tcpSocket", "initialDelaySeconds"}:
                sys.exit(f"Deployment/{name} {kind} is no longer the chart's tcpSocket rpc probe upstream; revisit loopback_probes")
            c[kind] = loopback_probe(rpc[0], probe.get("initialDelaySeconds"))


def assert_loopback_probes(docs):
    """No kubelet probe may dial history, matching or the internal frontend
    over the network once TA-4b removes `world` from their ports."""
    for name in LOOPBACK_PROBED:
        dep = next(d for d in docs if d["kind"] == "Deployment" and d["metadata"]["name"] == name)
        c = dep["spec"]["template"]["spec"]["containers"][0]
        rpc = next(p["containerPort"] for p in c["ports"] if p.get("name") == "rpc")
        for kind in ("livenessProbe", "readinessProbe", "startupProbe"):
            probe = c.get(kind)
            if probe is None:
                if kind == "startupProbe":
                    continue
                sys.exit(f"Deployment/{name} lost its {kind}")
            if any(k in probe for k in ("tcpSocket", "httpGet", "grpc")):
                sys.exit(f"Deployment/{name} {kind} dials the pod over the network; it must be the loopback exec probe")
            if probe.get("exec", {}).get("command") != [NC, "-z", "-w", "2", "127.0.0.1", str(rpc)]:
                sys.exit(f"Deployment/{name} {kind} is not the loopback check of its rpc port {rpc}")


def assert_internal_frontend(docs, config):
    """TA-3 PR 1 (D12): Temporal's system clients use the internal frontend,
    never the public one, so PR 2 can require tokens on the public frontend
    without locking them out. Verified against the 1.31.2 source: with an
    internal-frontend service and no publicClient, they dial it with
    internode TLS."""
    if "internal-frontend:" not in config:
        sys.exit("rendered server config lacks the internal-frontend service")
    if "publicClient" in config:
        sys.exit("rendered server config still sets publicClient; the system worker would bypass the internal frontend")
    if not any(d["kind"] == "Deployment" and d["metadata"]["name"] == IFE for d in docs):
        sys.exit(f"Deployment/{IFE} not rendered")


# TA-3 PR 2 (D13): the frontend authorizer, exactly as rendered under
# global.authorization.
AUTHORIZATION = {
    "authorizer": "default",
    "claimMapper": "default",
    "permissionsClaimName": "permissions",
    "audience": "temporal-frontend",
    "jwtKeyProvider": {
        "keySourceURIs": ["http://auth-service.veridex-auth.svc.cluster.local:8080/.well-known/jwks.json"],
        "refreshInterval": "1m",
    },
}


def assert_authorization(config):
    """Any other value -- a missing audience, a second key source, another
    claim mapper -- changes who Temporal lets in, so it must be a reviewed
    change here as well as in values.yaml (client-auth plan TA-3 PR 2)."""
    lines = config.splitlines()
    heads = [i for i, l in enumerate(lines) if l.strip() == "authorization:"]
    if len(heads) != 1:
        sys.exit(f"rendered server config has {len(heads)} authorization blocks, expected 1 (TA-3 PR 2)")
    head = heads[0]
    indent = len(lines[head]) - len(lines[head].lstrip())
    body = []
    for l in lines[head + 1:]:
        if l.strip() and len(l) - len(l.lstrip()) <= indent:
            break
        body.append(l)
    got = yaml.safe_load(textwrap.dedent("\n".join(body)))
    if got != AUTHORIZATION:
        sys.exit(f"rendered authorization is {got!r}, expected {AUTHORIZATION!r}")


def wave(obj):
    return int(((obj.get("metadata") or {}).get("annotations") or {}).get("argocd.argoproj.io/sync-wave", "0"))


def pod_specs(docs):
    """(kind/name, pod spec) for every workload template in the output."""
    for d in docs:
        if d["kind"] in ("Deployment", "StatefulSet", "DaemonSet", "Job"):
            yield f"{d['kind']}/{d['metadata']['name']}", d["spec"]["template"]


def assert_restricted(name, template):
    spec = template["spec"]
    pod = spec.get("securityContext") or {}
    for c in spec.get("containers", []) + spec.get("initContainers", []):
        sc = c.get("securityContext") or {}
        if sc.get("allowPrivilegeEscalation") is not False:
            sys.exit(f"{name}/{c['name']}: allowPrivilegeEscalation is not false")
        if "ALL" not in ((sc.get("capabilities") or {}).get("drop") or []):
            sys.exit(f"{name}/{c['name']}: capabilities do not drop ALL")
        if sc.get("runAsNonRoot", pod.get("runAsNonRoot")) is not True:
            sys.exit(f"{name}/{c['name']}: runAsNonRoot is not true")
        seccomp = (sc.get("seccompProfile") or pod.get("seccompProfile") or {}).get("type")
        if seccomp not in ("RuntimeDefault", "Localhost"):
            sys.exit(f"{name}/{c['name']}: seccompProfile is {seccomp!r}")


def assert_shape(docs):
    kinds = [d["kind"] for d in docs]
    bad = [k for k in kinds if "NetworkPolicy" in k]
    if bad:
        sys.exit(f"chart rendered network policy objects {bad}; O10 forbids them here")
    for forbidden in ("Secret", "Ingress"):
        if forbidden in kinds:
            sys.exit(f"chart rendered a {forbidden}; not allowed here")
    for d in docs:
        n = d["metadata"]["name"]
        if d["kind"] == "Deployment" and "admintools" in n:
            sys.exit(f"{n} rendered; admin-tools must stay disabled")
    text = yaml.safe_dump_all(docs)
    for line in text.splitlines():
        if "image:" in line and "@sha256:" not in line:
            sys.exit(f"unpinned image survived: {line.strip()}")
    deployments = [d for d in docs if d["kind"] == "Deployment"]
    if not deployments:
        sys.exit("no Temporal Deployments rendered")
    for d in deployments:
        labels = d["spec"]["template"]["metadata"].get("labels") or {}
        if d["metadata"]["name"] == WEB:
            if DB_LABEL[0] in labels:
                sys.exit(f"Deployment/{WEB} pods carry {DB_LABEL[0]}; the web UI must not reach PostgreSQL")
        elif labels.get(DB_LABEL[0]) != DB_LABEL[1]:
            sys.exit(f"Deployment/{d['metadata']['name']} pods lack {DB_LABEL[0]}={DB_LABEL[1]}")
    for name, template in pod_specs(docs):
        assert_restricted(name, template)
        # O10: dedicated ServiceAccount, never `default`. With the token
        # proxy, the web UI has its own (D11): every other pod keeps
        # `temporal`, which auth-service never maps to a Temporal token.
        want = WEB_SA if (name == f"Deployment/{WEB}" and UI_PROXY_IMAGE) else "temporal"
        if template["spec"].get("serviceAccountName") != want:
            sys.exit(f"{name} runs as {template['spec'].get('serviceAccountName', 'default')!r}, not the dedicated {want} ServiceAccount")
    config = "\n".join(
        str(v) for d in docs if d["kind"] == "ConfigMap" for v in (d.get("data") or {}).values()
    )
    if config.count(DB_HOST) < 2:
        sys.exit("rendered server config does not point both datastores at the temporal Cluster")
    if "enableHostVerification: false" not in config or "enabled: true" not in config:
        sys.exit("rendered server config lacks the TLS block for its datastores")
    # The schema Job must run after its ServiceAccount exists and before the
    # server starts. The chart's namespace Job is deliberately an ordinary Job
    # whose name carries the chart version and a hash of its pod template
    # (namespace_job_tls), so a change creates a new Job instead of mutating
    # an immutable one; it waits for the frontend itself.
    jobs = {d["metadata"]["name"]: d for d in docs if d["kind"] == "Job"}
    schema = jobs.get(SCHEMA_JOB)
    if not schema:
        sys.exit(f"{SCHEMA_JOB} Job missing")
    ann = schema["metadata"].get("annotations") or {}
    if any(k.startswith("helm.sh/hook") for k in ann) or "argocd.argoproj.io/hook" in ann:
        sys.exit(f"{SCHEMA_JOB} still carries a hook annotation (Helm's or Argo CD's): {ann}")
    if ann.get("argocd.argoproj.io/sync-wave") != str(SCHEMA_WAVE):
        sys.exit(f"{SCHEMA_JOB} is not an ordinary resource at sync-wave {SCHEMA_WAVE}: {ann}")
    others = [d for d in docs if d is not schema and wave(d) <= SCHEMA_WAVE]
    if others:
        sys.exit(f"{[d['kind'] + '/' + d['metadata']['name'] for d in others]} would sync no later than {SCHEMA_JOB}")
    sa = yaml.safe_load((OUT.parent / "00-serviceaccount.yaml").read_text(encoding="utf-8"))
    if sa["kind"] != "ServiceAccount" or sa["metadata"]["name"] != "temporal" or wave(sa) >= SCHEMA_WAVE:
        sys.exit(f"00-serviceaccount.yaml must declare ServiceAccount temporal at a sync-wave below {SCHEMA_WAVE}")
    # The schema Job also reads temporal-db-credentials, generated by ksops in
    # its own Kustomization (db-credentials/) specifically so it can carry a
    # sync-wave via commonAnnotations -- see the comment there for why not a
    # patch or an edit to the .enc.yaml itself.
    cred_kust = yaml.safe_load((OUT.parent / "db-credentials" / "kustomization.yaml").read_text(encoding="utf-8"))
    secret_wave = (cred_kust.get("commonAnnotations") or {}).get("argocd.argoproj.io/sync-wave")
    if secret_wave is None or int(secret_wave) >= SCHEMA_WAVE:
        sys.exit(f"db-credentials/kustomization.yaml must set commonAnnotations sync-wave below {SCHEMA_WAVE}")
    # The schema Job connects to PostgreSQL too, so it needs the same label as
    # the server pods or the declared database policy would block it.
    if (schema["spec"]["template"]["metadata"].get("labels") or {}).get(DB_LABEL[0]) != DB_LABEL[1]:
        sys.exit(f"temporal-schema Job pods lack {DB_LABEL[0]}={DB_LABEL[1]}")
    # Gate ledger O28: the chart's namespace Job is dropped. With the
    # internal frontend the chart points it at port 7236, which needs the
    # internode client certificate it does not hold, and from TA-3 PR 2 the
    # public frontend needs a token it does not hold either.
    if any(n.startswith(NAMESPACE_JOB_PREFIX) for n in jobs):
        sys.exit("the chart's namespace Job is rendered again; gate ledger O28 dropped it")
    assert_internal_frontend(docs, config)
    assert_authorization(config)
    assert_tls(docs, config)
    assert_internode(docs, config)
    assert_web(docs)


def assert_web(docs):
    """Web UI: see the docstring's web UI assertion."""
    webs = [d for d in docs if d["kind"] == "Deployment" and d["metadata"]["name"] == WEB]
    if len(webs) != 1:
        sys.exit(f"expected one Deployment/{WEB}, found {len(webs)}")
    svc = [d for d in docs if d["kind"] == "Service" and d["metadata"]["name"] == WEB]
    if len(svc) != 1 or svc[0]["spec"].get("type", "ClusterIP") != "ClusterIP":
        sys.exit(f"Service/{WEB} must exist exactly once, type ClusterIP")
    spec = webs[0]["spec"]["template"]["spec"]
    containers = spec.get("containers", []) + spec.get("initContainers", [])
    if UI_PROXY_IMAGE is not None:
        assert_web_proxy(webs[0], containers)
        containers = containers[:1]
    elif len(containers) != 1:
        sys.exit(f"Deployment/{WEB} must run exactly one container")
    names = [e["name"] for e in containers[0].get("env") or []]
    dupes = sorted({n for n in names if names.count(n) > 1})
    if dupes:
        sys.exit(f"Deployment/{WEB} sets {dupes} more than once; the last one silently wins")
    env = {e["name"]: e.get("value") for e in containers[0].get("env") or []}
    for key, value in WEB_ENV.items():
        if env.get(key) != value:
            sys.exit(f"Deployment/{WEB} needs {key}={value!r}, has {env.get(key)!r}")
    if containers[0].get("envFrom"):
        sys.exit(f"Deployment/{WEB} takes env from a Secret or ConfigMap; it could override the TLS settings")


def assert_web_proxy(web, containers):
    """D11: the UI is reachable only through the token proxy, and only the
    proxy holds the pod's token for auth-service."""
    template = web["spec"]["template"]
    spec = template["spec"]
    if [c["name"] for c in containers] != ["temporal-web", UI_PROXY_CONTAINER]:
        sys.exit(f"Deployment/{WEB} must run the UI then {UI_PROXY_CONTAINER}, has {[c['name'] for c in containers]}")
    ui, px = containers
    if px["image"] != UI_PROXY_IMAGE or "@sha256:" not in px["image"]:
        sys.exit(f"{UI_PROXY_CONTAINER} image must be UI_PROXY_IMAGE pinned by digest")
    if [(p["name"], p["containerPort"]) for p in px["ports"]] != [("http", 8080)]:
        sys.exit(f"{UI_PROXY_CONTAINER} must own port http (8080), the Service's target")
    if [(p["name"], p["containerPort"]) for p in ui["ports"]] != [("ui", UI_PORT)]:
        sys.exit(f"the UI container must serve only {UI_PORT}, never the Service's port")
    uenv = {e["name"]: e.get("value") for e in ui.get("env") or []}
    for k, v in WEB_PROXY_ENV.items():
        if uenv.get(k) != v:
            sys.exit(f"the UI container needs {k}={v!r}, has {uenv.get(k)!r}")
    penv = {e["name"]: e.get("value") for e in px.get("env") or []}
    if penv.get("UI_PROXY_UPSTREAM") != f"http://127.0.0.1:{UI_PORT}" or penv.get("TEMPORAL_AUTH_TOKEN_URL") != UI_TOKEN_URL:
        sys.exit(f"{UI_PROXY_CONTAINER} must forward to the UI on loopback and fetch from auth-service")
    if spec.get("serviceAccountName") != WEB_SA or spec.get("automountServiceAccountToken") is not False:
        sys.exit(f"Deployment/{WEB} must run as {WEB_SA} with no API token mounted")
    if (template["metadata"].get("labels") or {}).get(AUTH_CLIENT_LABEL[0]) != AUTH_CLIENT_LABEL[1]:
        sys.exit(f"Deployment/{WEB} pods need {AUTH_CLIENT_LABEL[0]}={AUTH_CLIENT_LABEL[1]} for auth-service's ingress rule")
    for c in containers:
        mounted = {m["name"] for m in c.get("volumeMounts") or []}
        if (UI_TOKEN_VOLUME in mounted) != (c is px):
            sys.exit(f"only {UI_PROXY_CONTAINER} may mount {UI_TOKEN_VOLUME}")
    vol = next((v for v in spec.get("volumes") or [] if v["name"] == UI_TOKEN_VOLUME), None)
    sources = ((vol or {}).get("projected") or {}).get("sources") or []
    if len(sources) != 1 or (sources[0].get("serviceAccountToken") or {}).get("audience") != "veridex-auth":
        sys.exit(f"{UI_TOKEN_VOLUME} must be one projected token with audience veridex-auth")


def assert_tls(docs, config):
    """Frontend TLS: see the docstring's last assertion."""
    for needle in (
        "certFile: /etc/temporal/tls/frontend/tls.crt",
        "keyFile: /etc/temporal/tls/frontend/tls.key",
        "serverName: temporal-frontend.veridex-messaging.svc",
        "- /etc/temporal/tls/frontend/ca.crt",
        "refreshInterval: 1h",
    ):
        if needle not in config:
            sys.exit(f"rendered server config lacks frontend TLS setting {needle!r}")
    for name, template in pod_specs(docs):
        spec = template["spec"]
        volumes = {v["name"]: v for v in spec.get("volumes") or []}
        # A mount with no volume is an invalid pod: the API server rejects it.
        for c in spec.get("containers", []) + spec.get("initContainers", []):
            for m in c.get("volumeMounts") or []:
                if m["name"] not in volumes:
                    sys.exit(f"{name}/{c['name']} mounts {m['name']!r}, which the pod does not declare")
        if name == "Job/" + SCHEMA_JOB and TLS_SECRET in yaml.safe_dump(template):
            sys.exit(f"{SCHEMA_JOB} references {TLS_SECRET}; it talks only to PostgreSQL and is immutable")
        for v in volumes.values():
            if (v.get("secret") or {}).get("secretName") == CA_SECRET:
                sys.exit(f"{name} mounts {CA_SECRET}, which holds the CA private key")
        containers = spec.get("containers", []) + spec.get("initContainers", [])
        if name == "Deployment/" + WEB:
            tls = [v for v in volumes.values() if (v.get("secret") or {}).get("secretName") == TLS_SECRET]
            items = (tls[0]["secret"].get("items") or []) if len(tls) == 1 else []
            if len(tls) != 1 or [i["key"] for i in items] != ["ca.crt"]:
                sys.exit(f"{name} must mount only ca.crt of {TLS_SECRET}, exactly once")
        elif name.startswith("Deployment/"):
            tls = [v for v in volumes.values() if (v.get("secret") or {}).get("secretName") == TLS_SECRET]
            if len(tls) != 1 or tls[0]["secret"].get("items"):
                sys.exit(f"{name} must mount the whole {TLS_SECRET} Secret exactly once")
            mounts = [m for c in containers for m in c.get("volumeMounts") or [] if m["name"] == tls[0]["name"]]
            if not mounts or any(m.get("subPath") or m["mountPath"] != "/etc/temporal/tls/frontend" for m in mounts):
                sys.exit(f"{name} must mount {TLS_SECRET} at /etc/temporal/tls/frontend without subPath")
        elif name.startswith("Job/" + NAMESPACE_JOB_PREFIX):
            ca = volumes.get(CA_VOLUME) or {}
            items = (ca.get("secret") or {}).get("items") or []
            if (ca.get("secret") or {}).get("secretName") != TLS_SECRET or [i["key"] for i in items] != ["ca.crt"]:
                sys.exit(f"{name} must mount only ca.crt of {TLS_SECRET}")
            for c in [c for c in spec.get("initContainers", []) if c["name"].startswith("create-")]:
                env = {e["name"]: e.get("value") for e in c.get("env") or []}
                if env.get(CLI_CA_ENV) != "/etc/temporal/tls/ca/ca.crt":
                    sys.exit(f"{name}/{c['name']} lacks {CLI_CA_ENV}")


def assert_internode(docs, config):
    """Internode mTLS: see the docstring's internode assertion."""
    for needle in (
        f"certFile: {INTERNODE_DIR}/tls.crt",
        f"keyFile: {INTERNODE_DIR}/tls.key",
        "requireClientAuth: true",
        f"- {INTERNODE_DIR}/ca.crt",
        "serverName: temporal-internode.veridex-messaging.svc",
    ):
        if needle not in config:
            sys.exit(f"rendered server config lacks internode TLS setting {needle!r}")
    for name, template in pod_specs(docs):
        spec = template["spec"]
        refs = [v for v in spec.get("volumes") or [] if (v.get("secret") or {}).get("secretName") == INTERNODE_SECRET]
        if name in ("Job/" + SCHEMA_JOB, "Deployment/" + WEB):
            if refs:
                sys.exit(f"{name} mounts {INTERNODE_SECRET}; only the server roles may")
            continue
        if not name.startswith("Deployment/"):
            continue
        if len(refs) != 1 or refs[0]["secret"].get("items"):
            sys.exit(f"{name} must mount the whole {INTERNODE_SECRET} Secret exactly once")
        mounts = [m for c in spec.get("containers", []) for m in c.get("volumeMounts") or [] if m["name"] == refs[0]["name"]]
        if not mounts or any(m.get("subPath") or m["mountPath"] != INTERNODE_DIR for m in mounts):
            sys.exit(f"{name} must mount {INTERNODE_SECRET} at {INTERNODE_DIR} without subPath")


DYNAMIC_CM = "temporal-dynamic-config"
DYNAMIC_ANNOTATION = "checksum/dynamic-config"


def dynamic_config_checksum(docs):
    """Stamp every pod that mounts the dynamic config with its checksum.

    The chart's own checksum/config covers server-configmap.yaml only, so a
    dynamic-config change would not restart anything -- and settings read at
    start-up (system.enableRingpopTLS) would silently never apply. Targeted by
    mount, not by name, so a future service is covered too.
    """
    cms = [d for d in docs if d["kind"] == "ConfigMap" and d["metadata"]["name"] == DYNAMIC_CM]
    if len(cms) != 1:
        sys.exit(f"expected exactly one ConfigMap {DYNAMIC_CM}, found {len(cms)}")
    digest = hashlib.sha256(yaml.safe_dump(cms[0].get("data") or {}, sort_keys=True).encode()).hexdigest()
    for d in docs:
        if d["kind"] != "Deployment":
            continue
        template = d["spec"]["template"]
        mounts_it = any((v.get("configMap") or {}).get("name") == DYNAMIC_CM for v in template["spec"].get("volumes") or [])
        if mounts_it:
            template["metadata"].setdefault("annotations", {})[DYNAMIC_ANNOTATION] = digest
    return digest


def assert_dynamic_config(docs, digest):
    """Ringpop TLS is on, and every pod mounting the dynamic config carries its checksum."""
    cm = next(d for d in docs if d["kind"] == "ConfigMap" and d["metadata"]["name"] == DYNAMIC_CM)
    dyn = yaml.safe_load((cm.get("data") or {}).get("dynamic_config.yaml") or "") or {}
    if dyn.get("system.enableRingpopTLS") != [{"value": True}]:
        sys.exit("dynamic config must set system.enableRingpopTLS to [{value: true}] (client-auth plan TA-1)")
    stamped = 0
    for d in docs:
        if d["kind"] != "Deployment":
            continue
        template = d["spec"]["template"]
        if any((v.get("configMap") or {}).get("name") == DYNAMIC_CM for v in template["spec"].get("volumes") or []):
            if (template["metadata"].get("annotations") or {}).get(DYNAMIC_ANNOTATION) != digest:
                sys.exit(f"Deployment/{d['metadata']['name']} mounts {DYNAMIC_CM} without its {DYNAMIC_ANNOTATION}")
            stamped += 1
    if stamped < 4:
        sys.exit(f"only {stamped} Deployments mount {DYNAMIC_CM}; expected the four server roles")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--check", action="store_true")
    args = ap.parse_args()
    raw = helm_template(fetch())
    docs = [d for d in yaml.safe_load_all(raw) if d]
    for d in docs:
        ns = d["metadata"].get("namespace")
        if ns not in (None, NAMESPACE):
            sys.exit(f"{d['kind']}/{d['metadata']['name']} rendered into {ns}")
        d["metadata"]["namespace"] = NAMESPACE
    schema_as_ordinary_resource(docs)
    namespace_job_tls(docs)
    web_token_proxy(docs)
    loopback_probes(docs)
    digest = dynamic_config_checksum(docs)
    assert_shape(docs)
    assert_loopback_probes(docs)
    assert_dynamic_config(docs, digest)
    text = HEADER + yaml.safe_dump_all(docs, sort_keys=False, explicit_start=True, width=4096)
    if re.search(r"(?m)^\s*(- )?[\w.-]+: [&*]id\d+", text):
        sys.exit("rendered YAML contains anchors or aliases; copy shared objects instead")
    if args.check:
        if not OUT.exists() or OUT.read_text(encoding="utf-8") != text:
            print(f"DRIFT {OUT.relative_to(REPO)}")
            sys.exit(1)
        return
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text(text, encoding="utf-8", newline="\n")
    print(f"wrote {OUT.relative_to(REPO)}")


if __name__ == "__main__":
    main()
