#!/usr/bin/env python3
"""Set one metadata label on a SOPS-encrypted Kubernetes Secret, keeping its data.

A hand edit is not possible: with this repository's .sops.yaml (no
mac_only_encrypted), the SOPS MAC covers the plaintext metadata too, so an
edited label makes the file fail to decrypt ("MAC mismatch") and KSOPS stops
rendering the owning Application (VERIFIED 2026-09-26 with a throwaway key).

    SOPS_AGE_KEY_FILE=<operator cluster key> \\
      python3 scripts/sops-set-label.py FILE.enc.yaml veridex.io/credential-class=test-only-O10

Needs the age private key (operator custody). The decrypted Secret exists only
in this process's memory and on sops' stdin: nothing plaintext is written or
printed. Before writing, it re-decrypts the new ciphertext and requires the
data/stringData values to be identical to the original, and the recipients to
equal .sops.yaml's. Prints the file name and the label only.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import subprocess
import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
LABEL_RE = re.compile(r"^([a-z0-9.-]+/)?[A-Za-z0-9._-]{1,63}=[A-Za-z0-9._-]{0,63}$")


def sops(binary: str, args: list[str], stdin: str | None = None) -> str:
    r = subprocess.run([binary, *args], input=stdin, capture_output=True, text=True, cwd=ROOT)
    if r.returncode != 0:
        # sops' own message; it never echoes stdin or decrypted values.
        raise SystemExit(f"sops {args[0]} failed: {r.stderr.strip()[:300]}")
    return r.stdout


def data_digest(doc: dict) -> str:
    vals = {k: doc.get(k) for k in ("data", "stringData") if doc.get(k) is not None}
    return hashlib.sha256(json.dumps(vals, sort_keys=True).encode()).hexdigest()


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("file")
    ap.add_argument("label", help="key=value")
    ap.add_argument("--sops", default="sops")
    a = ap.parse_args()
    if not LABEL_RE.match(a.label):
        print("label must be key=value with Kubernetes label syntax", file=sys.stderr)
        return 1
    key, value = a.label.split("=", 1)
    path = (ROOT / a.file).resolve()
    rel = path.relative_to(ROOT).as_posix()
    if not rel.endswith(".enc.yaml"):
        print("only *.enc.yaml files", file=sys.stderr)
        return 1

    rules = yaml.safe_load((ROOT / ".sops.yaml").read_text(encoding="utf-8"))["creation_rules"]
    want = {x.strip() for x in next(r for r in rules if re.search(r["path_regex"], rel))["age"].split(",")}

    doc = json.loads(sops(a.sops, ["decrypt", "--output-type", "json", rel]))
    if doc.get("kind") != "Secret":
        print("not a Secret", file=sys.stderr)
        return 1
    before = data_digest(doc)
    labels = doc.setdefault("metadata", {}).setdefault("labels", {})
    if labels.get(key) == value:
        print(f"{rel}: already labelled {a.label}; unchanged")
        return 0
    labels[key] = value

    out = sops(a.sops, ["encrypt", "--filename-override", rel, "--input-type", "json", "--output-type", "yaml"],
               stdin=json.dumps(doc))
    tmp_doc = yaml.safe_load(out)
    got = {e.get("recipient") for e in (tmp_doc.get("sops") or {}).get("age") or []}
    if got != want:
        print(f"{rel}: new ciphertext recipients differ from .sops.yaml; not written", file=sys.stderr)
        return 1
    if (tmp_doc.get("metadata") or {}).get("labels", {}).get(key) != value:
        print(f"{rel}: label missing from new ciphertext; not written", file=sys.stderr)
        return 1
    original = path.read_text(encoding="utf-8")
    path.write_text(out, encoding="utf-8", newline="\n")
    after_doc = json.loads(sops(a.sops, ["decrypt", "--output-type", "json", rel]))
    if data_digest(after_doc) != before:
        path.write_text(original, encoding="utf-8", newline="\n")
        print(f"{rel}: secret values changed in the round trip; original restored", file=sys.stderr)
        return 1
    print(f"{rel}: labelled {a.label}; secret values unchanged (verified by decrypting the new file)")
    del doc, after_doc
    return 0


if __name__ == "__main__":
    sys.exit(main())
