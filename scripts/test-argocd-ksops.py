#!/usr/bin/env python3
"""Isolated Argo CD test of the ksops sidecar overlay.

Implements docs/security/sops-age.md section 7 step 3 (and the adversarial and
rollback claims that depend on it). It starts a THROWAWAY k3s cluster in Docker
(same k3s version as production, pinned by digest), installs the same pinned
Argo CD the Ansible role installs, applies the role's real templates, and
exercises the plugin through a real Application.

Safety: every kubectl call passes an explicit --kubeconfig for the throwaway
cluster and the script refuses to run unless that cluster's API server is on
127.0.0.1. It never reads or changes the default kubeconfig or any real cluster.
All age keys are throwaway and die with the workspace.

Requires: Docker, network access (image pulls, GitHub, Argo CD manifest).
Exit status: 0 if every check passes, 1 otherwise.
"""
from __future__ import annotations

import argparse
import base64
import hashlib
import importlib.util
import json
import secrets
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.request
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent


def _load(name: str, filename: str):
    spec = importlib.util.spec_from_file_location(name, ROOT / "scripts" / filename)
    module = importlib.util.module_from_spec(spec)  # type: ignore[arg-type]
    sys.modules[name] = module
    spec.loader.exec_module(module)  # type: ignore[union-attr]
    return module


sa = _load("test_sops_age", "test-sops-age.py")
lint = _load("lint_ksops_overlay", "lint-ksops-overlay.py")

# Same k3s version as production (v1.36.4+k3s1, read from the live node 2026-09-20).
K3S_IMAGE = "rancher/k3s@sha256:edad48e12bf81c3a09ac1c05c0c0ffaaa22145980b989d6fae84543a76b83657"
CONTAINER = "veridex-ksops-test-k3s"
NS = "argocd"

results: list[tuple[str, bool]] = []


def check(name: str, ok: bool, detail: str = "", evidence: str = "") -> bool:
    results.append((name, ok))
    print(f"{'PASS' if ok else 'FAIL'}  {name}" + (f"\n        {detail}" if detail and not ok else "")
          + (f"\n        evidence: {evidence[:400]}" if evidence else ""), flush=True)
    return ok


def sh(*cmd: str, input: str | None = None, timeout: int = 900) -> subprocess.CompletedProcess[str]:
    return subprocess.run(list(cmd), input=input, capture_output=True, text=True, timeout=timeout, check=False)


class Cluster:
    def __init__(self, kubeconfig: Path) -> None:
        self.kubeconfig = kubeconfig

    def k(self, *args: str, input: str | None = None, timeout: int = 900) -> subprocess.CompletedProcess[str]:
        return sh("kubectl", "--kubeconfig", str(self.kubeconfig), *args, input=input, timeout=timeout)

    def out(self, *args: str) -> str:
        return self.k(*args).stdout.strip()


def wait_until(fn, timeout: int, interval: int = 5) -> bool:
    end = time.time() + timeout
    while time.time() < end:
        try:
            if fn():
                return True
        except Exception:  # noqa: BLE001 - polling helper; the caller reports the timeout
            pass
        time.sleep(interval)
    return False


def start_k3s(work: Path) -> Cluster:
    sh("docker", "rm", "-f", CONTAINER)
    r = sh("docker", "run", "-d", "--name", CONTAINER, "--privileged", "-p", "127.0.0.1:0:6443", K3S_IMAGE, "server",
           "--disable", "traefik", "--disable", "metrics-server", "--disable", "servicelb", "--disable", "local-storage",
           "--tls-san", "127.0.0.1")
    if r.returncode != 0:
        sys.exit(f"could not start k3s: {r.stderr[-300:]}")
    port = sh("docker", "port", CONTAINER, "6443/tcp").stdout.splitlines()[0].rsplit(":", 1)[1]
    kubeconfig = work / "kubeconfig.yaml"
    if not wait_until(lambda: sh("docker", "exec", CONTAINER, "test", "-f", "/etc/rancher/k3s/k3s.yaml").returncode == 0, 180):
        sys.exit("k3s never wrote its kubeconfig")
    raw = sh("docker", "exec", CONTAINER, "cat", "/etc/rancher/k3s/k3s.yaml").stdout
    kubeconfig.write_text(raw.replace("https://127.0.0.1:6443", f"https://127.0.0.1:{port}"), encoding="utf-8", newline="\n")
    server = yaml.safe_load(raw)["clusters"][0]["cluster"]["server"]
    if not server.startswith("https://127.0.0.1:"):
        sys.exit(f"refusing to continue: throwaway cluster API server is {server}")
    c = Cluster(kubeconfig)
    if not wait_until(lambda: " Ready" in c.out("get", "nodes"), 240):
        sys.exit("throwaway k3s node never became Ready")
    return c


