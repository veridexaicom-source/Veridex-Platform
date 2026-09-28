#!/usr/bin/env python3
"""Gate 33: the Wave 5 / Wave 6 split stays true.

    python3 scripts/check-wave5-wave6-resolution.py            # repository
    python3 scripts/check-wave5-wave6-resolution.py --live     # + live Argo CD

docs/architecture/wave5-wave6-resolution.md decides that Wave 5
`veridex-workers` holds NATS/Temporal *clients* and Wave 6
`veridex-messaging` holds their *backing infrastructure*. Gate 33's stop
condition fails if the rollout table lists a namespace under two waves, or if
the resolution disagrees with the Argo CD Applications. This check fails
closed on either:

  1. namespace-map.yaml puts veridex-workers in wave 5 and
     veridex-messaging in wave 6; the namespace-map.md rollout table lists
     every namespace in exactly one row, with the wave the map gives it.
  2. The `nats` and `temporal` Applications exist exactly once, source the
     paths the resolution names, and target veridex-messaging. No other
     Application sources a messaging/workflow platform path.
  3. Every registered controller in veridex-messaging belongs to the
     backing workloads (nats-jetstream, temporal-server); the Temporal/NATS
     client workloads are registered to veridex-workers.
  4. The resolution document names each Application with its destination.
  5. The plan's own Namespace rollout order table states the split: its
     Wave 5 and Wave 6 rows match the pinned Gate 33 wording exactly.
  6. --live: the cluster's Argo CD `nats` and `temporal` Applications target
     veridex-messaging, and no Application targets veridex-workers with a
     messaging/workflow source path.
"""

from __future__ import annotations

import argparse
import json
import re
import subprocess
import sys
from pathlib import Path

import yaml

CLIENT_NS = "veridex-workers"
BACKING_NS = "veridex-messaging"
APPS = {
    "nats": "kubernetes/platform/messaging/nats",
    "temporal": "kubernetes/platform/workflow/temporal",
}
BACKING_PATH_PREFIXES = ("kubernetes/platform/messaging", "kubernetes/platform/workflow")
BACKING_WORKLOADS = {"nats-jetstream", "temporal-server"}
CLIENT_WORKLOADS = {"temporal-workers"}
RESOLUTION = Path("docs/architecture/wave5-wave6-resolution.md")
MAP_MD = Path("docs/architecture/namespace-map.md")
MAP_YAML = Path("docs/architecture/namespace-map.yaml")
WORKLOADS = Path("docs/architecture/workload-namespace-map.yaml")
PLAN = Path("docs/Engineering Documents/Initial Stages Plan.txt")
PLAN_TABLE_HEADER = "Wave\tNamespaces or services\tReason"
# The plan's Wave 5 and Wave 6 "Namespaces or services" cells, pinned exactly
# as amended at Gate 33 (plan commit 3059e18). A substring test passed a
# row that named the namespace only inside a negation (Tier 2 review, third
# pass); prose cannot be judged by a script, so the approved wording is
# pinned whole. Rewording either row is a change to this check, reviewed as
# one.
PLAN_ROWS = {
    "5": "Temporal workers and NATS clients \u2014 client side only, namespace veridex-workers; "
         "no NATS or Temporal server runs here (Gate 33)",
    "6": "Data\u2011plane namespaces \u2014 backing infrastructure only; NATS JetStream and Temporal "
         "Server run in veridex-messaging, with no application workers (Gate 33; "
         "docs/architecture/wave5-wave6-resolution.md)",
}


def load_all(path: Path):
    return [d for d in yaml.safe_load_all(path.read_text(encoding="utf-8")) if isinstance(d, dict)]


