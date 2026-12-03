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
