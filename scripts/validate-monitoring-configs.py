#!/usr/bin/env python3
"""Parse the vmalert rules and vmagent scrape config with the real binaries.

Static YAML validation cannot tell a valid PromQL expression from a typo --
`yaml.safe_load` is perfectly happy with `sum by (((up`. The consequence is
not a broken alert; it is NO alerts: vmalert refuses to start on a rule file
it cannot parse, so one bad expression silently takes every alert in this
repository with it, and the cluster looks quiet because nothing is watching.

So this runs the actual vmalert and vmagent binaries in dry-run mode over the
actual ConfigMap contents, at the image digests the Deployments pin -- the
validator therefore tracks the deployed version automatically instead of
drifting away from it.

Requires Docker. Skipping is not an option: if Docker is unavailable this
exits non-zero rather than passing, because "could not check" and "checked
and fine" must not look the same.

Alertmanager is checked the same way with the pinned image's amtool, plus a
route test proving the Watchdog heartbeat cannot fall through to paging.

Alert rules are also unit-tested: every tests/vmalert/*.test.yml runs with
vmalert-tool from the same VictoriaMetrics release as the pinned vmalert, over
the extracted rules. Parsing proves an expression is valid; the tests prove it
fires, and stays quiet, when it should.

  --self-test  after a clean pass, corrupt copies of the Alertmanager config
               and the rules and require exactly those checks to reject them,
               proving the check can actually fail.
"""

from __future__ import annotations

import argparse
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

import yaml

MONITORING_DIR = "kubernetes/infrastructure/monitoring"

# (manifest, container name, ConfigMap key, dry-run argv)
TARGETS = (
    (
        "alertmanager-deployment.yaml",
        "alertmanager",
        "alertmanager.yml",
        ["amtool", "check-config", "/cfg/alertmanager.yml"],
    ),
    # The heartbeat must terminate at its own receiver; if it ever fell
    # through to a severity route it would page every five minutes.
    (
        "alertmanager-deployment.yaml",
        "alertmanager",
        "alertmanager.yml",
        [
            "amtool", "config", "routes", "test",
            "--config.file=/cfg/alertmanager.yml",
            "--verify.receivers=heartbeat-audit",
            "alertname=Watchdog", "severity=P3",
        ],
    ),
    (
        "vmalert-deployment.yaml",
        "vmalert",
        "rules.yml",
        ["-rule=/cfg/rules.yml", "-datasource.url=http://127.0.0.1:8428", "-dryRun"],
    ),
    (
        "vmagent-deployment.yaml",
        "vmagent",
        "scrape.yml",
        ["-promscrape.config=/cfg/scrape.yml", "-promscrape.config.dryRun"],
    ),
)


def docs(path: Path):
    return [d for d in yaml.safe_load_all(path.read_text(encoding="utf-8")) if d]


def pinned_image(path: Path, container: str) -> str:
    """The image the Deployment pins for that container, digest included."""
    for doc in docs(path):
        if doc.get("kind") != "Deployment":
            continue
        for candidate in doc["spec"]["template"]["spec"].get("containers", []):
            if candidate.get("name") == container:
                return candidate["image"]
    raise ValueError(f"{path.name}: no container named {container}")


def config_text(path: Path, key: str) -> str:
    for doc in docs(path):
        if doc.get("kind") == "ConfigMap" and key in (doc.get("data") or {}):
            return doc["data"][key]
    raise ValueError(f"{path.name}: no ConfigMap holds {key}")


def run_dry_run(image: str, workdir: Path, args: list[str]) -> tuple[int, str]:
    command = ["docker", "run", "--rm", "-v", f"{workdir}:/cfg"]
    if args and args[0] == "amtool":
        command.extend(["--entrypoint", "/bin/amtool", image, *args[1:]])
    else:
        command.extend([image, *args])
    proc = subprocess.run(
        command,
        capture_output=True,
        text=True,
    )
    return proc.returncode, proc.stdout + proc.stderr


CORRUPTED_KEYS = {"alertmanager.yml", "rules.yml"}

# vmalert-tool from the same release as vmalert-deployment.yaml's pinned
# vmalert, so rule tests evaluate with the deployed engine. Bump both
# together; rule_test_errors refuses a version mismatch.
VMALERT_TOOL_IMAGE = (
    "victoriametrics/vmalert-tool:v1.152.0@sha256:"
    "10d65d4abc8e13460f8143b1c22f3d3bf654858b91b705a5d8779cfd1ae51f93"
)
RULE_TESTS_DIR = "tests/vmalert"


