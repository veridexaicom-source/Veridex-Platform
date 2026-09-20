#!/usr/bin/env python3
"""Static checks for the Argo CD ksops sidecar overlay.

Renders ansible/roles/argocd-bootstrap/templates/ksops-*.j2 with dummy values
and asserts the security properties docs/security/sops-age.md section 4.3
(shape B) depends on. Static inspection only: it proves what the manifest
says, never that a live pod behaves that way (CLAUDE.md section 1).

    python3 scripts/lint-ksops-overlay.py              # check
    python3 scripts/lint-ksops-overlay.py --self-test  # prove each check can fail

Needs pyyaml and jinja2 (jinja2 ships with ansible; pip install jinja2 elsewhere).
"""
from __future__ import annotations

import copy
import json
import re
import sys
from pathlib import Path

import jinja2
import yaml

ROOT = Path(__file__).resolve().parent.parent
ROLE = ROOT / "ansible/roles/argocd-bootstrap"
DIGEST = re.compile(r"@sha256:[0-9a-f]{64}$")
# Deliberately not key-shaped: the secret scan rejects anything that looks like a real key.
DUMMY_KEY = "placeholder-key-file-content\n"


def render_texts(age_key: str) -> tuple[dict, str, str]:
    """Render the role's templates as Ansible would: (defaults context, key Secret text, overlay text)."""
    defaults = yaml.safe_load((ROLE / "defaults/main.yml").read_text(encoding="utf-8"))
    ctx = {k: v for k, v in defaults.items() if isinstance(v, (bool, int)) or (isinstance(v, str) and "{{" not in v)}
    ctx.update(argocd_namespace=defaults["argocd_namespace"], argocd_ksops_age_key=age_key)
    env = jinja2.Environment(loader=jinja2.FileSystemLoader(ROLE / "templates"), undefined=jinja2.StrictUndefined)
    env.filters["to_json"] = json.dumps  # Ansible provides this filter
    return (ctx, env.get_template("ksops-age-key-secret.yaml.j2").render(ctx),
            env.get_template("ksops-repo-server-overlay.yaml.j2").render(ctx))


def render_rollback() -> str:
    ctx, _, _ = render_texts(DUMMY_KEY)
    env = jinja2.Environment(loader=jinja2.FileSystemLoader(ROLE / "templates"), undefined=jinja2.StrictUndefined)
    return env.get_template("ksops-repo-server-rollback.yaml.j2").render(ctx)


def render() -> tuple[dict, list[dict], dict]:
    ctx, secret_text, overlay_text = render_texts(DUMMY_KEY)
    return ctx, list(yaml.safe_load_all(overlay_text)), yaml.safe_load(secret_text)


def find(docs: list[dict], kind: str) -> dict:
    return next(d for d in docs if d.get("kind") == kind)


def checks(ctx: dict, docs: list[dict], secret: dict, tasks: list[dict]) -> list[tuple[str, bool]]:
    dep, cm = find(docs, "Deployment"), find(docs, "ConfigMap")
    spec = dep["spec"]["template"]["spec"]
    conts, inits = spec.get("containers", []), spec.get("initContainers", [])
    sidecar = next((c for c in conts if c["name"] == "ksops"), {})
    installer = next((c for c in inits if c["name"] == "install-ksops"), {})
    key_vol = next((v["name"] for v in spec.get("volumes", []) if v.get("secret", {}).get("secretName") == ctx["argocd_ksops_age_secret_name"]), None)
    mounts = [(c["name"], m["name"]) for c in conts + inits for m in c.get("volumeMounts", [])]
    plugin = yaml.safe_load(cm["data"]["plugin.yaml"])
    block = next((t for t in tasks if t.get("name", "").startswith("Install SOPS + age decryption")), {})

    def hardened(c: dict) -> bool:
        s = c.get("securityContext", {})
        return (s.get("runAsNonRoot") is True and s.get("readOnlyRootFilesystem") is True
                and s.get("allowPrivilegeEscalation") is False and s.get("capabilities", {}).get("drop") == ["ALL"]
                and s.get("seccompProfile", {}).get("type") == "RuntimeDefault" and not s.get("privileged"))

    all_text = yaml.dump(docs)
    return [
        ("age key volume exists and is a Secret volume", key_vol is not None),
        ("age key is mounted in the ksops sidecar only", key_vol is not None and [m for m in mounts if m[1] == key_vol] == [("ksops", key_vol)]),
        ("overlay never defines the main argocd-repo-server container", all(c["name"] != "argocd-repo-server" for c in conts)),
        ("overlay does not modify argocd-cm (no global exec plugins)", all(d.get("metadata", {}).get("name") != "argocd-cm" for d in docs)
            and "kustomize.buildOptions" not in all_text),
        ("sidecar and installer are hardened (non-root, RO rootfs, drop ALL, no escalation, seccomp)", hardened(sidecar) and hardened(installer)),
        ("every image is pinned by digest", all(DIGEST.search(c.get("image", "")) for c in (sidecar, installer))),
        ("plugin has no discover block (opt-in only)", "discover" not in plugin["spec"]),
        ("exec plugins are enabled only inside the plugin command", any("--enable-exec" in a for a in plugin["spec"]["generate"]["args"])),
        ("sidecar reads the key from a file, not an env value", any(e.get("name") == "SOPS_AGE_KEY_FILE" and "value" in e for e in sidecar.get("env", []))
            and not any(e.get("name", "").startswith("SOPS_AGE_KEY") and e.get("name") != "SOPS_AGE_KEY_FILE" for e in sidecar.get("env", []))),
        ("no private key material appears in the overlay", "AGE-SECRET-KEY" not in all_text),
        ("Secret carries the key under keys.txt and nothing else", list(secret["stringData"]) == ["keys.txt"] and secret["stringData"]["keys.txt"] == DUMMY_KEY),
        ("the feature is off by default", ctx["argocd_ksops_enabled"] is False),
        ("tasks are gated on argocd_ksops_enabled", any("argocd_ksops_enabled" in str(w) for w in [block.get("when")])),
        ("tasks that handle the key use no_log", all(t.get("no_log") is True for t in block.get("block", []) if "age" in t.get("name", "").lower() and "Remove" not in t["name"] and "Wait" not in t["name"])),
        ("rendered key file is removed in an always block", any(t.get("ansible.builtin.file", {}).get("state") == "absent" for t in block.get("always", []))),
        ("overlay is applied under a dedicated field manager without --force-conflicts",
         any("--field-manager=" in t.get("ansible.builtin.command", {}).get("cmd", "") and "--force-conflicts" not in t["ansible.builtin.command"]["cmd"]
             for t in block.get("block", []) if "overlay" in t.get("name", "").lower() and t.get("ansible.builtin.command"))),
        ("image digests match the ones scripts/test-sops-age.py tests", digests_match(ctx)),
    ]


