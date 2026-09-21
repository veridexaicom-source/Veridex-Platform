#!/usr/bin/env python3
"""Verify the Unit 15 SOPS declaration and, optionally, its live state.

Static mode is read-only and needs PyYAML. Live mode uses read-only kubectl
requests and writes sanitized Markdown evidence when --output is supplied.
It never reads Secret objects or private-key files.
"""
from __future__ import annotations

import argparse
import datetime as dt
import json
import subprocess
import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
APP_PATH = Path("gitops/infrastructure/sops-age-validation.yaml")
SOURCE = Path("kubernetes/cluster/sops-age-validation")
EXPECTED_NODES = {
    "veridex-agent-1", "veridex-agent-2", "veridex-server-1",
    "veridex-server-2", "veridex-server-3",
}


class Checks:
    def __init__(self) -> None:
        self.items: list[tuple[str, bool, str]] = []

    def add(self, name: str, ok: bool, detail: str = "") -> None:
        self.items.append((name, ok, detail))
        print(f"{'PASS' if ok else 'FAIL'}  {name}" + (f" -- {detail}" if detail else ""))

    @property
    def failed(self) -> bool:
        return any(not ok for _, ok, _ in self.items)


def one(path: Path) -> dict:
    docs = [d for d in yaml.safe_load_all((ROOT / path).read_text(encoding="utf-8")) if isinstance(d, dict)]
    if len(docs) != 1:
        raise ValueError(f"{path} must contain exactly one document")
    return docs[0]


def static(checks: Checks) -> None:
    config = one(Path(".sops.yaml"))
    rule = config["creation_rules"][0]
    expected = {x.strip() for x in rule["age"].split(",")}
    checks.add(".sops.yaml has exactly two age recipients", len(expected) == 2 and all(x.startswith("age1") for x in expected))

    encrypted = one(SOURCE / "canary-secret.enc.yaml")
    recorded = {x["recipient"] for x in encrypted["sops"]["age"]}
    values = encrypted.get("data", {}) | encrypted.get("stringData", {})
    checks.add("canary is encrypted to both configured recipients", recorded == expected, f"recipients={len(recorded)}")
    checks.add("canary contains only encrypted values", bool(values) and all(str(v).startswith("ENC[") for v in values.values()))

    app = one(APP_PATH)
    source = app["spec"]["source"]
    checks.add("validation Application explicitly opts into ksops", source.get("plugin") == {"name": "ksops"})
    checks.add("validation Application targets the canary directory", source.get("path") == SOURCE.as_posix())
    checks.add("validation Application tracks main", source.get("targetRevision") == "main")

    plugin_apps = []
    for path in (ROOT / "gitops").rglob("*.yaml"):
        for doc in yaml.safe_load_all(path.read_text(encoding="utf-8")):
            if isinstance(doc, dict) and doc.get("kind") == "Application" and (doc.get("spec", {}).get("source", {}).get("plugin") or {}).get("name") == "ksops":
                plugin_apps.append(path.relative_to(ROOT).as_posix())
    checks.add("ksops opt-in is allowlisted to one reviewed Application", plugin_apps == [APP_PATH.as_posix()], str(plugin_apps))

    generator = one(SOURCE / "ksops-generator.yaml")
    fn = yaml.safe_load(generator["metadata"]["annotations"]["config.kubernetes.io/function"])
    files = generator.get("files", [])
    checks.add("only the ksops executable is requested", fn == {"exec": {"path": "ksops"}})
    checks.add("generator inputs are existing encrypted YAML files", bool(files) and all(f.endswith(".enc.yaml") and (ROOT / SOURCE / f).is_file() for f in files), str(files))

    workload_docs = [d for d in yaml.safe_load_all((ROOT / SOURCE / "workload.yaml").read_text(encoding="utf-8")) if isinstance(d, dict)]
    deploy = next(d for d in workload_docs if d["kind"] == "Deployment")
    service = next(d for d in workload_docs if d["kind"] == "Service")
    labels = deploy["spec"]["template"]["metadata"]["labels"]
    checks.add("Service selector matches canary pod labels", all(labels.get(k) == v for k, v in service["spec"]["selector"].items()))
    container = deploy["spec"]["template"]["spec"]["containers"][0]
    checks.add("canary has readiness and liveness probes", "readinessProbe" in container and "livenessProbe" in container)


