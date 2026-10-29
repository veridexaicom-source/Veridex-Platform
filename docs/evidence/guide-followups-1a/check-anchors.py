#!/usr/bin/env python3
"""Fail when a relative markdown link or anchor in the given files has no target.

Usage: python -I check-anchors.py FILE [FILE ...]   (run from the repository root)

Reads reference definitions (`[label]: path#anchor`) and inline links
(`](path#anchor)`), resolves each path against the file that holds it, and
checks that the target file exists and that the anchor matches a heading in
it, using GitHub's heading slug rules (lower case, backticks and punctuation
removed, spaces to hyphens). It also fails on a reference label that is used
but never defined. External links (http, https, mailto) are skipped. It does
not check item-number citations such as "2A.6" in prose, a duplicate heading
(GitHub adds a -1 suffix), or anything that is not a link.
Exit 0 when every link resolves, 1 otherwise. It is a read-only helper, not a
protected gate: it is not pinned and not run in CI.
"""

from pathlib import Path
import re
import sys


def slug(heading: str) -> str:
    text = heading.strip().lower().replace("`", "")
    text = re.sub(r"[^\w\- ]", "", text)
    return text.replace(" ", "-")


def anchors(path: Path) -> set[str]:
    found: set[str] = set()
    in_fence = False
    for line in path.read_text(encoding="utf-8").splitlines():
        if line.lstrip().startswith("```"):
            in_fence = not in_fence
            continue
        match = None if in_fence else re.match(r"#{1,6}\s+(.*)", line)
        if match:
            found.add(slug(match.group(1)))
    return found


def targets(text: str):
    for match in re.finditer(r"^\[[^\]]+\]:\s*(\S+)", text, re.M):
        yield match.group(1)
    for match in re.finditer(r"\]\(([^)\s]+)\)", text):
        yield match.group(1)


def main(files: list[str]) -> int:
    errors: list[str] = []
    for name in files:
        source = Path(name)
        text = source.read_text(encoding="utf-8")
        defined = set(re.findall(r"^\[([^\]]+)\]:", text, re.M))
        for label in sorted(set(re.findall(r"\]\[([^\]]+)\]", text)) - defined):
            errors.append(f"{name}: [{label}]: reference used but never defined")
        for target in targets(text):
            if re.match(r"(https?|mailto):", target):
                continue
            file_part, _, anchor = target.partition("#")
            destination = (source.parent / file_part).resolve() if file_part else source.resolve()
            if not destination.is_file():
                errors.append(f"{name}: {target}: no file {file_part}")
            elif anchor and anchor not in anchors(destination):
                errors.append(f"{name}: {target}: no heading with that anchor")
    for error in errors:
        print(error)
    if not errors:
        print("Anchor check passed.")
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
