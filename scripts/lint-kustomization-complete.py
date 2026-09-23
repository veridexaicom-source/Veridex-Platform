#!/usr/bin/env python3
"""Every manifest beside a kustomization.yaml must be listed in it.

A directory Argo CD renders through a plugin (ksops) is rendered from its
kustomization.yaml alone; the other files in the directory are invisible.
Two mistakes are then silent until they hurt:

  unlisted  a manifest added to the directory but not to `resources` is
            never applied, and nothing says so;
  dangling  an entry whose file was deleted or renamed breaks the render,
            and with automated prune a file dropped from the list is deleted
            from the cluster.

So for every kustomization.yaml under kubernetes/ and gitops/, each sibling
*.yaml must appear in `resources` or `generators`, or -- for *.enc.yaml --
in the `files` of a ksops generator listed there; and each local entry must
exist. Subdirectory entries (e.g. a nested kustomization) are checked for
existence only.
"""

from __future__ import annotations

import sys
from pathlib import Path

import yaml

ROOTS = ("kubernetes", "gitops")


def problems_for(kustomization: Path) -> list[str]:
    directory = kustomization.parent
    spec = yaml.safe_load(kustomization.read_text(encoding="utf-8")) or {}
    listed = [*spec.get("resources", []), *spec.get("generators", [])]
    problems, referenced = [], set()

    for entry in listed:
        if "://" in entry:
            continue
        target = (directory / entry).resolve()
        if not target.exists():
            problems.append(f"{kustomization}: lists {entry}, which does not exist")
            continue
        if target.parent == directory.resolve():
            referenced.add(target.name)

    for name in spec.get("generators", []):
        path = directory / name
        if not path.is_file():
            continue
        for doc in yaml.safe_load_all(path.read_text(encoding="utf-8")):
            if doc and doc.get("kind") == "ksops":
                for entry in doc.get("files", []):
                    target = (directory / entry).resolve()
                    if not target.exists():
                        problems.append(f"{path}: decrypts {entry}, which does not exist")
                    elif target.parent == directory.resolve():
                        referenced.add(target.name)

    for sibling in sorted(directory.glob("*.yaml")):
        if sibling.name != "kustomization.yaml" and sibling.name not in referenced:
            problems.append(f"{kustomization}: {sibling.name} is in the directory but not listed, so it is never rendered")
    return problems


def check(root: Path) -> list[str]:
    problems = []
    for base in ROOTS:
        for kustomization in sorted((root / base).rglob("kustomization.yaml")):
            problems.extend(problems_for(kustomization))
    return problems


def main() -> int:
    root = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(".")
    problems = check(root)
    for problem in problems:
        print(f"ERROR: {problem}")
    if problems:
        return 1
    count = sum(1 for base in ROOTS for _ in (root / base).rglob("kustomization.yaml"))
    print(f"kustomizations: {count} checked, every sibling manifest is listed and every entry exists.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