def kubectl(*args: str) -> dict:
    result = subprocess.run(["kubectl", *args, "-o", "json"], text=True, capture_output=True, check=False)
    if result.returncode:
        raise RuntimeError(result.stderr.strip())
    return json.loads(result.stdout)


def live(checks: Checks, revision: str) -> None:
    nodes = kubectl("get", "nodes")["items"]
    names = {x["metadata"]["name"] for x in nodes}
    ready = all(any(c["type"] == "Ready" and c["status"] == "True" for c in x["status"]["conditions"]) for x in nodes)
    checks.add("target cluster identity and node readiness", names == EXPECTED_NODES and ready, str(sorted(names)))

    apps = kubectl("-n", "argocd", "get", "applications.argoproj.io")["items"]
    app = next((x for x in apps if x["metadata"]["name"] == "sops-age-validation"), None)
    status = (app or {}).get("status", {})
    checks.add("sops-age-validation Application exists", app is not None)
    checks.add("sops-age-validation is Synced and Healthy", status.get("sync", {}).get("status") == "Synced" and status.get("health", {}).get("status") == "Healthy", json.dumps({"sync": status.get("sync"), "health": status.get("health")}))
    checks.add("Application reconciles the expected revision", status.get("sync", {}).get("revision") == revision, str(status.get("sync", {}).get("revision")))

    repo = kubectl("-n", "argocd", "get", "deployment", "argocd-repo-server")
    spec = repo["spec"]["template"]["spec"]
    containers = {x["name"] for x in spec.get("containers", [])}
    mounts = [(c["name"], m["name"]) for c in spec.get("containers", []) for m in c.get("volumeMounts", [])]
    checks.add("repo-server is available with ksops sidecar", repo["status"].get("availableReplicas") == repo["spec"].get("replicas") and {"argocd-repo-server", "ksops"} <= containers, str(sorted(containers)))
    checks.add("age key volume is mounted only by ksops", [x for x in mounts if x[1] == "ksops-age-key"] == [("ksops", "ksops-age-key")])

    dep = kubectl("-n", "veridex-policy-test", "get", "deployment", "sops-age-validation")
    checks.add("canary Deployment is available", dep["status"].get("availableReplicas") == dep["spec"].get("replicas") == 1)
    svc = kubectl("-n", "veridex-policy-test", "get", "service", "sops-age-validation")
    slices = kubectl("-n", "veridex-policy-test", "get", "endpointslices", "-l", "kubernetes.io/service-name=sops-age-validation")["items"]
    endpoints = [e for s in slices for e in s.get("endpoints", [])]
    checks.add("Service exists with ready EndpointSlice", svc["spec"].get("clusterIP") not in (None, "None") and bool(endpoints) and all(e.get("conditions", {}).get("ready") is True for e in endpoints), f"endpoints={len(endpoints)}")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--live", action="store_true")
    ap.add_argument("--expected-revision")
    ap.add_argument("--output", type=Path)
    args = ap.parse_args()
    if args.live and not args.expected_revision:
        ap.error("--live requires --expected-revision")
    checks = Checks()
    static(checks)
    if args.live:
        live(checks, args.expected_revision)
    if args.output:
        lines = ["# Unit 15 SOPS + age verification", "", f"Captured UTC: {dt.datetime.now(dt.timezone.utc).isoformat()}", f"Expected revision: `{args.expected_revision or 'static-only'}`", "", "| Check | Verdict | Detail |", "| --- | --- | --- |"]
        lines += [f"| {name} | {'PASS' if ok else 'FAIL'} | {detail.replace('|', '/')} |" for name, ok, detail in checks.items]
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"\n{len(checks.items) - sum(not x[1] for x in checks.items)}/{len(checks.items)} checks passed")
    return 1 if checks.failed else 0


if __name__ == "__main__":
    sys.exit(main())
