#!/usr/bin/env python3
"""Fail-closed consistency checks for the published conformance manifests.

This validates repository-owned contract metadata only. It does not execute or
certify a production implementation.
"""
from __future__ import annotations

import json
import re
import sys
from pathlib import Path

CASE_ID = re.compile(r"^[A-Z][A-Z0-9]*-\d{3}$")
CASE_GROUP = re.compile(r"^([A-Z][A-Z0-9]*)-(\d{3})(?:\.\.(\d{3}))?$")
CRY_EXPECTED = {
    **{f"CRY-{n:03d}": result for n, result in {
        1: "accept", 2: "reject", 3: "reject", 4: "reject", 5: "reject",
        6: "throttle", 7: "rotation", 8: "incident", 9: "reject",
        10: "reject", 11: "reject", 12: "reject", 13: "rotation",
        14: "reject", 15: "continue", 16: "redaction",
    }.items()},
}
CRY_EXPECTED_CONDITIONS = {
    "CRY-001": "canonical-32-byte-receipt",
    "CRY-002": "padded-invalid-alphabet-or-noncanonical-receipt",
    "CRY-003": "receipt-decoding-to-fewer-or-more-than-32-bytes",
    "CRY-004": "unknown-receipt",
    "CRY-005": "receipt-bound-to-another-operation-or-subject",
    "CRY-006": "high-volume-invalid-receipt-polling",
    "CRY-007": "receipt-key-rotation-with-unexpired-receipts",
    "CRY-008": "receipt-key-compromise-or-retirement",
    "CRY-009": "cursor-modified-in-transit",
    "CRY-010": "expired-cursor-or-implausible-issued-at",
    "CRY-011": "cursor-replayed-by-another-subject-or-tenant",
    "CRY-012": "cursor-replayed-with-changed-filter-sort-or-api-major",
    "CRY-013": "cursor-key-rotation",
    "CRY-014": "unknown-key-id-unsupported-format-or-malformed-ciphertext",
    "CRY-015": "same-subject-same-query-cursor-replay-before-expiry",
    "CRY-016": "receipt-or-cursor-present-in-application-or-edge-logs",
}
CRY_EXPECTED_INVARIANTS = {
    "CRY-001": ["Persist only a keyed digest; receipt status is scoped to its associated deletion operation."],
    "CRY-002": ["Reject uniformly; do not mutate deletion state."],
    "CRY-003": ["Reject uniformly; do not mutate deletion state."],
    "CRY-004": ["Match externally visible invalid-receipt behavior; disclose no operation existence."],
    "CRY-005": ["Reject cross-operation and cross-subject status access."],
    "CRY-006": ["Activate rate limits or adaptive throttling; telemetry contains no receipt secret."],
    "CRY-007": ["Old receipts verify only with retained verify-only keys; new receipts use the active key."],
    "CRY-008": ["Invalidate affected credentials through the emergency procedure and emit auditable secret-free events."],
    "CRY-009": ["Fail authentication and return no page data."],
    "CRY-010": ["Reject uniformly and return no page data."],
    "CRY-011": ["Reject cross-subject and cross-tenant continuation."],
    "CRY-012": ["Reject query changes; do not widen the result set."],
    "CRY-013": ["Accept old cursors only during configured decrypt-only overlap; issue new cursors with the active key."],
    "CRY-014": ["Fail closed; never fetch keys from token-controlled locations."],
    "CRY-015": ["Preserve stable continuation semantics without bypassing resource authorization."],
    "CRY-016": ["Automated redaction checks prove raw receipt and cursor secrets are absent."],
}
IDN_EXPECTED = {
    **{f"IDN-{n:03d}": 401 for n in (2, 3, 4, 5, 6, 7, 8, 12, 14)},
    "IDN-001": 200,
    "IDN-009": 403,
    "IDN-010": 404,
    "IDN-011": 404,
    "IDN-013": 200,
}

DELETION_STATE_PRECEDENCE = [
    "local_cleanup_pending",
    "provider_pending",
    "backup_retention_pending",
    "retention_exception",
    "completed",
]
DELETION_EXPECTED_CASE_IDS = [
    "DEL-004", "DEL-005", "DEL-006", "DEL-007", "DEL-007", "DEL-008", "DEL-009"
]
DELETION_COUNTER_FIELDS = (
    "local_cleanup_pending",
    "provider_erasure_pending",
    "backup_retention_pending",
    "retention_exception_count",
)

