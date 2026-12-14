import json
import unittest
from pathlib import Path


FIXTURE = Path(__file__).resolve().parents[1] / "fixtures" / "durability-vectors.json"
EXPECTED_RESULTS = {
    "DUR-001": "stable",
    "DUR-002": "stable",
    "DUR-003": "conflict",
    "DUR-004": "reconcile",
    "DUR-005": "preserve",
    "DUR-006": "resume",
    "DUR-007": "reconcile",
    "DUR-008": "available",
    "DUR-009": "retry",
    "DUR-010": "retry",
    "DUR-011": "reject",
    "DUR-012": "conflict",
    "DUR-013": "replay",
    "DUR-014": "quota",
    "DUR-015": "bounded",
}


class DurabilityVectorManifestTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.manifest = json.loads(FIXTURE.read_text(encoding="utf-8"))

    def test_manifest_is_synthetic_and_not_execution_evidence(self):
        self.assertEqual(self.manifest["profile"], "remote-vault-production-durability-v1")
        self.assertEqual(self.manifest["fixture_class"], "synthetic-test-vector-manifest")
        self.assertEqual(self.manifest["execution_status"], "specification-only")
        self.assertIs(self.manifest["production_acceptance_required"], True)
        notice = self.manifest["security_notice"].lower()
        self.assertIn("synthetic", notice)
        self.assertIn("production", notice)

    def test_manifest_covers_exact_durability_vector_set(self):
        observed = [vector["id"] for vector in self.manifest["vectors"]]
        self.assertEqual(len(observed), len(set(observed)))
        self.assertEqual(set(observed), set(EXPECTED_RESULTS))

    def test_every_vector_has_reviewed_result_and_invariants(self):
        for vector in self.manifest["vectors"]:
            with self.subTest(vector=vector.get("id")):
                self.assertIsInstance(vector.get("condition"), str)
                self.assertTrue(vector["condition"])
                expected = vector.get("expected")
                self.assertIsInstance(expected, dict)
                self.assertEqual(expected.get("result"), EXPECTED_RESULTS[vector["id"]])
                invariants = expected.get("invariants")
                self.assertIsInstance(invariants, list)
                self.assertTrue(invariants)
                self.assertTrue(all(isinstance(item, str) and item.strip() for item in invariants))


if __name__ == "__main__":
    unittest.main()
