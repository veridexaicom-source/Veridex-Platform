#!/usr/bin/env python3
"""Validate that every supported harness delegates to the universal workflow.

Adapters are discovery layers only, so each is pinned to an exact canonical
text instead of being screened for forbidden words: any byte of drift (extra
rule, synonym, look-alike character, hidden comment, changed link) fails. The
workflow doc is pinned by SHA-256 and the AGENTS.md section by exact text.
An intentional change to any pinned file must update the pin below in the same
reviewed change, which is the point.
"""

from __future__ import annotations

import hashlib
import os
from pathlib import Path
import re
import sys


ROOT = Path(__file__).resolve().parents[1]
STANDARD = "docs/plan-and-phase-standard.md"
WORKFLOW = "docs/build-workflow.md"
AGENTS = "AGENTS.md"
AGENTS_HEADING = "## Universal Build Phase"
CODEX_ADAPTER = ".codex/skills/build-phase/SKILL.md"
CLAUDE_ADAPTER = ".claude/commands/build-phase.md"
ADAPTERS = (CODEX_ADAPTER, CLAUDE_ADAPTER, ".kilocode/workflows/build-phase.md", ".kilo/command/build-phase.md")
# The Codex skill directory may hold nothing but its SKILL.md.
CODEX_SKILL_FILES = ("SKILL.md",)

WORKFLOW_SHA256 = "8103283b746e434407e2df728aed922e32494c265dd44b06c480bd2f1a5dfd7a"

STATES = (
    "- **Specified:** present in the architecture.",
    "- **Coded:** substantive source exists.",
    "- **Declared:** GitOps manifests exist and are reachable from a parent application.",
    "- **Reconciled:** an Argo CD `Application` exists in the target cluster.",
    "- **Running:** desired workloads are available and Services have ready EndpointSlices.",
    "- **Verified:** the unit-specific functional and failure tests pass with retained evidence.",
)

AGENTS_SECTION = """## Universal Build Phase

For a request to build or complete a phase or unit, act in the **Builder** role
and follow [`docs/build-workflow.md`](docs/build-workflow.md). That procedure
directly inherits the authoritative
[`docs/plan-and-phase-standard.md`](docs/plan-and-phase-standard.md).

The request must identify exactly one phase or unit. Harness-specific files are
thin discovery adapters only; they must not redefine lifecycle, maturity,
evidence, review, authorization, or closure requirements.
"""

TEMPLATES = {
    ".codex/skills/build-phase/SKILL.md": """---
name: build-phase
description: Build exactly one Veridex phase or unit through its measured Exit Gates using the repository-owned universal workflow. Use when asked to build or complete a phase/unit or run the build-phase workflow.
---

# Build Phase

Act in the `Builder` role.

Read and follow, in order:

1. [`AGENTS.md`](../../../AGENTS.md)
2. [`docs/plan-and-phase-standard.md`](../../../docs/plan-and-phase-standard.md)
3. [`docs/build-workflow.md`](../../../docs/build-workflow.md)
4. The selected governing plan and phase/unit packet.

Validate that the request identifies exactly one phase or unit before changing
files. Treat `docs/plan-and-phase-standard.md` as authoritative and this file as
a thin Codex discovery adapter. Use equivalent Codex tools for the capabilities
named by the universal workflow, preserve unrelated work, and stop at every
authorization boundary.
""",
    ".claude/commands/build-phase.md": """# build-phase

Act in the `Builder` role and build exactly one phase or unit supplied in
`$ARGUMENTS`.

Read and follow, in order:

1. [`AGENTS.md`](../../AGENTS.md)
2. [`docs/plan-and-phase-standard.md`](../../docs/plan-and-phase-standard.md)
3. [`docs/build-workflow.md`](../../docs/build-workflow.md)
4. The selected governing plan and phase/unit packet.

Validate that `$ARGUMENTS` resolves to exactly one phase or unit before changing
files. The standard is authoritative; this command is only a Claude Code
discovery and argument-passing adapter. Preserve unrelated work and stop at
every authorization boundary.
""",
    ".kilocode/workflows/build-phase.md": """# build-phase

Act in the `Builder` role and build exactly one phase or unit named by the
workflow argument.

Read and follow, in order:

1. [`AGENTS.md`](../../AGENTS.md)
2. [`docs/plan-and-phase-standard.md`](../../docs/plan-and-phase-standard.md)
3. [`docs/build-workflow.md`](../../docs/build-workflow.md)
4. The selected governing plan and phase/unit packet.

Validate that the argument resolves to exactly one phase or unit before
changing files. The standard is authoritative; this workflow is only a Kilo
Code discovery and argument-passing adapter. Preserve unrelated work and stop
at every authorization boundary.
""",
    ".kilo/command/build-phase.md": """# build-phase

Act in the `Builder` role and build exactly one phase or unit named by the
command argument.

Read and follow, in order:

1. [`AGENTS.md`](../../AGENTS.md)
2. [`docs/plan-and-phase-standard.md`](../../docs/plan-and-phase-standard.md)
3. [`docs/build-workflow.md`](../../docs/build-workflow.md)
4. The selected governing plan and phase/unit packet.

Validate that the argument resolves to exactly one phase or unit before
changing files. The standard is authoritative; this compatibility command is
only a Kilo discovery and argument-passing adapter. Preserve unrelated work and
stop at every authorization boundary.
""",
}