def check_waves(root: Path, errors: list[str]) -> None:
    spec = load_all(root / MAP_YAML)[0].get("spec") or {}
    waves = {e["name"]: str(e["wave"]) for e in spec.get("namespaces") or []}
    if waves.get(CLIENT_NS) != "5":
        errors.append(f"{MAP_YAML}: {CLIENT_NS} must be wave 5, is {waves.get(CLIENT_NS)!r}")
    if waves.get(BACKING_NS) != "6":
        errors.append(f"{MAP_YAML}: {BACKING_NS} must be wave 6, is {waves.get(BACKING_NS)!r}")
    # Every table row whose first cell is a wave number counts, with or
    # without backticks, and every namespace-shaped token in its second cell
    # counts: a duplicate cannot hide in plain text or share a cell.
    rows: dict[str, list[str]] = {}
    for line in (root / MAP_MD).read_text(encoding="utf-8").splitlines():
        cells = [c.strip() for c in line.strip().strip("|").split("|")]
        if len(cells) < 2 or not line.lstrip().startswith("|") or not re.fullmatch(r"\d+", cells[0]):
            continue
        for ns in re.findall(r"[a-z0-9][a-z0-9-]*[a-z0-9]", cells[1]):
            rows.setdefault(ns, []).append(cells[0])
    if not rows:
        errors.append(f"{MAP_MD}: no rollout table rows found")
    for ns, found in sorted(rows.items()):
        if len(found) != 1:
            errors.append(f"{MAP_MD}: {ns} appears in {len(found)} rows (waves {found}); a namespace belongs to one wave")
        elif ns in waves and found[0] != waves[ns]:
            errors.append(f"{MAP_MD}: {ns} is wave {found[0]} in the table but {waves[ns]} in {MAP_YAML}")
    for ns in (CLIENT_NS, BACKING_NS):
        if ns not in rows:
            errors.append(f"{MAP_MD}: rollout table has no row for {ns}")


def flatten(docs):
    """Unwrap `kind: List` (and any `*List`) into its items, nested lists
    included: kubectl and Argo CD apply each item as its own object, so an
    Application inside a List is as real as one outside (Tier 2 review,
    finding T2-5). A List that contains itself (YAML anchor) is entered once."""
    out, entered = [], set()

    def walk(doc):
        if isinstance(doc, dict) and str(doc.get("kind", "")).endswith("List") and isinstance(doc.get("items"), list):
            if id(doc) in entered:
                return
            entered.add(id(doc))
            for item in doc["items"]:
                walk(item)
        elif isinstance(doc, dict):
            out.append(doc)

    for d in docs:
        walk(d)
    return out


def applications(root: Path):
    # The root Application is a recursive directory source: Argo CD renders
    # .yaml, .yml and .json there, and Jsonnet too. JSON is read like YAML;
    # Jsonnet cannot be rendered here, so any is refused (Tier 2 review, T2-7).
    for path in sorted((root / "gitops").rglob("*")):
        if path.suffix in {".jsonnet", ".libsonnet"}:
            yield path, {"kind": "Unparseable", "error": "Jsonnet is rendered by Argo CD but cannot be checked here"}
            continue
        if path.suffix not in {".yaml", ".yml", ".json"} or not path.is_file():
            continue
        try:
            raw = [d for d in yaml.safe_load_all(path.read_text(encoding="utf-8")) if d is not None]
            # A top-level document that is not a map (a bare array, a scalar)
            # is neither skipped nor guessed at: refuse it (Tier 2 review, T2-8).
            if any(not isinstance(d, dict) for d in raw):
                yield path, {"kind": "Unparseable", "error": "a top-level document is not a map (bare array or scalar)"}
                continue
            docs = flatten(raw)
        except yaml.YAMLError as exc:
            yield path, {"kind": "Unparseable", "error": str(exc)}
            continue
        for doc in docs:
            if doc.get("kind") in ("Application", "ApplicationSet"):
                yield path, doc


def app_paths(spec: dict) -> list[str]:
    sources = [spec.get("source") or {}] + list(spec.get("sources") or [])
    return [str(s.get("path", "")).rstrip("/") for s in sources if s]