IDN_EXPECTED_TOKEN_CASES = {
    "IDN-001": "valid_signed_access_token",
    "IDN-002": "missing_or_malformed_bearer",
    "IDN-003": "expired_access_token",
    "IDN-004": "wrong_issuer",
    "IDN-005": "wrong_audience",
    "IDN-006": "invalid_signature_or_disallowed_algorithm",
    "IDN-007": "unknown_kid_after_bounded_jwks_refresh",
    "IDN-008": "revoked_token",
    "IDN-009": "missing_operation_scope",
    "IDN-010": "valid_token_for_other_subject_resource",
    "IDN-011": "client_subject_or_tenant_override",
    "IDN-012": "jwks_unavailable_without_acceptable_cached_key",
    "IDN-013": "signing_key_rotation",
    "IDN-014": "id_token_instead_of_access_token",
}
IDN_EXPECTED_ROTATION_INVARIANT = "retired key rejected after overlap deadline"



def markdown_table_rows(markdown: str):
    for line in markdown.splitlines():
        stripped = line.strip()
        if stripped.startswith("|") and stripped.endswith("|"):
            cells = [cell.strip() for cell in stripped.strip("|").split("|")]
            if cells and not all(set(cell) <= {"-", ":"} for cell in cells):
                yield cells


def extract_case_ids(markdown: str) -> set[str]:
    result = set()
    for cells in markdown_table_rows(markdown):
        if not cells:
            continue
        match = CASE_ID.fullmatch(cells[0])
        if match:
            result.add(cells[0])
    return result


def expand_case_group(group: str) -> set[str]:
    match = CASE_GROUP.fullmatch(group.strip())
    if not match:
        raise ValueError(f"invalid case group: {group!r}")
    prefix, first, last = match.groups()
    start = int(first)
    end = int(last) if last else start
    if end < start or end - start > 999:
        raise ValueError(f"invalid case range: {group!r}")
    return {f"{prefix}-{number:03d}" for number in range(start, end + 1)}


def parse_adapter_matrix(markdown: str):
    """Parse executable coverage separately from mock-only coverage."""
    headers = None
    coverage = {}
    for cells in markdown_table_rows(markdown):
        if cells[0] == "Case IDs":
            headers = cells[1:]
            continue
        if not headers or len(cells) != len(headers) + 1:
            continue
        groups = set()
        for token in cells[0].split(","):
            groups.update(expand_case_group(token.strip()))
        for column, value in zip(headers, cells[1:]):
            value = value.lower()
            if value not in {"yes", "no", "mock-only"}:
                raise ValueError(f"unexpected matrix value {value!r} for {column}")
            entry = coverage.setdefault(column, {"yes": set(), "mock-only": set()})
            if value in {"yes", "mock-only"}:
                entry[value].update(groups)
    if not headers:
        raise ValueError("adapter matrix header is missing")
    return coverage