def relative_target(path: str, target: str) -> str:
    """Return the POSIX relative path from an adapter's directory to target."""
    adapter_dir = (ROOT / path).parent
    return Path(os.path.relpath(ROOT / target, adapter_dir)).as_posix()


def read(path: str) -> str:
    return (ROOT / path).read_bytes().decode("utf-8").replace("\r\n", "\n")


def check_adapter(path: str, errors: list[str]) -> None:
    file = ROOT / path
    if file.is_symlink():
        errors.append(f"{path}: must be a regular file, not a symlink")
    try:
        text = read(path)
    except UnicodeDecodeError:
        errors.append(f"{path}: is not valid UTF-8")
        return
    if text != TEMPLATES[path]:
        errors.append(f"{path}: differs from the pinned adapter template (adapters are discovery layers only)")
    # The templates themselves must keep the contract links resolving.
    for target in (AGENTS, STANDARD, WORKFLOW):
        if f"]({relative_target(path, target)})" not in TEMPLATES[path]:
            errors.append(f"{path}: pinned template does not link {target}")


def check_codex_directory(errors: list[str]) -> None:
    directory = (ROOT / CODEX_ADAPTER).parent
    present = sorted(p.relative_to(directory).as_posix() for p in directory.rglob("*"))
    if present != sorted(CODEX_SKILL_FILES):
        errors.append(f"{directory.relative_to(ROOT).as_posix()}: must contain only {list(CODEX_SKILL_FILES)}, found {present}")


def check_workflow(errors: list[str]) -> None:
    digest = hashlib.sha256(read(WORKFLOW).encode("utf-8")).hexdigest()
    if digest != WORKFLOW_SHA256:
        errors.append(f"{WORKFLOW}: differs from the pinned revision (update WORKFLOW_SHA256 in the same reviewed change)")


def check_standard(errors: list[str]) -> None:
    text = read(STANDARD)
    block = "\n".join(STATES) + "\n"
    if text.count(block) < 2:
        errors.append(f"{STANDARD}: the six maturity-state definitions must appear exactly and contiguously in both the lifecycle and scaffold sections")


def check_agents(errors: list[str]) -> None:
    text = read(AGENTS)
    headings = re.findall(r"^" + re.escape(AGENTS_HEADING) + r"[ \t]*$", text, re.MULTILINE)
    if len(headings) != 1 or text.count(AGENTS_HEADING) != 1:
        errors.append(f"{AGENTS}: must contain exactly one '{AGENTS_HEADING}' heading")
        return
    start = text.index(AGENTS_HEADING)
    following = re.search(r"^## ", text[start + len(AGENTS_HEADING) :], re.MULTILINE)
    actual = text[start : start + len(AGENTS_HEADING) + (following.start() if following else len(text))]
    if actual.rstrip("\n") != AGENTS_SECTION.rstrip("\n"):
        errors.append(f"{AGENTS}: '{AGENTS_HEADING}' section differs from the pinned text")


def main() -> int:
    errors: list[str] = []

    for required in (AGENTS, STANDARD, WORKFLOW, *ADAPTERS):
        if not (ROOT / required).is_file():
            errors.append(f"missing required file: {required}")

    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1

    check_standard(errors)
    check_workflow(errors)
    check_agents(errors)
    check_codex_directory(errors)
    for adapter in ADAPTERS:
        check_adapter(adapter, errors)

    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1

    print("build-phase adapters: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
