#!/usr/bin/env python3
"""Rendered-manifest validation and admission results for the Auth Service.

    python scripts/test-auth-service-admission.py                      # run, print a report
    python scripts/test-auth-service-admission.py --out build/report   # also write the files
    python scripts/test-auth-service-admission.py --keep               # leave k3s up

Unit 51 exit-gate item 1: "rendered-manifest validation and policy results".

What it does, with no write to the real cluster:

1. Renders kubernetes/applications/auth-service with `kubectl kustomize`. The
   SOPS secrets (*.enc.yaml, applied through the ksops generator) cannot be
   decrypted in CI, so they are left out and listed by file name only.
2. Checks the rendered objects statically: names, namespace, images pinned by digest.
3. Starts a throwaway k3s (the cluster's pinned version, by digest) and applies,
   exactly as committed, the namespace manifest, the cluster admission policies
   (host-exposure, pv-host-paths, rbac-guard), and the auth safeguards baseline.
4. Server-side dry-runs every rendered object, and a Pod built from every pod
   template (the Deployment and each CronJob), so Pod Security, the admission
   policies, the quota, and the limits all get a say.
5. Runs negative controls that MUST be denied. If one is admitted the policies
   were not in force and a green report would mean nothing, so the run fails.

Proof class: isolated. It exercises the real admission code of the pinned
Kubernetes version, not the production cluster. It does not show that secrets,
Cilium network policy, or runtime behavior are right.
"""

from __future__ import annotations

import argparse
import copy
import datetime
import json
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile
import time

import yaml

K3S_IMAGE = "rancher/k3s:v1.36.4-k3s1@sha256:edad48e12bf81c3a09ac1c05c0c0ffaaa22145980b989d6fae84543a76b83657"
CONTAINER = "veridex-auth-service-admission-test"
REPO = pathlib.Path(__file__).resolve().parents[1]
NS = "veridex-auth"
APP_DIR = REPO / "kubernetes/applications/auth-service"
NS_FILE = REPO / "kubernetes/cluster/namespaces/active/veridex-auth.yaml"
BASELINE = REPO / "kubernetes/cluster/auth-safeguards/00-baseline.yaml"
POLICIES = [
    REPO / "kubernetes/cluster/policies/host-exposure.yaml",
    REPO / "kubernetes/cluster/policies/pv-host-paths.yaml",
    REPO / "kubernetes/cluster/policies/rbac-guard.yaml",
]
CLUSTER_SCOPED = {"Namespace", "ClusterRole", "ClusterRoleBinding", "PersistentVolume", "CustomResourceDefinition"}


def sh(args, stdin=None, check=False):
    r = subprocess.run(args, input=stdin, capture_output=True, text=True)
    if check and r.returncode != 0:
        sys.exit(f"command failed: {' '.join(args)}\n{r.stdout}\n{r.stderr}")
    return r


def kubectl(*args, stdin=None):
    return sh(["docker", "exec", "-i", CONTAINER, "kubectl", *args], stdin=stdin)


def start():
    sh(["docker", "rm", "-f", CONTAINER])
    sh(["docker", "run", "-d", "--privileged", "--name", CONTAINER, K3S_IMAGE, "server",
        "--disable=traefik,servicelb,metrics-server,local-storage,coredns",
        "--disable-network-policy", "--disable-helm-controller"], check=True)
    for _ in range(120):
        if kubectl("get", "--raw", "/readyz").stdout.strip() == "ok":
            break
        time.sleep(2)
    else:
        sys.exit("k3s API server never became ready")
    for _ in range(60):
        if kubectl("get", "clusterrole", "edit").returncode == 0:
            return
        time.sleep(2)
    sys.exit("RBAC bootstrap roles never appeared")


def render() -> tuple[str, list[str]]:
    """Render the unit without its SOPS secrets. Returns (yaml, excluded secret file names)."""
    excluded = sorted(p.name for p in APP_DIR.glob("*.enc.yaml"))
    tmp = pathlib.Path(tempfile.mkdtemp(prefix="auth-render-"))
    try:
        for src in APP_DIR.iterdir():
            if src.is_file() and not src.name.endswith(".enc.yaml") and src.name not in ("ksops-generator.yaml", ".gitkeep"):
                shutil.copy(src, tmp / src.name)
        kust = yaml.safe_load((APP_DIR / "kustomization.yaml").read_text(encoding="utf-8"))
        kust.pop("generators", None)
        (tmp / "kustomization.yaml").write_text(yaml.safe_dump(kust, sort_keys=False), encoding="utf-8")
        r = sh(["kubectl", "kustomize", str(tmp)])
        if r.returncode != 0:
            sys.exit(f"kubectl kustomize failed:\n{r.stdout}\n{r.stderr}")
        return r.stdout, excluded
    finally:
        shutil.rmtree(tmp, ignore_errors=True)


def containers(pod_spec):
    return list(pod_spec.get("initContainers", [])) + list(pod_spec.get("containers", []))


