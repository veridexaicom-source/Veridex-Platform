#!/usr/bin/env python3
"""Create (or rotate) the SOPS-encrypted `ghcr-pull` image pull Secrets.

Owner decision 2026-09-26: our GHCR packages stay private, and only the
pods that run our images carry a pull credential (never the nodes: an
expired node-level ghcr.io credential also blocks public ghcr.io images,
VERIFIED on k3s v1.36.4+k3s1). The Secret is attached to the ServiceAccount
of each pod that runs one of our images: `gate14-data-verify` in the three
Gate 14 namespaces, `auth-service` in veridex-auth and `temporal-worker`
in veridex-workers.

    python3 scripts/new-ghcr-pull-secret.py --token-file ... --only monitoring   # one namespace

    python3 scripts/new-ghcr-pull-secret.py --token-file ~/.config/veridex/ghcr-pull-token
    python3 scripts/new-ghcr-pull-secret.py --token-file ... --rotate   # replace existing files

The token must be a classic personal access token with read:packages only
(docs/security/secret-register.yml, GHCR_PULL_TOKEN_FILE). The plaintext
reaches sops on stdin only: it is never written to disk, never printed, and
never passed as an argument. Each output is checked to hold both age
recipients from .sops.yaml and not to contain the token. Prints file paths
only.
"""

from __future__ import annotations

import argparse
import base64
import json
import os
import re
import subprocess
import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
SECRET_NAME = "ghcr-pull"
REGISTRY = "ghcr.io"
TOKEN_RE = re.compile(r"ghp_[A-Za-z0-9]{36}")
USER_RE = re.compile(r"[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})")
TARGETS = (
    ("kubernetes/platform/databases/cluster/ghcr-pull.enc.yaml", "veridex-database"),
    ("kubernetes/platform/messaging/nats/ghcr-pull.enc.yaml", "veridex-messaging"),
    ("kubernetes/platform/cache/redis/ghcr-pull.enc.yaml", "veridex-derived"),
    # auth-service (build plan unit 51), private since the repository moved
    # to veridexaicom-source.
    ("kubernetes/applications/auth-service/ghcr-pull.enc.yaml", "veridex-auth"),
    # Temporal worker (build plan unit 66, phase T0, O21); private by owner
    # decision 2026-10-02.
    ("kubernetes/applications/temporal-workers/ghcr-pull.enc.yaml", "veridex-workers"),
)
# G14-B6 covers these namespaces; only there does the Secret carry the O10
# test-only credential class.
O10_NAMESPACES = {"cnpg-system", "veridex-database", "veridex-messaging", "veridex-derived"}


def recipients() -> set[str]:
    rules = yaml.safe_load((ROOT / ".sops.yaml").read_text(encoding="utf-8"))["creation_rules"]
    rule = next(r for r in rules if re.search(r["path_regex"], "x.enc.yaml"))
    return {a.strip() for a in rule["age"].split(",")}


def manifest(namespace: str, user: str, token: str) -> str:
    auth = base64.b64encode(f"{user}:{token}".encode()).decode()
    cfg = json.dumps({"auths": {REGISTRY: {"username": user, "password": token, "auth": auth}}}, separators=(",", ":"))
    return json.dumps({
        "apiVersion": "v1",
        "kind": "Secret",
        "metadata": {
            "name": SECRET_NAME,
            "namespace": namespace,
            # O10 / G14-B6: Git-sourced Secrets in the four covered
            # namespaces carry this class.
            **({"labels": {"veridex.io/credential-class": "test-only-O10"}} if namespace in O10_NAMESPACES else {}),
        },
        "type": "kubernetes.io/dockerconfigjson",
        "stringData": {".dockerconfigjson": cfg},
    })


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--token-file", required=True)
    ap.add_argument("--username", default="veridexaicom-source")
    ap.add_argument("--sops", default="sops", help="sops binary (3.13.x)")
    ap.add_argument("--rotate", action="store_true", help="replace existing encrypted files")
    ap.add_argument("--only", action="append", metavar="NAMESPACE",
                    help="write only this namespace's file (repeatable); default: all")
    a = ap.parse_args()
    targets = [t for t in TARGETS if not a.only or t[1] in a.only]
    if a.only and len(targets) != len(set(a.only)):
        print(f"--only: unknown namespace(s) {sorted(set(a.only) - {ns for _, ns in TARGETS})}", file=sys.stderr)
        return 1

    if not USER_RE.fullmatch(a.username):
        print("--username is not a GitHub username", file=sys.stderr)
        return 1
    token = Path(os.path.expanduser(a.token_file)).read_text(encoding="utf-8").strip()
    if not TOKEN_RE.fullmatch(token):
        print("the token file does not hold exactly one classic personal access token (ghp_...)", file=sys.stderr)
        return 1
    want = recipients()
    if len(want) != 2:
        print(f".sops.yaml names {len(want)} age recipients, expected 2", file=sys.stderr)
        return 1
    existing = [p for p, _ in targets if (ROOT / p).exists()]
    if existing and not a.rotate:
        print(f"refusing to overwrite without --rotate: {existing}", file=sys.stderr)
        return 1

    for rel, ns in targets:
        r = subprocess.run(
            [a.sops, "encrypt", "--filename-override", rel, "--input-type", "json", "--output-type", "yaml"],
            input=manifest(ns, a.username, token), capture_output=True, text=True, cwd=ROOT,
        )
        out = r.stdout
        if r.returncode != 0 or not out.strip():
            # stderr is sops' own message; it never contains stdin.
            print(f"{rel}: sops failed: {r.stderr.strip()}", file=sys.stderr)
            return 1
        if token in out or base64.b64encode(token.encode()).decode() in out:
            print(f"{rel}: encrypted output still contains the token; not written", file=sys.stderr)
            return 1
        doc = yaml.safe_load(out)
        got = {e.get("recipient") for e in (doc.get("sops") or {}).get("age") or []}
        if got != want or not all(str(v).startswith("ENC[") for v in (doc.get("stringData") or {}).values()) or not doc.get("stringData"):
            print(f"{rel}: encrypted output is not encrypted to exactly the .sops.yaml recipients; not written", file=sys.stderr)
            return 1
        (ROOT / rel).write_text(out, encoding="utf-8", newline="\n")
        print(f"wrote {rel}")
    del token
    return 0


if __name__ == "__main__":
    sys.exit(main())
