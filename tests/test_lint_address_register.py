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
from unittest import mock

REPO = pathlib.Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("lar", REPO / "scripts" / "lint-address-register.py")
lar = importlib.util.module_from_spec(spec)
spec.loader.exec_module(lar)

REAL_FIXTURES = lar.REVIEWED_FIXTURES  # the real set, before any test patches it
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
    FIXTURES = frozenset({"tests/test_x.py", "tests/test_blob.bin", "tests/test_gone.py"})

    def setUp(self):
        self.f = Fixture()
        # The lint accepts only exact reviewed fixture paths; the tests use their own.
        if self.FIXTURES is not None:
            patcher = mock.patch.object(lar, "REVIEWED_FIXTURES", self.FIXTURES)
            patcher.start()
            self.addCleanup(patcher.stop)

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
        # the real repository is checked against the real reviewed set, not a test's patched one
        with redirect_stdout(out), mock.patch.object(lar, "REVIEWED_FIXTURES", REAL_FIXTURES):
            code = lar.main(["--repo", str(REPO)])
        self.assertEqual(code, 0, out.getvalue())

    def test_clean_fixture_passes(self):
        self.assert_passes()

    def test_register_files_are_excluded(self):
        self.assert_passes()  # both contain HOST

    def test_network_notation_passes(self):
        # Only a real network is exempt: no host bits set and a prefix below /32.
        self.f.write("ansible/roles/firewall/defaults/main.yml", f'trusted: ["{NET}"]\n')
        self.f.write("kubernetes/policy.yaml", "a: 192.0.2.0/25\nb: 192.0.2.128/25\nc: 192.0.2.0/30\nd: 192.0.2.10/31\n")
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

    def test_binary_file_is_scanned(self):
        # Review of PR 577, T3-6: the plan says every tracked file, whatever its extension.
        self.f.write("assets/blob.bin", b"\0\1" + HOST.encode())
        self.assert_fails("rule 9: assets/blob.bin")

    def test_allowlisted_fixture_passes(self):
        self.f.write("tests/test_x.py", f"FIXTURE = '{HOST}'\nassert '{HOST}'\n")
        self.f.allow("# comment", T.join(["tests/test_x.py", HOST, GOOD_REASON]))
        self.assert_passes()


    def test_former_binary_extensions_are_scanned_in_any_case(self):
        for name in ("a.png", "b.PNG", "c.gz", "d.Pyc", "e.pyc", "f.PYC", "nodes.bin", "g.BIN", "config.PDF", "h.pdf",
                     "x.exe", "y.so", "z.jar", "w.GZ"):
            with self.subTest(name):
                self.f.write(f"assets/{name}", b"\0" + HOST.encode())
                self.assert_fails(f"rule 9: assets/{name}")
                (self.f.root / "assets" / name).unlink()
                subprocess.run(["git", "-C", str(self.f.root), "rm", "-q", "--cached", f"assets/{name}"], check=True)

    def test_binary_file_can_be_allowlisted_only_as_a_test_file(self):
        self.f.write("tests/test_blob.bin", b"\0" + HOST.encode())
        self.f.allow(T.join(["tests/test_blob.bin", HOST, GOOD_REASON]))
        self.assert_passes()

    def test_deleted_and_directory_entries_are_skipped(self):
        self.f.write("scripts/gone.py", f"x = '{HOST}'\n")
        (self.f.root / "scripts/gone.py").unlink()
        self.f.write("scripts/sub", f"x = '{HOST}'\n")
        (self.f.root / "scripts/sub").unlink()
        (self.f.root / "scripts/sub").mkdir()  # a submodule shows up as a directory
        self.assert_passes()

    def test_docs_exclusion_is_for_the_docs_directory_only(self):
        self.f.write("docs/x.md", f"{HOST}\n")
        self.f.write("docsx/y.py", f"x = '{HOST}'\n")
        failures = self.f.failures()
        self.assertEqual(len(failures), 1, failures)
        self.assertIn("docsx/y.py", failures[0])

    def test_lines_are_numbered_from_one(self):
        self.f.write("scripts/a.py", f"x = '{HOST}'\n")
        self.assert_fails("rule 9: scripts/a.py:1:")

    def test_clean_files_are_not_reported_on_other_lines(self):
        self.f.write("scripts/a.py", f"ok = 1\nvip = '{HOST}'\nok = 2\n")
        failures = self.f.failures()
        self.assertEqual(len(failures), 1, failures)
        self.assertIn("scripts/a.py:2:", failures[0])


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


    # Tier 2 T2-5: a host address with a prefix is still a host address.
    def test_host_address_with_a_prefix_fails(self):
        for suffix in ("/16", "/24", "/32", "/8", "/0", "/33", "/99"):
            with self.subTest(suffix):
                self.f.write("scripts/x.sh", f"addr {HOST}{suffix}\n")
                self.assert_fails("rule 9: scripts/x.sh:1")

    def test_network_address_with_a_host_prefix_fails(self):
        self.f.write("scripts/x.sh", "net 192.0.2.0/32\n")
        self.assert_fails("rule 9")

    def test_network_with_host_bits_set_fails(self):
        self.f.write("scripts/x.sh", "net 192.0.2.64/25\n")
        self.assert_fails("rule 9")

    def test_prefix_digits_do_not_hide_a_following_literal(self):
        self.f.write("scripts/x.sh", f"a 192.0.2.0/25 b {HOST}\n")
        self.assert_fails(HOST)

    # Tier 2 T2-6: nothing about a file's bytes may hide an address.
    def test_stray_bytes_do_not_hide_a_file(self):
        for label, tail in (("invalid utf-8", b"\xff"), ("nul", b"\0"), ("both", b"\xff\0\xfe")):
            with self.subTest(label):
                self.f.write("scripts/x.sh", f"ip={HOST}\n".encode() + tail)
                self.assert_fails("rule 9: scripts/x.sh:1")

    def test_utf16_without_a_mark_is_scanned(self):
        for codec in ("utf-16-le", "utf-16-be"):
            with self.subTest(codec):
                self.f.write("scripts/ps.txt", f"vip = {HOST}\n".encode(codec))
                self.assert_fails("rule 9: scripts/ps.txt:1")

    def test_unknown_extension_with_nul_is_scanned(self):
        self.f.write("assets/blob.dat", b"\0\1" + HOST.encode())
        self.assert_fails("rule 9: assets/blob.dat")

    def test_one_literal_is_reported_once_across_views(self):
        self.f.write("scripts/x.sh", f"ip={HOST}\n".encode() + b"\0")
        self.assertEqual(len(self.f.failures()), 1, self.f.failures())

    # Tier 2 T2-12: dot-prefixed and zero-padded spellings.
    def test_dot_prefixed_literal_fails(self):
        self.f.write("scripts/x.sh", f"host.{HOST}\n")
        self.assert_fails("rule 9")

    def test_longer_dotted_numbers_are_not_addresses(self):
        self.f.write("scripts/v.txt", "5.192.0.2.10\n192.0.2.10.5\n192.0.2.1234\n")
        self.assert_passes()

    def test_zero_padded_octets_fail(self):
        for text in ("192.000.002.010", "192.0.2.010", "192.00.2.10"):
            with self.subTest(text):
                self.f.write("scripts/x.sh", f"ip {text}\n")
                self.assert_fails("rule 9")

    def test_octets_above_255_are_not_addresses(self):
        self.f.write("scripts/x.sh", "ip 192.0.2.256 and 192.0.2.300\n")
        self.assert_passes()

    def test_two_literals_on_one_line_are_both_checked(self):
        self.f.write("tests/test_x.py", f"A = '{HOST}'; B = '192.0.2.11'\n")
        self.f.allow(T.join(["tests/test_x.py", HOST, GOOD_REASON]))
        self.assert_fails("192.0.2.11")

    def test_allowlist_needs_the_exact_path(self):
        self.f.write("tests/test_x.py", f"A = '{HOST}'\n")
        self.f.allow(T.join(["test_x.py", HOST, GOOD_REASON]))
        failures = self.f.failures()
        self.assertTrue(any("rule 9: tests/test_x.py" in x for x in failures), failures)

    def test_unreadable_tracked_file_fails_and_scanning_continues(self):
        self.f.write("scripts/a.py", "x = 1\n")
        self.f.write("scripts/b.py", f"vip = '{HOST}'\n")
        real = lar.read_bytes

        def reader(repo, path):
            if path == "scripts/a.py":
                raise PermissionError("denied")
            return real(repo, path)

        with mock.patch.object(lar, "read_bytes", reader):
            failures = self.f.failures()
        self.assertTrue(any("cannot read scripts/a.py" in x for x in failures), failures)
        self.assertTrue(any("scripts/b.py" in x for x in failures), failures)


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
        self.assert_fails("not a reviewed fixture path")

    def test_literal_outside_network(self):
        self.f.allow(T.join(["tests/test_x.py", HOST, GOOD_REASON]),
                     T.join(["tests/test_x.py", OTHER, GOOD_REASON]))
        self.assert_fails("not a host address inside")

    def test_wildcard_literal(self):
        self.f.allow(T.join(["tests/test_x.py", "192.0.2.*", GOOD_REASON]))
        self.assert_fails("not a host address inside")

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


    # Tier 2 T2-8 and T2-12.
    def test_reason_needs_three_distinct_words_of_three_letters(self):
        for reason in ("fixture parser", "a b c", "abc abc abc", "ok ok ok", "one two"):
            with self.subTest(reason):
                self.f.allow(T.join(["tests/test_x.py", HOST, reason]))
                self.assert_fails("three distinct words")
        self.f.allow(T.join(["tests/test_x.py", HOST, "three distinct words"]))
        self.assert_passes()

    def test_reason_needs_twenty_characters(self):
        # Review of PR 577, T3-6: three short words used to pass although the plan says 20 characters.
        for reason in ("aaa bbb ccc", "one two three", "fixture for a test", "abc def ghi jkl mn", "abc def ghi jkl mno"):
            self.assertLess(len(reason), 20)
            with self.subTest(reason):
                self.f.allow(T.join(["tests/test_x.py", HOST, reason]))
                self.assert_fails("at least 20 characters")
        reason = "abc def ghi jkl mnop"
        self.assertEqual(len(reason), 20)
        self.f.allow(T.join(["tests/test_x.py", HOST, reason]))
        self.assert_passes()
        self.assertEqual(lar.MIN_REASON_LENGTH, 20)

    def test_twenty_characters_of_one_word_still_fail(self):
        self.f.allow(T.join(["tests/test_x.py", HOST, "abcabcabcabcabcabcabc"]))
        self.assert_fails("three distinct words")

    def test_long_reasons_still_need_three_distinct_words_of_three_letters(self):
        for reason in ("abcabcabc defdefdef x yy", "abcabcabc abcabcabc defdefdef", "a b c d e f g h i j k l m n",
                       "ab cd ef gh ij kl mn op qr"):
            self.assertGreaterEqual(len(reason), 20)
            with self.subTest(reason):
                self.f.allow(T.join(["tests/test_x.py", HOST, reason]))
                self.assert_fails("three distinct words")
        self.f.allow(T.join(["tests/test_x.py", HOST, "abcabcabc defdefdef ghighighi"]))
        self.assert_passes()

    def test_entry_with_four_fields_fails(self):
        self.f.allow(T.join(["tests/test_x.py", HOST, GOOD_REASON, "extra"]))
        self.assert_fails("rule 10")

    def test_entry_with_empty_path_fails(self):
        self.f.allow(T.join(["", HOST, GOOD_REASON]))
        self.assert_fails("all non-empty")

    def test_blank_and_indented_comment_lines_are_ignored(self):
        self.f.allow("", "   # an indented comment", "\t", T.join(["tests/test_x.py", HOST, GOOD_REASON]))
        self.assert_passes()

    def test_unreadable_allowlist_fails(self):
        self.f.write(lar.ALLOWLIST, "x\n")
        (self.f.root / lar.ALLOWLIST).unlink()
        (self.f.root / lar.ALLOWLIST).mkdir()
        self.assert_fails("cannot read")

    def test_missing_allowlist_is_fine(self):
        self.assertFalse((self.f.root / lar.ALLOWLIST).exists())
        self.f.write("tests/test_x.py", "x = 1\n")
        self.assert_passes()

    def test_only_exact_reviewed_fixture_paths_count(self):
        # Review T2-12, T2R-8, T3-6: a naming rule let any `test_*` file or `tests/` path be allowlisted.
        for path in self.FIXTURES:
            with self.subTest(path):
                self.assertTrue(lar.is_reviewed_fixture(path))
        for path in ("tests/x.py", "tests/sub/x.txt", "a/test_x.py", "a/b_test.py", "a/b_test.go", "test_top.py",
                     "scripts/a.py", "testing/a.py", "tests/test_x.py.bak", "TESTS/test_x.py", "./tests/test_x.py",
                     "tests/test_x.py/", " tests/test_x.py", "tests//test_x.py"):
            with self.subTest(path):
                self.assertFalse(lar.is_reviewed_fixture(path))

    def test_a_test_named_file_that_is_not_reviewed_cannot_be_allowlisted(self):
        self.f.write("tests/test_other.py", f"F = '{HOST}'\n")
        self.f.allow(T.join(["tests/test_other.py", HOST, GOOD_REASON]))
        self.assert_fails("not a reviewed fixture path")
        self.assert_fails("tests/test_other.py is not a reviewed fixture path")

    def test_the_real_allowlist_uses_only_reviewed_fixtures_and_each_exists(self):
        real = REAL_FIXTURES
        self.assertEqual(real, frozenset({
            "services/auth-service/internal/config/config_test.go", "tests/test_capture_units_8_9_hubble.py",
            "tests/test_lint_agent_lessons.py", "tools/gate14-c5-harness/harness_test.go"}))
        for path in real:
            self.assertTrue((REPO / path).is_file(), path)
        entries = (REPO / lar.ALLOWLIST).read_text(encoding="utf-8").splitlines()
        for line in entries:
            if line.strip() and not line.startswith("#"):
                self.assertIn(line.split("\t")[0], real, line)

    def test_t3_8_a_fullwidth_digit_finding_does_not_crash_a_narrow_console(self):
        self.f.write("scripts/wide.py", "x = '\uff11\uff19\uff12.\uff10.\uff12.\uff11\uff10'\n")
        raw = io.BytesIO()
        console = io.TextIOWrapper(raw, encoding="cp1252", errors="strict", newline="\n")
        with mock.patch("sys.stdout", console):
            code = lar.main(["--repo", str(self.f.root)])
        console.flush()
        self.assertEqual(code, 1)
        self.assertIn(b"rule 9: scripts/wide.py", raw.getvalue())

    def test_t3_8_safe_text(self):
        self.assertEqual(lar.safe_text("abc"), "abc")
        self.assertEqual(lar.safe_text("\uff11"), "\\uff11")
        self.assertEqual(lar.safe_text("a\nb"), "a\nb")

    def test_padded_reasons_do_not_reach_the_length(self):
        # `aaa bbb ccc.........` is 20 characters but only 11 once the padding is removed.
        for reason in ("aaa bbb ccc.........", "aaa bbb ccc ..........", "abc-def-ghi-jkl-mnop", "abc_def_ghi_jkl_mnop",
                       "abc def ghi ........", "aaa bbb ccc !!!!!!!!!"):
            with self.subTest(reason):
                self.f.write("tests/test_x.py", f"F = '{HOST}'\n")
                self.f.allow(T.join(["tests/test_x.py", HOST, reason]))
                self.assert_fails("at least 20 characters")
        self.f.allow(T.join(["tests/test_x.py", HOST, "abc def ghi jkl mnop"]))
        self.assert_passes()
        self.f.allow(T.join(["tests/test_x.py", HOST, "abc def ghi jkl, mnop."]))
        self.assert_passes()

    def test_capital_letters_count_toward_the_reason_length(self):
        # 20 characters, all capitals: the length must not drop to 4 spaces
        self.f.write("tests/test_x.py", f"F = '{HOST}'\n")
        self.f.allow(T.join(["tests/test_x.py", HOST, "ABC DEF GHI JKL MNOP"]))
        self.assert_passes()
        self.assertEqual(lar.reason_text("ABC DEF"), "ABC DEF")

    def test_reason_text(self):
        self.assertEqual(lar.reason_text("aaa bbb ccc........."), "aaa bbb ccc")
        self.assertEqual(lar.reason_text("  a   b\t c  "), "a b c")
        self.assertEqual(lar.reason_text("a-b_c"), "abc")
        self.assertEqual(lar.reason_text("x1 y2"), "x1 y2")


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


