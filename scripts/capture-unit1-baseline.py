#!/usr/bin/env python3
"""Read-only baseline capture for build-plan unit 1 (baseline capture and target-context lock).

    python scripts/capture-unit1-baseline.py                      # current kubectl context
    python scripts/capture-unit1-baseline.py --context veridex-netcup
    python scripts/capture-unit1-baseline.py --self-test          # no cluster needed

Unit 1 (`docs/Engineering Documents/sequential-service-build-plan.md`, Stage A): record
cluster identity, Kubernetes/K3s version, nodes, namespaces, CRDs, storage classes, Argo
applications, Git revision, and existing workloads. Abort on context mismatch.

Safety:
  * every kubectl call goes through k(), which allows `get` and `version` only and refuses
    impersonation and token flags; `--self-test` also scans this file for mutating verbs;
  * Secrets and ConfigMaps are never read; workloads are summarised to names, replica
    counts and image references, not full objects;
  * the kubectl context is pinned at start (`--context`, or the current context resolved
    once), so a context switch during the run cannot mix clusters;
  * the kube-system namespace UID is checked first, and on a mismatch nothing is written
    and the script exits 2;
  * output goes to a new directory `<out>/<UTC stamp>/`; an existing directory is never
    overwritten (evidence is append-only, plan section 5).
"""

from __future__ import annotations

import argparse
import datetime
import hashlib
import json
import pathlib
import re
import subprocess
import sys

EXPECTED_UID = "d7d8a462-c503-49ed-a1e0-899f372f9465"
REPO = pathlib.Path(__file__).resolve().parents[1]
DEFAULT_OUT = "docs/evidence/unit-1"
READ_VERBS = {"get", "version"}
BAD_FLAGS = ("--as", "--as-group", "--as-uid", "--token", "--raw", "--kubeconfig")
FORBIDDEN_KINDS = ("secret", "secrets", "configmap", "configmaps", "cm")
MUTATING = ("apply", "create", "delete", "patch", "replace", "exec", "cp", "label",
            "annotate", "scale", "rollout", "port-forward", "edit", "drain", "cordon",
            "uncordon", "taint", "set", "run", "expose", "debug", "attach")
WORKLOAD_KINDS = "deployments,statefulsets,daemonsets,cronjobs"

CONTEXT: str | None = None


def check_args(args: tuple[str, ...]) -> None:
    """Raise SystemExit unless args are a read-only kubectl call this script allows."""
    if not args:
        raise SystemExit("k(): no arguments")
    if args[0] == "config":
        if tuple(args) != ("config", "current-context"):
            raise SystemExit("k(): only `config current-context` is allowed")
        return
    if args[0] not in READ_VERBS:
        raise SystemExit(f"k(): refusing non-read kubectl verb {args[0]!r}")
    for a in args:
        if a in BAD_FLAGS or any(a.startswith(f + "=") for f in BAD_FLAGS):
            raise SystemExit(f"k(): refusing flag {a!r}")
    if args[0] == "get" and len(args) > 1:
        kinds = {kind.split("/")[0].split(".")[0].lower() for kind in args[1].split(",")}
        if kinds & set(FORBIDDEN_KINDS):
            raise SystemExit(f"k(): refusing to read {args[1]!r}")


def k(*args: str) -> tuple[int, str, str]:
    check_args(args)
    cmd = ["kubectl"] + (["--context", CONTEXT] if CONTEXT else []) + list(args)
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=120)
    except subprocess.TimeoutExpired:
        return 124, "", "kubectl timed out after 120 s"
    return p.returncode, p.stdout, p.stderr


def kj(*args: str) -> dict:
    rc, out, err = k(*args, "-o", "json")
    if rc != 0:
        raise RuntimeError(f"kubectl {' '.join(args)}: {err.strip()}")
    return json.loads(out)


def git(*args: str) -> str:
    p = subprocess.run(["git", "-C", str(REPO), *args], capture_output=True, text=True)
    return p.stdout.strip()


# ---------------------------------------------------------------- pure summarisers (tested)

def _cond(obj: dict, ctype: str) -> str | None:
    for c in obj.get("status", {}).get("conditions") or []:
        if c.get("type") == ctype:
            return c.get("status")
    return None