def digests_match(ctx: dict) -> bool:
    src = (ROOT / "scripts/test-sops-age.py").read_text(encoding="utf-8")
    argocd = re.search(r'ARGOCD_IMAGE = "([^"]+)"', src)
    ksops = re.search(r'KSOPS_IMAGE = "([^"]+)"', src)
    return bool(argocd and ksops and argocd.group(1) == ctx["argocd_ksops_sidecar_image"] and ksops.group(1) == ctx["argocd_ksops_image"])


def load_tasks() -> list[dict]:
    return yaml.safe_load((ROLE / "tasks/main.yml").read_text(encoding="utf-8"))


def report(results: list[tuple[str, bool]]) -> int:
    for name, ok in results:
        print(f"{'PASS' if ok else 'FAIL'}  {name}")
    bad = [n for n, ok in results if not ok]
    print(f"\n{len(results) - len(bad)}/{len(results)} checks passed")
    return 1 if bad else 0


def self_test() -> int:
    """Each mutation breaks exactly the property a check guards; the check must fail."""
    ctx, docs, secret = render()
    tasks = load_tasks()
    if report_quiet(checks(ctx, docs, secret, tasks)):
        print("baseline does not pass; fix that first")
        return 1

    def mutate(fn) -> list[tuple[str, bool]]:
        d, s = copy.deepcopy(docs), copy.deepcopy(secret)
        fn(d, s)
        return checks(ctx, d, s, tasks)

    def mount_key_in_main(d, _s):
        dep = find(d, "Deployment")["spec"]["template"]["spec"]
        dep["containers"].append({"name": "argocd-repo-server", "volumeMounts": [{"name": "ksops-age-key", "mountPath": "/age"}]})

    def privileged(d, _s):
        find(d, "Deployment")["spec"]["template"]["spec"]["containers"][0]["securityContext"]["privileged"] = True

    def tag_image(d, _s):
        find(d, "Deployment")["spec"]["template"]["spec"]["containers"][0]["image"] = "quay.io/argoproj/argocd:v3.5.3"

    def global_exec(d, _s):
        d.append({"apiVersion": "v1", "kind": "ConfigMap", "metadata": {"name": "argocd-cm"}, "data": {"kustomize.buildOptions": "--enable-exec"}})

    def leak_key(d, _s):
        find(d, "Deployment")["spec"]["template"]["spec"]["containers"][0]["env"].append({"name": "K", "value": "AGE-SECRET-KEY-1LEAK"})

    def add_discover(d, _s):
        cm = find(d, "ConfigMap")
        p = yaml.safe_load(cm["data"]["plugin.yaml"])
        p["spec"]["discover"] = {"fileName": "kustomization.yaml"}
        cm["data"]["plugin.yaml"] = yaml.dump(p)

    cases = {"key mounted in main container": mount_key_in_main, "privileged sidecar": privileged, "tag instead of digest": tag_image,
             "global exec plugins in argocd-cm": global_exec, "key value in env": leak_key, "auto-discover plugin": add_discover}
    missed = []
    for name, fn in cases.items():
        caught = any(not ok for _, ok in mutate(fn))
        print(f"{'CAUGHT' if caught else 'MISSED'}  mutation: {name}")
        if not caught:
            missed.append(name)
    return 1 if missed else 0


def report_quiet(results: list[tuple[str, bool]]) -> bool:
    return any(not ok for _, ok in results)


def main() -> int:
    if "--self-test" in sys.argv:
        return self_test()
    ctx, docs, secret = render()
    return report(checks(ctx, docs, secret, load_tasks()))


if __name__ == "__main__":
    sys.exit(main())
