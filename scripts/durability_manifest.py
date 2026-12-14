"""Semantic checks for the synthetic DUR-001..015 contract manifest.

This validates repository-owned specification metadata only. It does not execute
or certify a production implementation.
"""
from __future__ import annotations

EXPECTED = {
    "DUR-001": ("client-loses-response-after-part-object-and-receipt-durable", "stable", ["GET exposes the exact accepted part; identical retry returns the same receipt."]),
    "DUR-002": ("two-concurrent-identical-part-puts", "stable", ["Exactly one part is accepted and both callers receive equivalent stable results."]),
    "DUR-003": ("two-concurrent-different-payloads-for-one-part-number", "conflict", ["Exactly one payload wins; the other receives PART_CONFLICT and accepted bytes are not overwritten."]),
    "DUR-004": ("crash-after-object-write-before-metadata-receipt-commit", "reconcile", ["The orphan is discoverable or the receipt is safely completed; no unrecorded part is acknowledged."]),
    "DUR-005": ("crash-after-metadata-receipt-commit", "preserve", ["The referenced part remains present and passes digest and length verification after restart."]),
    "DUR-006": ("crash-during-finalization-before-final-object-write", "resume", ["Retry resumes from durable state without duplicate publication."]),
    "DUR-007": ("crash-after-final-object-write-before-metadata-publication", "reconcile", ["Retry adopts one verified object or safely cleans the orphan; no duplicate visible recording."]),
    "DUR-008": ("crash-after-metadata-publication", "available", ["The recording remains available and final-object integrity is verified."]),
    "DUR-009": ("expiry-worker-crashes-after-claiming-cleanup", "retry", ["The durable lease is reclaimed and cleanup resumes idempotently."]),
    "DUR-010": ("object-delete-succeeds-before-worker-result-commit", "retry", ["Retry verifies absence and advances cleanup state exactly once."]),
    "DUR-011": ("metadata-store-unavailable-during-acknowledgement", "reject", ["The server does not acknowledge success for an unrecorded durable part."]),
    "DUR-012": ("same-idempotency-key-with-changed-normalized-payload", "conflict", ["Return IDEMPOTENCY_CONFLICT and do not create a second resource."]),
    "DUR-013": ("idempotency-retry-after-process-restart", "replay", ["Return the original operation/resource and stable response projection."]),
    "DUR-014": ("quota-race-across-concurrent-uploads", "quota", ["Committed plus reserved usage never exceeds the configured tenant limit."]),
    "DUR-015": ("oversized-or-slow-streaming-request", "bounded", ["Enforce bounded memory/time and stable size, rate-limit or timeout behavior without leaked reservations."]),
}


def validate_manifest(manifest: dict) -> list[str]:
    errors = []
    if manifest.get("profile") != "remote-vault-production-durability-v1":
        errors.append("durability manifest profile identifier is missing or incorrect")
    if manifest.get("fixture_class") != "synthetic-test-vector-manifest":
        errors.append("durability manifest is not marked as synthetic test data")
    notice = str(manifest.get("security_notice", "")).lower()
    if "synthetic" not in notice or "production" not in notice:
        errors.append("durability manifest must identify synthetic data and disclaim production evidence")
    if manifest.get("execution_status") != "specification-only":
        errors.append("durability manifest must remain specification-only")
    if manifest.get("production_acceptance_required") is not True:
        errors.append("durability manifest must preserve the production acceptance boundary")

    vectors = manifest.get("vectors")
    if not isinstance(vectors, list):
        return errors + ["durability vectors must be an array"]
    observed = {}
    for index, vector in enumerate(vectors):
        if not isinstance(vector, dict):
            errors.append(f"durability vector at index {index} is not an object")
            continue
        vector_id = vector.get("id")
        if not isinstance(vector_id, str) or vector_id not in EXPECTED:
            errors.append(f"durability vector at index {index} has an unknown ID")
            continue
        if vector_id in observed:
            errors.append(f"duplicate durability vector: {vector_id}")
        observed[vector_id] = vector
        condition, result, invariants = EXPECTED[vector_id]
        if vector.get("condition") != condition:
            errors.append(f"{vector_id} condition does not match the reviewed DUR profile")
        expected = vector.get("expected")
        if not isinstance(expected, dict):
            errors.append(f"{vector_id} has no expected object")
            continue
        if expected.get("result") != result:
            errors.append(f"{vector_id} expected.result must be {result}")
        if expected.get("invariants") != invariants:
            errors.append(f"{vector_id} expected.invariants do not match the reviewed DUR profile")

    if set(observed) != set(EXPECTED):
        errors.append(
            "durability vector set mismatch; "
            f"missing={sorted(set(EXPECTED) - set(observed))}, "
            f"extra={sorted(set(observed) - set(EXPECTED))}"
        )
    return errors
