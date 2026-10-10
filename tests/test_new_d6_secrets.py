#!/usr/bin/env python3
"""Tests for scripts/new-d6-secrets.py.

No real sops, age key or credential: a fake `sops` stands in (chosen per test: honest, leaks the
plaintext, leaks its base64, wrong recipients, value left unencrypted, fails) and the prompts are
faked. The fake values only have the right shape.

    python3 -m unittest tests/test_new_d6_secrets.py
"""

from __future__ import annotations

import base64
import contextlib
import importlib.util
import io
import json
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

import yaml

ROOT = Path(__file__).resolve().parent.parent
SCRIPT = ROOT / "scripts" / "new-d6-secrets.py"
ROUTE53 = "kubernetes/infrastructure/cert-manager-credentials/route53-credentials.enc.yaml"
GRAFANA = "kubernetes/infrastructure/monitoring/grafana-admin-credentials.enc.yaml"
ACCESS = "AKIA" + "ABCDEFGH12345678"  # shape only
SECRET = "Ab1/" * 10  # 40 characters, shape only
PASSWORD = "Zq9_" * 8  # 32 characters, shape only
ANSWERS = {"route53": [ACCESS, SECRET], "grafana": [PASSWORD]}


class FakeTty:
    def __init__(self, tty: bool = True) -> None:
        self._tty = tty

    def isatty(self) -> bool:
        return self._tty


