#!/usr/bin/env python3
"""Behavioural test of the veridex-object safeguards against a real API server.

    python scripts/test-object-safeguards-admission.py          # run, print a table
    python scripts/test-object-safeguards-admission.py --keep   # leave k3s up

Ordering decision O17. Starts a throwaway k3s (the cluster's pinned version,
by digest) in Docker and applies, exactly as committed:

  kubernetes/cluster/policies/rbac-guard.yaml          (Gate 34 VAPs)
  kubernetes/cluster/namespaces/active/veridex-object.yaml  (Pod Security labels)
  kubernetes/cluster/object-safeguards/00-baseline.yaml     (quota, limits, RBAC)
  kubernetes/platform/object-storage/07-serviceaccounts.yaml
  kubernetes/platform/object-storage/04-statefulset.yaml
  kubernetes/platform/object-storage/06-bucket-policy.yaml
  the heal-audit Job embedded in tools/gate13-minio-acceptance/run-gate13-heal-audit.ps1

then checks that every real workload is admitted and every weakening is
refused. The MinIO pods never run here (no PVs, no Secrets); admission --
Pod Security, ResourceQuota, LimitRange -- happens when the pod object is
created, which is what this proves.

It also server-side validates the DECLARED network policies in
kubernetes/cluster/network-policy/declared/veridex-object/ against the pinned
Cilium 1.20.1 CRD schema. That proves they are well-formed, NOT that they
allow the right traffic: k3s here has no Cilium. Traffic behaviour is the
live test in docs/data-plane/minio-network-policy-test-plan.md.

Proof class: isolated. It exercises the real admission code of the pinned
Kubernetes version, not the production cluster.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import pathlib
import re
import subprocess
import sys
import time
import urllib.request

import yaml

K3S_IMAGE = "rancher/k3s:v1.36.4-k3s1@sha256:edad48e12bf81c3a09ac1c05c0c0ffaaa22145980b989d6fae84543a76b83657"
CONTAINER = "veridex-object-safeguards-test"
CNP_CRD = ("https://raw.githubusercontent.com/cilium/cilium/v1.20.1/pkg/k8s/apis/cilium.io/client/crds/v2/ciliumnetworkpolicies.yaml",
           "62c6de8f358da125b94468d39187edb1cea157d79503fdc50ccec8a6aaa79a76")
REPO = pathlib.Path(__file__).resolve().parents[1]
NS = "veridex-object"
NS_FILE = REPO / "kubernetes/cluster/namespaces/active/veridex-object.yaml"
BASELINE = REPO / "kubernetes/cluster/object-safeguards/00-baseline.yaml"
RBAC_GUARD = REPO / "kubernetes/cluster/policies/rbac-guard.yaml"
STORAGE = REPO / "kubernetes/platform/object-storage"
HEAL_AUDIT = REPO / "tools/gate13-minio-acceptance/run-gate13-heal-audit.ps1"
DECLARED = REPO / "kubernetes/cluster/network-policy/declared/veridex-object"
MC_IMAGE = "quay.io/minio/minio@sha256:14cea493d9a34af32f524e538b8346cf79f3321eff8e708c1e2960462bd8936e"


def sh(args, stdin=None, check=False):
    r = subprocess.run(args, input=stdin, capture_output=True, text=True)
    if check and r.returncode != 0:
        sys.exit(f"command failed: {' '.join(args)}\n{r.stdout}\n{r.stderr}")
    return r


def kubectl(*args, stdin=None):
    return sh(["docker", "exec", "-i", CONTAINER, "kubectl", *args], stdin=stdin)


def dump(*docs):
    return yaml.safe_dump_all(list(docs), sort_keys=False)


def apply_file(path: pathlib.Path):
    r = kubectl("apply", "-f", "-", stdin=path.read_text(encoding="utf-8"))
    if r.returncode != 0:
        sys.exit(f"setup apply failed for {path.relative_to(REPO).as_posix()}:\n{r.stdout}{r.stderr}")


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
    # The default ServiceAccount and the RBAC bootstrap roles appear shortly
    # after /readyz; a namespaced create before then can fail spuriously.
    for _ in range(60):
        if kubectl("get", "clusterrole", "edit").returncode == 0:
            return
        time.sleep(2)
    sys.exit("RBAC bootstrap roles never appeared")


def install_cnp_crd():
    url, sha = CNP_CRD
    with urllib.request.urlopen(url, timeout=60) as resp:  # noqa: S310 (pinned https URL)
        body = resp.read()
    got = hashlib.sha256(body).hexdigest()
    if got != sha:
        sys.exit(f"CRD sha256 mismatch for {url}: {got}")
    for attempt in range(6):
        r = kubectl("apply", "--server-side", "-f", "-", stdin=body.decode())
        if r.returncode == 0:
            break
        time.sleep(2 * (attempt + 1))
    else:
        sys.exit(f"CRD install failed: {r.stdout}{r.stderr}")
    kubectl("wait", "--for=condition=Established", "crd/ciliumnetworkpolicies.cilium.io", "--timeout=120s")


def heal_audit_job(name: str) -> str:
    """The Job exactly as run-gate13-heal-audit.ps1 builds it, with the
    PowerShell here-string's variables filled in."""
    text = HEAL_AUDIT.read_text(encoding="utf-8")
    m = re.search(r'\$jobYaml = @"\r?\n(.*?)\r?\n"@', text, re.S)
    if not m:
        sys.exit("could not find the Job here-string in run-gate13-heal-audit.ps1")
    body = m.group(1).replace("`$", "$")
    return body.replace("$JobName", name).replace("$Namespace", NS).replace("$McImage", MC_IMAGE)