class HelperTests(unittest.TestCase):
    NETWORK = lar.ipaddress.IPv4Network(NET)

    def test_is_network_notation(self):
        address = lar.ipaddress.IPv4Address
        self.assertFalse(lar.is_network_notation(address("192.0.2.0"), None))
        self.assertTrue(lar.is_network_notation(address("192.0.2.0"), "24"))
        self.assertTrue(lar.is_network_notation(address("192.0.2.128"), "25"))
        self.assertFalse(lar.is_network_notation(address("192.0.2.0"), "32"))
        self.assertFalse(lar.is_network_notation(address("192.0.2.10"), "24"))
        self.assertFalse(lar.is_network_notation(address("192.0.2.0"), "33"))

    def test_literals_in(self):
        text = f"a\n{HOST} {OTHER}\nb 192.0.2.0/24 192.0.2.11/32\n"
        self.assertEqual(lar.literals_in(text, self.NETWORK), [(2, HOST), (3, "192.0.2.11")])

    def test_text_views(self):
        self.assertEqual(lar.text_views(b"plain"), ["plain"])
        bom = b"\xff\xfe" + "ab".encode("utf-16-le")
        self.assertEqual(len(lar.text_views(bom)), 2)
        self.assertTrue(lar.text_views(bom)[1].endswith("ab"))
        self.assertEqual(lar.text_views(b"a\0b")[1], "ab")
        self.assertEqual(lar.text_views(b"a\xffb")[0], "a�b")
        self.assertEqual(len(lar.text_views(b"abc")), 1)

    def test_not_a_git_repository_is_a_reported_failure(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            (root / lar.GROUP_VARS).parent.mkdir(parents=True)
            (root / lar.GROUP_VARS).write_text(f'private_network_cidr: "{NET}"\n', encoding="utf-8")
            out = io.StringIO()
            with redirect_stdout(out):
                code = lar.main(["--repo", str(root)])
        self.assertEqual(code, 1)
        self.assertIn("cannot list tracked files", out.getvalue())


if __name__ == "__main__":
    unittest.main()


class CodeownersTests(unittest.TestCase):
    """Review of PR 577, T3-6 (and T2R-9): the files that decide what CI accepts as a node address
    and the files that test them need the owner's review, as the unit 11 plan says."""

    REQUIRED = (
        "/scripts/check-node-identity.py", "/scripts/lint-address-register.py",
        "/scripts/address-register-allowlist.txt", "/scripts/netcup-set-nicknames.py",
        "/scripts/requirements-lint.txt", "/tests/test_check_node_identity.py",
        "/tests/test_lint_address_register.py", "/tests/test_netcup_set_nicknames.py",
        "/tests/test_run_mutants.py", "/tests/mutation/",
    )

    def test_every_unit_11_file_has_an_owner(self):
        text = (pathlib.Path(__file__).resolve().parents[1] / ".github" / "CODEOWNERS").read_text(encoding="utf-8")
        owned = {line.split()[0] for line in text.splitlines() if line.strip() and not line.startswith("#")}
        for path in self.REQUIRED:
            with self.subTest(path):
                self.assertIn(path, owned)
                self.assertTrue((pathlib.Path(__file__).resolve().parents[1] / path.lstrip("/")).exists(), path)
