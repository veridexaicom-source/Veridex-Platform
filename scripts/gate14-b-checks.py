#!/usr/bin/env python3
"""Gate 14 O10 bound checks G14-B1, B2, B8 and B10, read-only, with one
evidence file per check.

Criteria: docs/evidence/gates/gate-14/acceptance-spec.md, "O10 bound checks".
B3-B7 are not here: B3-B5 write test data, and B6/B7 read Secrets or
databases, which the read-only identity cannot. B9's server-side dry run
needs create permission. B11 and B12 have their own records.

Uses only the daily READ-ONLY identity and refuses to run as anything else.
It never writes to the cluster.

  python scripts/gate14-b-checks.py --out docs/evidence/gates/gate-14 \\
      --p1-evidence docs/evidence/gates/gate-14/p1-evidence-manifest.yaml

Exit status: 0 when every requested check is PASS, 1 otherwise.
"""

from __future__ import annotations

import argparse
import datetime as dt
import hashlib
import importlib.util
import json
import os
import secrets
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


def _load(name: str, rel: str):
    spec = importlib.util.spec_from_file_location(name, ROOT / rel)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


es = _load("gate14_es_checks", "scripts/gate14-es-checks.py")
w6 = _load("lint_wave6", "scripts/lint-wave6-network-deferral.py")
inv = _load("lint_inventory", "scripts/lint-network-policy-api-inventory.py")

Check, run, kj = es.Check, es.run, es.kj
NS4 = es.NS4
READONLY_USER, LEDGER_UID, PLAN = es.READONLY_USER, es.LEDGER_UID, es.PLAN
B10_SCRIPT = "scripts/check-o10-argocd-config.py"
GUARD_APP = "cluster-policies"
SELF = "scripts/gate14-b-checks.py"
ALL = ("B1", "B2", "B8", "B10")


# ---------------------------------------------------------------- judges
# Pure functions over captured JSON, so tests can attack them directly.

def judge_b1(c: Check, lists: dict[str, list]) -> None:
    """lists: namespace -> items of networkpolicies + ciliumnetworkpolicies."""
    for ns in NS4:
        items = lists.get(ns)
        if items is None:
            c.clause(f"{ns}: policy list read", False, "not read")
            continue
        names = [f"{i.get('kind')}/{i['metadata']['name']}" for i in items]
        c.clause(f"{ns}: no NetworkPolicy or CiliumNetworkPolicy", not names, f"{names or 'empty'}")


def ccnp_could_match_covered(obj: dict) -> list[str]:
    """Spec entries of a live CCNP that could select a pod in the four
    namespaces, by lint-wave6-network-deferral.py's rules."""
    spec = obj.get("spec")
    # `spec: {}` is judged like any other entry (no endpointSelector, no
    # nodeSelector -> could match), not skipped (Tier 2 review, second pass).
    specs = ([spec] if spec is not None else []) + list(obj.get("specs") or [])
    bad = []
    for i, s in enumerate(specs):
        ep = s.get("endpointSelector")
        if ep is None and s.get("nodeSelector") is not None:
            continue  # host endpoints only; cannot select a pod
        if ep is None or not w6.ccnp_selector_excludes_covered(ep):
            bad.append(f"spec entry {i}: endpointSelector {json.dumps(ep, sort_keys=True)}")
    return bad


def judge_b2(c: Check, ccnps: list[dict]) -> None:
    for o in ccnps:
        bad = ccnp_could_match_covered(o)
        c.clause(f"CCNP {o['metadata']['name']} cannot select a pod in the four namespaces", not bad,
                 "; ".join(bad) or "host-only (nodeSelector, no endpointSelector) or provably excluded")
    c.clause("live CiliumClusterwideNetworkPolicy list read", True, f"{len(ccnps)} object(s)")


def steering_hits(obj: dict) -> list[str]:
    """Why a steering object might select pods in, or route to Services in,
    the four namespaces. Stricter than the spec: any mention of a covered
    namespace name anywhere in spec counts."""
    why = []
    ns = obj["metadata"].get("namespace")
    if ns in NS4:
        why.append(f"lives in {ns}")
    blob = json.dumps(obj.get("spec") or {})
    for n in NS4:
        if f'"{n}"' in blob or f"{n}." in blob or f"{n}/" in blob:
            why.append(f"spec mentions {n}")
    return why


def judge_b8(c: Check, lint_errors: list[str], cnc: list[dict], cilium_config: dict,
             steering: dict[str, list[dict] | str]) -> None:
    c.clause("every served policy-capable API is in the inventory, and covered APIs match the admission guard",
             not lint_errors, "; ".join(lint_errors) or "lint-network-policy-api-inventory.py with live api-resources: clean")
    c.clause("no CiliumNodeConfig object exists", not cnc,
             f"{[o['metadata'].get('namespace', '') + '/' + o['metadata']['name'] for o in cnc] or 'none'}")
    ep = (cilium_config.get("data") or {}).get("enable-policy")
    c.clause("kube-system/cilium-config enable-policy = default", ep == "default", f"enable-policy={ep!r}")
    for res in sorted(steering):
        v = steering[res]
        if isinstance(v, str):
            c.clause(f"steering {res}: 0 objects touching the four namespaces", False, v)
            continue
        hits = {f"{o['metadata'].get('namespace', '')}/{o['metadata']['name']}": steering_hits(o) for o in v}
        hits = {k: w for k, w in hits.items() if w}
        c.clause(f"steering {res}: 0 objects touching the four namespaces", not hits,
                 f"{len(v)} object(s) served; touching: {hits or 'none'}")