def repo_server_pod(c: Cluster) -> dict:
    """The current, non-terminating repo-server pod."""
    pods = json.loads(c.out("-n", NS, "get", "pods", "-l", "app.kubernetes.io/name=argocd-repo-server", "-o", "json"))["items"]
    live = [p for p in pods if not p["metadata"].get("deletionTimestamp")]
    return sorted(live, key=lambda p: p["metadata"]["creationTimestamp"])[-1]


def rollout(c: Cluster) -> bool:
    return c.k("-n", NS, "rollout", "status", "deploy/argocd-repo-server", "--timeout=600s", timeout=700).returncode == 0


def deploy_spec(c: Cluster) -> dict:
    return json.loads(c.out("-n", NS, "get", "deploy", "argocd-repo-server", "-o", "json"))["spec"]["template"]["spec"]


def app_json(c: Cluster, name: str) -> dict:
    return json.loads(c.out("-n", NS, "get", "application", name, "-o", "json"))


def app_error(c: Cluster, name: str) -> str:
    conds = app_json(c, name).get("status", {}).get("conditions", [])
    return " | ".join(x["message"] for x in conds if x["type"] == "ComparisonError")


def hard_refresh(c: Cluster, name: str) -> None:
    c.k("-n", NS, "annotate", "application", name, "argocd.argoproj.io/refresh=hard", "--overwrite")


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--cache-dir", type=Path, default=Path(tempfile.gettempdir()) / "veridex-sops-age-test-cache")
    ap.add_argument("--keep", action="store_true", help="leave the throwaway cluster running for inspection")
    args = ap.parse_args()
    if shutil.which("docker") is None or shutil.which("kubectl") is None:
        sys.exit("docker and kubectl are required")

    tools = sa.prepare_tools(args.cache_dir)
    work = Path(tempfile.mkdtemp(prefix="veridex-argocd-ksops-"))
    try:
        return run(work, tools)
    finally:
        if args.keep:
            print(f"\nkept: container {CONTAINER}, workspace {work}")
        else:
            sh("docker", "rm", "-f", CONTAINER)
            shutil.rmtree(work, ignore_errors=True)


