#!/usr/bin/env python3
"""Isolated test of the SOPS + age decryption path.

Implements docs/security/sops-age.md section 7, steps 2 to 4 (unit,
integration-in-isolation, adversarial). It touches no cluster: everything runs
in throwaway Docker containers against throwaway age keys generated into a
temporary directory that is deleted on exit. It does NOT prove the Argo CD
argocd-cmp-server wiring; that needs the isolated Argo CD in step 3 of the spec.

What it does prove: the exact command the shape-B plugin will run
(`kustomize build --enable-alpha-plugins --enable-exec`) decrypts a SOPS file
inside the digest-pinned Argo CD image, as the non-root user the sidecar uses,
with a read-only root filesystem and all capabilities dropped.

Requires: Docker, network access to github.com on first run (cached after).
Exit status: 0 if every check passes, 1 otherwise.
"""
from __future__ import annotations

import argparse
import hashlib
import secrets
import shutil
import subprocess
import sys
import tarfile
import tempfile
import urllib.request
from pathlib import Path

# Pins. Sources and dates: docs/security/sops-age.md section 3.
SOPS_VERSION = "v3.13.3"
SOPS_URL = f"https://github.com/getsops/sops/releases/download/{SOPS_VERSION}/sops-{SOPS_VERSION}.linux.amd64"
# From the release's own sops-v3.13.3.checksums.txt.
SOPS_SHA256 = "e5bec3346a873ae91d871550f3e698c1aad962aff462a080e40f25fde17fef6b"

AGE_VERSION = "v1.3.2"
AGE_URL = f"https://github.com/FiloSottile/age/releases/download/{AGE_VERSION}/age-{AGE_VERSION}-linux-amd64.tar.gz"
# age publishes no checksum file. Computed 2026-09-20 on first download
# (trust on first use over TLS from the release page); the tool is used only
# to make throwaway test keys.
AGE_SHA256 = "cbe24006683f8eb669266162894b9a522a1af52f2665fbc63a4bb032ed26ac10"

# Same digest as the live argocd-repo-server pod, read from its status.
ARGOCD_IMAGE = "quay.io/argoproj/argocd@sha256:dd3f47d5a5e4da563a7a398506e892481b358a7cec50abdf320c71aa55904bfa"
KSOPS_IMAGE = "viaductoss/ksops@sha256:4def9fdd4e2f850265740ebe9592c5455d19b76891e88e602df8b52d74b95334"

# The sidecar runs as this user (Argo CD CMP docs).
SIDECAR_UID = "999"

results: list[tuple[str, bool, str]] = []


def check(name: str, ok: bool, detail: str = "") -> None:
    results.append((name, ok, detail))
    print(f"{'PASS' if ok else 'FAIL'}  {name}" + (f"  ({detail})" if detail and not ok else ""))


def download(url: str, sha256: str, dest: Path) -> None:
    if dest.exists() and hashlib.sha256(dest.read_bytes()).hexdigest() == sha256:
        return
    data = urllib.request.urlopen(url, timeout=120).read()  # noqa: S310 - fixed https URL
    got = hashlib.sha256(data).hexdigest()
    if got != sha256:
        sys.exit(f"checksum mismatch for {url}: expected {sha256}, got {got}")
    dest.write_bytes(data)


def docker(image: str, script: str, mounts: dict[Path, str], env: dict[str, str] | None = None,
           user: str | None = SIDECAR_UID, ro_root: bool = True) -> subprocess.CompletedProcess[str]:
    cmd = ["docker", "run", "--rm", "--network", "none", "--entrypoint", "sh"]
    if ro_root:
        cmd += ["--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges"]
    if user:
        cmd += ["-u", user]
    cmd += ["--tmpfs", "/tmp:rw,exec,size=256m", "-e", "HOME=/tmp"]
    for k, v in (env or {}).items():
        cmd += ["-e", f"{k}={v}"]
    for host, ctr in mounts.items():
        cmd += ["-v", f"{host}:{ctr}"]
    cmd += [image, "-c", script]
    return subprocess.run(cmd, capture_output=True, text=True, check=False)


