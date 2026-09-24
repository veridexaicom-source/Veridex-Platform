#!/usr/bin/env python3
"""Evaluate the Application health rule with the real, pinned Argo CD CLI.

    python3 scripts/test-argocd-app-health.py --argocd /path/to/argocd

The rule (ansible/roles/argocd-bootstrap/files/application-health.lua) is
what makes the app-of-apps root's sync waves wait for each child
Application. This runs it through `argocd admin settings resource-overrides
health`, which is Argo CD's own health code, against one Application per
state the rule has to handle, and requires the expected status for each.

The invariant under test: a wave is released (Healthy) ONLY by a child that
is Synced, Healthy and not mid-operation; every other state holds it
(Progressing); and no state fails the root's sync (Degraded).

--self-test first proves the harness can fail: with the customization left
out of argocd-cm, Argo CD reports no health for an Application, and the run
must notice that the rule was not applied.

Exit 0 only if every case matches.
"""

from __future__ import annotations

import argparse
import subprocess
import sys
import tempfile
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
LUA = ROOT / "ansible/roles/argocd-bootstrap/files/application-health.lua"
KEY = "resource.customizations.health.argoproj.io_Application"

H, P = "Healthy", "Progressing"

# (name, status block, expected status, expected message fragment)
CASES = [
    ("brand-new child, no status yet", None, P, "first reconciliation"),
    ("status without health", {"sync": {"status": "Synced"}}, P, "first reconciliation"),
    ("status without sync", {"health": {"status": "Healthy"}}, P, "first reconciliation"),
    ("clean rebuild: resources not created yet",
     {"health": {"status": "Missing"}, "sync": {"status": "OutOfSync"}}, P, "health Missing"),
    ("healthy but not yet synced (resources pre-exist)",
     {"health": {"status": "Healthy"}, "sync": {"status": "OutOfSync"}}, P, "sync OutOfSync"),
    ("synced but still starting",
     {"health": {"status": "Progressing"}, "sync": {"status": "Synced"}}, P, "health Progressing"),
    ("synced, healthy, sync operation still running",
     {"health": {"status": "Healthy"}, "sync": {"status": "Synced"}, "operationState": {"phase": "Running"}}, P, "operation running"),
    ("degraded child holds the wave, never fails the root",
     {"health": {"status": "Degraded"}, "sync": {"status": "Synced"}}, P, "health Degraded"),
    ("degraded and out of sync",
     {"health": {"status": "Degraded"}, "sync": {"status": "OutOfSync"}}, P, "health Degraded"),
    ("suspended child", {"health": {"status": "Suspended"}, "sync": {"status": "Synced"}}, P, "health Suspended"),
    ("unknown health", {"health": {"status": "Unknown"}, "sync": {"status": "Synced"}}, P, "health Unknown"),
    ("health table without a status", {"health": {}, "sync": {"status": "Synced"}}, P, "health nil"),
    ("sync status Unknown", {"health": {"status": "Healthy"}, "sync": {"status": "Unknown"}}, P, "sync Unknown"),
    ("synced and healthy, no operation recorded", {"health": {"status": "Healthy"}, "sync": {"status": "Synced"}}, H, "Synced and Healthy"),
    ("synced and healthy after a successful operation",
     {"health": {"status": "Healthy"}, "sync": {"status": "Synced"}, "operationState": {"phase": "Succeeded"}}, H, "Synced and Healthy"),
    ("synced and healthy although the last operation failed (self-heal converged since)",
     {"health": {"status": "Healthy"}, "sync": {"status": "Synced"}, "operationState": {"phase": "Failed"}}, H, "Synced and Healthy"),
]


def app(status):
    a = {"apiVersion": "argoproj.io/v1alpha1", "kind": "Application",
         "metadata": {"name": "child", "namespace": "argocd"},
         "spec": {"project": "veridex", "destination": {"server": "https://kubernetes.default.svc"},
                  "source": {"repoURL": "https://example.invalid/r.git", "path": "p"}}}
    if status is not None:
        a["status"] = status
    return a


def evaluate(argocd: str, workdir: Path, cm: dict, status) -> tuple[str, str]:
    cm_path, app_path = workdir / "argocd-cm.yaml", workdir / "app.yaml"
    cm_path.write_text(yaml.safe_dump(cm))
    app_path.write_text(yaml.safe_dump(app(status)))
    out = subprocess.run([argocd, "admin", "settings", "resource-overrides", "health", str(app_path),
                          "--argocd-cm-path", str(cm_path)], capture_output=True, text=True, timeout=120)
    if out.returncode != 0:
        raise RuntimeError(f"argocd exited {out.returncode}: {out.stderr.strip()[-500:]}")
    got_status = got_msg = ""
    for line in out.stdout.splitlines():
        if line.startswith("STATUS: "):
            got_status = line[len("STATUS: "):].strip()
        elif line.startswith("MESSAGE: "):
            got_msg = line[len("MESSAGE: "):].strip()
    return got_status, got_msg


def cm_with(lua: str | None) -> dict:
    cm = {"apiVersion": "v1", "kind": "ConfigMap", "metadata": {"name": "argocd-cm", "namespace": "argocd"}}
    if lua is not None:
        cm["data"] = {KEY: lua}
    return cm


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--argocd", required=True, help="the pinned argocd CLI")
    args = ap.parse_args()
    # Exactly what the role deploys: ansible.builtin.file strips the
    # trailing newline by default.
    lua = LUA.read_text().rstrip("\n")
    failures = []
    with tempfile.TemporaryDirectory() as d:
        work = Path(d)
        # Self-test: without the customization the rule must visibly not apply.
        st, msg = evaluate(args.argocd, work, cm_with(None), {"health": {"status": "Healthy"}, "sync": {"status": "OutOfSync"}})
        if st == P or "Waiting" in msg:
            failures.append(f"self-test: without the customization Argo CD still reported {st!r} {msg!r}; "
                            "the harness cannot tell whether the rule ran")
        else:
            print(f"ok    self-test: without the customization Argo CD reports {st or 'no health'!r}")
        for name, status, want, fragment in CASES:
            st, msg = evaluate(args.argocd, work, cm_with(lua), status)
            ok = st == want and fragment in msg
            print(f"{'ok' if ok else 'FAIL':5} {name}: {st} ({msg})")
            if not ok:
                failures.append(f"{name}: got {st!r} {msg!r}, want {want!r} with {fragment!r}")
    if failures:
        print("\n".join(["", "FAILURES:"] + failures))
        return 1
    print(f"\nall {len(CASES)} cases and the self-test passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
