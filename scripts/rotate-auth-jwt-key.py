#!/usr/bin/env python3
"""Rotate auth-service's JWT signing key, one GitOps step at a time.

Touches only two files:
  kubernetes/applications/auth-service/auth-jwt-signing-key.enc.yaml
  kubernetes/applications/auth-service/deployment.yaml (one pod annotation)

The Secret has a fixed name and auth-service reads it as env vars at start,
so a Secret change alone restarts nothing. Each step therefore also sets the
pod annotation `veridex.io/jwt-key-rotation`, which rolls the pods when
Argo CD syncs. Each step is its own PR, merged in order (TM-12;
docs/runbooks/temporal-authorization.md, "Rotating auth-service's signing
key"):

    python3 scripts/rotate-auth-jwt-key.py status      # kids per slot
    python3 scripts/rotate-auth-jwt-key.py prepublish  # step 1: add NEXT
    #   merge, wait for the rollout, then >= 1 minute (Temporal JWKS refresh)
    python3 scripts/rotate-auth-jwt-key.py switch      # step 2: sign with NEXT
    #   merge, wait for the rollout, then >= 15 minutes (user TOKEN_TTL)
    python3 scripts/rotate-auth-jwt-key.py retire      # step 3: drop PREVIOUS
    python3 scripts/rotate-auth-jwt-key.py repair      # blank absent slots only

A slot is never deleted, only set to "": the live Secret keeps any key that
disappears from stringData (see blank_missing).

The owner runs it: it decrypts with the owner's age key. The new private key
is made by openssl in memory and reaches sops on stdin only. It is never
written in plaintext, never printed and never an argument. The script prints
file paths and key IDs (public RFC 7638 thumbprints, the same kid
auth-service puts in the JWKS) only.

Between steps the next private key is held in the Secret as
`next_private_key_pem`. The Deployment does not read that key, so it never
reaches a pod before the switch.
"""

from __future__ import annotations

import argparse
import base64
import hashlib
import json
import re
import subprocess
import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
APP = "kubernetes/applications/auth-service"
SECRET_FILE = f"{APP}/auth-jwt-signing-key.enc.yaml"
DEPLOYMENT_FILE = f"{APP}/deployment.yaml"
SECRET_NAME = "auth-jwt-signing-key"
NAMESPACE = "veridex-auth"
MIN_BITS = 3072
ANNOTATION = "veridex.io/jwt-key-rotation"
# The pod template's last fixed annotation; the rotation annotation goes
# right after it. Exactly one match, or the script refuses.
ANCHOR = "        prometheus.io/path: /metrics\n"
ANNOTATION_RE = re.compile(r"^        veridex\.io/jwt-key-rotation: .*\n", re.M)

CUR, PREV, NEXT_PUB, NEXT_PRIV = (
    "private_key_pem", "previous_public_key_pem", "next_public_key_pem", "next_private_key_pem")
ALLOWED = {CUR, PREV, NEXT_PUB, NEXT_PRIV}


class Refused(Exception):
    """A precondition failed; nothing was written."""


# --- keys -------------------------------------------------------------------

def openssl(args: list[str], stdin: str | bytes) -> bytes:
    data = stdin.encode() if isinstance(stdin, str) else stdin
    r = subprocess.run(["openssl", *args], input=data, capture_output=True)
    if r.returncode != 0:
        # Name the command, not its input or output: both may be key material.
        raise Refused(f"openssl {args[0]} failed")
    return r.stdout


def new_private_key(bits: int) -> str:
    out = subprocess.run(
        ["openssl", "genpkey", "-algorithm", "RSA", "-pkeyopt", f"rsa_keygen_bits:{bits}"],
        capture_output=True, text=True,
    ).stdout
    if not out.startswith("-----BEGIN ") or "BEGIN PRIVATE KEY" not in out.splitlines()[0]:
        raise Refused("openssl did not return a PEM private key")
    return out


def public_pem(private_pem: str) -> str:
    return openssl(["pkey", "-pubout"], private_pem).decode()


def _der(buf: bytes, i: int) -> tuple[int, bytes, int]:
    """One DER TLV at i: (tag, value, next index)."""
    tag, n = buf[i], buf[i + 1]
    i += 2
    if n & 0x80:
        width = n & 0x7F
        n = int.from_bytes(buf[i:i + width], "big")
        i += width
    return tag, buf[i:i + n], i + n