def summarise_nodes(doc: dict) -> list[dict]:
    rows = []
    for n in doc.get("items", []):
        labels = n["metadata"].get("labels", {})
        roles = sorted(key.split("/", 1)[1] for key in labels
                       if key.startswith("node-role.kubernetes.io/"))
        info = n.get("status", {}).get("nodeInfo", {})
        rows.append({
            "name": n["metadata"]["name"],
            "roles": roles,
            "ready": _cond(n, "Ready") == "True",
            "kubeletVersion": info.get("kubeletVersion"),
            "osImage": info.get("osImage"),
            "containerRuntime": info.get("containerRuntimeVersion"),
            "taints": sorted(f"{t['key']}:{t.get('effect', '')}"
                             for t in n.get("spec", {}).get("taints") or []),
            "unschedulable": bool(n.get("spec", {}).get("unschedulable")),
        })
    return sorted(rows, key=lambda r: r["name"])


def summarise_namespaces(doc: dict) -> list[dict]:
    return sorted(({"name": ns["metadata"]["name"],
                    "uid": ns["metadata"].get("uid"),
                    "phase": ns.get("status", {}).get("phase"),
                    "created": ns["metadata"].get("creationTimestamp")}
                   for ns in doc.get("items", [])), key=lambda r: r["name"])


def summarise_crds(doc: dict) -> list[dict]:
    return sorted(({"name": c["metadata"]["name"],
                    "group": c.get("spec", {}).get("group"),
                    "served": sorted(v["name"] for v in c.get("spec", {}).get("versions", [])
                                     if v.get("served"))}
                   for c in doc.get("items", [])), key=lambda r: r["name"])


def summarise_storageclasses(doc: dict) -> list[dict]:
    default_key = "storageclass.kubernetes.io/is-default-class"
    return sorted(({"name": s["metadata"]["name"],
                    "provisioner": s.get("provisioner"),
                    "reclaimPolicy": s.get("reclaimPolicy"),
                    "volumeBindingMode": s.get("volumeBindingMode"),
                    "default": (s["metadata"].get("annotations") or {}).get(default_key) == "true"}
                   for s in doc.get("items", [])), key=lambda r: r["name"])


def summarise_applications(doc: dict) -> list[dict]:
    rows = []
    for a in doc.get("items", []):
        spec, status = a.get("spec", {}), a.get("status", {})
        src = spec.get("source") or (spec.get("sources") or [{}])[0]
        rows.append({
            "name": a["metadata"]["name"],
            "namespace": a["metadata"].get("namespace"),
            "project": spec.get("project"),
            "repoURL": src.get("repoURL"),
            "path": src.get("path") or src.get("chart"),
            "targetRevision": src.get("targetRevision"),
            "destinationNamespace": spec.get("destination", {}).get("namespace"),
            "sync": status.get("sync", {}).get("status"),
            "revision": status.get("sync", {}).get("revision"),
            "health": status.get("health", {}).get("status"),
        })
    return sorted(rows, key=lambda r: (r["namespace"] or "", r["name"]))


def _images(pod_spec: dict) -> list[str]:
    return sorted({c.get("image", "") for key in ("initContainers", "containers")
                   for c in pod_spec.get(key) or []})


def summarise_workloads(doc: dict) -> list[dict]:
    rows = []
    for w in doc.get("items", []):
        kind, spec, status = w.get("kind"), w.get("spec", {}), w.get("status", {})
        if kind == "CronJob":
            pod = spec.get("jobTemplate", {}).get("spec", {}).get("template", {}).get("spec", {})
            desired, ready = None, None
        elif kind == "DaemonSet":
            pod = spec.get("template", {}).get("spec", {})
            desired, ready = status.get("desiredNumberScheduled"), status.get("numberReady")
        else:
            pod = spec.get("template", {}).get("spec", {})
            desired, ready = spec.get("replicas"), status.get("readyReplicas", 0)
        images = _images(pod)
        rows.append({
            "kind": kind,
            "namespace": w["metadata"].get("namespace"),
            "name": w["metadata"]["name"],
            "desired": desired,
            "ready": ready,
            "images": images,
            "allImagesDigestPinned": all("@sha256:" in i for i in images),
        })
    return sorted(rows, key=lambda r: (r["namespace"] or "", r["kind"], r["name"]))


def k3s_version(version_doc: dict) -> str | None:
    return (version_doc.get("serverVersion") or {}).get("gitVersion")


def verdict(sections: dict[str, str], errors: dict[str, str]) -> dict:
    """PASS only when identity matched (caller guarantees) and every section captured."""
    return {"result": "PASS" if not errors else "FAIL",
            "files_sha256": sections, "errors": errors}


# ---------------------------------------------------------------- self-test