def check_applications(root: Path, errors: list[str]) -> None:
    seen = {name: 0 for name in APPS}
    for path, doc in applications(root):
        rel = path.relative_to(root).as_posix()
        if doc.get("kind") == "Unparseable":
            errors.append(f"{rel}: cannot parse ({doc['error']})")
            continue
        name = (doc.get("metadata") or {}).get("name")
        spec = doc.get("spec") or {}
        if doc.get("kind") == "ApplicationSet":
            # A generator fills placeholders at reconcile time, so a templated
            # path or destination could render onto a messaging path or into
            # veridex-workers. It cannot be judged here: refuse it.
            if spec.get("templatePatch") or "{{" in json.dumps(spec):
                errors.append(f"{rel}: ApplicationSet {name} is templated; its targets cannot be checked statically")
                continue
            spec = ((spec.get("template") or {}).get("spec")) or {}
        # Only a repository path can be judged. A Helm chart source, or any
        # source without a path, could install a NATS or Temporal server
        # under any name and namespace (Tier 2 review, finding 1): refuse it.
        sources = [spec.get("source") or {}] + list(spec.get("sources") or [])
        if any(src and ("chart" in src or not src.get("path")) for src in sources):
            errors.append(f"{rel}: {doc.get('kind')} {name} has a source with no repository path "
                          f"(chart or pathless); it cannot be checked against the resolution")
            continue
        paths = app_paths(spec)
        dest = (spec.get("destination") or {}).get("namespace")
        if doc.get("kind") == "Application" and name in APPS:
            seen[name] += 1
            if paths != [APPS[name]]:
                errors.append(f"{rel}: Application {name} sources {paths}, resolution names {APPS[name]}")
            if dest != BACKING_NS:
                errors.append(f"{rel}: Application {name} targets {dest!r}, must be {BACKING_NS}")
            continue
        if any(p.startswith(BACKING_PATH_PREFIXES) for p in paths):
            errors.append(f"{rel}: {doc.get('kind')} {name} sources a messaging/workflow platform path {paths}; "
                          f"only the nats and temporal Applications may")
    for name, count in seen.items():
        if count != 1:
            errors.append(f"gitops/: expected exactly one Application {name}, found {count}")


def check_workloads(root: Path, errors: list[str]) -> None:
    spec = load_all(root / WORKLOADS)[0].get("spec") or {}
    arch = {w["name"]: w["namespace"] for w in spec.get("workloads") or []}
    for w in sorted(BACKING_WORKLOADS):
        if arch.get(w) != BACKING_NS:
            errors.append(f"{WORKLOADS}: workload {w} must map to {BACKING_NS}, maps to {arch.get(w)!r}")
    for w in sorted(CLIENT_WORKLOADS):
        if arch.get(w) != CLIENT_NS:
            errors.append(f"{WORKLOADS}: workload {w} must map to {CLIENT_NS}, maps to {arch.get(w)!r}")
    for item in spec.get("deployedResources") or []:
        if item.get("namespace") == BACKING_NS and item.get("workload") not in BACKING_WORKLOADS:
            errors.append(f"{WORKLOADS}: {item.get('kind')}/{item.get('name')} ({item.get('workload')}) is registered in "
                          f"{BACKING_NS}, which holds backing infrastructure only; clients belong in {CLIENT_NS}")
        # The symmetric rule (Tier 2 review, finding 2): a NATS or Temporal
        # server is never registered anywhere but veridex-messaging.
        if item.get("workload") in BACKING_WORKLOADS and item.get("namespace") != BACKING_NS:
            errors.append(f"{WORKLOADS}: {item.get('kind')}/{item.get('name')} is backing workload "
                          f"{item.get('workload')} registered in {item.get('namespace')!r}; "
                          f"NATS and Temporal servers run only in {BACKING_NS}")


