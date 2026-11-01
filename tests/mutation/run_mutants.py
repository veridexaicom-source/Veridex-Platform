#!/usr/bin/env python3
"""Run a committed list of mutants against a script and report any the tests fail to kill.

    python3 tests/mutation/run_mutants.py check_node_identity
    python3 tests/mutation/run_mutants.py lint_address_register --jobs 6
    python3 tests/mutation/run_mutants.py check_node_identity --list

A spec is tests/mutation/mutants_<name>.py with:
    TARGET   repository-relative path of the script to mutate
    TESTS    repository-relative test files to run (python -m unittest)
    MUTANTS  list of (name, old, new): `old` must occur exactly once in TARGET

The runner never touches the working tree. It clones the repository HEAD into one
temporary clone per job, overlays the working tree's modified and untracked files
(so unreleased work is mutated too), checks that the unmutated tests pass, then
applies one mutant at a time in a clone and runs the tests. A mutant is KILLED only when
the tests fail; SURVIVED when they pass; STALE when its `old` text does not occur exactly
once (the list is out of date); NOOP when `new` equals `old`; INVALID when the mutated
source does not compile (a syntax error proves nothing); TIMEOUT when the tests hang (a
hang is not a kill); BASELINE when the unmutated tests fail in that clone. Exit 0 only
when every mutant is KILLED. Unit 11 plan: docs/Engineering Documents/
unit-11-node-identity-plan.md (EG1, EG2; Tier 2 finding T2-9).
"""

from __future__ import annotations

import argparse
import importlib.util
import os
import pathlib
import shutil
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor

sys.dont_write_bytecode = True  # loading a spec must not leave __pycache__ in the repository it reads

# MUTANTS_REPO lets the runner's own tests point it at a small throwaway repository.
REPO = pathlib.Path(os.environ.get("MUTANTS_REPO") or pathlib.Path(__file__).resolve().parents[2])
SPEC_DIR = REPO / "tests" / "mutation" if os.environ.get("MUTANTS_REPO") else pathlib.Path(__file__).resolve().parent
TIMEOUT_SECONDS = int(os.environ.get("MUTANTS_TIMEOUT") or 600)


def load_spec(name: str):
    path = SPEC_DIR / f"mutants_{name}.py"
    if not path.is_file():
        raise SystemExit(f"no mutant spec {path.name}; available: "
                         + ", ".join(sorted(p.stem.removeprefix("mutants_") for p in SPEC_DIR.glob("mutants_*.py"))))
    spec = importlib.util.spec_from_file_location(f"mutants_{name}", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    for attribute in ("TARGET", "TESTS", "MUTANTS"):
        if not hasattr(module, attribute):
            raise SystemExit(f"{path.name} lacks {attribute}")
    return module


def git(*args: str, cwd: pathlib.Path = REPO, check: bool = True) -> subprocess.CompletedProcess:
    return subprocess.run(["git", "-c", "core.autocrlf=false", *args], cwd=cwd, capture_output=True, check=check)


def make_clone(destination: pathlib.Path) -> None:
    git("clone", "-q", "--no-hardlinks", str(REPO), str(destination))
    listing = git("ls-files", "-z", "-m", "-o", "--exclude-standard").stdout.decode("utf-8")
    for rel in filter(None, listing.split("\0")):
        source = REPO / rel
        if source.is_file():
            target = destination / rel
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(source, target)


def read_lf(path: pathlib.Path) -> str:
    return path.read_bytes().decode("utf-8").replace("\r\n", "\n")


def run_tests(clone: pathlib.Path, tests: list[str]) -> str:
    """"pass", "fail" or "timeout"."""
    env = dict(os.environ, PYTHONDONTWRITEBYTECODE="1")
    try:
        result = subprocess.run([sys.executable, "-m", "unittest", *tests], cwd=clone, env=env,
                                capture_output=True, timeout=TIMEOUT_SECONDS)
    except subprocess.TimeoutExpired:
        return "timeout"
    return "pass" if result.returncode == 0 else "fail"


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("spec")
    parser.add_argument("--jobs", type=int, default=4)
    parser.add_argument("--list", action="store_true", help="print the mutant names and exit")
    args = parser.parse_args()
    spec = load_spec(args.spec)
    mutants = list(spec.MUTANTS)
    names = [name for name, _, _ in mutants]
    if len(set(names)) != len(names):
        raise SystemExit("duplicate mutant names")
    if args.list:
        print("\n".join(names))
        return 0

    jobs = max(1, min(args.jobs, len(mutants)))
    head = git("rev-parse", "HEAD").stdout.decode().strip()
    dirty = bool(git("status", "--porcelain").stdout.strip())
    print(f"spec {args.spec}: {len(mutants)} mutants, base {head[:8]}{' + working-tree changes' if dirty else ''}")
    work = pathlib.Path(tempfile.mkdtemp(prefix="mutants-"))
    try:
        clones = []
        for index in range(jobs):
            clone = work / f"clone{index}"
            make_clone(clone)
            clones.append(clone)
        original = read_lf(clones[0] / spec.TARGET)

        def apply(job: int, mutant: tuple[str, str, str]) -> tuple[str, str]:
            name, old, new = mutant
            if original.count(old) != 1:
                return name, f"STALE (anchor occurs {original.count(old)} times)"
            if new == old:
                return name, "NOOP"
            mutated = original.replace(old, new, 1)
            try:
                compile(mutated, spec.TARGET, "exec")
            except (SyntaxError, ValueError):
                return name, "INVALID"
            clone = clones[job]
            (clone / spec.TARGET).write_bytes(mutated.encode("utf-8"))
            outcome = run_tests(clone, list(spec.TESTS))
            (clone / spec.TARGET).write_bytes(original.encode("utf-8"))
            return name, {"fail": "KILLED", "pass": "SURVIVED", "timeout": "TIMEOUT"}[outcome]

        # One worker per clone; each takes every jobs-th mutant, so no clone is shared.
        def worker(job: int) -> list[tuple[int, tuple[str, str]]]:
            mine = list(range(job, len(mutants), jobs))
            if mine and run_tests(clones[job], list(spec.TESTS)) != "pass":
                return [(i, (mutants[i][0], "BASELINE")) for i in mine]
            return [(i, apply(job, mutants[i])) for i in mine]

        with ThreadPoolExecutor(max_workers=jobs) as pool:
            collected = [item for chunk in pool.map(worker, range(jobs)) for item in chunk]
        results = [result for _, result in sorted(collected)]
    finally:
        shutil.rmtree(work, ignore_errors=True)

    for name, verdict in results:
        print(f"{verdict:9} {name}")
    count = lambda verdict: sum(1 for _, v in results if v.startswith(verdict))
    print(f"mutants: {len(results)}  killed: {count('KILLED')}  survived: {count('SURVIVED')}  stale: {count('STALE')}"
          f"  noop: {count('NOOP')}  invalid: {count('INVALID')}  timeout: {count('TIMEOUT')}  baseline: {count('BASELINE')}")
    return 0 if count("KILLED") == len(results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