def prepare_tools(cache_dir: Path) -> Path:
    """Download and verify sops and age into cache_dir/tools and pull both images."""
    cache_dir.mkdir(parents=True, exist_ok=True)
    tools = cache_dir / "tools"
    tools.mkdir(exist_ok=True)
    download(SOPS_URL, SOPS_SHA256, tools / "sops")
    age_tgz = cache_dir / "age.tar.gz"
    download(AGE_URL, AGE_SHA256, age_tgz)
    with tarfile.open(age_tgz) as tf:
        for member in ("age/age", "age/age-keygen"):
            (tools / Path(member).name).write_bytes(tf.extractfile(member).read())  # type: ignore[union-attr]
    for image in (ARGOCD_IMAGE, KSOPS_IMAGE):  # containers below run with --network none
        if subprocess.run(["docker", "pull", "-q", image], capture_output=True, check=False).returncode != 0:
            sys.exit(f"could not pull {image}")
    return tools


def abort(reason: str) -> int:
    print(f"\nABORT: {reason}")
    print(f"{sum(ok for _, ok, _ in results)}/{len(results)} checks passed before abort")
    return 1


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--cache-dir", type=Path, default=Path(tempfile.gettempdir()) / "veridex-sops-age-test-cache")
    ap.add_argument("--keep", action="store_true", help="keep the workspace (contains THROWAWAY keys only)")
    args = ap.parse_args()

    if shutil.which("docker") is None:
        sys.exit("docker is required")

    tools = prepare_tools(args.cache_dir)

    work = Path(tempfile.mkdtemp(prefix="veridex-sops-age-"))
    try:
        return run(work, tools)
    finally:
        if args.keep:
            print(f"workspace kept: {work}")
        else:
            shutil.rmtree(work, ignore_errors=True)


