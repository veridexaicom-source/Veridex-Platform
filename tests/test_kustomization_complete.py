"""scripts/lint-kustomization-complete.py: each way a kustomization can drift
from its directory must be rejected, and the complete form accepted."""

import importlib.util
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location("kz", ROOT / "scripts" / "lint-kustomization-complete.py")
kz = importlib.util.module_from_spec(spec)
spec.loader.exec_module(kz)

GENERATOR = """apiVersion: viaduct.ai/v1
kind: ksops
metadata:
  name: s
files:
  - ./secret.enc.yaml
"""


class KustomizationCompleteTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = Path(self.tmp.name)
        self.dir = self.root / "kubernetes" / "app"
        self.dir.mkdir(parents=True)
        for name in ("a.yaml", "b.yaml", "secret.enc.yaml"):
            (self.dir / name).write_text("kind: ConfigMap\n")
        (self.dir / "ksops-generator.yaml").write_text(GENERATOR)
        self.write(["a.yaml", "b.yaml"], ["ksops-generator.yaml"])

    def tearDown(self):
        self.tmp.cleanup()

    def write(self, resources, generators):
        text = "resources:\n" + "".join(f"  - {r}\n" for r in resources)
        if generators:
            text += "generators:\n" + "".join(f"  - {g}\n" for g in generators)
        (self.dir / "kustomization.yaml").write_text(text)

    def test_complete_directory_passes(self):
        self.assertEqual(kz.check(self.root), [])

    def test_unlisted_manifest_fails(self):
        (self.dir / "c.yaml").write_text("kind: ConfigMap\n")
        [problem] = kz.check(self.root)
        self.assertIn("c.yaml is in the directory but not listed", problem)

    def test_dangling_resource_fails(self):
        (self.dir / "b.yaml").unlink()
        [problem] = kz.check(self.root)
        self.assertIn("lists b.yaml, which does not exist", problem)

    def test_encrypted_file_without_generator_fails(self):
        self.write(["a.yaml", "b.yaml"], [])
        problems = kz.check(self.root)
        self.assertTrue(any("secret.enc.yaml is in the directory but not listed" in p for p in problems))
        self.assertTrue(any("ksops-generator.yaml is in the directory but not listed" in p for p in problems))

    def test_generator_naming_missing_encrypted_file_fails(self):
        (self.dir / "secret.enc.yaml").unlink()
        [problem] = kz.check(self.root)
        self.assertIn("decrypts ./secret.enc.yaml, which does not exist", problem)

    def test_subdirectory_resource_is_allowed(self):
        (self.dir / "sub").mkdir()
        self.write(["a.yaml", "b.yaml", "sub"], ["ksops-generator.yaml"])
        self.assertEqual(kz.check(self.root), [])


if __name__ == "__main__":
    unittest.main()
