#!/usr/bin/env python3
"""Tests for scripts/rotate-auth-jwt-key.py (TM-12).

No real sops or age key: a fake `sops` stands in. It "encrypts" each
stringData value reversibly (ENC[FAKE,<base64>]) so the three steps can run
in sequence, and its behaviour is chosen per test (honest, leaks the
plaintext, wrong recipients). The RSA keys are throwaway keys made by openssl
for the test; none is a real credential.

    python3 -m unittest tests/test_rotate_auth_jwt_key.py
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

import yaml

ROOT = Path(__file__).resolve().parent.parent
SCRIPT = ROOT / "scripts" / "rotate-auth-jwt-key.py"

# FAKE_SOPS_MODE: ok | leak | leakbody | leakheader | plainvalue | blanked | recipients
FAKE_SOPS = r'''
import base64, json, os, re, sys, yaml
mode = os.environ.get("FAKE_SOPS_MODE", "ok")
cmd = sys.argv[1]
if cmd == "decrypt":
    doc = yaml.safe_load(open(sys.argv[-1], encoding="utf-8"))
    doc.pop("sops", None)
    doc["stringData"] = {k: base64.b64decode(v[len("ENC[FAKE,"):-1]).decode() if v.startswith("ENC[") else v
                         for k, v in doc["stringData"].items()}
    print(json.dumps(doc))
    sys.exit(0)
doc = json.loads(sys.stdin.read())
rules = yaml.safe_load(open(".sops.yaml", encoding="utf-8"))["creation_rules"]
rule = next(r for r in rules if re.search(r["path_regex"], "x.enc.yaml"))
recips = [a.strip() for a in rule["age"].split(",")]
if mode == "recipients":
    recips = recips[:1]
plain = dict(doc["stringData"])
# Like real sops, an empty value stays "" (not encrypted).
doc["stringData"] = {k: "ENC[FAKE," + base64.b64encode(v.encode()).decode() + "]" if v else ""
                     for k, v in plain.items()}
first = next(v for v in plain.values() if v)
if mode == "plainvalue":  # one non-empty value left unencrypted
    k = next(k for k, v in plain.items() if v)
    doc["stringData"][k] = "not-encrypted"
if mode == "blanked":  # a non-empty value comes back empty (data loss)
    k = next(k for k, v in plain.items() if v)
    doc["stringData"][k] = ""
if mode == "leak":
    doc["metadata"]["annotations"] = {"leak": first}
if mode == "leakbody":  # one base64 body line, no PEM header
    doc["metadata"]["annotations"] = {"leak": first.splitlines()[1]}
if mode == "leakheader":  # a PEM header only
    doc["metadata"]["annotations"] = {"leak": first.splitlines()[0]}
doc["sops"] = {"age": [{"recipient": r, "enc": "x"} for r in recips]}
print(yaml.safe_dump(doc))
'''


# Cross-checked against jwx: same key, same kid.
JWX_VECTOR_KID = "IHeSS6KQIEHjFHeNk79wELa255s7p_OqXBjTyJHNfZM"
JWX_VECTOR_PEM = (
    "-----BEGIN PUBLIC KEY-----\n"
    "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAs+Fv5Km0I+/Ff5uC/TZ9\n"
    "4opRVOAUVjuwPjk+Kf5JYgYowqRL2ZAlM+bAbVxACsNrMRVxCxyp38hQ3FD5zNc5\n"
    "eFVMpdOCj0iCJTUD7GSJXc4Mr8kpVbkPyvjKFkZII0JZGgTEk/gEaHJYjhTJA+IM\n"
    "/tj8UF0wTvj46RhD7LtEJbgD/UTWPokQGXdTM86YFp7iZzcLmp2zkGtHseAc05Q1\n"
    "ftNRKzb+lFBErSBNkYLiU5z0weEPRkfDs6vqN3cflNN8/RPxvum7bdaocTEHCnaI\n"
    "6AnFNK2IzxxknqeqizXMR+SqVoowZ9FPppAy873jYcrnxUJzQ6/Gs4em99rO4wNz\n"
    "sQIDAQAB\n"
    "-----END PUBLIC KEY-----\n"
)


def load():
    spec = importlib.util.spec_from_file_location("rotate_auth_jwt_key", SCRIPT)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def genkey(bits: int = 3072) -> str:
    return subprocess.run(["openssl", "genpkey", "-algorithm", "RSA", "-pkeyopt", f"rsa_keygen_bits:{bits}"],
                          check=True, capture_output=True, text=True).stdout


class Kid(unittest.TestCase):
    def test_matches_jwx(self):
        # A throwaway public key and the kid jwk.AssignKeyID (jwx v2, the
        # library auth-service signs with) gave it on 2026-10-05.
        mod = load()
        self.assertEqual(mod.kid(JWX_VECTOR_PEM), JWX_VECTOR_KID)

    def test_public_and_private_halves_share_a_kid(self):
        mod = load()
        priv = genkey(2048)
        self.assertEqual(mod.kid(priv), mod.kid(mod.public_pem(priv)))
        self.assertEqual(mod.bits_of(priv), 2048)


class Annotation(unittest.TestCase):
    def test_real_deployment_has_the_anchor_once(self):
        mod = load()
        # The committed file carries the annotation once a rotation has run;
        # the script must handle both states, so test from the bare file.
        real = (ROOT / mod.DEPLOYMENT_FILE).read_text(encoding="utf-8")
        self.assertLessEqual(real.count(mod.ANNOTATION), 1)
        text = mod.ANNOTATION_RE.sub("", real)
        self.assertEqual(text.count(mod.ANCHOR), 1)
        self.assertEqual(mod.set_annotation(real, "x").count(mod.ANNOTATION), 1)
        out = mod.set_annotation(text, "prepublish-abc")
        self.assertEqual(out.count(mod.ANNOTATION), 1)
        doc = yaml.safe_load(out)
        self.assertEqual(doc["spec"]["template"]["metadata"]["annotations"][mod.ANNOTATION], "prepublish-abc")
        # Second step replaces the line; it never adds a second one.
        again = mod.set_annotation(out, "switch-def")
        self.assertEqual(again.count(mod.ANNOTATION), 1)
        self.assertEqual(yaml.safe_load(again)["spec"]["template"]["metadata"]["annotations"][mod.ANNOTATION],
                         "switch-def")
        # Nothing else changes.
        self.assertEqual(again.replace('        veridex.io/jwt-key-rotation: "switch-def"\n', ""), text)

    def test_missing_anchor_refused(self):
        mod = load()
        with self.assertRaises(mod.Refused):
            mod.set_annotation("kind: Deployment\n", "x")


class Run(unittest.TestCase):
    """main() end to end in a scratch copy of the repository root."""

    @classmethod
    def setUpClass(cls):
        cls.k1 = genkey()

    def setUp(self):
        self.mod = load()
        self.tmp = Path(tempfile.mkdtemp())
        shutil.copy(ROOT / ".sops.yaml", self.tmp / ".sops.yaml")
        (self.tmp / self.mod.APP).mkdir(parents=True)
        shutil.copy(ROOT / self.mod.DEPLOYMENT_FILE, self.tmp / self.mod.DEPLOYMENT_FILE)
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
        os.environ["FAKE_SOPS_MODE"] = "ok"
        self.write_secret({"private_key_pem": self.k1})

    def tearDown(self):
        os.environ.pop("FAKE_SOPS_MODE", None)
        shutil.rmtree(self.tmp, ignore_errors=True)

    def write_secret(self, sd: dict, name: str = "auth-jwt-signing-key"):
        doc = {"apiVersion": "v1", "kind": "Secret", "type": "Opaque",
               "metadata": {"name": name, "namespace": "veridex-auth"}, "stringData": sd}
        r = subprocess.run([str(self.sops), "encrypt"], input=json.dumps(doc), capture_output=True,
                           text=True, cwd=self.tmp, check=True)
        (self.tmp / self.mod.SECRET_FILE).write_text(r.stdout, encoding="utf-8")

    def read_secret(self) -> dict:
        r = subprocess.run([str(self.sops), "decrypt", "--output-type", "json", self.mod.SECRET_FILE],
                           capture_output=True, text=True, cwd=self.tmp, check=True)
        return json.loads(r.stdout)["stringData"]

    def files(self):
        return ((self.tmp / self.mod.SECRET_FILE).read_bytes(), (self.tmp / self.mod.DEPLOYMENT_FILE).read_bytes())

    def run_main(self, *args):
        out, err = io.StringIO(), io.StringIO()
        old = sys.argv
        sys.argv = ["rotate-auth-jwt-key.py", *args, "--sops", str(self.sops)]
        try:
            with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
                rc = self.mod.main()
        finally:
            sys.argv = old
        for stream in (out.getvalue(), err.getvalue()):
            self.assertNotIn("PRIVATE KEY", stream)
            self.assertNotIn("PUBLIC KEY", stream)
        return rc, out.getvalue(), err.getvalue()

    def annotation(self):
        doc = yaml.safe_load((self.tmp / self.mod.DEPLOYMENT_FILE).read_text(encoding="utf-8"))
        return doc["spec"]["template"]["metadata"]["annotations"].get(self.mod.ANNOTATION)

    def assert_refused(self, *args, msg: str):
        before = self.files()
        rc, _, err = self.run_main(*args)
        self.assertEqual(rc, 1, err)
        self.assertIn(msg, err)
        self.assertEqual(self.files(), before, "a refused step must write nothing")

    def apply(self, live: dict) -> dict:
        """What Argo CD's client-side apply leaves in the live Secret.

        stringData is never stored: its keys are merged into data, and a
        key that disappears from stringData keeps its old value. So the
        live Secret is the running merge of every committed version.
        """
        sd = self.read_secret()
        self.assertEqual(set(sd), self.mod.ALLOWED, "every slot must be written, never dropped")
        live.update(sd)
        self.assertEqual(live, sd, "the live Secret must equal the committed one")
        return {k for k, v in live.items() if v}

    def test_full_rotation(self):
        kid1 = self.mod.kid(self.k1)
        live = {"private_key_pem": self.k1}
        rc, out, err = self.run_main("prepublish")
        self.assertEqual(rc, 0, err)
        self.assertEqual(self.apply(live), {"private_key_pem", "next_public_key_pem", "next_private_key_pem"})
        sd = self.read_secret()
        self.assertEqual(sd["private_key_pem"], self.k1, "prepublish must not change the signing key")
        kid2 = self.mod.kid(sd["next_public_key_pem"])
        self.assertEqual(kid2, self.mod.kid(sd["next_private_key_pem"]))
        self.assertNotEqual(kid1, kid2)
        self.assertEqual(self.mod.bits_of(sd["next_private_key_pem"]), 3072)
        self.assertTrue(sd["next_public_key_pem"].startswith("-----BEGIN PUBLIC KEY-----"))
        self.assertEqual(self.annotation(), f"prepublish-{kid2[:12]}")
        self.assertIn(kid2, out)

        rc, out, err = self.run_main("switch")
        self.assertEqual(rc, 0, err)
        # The 2026-10-05 failure: a stale next_public_key_pem equal to the
        # new signing key stopped auth-service from starting.
        self.assertEqual(self.apply(live), {"private_key_pem", "previous_public_key_pem"})
        sd = self.read_secret()
        self.assertEqual(self.mod.kid(sd["private_key_pem"]), kid2)
        self.assertEqual(self.mod.kid(sd["previous_public_key_pem"]), kid1)
        self.assertTrue(sd["previous_public_key_pem"].startswith("-----BEGIN PUBLIC KEY-----"),
                        "the retired key must be published as a public key only")
        self.assertEqual(self.annotation(), f"switch-{kid2[:12]}")

        rc, out, err = self.run_main("retire")
        self.assertEqual(rc, 0, err)
        self.assertEqual(self.apply(live), {"private_key_pem"})
        self.assertEqual(self.mod.kid(self.read_secret()["private_key_pem"]), kid2)
        self.assertEqual(self.annotation(), f"retire-{kid2[:12]}")
        dep = (self.tmp / self.mod.DEPLOYMENT_FILE).read_text(encoding="utf-8")
        self.assertEqual(dep.count(self.mod.ANNOTATION), 1)

        # A second rotation from here works the same way.
        rc, _, err = self.run_main("prepublish")
        self.assertEqual(rc, 0, err)
        self.assertEqual(self.apply(live), {"private_key_pem", "next_public_key_pem", "next_private_key_pem"})

    def test_repair_blanks_dropped_slots_only(self):
        # The committed state after the faulty step 2: next_* dropped.
        prev = self.mod.public_pem(genkey(2048))
        self.write_secret({"private_key_pem": self.k1, "previous_public_key_pem": prev})
        dep_before = (self.tmp / self.mod.DEPLOYMENT_FILE).read_bytes()
        rc, out, err = self.run_main("repair")
        self.assertEqual(rc, 0, err)
        self.assertIn("blanked next_private_key_pem, next_public_key_pem", out)
        sd = self.read_secret()
        self.assertEqual(sd, {"private_key_pem": self.k1, "previous_public_key_pem": prev,
                              "next_public_key_pem": "", "next_private_key_pem": ""})
        self.assertEqual((self.tmp / self.mod.DEPLOYMENT_FILE).read_bytes(), dep_before,
                         "repair must not roll the pods")
        # Idempotent: a second run writes nothing.
        before = self.files()
        rc, out, _ = self.run_main("repair")
        self.assertEqual(rc, 0)
        self.assertIn("nothing to repair", out)
        self.assertEqual(self.files(), before)
        # And the next step proceeds from the repaired state.
        self.assertEqual(self.run_main("retire")[0], 0)
        self.assertEqual({k for k, v in self.read_secret().items() if v}, {"private_key_pem"})

    def test_status_writes_nothing(self):
        before = self.files()
        rc, out, _ = self.run_main("status")
        self.assertEqual(rc, 0)
        self.assertIn(self.mod.kid(self.k1), out)
        self.assertEqual(self.files(), before)

    def test_out_of_order(self):
        self.assert_refused("switch", msg="run prepublish first")
        self.assert_refused("retire", msg="nothing to retire")
        self.assertEqual(self.run_main("prepublish")[0], 0)
        self.assert_refused("prepublish", msg="already pre-published")
        self.assert_refused("retire", msg="retire comes after switch")
        self.assertEqual(self.run_main("switch")[0], 0)
        self.assert_refused("prepublish", msg="run retire first")
        self.assert_refused("switch", msg="run retire first")

    def test_mismatched_next_pair(self):
        other = genkey(2048)
        self.write_secret({"private_key_pem": self.k1,
                           "next_private_key_pem": genkey(),
                           "next_public_key_pem": self.mod.public_pem(other)})
        self.assert_refused("switch", msg="is not the public half")

    def test_half_pair(self):
        self.write_secret({"private_key_pem": self.k1, "next_public_key_pem": self.mod.public_pem(self.k1)})
        self.assert_refused("switch", msg="no complete next key pair")

    def test_private_key_in_public_slot(self):
        # The pair check alone would pass (same kid); auth-service would not start.
        nxt = genkey()
        self.write_secret({"private_key_pem": self.k1, "next_private_key_pem": nxt, "next_public_key_pem": nxt})
        self.assert_refused("switch", msg="next_public_key_pem is not a PEM public key")
        self.write_secret({"private_key_pem": self.k1, "previous_public_key_pem": self.k1})
        self.assert_refused("retire", msg="previous_public_key_pem is not a PEM public key")
        self.write_secret({"private_key_pem": self.mod.public_pem(self.k1)})
        self.assert_refused("status", msg="private_key_pem is not a PEM private key")

    def test_duplicate_annotation_refused(self):
        self.assertEqual(self.run_main("prepublish")[0], 0)
        dep = self.tmp / self.mod.DEPLOYMENT_FILE
        text = dep.read_text(encoding="utf-8")
        line = next(l for l in text.splitlines(keepends=True) if self.mod.ANNOTATION in l)
        dep.write_text(text.replace(line, line + line), encoding="utf-8")
        self.assert_refused("switch", msg="anchor not found exactly once")

    def test_small_next_key(self):
        small = genkey(2048)
        self.write_secret({"private_key_pem": self.k1, "next_private_key_pem": small,
                           "next_public_key_pem": self.mod.public_pem(small)})
        self.assert_refused("switch", msg="under 3072 bits")

    def test_unexpected_key(self):
        self.write_secret({"private_key_pem": self.k1, "extra": "x"})
        self.assert_refused("prepublish", msg="unexpected keys")

    def test_wrong_secret(self):
        self.write_secret({"private_key_pem": self.k1}, name="something-else")
        self.assert_refused("prepublish", msg="is not Secret")

    def test_leak_refused(self):
        os.environ["FAKE_SOPS_MODE"] = "leak"
        self.assert_refused("prepublish", msg="not written")

    def test_partial_leaks_refused(self):
        for mode, msg in (("leakbody", "contains key material"), ("leakheader", "contains a PEM header")):
            with self.subTest(mode):
                os.environ["FAKE_SOPS_MODE"] = mode
                self.assert_refused("prepublish", msg=msg)

    def test_unencrypted_value_refused(self):
        # Empty values may stay plain; a non-empty one never may.
        for mode in ("plainvalue", "blanked"):
            with self.subTest(mode):
                os.environ["FAKE_SOPS_MODE"] = mode
                self.assert_refused("prepublish", msg="exactly the .sops.yaml recipients")

    def test_wrong_recipients_refused(self):
        os.environ["FAKE_SOPS_MODE"] = "recipients"
        self.assert_refused("prepublish", msg="exactly the .sops.yaml recipients")

    def test_missing_anchor_writes_nothing(self):
        (self.tmp / self.mod.DEPLOYMENT_FILE).write_text("kind: Deployment\n", encoding="utf-8")
        self.assert_refused("prepublish", msg="anchor not found")


if __name__ == "__main__":
    unittest.main()
