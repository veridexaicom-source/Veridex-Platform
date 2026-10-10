#!/usr/bin/env python3
"""Create (or rotate) the SOPS-encrypted `route53-credentials` and `grafana-admin-credentials` Secrets (unit 15 D6).

Both Secrets exist live today and were created by hand. D6 moves them under SOPS + age so
Argo CD owns them. Owner decisions of 2026-10-10: the Route53 key is a NEW access key
(rotation), and the Grafana admin password is the EXISTING one, typed from the operator's
password manager. The live Secrets are never read.

The operator runs this in their own terminal. The values are typed or pasted at a prompt
that does not echo (never passed as an argument, never read from a file, never printed) and
reach sops on stdin only. Each output is checked to be sealed to exactly the age recipients
in .sops.yaml, to have only encrypted values, and not to contain either plaintext value or
its base64 form; if any check fails nothing is written. It prints file paths only.

    python3 scripts/new-d6-secrets.py --sops <path to sops 3.13.x> --only route53 --only grafana

Route53 needs the access key ID and secret of a NEW access key for the IAM user
veridex-cert-manager-dns01 (an IAM user may hold two keys, so the old one keeps working
until the new one is proven). Grafana needs the admin password, at least 32 characters
(letters, digits, "-" and "_"): the existing one from the operator's password manager, or a
new one if the operator chooses to rotate it.

The older scripts/New-Route53SopsSecret.ps1 encrypts to a single recipient and is not used
for D6: scripts/verify-sops-age.py requires every input to be sealed to both recipients.
"""
from __future__ import annotations

import argparse
import base64
import getpass
import json
import re
import subprocess
import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
ACCESS_KEY_ID = re.compile(r"AKIA[A-Z0-9]{16}")
SECRET_ACCESS_KEY = re.compile(r"[A-Za-z0-9/+]{40}")
GRAFANA_PASSWORD = re.compile(r"[A-Za-z0-9_-]{32,128}")
# name -> (encrypted file, namespace, Secret name, ((key, prompt, pattern), ...))
TARGETS = {
    "route53": (
        "kubernetes/infrastructure/cert-manager-credentials/route53-credentials.enc.yaml",
        "cert-manager",
        "route53-credentials",
        (
            ("access-key-id", "AWS access key ID of the NEW key (AKIA...): ", ACCESS_KEY_ID),
            ("secret-access-key", "AWS secret access key of the NEW key (40 characters): ", SECRET_ACCESS_KEY),
        ),
    ),
    "grafana": (
        "kubernetes/infrastructure/monitoring/grafana-admin-credentials.enc.yaml",
        "monitoring",
        "grafana-admin-credentials",
        (("admin-password", "Grafana admin password (at least 32 characters; letters, digits, - and _): ", GRAFANA_PASSWORD),),
    ),
}


def recipients() -> set[str]:
    rules = yaml.safe_load((ROOT / ".sops.yaml").read_text(encoding="utf-8"))["creation_rules"]
    rule = next(r for r in rules if re.search(r["path_regex"], "x.enc.yaml"))
    return {a.strip() for a in rule["age"].split(",")}


def manifest(namespace: str, name: str, values: dict[str, str]) -> str:
    return json.dumps({
        "apiVersion": "v1",
        "kind": "Secret",
        "metadata": {"name": name, "namespace": namespace},
        "type": "Opaque",
        "stringData": values,
    })


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--sops", default="sops", help="sops binary (3.13.x)")
    ap.add_argument("--rotate", action="store_true", help="replace existing encrypted files")
    ap.add_argument("--only", action="append", choices=sorted(TARGETS), help="write only this Secret (repeatable); default: both")
    a = ap.parse_args()
    names = list(dict.fromkeys(a.only or TARGETS))

    if not sys.stdin.isatty():
        print("refusing to run without a terminal: the values must be typed or pasted at a prompt that does not echo", file=sys.stderr)
        return 1
    want = recipients()
    if len(want) != 2:
        print(f".sops.yaml names {len(want)} age recipients, expected 2", file=sys.stderr)
        return 1
    existing = [TARGETS[n][0] for n in names if (ROOT / TARGETS[n][0]).exists()]
    if existing and not a.rotate:
        print(f"refusing to overwrite without --rotate: {existing}", file=sys.stderr)
        return 1

    for n in names:
        rel, namespace, secret_name, fields = TARGETS[n]
        values: dict[str, str] = {}
        for key, prompt, pattern in fields:
            value = getpass.getpass(prompt).strip()
            if not pattern.fullmatch(value):
                print(f"{n}: the value for {key} does not have the expected shape; nothing written for {n}", file=sys.stderr)
                return 1
            values[key] = value
        r = subprocess.run(
            [a.sops, "encrypt", "--filename-override", rel, "--input-type", "json", "--output-type", "yaml"],
            input=manifest(namespace, secret_name, values), capture_output=True, text=True, cwd=ROOT,
        )
        out = r.stdout
        if r.returncode != 0 or not out.strip():
            # stderr is sops' own message; it never contains stdin.
            print(f"{rel}: sops failed: {r.stderr.strip()}", file=sys.stderr)
            return 1
        if any(v in out or base64.b64encode(v.encode()).decode() in out for v in values.values()):
            print(f"{rel}: encrypted output still contains a plaintext value; not written", file=sys.stderr)
            return 1
        doc = yaml.safe_load(out)
        got = {e.get("recipient") for e in (doc.get("sops") or {}).get("age") or []}
        string_data = doc.get("stringData") or {}
        if (got != want or set(string_data) != set(values) or not all(str(v).startswith("ENC[") for v in string_data.values())
                or doc.get("kind") != "Secret" or (doc.get("metadata") or {}).get("namespace") != namespace):
            print(f"{rel}: encrypted output is not a Secret sealed to exactly the .sops.yaml recipients with encrypted values only; not written", file=sys.stderr)
            return 1
        path = ROOT / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(out, encoding="utf-8", newline="\n")
        print(f"wrote {rel}")
        values.clear()
    return 0


if __name__ == "__main__":
    sys.exit(main())
