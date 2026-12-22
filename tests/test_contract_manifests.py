import importlib.util
import json
import re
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

    def identity_manifest(self):
        vectors = []
        for n in range(1, 15):
            vector_id = f"IDN-{n:03d}"
            status = MODULE.IDN_EXPECTED[vector_id]
            error_code = {401: "UNAUTHENTICATED", 403: "FORBIDDEN", 404: "NOT_FOUND"}.get(status)
            vector = {
                "id": vector_id,
                "token_case": MODULE.IDN_EXPECTED_TOKEN_CASES[vector_id],
                "expected": {"status": status, "error_code": error_code},
            }
            if vector_id == "IDN-001":
                vector["claims"] = {
                    "iss": "https://identity.test.invalid",
                    "aud": ["remote-vault-test"],
                    "sub": "user-a",
                    "iat": "valid",
                    "exp": "valid",
                    "scope": "vault:read",
                }
            if vector_id == "IDN-013":
                vector["expected"]["invariant"] = MODULE.IDN_EXPECTED_ROTATION_INVARIANT
            vectors.append(vector)
        return {
            "profile": "remote-vault-production-identity-v1",
            "fixture_class": "synthetic-test-vector-manifest",
            "security_notice": "Synthetic test-only values; never use as production credentials.",
            "vectors": vectors,
        }

    def test_identity_manifest_covers_exact_fourteen_vector_set(self):
        manifest = self.identity_manifest()
        self.assertEqual(MODULE.validate_identity_manifest(manifest), [])

    def test_identity_manifest_rejects_missing_or_duplicate_vectors(self):
        manifest = self.identity_manifest()
        manifest["vectors"].pop()
        self.assertTrue(any("vector set mismatch" in error for error in MODULE.validate_identity_manifest(manifest)))
        manifest = self.identity_manifest()
        manifest["vectors"].append(dict(manifest["vectors"][0]))
        errors = MODULE.validate_identity_manifest(manifest)
        self.assertTrue(any("duplicate identity vector" in error for error in errors))

    def test_identity_manifest_rejects_changed_token_case(self):
        manifest = self.identity_manifest()
        manifest["vectors"][0]["token_case"] = "unsigned_token"
        errors = MODULE.validate_identity_manifest(manifest)
        self.assertTrue(any("IDN-001 token_case does not match" in error for error in errors))

    def test_identity_manifest_requires_complete_valid_access_token_claims(self):
        manifest = self.identity_manifest()
        del manifest["vectors"][0]["claims"]["scope"]
        errors = MODULE.validate_identity_manifest(manifest)
        self.assertTrue(any("IDN-001 must retain the complete valid signed access-token claim set" in error for error in errors))

    def test_identity_manifest_preserves_key_retirement_boundary(self):
        manifest = self.identity_manifest()
        manifest["vectors"][12]["expected"]["invariant"] = "old key always accepted"
        errors = MODULE.validate_identity_manifest(manifest)
        self.assertTrue(any("IDN-013 must require rejection of the retired key" in error for error in errors))

    def test_identity_manifest_rejects_wrong_auth_status(self):
        manifest = self.identity_manifest()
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
                    "condition": MODULE.CRY_EXPECTED_CONDITIONS[vector_id],
                    "expected": {
                        "result": result,
                        "invariants": MODULE.CRY_EXPECTED_INVARIANTS[vector_id],
                    },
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

    def test_crypto_manifest_rejects_changed_condition(self):
        manifest = self.crypto_manifest()
        manifest["vectors"][0]["condition"] = "weakened-condition"
        errors = MODULE.validate_crypto_manifest(manifest)
        self.assertTrue(any("CRY-001 condition does not match" in error for error in errors))

    def test_crypto_manifest_rejects_weakened_security_invariant(self):
        manifest = self.crypto_manifest()
        manifest["vectors"][15]["expected"]["invariants"] = ["secrets may be logged"]
        errors = MODULE.validate_crypto_manifest(manifest)
        self.assertTrue(any("CRY-016 expected.invariants do not match" in error for error in errors))

    def test_crypto_manifest_preserves_synthetic_specification_boundary(self):
        manifest = self.crypto_manifest()
        manifest["execution_status"] = "passed"
        manifest["production_acceptance_required"] = False
        errors = MODULE.validate_crypto_manifest(manifest)
        self.assertTrue(any("specification-only" in error for error in errors))
        self.assertTrue(any("production acceptance boundary" in error for error in errors))


    def deletion_manifest(self):
        root = SCRIPT.parents[1]
        return json.loads(
            (root / "fixtures/deletion-retention-state-vectors.json").read_text(encoding="utf-8")
        )

    def test_repository_deletion_manifest_matches_state_precedence(self):
        self.assertEqual(MODULE.validate_deletion_projection_manifest(self.deletion_manifest()), [])

    def test_deletion_manifest_rejects_conflicting_precedence(self):
        manifest = self.deletion_manifest()
        manifest["vectors"][2]["backup_retention_pending"] = 1
        errors = MODULE.validate_deletion_projection_manifest(manifest)
        self.assertTrue(any("expected_state must be backup_retention_pending" in error for error in errors))

    def test_deletion_manifest_requires_local_cleanup_count_and_truthful_absence(self):
        manifest = self.deletion_manifest()
        del manifest["vectors"][3]["local_cleanup_pending"]
        errors = MODULE.validate_deletion_projection_manifest(manifest)
        self.assertTrue(any("local_cleanup_pending must be a non-negative integer" in error for error in errors))
        manifest = self.deletion_manifest()
        manifest["vectors"][4]["local_cleanup_pending"] = 1
        errors = MODULE.validate_deletion_projection_manifest(manifest)
        self.assertTrue(any("cannot verify absence while deletion obligations remain" in error for error in errors))

    def test_repository_identity_and_crypto_manifests_match_profiles(self):
        root = SCRIPT.parents[1]
        identity = json.loads(
            (root / "fixtures/identity/vectors.json").read_text(encoding="utf-8")
        )
        crypto = __import__("json").loads(
            (root / "fixtures/receipt-cursor-vectors.json").read_text(encoding="utf-8")
        )
        self.assertEqual(MODULE.validate_identity_manifest(identity), [])
        self.assertEqual(MODULE.validate_crypto_manifest(crypto), [])



    def crypto_execution_report(self):
        return {
            "profile": "remote-vault-receipt-cursor-v1",
            "report_class": "implementation-execution-evidence",
            "production_acceptance": "not-established",
            "provenance": {
                "implementation_repository": "https://github.com/example/implementation",
                "implementation_commit": "a" * 40,
                "contract_commit": "b" * 40,
                "contract_version": "1.0.0-draft.7",
                "workflow_run_url": "https://github.com/example/implementation/actions/runs/12345",
                "image_digests": ["example/api@sha256:" + "c" * 64],
            },
            "environment": {"disposable": True, "identities": "synthetic-disposable"},
            "vectors": [
                {"id": f"CRY-{number:03d}", "status": "not_run", "reason": "Awaiting implementation runner."}
                for number in range(1, 17)
            ],
            "counts": {"passed": 0, "failed": 0, "skipped": 0, "not_run": 16},
        }

    def test_crypto_execution_report_requires_provenance_and_all_vectors(self):
        self.assertEqual(MODULE.validate_crypto_execution_report(self.crypto_execution_report()), [])

    def test_crypto_execution_report_rejects_missing_evidence_and_vectors(self):
        report = self.crypto_execution_report()
        report["vectors"][0] = {"id": "CRY-001", "status": "passed", "evidence_urls": []}
        report["vectors"].pop()
        errors = MODULE.validate_crypto_execution_report(report)
        self.assertTrue(any("requires exact evidence URLs" in error for error in errors))
        self.assertTrue(any("vector set mismatch" in error for error in errors))

    def test_crypto_execution_report_rejects_wrong_counts_and_secret_fields(self):
        report = self.crypto_execution_report()
        report["counts"]["not_run"] = 15
        report["vectors"][0]["receipt"] = "must-never-be-recorded"
        errors = MODULE.validate_crypto_execution_report(report)
        self.assertTrue(any("counts must match" in error for error in errors))
        self.assertTrue(any("forbidden secret-bearing field" in error for error in errors))

    def test_crypto_execution_report_preserves_production_boundary(self):
        report = self.crypto_execution_report()
        report["production_acceptance"] = "accepted"
        report["environment"]["identities"] = "production"
        errors = MODULE.validate_crypto_execution_report(report)
        self.assertTrue(any("production acceptance boundary" in error for error in errors))
        self.assertTrue(any("synthetic identities" in error for error in errors))


    def test_crypto_execution_report_schema_requires_explicit_vector_outcomes(self):
        root = SCRIPT.parents[1]
        schema = json.loads(
            (root / "docs/security/CRY_EXECUTION_REPORT.schema.json").read_text(encoding="utf-8")
        )
        self.assertIn("vectors", schema["required"])
        item = schema["properties"]["vectors"]["items"]
        self.assertEqual(item["properties"]["status"]["enum"], ["passed", "failed", "skipped", "not_run"])
        self.assertEqual(schema["properties"]["production_acceptance"]["const"], "not-established")

    def test_crypto_execution_report_schema_pattern_matches_exact_vector_ids(self):
        root = SCRIPT.parents[1]
        schema = json.loads(
            (root / "docs/security/CRY_EXECUTION_REPORT.schema.json").read_text(encoding="utf-8")
        )
        pattern = schema["properties"]["vectors"]["items"]["properties"]["id"]["pattern"]
        self.assertTrue(all(re.fullmatch(pattern, f"CRY-{number:03d}") for number in range(1, 17)))
        for invalid in ("CRY-000", "CRY-017", "CRY-01", "CRY-0017", "CRY-0001"):
            with self.subTest(invalid=invalid):
                self.assertIsNone(re.fullmatch(pattern, invalid))

        # JSON Schema must require each normative CRY identifier exactly once.
        vectors_schema = schema["properties"]["vectors"]
        self.assertTrue(vectors_schema["uniqueItems"])
        exact_ids = {
            rule["properties"]["vectors"]["contains"]["properties"]["id"]["const"]:
            (rule["properties"]["vectors"]["minContains"], rule["properties"]["vectors"]["maxContains"])
            for rule in schema["allOf"]
        }
        self.assertEqual(
            exact_ids,
            {f"CRY-{number:03d}": (1, 1) for number in range(1, 17)},
        )


if __name__ == "__main__":
    unittest.main()