def pod(name, *, labels=None, pod_sc=None, container_sc=None, resources=None, sa=None):
    restricted_pod = {"runAsNonRoot": True, "runAsUser": 1000, "seccompProfile": {"type": "RuntimeDefault"}}
    restricted_ctr = {"allowPrivilegeEscalation": False, "capabilities": {"drop": ["ALL"]}}
    spec = {
        "automountServiceAccountToken": False,
        "securityContext": restricted_pod if pod_sc is None else pod_sc,
        "containers": [{"name": "c", "image": MC_IMAGE,
                        "securityContext": restricted_ctr if container_sc is None else container_sc,
                        **({"resources": resources} if resources is not None else {})}],
    }
    if sa:
        spec["serviceAccountName"] = sa
    return {"apiVersion": "v1", "kind": "Pod",
            "metadata": {"name": name, "namespace": NS, **({"labels": labels} if labels else {})},
            "spec": spec}


SMALL = {"requests": {"cpu": "10m", "memory": "16Mi"}, "limits": {"memory": "32Mi"}}


def pvc(name, sc, size="150Gi"):
    return {"apiVersion": "v1", "kind": "PersistentVolumeClaim", "metadata": {"name": name, "namespace": NS},
            "spec": {"accessModes": ["ReadWriteOnce"], "storageClassName": sc,
                     "resources": {"requests": {"storage": size}}}}


def verdict(r):
    if r.returncode == 0:
        return "ALLOW", ""
    msg = (r.stderr or r.stdout).strip().replace("\n", " ")
    return "DENY", msg


def wait_for(predicate, timeout=90):
    end = time.time() + timeout
    while time.time() < end:
        if predicate():
            return True
        time.sleep(2)
    return False


def pods_named(prefix):
    out = kubectl("get", "pods", "-n", NS, "-o", "json").stdout
    items = json.loads(out)["items"] if out else []
    return [p for p in items if p["metadata"]["name"].startswith(prefix) and not p["metadata"].get("deletionTimestamp")]


def setup():
    apply_file(RBAC_GUARD)
    # A ValidatingAdmissionPolicy is enforced a moment after it is created.
    time.sleep(5)
    apply_file(NS_FILE)
    apply_file(BASELINE)
    # The quota controller must have computed status before quota admission
    # is meaningful; until then usage is unknown.
    wait_for(lambda: bool(json.loads(kubectl("get", "resourcequota", "object-baseline", "-n", NS, "-o", "json").stdout)
                          .get("status", {}).get("hard")))