def check_document(root: Path, errors: list[str]) -> None:
    text = (root / RESOLUTION).read_text(encoding="utf-8")
    if "Deliberate split" not in text:
        errors.append(f"{RESOLUTION}: does not state the decision (\"Deliberate split\")")
    for name, path in APPS.items():
        row = re.search(rf"^\|\s*`{name}`\s*\|\s*`{re.escape(path)}`\s*\|\s*`{BACKING_NS}`\s*\|", text, re.M)
        if not row:
            errors.append(f"{RESOLUTION}: no table row naming Application {name}, {path}, {BACKING_NS}")


def check_plan_table(root: Path, errors: list[str]) -> None:
    lines = (root / PLAN).read_text(encoding="utf-8").splitlines()
    starts = [i for i, line in enumerate(lines) if line.strip() == PLAN_TABLE_HEADER]
    if len(starts) != 1:
        errors.append(f"{PLAN}: expected one Namespace rollout order table header, found {len(starts)}")
        return
    rows = {}
    for line in lines[starts[0] + 1:]:
        cells = line.split("\t")
        if len(cells) < 2 or not cells[0].strip().isdigit():
            break
        if cells[0].strip() in rows:
            errors.append(f"{PLAN}: rollout table lists wave {cells[0].strip()} twice")
        rows[cells[0].strip()] = cells[1]
    for wave, want in PLAN_ROWS.items():
        text = rows.get(wave)
        if text is None:
            errors.append(f"{PLAN}: rollout table has no wave {wave} row")
        elif text != want:
            errors.append(f"{PLAN}: rollout table wave {wave} differs from the pinned Gate 33 wording: {text!a}")


def check_live(errors: list[str]) -> None:
    r = subprocess.run(["kubectl", "-n", "argocd", "get", "applications.argoproj.io", "-o", "json"],
                       capture_output=True, text=True)
    if r.returncode != 0:
        errors.append(f"live: kubectl failed: {r.stderr.strip()}")
        return
    live = {a["metadata"]["name"]: a for a in json.loads(r.stdout)["items"]}
    for name, path in APPS.items():
        app = live.get(name)
        if not app:
            errors.append(f"live: Application {name} is missing")
            continue
        spec = app.get("spec") or {}
        if (spec.get("destination") or {}).get("namespace") != BACKING_NS:
            errors.append(f"live: Application {name} targets {(spec.get('destination') or {}).get('namespace')!r}")
        if app_paths(spec) != [path]:
            errors.append(f"live: Application {name} sources {app_paths(spec)}, expected {path}")
    for name, app in sorted(live.items()):
        spec = app.get("spec") or {}
        if name in APPS:
            continue
        if any(p.startswith(BACKING_PATH_PREFIXES) for p in app_paths(spec)):
            errors.append(f"live: Application {name} sources a messaging/workflow platform path")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".")
    ap.add_argument("--live", action="store_true")
    args = ap.parse_args()
    root = Path(args.root).resolve()
    errors: list[str] = []
    for check in (check_waves, check_applications, check_workloads, check_document, check_plan_table):
        try:
            check(root, errors)
        except (OSError, KeyError, IndexError, TypeError, AttributeError, yaml.YAMLError) as exc:
            errors.append(f"{check.__name__}: cannot read the repository shape ({type(exc).__name__}: {exc})")
    if args.live:
        check_live(errors)
    if errors:
        for e in errors:
            print(f"ERROR: {e}")
        print(f"{len(errors)} Wave 5/Wave 6 resolution violation(s).")
        return 1
    print(f"Wave 5/6 resolution holds: {CLIENT_NS} (wave 5) clients, {BACKING_NS} (wave 6) backing; "
          f"nats and temporal Applications target {BACKING_NS}; no namespace in two waves"
          + ("; live Argo CD agrees." if args.live else "."))
    return 0


if __name__ == "__main__":
    sys.exit(main())