def run(work: Path, tools: Path) -> int:
    keys, repo, app, ksops_tools = work / "keys", work / "repo", work / "repo" / "app", work / "ksops-tools"
    for d in (keys, app, ksops_tools):
        d.mkdir(parents=True)

    prep = "mkdir -p /tmp/bin && cp /tools/* /tmp/bin/ && chmod +x /tmp/bin/*; export PATH=/tmp/bin:$PATH; "
    mounts = {tools: "/tools:ro", work: "/work"}

    # 1. Three throwaway identities: the two recipients and an unrelated one.
    r = docker(ARGOCD_IMAGE, prep + "for n in cluster recovery stranger; do age-keygen -o /work/keys/$n.key 2>/dev/null; done", mounts)
    check("age-keygen produces three throwaway keys", r.returncode == 0 and len(list(keys.glob("*.key"))) == 3, r.stderr[-300:])
    pub = {p.stem: next(l.split(": ", 1)[1].strip() for l in p.read_text().splitlines() if l.startswith("# public key:"))
           for p in keys.glob("*.key")}

    # 2. .sops.yaml with two recipients, encrypting only data/stringData.
    (repo / ".sops.yaml").write_text(
        "creation_rules:\n"
        "  - path_regex: '.*\\.enc\\.yaml$'\n"
        "    encrypted_regex: '^(data|stringData)$'\n"
        f"    age: '{pub['cluster']},{pub['recovery']}'\n", newline="\n")
    sentinel = "S3NT1NEL-" + secrets.token_hex(8)
    (app / "secret.enc.yaml").write_text(
        "apiVersion: v1\nkind: Secret\nmetadata:\n  name: sops-age-test\n  namespace: default\n"
        f"stringData:\n  password: {sentinel}\n", newline="\n")
    r = docker(ARGOCD_IMAGE, prep + "sops --config /work/repo/.sops.yaml --encrypt --in-place /work/repo/app/secret.enc.yaml", mounts)
    enc = (app / "secret.enc.yaml").read_text()
    check("sops encrypts using the .sops.yaml creation rule", r.returncode == 0 and "sops:" in enc, r.stderr[-300:])
    check("plaintext value is absent from the encrypted file", sentinel not in enc)
    check("Secret metadata stays readable (encrypted_regex)", "name: sops-age-test" in enc and "kind: Secret" in enc)
    check("both recipients are recorded", enc.count("recipient: age1") == 2)
    if any(not ok for _, ok, _ in results):
        return abort("setup failed; negative checks would pass vacuously")

    def decrypt(keyname: str | None, path: str = "/work/repo/app/secret.enc.yaml") -> subprocess.CompletedProcess[str]:
        env = {"SOPS_AGE_KEY_FILE": f"/work/keys/{keyname}.key"} if keyname else {}
        return docker(ARGOCD_IMAGE, prep + f"sops --decrypt {path}", mounts, env)

    # 3. Unit: each recipient decrypts; a stranger does not; nobody does not.
    check("cluster key decrypts", decrypt("cluster").stdout.count(sentinel) == 1)
    check("recovery key decrypts, independent of the cluster key", decrypt("recovery").stdout.count(sentinel) == 1)
    if any(not ok for _, ok, _ in results):
        return abort("positive decrypt failed; negative checks would pass vacuously")
    check("ADVERSARIAL: unrelated key cannot decrypt", decrypt("stranger").returncode != 0)
    check("ADVERSARIAL: no key cannot decrypt", decrypt(None).returncode != 0)

    # 4. Adversarial: tampered ciphertext must be rejected.
    tampered = enc.replace("ENC[AES256_GCM,data:", "ENC[AES256_GCM,data:A", 1)
    (app / "tampered.enc.yaml").write_text(tampered, newline="\n")
    check("ADVERSARIAL: tampered ciphertext is rejected",
          decrypt("cluster", "/work/repo/app/tampered.enc.yaml").returncode != 0)
    (app / "tampered.enc.yaml").unlink()

    # 5. Shape B generate command, in the pinned Argo CD image, as the sidecar user.
    # Same security context as the install-ksops init container in the overlay.
    r = subprocess.run(["docker", "run", "--rm", "--network", "none", "-u", SIDECAR_UID, "--read-only", "--cap-drop", "ALL",
                        "--security-opt", "no-new-privileges", "--tmpfs", "/tmp", "-v", f"{ksops_tools}:/custom-tools", KSOPS_IMAGE,
                        "/usr/local/bin/ksops", "install", "--with-kustomize", "/custom-tools"],
                       capture_output=True, text=True, check=False)
    installed = sorted(p.name for p in ksops_tools.iterdir())
    check("KSOPS installs ksops and kustomize into a volume", {"ksops", "kustomize"} <= set(installed), f"{installed} {r.stderr[-200:]}")

    (app / "ksops-generator.yaml").write_text(
        "apiVersion: viaduct.ai/v1\nkind: ksops\nmetadata:\n  name: test\n"
        "  annotations:\n    config.kubernetes.io/function: |\n      exec:\n        path: ksops\n"
        "files:\n  - ./secret.enc.yaml\n", newline="\n")
    (app / "kustomization.yaml").write_text("generators:\n  - ksops-generator.yaml\n", newline="\n")

    gen_mounts = {ksops_tools: "/ksops-tools:ro", work: "/work"}
    gen_prep = "mkdir -p /tmp/bin && cp /ksops-tools/* /tmp/bin/ && chmod +x /tmp/bin/*; export PATH=/tmp/bin:$PATH; "
    build = "kustomize build --enable-alpha-plugins --enable-exec /work/repo/app"

    def generate(keyname: str | None) -> subprocess.CompletedProcess[str]:
        env = {"SOPS_AGE_KEY_FILE": f"/work/keys/{keyname}.key"} if keyname else {}
        return docker(ARGOCD_IMAGE, gen_prep + build, gen_mounts, env)

    g = generate("cluster")
    check("generate as uid 999, read-only rootfs, no capabilities: renders the decrypted Secret",
          g.returncode == 0 and sentinel in g.stdout and "kind: Secret" in g.stdout, (g.stderr or g.stdout)[-400:])
    if not results[-1][1]:
        return abort("positive generate failed; negative checks would pass vacuously")
    check("ADVERSARIAL: generate with an unrelated key fails", generate("stranger").returncode != 0)
    check("ADVERSARIAL: generate with no key fails", generate(None).returncode != 0)
    check("ADVERSARIAL: generate never leaks plaintext when it fails",
          sentinel not in generate("stranger").stdout + generate(None).stdout)

    # Plaintext through the generator: record what KSOPS does, do not assume.
    (app / "plain.yaml").write_text(
        "apiVersion: v1\nkind: Secret\nmetadata:\n  name: plain\n  namespace: default\nstringData:\n  password: PLAINTEXT-SENTINEL\n",
        newline="\n")
    (app / "ksops-generator.yaml").write_text(
        (app / "ksops-generator.yaml").read_text().replace("./secret.enc.yaml", "./plain.yaml"), newline="\n")
    p = generate("cluster")
    check("ADVERSARIAL: KSOPS refuses a file that is not SOPS-encrypted",
          p.returncode != 0 and "PLAINTEXT-SENTINEL" not in p.stdout,
          "KSOPS passed plaintext through; the lint (spec section 7 step 1) is then the only guard")

    failed = [n for n, ok, _ in results if not ok]
    print(f"\n{len(results) - len(failed)}/{len(results)} checks passed")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
