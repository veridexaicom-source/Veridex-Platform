"""Tests for scripts/lint-forwardauth-bindings.py (unit 52 D5, plan EG6).

Each case builds a small tree from the repository's real files, breaks one
thing, and requires the lint to name it. The real repository, and a deployed
copy identical to the tested probe, must pass.

    python3 -m unittest tests/test_lint_forwardauth_bindings.py
"""

from __future__ import annotations

import importlib.util
import shutil
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location("lint_fa", ROOT / "scripts" / "lint-forwardauth-bindings.py")
lint = importlib.util.module_from_spec(spec)
spec.loader.exec_module(lint)

FILES = [
    "kubernetes/infrastructure/ingress/daemonset.yaml",
    "kubernetes/applications/site/ingressroute.yaml",
    "kubernetes/infrastructure/monitoring/grafana-ingressroute.yaml",
    "kubernetes/platform/workflow/temporal/03-public-route.yaml",
    "tests/forwardauth/middlewares.yaml",
    "tests/forwardauth/probe.yaml",
]
MW = "tests/forwardauth/middlewares.yaml"
PROBE = "tests/forwardauth/probe.yaml"
DS = "kubernetes/infrastructure/ingress/daemonset.yaml"
SITE = "kubernetes/applications/site/ingressroute.yaml"