def self_test() -> int:
    """Scan this file for any k(...) call using a mutating verb, and exercise check_args."""
    text = pathlib.Path(__file__).read_text(encoding="utf-8")
    calls = re.findall(r"\bkj?\(\s*\"([a-z-]+)\"", text)
    bad = sorted({c for c in calls if c in MUTATING or c not in READ_VERBS | {"config"}})
    refused = 0
    for probe in (("delete", "ns", "x"), ("get", "secrets", "-A"), ("get", "cm"),
                  ("get", "pods", "--as=admin"), ("get", "pods", "--token", "t")):
        try:
            check_args(probe)
        except SystemExit:
            refused += 1
    print(f"kubectl verbs used: {sorted(set(calls))}")
    print(f"guard refused {refused} of 5 forbidden probes")
    if bad or refused != 5:
        print(f"SELF-TEST FAIL: bad verbs {bad}, refused {refused}/5")
        return 1
    print("SELF-TEST PASS")
    return 0


# ---------------------------------------------------------------- main

def main(argv: list[str] | None = None) -> int:
    global CONTEXT
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--context", help="kubectl context to use (default: current)")
    ap.add_argument("--out", default=DEFAULT_OUT, help=f"evidence root (default {DEFAULT_OUT})")
    ap.add_argument("--self-test", action="store_true")
    a = ap.parse_args(argv)
    if a.self_test:
        return self_test()
    CONTEXT = a.context
    if not CONTEXT:
        # Pin the current context now, so a context switch mid-run cannot mix clusters.
        rc, cur, err = k("config", "current-context")
        if rc != 0 or not cur.strip():
            print(f"ABORT: no current kubectl context ({err.strip()}). Nothing was written.",
                  file=sys.stderr)
            return 2
        CONTEXT = cur.strip()

    rc, uid, err = k("get", "namespace", "kube-system", "-o", "jsonpath={.metadata.uid}")
    if rc != 0 or uid.strip() != EXPECTED_UID:
        print(f"ABORT: target-context mismatch: kube-system uid {uid.strip() or err.strip()!r}, "
              f"expected {EXPECTED_UID}. Nothing was written.", file=sys.stderr)
        return 2

    started = datetime.datetime.now(datetime.timezone.utc)
    stamp = started.strftime("%Y%m%dT%H%M%SZ")
    out = (REPO / a.out / stamp) if not pathlib.Path(a.out).is_absolute() else pathlib.Path(a.out) / stamp
    if out.exists():
        print(f"ABORT: {out} already exists; evidence is never overwritten.", file=sys.stderr)
        return 3

    _, server, _ = k("version", "-o", "json")
    identity = {
        "captured_utc": started.strftime("%Y-%m-%dT%H:%M:%SZ"),
        "kube_system_uid": uid.strip(),
        "expected_uid": EXPECTED_UID,
        "context": CONTEXT,
        "git_head": git("rev-parse", "HEAD"),
        "git_origin_main": git("rev-parse", "origin/main"),
        "git_dirty": bool(git("status", "--porcelain")),
    }

    plan = {
        "version": lambda: (lambda d: {"k3s": k3s_version(d), "raw": d.get("serverVersion")})(
            json.loads(server)),
        "nodes": lambda: summarise_nodes(kj("get", "nodes")),
        "namespaces": lambda: summarise_namespaces(kj("get", "namespaces")),
        "crds": lambda: summarise_crds(kj("get", "customresourcedefinitions")),
        "storageclasses": lambda: summarise_storageclasses(kj("get", "storageclasses")),
        "argocd-applications": lambda: summarise_applications(
            kj("get", "applications.argoproj.io", "-A")),
        "workloads": lambda: summarise_workloads(kj("get", WORKLOAD_KINDS, "-A")),
    }

    out.mkdir(parents=True)
    hashes: dict[str, str] = {}
    errors: dict[str, str] = {}

    def write(name: str, data) -> None:
        body = json.dumps(data, indent=2, sort_keys=True) + "\n"
        data_bytes = body.encode("utf-8")
        # Bytes, not text: on Windows write_text turns \n into \r\n, so the file on
        # disk would no longer match the hash recorded in verdict.json.
        (out / f"{name}.json").write_bytes(data_bytes)
        hashes[f"{name}.json"] = hashlib.sha256(data_bytes).hexdigest()

    write("identity", identity)
    for name, fn in plan.items():
        try:
            write(name, fn())
        except Exception as exc:  # recorded, never hidden
            errors[name] = str(exc)
    v = verdict(hashes, errors)
    write("verdict", v)

    print(f"unit 1 baseline: {v['result']} -> {out.relative_to(REPO) if out.is_relative_to(REPO) else out}")
    for name, msg in errors.items():
        print(f"  FAIL {name}: {msg}")
    if identity["git_dirty"]:
        print("  note: the working tree has uncommitted changes (recorded in identity.json)")
    return 0 if v["result"] == "PASS" else 1


if __name__ == "__main__":
    sys.exit(main())
