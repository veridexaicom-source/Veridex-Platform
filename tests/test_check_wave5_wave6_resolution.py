"""Adversarial tests for scripts/check-wave5-wave6-resolution.py (Gate 33).

Each case copies what the check reads to a temp dir, applies one weakening,
and requires the check to exit 1 with a message naming the problem. The
unmodified copy must pass, so a check that failed everything is caught too.

Run: python -m unittest tests/test_check_wave5_wave6_resolution.py
"""
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SCRIPT = os.path.join(REPO, "scripts", "check-wave5-wave6-resolution.py")
MD = "docs/architecture/namespace-map.md"
YAML = "docs/architecture/namespace-map.yaml"
WL = "docs/architecture/workload-namespace-map.yaml"
RES = "docs/architecture/wave5-wave6-resolution.md"
PLAN = "docs/Engineering Documents/Initial Stages Plan.txt"
NATS = "gitops/platform/nats/application.yaml"
TEMPORAL = "gitops/platform/temporal/application.yaml"

ROGUE_APP = """apiVersion: argoproj.io/v1alpha1
kind: Application
metadata: {name: workers-nats, namespace: argocd}
spec:
  project: veridex
  source: {repoURL: x, targetRevision: main, path: kubernetes/platform/messaging/nats-copy}
  destination: {server: https://kubernetes.default.svc, namespace: veridex-workers}
"""
ROGUE_APPSET = """apiVersion: argoproj.io/v1alpha1
kind: ApplicationSet
metadata: {name: gen, namespace: argocd}
spec:
  generators: []
  template:
    spec:
      source: {repoURL: x, targetRevision: main, path: kubernetes/platform/workflow/temporal}
      destination: {server: https://kubernetes.default.svc, namespace: veridex-workers}
"""

ROGUE_CHART = """apiVersion: argoproj.io/v1alpha1
kind: Application
metadata: {name: workers-nats-chart, namespace: argocd}
spec:
  project: veridex
  source: {repoURL: x, chart: nats, targetRevision: 2.14.6}
  destination: {server: https://kubernetes.default.svc, namespace: NS}
"""

LISTED_APP = "apiVersion: v1\nkind: List\nitems:\n" + "".join(
    "    " + line + "\n" if i else "  - " + line + "\n" for i, line in enumerate(ROGUE_APP.splitlines()))
NESTED_LIST = "apiVersion: v1\nkind: List\nitems:\n  - apiVersion: v1\n    kind: ConfigMapList\n    items:\n" + "".join(
    "        " + line + "\n" if i else "      - " + line + "\n" for i, line in enumerate(ROGUE_APP.splitlines()))

