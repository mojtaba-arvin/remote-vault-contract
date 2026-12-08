# Security review — draft contract and conformance harness

**Review status:** security review started; stable v1 release is **not approved**.

This review covers the published normative draft, OpenAPI document, deterministic mock server and executable adapters. It is not a penetration test or a certification of a production deployment.

## Findings and release gates

| ID | Severity | Finding | Required disposition |
|---|---|---|---|
| RV-SEC-001 | Critical | The mock accepts intentionally forgeable `Bearer mock:<subject>` credentials. Its listener is restricted to loopback, but it has no issuer, audience, signature or expiry proof. | Keep test-only and loopback-only. Production MUST validate verified bearer credentials and MUST NOT reuse the mock parser. Track profile and integration evidence in #18. |
| RV-SEC-002 | High | The mock validates upload ranges, part digests, boundaries, duplicate conflicts and complete-object SHA-256. It is in-memory and does not prove bounded streaming, durable writes or crash recovery. | Define and verify durable upload behavior against actual storage adapters in #19. |
| RV-SEC-003 | High | Mock idempotency is scoped to subject, operation and normalized request, but its ledger is in-memory. | Prove persistence, transactional boundaries and restart replay against production adapters in #19. |
| RV-SEC-004 | High | Mock receipts use canonical 256-bit base64url values and digest-only lookup. Production still requires keyed digests, key lifecycle, constant-time comparison, rate limits and abuse monitoring. | Define and test the production receipt profile in #20. |
| RV-SEC-005 | High | Mock cursors are subject-bound but unsigned, unencrypted and non-expiring. | Define authenticated/expiring cursors, scope binding and replay policy in #20. |
| RV-SEC-006 | High | The in-memory mock cannot prove durability, crash recovery, transactional ownership boundaries or deletion completion. | Require durable adapter, worker, backup and provider-erasure evidence; coordinate #19 and #21. |
| RV-SEC-007 | Medium | Mock errors include request IDs, but exhaustive production schema validation, rate limiting and safe operational logging are not established. | Define API abuse, request-ID, logging and operational controls in #21; retain schema validation as a CI requirement. |
| RV-SEC-008 | Medium | Threat model, rate-limit policy, abuse controls, key rotation and incident procedures need production-specific ownership and evidence. | Maintain the threat model in `docs/security/THREAT_MODEL.md`; operational controls and tested runbooks are tracked in #21. |

## Threat model boundaries

Assets: access tokens, device/session state, recording metadata, uploaded bytes, deletion receipts, deletion state and opaque resource identifiers.

Trust boundaries: client-to-API; identity provider-to-API; API-to-durable metadata store; API-to-object store; API-to-provider deletion adapters; operator/admin control plane.

Primary threats: cross-tenant IDOR, forged/expired/replayed credentials, receipt theft and brute force, idempotency-key collision/reuse, upload range/digest manipulation, oversized bodies/resource exhaustion, stale cursor replay across tenants, information leakage through errors/logs, incomplete deletion reported as complete, and backup restore resurrecting deleted data.

## Stable v1 approval checklist

