#!/usr/bin/env python3
"""Server-side schema validation of every DECLARED network policy.

    python scripts/test-declared-network-policies.py          # run, print a table
    python scripts/test-declared-network-policies.py --keep   # leave k3s up

Every file under kubernetes/cluster/network-policy/declared/<namespace>/ is
submitted with `kubectl apply --dry-run=server` to a throwaway k3s (the
cluster's pinned version, by digest) carrying the pinned Cilium 1.20.1
CiliumNetworkPolicy CRD. A policy that Argo CD would later reject -- a
misspelt field, a wrong type, a port given as a number where the CRD wants a
string -- fails here, before anyone authorizes enforcing it.

Proof class: isolated. It proves each policy is well-formed and admitted by
the real API server and CRD schema. It proves NOTHING about what traffic the
policy allows: this k3s has no Cilium. Traffic behaviour is each namespace's
live P4 enforcement test.

Adversarial self-test: a copy of one declared policy with a field the CRD
does not have must be refused, so a validator that admitted everything would
be caught.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import pathlib
import subprocess
import sys
import time
import urllib.request

import yaml

K3S_IMAGE = "rancher/k3s:v1.36.4-k3s1@sha256:edad48e12bf81c3a09ac1c05c0c0ffaaa22145980b989d6fae84543a76b83657"
CONTAINER = "veridex-declared-policy-test"
CNP_CRD = ("https://raw.githubusercontent.com/cilium/cilium/v1.20.1/pkg/k8s/apis/cilium.io/client/crds/v2/ciliumnetworkpolicies.yaml",
           "62c6de8f358da125b94468d39187edb1cea157d79503fdc50ccec8a6aaa79a76")
REPO = pathlib.Path(__file__).resolve().parents[1]
DECLARED = REPO / "kubernetes/cluster/network-policy/declared"
# Enforced policies live in the namespaces' safeguards Applications. Their
# NetworkPolicy and CiliumNetworkPolicy documents are validated the same way,
# so a policy moved from declared/ to enforcement keeps its schema check.
SAFEGUARDS = REPO / "kubernetes/cluster"
POLICY_KINDS = {"NetworkPolicy", "CiliumNetworkPolicy"}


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
            return
        time.sleep(2)
    sys.exit("k3s API server never became ready")


def install_crd():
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


def cases():
    files = sorted(p for p in DECLARED.rglob("*") if p.suffix in {".yaml", ".yml"})
    if not files:
        sys.exit(f"no declared policies found under {DECLARED}")
    enforced = []
    for p in sorted(SAFEGUARDS.glob("*-safeguards/*.yaml")):
        docs = [d for d in yaml.safe_load_all(p.read_text(encoding="utf-8")) if d and d.get("kind") in POLICY_KINDS]
        if docs:
            enforced.append((p, docs))
    namespaces = sorted({p.relative_to(DECLARED).parts[0] for p in files}
                        | {d["metadata"]["namespace"] for _, docs in enforced for d in docs})
    for ns in namespaces:
        kubectl("create", "namespace", ns)
    results = []
    for path in files:
        rel = path.relative_to(REPO).as_posix()
        text = path.read_text(encoding="utf-8")
        docs = [d for d in yaml.safe_load_all(text) if d]
        wrong_ns = [d["metadata"]["name"] for d in docs
                    if (d.get("metadata") or {}).get("namespace") != path.relative_to(DECLARED).parts[0]]
        r = kubectl("apply", "--dry-run=server", "--validate=strict", "-f", "-", stdin=text)
        ok = r.returncode == 0 and not wrong_ns
        msg = (r.stderr or r.stdout).strip().replace("\n", " ") if r.returncode else (f"namespace differs from directory: {wrong_ns}" if wrong_ns else "")
        results.append((rel, "ALLOW", "ALLOW" if ok else "DENY", f"{len(docs)} objects", msg))
    for path, docs in enforced:
        rel = path.relative_to(REPO).as_posix()
        r = kubectl("apply", "--dry-run=server", "--validate=strict", "-f", "-", stdin=yaml.safe_dump_all(docs))
        msg = (r.stderr or r.stdout).strip().replace("\n", " ") if r.returncode else ""
        results.append((f"{rel} (enforced)", "ALLOW", "ALLOW" if r.returncode == 0 else "DENY", f"{len(docs)} policies", msg))
    # Self-test: an unknown field in a CiliumNetworkPolicy spec must be refused.
    cnp = next((d for p in files for d in yaml.safe_load_all(p.read_text(encoding="utf-8"))
                if d and d.get("kind") == "CiliumNetworkPolicy"), None)
    if cnp is None:
        sys.exit("no CiliumNetworkPolicy among the declared policies; the self-test has nothing to mutate")
    bad = json.loads(json.dumps(cnp))
    bad["metadata"]["name"] = "self-test-unknown-field"
    bad["spec"]["ingresss"] = bad["spec"].get("ingress", [])
    r = kubectl("apply", "--dry-run=server", "--validate=strict", "-f", "-", stdin=yaml.safe_dump(bad))
    results.append(("self-test: CNP with unknown field `ingresss`", "DENY", "ALLOW" if r.returncode == 0 else "DENY",
                    "", (r.stderr or r.stdout).strip().replace("\n", " ")))
    return results


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--keep", action="store_true")
    args = ap.parse_args()
    started = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    try:
        start()
        server = json.loads(kubectl("version", "-o", "json").stdout).get("serverVersion", {}).get("gitVersion", "?")
        install_crd()
        results = cases()
    finally:
        if not args.keep:
            sh(["docker", "rm", "-f", CONTAINER])
    bad = [r for r in results if r[1] != r[2]]
    print(f"declared network policies -- isolated schema test, k3s {server}, started {started}")
    print()
    for name, expect, got, detail, msg in results:
        mark = "ok  " if expect == got else "FAIL"
        print(f"{mark} expect {expect:<5} got {got:<5} {name} {detail}")
        if msg and (got == "DENY" or expect != got):
            print(f"          {msg[:220]}")
    print()
    print(f"{len(results) - len(bad)}/{len(results)} cases as expected")
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
