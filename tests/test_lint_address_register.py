"""Tests for scripts/lint-address-register.py (unit 11 D2, plan EG2).

Baseline: the repository passes. Mutations: each of rules 9-11 in plan section 8.4
must fail. Fixture repositories use TEST-NET addresses for the register network, so
the tests also prove the lint reads the network from the register rather than
hard-coding it.
"""

import importlib.util
import io
import pathlib
import subprocess
import tempfile
import unittest
from contextlib import redirect_stdout

REPO = pathlib.Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("lar", REPO / "scripts" / "lint-address-register.py")
lar = importlib.util.module_from_spec(spec)
spec.loader.exec_module(lar)

NET = "192.0.2.0/24"   # TEST-NET-1 stands in for the vLAN in fixtures
HOST = "192.0.2.10"
OTHER = "198.51.100.10"  # outside the fixture network
T = "\t"
GOOD_REASON = "fixture proving the parser rejects plain addresses"


class Fixture:
    def __init__(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        subprocess.run(["git", "init", "-q", str(self.root)], check=True)
        subprocess.run(["git", "-C", str(self.root), "config", "core.autocrlf", "false"], check=True)
        self.write(lar.GROUP_VARS, f'private_network_cidr: "{NET}"\nkubevip_vip: "192.0.2.100"\n')
        self.write(lar.HOSTS, f"all:\n  hosts:\n    n1: {{private_ip: {HOST}}}\n")
        self.write("scripts/tool.py", "print('clean')\n")

    def write(self, rel, text, add=True):
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(text.encode("utf-8") if isinstance(text, str) else text)
        if add:
            subprocess.run(["git", "-C", str(self.root), "add", "--", rel], check=True)

    def allow(self, *lines):
        self.write(lar.ALLOWLIST, "".join(line + "\n" for line in lines))

    def failures(self):
        return lar.check(self.root)

    def close(self):
        self.tmp.cleanup()


class Base(unittest.TestCase):
    def setUp(self):
        self.f = Fixture()

    def tearDown(self):
        self.f.close()

    def assert_fails(self, needle):
        failures = self.f.failures()
        self.assertTrue(failures, "mutation passed")
        self.assertTrue(any(needle in x for x in failures), failures)

    def assert_passes(self):
        self.assertEqual(self.f.failures(), [])


class BaselineTests(Base):
    def test_repository_passes(self):
        out = io.StringIO()
        with redirect_stdout(out):
            code = lar.main(["--repo", str(REPO)])
        self.assertEqual(code, 0, out.getvalue())

    def test_clean_fixture_passes(self):
        self.assert_passes()

    def test_register_files_are_excluded(self):
        self.assert_passes()  # both contain HOST

    def test_network_notation_passes(self):
        self.f.write("ansible/roles/firewall/defaults/main.yml", f'trusted: ["{NET}"]\n')
        self.f.write("kubernetes/policy.yaml", "cidr: 192.0.2.0/16\n")
        self.assert_passes()

    def test_address_outside_network_passes(self):
        self.f.write("scripts/a.py", f'x = "{OTHER}"\nlocal = "127.0.0.1"\n')
        self.assert_passes()

    def test_docs_are_excluded(self):
        self.f.write("docs/evidence/run.txt", f"node {HOST} Ready\n")
        self.assert_passes()

    def test_lookalikes_are_not_addresses(self):
        self.f.write("scripts/v.py", "a = '1192.0.2.10'\nb = 'v192.0.2.10.5'\nc = '192.0.2.999'\n")
        self.assert_passes()

    def test_utf16_file_is_scanned(self):
        # PowerShell redirection writes UTF-16 with a BOM; its NUL bytes must not hide an address.
        for bom, codec in ((b"\xff\xfe", "utf-16-le"), (b"\xfe\xff", "utf-16-be")):
            with self.subTest(codec):
                self.f.write("scripts/ps.txt", bom + f"vip = {HOST}\n".encode(codec))
                self.assert_fails("rule 9: scripts/ps.txt")

    def test_untracked_file_is_ignored(self):
        self.f.write("scripts/scratch.py", f"x = '{HOST}'\n", add=False)
        self.assert_passes()

    def test_binary_file_is_skipped(self):
        self.f.write("assets/blob.bin", b"\0\1" + HOST.encode())
        self.assert_passes()

    def test_allowlisted_fixture_passes(self):
        self.f.write("tests/test_x.py", f"FIXTURE = '{HOST}'\nassert '{HOST}'\n")
        self.f.allow("# comment", T.join(["tests/test_x.py", HOST, GOOD_REASON]))
        self.assert_passes()


class Rule9Tests(Base):
    def test_python_literal(self):
        self.f.write("scripts/a.py", f'vip = "{HOST}"\n')
        self.assert_fails("rule 9: scripts/a.py:1")

    def test_yaml_comment_with_port(self):
        self.f.write("ansible/roles/r/defaults/main.yml", f"# seen live on {HOST}:2381\n")
        self.assert_fails("rule 9")

    def test_jinja_default(self):
        self.f.write("ansible/roles/r/tasks/main.yml", f"msg: {{{{ vip | default('{HOST}') }}}}\n")
        self.assert_fails("rule 9")

    def test_url_in_go(self):
        self.f.write("services/x/main.go", f'const u = "https://{HOST}:6443"\n')
        self.assert_fails("rule 9")

    def test_markdown_outside_docs(self):
        self.f.write("README.md", f"API at {HOST}.\n")
        self.assert_fails("rule 9")

    def test_network_address_bare(self):
        self.f.write("scripts/a.py", "net = '192.0.2.0'\n")
        self.assert_fails("rule 9")

    def test_allowlist_covers_only_its_file(self):
        self.f.write("tests/test_x.py", f"F = '{HOST}'\n")
        self.f.write("scripts/a.py", f"vip = '{HOST}'\n")
        self.f.allow(T.join(["tests/test_x.py", HOST, GOOD_REASON]))
        self.assert_fails("rule 9: scripts/a.py")

    def test_allowlist_covers_only_its_literal(self):
        self.f.write("tests/test_x.py", f"F = '{HOST}'\nG = '192.0.2.11'\n")
        self.f.allow(T.join(["tests/test_x.py", HOST, GOOD_REASON]))
        self.assert_fails("192.0.2.11")

    def test_network_comes_from_register(self):
        # Moving the register network moves what is flagged.
        self.f.write("scripts/a.py", f"x = '{OTHER}'\n")
        self.assert_passes()
        self.f.write(lar.GROUP_VARS, 'private_network_cidr: "198.51.100.0/24"\n')
        self.assert_fails("198.51.100.10")


class Rule10Tests(Base):
    def setUp(self):
        super().setUp()
        self.f.write("tests/test_x.py", f"F = '{HOST}'\n")

    def test_missing_reason(self):
        self.f.allow(T.join(["tests/test_x.py", HOST, ""]))
        self.assert_fails("rule 10")

    def test_two_fields(self):
        self.f.allow(T.join(["tests/test_x.py", HOST]))
        self.assert_fails("rule 10")

    def test_spaces_instead_of_tabs(self):
        self.f.allow(f"tests/test_x.py {HOST} {GOOD_REASON}")
        self.assert_fails("rule 10")

    def test_short_reason(self):
        self.f.allow(T.join(["tests/test_x.py", HOST, "ok ok"]))
        self.assert_fails("three distinct words")

    def test_production_file_cannot_be_allowlisted(self):
        self.f.write("scripts/a.py", f"vip = '{HOST}'\n")
        self.f.allow(T.join(["tests/test_x.py", HOST, GOOD_REASON]),
                     T.join(["scripts/a.py", HOST, GOOD_REASON]))
        self.assert_fails("not a test file")

    def test_literal_outside_network(self):
        self.f.allow(T.join(["tests/test_x.py", HOST, GOOD_REASON]),
                     T.join(["tests/test_x.py", OTHER, GOOD_REASON]))
        self.assert_fails("not a host address inside")

    def test_wildcard_literal(self):
        self.f.allow(T.join(["tests/test_x.py", "192.0.2.*", GOOD_REASON]))
        self.assert_fails("rule 10")

    def test_duplicate_entry(self):
        entry = T.join(["tests/test_x.py", HOST, GOOD_REASON])
        self.f.allow(entry, entry)
        self.assert_fails("duplicate")

    def test_stale_literal(self):
        self.f.allow(T.join(["tests/test_x.py", HOST, GOOD_REASON]),
                     T.join(["tests/test_x.py", "192.0.2.12", GOOD_REASON]))
        self.assert_fails("stale allowlist entry tests/test_x.py 192.0.2.12")

    def test_stale_file(self):
        self.f.allow(T.join(["tests/test_x.py", HOST, GOOD_REASON]),
                     T.join(["tests/test_gone.py", HOST, GOOD_REASON]))
        self.assert_fails("file is not tracked")


class Rule11Tests(Base):
    def test_missing_register(self):
        (self.f.root / lar.GROUP_VARS).unlink()
        self.assert_fails("rule 11")

    def test_no_cidr_line(self):
        self.f.write(lar.GROUP_VARS, "kubevip_vip: x\n")
        self.assert_fails("rule 11")

    def test_two_cidr_lines(self):
        self.f.write(lar.GROUP_VARS, f'private_network_cidr: "{NET}"\nprivate_network_cidr: "10.0.0.0/8"\n')
        self.assert_fails("rule 11")

    def test_invalid_cidr(self):
        self.f.write(lar.GROUP_VARS, 'private_network_cidr: "192.0.2.1/24"\n')
        self.assert_fails("rule 11")

    def test_cli_exit_codes(self):
        out = io.StringIO()
        with redirect_stdout(out):
            self.assertEqual(lar.main(["--repo", str(self.f.root)]), 0)
            self.f.write("scripts/a.py", f"vip = '{HOST}'\n")
            self.assertEqual(lar.main(["--repo", str(self.f.root)]), 1)


if __name__ == "__main__":
    unittest.main()