def rsa_numbers(pem: str) -> tuple[int, int]:
    """(n, e) of an RSA public or private PEM, via SubjectPublicKeyInfo DER."""
    args = ["pkey", "-pubin"] if "BEGIN PUBLIC KEY" in pem else ["pkey", "-pubout"]
    der = openssl([*args, "-outform", "DER"], pem)
    tag, spki, _ = _der(der, 0)
    if tag != 0x30:
        raise Refused("key is not a SubjectPublicKeyInfo")
    tag, alg, i = _der(spki, 0)
    if tag != 0x30 or b"\x2a\x86\x48\x86\xf7\x0d\x01\x01\x01" not in alg:  # rsaEncryption
        raise Refused("key is not RSA")
    tag, bits, _ = _der(spki, i)
    tag, seq, _ = _der(bits[1:], 0)  # skip the unused-bits byte
    _, n, j = _der(seq, 0)
    _, e, _ = _der(seq, j)
    return int.from_bytes(n, "big"), int.from_bytes(e, "big")


def kid(pem: str) -> str:
    """RFC 7638 SHA-256 thumbprint, as jwk.AssignKeyID sets it."""
    n, e = rsa_numbers(pem)
    b64 = lambda x: base64.urlsafe_b64encode(x.to_bytes((x.bit_length() + 7) // 8, "big")).rstrip(b"=").decode()
    canonical = json.dumps({"e": b64(e), "kty": "RSA", "n": b64(n)}, separators=(",", ":"), sort_keys=True)
    return base64.urlsafe_b64encode(hashlib.sha256(canonical.encode()).digest()).rstrip(b"=").decode()


def bits_of(pem: str) -> int:
    return rsa_numbers(pem)[0].bit_length()


# --- sops -------------------------------------------------------------------

def recipients() -> set[str]:
    rules = yaml.safe_load((ROOT / ".sops.yaml").read_text(encoding="utf-8"))["creation_rules"]
    rule = next(r for r in rules if re.search(r["path_regex"], SECRET_FILE))
    return {x.strip() for x in rule["age"].split(",")}


def decrypt(sops: str) -> dict:
    r = subprocess.run([sops, "decrypt", "--output-type", "json", SECRET_FILE],
                       capture_output=True, text=True, cwd=ROOT)
    if r.returncode != 0:
        raise Refused(f"sops decrypt failed: {r.stderr.strip()}")
    doc = json.loads(r.stdout)
    md = doc.get("metadata") or {}
    if doc.get("kind") != "Secret" or md.get("name") != SECRET_NAME or md.get("namespace") != NAMESPACE:
        raise Refused(f"{SECRET_FILE} is not Secret {NAMESPACE}/{SECRET_NAME}")
    sd = doc.get("stringData")
    if not isinstance(sd, dict) or doc.get("data"):
        raise Refused(f"{SECRET_FILE} must carry stringData only")
    extra = sorted(set(sd) - ALLOWED)
    if extra:
        raise Refused(f"{SECRET_FILE} has unexpected keys {extra}")
    if not sd.get(CUR):
        raise Refused(f"{SECRET_FILE} has no {CUR}")
    # auth-service refuses a private key in a public slot (keyset.go) and
    # would not start; a public key in a private slot cannot sign.
    for key, header in ((CUR, "PRIVATE"), (NEXT_PRIV, "PRIVATE"), (PREV, "PUBLIC"), (NEXT_PUB, "PUBLIC")):
        v = sd.get(key)
        if v and not (v.startswith(f"-----BEGIN {header} KEY-----") and v.rstrip().endswith(f"-----END {header} KEY-----")):
            raise Refused(f"{key} is not a PEM {header.lower()} key")
    return doc


def encrypt(sops: str, doc: dict) -> str:
    secrets_in = [v for v in doc["stringData"].values() if v]
    r = subprocess.run(
        [sops, "encrypt", "--filename-override", SECRET_FILE, "--input-type", "json", "--output-type", "yaml"],
        input=json.dumps(doc), capture_output=True, text=True, cwd=ROOT,
    )
    out = r.stdout
    if r.returncode != 0 or not out.strip():
        raise Refused(f"sops encrypt failed: {r.stderr.strip()}")
    # No PEM body line (64 base64 characters) of any value may survive.
    for v in secrets_in:
        for line in v.splitlines():
            if len(line) >= 40 and line in out:
                raise Refused("encrypted output still contains key material; not written")
    if "PRIVATE KEY" in out or "PUBLIC KEY" in out:
        raise Refused("encrypted output still contains a PEM header; not written")
    enc = yaml.safe_load(out)
    got = {a.get("recipient") for a in (enc.get("sops") or {}).get("age") or []}
    sd = enc.get("stringData") or {}
    # sops leaves an empty value as "" (VERIFIED, sops 3.13); that reveals
    # only that the slot is unused. Every non-empty value must be encrypted.
    plain = doc["stringData"]
    if got != recipients() or set(sd) != set(plain) or not all(
            str(v).startswith("ENC[") or (v == "" and plain[k] == "") for k, v in sd.items()):
        raise Refused("encrypted output is not encrypted to exactly the .sops.yaml recipients; not written")
    return out


# --- steps ------------------------------------------------------------------

def check_pair(sd: dict) -> None:
    if not sd.get(NEXT_PUB) or not sd.get(NEXT_PRIV):
        raise Refused("no complete next key pair; run prepublish first")
    if kid(sd[NEXT_PUB]) != kid(sd[NEXT_PRIV]):
        raise Refused(f"{NEXT_PUB} is not the public half of {NEXT_PRIV}")


def prepublish(sd: dict) -> str:
    if sd.get(PREV):
        raise Refused(f"{PREV} is still set; run retire first")
    if sd.get(NEXT_PUB) or sd.get(NEXT_PRIV):
        raise Refused("a next key is already pre-published; run switch next")
    priv = new_private_key(max(MIN_BITS, bits_of(sd[CUR])))
    pub = public_pem(priv)
    if kid(pub) == kid(sd[CUR]):
        raise Refused("the new key equals the current key")
    sd[NEXT_PRIV], sd[NEXT_PUB] = priv, pub
    return f"prepublish-{kid(pub)[:12]}"


def switch(sd: dict) -> str:
    if sd.get(PREV):
        raise Refused(f"{PREV} is still set; run retire first")
    check_pair(sd)
    if bits_of(sd[NEXT_PRIV]) < MIN_BITS:
        raise Refused(f"the next key is under {MIN_BITS} bits")
    old_pub = public_pem(sd[CUR])
    sd[CUR], sd[PREV] = sd[NEXT_PRIV], old_pub
    sd[NEXT_PRIV] = sd[NEXT_PUB] = ""
    return f"switch-{kid(sd[CUR])[:12]}"


def retire(sd: dict) -> str:
    if sd.get(NEXT_PUB) or sd.get(NEXT_PRIV):
        raise Refused("a next key is pre-published; retire comes after switch")
    if not sd.get(PREV):
        raise Refused(f"{PREV} is not set; nothing to retire")
    sd[PREV] = ""
    return f"retire-{kid(sd[CUR])[:12]}"


STEPS = {"prepublish": prepublish, "switch": switch, "retire": retire}


def blank_missing(sd: dict) -> list[str]:
    """Give every slot a value, "" when unused, and return the slots added.

    Argo CD applies Secrets client-side, and Kubernetes never persists
    stringData: dropping a key from stringData leaves its old value in the
    live Secret's data. Step 2 on 2026-10-05 dropped next_public_key_pem
    that way, the stale value equalled the new signing key, and the new pods
    refused to start. An empty value overwrites the stale one, and
    auth-service treats an empty optional key as unset.
    """
    missing = sorted(ALLOWED - set(sd))
    for k in missing:
        sd[k] = ""
    return missing


def set_annotation(text: str, value: str) -> str:
    line = f'        {ANNOTATION}: "{value}"\n'
    if len(ANNOTATION_RE.findall(text)) == 1:
        return ANNOTATION_RE.sub(lambda _: line, text)
    if ANNOTATION_RE.search(text) or text.count(ANCHOR) != 1:
        raise Refused(f"{DEPLOYMENT_FILE}: pod annotation anchor not found exactly once")
    return text.replace(ANCHOR, ANCHOR + line)


def status(sd: dict) -> list[str]:
    out = [f"current  {kid(sd[CUR])}  ({bits_of(sd[CUR])} bits, signing)"]
    if sd.get(PREV):
        out.append(f"previous {kid(sd[PREV])}  (published)")
    if sd.get(NEXT_PUB):
        out.append(f"next     {kid(sd[NEXT_PUB])}  (published; private half held, not loaded)")
    return out


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    ap.add_argument("step", choices=["status", "repair", *STEPS])
    ap.add_argument("--sops", default="sops", help="sops binary (3.13.x)")
    a = ap.parse_args()
    try:
        doc = decrypt(a.sops)
        sd = doc["stringData"]
        if a.step == "status":
            print("\n".join(status(sd)))
            return 0
        missing = blank_missing(sd)
        dep = ROOT / DEPLOYMENT_FILE
        if a.step == "repair":
            # Blank the unused slots only: no key, and no annotation, changes.
            if not missing:
                print("nothing to repair: every slot is present")
                return 0
            value, new_dep = None, None
        else:
            value = STEPS[a.step](sd)
            new_dep = set_annotation(dep.read_text(encoding="utf-8"), value)
        enc = encrypt(a.sops, doc)
    except Refused as e:
        print(f"refused: {e}", file=sys.stderr)
        return 1
    # Both checks passed; write both files.
    (ROOT / SECRET_FILE).write_text(enc, encoding="utf-8", newline="\n")
    print(f"wrote {SECRET_FILE}" + (f" (blanked {', '.join(missing)})" if missing else ""))
    if new_dep is not None:
        dep.write_text(new_dep, encoding="utf-8", newline="\n")
        print(f"wrote {DEPLOYMENT_FILE} ({ANNOTATION}: {value})")
    print("\n".join(status(sd)))
    return 0


if __name__ == "__main__":
    sys.exit(main())