# (name, file, old, new, expected message fragment). old None = write new as
# a new file; new None = delete the file; old "" = append.
CASES = [
    ("workers listed in two waves", MD, "| 5 | `veridex-workers` |", "| 6 | `veridex-workers` | dup |\n| 5 | `veridex-workers` |", "appears in 2 rows"),
    ("messaging row moved to wave 5", MD, "| 6 | `veridex-messaging` |", "| 5 | `veridex-messaging` |", "is wave 5 in the table"),
    ("messaging row removed", MD, "| 6 | `veridex-messaging` |", "| 6 | `veridex-messagin` |", "no row for veridex-messaging"),
    ("workers moved to wave 6 in map", YAML, "- name: veridex-workers\n      lifecycle: planned\n      wave: 5",
     "- name: veridex-workers\n      lifecycle: planned\n      wave: 6", "veridex-workers must be wave 5"),
    ("nats app into workers", NATS, "namespace: veridex-messaging", "namespace: veridex-workers", "Application nats targets"),
    ("temporal app path changed", TEMPORAL, "path: kubernetes/platform/workflow/temporal", "path: kubernetes/platform/workflow/temporal-v2",
     "Application temporal sources"),
    ("nats app removed", NATS, None, None, "exactly one Application nats"),
    ("second app on a messaging path", "gitops/platform/rogue.yaml", None, ROGUE_APP, "sources a messaging/workflow platform path"),
    ("ApplicationSet on a workflow path", "gitops/platform/gen.yaml", None, ROGUE_APPSET, "sources a messaging/workflow platform path"),
    ("client workload mapped to messaging", WL, "- {name: temporal-workers, namespace: veridex-workers}",
     "- {name: temporal-workers, namespace: veridex-messaging}", "temporal-workers must map to veridex-workers"),
    ("backing workload mapped to workers", WL, "- {name: nats-jetstream, namespace: veridex-messaging}",
     "- {name: nats-jetstream, namespace: veridex-workers}", "nats-jetstream must map to veridex-messaging"),
    ("client controller registered in messaging", WL, "  deployedResources:\n",
     "  deployedResources:\n    - {workload: auth-service, kind: Deployment, name: x, namespace: veridex-messaging, path: kubernetes/x.yaml}\n",
     "holds backing infrastructure only"),
    ("duplicate row without backticks", MD, "| 5 | `veridex-workers` |", "| 6 | veridex-workers | dup |\n| 5 | `veridex-workers` |", "appears in 2 rows"),
    ("two namespaces in one cell", MD, "| 5 | `veridex-workers` |", "| 5 | `veridex-workers`, `veridex-messaging` |", "veridex-messaging appears in 2 rows"),
    ("templated ApplicationSet", "gitops/platform/gen.yaml", None,
     ROGUE_APPSET.replace("kubernetes/platform/workflow/temporal", "'{{path}}'"), "is templated"),
    # Tier 2 review findings 1 and 2.
    ("chart-sourced server into workers", "gitops/platform/rogue.yaml", None,
     ROGUE_CHART.replace("NS", "veridex-workers"), "no repository path"),
    ("chart-sourced server into messaging", "gitops/platform/rogue.yaml", None,
     ROGUE_CHART.replace("NS", "veridex-messaging"), "no repository path"),
    ("backing server registered in workers", WL, "  deployedResources:\n",
     "  deployedResources:\n    - {workload: nats-jetstream, kind: Deployment, name: rogue-nats, "
     "namespace: veridex-workers, path: kubernetes/x.yaml}\n",
     "NATS and Temporal servers run only in veridex-messaging"),
    # Tier 2 review finding T2-5: an Application wrapped in a List.
    ("Application inside kind: List", "gitops/platform/rogue-list.yaml", None, LISTED_APP,
     "sources a messaging/workflow platform path"),
    ("Application inside nested lists", "gitops/platform/rogue-list.yaml", None, NESTED_LIST,
     "sources a messaging/workflow platform path"),
    # Tier 2 review finding T2-3: the plan's own table carries the split.
    ("plan wave 5 row reverted", PLAN, "clients \u2014 client side only, namespace veridex-workers; no NATS or Temporal server runs here (Gate 33)",
     "clients", "wave 5 differs from the pinned"),
    ("plan wave 5 row names messaging", PLAN, "namespace veridex-workers;", "namespace veridex-workers and veridex-messaging;",
     "wave 5 differs from the pinned"),
    ("plan wave 6 row reverted", PLAN, "run in veridex-messaging, with", "run in the data plane, with", "wave 6 differs from the pinned"),
    # Tier 2 review, third pass: the namespace named only inside a negation.
    ("plan wave 5 names workers only in a negation", PLAN,
     "Temporal workers and NATS clients \u2014 client side only, namespace veridex-workers; no NATS or Temporal server runs here (Gate 33)",
     "This wave deliberately excludes veridex-workers from server duty; clients only", "wave 5 differs from the pinned"),
    # Tier 2 review T2-7: Argo CD renders .json and Jsonnet in a directory source.
    ("Application as a .json file", "gitops/platform/rogue.json", None,
     '{"apiVersion": "argoproj.io/v1alpha1", "kind": "Application", "metadata": {"name": "workers-nats-json"}, '
     '"spec": {"source": {"repoURL": "x", "targetRevision": "main", "path": "kubernetes/platform/messaging/nats"}, '
     '"destination": {"namespace": "veridex-workers"}}}', "sources a messaging/workflow platform path"),
    ("bare JSON array of Applications", "gitops/platform/rogue-array.json", None,
     '[{"apiVersion": "argoproj.io/v1alpha1", "kind": "Application", "metadata": {"name": "a"}, '
     '"spec": {"source": {"repoURL": "x", "path": "kubernetes/platform/messaging/nats"}, '
     '"destination": {"namespace": "veridex-workers"}}}]', "is not a map"),
    ("bare YAML sequence of Applications", "gitops/platform/rogue-seq.yaml", None,
     "- " + ROGUE_APP.replace("\n", "\n  ").rstrip() + "\n", "is not a map"),
    ("Jsonnet file under gitops", "gitops/platform/rogue.jsonnet", None, "{}", "Jsonnet is rendered by Argo CD"),
    ("decision removed from document", RES, "**Deliberate split", "**Split", "does not state the decision"),
    ("temporal row removed from document", RES, "| `temporal` |", "| `temporal-server` |", "no table row naming Application temporal"),
]


class ResolutionCheck(unittest.TestCase):
    def run_check(self, mutate=None):
        tmp = tempfile.mkdtemp()
        try:
            for d in ("docs/architecture", "docs/Engineering Documents", "gitops"):
                shutil.copytree(os.path.join(REPO, d), os.path.join(tmp, d))
            if mutate:
                mutate(tmp)
            r = subprocess.run([sys.executable, SCRIPT, "--root", tmp], capture_output=True, text=True)
            return r.returncode, r.stdout + r.stderr
        finally:
            shutil.rmtree(tmp)

    def test_unmodified_copy_passes(self):
        rc, out = self.run_check()
        self.assertEqual(rc, 0, out)

    def test_each_weakening_fails(self):
        for name, rel, old, new, expect in CASES:
            with self.subTest(name):
                def mutate(tmp, rel=rel, old=old, new=new, name=name):
                    path = os.path.join(tmp, rel)
                    if new is None:
                        os.remove(path)
                        return
                    if old is None:
                        with open(path, "w", encoding="utf-8", newline="\n") as f:
                            f.write(new)
                        return
                    with open(path, encoding="utf-8") as f:
                        text = f.read()
                    self.assertEqual(text.count(old), 1, f"{name}: mutation target not found exactly once")
                    with open(path, "w", encoding="utf-8", newline="\n") as f:
                        f.write(text.replace(old, new))
                rc, out = self.run_check(mutate)
                self.assertEqual(rc, 1, f"{name}: check did not fail\n{out}")
                self.assertIn(expect, out, f"{name}: wrong failure\n{out}")


if __name__ == "__main__":
    unittest.main()