def judge_b10(c: Check, checker_rc: int, checker_out: str, app: dict) -> None:
    last = checker_out.strip().splitlines()[-1] if checker_out.strip() else ""
    c.clause(f"{B10_SCRIPT} (live captures + P1 evidence manifest) reports G14-B10: PASS",
             checker_rc == 0 and last == "G14-B10: PASS", f"exit {checker_rc}, last line {last!r}")
    st = (app.get("status") or {}).get("sync", {}).get("status")
    c.clause(f"guard Application {GUARD_APP} reports Synced", st == "Synced", f"sync.status={st!r}")
    auto = ((app.get("spec") or {}).get("syncPolicy") or {}).get("automated") or {}
    c.clause(f"{GUARD_APP} has automated sync with selfHeal: true live", auto.get("selfHeal") is True,
             f"automated={json.dumps(auto, sort_keys=True)}")


# ---------------------------------------------------------------- collectors

def b1() -> Check:
    c = Check("G14-B1", "no namespaced network policy in the four namespaces")
    lists = {}
    for ns in NS4:
        lists[ns] = kj(c, "-n", ns, "get", "networkpolicies.networking.k8s.io,ciliumnetworkpolicies.cilium.io")["items"]
    judge_b1(c, lists)
    c.limits.append("longhorn-system's seven chart NetworkPolicies are the recorded exception and are outside this check")
    return c


def b2() -> Check:
    c = Check("G14-B2", "no clusterwide policy selects pods in the four namespaces")
    judge_b2(c, kj(c, "get", "ciliumclusterwidenetworkpolicies.cilium.io")["items"])
    return c


def b8(tmp: Path) -> Check:
    c = Check("G14-B8", "served-API inventory")
    names = run(["kubectl", "api-resources", "-o", "name"], c)
    f = tmp / "api-resources.txt"
    f.write_text(names, encoding="utf-8")
    served = {n.strip() for n in names.splitlines() if n.strip()}
    lint_errors = inv.validate(ROOT, f)
    cnc = kj(c, "get", "ciliumnodeconfigs.cilium.io", "-A")["items"] if "ciliumnodeconfigs.cilium.io" in served else []
    cfg = kj(c, "-n", "kube-system", "get", "configmap", "cilium-config")
    _, entries = inv.load_inventory(ROOT, [])
    steering = {}
    for a in entries.values():
        if a["class"] != "steering":
            continue
        res = f"{a['resource']}.{a['group']}" if a["group"] else a["resource"]
        if res not in served:
            c.lines.append(f"# {res}: not served, 0 objects")
            continue
        try:
            args = ["get", res] + (["-A"] if a["scope"] == "Namespaced" else [])
            steering[res] = kj(c, *args)["items"]
        except RuntimeError as e:
            steering[res] = f"served but not readable: {e}"
    judge_b8(c, lint_errors, cnc, cfg, steering)
    c.limits.append("steering match is textual: any object in, or naming, a covered namespace counts (stricter than the spec)")
    return c


def b10(tmp: Path, p1: str) -> Check:
    c = Check("G14-B10", "Argo CD global configuration cannot suppress guard drift")
    caps = {
        "cm": ["-n", "argocd", "get", "configmap", "argocd-cm"],
        "params": ["-n", "argocd", "get", "configmap", "argocd-cmd-params-cm"],
        "guard": ["get", "validatingadmissionpolicies,validatingadmissionpolicybindings"],
        "app": ["-n", "argocd", "get", "application", GUARD_APP],
    }
    got = {k: kj(c, *v) for k, v in caps.items()}
    got["proj"] = kj(c, "-n", "argocd", "get", "appproject", got["app"]["spec"]["project"])
    for k, v in got.items():
        (tmp / f"{k}.json").write_text(json.dumps(v), encoding="utf-8")
    argv = [sys.executable, B10_SCRIPT, "--argocd-cm", str(tmp / "cm.json"),
            "--argocd-cmd-params-cm", str(tmp / "params.json"), "--guard-objects", str(tmp / "guard.json"),
            "--guard-application", str(tmp / "app.json"), "--appproject", str(tmp / "proj.json"),
            "--p1-evidence", p1, "--root", "."]
    r = subprocess.run(argv, capture_output=True, text=True, cwd=ROOT)
    c.lines.append("$ python " + " ".join([B10_SCRIPT] + argv[2:]).replace(str(tmp), "<capture-dir>"))
    c.lines.append((r.stdout + (("\nstderr: " + r.stderr) if r.stderr else "")).rstrip("\n"))
    judge_b10(c, r.returncode, r.stdout, got["app"])
    c.limits.append("B10-B inputs are not supplied: they are required only for a nonzero global sync timeout, "
                    "and the checker fails closed if one is set")
    c.limits.append(f"P1 branch judged from {p1}, which restates the G14-B11 record; it is not new delivery evidence")
    return c