def validate_identity_manifest(manifest: dict) -> list[str]:
    errors = []
    if manifest.get("profile") != "remote-vault-production-identity-v1":
        errors.append("identity manifest profile identifier is missing or incorrect")
    if manifest.get("fixture_class") != "synthetic-test-vector-manifest":
        errors.append("identity manifest is not marked as synthetic test data")
    notice = str(manifest.get("security_notice", "")).lower()
    if "synthetic" not in notice or "production" not in notice:
        errors.append("identity manifest must warn that vectors are synthetic and not production credentials")

    vectors = manifest.get("vectors")
    if not isinstance(vectors, list):
        return errors + ["identity vectors must be an array"]
    observed = {}
    for index, vector in enumerate(vectors):
        if not isinstance(vector, dict):
            errors.append(f"identity vector at index {index} is not an object")
            continue
        vector_id = vector.get("id")
        expected = vector.get("expected")
        if not isinstance(vector_id, str) or not CASE_ID.fullmatch(vector_id):
            errors.append(f"identity vector at index {index} has an invalid ID")
            continue
        if vector_id in observed:
            errors.append(f"duplicate identity vector: {vector_id}")
        observed[vector_id] = vector
        if vector.get("token_case") != IDN_EXPECTED_TOKEN_CASES.get(vector_id):
            errors.append(f"{vector_id} token_case does not match the reviewed IDN profile")
        if vector_id == "IDN-001":
            claims = vector.get("claims")
            required_claims = {
                "iss": "https://identity.test.invalid",
                "aud": ["remote-vault-test"],
                "sub": "user-a",
                "iat": "valid",
                "exp": "valid",
                "scope": "vault:read",
            }
            if not isinstance(claims, dict) or any(claims.get(key) != value for key, value in required_claims.items()):
                errors.append("IDN-001 must retain the complete valid signed access-token claim set")
        if vector_id == "IDN-013":
            if not isinstance(expected, dict) or expected.get("invariant") != IDN_EXPECTED_ROTATION_INVARIANT:
                errors.append("IDN-013 must require rejection of the retired key after the overlap deadline")
        if not isinstance(expected, dict) or not isinstance(expected.get("status"), int):
            errors.append(f"{vector_id} has no integer expected.status")
            continue
        if expected["status"] not in (200, 401, 403, 404):
            errors.append(f"{vector_id} uses an unexpected identity status")
        required = IDN_EXPECTED.get(vector_id)
        if required is None:
            errors.append(f"{vector_id} is not part of the reviewed IDN-001..014 profile")
        elif expected["status"] != required:
            errors.append(f"{vector_id} expected status must be {required}, got {expected['status']}")
        if expected["status"] in (401, 403, 404) and not expected.get("error_code"):
            errors.append(f"{vector_id} must declare a stable error_code")
    expected_ids = set(IDN_EXPECTED)
    if set(observed) != expected_ids:
        missing = sorted(expected_ids - set(observed))
        extra = sorted(set(observed) - expected_ids)
        errors.append(f"identity vector set mismatch; missing={missing}, extra={extra}")
    return errors



def validate_crypto_manifest(manifest: dict) -> list[str]:
    errors = []
    if manifest.get("profile") != "remote-vault-receipt-cursor-v1":
        errors.append("crypto manifest profile identifier is missing or incorrect")
    if manifest.get("fixture_class") != "synthetic-test-vector-manifest":
        errors.append("crypto manifest is not marked as synthetic test data")
    notice = str(manifest.get("security_notice", "")).lower()
    if "synthetic" not in notice or "production" not in notice:
        errors.append("crypto manifest must warn that vectors are synthetic and not production evidence")
    if manifest.get("execution_status") != "specification-only":
        errors.append("crypto manifest must remain specification-only until an implementation runner exists")
    if manifest.get("production_acceptance_required") is not True:
        errors.append("crypto manifest must preserve the production acceptance boundary")

    vectors = manifest.get("vectors")
    if not isinstance(vectors, list):
        return errors + ["crypto vectors must be an array"]
    observed = {}
    for index, vector in enumerate(vectors):
        if not isinstance(vector, dict):
            errors.append(f"crypto vector at index {index} is not an object")
            continue
        vector_id = vector.get("id")
        if not isinstance(vector_id, str) or len(vector_id) != 7 or not vector_id.startswith("CRY-") or not vector_id[4:].isdigit():
            errors.append(f"crypto vector at index {index} has an invalid ID")
            continue
        if vector_id in observed:
            errors.append(f"duplicate crypto vector: {vector_id}")
        observed[vector_id] = vector
        if vector.get("condition") != CRY_EXPECTED_CONDITIONS.get(vector_id):
            errors.append(f"{vector_id} condition does not match the reviewed CRY profile")
        expected = vector.get("expected")
        if not isinstance(expected, dict):
            errors.append(f"{vector_id} has no expected object")
            continue
        required_result = CRY_EXPECTED.get(vector_id)
        if required_result is None:
            errors.append(f"{vector_id} is not part of the reviewed CRY-001..016 profile")
        elif expected.get("result") != required_result:
            errors.append(f"{vector_id} expected.result must be {required_result}")
        invariants = expected.get("invariants")
        if invariants != CRY_EXPECTED_INVARIANTS.get(vector_id):
            errors.append(f"{vector_id} expected.invariants do not match the reviewed CRY profile")

    expected_ids = set(CRY_EXPECTED)
    if set(observed) != expected_ids:
        missing = sorted(expected_ids - set(observed))
        extra = sorted(set(observed) - expected_ids)
        errors.append(f"crypto vector set mismatch; missing={missing}, extra={extra}")
    return errors


