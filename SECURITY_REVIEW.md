# Security review — draft contract and conformance harness

**Review status:** security review started; stable v1 release is **not approved**.

This review covers the published normative draft, OpenAPI document, deterministic mock server and executable adapters. It is not a penetration test or a certification of a production deployment.

## Findings and release gates

| ID | Severity | Finding | Required disposition |
|---|---|---|---|
| RV-SEC-001 | Critical | The mock server accepts `Bearer mock:<subject>`; this is intentionally forgeable and has no issuer, audience, signature, expiry or revocation proof. | Keep mock listener loopback-only in examples and test-only. Production implementations MUST use verified bearer credentials and MUST NOT reuse this parser. Add a production-auth conformance profile before stable v1. |
| RV-SEC-002 | High | Current mock upload handling accepts arbitrary part bytes without validating Content-Range, Digest, total size, part boundaries, duplicate-part conflicts or complete-object SHA-256. | Implement strict upload validation and add UP-001..UP-009 vectors before stable v1. |
| RV-SEC-003 | High | The current mock idempotency check only checks header presence; it does not bind key to subject, operation and normalized request or reject changed-body reuse. | Implement an idempotency ledger and IDEM-001/002 tests. |
| RV-SEC-004 | High | The current mock account-deletion receipt is checked by length only and stored in plaintext; the status route uses a fixed synthetic receipt in tests. | Mock-only fixture behavior must be clearly isolated. Production must validate canonical unpadded base64url 256-bit entropy, store only a keyed digest, and rate-limit receipt polling. |
| RV-SEC-005 | High | Current list pagination is not cursor-backed and does not guarantee stable ordering. | Implement opaque subject-scoped cursors and PAGE-001/002 tests. |
| RV-SEC-006 | High | Current in-memory mock cannot prove durability, crash recovery, transactional ownership boundaries or deletion completion. | State explicitly as mock-only; production acceptance requires durable adapter integration and crash/restart tests. |
| RV-SEC-007 | Medium | Error envelopes omit required `request_id`; some error codes and response fields differ from OpenAPI. | Normalize every error response and validate response schemas. |
| RV-SEC-008 | Medium | The contract has no formal threat model, rate-limit policy, abuse controls, key rotation profile or operational incident procedure. | Complete `docs/security/THREAT_MODEL.md` and security checklist before stable v1. |

## Threat model boundaries

Assets: access tokens, device/session state, recording metadata, uploaded bytes, deletion receipts, deletion state and opaque resource identifiers.

Trust boundaries: client-to-API; identity provider-to-API; API-to-durable metadata store; API-to-object store; API-to-provider deletion adapters; operator/admin control plane.

Primary threats: cross-tenant IDOR, forged/expired/replayed credentials, receipt theft and brute force, idempotency-key collision/reuse, upload range/digest manipulation, oversized bodies/resource exhaustion, stale cursor replay across tenants, information leakage through errors/logs, incomplete deletion reported as complete, and backup restore resurrecting deleted data.

## Stable v1 approval checklist

- [ ] All Critical and High findings closed with code and exact-head CI evidence.
- [ ] Go, Kotlin and Swift adapters pass the same normative case IDs against the same mock behavior.
- [ ] OpenAPI request and response schemas are validated, not merely YAML-parsed.
- [ ] Fuzz/property tests cover parsers, ranges, cursors, idempotency and receipt decoding.
- [ ] Production identity validation and authorization integration profile is independently tested.
- [ ] Durable upload finalization, deletion and restart/recovery behavior are proven against supported storage adapters.
- [ ] Provider deletion, backup retention and legal-hold states remain distinct and evidence-backed.
- [ ] Compatibility and deprecation policy is approved.
- [ ] A security review of the production implementation and deployment configuration is completed.
- [ ] Release owner explicitly approves the immutable stable tag.

Until every box is checked, publish only draft versions and do not advertise stable v1 conformance.
