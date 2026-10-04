#!/usr/bin/env python3
"""Tests for scripts/new-ghcr-pull-secret.py.

No real sops, age key or token: a fake `sops` stands in, and its behaviour is
chosen per test (honest, leaks the plaintext, wrong recipients, value left
unencrypted). The fake token only has the right shape.

    python3 -m unittest tests/test_new_ghcr_pull_secret.py
"""

from __future__ import annotations

import contextlib
import importlib.util
import io
import json
import os
import shutil
import stat
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SCRIPT = ROOT / "scripts" / "new-ghcr-pull-secret.py"
WEB_FILE = "kubernetes/platform/workflow/temporal/web-ghcr-pull/temporal-web-ghcr-pull.enc.yaml"
NATS_FILE = "kubernetes/platform/messaging/nats/ghcr-pull.enc.yaml"
FAKE_PAT = "ghp_" + "A1b2C3d4E5" * 3 + "F6g7H8"  # shape only: 36 characters after ghp_

# The fake sops reads the manifest on stdin and prints sops-shaped YAML.
# FAKE_SOPS_MODE: ok | leak | recipients | plain
FAKE_SOPS = r'''
import json, os, re, sys, yaml
doc = json.loads(sys.stdin.read())
mode = os.environ.get("FAKE_SOPS_MODE", "ok")
rules = yaml.safe_load(open(".sops.yaml", encoding="utf-8"))["creation_rules"]
rule = next(r for r in rules if re.search(r["path_regex"], "x.enc.yaml"))
recips = [a.strip() for a in rule["age"].split(",")]
if mode == "recipients":
    recips = recips[:1]
value = doc["stringData"][".dockerconfigjson"]
doc["stringData"] = {".dockerconfigjson": value if mode in ("leak", "plain") else "ENC[AES256_GCM,data:x,type:str]"}
if mode == "leak":
    doc["metadata"]["annotations"] = {"leak": value}
doc["sops"] = {"age": [{"recipient": r, "enc": "x"} for r in recips]}
print(yaml.safe_dump(doc))
'''


def load():
    spec = importlib.util.spec_from_file_location("new_ghcr_pull_secret", SCRIPT)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


class Manifests(unittest.TestCase):
    def setUp(self):
        self.mod = load()

    def test_existing_targets_unchanged(self):
        # The five targets that existed before temporal-web keep their exact
        # Secret: name ghcr-pull, test-only label only in the O10 namespaces.
        old = subprocess.run(
            ["git", "show", "43236f8:scripts/new-ghcr-pull-secret.py"],
            cwd=ROOT, capture_output=True, text=True,
        )
        if old.returncode != 0:
            self.skipTest("git history without 43236f8")
        with tempfile.TemporaryDirectory() as d:
            p = Path(d) / "old.py"
            p.write_text(old.stdout, encoding="utf-8")
            spec = importlib.util.spec_from_file_location("old_script", p)
            prev = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(prev)
        self.assertEqual(len(prev.TARGETS), 5)
        for rel, ns in prev.TARGETS:
            t = next(t for t in self.mod.TARGETS if t[0] == rel)
            self.assertEqual(
                self.mod.manifest(t[1], "u", FAKE_PAT, t[2], t[3]),
                prev.manifest(ns, "u", FAKE_PAT),
                rel,
            )

    def test_web_secret_is_production_and_named(self):
        t = next(t for t in self.mod.TARGETS if t[0] == WEB_FILE)
        doc = json.loads(self.mod.manifest(t[1], "u", FAKE_PAT, t[2], t[3]))
        self.assertEqual(doc["metadata"]["name"], "temporal-web-ghcr-pull")
        self.assertEqual(doc["metadata"]["namespace"], "veridex-messaging")
        self.assertNotIn("labels", doc["metadata"])
        self.assertEqual(doc["type"], "kubernetes.io/dockerconfigjson")

    def test_no_two_targets_share_a_secret(self):
        keys = [(t[1], t[2]) for t in self.mod.TARGETS]
        self.assertEqual(len(keys), len(set(keys)))

    def test_web_serviceaccount_uses_it(self):
        import yaml
        sa = yaml.safe_load((ROOT / "kubernetes/platform/workflow/temporal/05-web-serviceaccount.yaml").read_text(encoding="utf-8"))
        self.assertEqual(sa["imagePullSecrets"], [{"name": "temporal-web-ghcr-pull"}])


