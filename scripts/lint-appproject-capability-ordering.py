#!/usr/bin/env python3
"""Refuse a change that widens an AppProject and uses the new capability through another Application.

    python scripts/lint-appproject-capability-ordering.py --base-ref origin/main
    python scripts/lint-appproject-capability-ordering.py --base DIR --head DIR

Owner decision O11 (docs/evidence/gate-ledger.md, 2026-09-22), after the
2026-09-17 incident (docs/evidence/gates/gate-14/sync-duration-evidence-
2026-09-22.md): one Git change widened the veridex AppProject to permit
ValidatingAdmissionPolicy AND added policies of that kind through
cluster-policies. The AppProject is reconciled by `root`, a different
Application, with nothing ordering the two. cluster-policies synced first,
failed "not permitted in project", and sat in retry backoff for 310 s.

Rule: FAIL when, between the base and head trees, an AppProject gains a
capability -- a clusterResourceWhitelist or namespaceResourceWhitelist
entry, a destination, or a source repository -- AND any Application,
including the one that renders that AppProject, renders an object that
depends on the new capability.

Required instead: two staged deployments. First, the AppProject expansion
alone, merged, reconciled and verified live. Second, the dependent resource.

There is deliberately no exception mechanism. A comment, an annotation or
an ordinary cross-Application sync wave does not prove the permission is
healthy first. Allowing a same-change exception needs a reviewed change to
this check that adds an enforceable, tested orchestration mechanism.

The rendering model is lint-wave6-network-deferral.py's (best effort; it
fails closed on sources it cannot render).
"""

from __future__ import annotations

import argparse
import importlib.util
import subprocess
import sys
import tarfile
import tempfile
from io import BytesIO
from pathlib import Path

HERE = Path(__file__).resolve().parent
_spec = importlib.util.spec_from_file_location("o10", HERE / "lint-wave6-network-deferral.py")
O10 = importlib.util.module_from_spec(_spec)
assert _spec.loader
_spec.loader.exec_module(O10)

REMEDIATION = ("stage it: merge and deploy the AppProject expansion alone, verify it live "
               "(kubectl get appproject <name> -n argocd -o yaml shows the new entry and the "
               "rendering Application is Synced), then add the dependent resource in a later change")


def _group(api_version):
    return api_version.split("/")[0] if isinstance(api_version, str) and "/" in api_version else ""


def projects(root: Path):
    """name -> (AppProject doc, rendering Application name or None)."""
    out = {}
    errors = []
    for app_rel, app_name, _, file_rel, d in O10.rendered(root, errors):
        if d.get("kind") == "AppProject":
            out[(d.get("metadata") or {}).get("name")] = (d, app_name)
    return out, errors


def capabilities(project):
    spec = (project or {}).get("spec") or {}
    cl = {(e.get("group", ""), e.get("kind", "")) for e in spec.get("clusterResourceWhitelist") or []}
    ns = {(e.get("group", ""), e.get("kind", "")) for e in spec.get("namespaceResourceWhitelist") or []}
    dest = {(e.get("server"), e.get("namespace")) for e in spec.get("destinations") or []}
    repos = set(spec.get("sourceRepos") or [])
    return cl, ns, dest, repos


def _matches(entry, group, kind):
    eg, ek = entry
    return (eg in ("*", group)) and (ek in ("*", kind))


def validate(base: Path, head: Path):
    errors = []
    base_p, e1 = projects(base)
    head_p, e2 = projects(head)
    errors += e1 + e2
    head_apps = {name: doc for _, doc in O10.applications(head)
                 for name in [(doc.get("metadata") or {}).get("name")]}
    head_objs = list(O10.rendered(head, errors))

    for pname, (proj, renderer) in sorted(head_p.items(), key=lambda x: str(x[0])):
        old = capabilities(base_p.get(pname, (None, None))[0])
        new = capabilities(proj)
        added_cl, added_ns = new[0] - old[0], new[1] - old[1]
        added_dest, added_repos = new[2] - old[2], new[3] - old[3]
        if not (added_cl or added_ns or added_dest or added_repos):
            continue
        for app_rel, app_name, dest, file_rel, d in head_objs:
            # The same Application is NOT exempt (review X5). Nothing shows
            # that widening a project and using the new permission within one
            # sync is race-free (UNKNOWN; not verified against Argo CD
            # source), so it is treated exactly like the cross-Application case.
            if d.get("kind") == "AppProject":
                continue
            app = head_apps.get(app_name) or {}
            aspec = app.get("spec") or {}
            if aspec.get("project") != pname:
                continue
            kind = d.get("kind", "")
            group = _group(d.get("apiVersion"))
            ns = (d.get("metadata") or {}).get("namespace") or dest
            hits = []
            for e in added_cl:
                if _matches(e, group, kind):
                    hits.append(f"clusterResourceWhitelist {e[0] or 'core'}/{e[1]}")
            for e in added_ns:
                if _matches(e, group, kind):
                    hits.append(f"namespaceResourceWhitelist {e[0] or 'core'}/{e[1]}")
            server = (aspec.get("destination") or {}).get("server")
            for s, n in added_dest:
                if (s in ("*", server)) and (n in ("*", ns, dest)):
                    hits.append(f"destination {s} {n}")
            src = (aspec.get("source") or {}).get("repoURL")
            if src in added_repos:
                hits.append(f"sourceRepo {src}")
            for h in sorted(set(hits)):
                where = "the same Application" if app_name == renderer else f"Application {app_name}"
                errors.append(
                    f"AppProject {pname} (rendered by {renderer}) gains {h}, and {where} ({app_name}) "
                    f"renders dependent {group or 'core'}/{kind} {(d.get('metadata') or {}).get('name')} "
                    f"({file_rel}) in the same change; {REMEDIATION}"
                )
    return errors


def _tree_at(ref: str, dest: Path):
    """Extract `ref`. An all-zero SHA (a branch's first push) or an
    unreachable ref (after a force-push) is an explicit error, never a
    traceback and never a silent pass (review X9)."""
    if not ref or set(ref) == {"0"}:
        sys.exit(f"capability-ordering: base ref {ref!r} is empty or all-zero (a new branch?); pass --base-ref "
                 "with a real base such as origin/main")
    r = subprocess.run(["git", "archive", ref], capture_output=True)
    if r.returncode != 0:
        sys.exit(f"capability-ordering: cannot read base ref {ref!r} ({r.stderr.decode(errors='replace').strip()}); "
                 "fetch it or pass a reachable --base-ref")
    blob = r.stdout
    with tarfile.open(fileobj=BytesIO(blob)) as tf:
        tf.extractall(dest, filter="data")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--base-ref", help="git ref to compare against (e.g. origin/main)")
    ap.add_argument("--base", help="base tree directory (instead of --base-ref)")
    ap.add_argument("--head", default=".", help="head tree directory")
    args = ap.parse_args()
    if not (args.base or args.base_ref):
        ap.error("one of --base or --base-ref is required")
    with tempfile.TemporaryDirectory() as tmp:
        base = Path(args.base) if args.base else Path(tmp)
        if args.base_ref:
            _tree_at(args.base_ref, base)
        errors = validate(base.resolve(), Path(args.head).resolve())
    if errors:
        for e in errors:
            print(f"ERROR: {e}")
        print(f"{len(errors)} AppProject capability-ordering violation(s).")
        return 1
    print("No change both widens an AppProject and uses the new capability through another Application.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