def validate_deletion_projection_manifest(manifest: dict) -> list[str]:
    """Validate mock-only deletion projection vectors against normative state precedence."""
    errors = []
    if manifest.get("profile") != "remote-vault-deletion-projection-draft":
        errors.append("deletion manifest profile identifier is missing or incorrect")
    if manifest.get("mock_only") is not True:
        errors.append("deletion manifest must remain explicitly mock-only")
    if manifest.get("execution_status") != "mock-only":
        errors.append("deletion manifest execution_status must remain mock-only")
    if manifest.get("production_acceptance_required") is not True:
        errors.append("deletion manifest must preserve the production acceptance boundary")
    if manifest.get("state_precedence") != DELETION_STATE_PRECEDENCE:
        errors.append("deletion manifest state_precedence must match OPERATIONS_PROFILE.md")

    vectors = manifest.get("vectors")
    if not isinstance(vectors, list):
        return errors + ["deletion projection vectors must be an array"]
    observed_case_ids = []
    seen_scenarios = set()
    for index, vector in enumerate(vectors):
        if not isinstance(vector, dict):
            errors.append(f"deletion vector at index {index} is not an object")
            continue
        case_id = vector.get("case_id")
        if not isinstance(case_id, str):
            errors.append(f"deletion vector at index {index} has an invalid case_id")
            continue
        observed_case_ids.append(case_id)
        counts = {}
        valid_counts = True
        for field in DELETION_COUNTER_FIELDS:
            value = vector.get(field)
            if type(value) is not int or value < 0:
                errors.append(f"{case_id} {field} must be a non-negative integer")
                valid_counts = False
            else:
                counts[field] = value
        absence_verified = vector.get("absence_verified")
        if type(absence_verified) is not bool:
            errors.append(f"{case_id} absence_verified must be boolean")
            continue
        if not valid_counts:
            continue
        outstanding = any(counts.values())
        if absence_verified and outstanding:
            errors.append(f"{case_id} cannot verify absence while deletion obligations remain")
        if not absence_verified and not outstanding:
            errors.append(f"{case_id} must retain an explicit pending obligation until absence is verified")

        if counts["local_cleanup_pending"] > 0:
            expected_state = "local_cleanup_pending"
        elif counts["provider_erasure_pending"] > 0:
            expected_state = "provider_pending"
        elif counts["backup_retention_pending"] > 0:
            expected_state = "backup_retention_pending"
        elif counts["retention_exception_count"] > 0:
            expected_state = "retention_exception"
        elif absence_verified:
            expected_state = "completed"
        else:
            expected_state = None
        if expected_state is not None and vector.get("expected_state") != expected_state:
            errors.append(f"{case_id} expected_state must be {expected_state}")

        signature = (
            case_id,
            counts["local_cleanup_pending"],
            counts["provider_erasure_pending"],
            counts["backup_retention_pending"],
            counts["retention_exception_count"],
            absence_verified,
        )
        if signature in seen_scenarios:
            errors.append(f"duplicate deletion projection scenario: {case_id}")
        seen_scenarios.add(signature)

    if observed_case_ids != DELETION_EXPECTED_CASE_IDS:
        errors.append(
            "deletion vector case set mismatch; "
            f"expected={DELETION_EXPECTED_CASE_IDS}, observed={observed_case_ids}"
        )
    return errors