class Run(unittest.TestCase):
    """main() end to end in a scratch copy of the repository root."""

    def setUp(self):
        self.mod = load()
        self.tmp = Path(tempfile.mkdtemp())
        shutil.copy(ROOT / ".sops.yaml", self.tmp / ".sops.yaml")
        for rel, *_ in self.mod.TARGETS:
            (self.tmp / rel).parent.mkdir(parents=True, exist_ok=True)
        self.mod.ROOT = self.tmp
        fake = self.tmp / "fake_sops.py"
        fake.write_text(FAKE_SOPS, encoding="utf-8")
        if os.name == "nt":
            self.sops = self.tmp / "fake_sops.cmd"
            self.sops.write_text(f'@"{sys.executable}" "{fake}" %*\n', encoding="utf-8")
        else:
            self.sops = self.tmp / "fake_sops"
            self.sops.write_text(f'#!/bin/sh\nexec "{sys.executable}" "{fake}" "$@"\n', encoding="utf-8")
            self.sops.chmod(self.sops.stat().st_mode | stat.S_IEXEC)
        self.token_file = self.tmp / "pat"
        self.token_file.write_text(FAKE_PAT + "\n", encoding="utf-8")
        os.environ["FAKE_SOPS_MODE"] = "ok"

    def tearDown(self):
        os.environ.pop("FAKE_SOPS_MODE", None)
        shutil.rmtree(self.tmp, ignore_errors=True)

    def run_main(self, *args):
        argv = ["new-ghcr-pull-secret.py", "--token-file", str(self.token_file), "--sops", str(self.sops), *args]
        out, err = io.StringIO(), io.StringIO()
        old = sys.argv
        sys.argv = argv
        try:
            with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
                rc = self.mod.main()
        finally:
            sys.argv = old
        return rc, out.getvalue(), err.getvalue()

    def written(self):
        return sorted(str(p.relative_to(self.tmp)).replace("\\", "/") for p in self.tmp.rglob("*.enc.yaml"))

    def test_only_one_file(self):
        rc, out, _ = self.run_main("--only", WEB_FILE)
        self.assertEqual(rc, 0)
        self.assertEqual(self.written(), [WEB_FILE])
        self.assertNotIn(FAKE_PAT, out)
        import yaml
        doc = yaml.safe_load((self.tmp / WEB_FILE).read_text(encoding="utf-8"))
        self.assertEqual(doc["metadata"]["name"], "temporal-web-ghcr-pull")
        self.assertNotIn("labels", doc["metadata"])

    def test_only_namespace_selects_both_secrets_there(self):
        rc, _, _ = self.run_main("--only", "veridex-messaging")
        self.assertEqual(rc, 0)
        self.assertEqual(self.written(), sorted([NATS_FILE, WEB_FILE]))

    def test_unknown_only_refused(self):
        for bad in ("veridex-nope", "kubernetes/other.enc.yaml", WEB_FILE + "x"):
            rc, _, err = self.run_main("--only", bad)
            self.assertEqual(rc, 1, bad)
            self.assertIn("unknown", err)
            self.assertEqual(self.written(), [])

    def test_no_overwrite_without_rotate(self):
        self.assertEqual(self.run_main("--only", WEB_FILE)[0], 0)
        before = (self.tmp / WEB_FILE).read_bytes()
        rc, _, err = self.run_main("--only", WEB_FILE)
        self.assertEqual(rc, 1)
        self.assertIn("--rotate", err)
        self.assertEqual((self.tmp / WEB_FILE).read_bytes(), before)
        self.assertEqual(self.run_main("--only", WEB_FILE, "--rotate")[0], 0)

    def test_hostile_sops_output_never_written(self):
        for mode in ("leak", "recipients", "plain"):
            os.environ["FAKE_SOPS_MODE"] = mode
            rc, out, err = self.run_main("--only", WEB_FILE)
            self.assertEqual(rc, 1, mode)
            self.assertEqual(self.written(), [], mode)
            self.assertNotIn(FAKE_PAT, out + err, mode)

    def test_bad_token_file_refused(self):
        self.token_file.write_text("not-a-token\n", encoding="utf-8")
        rc, out, err = self.run_main("--only", WEB_FILE)
        self.assertEqual(rc, 1)
        self.assertEqual(self.written(), [])


if __name__ == "__main__":
    unittest.main()
