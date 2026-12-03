# Security review — draft contract and conformance harness

**Review status:** security review started; stable v1 release is **not approved**.

This review covers the published normative draft, OpenAPI document, deterministic mock server and executable adapters. It is not a penetration test or a certification of a production deployment.

## Findings and release gates

| ID | Severity | Finding | Required disposition |
|---|---|---|---|
| RV-SEC-001 | Critical | The mock server accepts `Bearer mock:<subject>`; this is intentionally forgeable and has no issuer, audience, signature or expiry proof. The listener is now restricted to loopback by default and rejects non-loopback binds. | Keep the mock test-only and loopback-only. Production implementations MUST use verified bearer credentials and MUST NOT reuse this parser. Add a production-auth conformance profile before stable v1. |
| RV-SEC-002 | High | The deterministic mock now validates Content-Range, part digest, total size, part boundaries, duplicate-part conflicts and complete-object SHA-256. Production durability, bounded streaming and crash recovery are not proven by this in-memory implementation. | Keep production upload streaming/durability tests as a stable-v1 gate; extend the shared adapters to all UP vectors (#11). |
| RV-SEC-003 | High | The mock now binds idempotency keys to subject, operation and normalized request and rejects changed-payload reuse. Its ledger is in-memory and cannot prove durable replay after process restart. | Implement durable production idempotency storage and crash/restart replay tests before stable v1. |
| RV-SEC-004 | High | The mock now validates canonical unpadded base64url 256-bit receipts and stores only a SHA-256 digest. The test receipt is intentionally synthetic. Production still requires a keyed digest, rate limiting, secret rotation and abuse monitoring. | Implement production receipt keying/rate limits and test invalid, replayed and cross-subject receipt use (#11/#12). |
| RV-SEC-005 | High | The mock now returns opaque base64url cursors bound to the subject and stable ID ordering. The cursor is not signed, encrypted or expiring and is not suitable for production. | Add authenticated/expiring production cursors and PAGE-001/002 tests (#11/#12). |
| RV-SEC-006 | High | Current in-memory mock cannot prove durability, crash recovery, transactional ownership boundaries or deletion completion. | State explicitly as mock-only; production acceptance requires durable adapter integration and crash/restart tests. |
| RV-SEC-007 | Medium | Mock errors now include `request_id`, but request/response schema parity and the full stable error-code matrix are not yet exhaustively validated. | Add OpenAPI schema validation and shared error-envelope vectors (#11). |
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


## Mitigation update — PR #13 and loopback hardening

PR #13 hardened deterministic mock behavior for upload integrity, idempotency, receipt decoding, subject-bound cursors and request IDs. PR #16 adds and tests a loopback-only listener boundary for the forgeable mock identity scheme. Neither change closes production identity, durable storage, cryptographic cursor, keyed receipt digest/rate-limit or crash-recovery requirements.

The in-memory mock has now closed part of RV-SEC-002 through RV-SEC-005 and RV-SEC-007 for deterministic test behavior: strict upload range/digest/full-object verification, subject/operation/request-scoped idempotency, canonical deletion receipt decoding with digest-only lookup, subject-bound cursors, and request IDs on errors. These changes do not close the corresponding production findings because the mock has no durable storage, cryptographic cursor, keyed receipt digest/rate limit, production identity verification or crash-recovery proof. See `conformance/ADAPTER_MATRIX.md`, #11 and #12.


## Production implementation inventory — 2026-12-04

This repository-level review distinguishes deterministic mock coverage from production evidence. The current repository does **not** contain a deployable production Remote Vault API implementation.

| Security surface | Current repository evidence | Production disposition |
|---|---|---|
| Runtime/server | `cmd/mock-server/main.go` starts the deterministic mock only. | No production API runtime to review. |
| Identity | `internal/mockvault/server.go` uses `principal()` to accept `Bearer mock:<subject>`; it does not verify issuer, audience, signature, expiry, revocation or scopes. | Test-only identity. Loopback binding limits exposure but does not make the credential trustworthy. |
| Metadata and idempotency | `Server` stores devices, recordings, uploads, deletions and idempotency entries in process-local Go maps. | No durable transactions, persistence, retention or restart replay evidence. |
| Upload bytes | Parts are held in memory; the mock reads bounded request bodies and assembles the object in process memory. | No durable object-store adapter, streaming-to-storage proof, quota accounting or crash-safe finalization. |
| Deletion | The mock creates synthetic deletion states; there is no cleanup worker or provider adapter. | No proof of local object erasure, provider erasure, backup expiry or retry after worker/process failure. |
| Deletion receipts | Mock lookup uses an unkeyed SHA-256 digest of the synthetic receipt. | No production keyed digest, key rotation, abuse/rate-limit or monitoring evidence. |
| Pagination cursors | Mock cursor is base64url-encoded subject/offset data without authentication, encryption or expiry. | Not safe as a production cursor; tampering and replay protections remain required. |
| Operations | No production deployment configuration, incident runbook, key lifecycle procedure or backup/restore evidence is included. | Operational security acceptance remains unassessed. |

### Required production evidence workstreams

- **#18 — verified identity and tenant authorization:** issuer/audience/signature/JWKS policy, expiry/revocation/scopes, subject derivation, tenant isolation and negative credential vectors against a deployable identity-enabled implementation.
- **#19 — durable upload and idempotency:** persistent ledgers, transactional ownership, durable part receipts, bounded streaming, quotas, finalization and restart/crash-recovery vectors against supported metadata/object-storage adapters.
- **#20 — receipt and cursor cryptography:** keyed receipt digests, cursor integrity/expiry/scope binding, key rotation, constant-time comparison, rate limits and abuse monitoring.
- **#21 — provider erasure and operations:** provider/backup retention states, legal exceptions, incident response, safe logging, operational ownership and tested recovery procedures.

### Release decision

The in-memory mock remains useful for deterministic contract tests only. Passing mock tests, including the loopback listener boundary and COMP-001/002 vectors, MUST NOT be presented as production security evidence. #12 remains open until the production implementation and supported storage/provider adapters are available for review, all Critical/High findings have evidence-backed closure, and the release owner explicitly approves the stable tag. No stable-v1 approval is granted by this audit.