def validate_matrix(case_ids: set[str], coverage: dict[str, set[str] | dict[str, set[str]]]) -> list[str]:
    errors = []
    if not coverage:
        return ["adapter matrix contains no executable coverage columns"]
    required_deferred = {f"UP-{n:03d}" for n in (9,)} | {
        f"DEL-{n:03d}" for n in range(3, 13)
    }
    # Mock-only vectors exercise public projections against the deterministic
    # fixture. They are executable coverage, never production acceptance.
    allowed_mock_only = {
        "Go mock-server tests": {"UP-009", *{f"DEL-{n:03d}" for n in range(4, 13)}},
        "Kotlin adapter": {"UP-009", *{f"DEL-{n:03d}" for n in range(4, 13)}},
        "Swift adapter": {"UP-009", *{f"DEL-{n:03d}" for n in range(4, 13)}},
    }
    for adapter, entry in coverage.items():
        if isinstance(entry, dict):
            passed = entry.get("yes", set())
            mock_only = entry.get("mock-only", set())
            covered = passed | mock_only
        else:
            # Backward-compatible input for unit callers and existing tests.
            passed = entry
            mock_only = set()
            covered = entry
        unknown = sorted(covered - case_ids)
        if unknown:
            errors.append(f"{adapter} claims cases absent from CASES.md: {unknown}")
        false_passes = sorted(required_deferred & passed)
        if false_passes:
            errors.append(f"{adapter} claims production-deferred cases as passing: {false_passes}")
        disallowed_mock = sorted((required_deferred - allowed_mock_only.get(adapter, set())) & mock_only)
        if disallowed_mock:
            errors.append(f"{adapter} claims unsupported mock-only deferred cases: {disallowed_mock}")
    missing_deferred = sorted(required_deferred - case_ids)
    if missing_deferred:
        errors.append(f"deferred cases are missing from CASES.md: {missing_deferred}")
    return errors


