# Remote Vault production threat model

**Status:** draft; design input for production implementation and security review. This document does not certify the mock or any deployment.

## 1. System boundary and assets

The contract describes a provider-neutral API. A production deployment is expected to include an API service, verified identity integration, durable metadata store, object storage, asynchronous cleanup/provider adapters, backup systems and an operator control plane.

Assets requiring protection:

- Bearer credentials, signing/JWKS material and identity-to-subject mappings.
- Tenant-owned device, session, recording and upload metadata.
- Recording bytes, multipart state, integrity digests and idempotency records.
- Deletion receipts, deletion status, provider-retention state and backup copies.
- Cursor state, API quotas, audit/security events and operational credentials.

## 2. Trust boundaries

1. **Client → API:** untrusted input, bearer token, upload body, ranges, digests, cursors and idempotency keys.
2. **Identity provider → API:** issuer metadata, JWKS and token claims; key rotation and provider compromise must be considered.
3. **API → metadata store:** tenant-scoped reads/writes, transactions and durable idempotency.
4. **API → object store:** bounded streaming, multipart writes, finalization and object deletion.
5. **API/worker → external provider:** asynchronous deletion, retry, retention exceptions and provider credentials.
6. **Backup/restore → live system:** deleted data must not silently reappear after restore.
7. **Operator/control plane → all services:** privileged access, key rotation, incident response and auditability.

## 3. Threats and required controls

| Threat | Required control / evidence | Owner |
|---|---|---|
| Forged, expired, wrong-issuer or wrong-audience token | Signature and claim validation, bounded JWKS cache, rotation/revocation tests; never accept mock credentials | #18 |
| Cross-tenant IDOR or subject spoofing | Derive subject only from verified claims; authorize every resource operation; non-enumerating failures | #18 |
| Upload resource exhaustion | Streaming byte limits, per-tenant quotas, bounded concurrency and timeouts | #19, #21 |
| Lost acknowledgements, duplicate writes or crash during finalize | Durable part receipts, transactional state transitions, idempotent recovery and restart tests | #19 |
| Receipt theft/brute force or cursor tampering/replay | High-entropy receipts, keyed digest storage, constant-time comparison, authenticated/expiring subject/filter-bound cursors, rate limits | #20 |
| Secret leakage | Redact tokens, receipts, object keys and sensitive payloads from logs/traces; test log output | #20, #21 |
| Incomplete deletion reported as complete | Explicit local/provider/backup states; retryable worker; verify absence before completion | #19, #21 |
| Backup restore resurrects deleted content | Retention/expiry policy, tombstone propagation and restore drills | #21 |
| Operator credential compromise | Least privilege, auditable access, key rotation and tested incident procedures | #21 |
| API abuse and noisy tenants | Per-tenant quotas, rate limits, anomaly detection and documented response | #20, #21 |

## 4. Security invariants

- A production API MUST NOT accept `Bearer mock:<subject>` or trust caller-supplied subject/tenant identifiers.
- Every resource access MUST be authorized against the subject derived from verified credentials.
- A success response for a durable operation MUST follow the documented durable commit boundary.
- Retried requests MUST NOT create duplicate resources or silently accept changed idempotency payloads.
- Raw deletion receipts MUST NOT be persisted or logged; production lookup uses a keyed digest with an explicit key-version/rotation policy.
- Cursors MUST be integrity-protected and bound to the relevant subject and query/filter context; expiry and replay behavior must be explicit.
- Deletion MUST remain pending while required local, provider or backup copies remain, except for an explicit, disclosed retention/legal-hold state.
- The mock server is test-only and loopback-only; mock CI is never production evidence.

## 5. Production evidence required

For each supported deployment profile, record:

- Exact API, identity, metadata, object-store and provider-adapter versions/configuration.
- Threat-model review and security ownership.
- Exact-head tests for positive and negative identity/tenant vectors.
- Upload quota/streaming, concurrent idempotency, process restart and crash-injection results.
- Receipt/cursor tamper, expiry, replay, key rotation and rate-limit results.
- Provider deletion, backup expiry/restore and legal-hold evidence.
- Redaction checks, alerting, incident runbooks and recovery-drill results.

Do not mark a control complete based only on prose, fixtures or the in-memory mock.

## 6. Out of scope

This contract repository defines protocol behavior and conformance artifacts. It does not itself implement a production identity provider, deployable API, durable database/object-store adapter, provider deletion integration, backup platform or operational control plane. Those implementations and deployment evidence must be delivered by the consuming service repositories and reviewed before stable v1 approval.

## 7. Workstream mapping

- #18: verified identity and tenant authorization.
- #19: durable upload, idempotency and restart/recovery.
- #20: receipt/cursor cryptography and abuse controls.
- #21: provider erasure, retention, backup and incident operations.
- #12: umbrella stable-v1 production security gate.

These workstreams are independently actionable. They do not authorize stable v1 until the actual production implementation and deployment are reviewed.
