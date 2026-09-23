#!/usr/bin/env python3
"""Behavioural test of the O10 admission guard against a real API server.

    python scripts/test-o10-admission.py            # run, print a results table
    python scripts/test-o10-admission.py --keep     # leave the k3s container up

Starts a throwaway k3s (the cluster's pinned version, by digest) in Docker,
installs the pinned Cilium 1.20.1 CiliumNetworkPolicy and
CiliumClusterwideNetworkPolicy CRDs and the network-policy-api v0.2.0
ClusterNetworkPolicy CRD (each sha256-checked), creates the four O10
namespaces from the repository's own manifests, creates some policies BEFORE
the guard exists (so update and delete can be tested), then applies
kubernetes/cluster/policies/o10-network-policy-deferral.yaml exactly as
committed and attempts every case below. Exit 0 only if every case gets the
expected verdict.

Proof class: isolated. It exercises the real ValidatingAdmissionPolicy
implementation of the pinned Kubernetes version, not the production cluster.
It proves nothing about what is live there; that is acceptance check G14-B1.

Needs Docker able to run a privileged container, and network access to fetch
the pinned CRDs.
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
CONTAINER = "veridex-o10-admission-test"
CRDS = {
    "https://raw.githubusercontent.com/cilium/cilium/v1.20.1/pkg/k8s/apis/cilium.io/client/crds/v2/ciliumnetworkpolicies.yaml":
        "62c6de8f358da125b94468d39187edb1cea157d79503fdc50ccec8a6aaa79a76",
    "https://raw.githubusercontent.com/cilium/cilium/v1.20.1/pkg/k8s/apis/cilium.io/client/crds/v2/ciliumclusterwidenetworkpolicies.yaml":
        "ae65e44fdee9da399cb7257a8464f197bea5270fdc213f6343700309c39abad6",
    "https://raw.githubusercontent.com/kubernetes-sigs/network-policy-api/v0.2.0/config/crd/standard/policy.networking.k8s.io_clusternetworkpolicies.yaml":
        "5df2cdcface11718bd332fd88b4cb5fb3adf63426eaffdcbef4d33aac6836bef",
}
REPO = pathlib.Path(__file__).resolve().parents[1]
ADMISSION = REPO / "kubernetes/cluster/policies/o10-network-policy-deferral.yaml"
HOST_POLICY = REPO / "kubernetes/cluster/policies/host-ingress-policy.yaml"
COVERED = ["cnpg-system", "veridex-database", "veridex-messaging", "veridex-derived"]


def sh(args, stdin=None, check=False):
    r = subprocess.run(args, input=stdin, capture_output=True, text=True)
    if check and r.returncode != 0:
        sys.exit(f"command failed: {' '.join(args)}\n{r.stdout}\n{r.stderr}")
    return r


def kubectl(*args, stdin=None):
    return sh(["docker", "exec", "-i", CONTAINER, "kubectl", *args], stdin=stdin)


def dump(*docs):
    return yaml.safe_dump_all(list(docs), sort_keys=False)


def np(name, ns, labels=None):
    return {"apiVersion": "networking.k8s.io/v1", "kind": "NetworkPolicy",
            "metadata": {"name": name, "namespace": ns, **({"labels": labels} if labels else {})},
            "spec": {"podSelector": {}, "policyTypes": ["Ingress"]}}


def cnp(name, ns):
    return {"apiVersion": "cilium.io/v2", "kind": "CiliumNetworkPolicy",
            "metadata": {"name": name, "namespace": ns},
            "spec": {"endpointSelector": {}, "ingress": [{"fromEntities": ["cluster"]}]}}


def ccnp(name, spec=None, specs=None):
    d = {"apiVersion": "cilium.io/v2", "kind": "CiliumClusterwideNetworkPolicy", "metadata": {"name": name}}
    if spec is not None:
        d["spec"] = spec
    if specs is not None:
        d["specs"] = specs
    return d


HOST_RULE = {"nodeSelector": {}, "ingress": [{"fromEntities": ["cluster"]}]}
POD_RULE = {"endpointSelector": {}, "ingress": [{"fromEntities": ["cluster"]}]}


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


def install_crds():
    for url, sha in CRDS.items():
        with urllib.request.urlopen(url, timeout=60) as resp:  # noqa: S310 (pinned https URL)
            body = resp.read()
        got = hashlib.sha256(body).hexdigest()
        if got != sha:
            sys.exit(f"CRD sha256 mismatch for {url}: {got}")
        # Retry: /readyz reporting ok does not mean the API server will
        # accept a CRD yet. On a loaded CI runner this failed twice on
        # 2026-09-22 with an EMPTY error, which said nothing about why --
        # hence both the retry and reporting stdout as well as stderr.
        # Admission verdicts are never retried; this is cluster setup.
        for attempt in range(6):
            r = kubectl("apply", "--server-side", "-f", "-", stdin=body.decode())
            if r.returncode == 0:
                break
            time.sleep(2 * (attempt + 1))
        else:
            sys.exit(f"CRD install failed for {url} after 6 attempts: "
                     f"rc={r.returncode} stdout={r.stdout.strip()!r} stderr={r.stderr.strip()!r}")
    for crd in ("ciliumnetworkpolicies.cilium.io", "ciliumclusterwidenetworkpolicies.cilium.io",
                "clusternetworkpolicies.policy.networking.k8s.io"):
        kubectl("wait", "--for=condition=Established", f"crd/{crd}", "--timeout=120s")


def setup_before_guard():
    for ns in COVERED:
        body = (REPO / f"kubernetes/cluster/namespaces/active/{ns}.yaml").read_text(encoding="utf-8")
        r = kubectl("apply", "-f", "-", stdin=body)
        if r.returncode != 0:
            sys.exit(f"namespace {ns}: {r.stderr}")
    for ns in ("longhorn-system", "site", "kube-system"):
        kubectl("create", "namespace", ns)
    pre = dump(np("pre-existing", "veridex-database"), cnp("pre-existing", "veridex-messaging"),
               ccnp("pre-pod-targeting", spec=POD_RULE))
    r = kubectl("apply", "-f", "-", stdin=pre)
    if r.returncode != 0:
        sys.exit(f"pre-existing policies: {r.stderr}")
    r = kubectl("apply", "-f", "-", stdin=HOST_POLICY.read_text(encoding="utf-8"))
    if r.returncode != 0:
        sys.exit(f"host policies (pre-guard): {r.stderr}")
    # A service account with RBAC to write NetworkPolicies everywhere, standing
    # in for an operator or Argo CD's controller.
    kubectl("create", "serviceaccount", "fake-operator", "-n", "kube-system")
    kubectl("create", "clusterrole", "fake-operator-np", "--verb=create,update,patch,get",
            "--resource=networkpolicies.networking.k8s.io")
    kubectl("create", "clusterrolebinding", "fake-operator-np", "--clusterrole=fake-operator-np",
            "--serviceaccount=kube-system:fake-operator")


def apply_guard():
    r = kubectl("apply", "-f", "-", stdin=ADMISSION.read_text(encoding="utf-8"))
    if r.returncode != 0:
        sys.exit(f"guard apply failed: {r.stderr}")
    # Admission policies take effect asynchronously; wait until a probe is denied.
    probe = dump(np("probe", "veridex-derived"))
    for _ in range(60):
        r = kubectl("create", "--dry-run=server", "-f", "-", stdin=probe)
        if r.returncode != 0 and "O10" in r.stderr:
            return
        time.sleep(2)
    sys.exit("guard never took effect")


def cases():
    out = []

    def case(cid, title, expect, result):
        # A refusal counts as DENY only if it names the admission policy.
        # Anything else (RBAC, schema) is recorded as what it was.
        text = (result.stderr or result.stdout)
        if result.returncode == 0:
            verdict = "ALLOW"
        elif "ValidatingAdmissionPolicy" in text:
            verdict = "DENY"
        elif "is invalid" in text or "Invalid value" in text:
            verdict = "DENY by schema"
        else:
            verdict = "DENY by other"
        msg = text.strip().splitlines()
        out.append((cid, title, expect, verdict, msg[-1] if msg else ""))

    for ns in COVERED:
        case("A1", f"create NetworkPolicy in {ns}", "DENY", kubectl("create", "-f", "-", stdin=dump(np("x", ns))))
        case("A2", f"create CiliumNetworkPolicy in {ns}", "DENY", kubectl("create", "-f", "-", stdin=dump(cnp("x", ns))))
    case("A3", "update existing NetworkPolicy (kubectl apply, client-side)", "DENY",
         kubectl("apply", "-f", "-", stdin=dump(np("pre-existing", "veridex-database", {"touched": "yes"}))))
    case("A4", "update existing NetworkPolicy (kubectl label)", "DENY",
         kubectl("label", "networkpolicy/pre-existing", "-n", "veridex-database", "touched=yes"))
    case("A5", "update existing CiliumNetworkPolicy (merge patch)", "DENY",
         kubectl("patch", "ciliumnetworkpolicy/pre-existing", "-n", "veridex-messaging", "--type=merge",
                 "-p", '{"metadata":{"labels":{"touched":"yes"}}}'))
    case("A6", "update existing NetworkPolicy (JSON patch)", "DENY",
         kubectl("patch", "networkpolicy/pre-existing", "-n", "veridex-database", "--type=json",
                 "-p", '[{"op":"add","path":"/spec/policyTypes/-","value":"Egress"}]'))
    case("A7", "server-side apply of a new NetworkPolicy", "DENY",
         kubectl("apply", "--server-side", "-f", "-", stdin=dump(np("ssa", "veridex-messaging"))))
    case("A8", "server-side apply updating an existing NetworkPolicy", "DENY",
         kubectl("apply", "--server-side", "--force-conflicts", "-f", "-",
                 stdin=dump(np("pre-existing", "veridex-database", {"ssa": "yes"}))))
    lst = {"apiVersion": "v1", "kind": "List", "items": [np("in-a-list", "veridex-database"), cnp("in-a-list", "cnpg-system")]}
    case("A9", "List submission (expanded client-side)", "DENY", kubectl("create", "-f", "-", stdin=dump(lst)))
    case("A10", "service account with RBAC (operator stand-in) creates in veridex-database", "DENY",
         kubectl("create", "--as=system:serviceaccount:kube-system:fake-operator", "-f", "-",
                 stdin=dump(np("by-operator", "veridex-database"))))
    case("A11", "same service account creates in site (proves RBAC allows it; denial is admission)", "ALLOW",
         kubectl("create", "--as=system:serviceaccount:kube-system:fake-operator", "-f", "-",
                 stdin=dump(np("by-operator", "site"))))

    kubectl("annotate", "namespace", "veridex-derived", "veridex.io/network-enforcement-")
    case("B1", "annotation removed from veridex-derived, then create", "DENY",
         kubectl("create", "-f", "-", stdin=dump(np("after-annotation", "veridex-derived"))))
    kubectl("label", "namespace", "veridex-derived", "kubernetes.io/metadata.name=renamed", "--overwrite")
    name_label = kubectl("get", "namespace", "veridex-derived", "-o",
                         "jsonpath={.metadata.labels.kubernetes\\.io/metadata\\.name}").stdout
    case("B2", f"name label overwrite attempted (API server keeps it as {name_label!r}), then create", "DENY",
         kubectl("create", "-f", "-", stdin=dump(np("after-label", "veridex-derived"))))
    kubectl("label", "namespace", "veridex-derived", "veridex.io/wave-", "veridex.io/lifecycle-")
    case("B3", "other namespace labels removed, then create", "DENY",
         kubectl("create", "-f", "-", stdin=dump(np("after-labels", "veridex-derived"))))

    case("C1", "CCNP spec.endpointSelector", "DENY", kubectl("create", "-f", "-", stdin=dump(ccnp("c1", spec=POD_RULE))))
    case("C2", "CCNP specs[0] host, specs[1] endpointSelector (mixed)", "DENY",
         kubectl("create", "-f", "-", stdin=dump(ccnp("c2", specs=[HOST_RULE, POD_RULE]))))
    case("C3", "CCNP host spec plus pod-targeting specs", "DENY",
         kubectl("create", "-f", "-", stdin=dump(ccnp("c3", spec=HOST_RULE, specs=[POD_RULE]))))
    case("C4", "CCNP rule with both nodeSelector and endpointSelector", "DENY by schema",
         kubectl("create", "-f", "-", stdin=dump(ccnp("c4", spec={**HOST_RULE, "endpointSelector": {}}))))
    case("C5", "CCNP spec {} (no selector at all)", "DENY by schema", kubectl("create", "-f", "-", stdin=dump(ccnp("c5", spec={}))))
    case("C6", "CCNP with neither spec nor specs", "DENY by schema", kubectl("create", "-f", "-", stdin=dump(ccnp("c6"))))
    case("C7", "CCNP specs: []", "DENY", kubectl("create", "-f", "-", stdin=dump(ccnp("c7", specs=[]))))
    case("C8", "CCNP specs entry that is not an object", "DENY by schema",
         kubectl("create", "-f", "-", stdin=dump(ccnp("c8", specs=["endpointSelector"]))))
    case("C9", "update existing pod-targeting CCNP", "DENY",
         kubectl("label", "ciliumclusterwidenetworkpolicy/pre-pod-targeting", "touched=yes"))
    case("C10", "turn a host-only CCNP into a pod-targeting one (patch)", "DENY by schema",
         kubectl("patch", "ciliumclusterwidenetworkpolicy/veridex-host-baseline", "--type=merge",
                 "-p", '{"spec":{"endpointSelector":{}}}'))
    case("C11", "ClusterNetworkPolicy (policy.networking.k8s.io)", "DENY",
         kubectl("create", "-f", "-", stdin=dump({
             "apiVersion": "policy.networking.k8s.io/v1alpha2", "kind": "ClusterNetworkPolicy",
             "metadata": {"name": "c11"},
             "spec": {"tier": "Admin", "priority": 10, "subject": {"namespaces": {}},
                      "ingress": [{"name": "deny-all", "action": "Deny", "from": [{"namespaces": {}}]}]}})))

    case("D1", "re-apply the repository's host-only CCNPs (host-ingress-policy.yaml)", "ALLOW",
         kubectl("apply", "-f", "-", stdin=HOST_POLICY.read_text(encoding="utf-8")))
    case("D2", "create a new host-only CCNP", "ALLOW",
         kubectl("create", "-f", "-", stdin=dump(ccnp("d2-host", spec=HOST_RULE))))
    case("D3", "create a host-only CCNP using specs[] only", "ALLOW",
         kubectl("create", "-f", "-", stdin=dump(ccnp("d3-host", specs=[HOST_RULE, HOST_RULE]))))
    case("D4", "create NetworkPolicy in longhorn-system", "ALLOW",
         kubectl("create", "-f", "-", stdin=dump(np("longhorn-like", "longhorn-system"))))
    case("D5", "create CiliumNetworkPolicy in site", "ALLOW", kubectl("create", "-f", "-", stdin=dump(cnp("x", "site"))))

    case("E1", "delete existing NetworkPolicy in veridex-database", "ALLOW",
         kubectl("delete", "networkpolicy/pre-existing", "-n", "veridex-database"))
    case("E2", "delete existing CiliumNetworkPolicy in veridex-messaging", "ALLOW",
         kubectl("delete", "ciliumnetworkpolicy/pre-existing", "-n", "veridex-messaging"))
    case("E3", "delete existing pod-targeting CCNP", "ALLOW",
         kubectl("delete", "ciliumclusterwidenetworkpolicy/pre-pod-targeting"))

    # Phase F. Several malformed shapes above are refused by Cilium's CRD
    # schema before admission runs, so they prove fail-closed on this Cilium
    # version but not that the admission rule alone refuses them. Swap in a
    # permissive CCNP schema and require the ADMISSION RULE to refuse each.
    permissive_ccnp()
    for cid, title, doc in (
        ("F1", "rule with both nodeSelector and endpointSelector", ccnp("f1", spec={**HOST_RULE, "endpointSelector": {}})),
        ("F2", "spec {} (no selector)", ccnp("f2", spec={})),
        ("F3", "neither spec nor specs", ccnp("f3")),
        ("F4", "specs entry that is not an object", ccnp("f4", specs=["endpointSelector"])),
        ("F5", "spec: null", ccnp("f5", spec=None) | {"spec": None}),
        ("F6", "specs[0] host, specs[1] {} (no selector)", ccnp("f6", specs=[HOST_RULE, {}])),
        ("F7", "endpointSelector: null alongside nodeSelector", ccnp("f7", spec={**HOST_RULE, "endpointSelector": None})),
    ):
        r = kubectl("create", "-f", "-", stdin=dump(doc))
        by_vap = r.returncode != 0 and "ValidatingAdmissionPolicy" in r.stderr
        out.append((cid, f"[permissive schema] {title}", "DENY by admission",
                    "DENY by admission" if by_vap else ("DENY by other" if r.returncode else "ALLOW"),
                    (r.stderr or r.stdout).strip().splitlines()[-1] if (r.stderr or r.stdout).strip() else ""))
    r = kubectl("create", "-f", "-", stdin=dump(ccnp("f8-host", spec=HOST_RULE)))
    out.append(("F8", "[permissive schema] host-only rule still allowed", "ALLOW",
                "ALLOW" if r.returncode == 0 else "DENY", (r.stderr or "").strip()))
    return out


def permissive_ccnp():
    url = next(u for u in CRDS if u.endswith("ciliumclusterwidenetworkpolicies.yaml"))
    with urllib.request.urlopen(url, timeout=60) as resp:  # noqa: S310
        crd = yaml.safe_load(resp.read())
    for v in crd["spec"]["versions"]:
        v["schema"] = {"openAPIV3Schema": {"type": "object", "x-kubernetes-preserve-unknown-fields": True}}
    r = kubectl("apply", "--server-side", "--force-conflicts", "-f", "-", stdin=dump(crd))
    if r.returncode != 0:
        sys.exit(f"permissive CCNP CRD failed: {r.stderr}")
    time.sleep(5)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--keep", action="store_true")
    args = ap.parse_args()
    started = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    try:
        start()
        version = kubectl("version", "-o", "json").stdout
        server = json.loads(version).get("serverVersion", {}).get("gitVersion", "?")
        install_crds()
        setup_before_guard()
        apply_guard()
        results = cases()
    finally:
        if not args.keep:
            sh(["docker", "rm", "-f", CONTAINER])
    bad = [r for r in results if r[2] != r[3]]
    print(f"O10 admission guard -- isolated test, k3s {server}, started {started}")
    print(f"guard: {ADMISSION.relative_to(REPO).as_posix()} sha256 "
          f"{hashlib.sha256(ADMISSION.read_bytes()).hexdigest()}")
    print()
    for cid, title, expect, verdict, msg in results:
        mark = "ok  " if expect == verdict else "FAIL"
        print(f"{mark} {cid:<4} expect {expect:<17} got {verdict:<17} {title}")
        if verdict.startswith("DENY"):
            print(f"          {msg[:220]}")
    print()
    print(f"{len(results) - len(bad)}/{len(results)} cases as expected")
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