def pod_templates(doc):
    """Yield (label, pod spec, pod metadata) for every pod template in a document."""
    kind, name = doc.get("kind"), doc["metadata"]["name"]
    spec = doc.get("spec", {})
    if kind in ("Deployment", "StatefulSet", "DaemonSet"):
        tpl = spec.get("template", {})
        yield f"{kind}/{name}", tpl.get("spec", {}), tpl.get("metadata", {})
    elif kind == "Job":
        tpl = spec.get("template", {})
        yield f"{kind}/{name}", tpl.get("spec", {}), tpl.get("metadata", {})
    elif kind == "CronJob":
        tpl = spec.get("jobTemplate", {}).get("spec", {}).get("template", {})
        yield f"{kind}/{name}", tpl.get("spec", {}), tpl.get("metadata", {})


def static_checks(docs):
    results = []
    for d in docs:
        ref = f"{d.get('kind')}/{d.get('metadata', {}).get('name')}"
        ok = bool(d.get("apiVersion") and d.get("kind") and d.get("metadata", {}).get("name"))
        results.append((ref, "has apiVersion, kind, and name", ok, ""))
        if d.get("kind") not in CLUSTER_SCOPED:
            ns = d.get("metadata", {}).get("namespace")
            results.append((ref, f"namespace is {NS}", ns == NS, f"found {ns!r}"))
        for label, spec, _ in pod_templates(d):
            for c in containers(spec):
                image = c.get("image", "")
                pinned = bool(re.search(r"@sha256:[0-9a-f]{64}$", image))
                results.append((f"{label}/{c['name']}", "image pinned by digest", pinned, image))
    return results


def verdict(r):
    warnings = [ln.strip() for ln in (r.stderr or "").splitlines() if ln.strip().startswith("Warning")]
    if r.returncode == 0:
        return "ALLOW", "", warnings
    msg = (r.stderr or r.stdout).strip().replace("\n", " ")
    return "DENY", msg, warnings


def dry_run(doc, name_suffix=""):
    body = copy.deepcopy(doc)
    if name_suffix:
        body["metadata"]["name"] += name_suffix
    r = kubectl("apply", "--server-side", "--dry-run=server", "--force-conflicts", "-f", "-",
                stdin=yaml.safe_dump(body, sort_keys=False))
    return verdict(r)


def pod_from(spec, meta, name):
    body_meta = {"name": name, "namespace": NS}
    if meta.get("labels"):
        body_meta["labels"] = meta["labels"]
    return {"apiVersion": "v1", "kind": "Pod", "metadata": body_meta, "spec": copy.deepcopy(spec)}


def negative_controls():
    """Objects that MUST be refused. Admitted means the policy is not in force."""
    ctr = {"name": "c", "image": "registry.k8s.io/pause@sha256:" + "0" * 64,
           "securityContext": {"allowPrivilegeEscalation": False, "capabilities": {"drop": ["ALL"]}}}
    base_pod = {"securityContext": {"runAsNonRoot": True, "runAsUser": 1000, "seccompProfile": {"type": "RuntimeDefault"}}}
    host_port = {"apiVersion": "v1", "kind": "Pod", "metadata": {"name": "neg-hostport", "namespace": NS},
                 "spec": {**base_pod, "containers": [{**ctr, "ports": [{"containerPort": 80, "hostPort": 80}]}]}}
    privileged = {"apiVersion": "v1", "kind": "Pod", "metadata": {"name": "neg-privileged", "namespace": NS},
                  "spec": {**base_pod, "containers": [{**ctr, "securityContext": {"privileged": True}}]}}
    node_port = {"apiVersion": "v1", "kind": "Service", "metadata": {"name": "neg-nodeport", "namespace": NS},
                 "spec": {"type": "NodePort", "ports": [{"port": 80}], "selector": {"app": "x"}}}
    wildcard = {"apiVersion": "rbac.authorization.k8s.io/v1", "kind": "Role",
                "metadata": {"name": "neg-wildcard", "namespace": NS},
                "rules": [{"apiGroups": ["*"], "resources": ["*"], "verbs": ["*"]}]}
    # Each control names the mechanism that must be the one refusing it. A refusal
    # by something else (the quota, say) would let the real policy go missing
    # unnoticed. A hostPort is also forbidden by Pod Security restricted, so
    # either mechanism counts for that one.
    return [
        ("hostPort pod (veridex-deny-hostport or Pod Security)", host_port, ["veridex-deny-hostport", "PodSecurity"]),
        ("privileged pod (Pod Security restricted)", privileged, ["PodSecurity"]),
        ("NodePort service (veridex-deny-nodeport)", node_port, ["veridex-deny-nodeport"]),
        ("wildcard Role (veridex-deny-wildcard-roles)", wildcard, ["veridex-deny-wildcard-roles"]),
    ]


