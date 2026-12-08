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
IDN_EXPECTED = {
    **{f"IDN-{n:03d}": 401 for n in (2, 3, 4, 5, 6, 7, 8, 12, 14)},
    "IDN-001": 200,
    "IDN-009": 403,
    "IDN-010": 404,
    "IDN-011": 404,
    "IDN-013": 200,
}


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
        "Kotlin adapter": {"UP-009", *{f"DEL-{n:03d}" for n in range(4, 10)}},
        "Swift adapter": {"UP-009", *{f"DEL-{n:03d}" for n in range(4, 10)}},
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

    cases = extract_case_ids(cases_path.read_text(encoding="utf-8"))
    if not cases:
        errors.append("no conformance case IDs found in conformance/CASES.md")
    matrix = parse_adapter_matrix(matrix_path.read_text(encoding="utf-8"))
    errors.extend(validate_matrix(cases, matrix))

    identity = json.loads(identity_path.read_text(encoding="utf-8"))
    errors.extend(validate_identity_manifest(identity))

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
        f"{len(matrix)} adapter coverage columns."
    )
    print("Scope: repository manifests only; no production conformance is implied.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