def run(work: Path, tools: Path) -> int:
    defaults = yaml.safe_load((ROOT / "ansible/roles/argocd-bootstrap/defaults/main.yml").read_text(encoding="utf-8"))
    fm = defaults["argocd_ksops_field_manager"]

    # ---- 0. Throwaway keys and an encrypted Secret (same recipe as test-sops-age.py) -----------------------------
    keys, repo = work / "keys", work / "repo"
    keys.mkdir()
    repo.mkdir()
    prep = "mkdir -p /tmp/bin && cp /tools/* /tmp/bin/ && chmod +x /tmp/bin/*; export PATH=/tmp/bin:$PATH; "
    mounts = {tools: "/tools:ro", work: "/work"}
    sa.docker(sa.ARGOCD_IMAGE, prep + "for n in cluster recovery stranger; do age-keygen -o /work/keys/$n.key 2>/dev/null; done", mounts)
    pub = {p.stem: next(line.split(": ", 1)[1].strip() for line in p.read_text().splitlines() if line.startswith("# public key:"))
           for p in keys.glob("*.key")}
    (work / ".sops.yaml").write_text(
        "creation_rules:\n  - path_regex: '.*\\.enc\\.yaml$'\n    encrypted_regex: '^(data|stringData)$'\n"
        f"    age: '{pub['cluster']},{pub['recovery']}'\n", newline="\n")
    sentinel = "S3NT1NEL-" + secrets.token_hex(8)
    (repo / "secret.enc.yaml").write_text(
        f"apiVersion: v1\nkind: Secret\nmetadata:\n  name: sops-age-test\n  namespace: default\nstringData:\n  password: {sentinel}\n", newline="\n")
    (repo / "ksops-generator.yaml").write_text(
        "apiVersion: viaduct.ai/v1\nkind: ksops\nmetadata:\n  name: test\n  annotations:\n    config.kubernetes.io/function: |\n"
        "      exec:\n        path: ksops\nfiles:\n  - ./secret.enc.yaml\n", newline="\n")
    (repo / "kustomization.yaml").write_text("generators:\n  - ksops-generator.yaml\n", newline="\n")
    r = sa.docker(sa.ARGOCD_IMAGE, prep + "sops --config /work/.sops.yaml --encrypt --in-place /work/repo/secret.enc.yaml", mounts)
    if not check("test material: Secret encrypted to both recipients", r.returncode == 0 and sentinel not in (repo / "secret.enc.yaml").read_text(), r.stderr[-300:]):
        return 1

    def key_secret(name: str) -> str:
        return lint.render_texts((keys / f"{name}.key").read_text())[1]

    _, _, overlay = lint.render_texts("unused")
    rollback = lint.render_rollback()

    # ---- 1. Throwaway cluster and the pinned Argo CD install ----------------------------------------------------------
    c = start_k3s(work)
    check("throwaway k3s is Ready and is not the real cluster", " Ready" in c.out("get", "nodes") and c.out("get", "ns", "veridex-policy-test") == "")
    manifest = work / "install.yaml"
    url = f"https://raw.githubusercontent.com/argoproj/argo-cd/v{defaults['argocd_version']}/manifests/install.yaml"
    data = urllib.request.urlopen(url, timeout=120).read()  # noqa: S310 - fixed https URL
    if not check("Argo CD install.yaml matches the role's pinned SHA-256", hashlib.sha256(data).hexdigest() == defaults["argocd_install_manifest_sha256"]):
        return 1
    manifest.write_bytes(data)
    c.k("create", "namespace", NS)
    r = c.k("apply", "-n", NS, "-f", str(manifest), "--server-side", "--force-conflicts")
    check("install.yaml applies server-side with --force-conflicts (as the role does)", r.returncode == 0, r.stderr[-300:])
    for d in ("dex-server", "notifications-controller", "applicationset-controller", "server"):
        c.k("-n", NS, "scale", f"deploy/argocd-{d}", "--replicas=0")  # not needed here; saves image pulls
    ok = rollout(c) and c.k("-n", NS, "rollout", "status", "statefulset/argocd-application-controller", "--timeout=600s", timeout=700).returncode == 0
    if not check("repo-server and application-controller are ready", ok):
        return 1
    image_id = repo_server_pod(c)["status"]["containerStatuses"][0]["imageID"]
    check("repo-server runs the same image digest as production", sa.ARGOCD_IMAGE.split("@")[1] in image_id, image_id)

    # ---- 2. Apply the real overlay ------------------------------------------------------------------------------------
    r = c.k("apply", "-f", "-", "--server-side", "--force-conflicts", input=key_secret("cluster"))
    check("age key Secret applies", r.returncode == 0, r.stderr[-300:])
    r = c.k("apply", "-f", "-", "--server-side", f"--field-manager={fm}", input=overlay)
    check("overlay applies server-side under its own field manager, no conflict", r.returncode == 0, r.stderr[-400:])
    if not check("repo-server rolls out with the sidecar", rollout(c)):
        return 1
    pod = repo_server_pod(c)
    pname = pod["metadata"]["name"]
    statuses = {s["name"]: s for s in pod["status"]["containerStatuses"]}
    check("pod has repo-server and ksops containers, both ready", set(statuses) == {"argocd-repo-server", "ksops"} and all(s["ready"] for s in statuses.values()), str(list(statuses)))
    inits = {s["name"]: s for s in pod["status"].get("initContainerStatuses", [])}
    check("install-ksops init container completed with exit 0 (as uid 999, read-only rootfs)",
          inits.get("install-ksops", {}).get("state", {}).get("terminated", {}).get("exitCode") == 0, str(inits.get("install-ksops")))

    # ---- 3. Key isolation ---------------------------------------------------------------------------------------------
    r = c.k("-n", NS, "exec", pname, "-c", "argocd-repo-server", "--", "sh", "-c", "ls /age 2>&1; env | grep -c SOPS_AGE || true")
    check("ADVERSARIAL: the main repo-server container cannot see the key or its env var", "No such file" in r.stdout and r.stdout.strip().endswith("0"), r.stdout + r.stderr)
    r = c.k("-n", NS, "exec", pname, "-c", "ksops", "--", "sh", "-c", "id -u; ls -l /age/keys.txt")
    check("sidecar runs as uid 999 and the mounted key file is present", r.stdout.startswith("999") and "keys.txt" in r.stdout, r.stdout + r.stderr)

    # ---- 4. A real Application through the plugin -------------------------------------------------------------------
    c.k("create", "namespace", "gitsrv")
    c.k("-n", "gitsrv", "create", "configmap", "gitfiles", f"--from-file={repo}")
    git_script = r"""set -eu
apk add --no-cache git git-daemon busybox-extras >/dev/null
GHB=$(find / -name git-http-backend -type f 2>/dev/null | head -1)
mkdir -p /www/cgi-bin /repos /tmp/work/app
printf '#!/bin/sh\nexport GIT_PROJECT_ROOT=/repos GIT_HTTP_EXPORT_ALL=1\nexec %s\n' "$GHB" > /www/cgi-bin/git
chmod +x /www/cgi-bin/git
cp /src/* /tmp/work/app/
cd /tmp/work && git init -q -b main . && git add -A && git -c user.email=t@t -c user.name=t commit -qm init
git clone -q --bare /tmp/work /repos/test.git
exec httpd -f -p 8080 -h /www
"""
    git_srv = {
        "apiVersion": "v1", "kind": "List", "items": [
            {"apiVersion": "v1", "kind": "Pod", "metadata": {"name": "gitserver", "namespace": "gitsrv", "labels": {"app": "gitserver"}},
             "spec": {"containers": [{"name": "git", "image": "alpine:3.20", "command": ["sh", "-c", git_script],
                                      "volumeMounts": [{"name": "src", "mountPath": "/src"}],
                                      "readinessProbe": {"exec": {"command": ["sh", "-c", "wget -q -O- 'http://localhost:8080/cgi-bin/git/test.git/info/refs?service=git-upload-pack' >/dev/null"]}, "periodSeconds": 3}}],
                      "volumes": [{"name": "src", "configMap": {"name": "gitfiles"}}]}},
            {"apiVersion": "v1", "kind": "Service", "metadata": {"name": "gitserver", "namespace": "gitsrv"},
             "spec": {"selector": {"app": "gitserver"}, "ports": [{"port": 8080}]}}]}
    c.k("apply", "-f", "-", input=yaml.safe_dump(git_srv))
    ok = wait_until(lambda: c.k("-n", "gitsrv", "wait", "--for=condition=Ready", "pod/gitserver", "--timeout=5s").returncode == 0, 300)
    if not check("in-cluster git server is serving the test repository", ok, c.out("-n", "gitsrv", "logs", "gitserver")[-500:]):
        return 1

    def application(name: str, plugin: bool, auto: bool) -> str:
        src = {"repoURL": "http://gitserver.gitsrv.svc.cluster.local:8080/cgi-bin/git/test.git", "targetRevision": "main", "path": "app"}
        if plugin:
            src["plugin"] = {"name": "ksops"}
        spec = {"project": "default", "source": src, "destination": {"server": "https://kubernetes.default.svc", "namespace": "default"}}
        if auto:
            # selfHeal: without it Argo CD does not re-create a resource deleted out of band, which
            # is how the wrong-key and rollback steps below set up their "must be recreated" checks.
            spec["syncPolicy"] = {"automated": {"selfHeal": True}}
        return yaml.safe_dump({"apiVersion": "argoproj.io/v1alpha1", "kind": "Application",
                               "metadata": {"name": name, "namespace": NS,
                                            "finalizers": ["resources-finalizer.argocd.argoproj.io"]},
                               "spec": spec})

    # argocd-server normally creates the default project on first start; it is scaled to 0 here.
    c.k("apply", "-f", "-", input=yaml.safe_dump({
        "apiVersion": "argoproj.io/v1alpha1", "kind": "AppProject", "metadata": {"name": "default", "namespace": NS},
        "spec": {"sourceRepos": ["*"], "destinations": [{"namespace": "*", "server": "*"}],
                 "clusterResourceWhitelist": [{"group": "*", "kind": "*"}]}}))
    c.k("apply", "-f", "-", input=application("ksops-test", plugin=True, auto=True))

    def synced() -> bool:
        a = app_json(c, "ksops-test").get("status", {})
        return a.get("sync", {}).get("status") == "Synced" and a.get("health", {}).get("status") == "Healthy"

    ok = wait_until(synced, 300)
    check("Application using plugin ksops reaches Synced and Healthy", ok, app_error(c, "ksops-test") or json.dumps(app_json(c, "ksops-test").get("status", {}))[:400])

    def secret_value() -> str:
        raw = c.out("-n", "default", "get", "secret", "sops-age-test", "-o", "jsonpath={.data.password}")
        return base64.b64decode(raw).decode() if raw else ""

    check("the decrypted Secret was created in the cluster with the right value", secret_value() == sentinel)

    # ---- 5. Adversarial: exec plugins are not enabled for everyone else ----------------------------------------------
    c.k("apply", "-f", "-", input=application("ksops-noplugin", plugin=False, auto=False))
    ok = wait_until(lambda: bool(app_error(c, "ksops-noplugin")), 120)
    msg = app_error(c, "ksops-noplugin")
    check("ADVERSARIAL: an Application that does not opt in cannot run the exec plugin",
          ok and app_json(c, "ksops-noplugin")["status"]["sync"]["status"] != "Synced"
          and "unable to find" not in msg.lower(), msg or "no error surfaced", evidence=msg)
    c.k("-n", NS, "delete", "application", "ksops-noplugin")

    # ---- 6. Adversarial: wrong key -> no plaintext, then recovery ----------------------------------------------------
    c.k("apply", "-f", "-", "--server-side", "--force-conflicts", input=key_secret("stranger"))
    c.k("-n", NS, "rollout", "restart", "deploy/argocd-repo-server")
    rollout(c)
    # FINDING (recorded, not pass/fail): Argo CD serves manifests it has already rendered from its cache until
    # a hard refresh, so swapping or revoking the key does not take effect immediately. Observe it rather than
    # race it: delete the Secret with no refresh and see whether selfHeal re-creates it from the cache.
    c.k("-n", "default", "delete", "secret", "sops-age-test")
    from_cache = wait_until(lambda: secret_value() == sentinel, 60)
    print("FINDING  after swapping in an unrelated key and restarting repo-server, a deleted Secret was "
          + ("RE-CREATED from Argo CD's manifest cache (no re-render happened)" if from_cache else "not re-created"), flush=True)
    # Turn automated sync off for the observation below. With it on, selfHeal re-syncs from the manifest
    # cache and masks the comparison result (observed: autoHealAttemptsCount rising while the plugin errored),
    # so the check would measure that race rather than decryption. It is turned back on for the recovery step.
    c.k("-n", NS, "patch", "application", "ksops-test", "--type=merge", "-p", '{"spec":{"syncPolicy":null}}')
    def refresh_then_error() -> bool:
        # Re-issue the refresh each poll: a single annotation can be consumed by a reconcile that still
        # serves the cached manifests, so one hard refresh is not reliably the one that re-renders.
        hard_refresh(c, "ksops-test")
        time.sleep(10)
        return bool(app_error(c, "ksops-test"))

    ok = wait_until(refresh_then_error, 240, interval=5)
    msg = app_error(c, "ksops-test")
    good = check("ADVERSARIAL: after a hard refresh, an unrelated key makes the Application fail to render, because of decryption",
                 ok and any(w in msg.lower() for w in ("decrypt", "sops", "identit", "no key")), msg or "no error surfaced", evidence=msg)
    if not good:
        a = app_json(c, "ksops-test")
        print("DIAG application:", json.dumps({"annotations": a["metadata"].get("annotations"), "status": a.get("status")}, default=str)[:2500], flush=True)
        print("DIAG sidecar logs:", c.out("-n", NS, "logs", repo_server_pod(c)["metadata"]["name"], "-c", "ksops", "--tail=25")[-2500:], flush=True)
        print("DIAG key file in sidecar (sha256 of first line only):", c.k("-n", NS, "exec", repo_server_pod(c)["metadata"]["name"], "-c", "ksops", "--", "sh", "-c",
              "sed -n 3p /age/keys.txt | sha256sum | cut -c1-12").stdout.strip(), flush=True)
    # Whether the Secret comes back is a property of Argo CD's cache, not of decryption, and it is timing
    # dependent (see the FINDING above), so it is measured and reported rather than asserted. What IS asserted
    # is the security-critical part: the wrong key never yields plaintext, anywhere.
    c.k("-n", "default", "delete", "secret", "sops-age-test")
    time.sleep(20)
    recreated = c.k("-n", "default", "get", "secret", "sops-age-test").returncode == 0
    print(f"FINDING  with the unrelated key still mounted, a deleted Secret was "
          f"{'re-created from cache within 20s' if recreated else 'not re-created within 20s'}", flush=True)
    check("ADVERSARIAL: with the unrelated key the plaintext never reaches the logs or the Application status",
          sentinel not in c.out("-n", NS, "logs", repo_server_pod(c)["metadata"]["name"], "--all-containers")
          and sentinel not in json.dumps(app_json(c, "ksops-test").get("status", {}), default=str))
    c.k("apply", "-f", "-", "--server-side", "--force-conflicts", input=key_secret("cluster"))
    c.k("-n", NS, "rollout", "restart", "deploy/argocd-repo-server")
    rollout(c)
    c.k("-n", NS, "patch", "application", "ksops-test", "--type=merge", "-p", '{"spec":{"syncPolicy":{"automated":{"selfHeal":true}}}}')
    hard_refresh(c, "ksops-test")
    check("restoring the correct key recovers: Secret recreated with the right value", wait_until(lambda: secret_value() == sentinel, 240))

    # ---- 7. The three assumptions the spec still carried --------------------------------------------------------------
    gen_before = c.out("-n", NS, "get", "deploy", "argocd-repo-server", "-o", "jsonpath={.metadata.generation}")
    c.k("apply", "-f", "-", "--server-side", f"--field-manager={fm}", input=overlay)
    check("re-applying the overlay is a no-op (idempotent, generation unchanged)",
          c.out("-n", NS, "get", "deploy", "argocd-repo-server", "-o", "jsonpath={.metadata.generation}") == gen_before)

    r = c.k("apply", "-n", NS, "-f", str(manifest), "--server-side", "--force-conflicts")
    spec = deploy_spec(c)
    check("re-applying install.yaml with --force-conflicts (as the role does) keeps the overlay",
          r.returncode == 0 and {"argocd-repo-server", "ksops"} <= {x["name"] for x in spec["containers"]}
          and "install-ksops" in {x["name"] for x in spec["initContainers"]}
          and {"ksops-age-key", "ksops-tools"} <= {v["name"] for v in spec["volumes"]}, r.stderr[-300:] + str([x["name"] for x in spec["containers"]]))
    check("repo-server is still healthy after the install re-apply", rollout(c))

    # ---- 8. Rollback, then a full round trip -------------------------------------------------------------------------
    # Prune plugin-managed resources while decryption still works. Removing the
    # plugin first would leave the last successfully rendered resources live.
    c.k("-n", NS, "delete", "application", "ksops-test", "--cascade=foreground")
    check("rollback prunes the plugin Application and its decrypted Secret first",
          wait_until(lambda: c.k("-n", "default", "get", "secret", "sops-age-test").returncode != 0, 120))
    r = c.k("apply", "-f", "-", "--server-side", f"--field-manager={fm}", input=rollback)
    c.k("-n", NS, "delete", "configmap", "argocd-cmp-ksops")
    c.k("-n", NS, "delete", "secret", "argocd-ksops-age-key")
    rollout(c)
    spec = deploy_spec(c)
    gone = ([x["name"] for x in spec["containers"]] == ["argocd-repo-server"] and [x["name"] for x in spec.get("initContainers", [])] == ["copyutil"]
            and not any("ksops" in v["name"] for v in spec["volumes"]))
    check("rollback removes the sidecar, init container and volumes and leaves stock Argo CD", r.returncode == 0 and gone, r.stderr[-300:] + json.dumps([x["name"] for x in spec["containers"]]))
    check("repo-server is healthy after rollback", rollout(c) and len(repo_server_pod(c)["status"]["containerStatuses"]) == 1)

    c.k("apply", "-f", "-", "--server-side", "--force-conflicts", input=key_secret("cluster"))
    r = c.k("apply", "-f", "-", "--server-side", f"--field-manager={fm}", input=overlay)
    ok = r.returncode == 0 and rollout(c)
    c.k("apply", "-f", "-", input=application("ksops-test", plugin=True, auto=True))
    hard_refresh(c, "ksops-test")
    check("round trip: re-applying the overlay after rollback works end to end", ok and wait_until(lambda: secret_value() == sentinel, 240))

    bad = [n for n, ok in results if not ok]
    print(f"\n{len(results) - len(bad)}/{len(results)} checks passed")
    if bad:
        print("--- sidecar logs (tail) ---")
        print(c.out("-n", NS, "logs", repo_server_pod(c)["metadata"]["name"], "-c", "ksops", "--tail=40")[-3000:])
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