class NewD6Secrets(unittest.TestCase):
    def setUp(self) -> None:
        spec = importlib.util.spec_from_file_location("new_d6_secrets", SCRIPT)
        self.mod = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(self.mod)
        self._tmp = tempfile.TemporaryDirectory()
        self.root = Path(self._tmp.name)
        shutil.copy2(ROOT / ".sops.yaml", self.root / ".sops.yaml")
        self.mod.ROOT = self.root
        self.calls: list[dict] = []
        self.prompts: list[str] = []
        self.mode = "ok"
        self.answers: list[str] = []

    def tearDown(self) -> None:
        self._tmp.cleanup()

    # -- fakes ----------------------------------------------------------------

    def fake_sops(self, argv, input=None, **kwargs):  # noqa: A002 -- mirrors subprocess.run
        self.calls.append({"argv": list(argv), "input": input, "cwd": kwargs.get("cwd")})
        if self.mode == "fail":
            return subprocess.CompletedProcess(argv, 1, "", "sops: no key")
        doc = json.loads(input)
        rules = yaml.safe_load((self.root / ".sops.yaml").read_text(encoding="utf-8"))["creation_rules"]
        recipients = [a.strip() for a in rules[0]["age"].split(",")]
        if self.mode == "recipients":
            recipients = recipients[:1]
        values = dict(doc["stringData"])
        if self.mode == "notenc":
            doc["stringData"] = {k: "something-else" for k in values}
        elif self.mode != "plain":
            doc["stringData"] = {k: "ENC[AES256_GCM,data:x,type:str]" for k in values}
        if self.mode == "leak":
            doc["metadata"]["annotations"] = {"leak": next(iter(values.values()))}
        if self.mode == "b64leak":
            doc["metadata"]["annotations"] = {"leak": base64.b64encode(next(iter(values.values())).encode()).decode()}
        if self.mode == "extra":
            doc["stringData"]["extra"] = "ENC[AES256_GCM,data:y,type:str]"
        if self.mode == "namespace":
            doc["metadata"]["namespace"] = "kube-system"
        if self.mode == "kind":
            doc["kind"] = "ConfigMap"
        doc["sops"] = {"age": [{"recipient": r, "enc": "x"} for r in recipients]}
        return subprocess.CompletedProcess(argv, 0, yaml.safe_dump(doc), "")

    def fake_getpass(self, prompt=""):
        self.prompts.append(prompt)
        return self.answers.pop(0)

    def run_main(self, *args: str, tty: bool = True, answers: list[str] | None = None) -> tuple[int, str, str]:
        self.answers = list(answers if answers is not None else ANSWERS["route53"] + ANSWERS["grafana"])
        out, err = io.StringIO(), io.StringIO()
        with mock.patch.object(sys, "argv", ["new-d6-secrets.py", "--sops", "fake-sops", *args]), \
                mock.patch.object(sys, "stdin", FakeTty(tty)), \
                mock.patch.object(self.mod.getpass, "getpass", self.fake_getpass), \
                mock.patch.object(self.mod.subprocess, "run", self.fake_sops), \
                contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            code = self.mod.main()
        return code, out.getvalue(), err.getvalue()

    def written(self, rel: str) -> bool:
        return (self.root / rel).exists()

    # -- the honest path ---------------------------------------------------------

    def test_both_secrets_are_written_sealed_and_only_paths_are_printed(self) -> None:
        code, out, err = self.run_main()
        self.assertEqual(code, 0, err)
        self.assertTrue(self.written(ROUTE53) and self.written(GRAFANA))
        for text in (out, err):
            for value in (ACCESS, SECRET, PASSWORD):
                self.assertNotIn(value, text)
        self.assertEqual(sorted(out.split()), sorted(["wrote", ROUTE53, "wrote", GRAFANA]))
        doc = yaml.safe_load((self.root / ROUTE53).read_text(encoding="utf-8"))
        self.assertEqual(doc["metadata"], {"name": "route53-credentials", "namespace": "cert-manager"})
        self.assertEqual(set(doc["stringData"]), {"access-key-id", "secret-access-key"})
        doc = yaml.safe_load((self.root / GRAFANA).read_text(encoding="utf-8"))
        self.assertEqual(doc["metadata"], {"name": "grafana-admin-credentials", "namespace": "monitoring"})
        self.assertEqual(set(doc["stringData"]), {"admin-password"})

    def test_values_reach_sops_on_stdin_only_and_the_file_name_selects_the_creation_rule(self) -> None:
        self.run_main()
        self.assertEqual(len(self.calls), 2)
        for call in self.calls:
            self.assertEqual(call["argv"][:2], ["fake-sops", "encrypt"])
            self.assertIn("--filename-override", call["argv"])
            self.assertEqual(call["argv"][call["argv"].index("--filename-override") + 1] in (ROUTE53, GRAFANA), True)
            for value in (ACCESS, SECRET, PASSWORD):
                self.assertFalse(any(value in part for part in call["argv"]), "a value reached argv")
            self.assertEqual(call["cwd"], self.root)
        self.assertIn(ACCESS, self.calls[0]["input"])
        self.assertIn(PASSWORD, self.calls[1]["input"])

    def test_every_value_is_asked_for_through_the_no_echo_prompt(self) -> None:
        self.run_main()
        self.assertEqual(len(self.prompts), 3)

    def test_only_selects_one_secret(self) -> None:
        code, _out, err = self.run_main("--only", "grafana", answers=ANSWERS["grafana"])
        self.assertEqual(code, 0, err)
        self.assertTrue(self.written(GRAFANA))
        self.assertFalse(self.written(ROUTE53))
        self.assertEqual(len(self.calls), 1)

    # -- an output that is not good enough is never written --------------------

    def assertRefused(self, mode: str, fragment: str) -> None:
        self.mode = mode
        code, out, err = self.run_main()
        self.assertEqual(code, 1, out)
        self.assertIn(fragment, err)
        self.assertFalse(self.written(ROUTE53) or self.written(GRAFANA))
        for value in (ACCESS, SECRET, PASSWORD):
            self.assertNotIn(value, out + err)

    def test_a_plaintext_leak_is_refused(self) -> None:
        self.assertRefused("leak", "still contains a plaintext value")

    def test_a_base64_leak_is_refused(self) -> None:
        self.assertRefused("b64leak", "still contains a plaintext value")

    def test_output_sealed_to_one_recipient_is_refused(self) -> None:
        self.assertRefused("recipients", "exactly the .sops.yaml recipients")

    def test_a_value_left_unencrypted_is_refused(self) -> None:
        self.assertRefused("plain", "still contains a plaintext value")

    def test_a_value_that_is_not_an_encrypted_value_is_refused_even_without_a_leak(self) -> None:
        self.assertRefused("notenc", "encrypted values only")

    def test_an_extra_key_in_the_output_is_refused(self) -> None:
        self.assertRefused("extra", "encrypted values only")

    def test_an_object_that_is_not_a_secret_is_refused(self) -> None:
        self.assertRefused("kind", "encrypted values only")

    def test_a_secret_in_another_namespace_is_refused(self) -> None:
        self.assertRefused("namespace", "encrypted values only")

    def test_a_sops_failure_is_refused_and_prints_sops_own_message_only(self) -> None:
        self.assertRefused("fail", "sops failed: sops: no key")

    # -- input checks ------------------------------------------------------------

    def test_a_temporary_session_key_is_refused(self) -> None:
        code, _out, err = self.run_main(answers=["ASIA" + "ABCDEFGH12345678", SECRET, PASSWORD])
        self.assertEqual(code, 1)
        self.assertIn("expected shape", err)
        self.assertNotIn("ASIA", err)
        self.assertEqual(self.calls, [])

    def test_a_wrong_length_secret_key_is_refused(self) -> None:
        code, _out, err = self.run_main(answers=[ACCESS, SECRET[:-1], PASSWORD])
        self.assertEqual(code, 1)
        self.assertEqual(self.calls, [])

    def test_a_short_grafana_password_is_refused(self) -> None:
        code, _out, err = self.run_main("--only", "grafana", answers=["Zq9_" * 7])
        self.assertEqual(code, 1)
        self.assertIn("expected shape", err)
        self.assertEqual(self.calls, [])

    def test_a_grafana_password_with_a_forbidden_character_is_refused(self) -> None:
        code, _out, _err = self.run_main("--only", "grafana", answers=["Zq9_" * 7 + "Zq9!"])
        self.assertEqual(code, 1)
        self.assertEqual(self.calls, [])

    def test_a_failure_on_the_first_secret_stops_before_the_second_prompt(self) -> None:
        code, _out, _err = self.run_main(answers=["bad", SECRET, PASSWORD])
        self.assertEqual(code, 1)
        self.assertEqual(len(self.prompts), 1)

    def test_without_a_terminal_it_refuses_before_prompting(self) -> None:
        code, _out, err = self.run_main(tty=False)
        self.assertEqual(code, 1)
        self.assertIn("without a terminal", err)
        self.assertEqual(self.prompts, [])

    def test_a_sops_yaml_with_one_recipient_is_refused(self) -> None:
        path = self.root / ".sops.yaml"
        doc = yaml.safe_load(path.read_text(encoding="utf-8"))
        doc["creation_rules"][0]["age"] = doc["creation_rules"][0]["age"].split(",")[0]
        path.write_text(yaml.safe_dump(doc), encoding="utf-8")
        code, _out, err = self.run_main()
        self.assertEqual(code, 1)
        self.assertIn("expected 2", err)
        self.assertEqual(self.prompts, [])

    # -- overwriting -------------------------------------------------------------

    def test_an_existing_file_is_not_overwritten_without_rotate(self) -> None:
        (self.root / ROUTE53).parent.mkdir(parents=True)
        (self.root / ROUTE53).write_text("old\n", encoding="utf-8")
        code, _out, err = self.run_main()
        self.assertEqual(code, 1)
        self.assertIn("--rotate", err)
        self.assertEqual((self.root / ROUTE53).read_text(encoding="utf-8"), "old\n")
        self.assertEqual(self.prompts, [])

    def test_rotate_replaces_an_existing_file(self) -> None:
        (self.root / ROUTE53).parent.mkdir(parents=True)
        (self.root / ROUTE53).write_text("old\n", encoding="utf-8")
        code, _out, err = self.run_main("--rotate")
        self.assertEqual(code, 0, err)
        self.assertNotEqual((self.root / ROUTE53).read_text(encoding="utf-8"), "old\n")

    def test_the_repository_sops_yaml_has_two_recipients(self) -> None:
        spec = importlib.util.spec_from_file_location("new_d6_secrets_real", SCRIPT)
        real = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(real)
        self.assertEqual(len(real.recipients()), 2)


if __name__ == "__main__":
    unittest.main()
