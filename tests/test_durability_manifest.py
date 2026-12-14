import importlib.util
import json
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / "scripts" / "durability_manifest.py"
SPEC = importlib.util.spec_from_file_location("durability_manifest", SCRIPT)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


class DurabilityManifestTests(unittest.TestCase):
    def manifest(self):
        return json.loads((ROOT / "fixtures" / "durability-vectors.json").read_text(encoding="utf-8"))

    def test_repository_manifest_matches_all_fifteen_reviewed_vectors(self):
        self.assertEqual(MODULE.validate_manifest(self.manifest()), [])

    def test_rejects_missing_and_duplicate_vectors(self):
        manifest = self.manifest()
        manifest["vectors"].pop()
        self.assertTrue(any("vector set mismatch" in e for e in MODULE.validate_manifest(manifest)))
        manifest = self.manifest()
        manifest["vectors"].append(dict(manifest["vectors"][0]))
        self.assertTrue(any("duplicate durability vector" in e for e in MODULE.validate_manifest(manifest)))

    def test_rejects_changed_condition(self):
        manifest = self.manifest()
        manifest["vectors"][0]["condition"] = "response-loss-but-not-durable"
        self.assertTrue(any("DUR-001 condition does not match" in e for e in MODULE.validate_manifest(manifest)))

    def test_rejects_weakened_crash_recovery_invariant(self):
        manifest = self.manifest()
        manifest["vectors"][3]["expected"]["invariants"] = ["acknowledge before metadata commit"]
        self.assertTrue(any("DUR-004 expected.invariants do not match" in e for e in MODULE.validate_manifest(manifest)))

    def test_rejects_result_class_drift(self):
        manifest = self.manifest()
        manifest["vectors"][8]["expected"]["result"] = "complete"
        self.assertTrue(any("DUR-009 expected.result must be retry" in e for e in MODULE.validate_manifest(manifest)))

    def test_preserves_specification_only_production_boundary(self):
        manifest = self.manifest()
        manifest["execution_status"] = "passed"
        manifest["production_acceptance_required"] = False
        errors = MODULE.validate_manifest(manifest)
        self.assertTrue(any("specification-only" in e for e in errors))
        self.assertTrue(any("production acceptance boundary" in e for e in errors))


if __name__ == "__main__":
    unittest.main()
