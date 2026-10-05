#!/usr/bin/env python3
"""Generate every SOPS-encrypted Secret auth-service needs in veridex-auth.

    python3 scripts/new-auth-secrets.py            # generate (refuses to overwrite)
    python3 scripts/new-auth-secrets.py --verify   # decrypt with the cluster key and
                                                   # check consistency; prints no value
    python3 scripts/new-auth-secrets.py --app-role # only the auth_app runtime-role
                                                   # Secrets (refuses to overwrite)
    python3 scripts/new-auth-secrets.py --sso-key  # only auth-sso-key, the OIDC
                                                   # client-secret key (refuses to overwrite)

Every value is random, generated in memory, and piped to sops through
.sops.yaml (both age recipients); plaintext never touches disk and is never
printed. All-or-nothing: every Secret is generated, encrypted and validated
before any file is written, and nothing is written if any output exists --
re-running cannot silently rotate a live credential. To rotate, delete the
files deliberately and re-run (then roll the consumers).

Values shared between Secrets are generated once so they agree:
  - the Postgres owner password: auth-db-owner-credentials (CNPG initdb) and
    the DATABASE_URL in auth-db-credentials;
  - the Redis ACL password: stored only as a SHA-256 hash in users.acl
    (auth-redis-users) and in plaintext only inside REDIS_URL
    (auth-redis-credentials).

Not generated: auth-smtp (needs a mail provider account) and the B2 writer
key (scripts/New-AuthCnpgB2Writer.ps1).
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import secrets
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
NS = "veridex-auth"
APP = "kubernetes/applications/auth-service"
DB = "kubernetes/platform/databases/auth"
REDIS = "kubernetes/platform/cache/auth-redis"
REDIS_USER = "auth-service"
DB_USER = "authuser"
APP_DB_USER = "auth_app"
DB_CA = "?sslmode=verify-full&sslrootcert=/etc/postgres-ca/ca.crt"

# path -> Secret name. The single source of truth for this script, the
# ksops generators and the secret register.
OUTPUTS = {
    f"{DB}/auth-db-owner-credentials.enc.yaml": "auth-db-owner-credentials",
    f"{REDIS}/auth-redis-users.enc.yaml": "auth-redis-users",
    f"{APP}/auth-db-credentials.enc.yaml": "auth-db-credentials",
    f"{APP}/auth-redis-credentials.enc.yaml": "auth-redis-credentials",
    f"{APP}/auth-audit-key.enc.yaml": "auth-audit-key",
    f"{APP}/auth-jwt-signing-key.enc.yaml": "auth-jwt-signing-key",
    f"{APP}/auth-mfa-key.enc.yaml": "auth-mfa-key",
    f"{APP}/auth-internal-service-key.enc.yaml": "auth-internal-service-key",
    f"{APP}/auth-rag-orchestrator-internal-key.enc.yaml": "auth-rag-orchestrator-internal-key",
}

# The non-owner runtime role (docs/architecture/auth-service-rls-design.md,
# phase 1). Generated on its own with --app-role, because OUTPUTS already
# exist; both Secrets share one password: the CNPG managed-role Secret and
# the runtime DATABASE_URL that phase 2 switches auth-service to.
APP_ROLE_OUTPUTS = {
    f"{DB}/auth-db-app-credentials.enc.yaml": "auth-db-app-credentials",
    f"{APP}/auth-db-app-url.enc.yaml": "auth-db-app-url",
}


# AES-256-GCM key sealing tenant OIDC client secrets in sso_providers
# (SSO_SECRET_KEY_HEX, migration 040). Generated on its own with --sso-key,
# because OUTPUTS already exist. Losing it makes every stored client secret
# unrecoverable (admins re-enter them); it is never derived from another key.
SSO_KEY_OUTPUTS = {
    f"{APP}/auth-sso-key.enc.yaml": "auth-sso-key",
}


def token() -> str:
    # 256 bits as hex: embeds in URLs and ACL lines with no quoting or
    # percent-encoding.
    return secrets.token_hex(32)


def rsa_private_key_pem() -> str:
    out = subprocess.run(
        ["openssl", "genpkey", "-algorithm", "RSA", "-pkeyopt", "rsa_keygen_bits:3072"],
        check=True, capture_output=True, text=True,
    ).stdout
    if "BEGIN PRIVATE KEY" not in out:
        raise SystemExit("openssl did not return a PEM private key")
    return out


def secret(name: str, data: dict[str, str], type_: str = "Opaque") -> dict:
    # One line on purpose: this script builds Secrets, it is not one, and
    # lint-secret-register.py treats a line holding only `kind: Secret` as a
    # Secret manifest.
    return {"apiVersion": "v1", "kind": "Secret", "type": type_,
            "metadata": {"name": name, "namespace": NS}, "stringData": data}


def build() -> dict[str, dict]:
    db_password = token()
    redis_password = token()
    redis_hash = hashlib.sha256(redis_password.encode()).hexdigest()
    return {
        f"{DB}/auth-db-owner-credentials.enc.yaml": secret(
            "auth-db-owner-credentials",
            {"username": DB_USER, "password": db_password},
            "kubernetes.io/basic-auth",
        ),
        f"{REDIS}/auth-redis-users.enc.yaml": secret(
            "auth-redis-users",
            {"users.acl": "user default off\n"
                          f"user {REDIS_USER} on #{redis_hash} ~* &* +@all -@dangerous\n"},
        ),
        f"{APP}/auth-db-credentials.enc.yaml": secret(
            "auth-db-credentials",
            {"database_url": f"postgres://{DB_USER}:{db_password}@auth-rw.{NS}.svc:5432/authdb"
                             "?sslmode=verify-full&sslrootcert=/etc/postgres-ca/ca.crt"},
        ),
        f"{APP}/auth-redis-credentials.enc.yaml": secret(
            "auth-redis-credentials",
            {"redis_url": f"rediss://{REDIS_USER}:{redis_password}@auth-redis.{NS}.svc:6379"},
        ),
        f"{APP}/auth-audit-key.enc.yaml": secret("auth-audit-key", {"hmac_key": token()}),
        f"{APP}/auth-jwt-signing-key.enc.yaml": secret(
            "auth-jwt-signing-key", {"private_key_pem": rsa_private_key_pem()}),
        f"{APP}/auth-mfa-key.enc.yaml": secret(
            "auth-mfa-key", {"encryption_key_hex": secrets.token_hex(32)}),
        f"{APP}/auth-internal-service-key.enc.yaml": secret(
            "auth-internal-service-key", {"internal_service_api_key": token()}),
        f"{APP}/auth-rag-orchestrator-internal-key.enc.yaml": secret(
            "auth-rag-orchestrator-internal-key", {"internal_service_api_key": token()}),
    }


def build_app_role() -> dict[str, dict]:
    password = token()
    return {
        f"{DB}/auth-db-app-credentials.enc.yaml": secret(
            "auth-db-app-credentials",
            {"username": APP_DB_USER, "password": password},
            "kubernetes.io/basic-auth",
        ),
        f"{APP}/auth-db-app-url.enc.yaml": secret(
            "auth-db-app-url",
            {"database_url": f"postgres://{APP_DB_USER}:{password}@auth-rw.{NS}.svc:5432/authdb{DB_CA}"},
        ),
    }


def build_sso_key() -> dict[str, dict]:
    return {
        f"{APP}/auth-sso-key.enc.yaml": secret(
            "auth-sso-key", {"encryption_key_hex": secrets.token_hex(32)}),
    }


def plaintext_values(obj: dict) -> list[str]:
    vals = []
    for v in obj["stringData"].values():
        vals.append(v)
        vals.extend(line for line in v.splitlines() if len(line) >= 16)
    return vals


def encrypt(path: str, obj: dict) -> str:
    r = subprocess.run(
        ["sops", "encrypt", "--filename-override", path, "--input-type", "json", "--output-type", "yaml"],
        input=json.dumps(obj), capture_output=True, text=True, cwd=ROOT,
    )
    if r.returncode != 0 or not r.stdout.strip():
        raise SystemExit(f"sops failed for {path}; nothing written")
    text = r.stdout
    if "ENC[" not in text or text.count("BEGIN AGE ENCRYPTED FILE") < 2:
        raise SystemExit(f"{path}: not encrypted to both age recipients; nothing written")
    for v in plaintext_values(obj):
        if v in text:
            raise SystemExit(f"{path}: plaintext survived encryption; nothing written")
    return text


def header(name: str) -> str:
    return (f"# {name} ({NS}). Generated by scripts/new-auth-secrets.py: random,\n"
            "# encrypted from memory to both age recipients. Rotate by deleting the\n"
            "# generated files deliberately and re-running (see the script docstring).\n")


def generate(outputs: dict[str, str], builder) -> None:
    for tool in ("sops", "openssl"):
        if not shutil.which(tool):
            raise SystemExit(f"required command {tool!r} is not on PATH")
    existing = [p for p in outputs if (ROOT / p).exists()]
    if existing:
        raise SystemExit("refusing to overwrite existing secrets (rotation must be deliberate): "
                         + ", ".join(existing))
    objs = builder()
    encrypted = {p: encrypt(p, o) for p, o in objs.items()}  # all validated before any write
    objs.clear()
    for p, text in encrypted.items():
        (ROOT / p).write_text(header(outputs[p]) + text, encoding="utf-8", newline="\n")
        print(f"wrote {p}")


def decrypt(path: str) -> dict:
    r = subprocess.run(["sops", "decrypt", "--output-type", "json", path],
                       capture_output=True, text=True, cwd=ROOT)
    if r.returncode != 0:
        raise SystemExit(f"cannot decrypt {path} (is SOPS_AGE_KEY_FILE the cluster key?)")
    return json.loads(r.stdout)


def verify() -> int:
    """Decrypts every output and checks the invariants. Prints only verdicts."""
    d = {OUTPUTS[p]: decrypt(p) for p in OUTPUTS}
    sd = {n: o["stringData"] for n, o in d.items()}
    checks: list[tuple[str, bool]] = []
    for n, o in d.items():
        checks.append((f"{n}: name/namespace", o["metadata"] == {"name": n, "namespace": NS}))
    owner = sd["auth-db-owner-credentials"]
    checks.append(("db owner secret is basic-auth for authuser",
                   d["auth-db-owner-credentials"]["type"] == "kubernetes.io/basic-auth"
                   and owner["username"] == DB_USER))
    url = sd["auth-db-credentials"]["database_url"]
    checks.append(("DATABASE_URL uses the owner password, verify-full and the mounted CA",
                   url.startswith(f"postgres://{DB_USER}:{owner['password']}@auth-rw.{NS}.svc:5432/authdb?")
                   and "sslmode=verify-full" in url and "sslrootcert=/etc/postgres-ca/ca.crt" in url))
    acl = sd["auth-redis-users"]["users.acl"]
    rurl = sd["auth-redis-credentials"]["redis_url"]
    prefix = f"rediss://{REDIS_USER}:"
    rpass = rurl[len(prefix):rurl.index("@")] if rurl.startswith(prefix) else ""
    checks.append(("users.acl: default user off", acl.splitlines()[0] == "user default off"))
    checks.append(("users.acl: hash matches REDIS_URL password, no plaintext password",
                   f"#{hashlib.sha256(rpass.encode()).hexdigest()}" in acl and rpass and rpass not in acl))
    checks.append(("REDIS_URL is TLS to auth-redis", rurl.endswith(f"@auth-redis.{NS}.svc:6379")))
    pem = sd["auth-jwt-signing-key"]["private_key_pem"]
    rsa = subprocess.run(["openssl", "rsa", "-check", "-noout"], input=pem,
                         capture_output=True, text=True)
    checks.append(("JWT signing key is a valid RSA private key", rsa.returncode == 0))
    bits = subprocess.run(["openssl", "rsa", "-text", "-noout"], input=pem,
                          capture_output=True, text=True).stdout
    checks.append(("JWT signing key is at least 3072 bits", "3072 bit" in bits or "4096 bit" in bits))
    mfa = sd["auth-mfa-key"]["encryption_key_hex"]
    checks.append(("MFA key is 32 bytes of hex", len(mfa) == 64 and all(c in "0123456789abcdef" for c in mfa)))
    others = [sd["auth-audit-key"]["hmac_key"], sd["auth-internal-service-key"]["internal_service_api_key"],
              sd["auth-rag-orchestrator-internal-key"]["internal_service_api_key"], owner["password"], rpass]
    checks.append(("every generated token is >= 256 bits", all(len(v) >= 64 for v in others)))
    checks.append(("every generated value is distinct", len(set(others + [mfa])) == len(others) + 1))
    if all((ROOT / p).exists() for p in APP_ROLE_OUTPUTS):
        a = {APP_ROLE_OUTPUTS[p]: decrypt(p) for p in APP_ROLE_OUTPUTS}
        for n, o in a.items():
            checks.append((f"{n}: name/namespace", o["metadata"] == {"name": n, "namespace": NS}))
        app = a["auth-db-app-credentials"]
        apw = app["stringData"]["password"]
        checks.append(("app role secret is basic-auth for auth_app",
                       app["type"] == "kubernetes.io/basic-auth" and app["stringData"]["username"] == APP_DB_USER))
        checks.append(("app DATABASE_URL uses the auth_app password, verify-full and the mounted CA",
                       a["auth-db-app-url"]["stringData"]["database_url"]
                       == f"postgres://{APP_DB_USER}:{apw}@auth-rw.{NS}.svc:5432/authdb{DB_CA}"))
        checks.append(("auth_app password is >= 256 bits and differs from every other value",
                       len(apw) >= 64 and apw not in others + [mfa]))
    if all((ROOT / p).exists() for p in SSO_KEY_OUTPUTS):
        sso = decrypt(f"{APP}/auth-sso-key.enc.yaml")
        key = sso["stringData"]["encryption_key_hex"]
        checks.append(("auth-sso-key: name/namespace", sso["metadata"] == {"name": "auth-sso-key", "namespace": NS}))
        checks.append(("SSO key is 32 bytes of hex", len(key) == 64 and all(c in "0123456789abcdef" for c in key)))
        checks.append(("SSO key differs from the MFA key and every other value", key not in others + [mfa]))
    ok = True
    for name, passed in checks:
        print(f"{'PASS' if passed else 'FAIL'}  {name}")
        ok &= bool(passed)
    return 0 if ok else 1


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    mode = ap.add_mutually_exclusive_group()
    mode.add_argument("--verify", action="store_true")
    mode.add_argument("--app-role", action="store_true",
                      help="generate only the auth_app runtime-role Secrets (APP_ROLE_OUTPUTS)")
    mode.add_argument("--sso-key", action="store_true",
                      help="generate only auth-sso-key, the OIDC client-secret key (SSO_KEY_OUTPUTS)")
    args = ap.parse_args()
    os.chdir(ROOT)
    if args.verify:
        return verify()
    if args.app_role:
        generate(APP_ROLE_OUTPUTS, build_app_role)
    elif args.sso_key:
        generate(SSO_KEY_OUTPUTS, build_sso_key)
    else:
        generate(OUTPUTS, build)
    return 0


if __name__ == "__main__":
    sys.exit(main())