class BindingLint(unittest.TestCase):
    def setUp(self):
        self.tmp = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.tmp)
        for f in FILES:
            (self.tmp / f).parent.mkdir(parents=True, exist_ok=True)
            shutil.copy(ROOT / f, self.tmp / f)

    def edit(self, rel: str, old: str, new: str, count: int = 1):
        p = self.tmp / rel
        text = p.read_text(encoding="utf-8")
        self.assertEqual(text.count(old), count, f"fixture anchor {old!r} not found {count}x in {rel}")
        p.write_text(text.replace(old, new), encoding="utf-8")

    def deploy_copy(self):
        dest = self.tmp / "kubernetes/cluster/policy-test"
        dest.mkdir(parents=True, exist_ok=True)
        for f in (MW, PROBE):
            shutil.copy(self.tmp / f, dest / ("forwardauth-" + Path(f).name))
        return dest

    def assertFails(self, needle: str):
        errors = lint.check(self.tmp)
        self.assertTrue(any(needle in e for e in errors), f"expected an error containing {needle!r}, got {errors}")

    # Controls
    def test_real_repository_passes(self):
        self.assertEqual(lint.check(ROOT), [])

    def test_fixture_tree_passes(self):
        self.assertEqual(lint.check(self.tmp), [])

    def test_identical_deployed_copy_passes(self):
        self.deploy_copy()
        self.assertEqual(lint.check(self.tmp), [])

    # Route order and presence
    def test_wrong_order(self):
        self.edit(PROBE, "        - name: strip-identity-headers\n        - name: forwardauth\n",
                  "        - name: forwardauth\n        - name: strip-identity-headers\n")
        self.assertFails("without strip-identity-headers immediately before it")

    def test_missing_strip(self):
        self.edit(PROBE, "        - name: strip-identity-headers\n", "")
        self.assertFails("without strip-identity-headers immediately before it")

    def test_forwardauth_middleware_undefined(self):
        self.edit(PROBE, "        - name: forwardauth\n", "        - name: forwardauth-v2\n")
        self.edit(MW, "  name: forwardauth\n", "  name: forwardauth-v2\n")
        self.edit(PROBE, "        - name: forwardauth-v2\n", "        - name: forwardauth\n")
        self.assertFails("which no manifest defines")

    def test_cross_namespace_reference(self):
        self.edit(PROBE, "        - name: forwardauth\n", "        - name: forwardauth\n          namespace: monitoring\n")
        self.assertFails("across namespaces")

    # Middleware contract
    def test_trust_forward_header(self):
        self.edit(MW, "trustForwardHeader: false", "trustForwardHeader: true")
        self.assertFails("forwardAuth differs from the contract")

    def test_response_header_missing(self):
        self.edit(MW, "      - X-PII-Clearance\n      - X-Request-ID\n", "      - X-Request-ID\n")
        self.assertFails("authResponseHeaders")

    def test_response_headers_regex_added(self):
        self.edit(MW, "    maxResponseBodySize: 4096\n", "    maxResponseBodySize: 4096\n    authResponseHeadersRegex: ^X-\n")
        self.assertFails("extra: ['authResponseHeadersRegex']")

    def test_request_headers_widened(self):
        self.edit(MW, "      - Authorization\n", "      - Authorization\n      - Cookie\n")
        self.assertFails("authRequestHeaders")

    def test_strip_missing_underscore_spelling(self):
        self.edit(MW, '      X_Roles: ""\n', "")
        self.assertFails("strip-identity-headers differs from the contract")

    # Entrypoints and exposure
    def test_probe_route_on_public_entrypoint(self):
        self.edit(PROBE, "  entryPoints:\n    - probe\n", "  entryPoints:\n    - publicsecure\n")
        self.assertFails("only the internal `probe` entrypoint is allowed")

    def test_route_without_entrypoints(self):
        self.edit(SITE, "  entryPoints:\n    - publicsecure\n", "  noEntryPoints:\n    - publicsecure\n")
        self.assertFails("has no entryPoints")

    def test_probe_entrypoint_outside_probe_namespace(self):
        self.edit(SITE, "  entryPoints:\n    - publicsecure\n", "  entryPoints:\n    - probe\n")
        self.assertFails("outside veridex-policy-test")

    def test_traefik_watches_veridex_auth(self):
        self.edit(DS, "--providers.kubernetescrd.namespaces=", "--providers.kubernetescrd.namespaces=veridex-auth,")
        self.assertFails("Traefik watches veridex-auth")

    def test_probe_entrypoint_on_host_port(self):
        self.edit(DS, "            - --ping=true\n", "            - --entrypoints.probe.address=:8446\n            - --ping=true\n")
        self.edit(DS, "            - name: ping\n              containerPort: 8080\n",
                  "            - name: probe\n              containerPort: 8446\n              hostPort: 8446\n"
                  "            - name: ping\n              containerPort: 8080\n")
        self.assertFails("published on host port 8446")

    # Deployed copy
    def test_deployed_copy_differs(self):
        dest = self.deploy_copy()
        p = dest / "forwardauth-probe.yaml"
        p.write_text(p.read_text(encoding="utf-8").replace("cpu: 50m", "cpu: 500m"), encoding="utf-8")
        self.assertFails("differs from the tested")

    def test_partial_deployed_copy(self):
        dest = self.deploy_copy()
        (dest / "forwardauth-probe.yaml").unlink()
        self.assertFails("partial deployment of the tested probe")


    # Ways around the checks
    def test_forwardauth_under_another_name_without_strip(self):
        self.edit(MW, "  name: forwardauth\n", "  name: auth-check\n")
        self.edit(PROBE, "        - name: strip-identity-headers\n        - name: forwardauth\n", "        - name: auth-check\n")
        self.assertFails("without strip-identity-headers immediately before it")

    def test_chain_wrapping_forwardauth(self):
        (self.tmp / "tests/forwardauth/chain.yaml").write_text(
            "apiVersion: traefik.io/v1alpha1\nkind: Middleware\nmetadata:\n  name: bundle\n  namespace: veridex-policy-test\n"
            "spec:\n  chain:\n    middlewares:\n      - name: forwardauth\n      - name: strip-identity-headers\n", encoding="utf-8")
        self.assertFails("in a chain")

    def test_legacy_api_group(self):
        site = self.tmp / SITE
        site.write_text(site.read_text(encoding="utf-8") + "\n---\napiVersion: traefik.containo.us/v1alpha1\nkind: Middleware\nmetadata:\n  name: x\n  namespace: site\nspec: {}\n", encoding="utf-8")
        self.assertFails("legacy traefik.containo.us")

    def test_kustomize_patch_on_middleware(self):
        k = self.tmp / "kubernetes/cluster/policy-test/kustomization.yaml"
        k.parent.mkdir(parents=True, exist_ok=True)
        k.write_text("resources: []\npatches:\n  - target:\n      kind: Middleware\n      name: forwardauth\n"
                     "    patch: |\n      - op: replace\n        path: /spec/forwardAuth/trustForwardHeader\n        value: true\n", encoding="utf-8")
        self.assertFails("patches a Traefik Middleware or IngressRoute")

    def test_kustomize_patch_file_on_ingressroute(self):
        d = self.tmp / "kubernetes/applications/site"
        (d / "kustomization.yaml").write_text("resources: [ingressroute.yaml]\npatchesStrategicMerge: [patch.yaml]\n", encoding="utf-8")
        (d / "patch.yaml").write_text("apiVersion: traefik.io/v1alpha1\nkind: IngressRoute\nmetadata:\n  name: site\n", encoding="utf-8")
        self.assertFails("patches a Traefik Middleware or IngressRoute")

    def test_ingress_provider_enabled(self):
        self.edit(DS, "            - --ping=true\n", "            - --providers.kubernetesingress\n            - --ping=true\n")
        self.assertFails("kubernetesingress provider is enabled")


if __name__ == "__main__":
    unittest.main()
