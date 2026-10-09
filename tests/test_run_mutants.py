"""Tests for tests/mutation/run_mutants.py (unit 11, Tier 2 T2-9 and re-review runner notes).

The runner is pointed at a tiny throwaway git repository (MUTANTS_REPO) so every verdict can
be produced on purpose: KILLED, SURVIVED, STALE, NOOP, INVALID, TIMEOUT and BASELINE, plus the
exit code, the repeatability and the rule that the runner never touches the repository it reads.
"""

import os
import pathlib
import subprocess
import sys
import tempfile
import unittest

RUNNER = pathlib.Path(__file__).resolve().parent / "mutation" / "run_mutants.py"

SCRIPT = "def f(x):\n    return x + 1\n\n\ndef unused():\n    return 1\n"
TEST = ("import importlib.util, pathlib, unittest\n"
        "spec = importlib.util.spec_from_file_location('demo', pathlib.Path(__file__).resolve().parents[1] / 'scripts' / 'demo.py')\n"
        "demo = importlib.util.module_from_spec(spec)\nspec.loader.exec_module(demo)\n\n\n"
        "class T(unittest.TestCase):\n    def test_f(self):\n        self.assertEqual(demo.f(1), 2)\n\n\n"
        "if __name__ == '__main__':\n    unittest.main()\n")
SPEC = ('TARGET = "scripts/demo.py"\nTESTS = ["tests/test_demo.py"]\nMUTANTS = [\n'
        '    ("killed", "x + 1", "x + 2"),\n'
        '    ("survived", "return 1", "return 2"),\n'
        '    ("stale", "no such text", "x"),\n'
        '    ("noop", "x + 1", "x + 1"),\n'
        '    ("invalid", "return x + 1", "return x +"),\n'
        '    ("timeout", "return x + 1", "while True: pass"),\n'
        ']\n')
FAILING_TEST = TEST.replace("demo.f(1), 2", "demo.f(1), 99")


def git(root, *args):
    subprocess.run(["git", "-C", str(root), "-c", "user.name=t", "-c", "user.email=t@t", "-c", "core.autocrlf=false",
                    *args], check=True, capture_output=True)


class RunnerTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name)
        for rel, text in (("scripts/demo.py", SCRIPT), ("tests/test_demo.py", TEST),
                          ("tests/mutation/mutants_demo.py", SPEC)):
            path = self.root / rel
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(text, encoding="utf-8", newline="\n")
        git(self.root, "init", "-q")
        git(self.root, "add", "-A")
        git(self.root, "commit", "-q", "-m", "base")

    def tearDown(self):
        self.tmp.cleanup()

    def run_runner(self, spec="demo", jobs="2", timeout="4"):
        env = dict(os.environ, MUTANTS_REPO=str(self.root), MUTANTS_TIMEOUT=timeout)
        result = subprocess.run([sys.executable, str(RUNNER), spec, "--jobs", jobs], env=env, capture_output=True,
                                text=True, timeout=300)
        verdicts = {}
        for line in result.stdout.splitlines():
            words = line.split()
            if words and words[0] in {"KILLED", "SURVIVED", "STALE", "NOOP", "INVALID", "TIMEOUT", "BASELINE"}:
                verdicts[words[-1]] = words[0]  # the name is last; STALE adds "(anchor occurs n times)" before it
        return result, verdicts

    def test_every_verdict_is_reported_and_the_exit_code_is_nonzero(self):
        result, verdicts = self.run_runner()
        self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
        self.assertEqual(verdicts, {"killed": "KILLED", "survived": "SURVIVED", "stale": "STALE", "noop": "NOOP",
                                    "invalid": "INVALID", "timeout": "TIMEOUT"})
        self.assertIn("mutants: 6  killed: 1  survived: 1  stale: 1  noop: 1  invalid: 1  timeout: 1  baseline: 0",
                      result.stdout)

    def test_exit_zero_only_when_every_mutant_is_killed(self):
        (self.root / "tests/mutation/mutants_demo.py").write_text(
            'TARGET = "scripts/demo.py"\nTESTS = ["tests/test_demo.py"]\nMUTANTS = [("killed", "x + 1", "x + 2")]\n',
            encoding="utf-8", newline="\n")
        git(self.root, "commit", "-q", "-am", "only killed")
        result, verdicts = self.run_runner()
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertEqual(verdicts, {"killed": "KILLED"})

    def test_failing_baseline_blocks_every_mutant(self):
        (self.root / "tests/test_demo.py").write_text(FAILING_TEST, encoding="utf-8", newline="\n")
        git(self.root, "commit", "-q", "-am", "failing baseline")
        result, verdicts = self.run_runner()
        self.assertEqual(result.returncode, 1)
        self.assertEqual(set(verdicts.values()), {"BASELINE"})
        self.assertEqual(len(verdicts), 6)

    def test_working_tree_changes_are_mutated_and_the_repository_is_untouched(self):
        script = self.root / "scripts/demo.py"
        script.write_text(SCRIPT.replace("x + 1", "x + 1  # edited"), encoding="utf-8", newline="\n")  # uncommitted
        before = subprocess.run(["git", "-C", str(self.root), "status", "--porcelain"], capture_output=True,
                                text=True).stdout
        result, verdicts = self.run_runner()
        after = subprocess.run(["git", "-C", str(self.root), "status", "--porcelain"], capture_output=True,
                               text=True).stdout
        self.assertEqual(before, after)
        self.assertEqual(script.read_text(encoding="utf-8"), SCRIPT.replace("x + 1", "x + 1  # edited"))
        self.assertIn("working-tree changes", result.stdout)
        self.assertEqual(verdicts["killed"], "KILLED")

    def test_results_do_not_depend_on_the_job_count(self):
        _, one = self.run_runner(jobs="1")
        _, three = self.run_runner(jobs="3")
        self.assertEqual(one, three)

    def test_list_prints_the_names_and_runs_nothing(self):
        env = dict(os.environ, MUTANTS_REPO=str(self.root))
        result = subprocess.run([sys.executable, str(RUNNER), "demo", "--list"], env=env, capture_output=True,
                                text=True, timeout=60)
        self.assertEqual(result.stdout.split(), ["killed", "survived", "stale", "noop", "invalid", "timeout"])

    def test_unknown_spec_and_duplicate_names_are_rejected(self):
        result, _ = self.run_runner(spec="nope")
        self.assertNotEqual(result.returncode, 0)
        (self.root / "tests/mutation/mutants_dup.py").write_text(
            'TARGET = "scripts/demo.py"\nTESTS = ["tests/test_demo.py"]\nMUTANTS = [("a", "x + 1", "x + 2"), ("a", "x + 1", "x + 3")]\n',
            encoding="utf-8", newline="\n")
        git(self.root, "add", "-A")
        git(self.root, "commit", "-q", "-m", "dup")
        result, _ = self.run_runner(spec="dup")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("duplicate mutant names", result.stdout + result.stderr)


if __name__ == "__main__":
    unittest.main()