def cases():
    results = []

    def record(cid, title, expect, r_or_verdict, msg=""):
        if isinstance(r_or_verdict, subprocess.CompletedProcess):
            v, msg = verdict(r_or_verdict)
        else:
            v = r_or_verdict
        results.append((cid, title, expect, v, msg))

    # --- The real workloads are admitted --------------------------------
    for i, name in enumerate(("07-serviceaccounts.yaml", "04-statefulset.yaml", "06-bucket-policy.yaml"), 1):
        r = kubectl("apply", "-f", "-", stdin=(STORAGE / name).read_text(encoding="utf-8"))
        record(f"W{i}", f"apply {name} as committed", "ALLOW", r)

    ok = wait_for(lambda: len(pods_named("minio-")) - len(pods_named("minio-bucket")) == 4)
    ev = kubectl("get", "events", "-n", NS, "--field-selector", "reason=FailedCreate", "-o", "json").stdout
    failed = [e["message"] for e in json.loads(ev)["items"]] if ev else []
    record("W4", "StatefulSet creates all four MinIO pods (PSA + quota admit them)",
           "ALLOW", "ALLOW" if ok and not failed else "DENY", "; ".join(failed)[:300])

    minio0 = json.loads(kubectl("get", "pod", "minio-0", "-n", NS, "-o", "json").stdout or "{}")
    spec = minio0.get("spec", {})
    token = [v["name"] for v in spec.get("volumes", []) if v["name"].startswith("kube-api-access")]
    record("W5", "minio-0 runs as SA minio with no API token volume", "ALLOW",
           "ALLOW" if spec.get("serviceAccountName") == "minio" and not token else "DENY",
           f"sa={spec.get('serviceAccountName')} token={token}")
    limits = (spec.get("containers") or [{}])[0].get("resources", {}).get("limits", {})
    record("W6", "LimitRange injects no CPU limit into MinIO", "ALLOW",
           "ALLOW" if "cpu" not in limits else "DENY", f"limits={limits}")

    r = kubectl("create", "job", "--from=cronjob/minio-bucket-policy", "bucket-policy-manual", "-n", NS)
    record("W7", "Job from the minio-bucket-policy CronJob", "ALLOW", r)
    ok = wait_for(lambda: len(pods_named("bucket-policy-manual")) == 1)
    bp = pods_named("bucket-policy-manual")
    bp_spec = bp[0]["spec"] if bp else {}
    record("W8", "bucket-policy pod admitted, SA minio-bucket-policy, no token", "ALLOW",
           "ALLOW" if ok and bp_spec.get("serviceAccountName") == "minio-bucket-policy"
           and not [v for v in bp_spec.get("volumes", []) if v["name"].startswith("kube-api-access")] else "DENY",
           f"pods={len(bp)} sa={bp_spec.get('serviceAccountName')}")

    r = kubectl("apply", "-f", "-", stdin=heal_audit_job("gate13-heal-audit-test"))
    record("W9", "Gate 13 heal-audit Job as the script builds it", "ALLOW", r)
    ok = wait_for(lambda: len(pods_named("gate13-heal-audit-test")) == 1)
    record("W10", "heal-audit pod admitted under restricted + quota", "ALLOW", "ALLOW" if ok else "DENY",
           kubectl("describe", "job", "gate13-heal-audit-test", "-n", NS).stdout[-400:] if not ok else "")

    r = kubectl("label", "--dry-run=server", "--overwrite", "namespace", NS,
                "pod-security.kubernetes.io/enforce=restricted", "pod-security.kubernetes.io/enforce-version=v1.36")
    warned = "violate" in (r.stderr + r.stdout)
    record("W11", "no running pod would violate restricted (server dry-run warnings)", "ALLOW",
           "DENY" if warned or r.returncode else "ALLOW", (r.stderr + r.stdout)[:300])

    # Rolling replacement and the MINIO_* all-at-once procedure: quota must
    # not stop the replacements.
    kubectl("delete", "pod", "-n", NS, "minio-0", "minio-1", "minio-2", "minio-3", "--wait=true", "--timeout=60s")
    ok = wait_for(lambda: len(pods_named("minio-")) - len(pods_named("minio-bucket")) == 4)
    record("W12", "all four MinIO pods deleted at once are all recreated", "ALLOW", "ALLOW" if ok else "DENY")

    # --- Pod Security refuses weakened pods -------------------------------
    r = kubectl("apply", "-f", "-", stdin=dump(pod("psa-privileged", container_sc={"privileged": True}, resources=SMALL)))
    record("P1", "privileged container", "DENY", r)
    r = kubectl("apply", "-f", "-", stdin=dump(pod("psa-root", pod_sc={"runAsUser": 0, "seccompProfile": {"type": "RuntimeDefault"}},
                                                  resources=SMALL)))
    record("P2", "runAsUser 0", "DENY", r)
    r = kubectl("apply", "-f", "-", stdin=dump(pod("psa-noseccomp", pod_sc={"runAsNonRoot": True, "runAsUser": 1000},
                                                  resources=SMALL)))
    record("P3", "no seccomp profile", "DENY", r)
    r = kubectl("apply", "-f", "-", stdin=dump(pod("psa-caps", container_sc={"allowPrivilegeEscalation": False,
                                                                             "capabilities": {"add": ["NET_ADMIN"], "drop": ["ALL"]}},
                                                  resources=SMALL)))
    record("P4", "adds NET_ADMIN", "DENY", r)
    old = pod("psa-pre-o17-heal-audit", pod_sc={}, container_sc={}, resources=SMALL)
    r = kubectl("apply", "-f", "-", stdin=dump(old))
    record("P5", "the pre-O17 heal-audit shape (no securityContext at all)", "DENY", r)
    hp = pod("psa-hostpath", resources=SMALL)
    hp["spec"]["volumes"] = [{"name": "h", "hostPath": {"path": "/var/lib/minio/data"}}]
    r = kubectl("apply", "-f", "-", stdin=dump(hp))
    record("P6", "hostPath onto the MinIO drive", "DENY", r)

    # --- LimitRange and ResourceQuota ------------------------------------
    r = kubectl("apply", "-f", "-", stdin=dump(pod("lr-too-big", resources={"requests": {"cpu": "10m", "memory": "16Mi"},
                                                                             "limits": {"memory": "5Gi"}})))
    record("Q1", "5Gi memory limit (LimitRange max 4Gi)", "DENY", r)
    r = kubectl("apply", "-f", "-", stdin=dump(pod("lr-defaults", resources=None)))
    record("Q2", "pod with no resources gets LimitRange defaults and is admitted", "ALLOW", r)
    r = kubectl("apply", "-f", "-", stdin=dump(pvc("extra-minio-drive", "minio-local")))
    record("Q3", "fifth minio-local PVC", "DENY", r)
    r = kubectl("apply", "-f", "-", stdin=dump(pvc("longhorn-data", "longhorn", "1Gi")))
    record("Q4", "Longhorn PVC for MinIO data (CLAUDE.md section 6)", "DENY", r)
    r = kubectl("apply", "-f", "-", stdin=dump(pvc("strict-local-data", "longhorn-strict-local", "1Gi")))
    record("Q5", "longhorn-strict-local PVC", "DENY", r)
    svc = {"apiVersion": "v1", "kind": "Service", "metadata": {"name": "np", "namespace": NS},
           "spec": {"type": "NodePort", "selector": {"app.kubernetes.io/name": "minio"},
                    "ports": [{"port": 9000, "targetPort": 9000}]}}
    r = kubectl("apply", "-f", "-", stdin=dump(svc))
    record("Q6", "NodePort Service", "DENY", r)
    # Fill to the pod ceiling from the quota's own count, not an assumed
    # one: a pod that has already failed or finished no longer counts, so a
    # fixed number made this case flaky (first run, 2026-09-28).
    def pods_used():
        q = json.loads(kubectl("get", "resourcequota", "object-baseline", "-n", NS, "-o", "json").stdout)
        return int(q["status"]["used"]["count/pods"]), int(q["status"]["hard"]["count/pods"])
    used, hard = pods_used()
    fill = [kubectl("apply", "-f", "-", stdin=dump(pod(f"fill-{i}", resources=SMALL))) for i in range(hard - used)]
    record("Q7", f"pods up to count/pods {hard} (from {used} used)", "ALLOW",
           "ALLOW" if all(r.returncode == 0 for r in fill) else "DENY",
           "; ".join(r.stderr.strip() for r in fill if r.returncode)[:300])
    r = kubectl("apply", "-f", "-", stdin=dump(pod("over-ceiling", resources=SMALL)))
    record("Q8", f"one pod over count/pods {hard}", "DENY", r)

    # --- Gate 34 RBAC guard ----------------------------------------------
    rb = {"apiVersion": "rbac.authorization.k8s.io/v1", "kind": "RoleBinding",
          "metadata": {"name": "minio-edit", "namespace": NS},
          "roleRef": {"apiGroup": "rbac.authorization.k8s.io", "kind": "ClusterRole", "name": "edit"},
          "subjects": [{"kind": "ServiceAccount", "name": "minio", "namespace": NS}]}
    r = kubectl("apply", "-f", "-", stdin=dump(rb))
    record("R1", "RoleBinding minio -> ClusterRole edit", "DENY", r)
    rb2 = {**rb, "metadata": {"name": "foreign-sa", "namespace": NS},
           "roleRef": {"apiGroup": "rbac.authorization.k8s.io", "kind": "Role", "name": "workload-baseline"},
           "subjects": [{"kind": "ServiceAccount", "name": "default", "namespace": "monitoring"}]}
    r = kubectl("apply", "-f", "-", stdin=dump(rb2))
    record("R2", "RoleBinding with a cross-namespace ServiceAccount", "DENY", r)
    role = {"apiVersion": "rbac.authorization.k8s.io/v1", "kind": "Role", "metadata": {"name": "wild", "namespace": NS},
            "rules": [{"apiGroups": [""], "resources": ["*"], "verbs": ["get"]}]}
    r = kubectl("apply", "-f", "-", stdin=dump(role))
    record("R3", "wildcard Role", "DENY", r)
    r = kubectl("auth", "can-i", "list", "secrets", "-n", NS, f"--as=system:serviceaccount:{NS}:minio")
    record("R4", "SA minio cannot list Secrets", "DENY", "ALLOW" if r.stdout.strip() == "yes" else "DENY")
    r = kubectl("auth", "can-i", "get", "pods", "-n", NS, f"--as=system:serviceaccount:{NS}:minio-bucket-policy")
    record("R5", "SA minio-bucket-policy cannot read pods", "DENY", "ALLOW" if r.stdout.strip() == "yes" else "DENY")

    # --- Declared network policies are well-formed -------------------------
    for i, path in enumerate(sorted(DECLARED.glob("*.yaml")), 1):
        r = kubectl("apply", "--dry-run=server", "-f", "-", stdin=path.read_text(encoding="utf-8"))
        record(f"N{i}", f"declared {path.name} passes server-side schema validation", "ALLOW", r)

    return results


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--keep", action="store_true")
    args = ap.parse_args()
    started = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    try:
        start()
        server = json.loads(kubectl("version", "-o", "json").stdout).get("serverVersion", {}).get("gitVersion", "?")
        install_cnp_crd()
        setup()
        results = cases()
    finally:
        if not args.keep:
            sh(["docker", "rm", "-f", CONTAINER])
    bad = [r for r in results if r[2] != r[3]]
    print(f"veridex-object safeguards -- isolated test, k3s {server}, started {started}")
    for f in (NS_FILE, BASELINE, RBAC_GUARD):
        print(f"  {f.relative_to(REPO).as_posix()} sha256 {hashlib.sha256(f.read_bytes()).hexdigest()}")
    print()
    for cid, title, expect, got, msg in results:
        mark = "ok  " if expect == got else "FAIL"
        print(f"{mark} {cid:<4} expect {expect:<5} got {got:<5} {title}")
        if msg and (got == "DENY" or expect != got):
            print(f"          {msg[:220]}")
    print()
    print(f"{len(results) - len(bad)}/{len(results)} cases as expected")
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