def image_tag(image: str) -> str:
    return image.split("@", 1)[0].rsplit(":", 1)[-1]


def rule_test_errors(root: Path, workdir: Path) -> list[tuple[str, str]]:
    """Run every rule unit test against workdir/rules.yml (already written)."""
    vmalert = pinned_image(root / MONITORING_DIR / "vmalert-deployment.yaml", "vmalert")
    if image_tag(vmalert) != image_tag(VMALERT_TOOL_IMAGE):
        return [("rule-tests", f"vmalert-tool {image_tag(VMALERT_TOOL_IMAGE)} does not match "
                               f"the pinned vmalert {image_tag(vmalert)}; bump VMALERT_TOOL_IMAGE")]
    tests = sorted((root / RULE_TESTS_DIR).glob("*.test.yml"))
    if not tests:
        return [("rule-tests", f"no rule tests found under {RULE_TESTS_DIR}")]
    errors = []
    for test in tests:
        fixture = workdir / test.name
        fixture.write_text(test.read_text(encoding="utf-8"), encoding="utf-8")
        fixture.chmod(0o644)
        code, output = run_dry_run(VMALERT_TOOL_IMAGE, workdir, ["unittest", f"--files=/cfg/{test.name}"])
        if code != 0:
            tail = "\n".join(output.strip().splitlines()[-12:])
            errors.append(("rule-tests", f"{RULE_TESTS_DIR}/{test.name} failed:\n{tail}"))
    return errors


def validate(root: Path, corrupt: bool = False) -> list[tuple[str, str]]:
    """(ConfigMap key, message) for every target whose binary rejected it."""
    errors = []
    directory = root / MONITORING_DIR
    with tempfile.TemporaryDirectory(prefix="monitoring-configs-") as tmp:
        workdir = Path(tmp).resolve()
        # Alertmanager's pinned image runs as an unprivileged user. Linux CI
        # creates TemporaryDirectory as 0700, so bind-mounted fixtures would
        # otherwise be unreadable even though Docker Desktop permits them.
        workdir.chmod(0o755)
        for manifest, container, key, args in TARGETS:
            path = directory / manifest
            text = config_text(path, key)
            if corrupt and key == "alertmanager.yml":
                text = text.replace("route:\n", "route: [malformed\n", 1)
            elif corrupt and key == "rules.yml":
                parsed = yaml.safe_load(text)
                parsed["groups"].append(
                    {
                        "name": "self-test",
                        "rules": [{"alert": "SelfTest", "expr": "sum by (((up"}],
                    }
                )
                text = yaml.safe_dump(parsed)
            fixture = workdir / key
            fixture.write_text(text, encoding="utf-8")
            fixture.chmod(0o644)
            code, output = run_dry_run(pinned_image(path, container), workdir, args)
            if code != 0:
                tail = "\n".join(output.strip().splitlines()[-3:])
                errors.append((key, f"{manifest} ({key}) was rejected by {container}:\n{tail}"))
        # Rule behaviour tests need the real, valid rules (already written to
        # workdir/rules.yml above); a corrupted run has none.
        if not corrupt and not errors:
            errors.extend(rule_test_errors(root, workdir))
    return errors


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".")
    ap.add_argument("--self-test", action="store_true", help="prove the check can fail")
    args = ap.parse_args()
    root = Path(args.root).resolve()

    if shutil.which("docker") is None:
        print("ERROR: docker is not available, so the configs were NOT validated.")
        return 1

    try:
        errors = validate(root)
    except (ValueError, OSError) as exc:
        print(f"ERROR: {exc}")
        return 1
    if errors:
        for _, error in errors:
            print(f"ERROR: {error}")
        return 1

    if args.self_test:
        # The clean run above passed, so a rejection now can only come from
        # the corruption -- not from a failed image pull or unrelated config.
        # Every target reading a corrupted key must fail, and nothing else.
        errors = validate(root, corrupt=True)
        rejected = [key for key, _ in errors]
        expected = [t[2] for t in TARGETS if t[2] in CORRUPTED_KEYS]
        if sorted(rejected) == sorted(expected):
            print("self-test: malformed Alertmanager and PromQL fixtures were rejected.")
            return 0
        print(
            "ERROR: self-test: expected rejections for "
            f"{sorted(expected)}, got {sorted(rejected)} -- this check proves nothing."
        )
        return 1
    tests = len(list((root / RULE_TESTS_DIR).glob("*.test.yml")))
    print(f"monitoring configs: {len(TARGETS)} checks and {tests} rule test file(s) passed on the pinned binaries.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
