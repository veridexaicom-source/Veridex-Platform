"""Adversarial tests for the pinned historical records of scripts/lint-provider-drift.py.

A pinned record is exempt only by exact path and exact bytes; a sibling file, a
subdirectory file, an edit to the record and a stray marker must all still fail.
"""

import contextlib
import hashlib
import importlib.util
import io
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SPEC = importlib.util.spec_from_file_location("lint_provider_drift", Path("scripts/lint-provider-drift.py"))
assert SPEC is not None and SPEC.loader is not None
lint = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(lint)

RECORD = "docs/evidence/pinned-area/record.md"
# Built from parts so this test file is not itself a finding.
BANNED = "storageClassName: " + "hcloud" + "-volumes\n"
CONTENT = "captured output quoting " + "hcloud" + "-volumes as evidence\n"


def git(root: Path, *args: str) -> None:
    subprocess.run(["git", "-C", str(root), *args], check=True, capture_output=True)


class PinnedHistoricalTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = Path(self.tmp.name)
        git(self.root, "init", "-q")
        git(self.root, "config", "user.email", "t@example.invalid")
        git(self.root, "config", "user.name", "t")
        self.addCleanup(self.tmp.cleanup)
        digest = hashlib.sha256(CONTENT.encode()).hexdigest()
        self.saved = lint.HISTORICAL_FILES
        lint.HISTORICAL_FILES = {RECORD: digest}
        self.addCleanup(setattr, lint, "HISTORICAL_FILES", self.saved)

    def write(self, rel: str, text: str) -> None:
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(text.encode())
        git(self.root, "add", "-f", rel)

    def run_lint(self) -> tuple[int, str]:
        out = io.StringIO()
        argv = sys.argv
        sys.argv = ["lint-provider-drift.py", "--root", str(self.root)]
        try:
            with contextlib.redirect_stdout(out):
                code = lint.main()
        finally:
            sys.argv = argv
        return code, out.getvalue()

    def test_exact_record_is_historical(self):
        self.write(RECORD, CONTENT)
        code, out = self.run_lint()
        self.assertEqual(code, 0, out)
        self.assertIn("HISTORICAL", out)

    def test_edited_record_fails(self):
        self.write(RECORD, CONTENT + "one more line\n")
        code, out = self.run_lint()
        self.assertNotEqual(code, 0)
        self.assertIn("no longer matches", out)

    def test_sibling_file_is_scanned(self):
        self.write(RECORD, CONTENT)
        self.write("docs/evidence/pinned-area/other.yaml", BANNED)
        code, out = self.run_lint()
        self.assertNotEqual(code, 0, out)

    def test_subdirectory_file_is_scanned(self):
        self.write(RECORD, CONTENT)
        self.write("docs/evidence/pinned-area/sub/pvc.yaml", BANNED)
        code, out = self.run_lint()
        self.assertNotEqual(code, 0, out)

    def test_marker_beside_pinned_record_is_an_error(self):
        self.write(RECORD, CONTENT)
        self.write("docs/evidence/pinned-area/.provider-drift-historical", "captured evidence quoting findings\n")
        code, out = self.run_lint()
        self.assertNotEqual(code, 0, out)
        self.assertIn("historical marker outside", out)

    def test_same_content_at_another_path_is_scanned(self):
        self.write(RECORD, CONTENT)
        self.write("docs/evidence/pinned-area/copy.md", CONTENT)
        code, out = self.run_lint()
        self.assertNotEqual(code, 0, out)

    def test_real_pin_names_an_existing_tracked_record(self):
        for rel in self.saved:
            self.assertTrue(Path(rel).is_file(), rel)
            self.assertEqual(hashlib.sha256(Path(rel).read_bytes()).hexdigest(), self.saved[rel], rel)


if __name__ == "__main__":
    unittest.main()
