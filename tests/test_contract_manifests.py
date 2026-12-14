import importlib.util
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parents[1] / "scripts" / "validate-contract-manifests.py"
SPEC = importlib.util.spec_from_file_location("contract_manifests", SCRIPT)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


class ContractManifestTests(unittest.TestCase):
    def test_expands_single_case_and_range(self):
        self.assertEqual(MODULE.expand_case_group("AUTH-001"), {"AUTH-001"})
        self.assertEqual(
            MODULE.expand_case_group("DEV-001..003"),
            {"DEV-001", "DEV-002", "DEV-003"},
        )

    def test_rejects_malformed_or_reversed_ranges(self):
        for value in ("AUTH-1", "AUTH-003..001", "../etc", "AUTH-001..9999"):
            with self.subTest(value=value):
                with self.assertRaises(ValueError):
                    MODULE.expand_case_group(value)

    def test_matrix_rejects_unknown_case_claims(self):
        errors = MODULE.validate_matrix(
            {"AUTH-001", "UP-009"},
            {"Kotlin adapter": {"AUTH-001", "AUTH-999"}},
        )
        self.assertTrue(any("AUTH-999" in error for error in errors))

    def test_matrix_rejects_deferred_cases_claimed_as_passed(self):
        cases = {f"UP-{n:03d}" for n in range(1, 10)}
        cases |= {f"DEL-{n:03d}" for n in range(1, 10)}
        errors = MODULE.validate_matrix(cases, {"Go": {"UP-009", "DEL-003"}})
        self.assertTrue(any("production-deferred" in error for error in errors))

    def test_matrix_parses_mock_only_coverage_separately(self):
        matrix = """| Case IDs | Go mock-server tests | Kotlin adapter | Swift adapter |
|---|---|---|---|
| DEL-004..012 | mock-only | mock-only | mock-only |
"""
        parsed = MODULE.parse_adapter_matrix(matrix)
        for adapter in ("Go mock-server tests", "Kotlin adapter", "Swift adapter"):
            self.assertEqual(parsed[adapter]["yes"], set())
            self.assertEqual(parsed[adapter]["mock-only"], {f"DEL-{n:03d}" for n in range(4, 13)})
        self.assertEqual(MODULE.validate_matrix(
            {f"DEL-{n:03d}" for n in range(3, 13)} | {"UP-009"}, parsed), [])

    def test_matrix_rejects_production_pass_claim_for_mock_only_deletion_cases(self):
        matrix = """| Case IDs | Go mock-server tests | Kotlin adapter | Swift adapter |
|---|---|---|---|
| DEL-004..009 | yes | mock-only | mock-only |
"""
        parsed = MODULE.parse_adapter_matrix(matrix)
        errors = MODULE.validate_matrix({f"DEL-{n:03d}" for n in range(3, 13)}, parsed)
        self.assertTrue(any("production-deferred" in error for error in errors))

    def test_identity_manifest_rejects_wrong_auth_status(self):
        vectors = [
            {"id": f"IDN-{n:03d}", "expected": {"status": MODULE.IDN_EXPECTED[f"IDN-{n:03d}"], "error_code": "UNAUTHENTICATED"}}
            for n in range(1, 15)
        ]
        manifest = {
            "profile": "remote-vault-production-identity-v1",
            "fixture_class": "synthetic-test-vector-manifest",
            "security_notice": "Synthetic test-only values; never use as production credentials.",
            "vectors": vectors,
        }
        manifest["vectors"][0]["expected"]["status"] = 401
        errors = MODULE.validate_identity_manifest(manifest)
        self.assertTrue(any("IDN-001 expected status must be 200" in error for error in errors))


    def crypto_manifest(self):
        return {
            "profile": "remote-vault-receipt-cursor-v1",
            "fixture_class": "synthetic-test-vector-manifest",
            "security_notice": "Synthetic scenario metadata only; never use production secrets.",
            "execution_status": "specification-only",
            "production_acceptance_required": True,
            "vectors": [
                {
                    "id": vector_id,
                    "condition": "synthetic-condition",
                    "expected": {"result": result, "invariants": ["synthetic invariant"]},
                }
                for vector_id, result in MODULE.CRY_EXPECTED.items()
            ],
        }

    def test_crypto_manifest_covers_all_sixteen_vectors(self):
        self.assertEqual(MODULE.validate_crypto_manifest(self.crypto_manifest()), [])

    def test_crypto_manifest_rejects_missing_or_duplicate_vectors(self):
        manifest = self.crypto_manifest()
        manifest["vectors"].pop()
        self.assertTrue(any("vector set mismatch" in error for error in MODULE.validate_crypto_manifest(manifest)))
        manifest = self.crypto_manifest()
        manifest["vectors"].append(dict(manifest["vectors"][0]))
        errors = MODULE.validate_crypto_manifest(manifest)
        self.assertTrue(any("duplicate crypto vector" in error for error in errors))

    def test_crypto_manifest_rejects_wrong_expected_result(self):
        manifest = self.crypto_manifest()
        manifest["vectors"][0]["expected"]["result"] = "reject"
        errors = MODULE.validate_crypto_manifest(manifest)
        self.assertTrue(any("CRY-001 expected.result must be accept" in error for error in errors))

    def test_crypto_manifest_preserves_synthetic_specification_boundary(self):
        manifest = self.crypto_manifest()
        manifest["execution_status"] = "passed"
        manifest["production_acceptance_required"] = False
        errors = MODULE.validate_crypto_manifest(manifest)
        self.assertTrue(any("specification-only" in error for error in errors))
        self.assertTrue(any("production acceptance boundary" in error for error in errors))


if __name__ == "__main__":
    unittest.main()