# ---------------------------------------------------------------- main

def header(c: Check, a, ident: str, result: str, code: int, now: dt.datetime, nonce: str) -> str:
    lim = "; ".join(c.limits) or "none identified"
    return "\n".join([
        "gate: 14", f"check: {c.cid}", f"captured_utc: {now.strftime('%Y-%m-%dT%H:%M:%SZ')}",
        f"repo_commit: {a.repo_commit}", f"plan_commit: {a.plan_commit}", f"plan_sha256: {a.plan_sha256}",
        f"target_identity: {ident}", "captured_by: agent",
        f"command: python {SELF} --out {a.out} --checks {a.checks} --p1-evidence {a.p1_evidence} "
        f"(read-only identity {READONLY_USER})",
        f"exit_status: {code}", "proof_class: live", f"result: {result}", f"limitations: {lim}", f"run_nonce: {nonce}",
        "", c.title, "", "--- clauses ---",
        *[f"{'PASS' if ok else 'FAIL'}  {n}  ({d})" for n, ok, d in c.clauses],
        "", "--- unedited output ---", *c.lines, ""])


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    ap.add_argument("--checks", default=",".join(ALL), help="comma-separated subset of B1,B2,B8,B10")
    ap.add_argument("--p1-evidence", default="docs/evidence/gates/gate-14/p1-evidence-manifest.yaml")
    a = ap.parse_args()
    os.chdir(ROOT)  # git and the B10 checker resolve paths from the repository root
    want =[x.strip().upper() for x in a.checks.split(",") if x.strip()]
    if not want or set(want) - set(ALL):
        print(f"--checks: unknown {sorted(set(want) - set(ALL))}", file=sys.stderr)
        return 1
    # Evidence names the commit it came from, so every input it reads from
    # the repository must be committed.
    inputs = [SELF, "scripts/gate14-es-checks.py", "scripts/lint-wave6-network-deferral.py",
              "scripts/lint-network-policy-api-inventory.py", B10_SCRIPT, a.p1_evidence,
              inv.INVENTORY, inv.ADMISSION]
    dirty = run(["git", "status", "--porcelain", "--", *inputs]).strip()
    if dirty:
        print(f"refusing to run: uncommitted inputs, so repo_commit would not name what ran:\n{dirty}", file=sys.stderr)
        return 1
    a.repo_commit = run(["git", "rev-parse", "HEAD"]).strip()
    a.plan_commit = run(["git", "log", "-1", "--format=%H", "--", PLAN]).strip()
    a.plan_sha256 = hashlib.sha256(subprocess.run(["git", "show", f"{a.plan_commit}:{PLAN}"],
                                                  capture_output=True, check=True).stdout).hexdigest()

    who = json.loads(run(["kubectl", "auth", "whoami", "-o", "json"]))["status"]["userInfo"]["username"]
    if who != READONLY_USER:
        print(f"refusing to run as {who}: this script uses the read-only identity only", file=sys.stderr)
        return 1
    uid = json.loads(run(["kubectl", "get", "namespace", "kube-system", "-o", "json"]))["metadata"]["uid"]
    if uid != LEDGER_UID:
        print(f"wrong cluster: {uid}", file=sys.stderr)
        return 1
    server = run(["kubectl", "config", "view", "--minify", "-o", "jsonpath={.clusters[0].cluster.server}"]).strip()
    ident = f"kube-system namespace UID {uid}; API {server}; identity {who}"

    now = dt.datetime.now(dt.timezone.utc)
    nonce = now.strftime("%Y%m%dT%H%M%SZ") + "-" + secrets.token_hex(4)
    Path(a.out).mkdir(parents=True, exist_ok=True)
    worst = 0
    with tempfile.TemporaryDirectory() as td:
        tmp = Path(td)
        builders = {"B1": b1, "B2": b2, "B8": lambda: b8(tmp), "B10": lambda: b10(tmp, a.p1_evidence)}
        for k in ALL:
            if k not in want:
                continue
            try:
                c = builders[k]()
                ok = bool(c.clauses) and all(x for _, x, _ in c.clauses)
                result = "PASS" if ok else "FAIL"
            except RuntimeError as e:  # a check that cannot reach its target is BLOCKED, never PASS
                c = Check(f"G14-{k}", "could not complete")
                c.lines.append(str(e))
                ok, result = False, "BLOCKED"
            code = 0 if ok else 1
            worst = max(worst, code)
            path = Path(a.out) / f"{c.cid.lower()}-{nonce.lower()}.txt"
            path.write_text(header(c, a, ident, result, code, now, nonce), encoding="utf-8", newline="\n")
            print(f"{c.cid} {result} -> {path}")
    return worst


if __name__ == "__main__":
    sys.exit(main())