def md_escape(text):
    return str(text).replace("|", "\\|").replace("\n", " ")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", help="directory for rendered.yaml, report.json, and report.md")
    ap.add_argument("--keep", action="store_true", help="leave k3s running")
    args = ap.parse_args()

    rendered, excluded = render()
    docs = [d for d in yaml.safe_load_all(rendered) if d]
    commit = sh(["git", "rev-parse", "HEAD"], check=False).stdout.strip() or "unknown"
    kubectl_version = sh(["kubectl", "version", "--client", "-o", "json"]).stdout
    try:
        client = json.loads(kubectl_version)["clientVersion"]["gitVersion"]
    except (ValueError, KeyError):
        client = "unknown"

    rows = []  # (section, subject, check, ok, detail)
    for subject, check, ok, detail in static_checks(docs):
        rows.append(("static", subject, check, ok, detail))

    start()
    try:
        setup_ok = True
        for path in [NS_FILE, *POLICIES, BASELINE]:
            r = kubectl("apply", "-f", "-", stdin=path.read_text(encoding="utf-8"))
            ok = r.returncode == 0
            setup_ok &= ok
            rows.append(("setup", path.relative_to(REPO).as_posix(), "applied to the isolated cluster", ok,
                         "" if ok else (r.stderr or r.stdout).strip().replace("\n", " ")))
        # Admission policies need a moment before they bind.
        time.sleep(8)
        for d in docs:
            if d.get("kind") == "ServiceAccount":
                kubectl("apply", "--server-side", "--force-conflicts", "-f", "-", stdin=yaml.safe_dump(d, sort_keys=False))

        warnings_seen = []
        for d in docs:
            ref = f"{d['kind']}/{d['metadata']['name']}"
            v, msg, warns = dry_run(d)
            rows.append(("admission", ref, "server-side dry-run admitted", v == "ALLOW", msg))
            warnings_seen += [(ref, w) for w in warns]
            for label, spec, meta in pod_templates(d):
                pod = pod_from(spec, meta, "probe-" + re.sub(r"[^a-z0-9-]", "-", label.lower())[:40])
                v, msg, warns = dry_run(pod)
                rows.append(("admission", label + " pod template", "pod admitted (Pod Security, policies, quota, limits)", v == "ALLOW", msg))
                warnings_seen += [(label + " pod template", w) for w in warns]

        for label, obj, expected in negative_controls():
            v, msg, _ = dry_run(obj)
            by_expected = v == "DENY" and any(e in msg for e in expected)
            if by_expected:
                detail = ""
            elif v == "DENY":
                detail = "denied, but not by " + " or ".join(expected) + ": " + msg[:160]
            else:
                detail = "ADMITTED: the policy is not in force"
            rows.append(("negative", label, "must be DENIED by the named mechanism", by_expected, detail))
    finally:
        if not args.keep:
            sh(["docker", "rm", "-f", CONTAINER])

    failed = [r for r in rows if not r[3]]
    now = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%MZ")
    lines = [
        "# Auth Service rendered manifests and admission results",
        "",
        f"- Generated: {now}",
        f"- Repository commit: `{commit}`",
        f"- Isolated cluster: `{K3S_IMAGE}`",
        f"- kubectl client: `{client}`",
        f"- Rendered objects: {len(docs)} ({', '.join(sorted({d['kind'] for d in docs}))})",
        f"- SOPS secrets not rendered (no key in CI), listed by file name only: {', '.join(excluded) if excluded else 'none'}",
        f"- Result: **{'PASS' if not failed else 'FAIL'}** ({len(rows) - len(failed)} of {len(rows)} checks)",
        "",
        "| Section | Subject | Check | Result | Detail |",
        "| --- | --- | --- | --- | --- |",
    ]
    for section, subject, check, ok, detail in rows:
        lines.append(f"| {section} | {md_escape(subject)} | {md_escape(check)} | {'pass' if ok else '**FAIL**'} | {md_escape(detail)} |")
    if warnings_seen:
        lines += ["", "## Admission warnings", ""]
        lines += [f"- `{subject}`: {md_escape(w)}" for subject, w in warnings_seen]
    lines += ["", "This is an isolated-cluster result. It does not cover the encrypted secrets, Cilium network policy, or runtime behavior.", ""]
    report = "\n".join(lines)
    print(report)

    if args.out:
        out = pathlib.Path(args.out)
        out.mkdir(parents=True, exist_ok=True)
        (out / "rendered.yaml").write_text(rendered, encoding="utf-8")
        (out / "report.md").write_text(report, encoding="utf-8")
        (out / "report.json").write_text(json.dumps({
            "generated": now, "commit": commit, "k3s": K3S_IMAGE, "kubectl": client,
            "excluded_secrets": excluded, "result": "PASS" if not failed else "FAIL",
            "checks": [{"section": s, "subject": sub, "check": c, "ok": ok, "detail": d} for s, sub, c, ok, d in rows],
        }, indent=2), encoding="utf-8")
    return 0 if not failed and setup_ok else 1


if __name__ == "__main__":
    raise SystemExit(main())