- [ ] All Critical and High findings closed with code and exact-head CI evidence.
- [ ] Go, Kotlin and Swift adapters pass the same normative case IDs against the same mock behavior.
- [ ] OpenAPI request and response schemas are validated, not merely YAML-parsed.
- [ ] Fuzz/property tests cover parsers, ranges, cursors, idempotency and receipt decoding.
- [ ] Production identity validation and authorization integration profile is independently tested (#18).
- [ ] Durable upload finalization, idempotency and restart/recovery behavior are proven against supported storage adapters (#19).
- [ ] Receipt/cursor cryptography, key lifecycle and abuse controls are production-tested (#20).
- [ ] Authenticated media download authorization, range resume, redirect/origin handling, deletion races and object integrity are production-tested.
- [ ] Provider deletion, backup retention, legal-hold states, incident response and operational recovery are evidence-backed (#21).
- [ ] Compatibility and deprecation policy is approved (#15).
- [ ] A security review of the production implementation and deployment configuration is completed.
- [ ] Release owner explicitly approves the immutable stable tag.

Until every box is checked, publish only draft versions and do not advertise stable v1 conformance.

## Mitigation update — loopback and mock conformance

PR #13 hardened deterministic mock behavior for upload integrity, idempotency, receipt decoding, subject-bound cursors and request IDs. PR #16 adds and tests a loopback-only listener boundary for the forgeable mock identity scheme. PR #14 completes mock-applicable cross-language vectors; PR #17 defines COMP-001/002 compatibility semantics.

These changes close only mock/test-harness portions of the findings. They do not close production identity, durable storage, cryptographic cursor, keyed receipt digest/rate-limit, cleanup crash-recovery, backup-retention or provider-erasure requirements.

## Production implementation inventory — 2026-12-04

This repository-level review distinguishes deterministic mock coverage from production evidence. The current repository does **not** contain a deployable production Remote Vault API implementation.

| Security surface | Current repository evidence | Production disposition |
|---|---|---|
| Runtime/server | `cmd/mock-server/main.go` starts the deterministic mock only. | No production API runtime to review. |
| Identity | `internal/mockvault/server.go` accepts `Bearer mock:<subject>`; it does not verify issuer, audience, signature, expiry, revocation or scopes. | Test-only identity. Loopback binding limits exposure but does not make the credential trustworthy. |
| Metadata and idempotency | Devices, recordings, uploads, deletions and idempotency entries are held in process-local Go maps. | No durable transactions, persistence, retention or restart replay evidence. |
| Upload bytes | Parts are held in memory and assembled in process memory. | No durable object-store adapter, streaming-to-storage proof, quota accounting or crash-safe finalization. |
| Deletion | The mock creates synthetic deletion states; there is no cleanup worker or provider adapter. | No proof of local object erasure, provider erasure, backup expiry or retry after worker/process failure. |
| Deletion receipts | Mock lookup uses an unkeyed SHA-256 digest of the synthetic receipt. | No production keyed digest, key rotation, abuse/rate-limit or monitoring evidence. |
| Pagination cursors | Mock cursor is base64url-encoded subject/offset data without authentication, encryption or expiry. | Not safe as a production cursor; tampering and replay protections remain required. |
| Operations | No production deployment configuration, incident runbook, key lifecycle procedure or backup/restore evidence is included. | Operational security acceptance remains unassessed. |


## Deletion projection conformance — mock-only

The deterministic mock and Go/Kotlin/Swift adapters exercise DEL-004..DEL-009 using synthetic provider, backup and legal-hold counters. The public projection reports aggregate counters independently and uses this summary precedence: `local_cleanup_pending`, `provider_pending`, `backup_retention_pending`, `retention_exception`, then `completed`. Completion additionally requires explicit verified absence; zero counters alone are insufficient. The loopback-only test-control endpoint can inject synthetic states but is not part of the public OpenAPI surface and does not perform deletion, provider erasure, backup expiry, legal-hold enforcement or restore-time tombstone replay. Those remain production acceptance requirements under #19/#21.

## Unknown backup inventory — draft-only

`backup_retention_pending` is nullable by design. A null value means no trustworthy aggregate is available; it is not zero and must keep the account-deletion summary at `backup_retention_pending` unless local cleanup or provider erasure has higher precedence. `completed` requires all required counts to be known zero plus verified absence. A retention/legal-hold state never grants the former owner access to retained media; active account deletion revokes access before cleanup. Mock vectors exercise these semantics only; production inventory completeness, legal-hold enforcement, identity revocation propagation and deletion-race fencing remain release gates.

## Authenticated media download profile — draft-only

The draft now defines same-origin authenticated streaming at `GET /v1/recordings/{recording_id}/content`. The API must authorize the owner before object access on every full or range request, reject unavailable/deleting recordings, avoid redirects and object-store URLs, and return a strong SHA-256 ETag plus RFC 9530 Content-Digest. Range responses are limited to 8 MiB. Clients must disable redirects, bind resume requests to the strong ETag, verify each response, and verify the assembled full size and SHA-256 before atomically promoting a temporary local file.

This adds no download capability token and no public object URL. The deterministic mock and client adapters exercise synthetic bytes only. Production authorization, revocation during range retries, origin enforcement, streaming limits, deletion races, rate/quota controls and real object integrity still require evidence from a deployable implementation; they are not closed by mock conformance.

## Production workstream ownership

- #18 — verified identity, issuer/audience/signature/JWKS, revocation, scopes and tenant authorization.
- #19 — durable upload, idempotency, bounded streaming, persistence boundaries and restart/recovery.
- #20 — keyed deletion receipts, authenticated cursors, key rotation, replay and abuse controls.
- #21 — provider/backup erasure, retention/legal hold, quotas, safe logging and incident operations.

All four workstreams can progress independently. Their artifacts in this contract repository are normative profiles and conformance requirements only. Acceptance requires evidence from a deployable implementation and identified storage/provider adapters. Mock-only CI cannot satisfy production acceptance. Umbrella #12 and conformance umbrella #2 remain open until their full acceptance criteria are met.
