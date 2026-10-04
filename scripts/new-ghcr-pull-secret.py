#!/usr/bin/env python3
"""Create (or rotate) the SOPS-encrypted `ghcr-pull` image pull Secrets.

Owner decision 2026-09-26: our GHCR packages stay private, and only the
pods that run our images carry a pull credential (never the nodes: an
expired node-level ghcr.io credential also blocks public ghcr.io images,
VERIFIED on k3s v1.36.4+k3s1). The Secret is attached to the ServiceAccount
of each pod that runs one of our images: `gate14-data-verify` in the three
Gate 14 namespaces, `auth-service` in veridex-auth, `temporal-worker`
in veridex-workers, and `temporal-web` in veridex-messaging. That last one
is a production Secret of its own, `temporal-web-ghcr-pull`, not the NATS
test-only `ghcr-pull` beside it (client-auth plan TA-2 D11, owner decision
2026-10-04).

    python3 scripts/new-ghcr-pull-secret.py --token-file ... --only veridex-auth   # one namespace's files
    python3 scripts/new-ghcr-pull-secret.py --token-file ... --only PATH.enc.yaml  # one file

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
# G14-B6 covers these namespaces; there the Gate 14 test Secrets carry the
# O10 test-only credential class.
O10_NAMESPACES = {"cnpg-system", "veridex-database", "veridex-messaging", "veridex-derived"}
# (encrypted file, namespace, Secret name, carries the O10 test-only class)
TARGETS = (
    ("kubernetes/platform/databases/cluster/ghcr-pull.enc.yaml", "veridex-database", SECRET_NAME, True),
    ("kubernetes/platform/messaging/nats/ghcr-pull.enc.yaml", "veridex-messaging", SECRET_NAME, True),
    ("kubernetes/platform/cache/redis/ghcr-pull.enc.yaml", "veridex-derived", SECRET_NAME, True),
    # auth-service (build plan unit 51), private since the repository moved
    # to veridexaicom-source.
    ("kubernetes/applications/auth-service/ghcr-pull.enc.yaml", "veridex-auth", SECRET_NAME, False),
    # Temporal worker (build plan unit 66, phase T0, O21); private by owner
    # decision 2026-10-02.
    ("kubernetes/applications/temporal-workers/ghcr-pull.enc.yaml", "veridex-workers", SECRET_NAME, False),
    # The Temporal web UI's token proxy (client-auth plan TA-2 D11). A
    # production credential in an O10 namespace, so it carries no test-only
    # class and has its own name: ghcr-pull there is the NATS test Secret.
    ("kubernetes/platform/workflow/temporal/web-ghcr-pull/temporal-web-ghcr-pull.enc.yaml",
     "veridex-messaging", "temporal-web-ghcr-pull", False),
)


def recipients() -> set[str]:
    rules = yaml.safe_load((ROOT / ".sops.yaml").read_text(encoding="utf-8"))["creation_rules"]
    rule = next(r for r in rules if re.search(r["path_regex"], "x.enc.yaml"))
    return {a.strip() for a in rule["age"].split(",")}


def manifest(namespace: str, user: str, token: str, name: str = SECRET_NAME, test_only: bool | None = None) -> str:
    if test_only is None:
        test_only = namespace in O10_NAMESPACES
    auth = base64.b64encode(f"{user}:{token}".encode()).decode()
    cfg = json.dumps({"auths": {REGISTRY: {"username": user, "password": token, "auth": auth}}}, separators=(",", ":"))
    return json.dumps({
        "apiVersion": "v1",
        "kind": "Secret",
        "metadata": {
            "name": name,
            "namespace": namespace,
            # O10 / G14-B6: the Gate 14 test Secrets in the four covered
            # namespaces carry this class.
            **({"labels": {"veridex.io/credential-class": "test-only-O10"}} if test_only else {}),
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
    ap.add_argument("--only", action="append", metavar="NAMESPACE|PATH",
                    help="write only this namespace's files, or this one file (repeatable); default: all")
    a = ap.parse_args()
    only = set(a.only or ())
    unknown = sorted(o for o in only if not any(o in (t[0], t[1]) for t in TARGETS))
    if unknown:
        print(f"--only: unknown namespace(s) or file(s) {unknown}", file=sys.stderr)
        return 1
    targets = [t for t in TARGETS if not only or t[0] in only or t[1] in only]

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
    existing = [t[0] for t in targets if (ROOT / t[0]).exists()]
    if existing and not a.rotate:
        print(f"refusing to overwrite without --rotate: {existing}", file=sys.stderr)
        return 1

    for rel, ns, name, test_only in targets:
        r = subprocess.run(
            [a.sops, "encrypt", "--filename-override", rel, "--input-type", "json", "--output-type", "yaml"],
            input=manifest(ns, a.username, token, name, test_only), capture_output=True, text=True, cwd=ROOT,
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