def main() -> int:
    root = Path(__file__).resolve().parents[1]
    errors = []
    cases_path = root / "conformance/CASES.md"
    matrix_path = root / "conformance/ADAPTER_MATRIX.md"
    identity_path = root / "fixtures/identity/vectors.json"
    crypto_path = root / "fixtures/receipt-cursor-vectors.json"
    deletion_path = root / "fixtures/deletion-retention-state-vectors.json"

    cases = extract_case_ids(cases_path.read_text(encoding="utf-8"))
    if not cases:
        errors.append("no conformance case IDs found in conformance/CASES.md")
    matrix = parse_adapter_matrix(matrix_path.read_text(encoding="utf-8"))
    errors.extend(validate_matrix(cases, matrix))

    identity = json.loads(identity_path.read_text(encoding="utf-8"))
    errors.extend(validate_identity_manifest(identity))

    crypto = json.loads(crypto_path.read_text(encoding="utf-8"))
    errors.extend(validate_crypto_manifest(crypto))

    deletion = json.loads(deletion_path.read_text(encoding="utf-8"))
    errors.extend(validate_deletion_projection_manifest(deletion))

    fixture_paths = sorted((root / "fixtures").rglob("*.json"))
    for path in fixture_paths:
        try:
            json.loads(path.read_text(encoding="utf-8"))
        except (OSError, UnicodeError, json.JSONDecodeError) as exc:
            errors.append(f"invalid JSON fixture {path.relative_to(root)}: {exc}")

    if errors:
        for error in errors:
            print(f"ERROR: {error}", file=sys.stderr)
        return 1
    print(
        f"Contract manifests valid: {len(cases)} conformance cases, "
        f"{len(fixture_paths)} JSON fixtures, "
        f"{len(identity['vectors'])} identity vectors, "
        f"{len(crypto['vectors'])} cryptographic vectors, "
        f"{len(deletion['vectors'])} deletion projection vectors, "
        f"{len(matrix)} adapter coverage columns."
    )
    print("Scope: repository manifests only; no production conformance is implied.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())


if __name__ == "__main__":
    raise SystemExit(main())


CRY_REPORT_STATUSES = {"passed", "failed", "skipped", "not_run"}
CRY_REPORT_IDS = {f"CRY-{number:03d}" for number in range(1, 17)}
CRY_REPORT_SHA = re.compile(r"^[0-9a-f]{40}$")
CRY_REPORT_DIGEST = re.compile(r"@sha256:[0-9a-f]{64}$")
CRY_REPORT_RUN_URL = re.compile(r"^https://github\.com/[^/]+/[^/]+/actions/runs/[1-9][0-9]*$")


def validate_crypto_execution_report(report: dict) -> list[str]:
    """Validate per-vector execution evidence without implying production approval."""
    errors = []
    if report.get("profile") != "remote-vault-receipt-cursor-v1":
        errors.append("crypto execution report profile identifier is missing or incorrect")
    if report.get("report_class") != "implementation-execution-evidence":
        errors.append("crypto execution report class is missing or incorrect")
    if report.get("production_acceptance") != "not-established":
        errors.append("crypto execution report must preserve the production acceptance boundary")

    provenance = report.get("provenance")
    if not isinstance(provenance, dict):
        errors.append("crypto execution report provenance must be an object")
        provenance = {}
    repository_url = provenance.get("implementation_repository")
    if not isinstance(repository_url, str) or not re.fullmatch(r"https://github\.com/[^/]+/[^/]+", repository_url):
        errors.append("implementation_repository must be a GitHub repository URL")
    for field in ("implementation_commit", "contract_commit"):
        value = provenance.get(field)
        if not isinstance(value, str) or not CRY_REPORT_SHA.fullmatch(value):
            errors.append(f"{field} must be an exact 40-character commit SHA")
    if not isinstance(provenance.get("contract_version"), str) or not provenance.get("contract_version"):
        errors.append("contract_version is required")
    run_url = provenance.get("workflow_run_url")
    if not isinstance(run_url, str) or not CRY_REPORT_RUN_URL.fullmatch(run_url):
        errors.append("workflow_run_url must identify an exact GitHub Actions run")
    digests = provenance.get("image_digests")
    if not isinstance(digests, list) or not digests or any(
        not isinstance(item, str) or not CRY_REPORT_DIGEST.search(item) for item in digests
    ):
        errors.append("image_digests must contain immutable sha256-pinned image references")

    environment = report.get("environment")
    if not isinstance(environment, dict) or environment.get("disposable") is not True or environment.get("identities") != "synthetic-disposable":
        errors.append("environment must identify a disposable environment and synthetic identities")

    vectors = report.get("vectors")
    if not isinstance(vectors, list):
        return errors + ["crypto execution report vectors must be an array"]
    observed = {}
    calculated = {"passed": 0, "failed": 0, "skipped": 0, "not_run": 0}
    for index, vector in enumerate(vectors):
        if not isinstance(vector, dict):
            errors.append(f"crypto execution vector at index {index} is not an object")
            continue
        vector_id = vector.get("id")
        if not isinstance(vector_id, str) or vector_id not in CRY_REPORT_IDS:
            errors.append(f"crypto execution vector at index {index} has an unknown ID")
            continue
        if vector_id in observed:
            errors.append(f"duplicate crypto execution vector: {vector_id}")
        observed[vector_id] = vector
        status = vector.get("status")
        if not isinstance(status, str) or status not in CRY_REPORT_STATUSES:
            errors.append(f"{vector_id} has an unsupported execution status")
            continue
        calculated[status] += 1
        evidence = vector.get("evidence_urls", [])
        if not isinstance(evidence, list) or any(not isinstance(url, str) or not url.startswith("https://") for url in evidence):
            errors.append(f"{vector_id} evidence_urls must be HTTPS URLs")
            evidence = []
        if status in {"passed", "failed"} and not evidence:
            errors.append(f"{vector_id} {status} status requires exact evidence URLs")
        if status in {"skipped", "not_run"} and not isinstance(vector.get("reason"), str):
            errors.append(f"{vector_id} {status} status requires a reason")
    if set(observed) != CRY_REPORT_IDS:
        errors.append(
            f"crypto execution vector set mismatch; missing={sorted(CRY_REPORT_IDS - set(observed))}, "
            f"extra={sorted(set(observed) - CRY_REPORT_IDS)}"
        )
    counts = report.get("counts")
    if not isinstance(counts, dict) or any(counts.get(key) != value for key, value in calculated.items()):
        errors.append(f"crypto execution counts must match per-vector statuses: {calculated}")
    if sum(calculated.values()) != 16:
        errors.append("crypto execution report must classify each vector exactly once")

    forbidden = {"receipt", "receipt_bytes", "raw_receipt", "key", "key_material", "token", "credentials", "secret"}
    def inspect_fields(value, path="report"):
        if isinstance(value, dict):
            for key, child in value.items():
                if str(key).lower() in forbidden:
                    errors.append(f"{path} contains forbidden secret-bearing field name: {key}")
                inspect_fields(child, f"{path}.{key}")
        elif isinstance(value, list):
            for index, child in enumerate(value):
                inspect_fields(child, f"{path}[{index}]")
    inspect_fields(report)
    return errors
