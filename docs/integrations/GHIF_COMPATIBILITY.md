# Ghif reference implementation compatibility map

**Audit date:** 2026-12-06  
**Ghif source revision audited:** `e2af98262b42711562a05f1f9b876b6eed6413ae`  
**Remote Vault contract revision:** `f6a3d6b7baa9029b90fb3ce4381f37d66d346728` (`1.0.0-draft.4`)  
**Status:** source-level assessment only. Ghif does not currently claim full conformance to this public draft.

## 1. Product boundary

The Remote Vault repository owns the public, provider-neutral protocol, OpenAPI description and conformance suite. Ghif owns its self-hosted Go implementation, identity service, recording storage and local operations. The Ghif document `docs/contracts/REMOTE_VAULT_V1_DRAFT.md` explicitly marks its internal draft as not stable/not implemented and says exact paths/schemas are provisional. Do not treat that internal note or route-name similarity as public v1 compatibility.

**Recommended direction:** continue implementing the contract's v1 routes additively behind the existing explicit feature/configuration boundary, preserving Ghif's core routes for current clients. Session and device projections are now implemented source-level slices; recording metadata and upload resources remain gaps. Do not make the self-hosted core depend on an unstable contract. A translation adapter is a fallback only if a documented architecture review rejects native routes; it must be versioned and deployable independently.

## 2. Route and behavior mapping

Public routes below are taken from this repository's `openapi/v1.yaml`. Ghif routes are taken from `internal/recordings/http.go`, `internal/identity/http.go`, `internal/identity/deletion_http.go`, `internal/config/config.go` and `cmd/ghif/main.go` at the audited revision.

| Capability | Public contract v1 draft | Ghif current routes | Assessment |
|---|---|---|---|
| Session projection | GET `/v1/session`, DELETE `/v1/session` | GET/DELETE `/remote-vault/v1/session` when `GHIF_REMOTE_VAULT_API_ENABLED=true` | Implemented behind opt-in; clients use `/remote-vault` as base URL; live conformance pending |
| OTP/auth issuance | Outside the public storage contract | POST `/v1/auth/otp/challenges`, POST `/v1/auth/otp/verify`, POST `/v1/auth/refresh`, POST `/v1/auth/logout` | Ghif-specific identity surface; may remain additive |
| Devices | GET/POST `/v1/devices`; DELETE `/v1/devices/{device_id}` | GET/POST `/remote-vault/v1/devices`; DELETE `/remote-vault/v1/devices/{deviceID}` when the opt-in projection is enabled | GET/POST/DELETE handlers are present on audited main. POST requires `Idempotency-Key`, replays same-key/same-request, rejects conflicting reuse and scopes the outcome to the authenticated subject. Source-level and PostgreSQL integration tests exist; live Ghif conformance remains pending |
| Recording metadata | GET/POST `/v1/recordings`; GET/DELETE `/v1/recordings/{recording_id}` | No Remote Vault recording projection is mounted. Ghif core upload creation remains `POST /v1/recordings/uploads`; it creates the recording together with an upload session | Gap. Metadata-only `POST /v1/recordings` is tracked by Ghif #112; it must not be simulated by creating a placeholder upload |

For the public `created` state, `expected_size_bytes` is `null` until upload creation; implementations MUST NOT synthesize zero. Ghif's current create lifecycle remains tied to upload finalization, so this remains a compatibility gap, not an implemented Ghif behavior.
| Upload creation | POST `/v1/recordings/{recording_id}/uploads` | POST `/v1/recordings/uploads` | Resource hierarchy and request shape differ |
| Upload part | PUT `/v1/uploads/{upload_id}/parts/{part_number}` with required Content-Range and Digest headers | PUT `/v1/recordings/uploads/{sessionID}/parts/{partNumber}` with X-Part-SHA256 and exact Content-Length validation | Route, headers and range semantics differ |
| Upload state | GET `/v1/uploads/{upload_id}` | GET `/v1/recordings/uploads/{sessionID}` | Mapping required |
| Upload completion | POST `/v1/uploads/{upload_id}/complete` | POST `/v1/recordings/uploads/{sessionID}/finalize` | Route and response state mapping required |
| Upload cancellation | DELETE `/v1/uploads/{upload_id}` | DELETE `/v1/recordings/uploads/{sessionID}` | Route and cleanup acknowledgement mapping required |
| Account deletion | POST `/v1/account/deletions`; GET `/v1/account/deletions/status` | DELETE `/v1/account`; GET `/v1/account/deletion` | Method and route differ; both use X-Deletion-Receipt |
| Recording deletion status | GET `/v1/recording-deletions/{deletion_id}` | DELETE recording returns 202; cleanup ledger is internal | Public status projection needs a route/mapping |
| Media delivery | No matching route in current public draft | GET `/v1/recording-media/{recordingID}`, GET `/v1/recording-downloads/{recordingID}` | Ghif-specific extension; do not silently add to v1 without contract review |
| Validation/events/processing | Not part of current public storage surface | `/v1/recording-validations/*`, `/v1/recording-events/*`, `/v1/recordings/{id}/processing*` | Separate product/VoxPipe integration; keep outside core storage contract |

## 2.1 Implemented session and device slices — not full conformance

At audited Ghif revision `e2af98262b42711562a05f1f9b876b6eed6413ae`, the optional projection exposes GET/DELETE `/remote-vault/v1/session` and GET/POST/DELETE `/remote-vault/v1/devices`. The mount is disabled by default; enabling it requires `GHIF_REMOTE_VAULT_API_ENABLED=true` and `GHIF_AUTH_ENABLED=true`. The existing core `/v1` routes remain separate. Session projection returns `session_id`, `device_id`, `expires_at` and `active`; DELETE reuses Ghif's existing logout/revocation service. Device registration requires a subject-scoped idempotency key and rejects conflicting key reuse; device revocation is subject-scoped.

The device write integration test exercises create, same-key replay, conflicting reuse, same-client-device replay under a different key, cross-subject isolation and session invalidation after revocation. These are repository test/source evidence, not live deployment acceptance. The session-only Kotlin/Swift vectors run against the deterministic mock; no live run against a Ghif integration deployment has been recorded. Recording metadata, upload hierarchy, deletion status, pagination and full error projection remain gaps. No full-contract or stable-v1 compatibility claim is made.

## 3. Cross-cutting semantic gaps

### Identity

Ghif issues Ed25519 JWT access tokens with configured issuer/audience, subject, session ID, JTI, issued-at, expiry, not-before and a configured key ID. The current TokenManager validates the configured local public key, EdDSA algorithm, issuer, audience, expiry and a 30-second leeway; access-token TTL is 15 minutes.

The public production profile in #18 additionally requires an explicit trusted-key/JWKS lifecycle, rotation/retirement behavior, revocation freshness and a deployment-specific operation-scope/tenant-membership authorization profile. Ghif must be evaluated against those requirements; matching issuer/audience claims alone is insufficient.

### Upload and durability

Ghif validates expected part size, exact Content-Length and X-Part-SHA256, then stores part receipts and object references through its PostgreSQL/object-store services. The public contract requires Content-Range and Digest and defines a separate upload resource lifecycle. The #19 DUR vectors must prove cross-store recovery, idempotency, finalization and cleanup against Ghif's actual PostgreSQL/MinIO deployment; existing mock vectors and a successful paired backup fixture do not prove all these guarantees.

### Errors

The public OpenAPI error envelope requires `error.code`, `error.message`, `error.retryable` and `error.request_id`. The implemented Remote Vault session/device projection uses this envelope with an `X-Request-Id` header for its mapped errors. Ghif core recording/identity routes retain their own error shape and are not evidence of Remote Vault compatibility. A native implementation must map all remaining status codes, stable error codes, retryability and request IDs consistently. Do not claim compatibility while clients need undocumented error parsing.

### Deletion, receipts and retention

Both systems use a client-generated 32-byte receipt encoded as unpadded base64url and the `X-Deletion-Receipt` header for status polling. Ghif currently uses `DELETE /v1/account` and `GET /v1/account/deletion`; the public draft uses different routes and a POST request. Ghif tracks local cleanup, provider references and operator-managed retention exceptions, but its runbook explicitly says backup restore does not yet replay an independent external deletion-tombstone register. The contract's #20 keyed receipt/cursor profile and #21 backup-retention/restore states still require exact implementation evidence.

### Pagination

Ghif's current recordings list handler returns a collection directly and does not expose the public contract's opaque cursor/query binding semantics. Treat pagination as a gap until the public page size, stable ordering, cursor integrity/expiry and cross-subject binding are implemented and tested.

## 4. Integration sequence

1. Freeze the public draft version and produce a field-by-field request/response/error mapping; do not infer compatibility from route similarity.
2. Implement the native v1 route module in Ghif behind a feature/configuration flag, leaving existing Ghif routes stable.
3. Reuse Ghif's existing identity, recording and storage services behind adapters; do not duplicate database models or create a second source of truth.
4. Implement contract-specific request validation, Content-Range/Digest handling, pagination cursor, deletion status projection and standard error envelope at the HTTP boundary.
5. Add an integration environment with disposable PostgreSQL and MinIO, synthetic users/media and no real OTP/provider credentials.
6. Run Go/Kotlin/Swift-compatible public vectors against the Ghif v1 routes. Capture exact Ghif commit, contract version, migration set, object-store profile and workflow run IDs.
7. Close #18–#21 only when their production-specific identity, durability, cryptography and provider/backup operations evidence is attached.
8. Keep Ghif self-hosting functional with the public v1 route module disabled; no public compatibility claim until the feature is explicitly enabled and verified.

## 5. Explicit non-goals

- Do not move Ghif OTP/account/subscription logic into this contract repository.
- Do not make VoxPipe the Remote Vault identity or storage owner.
- Do not claim provider-side erasure from a local cleanup receipt or cancellation.
- Do not claim backup deletion from live object deletion.
- Do not couple the standalone contract package to Ghif's SQL schema, Go packages or deployment URLs.
- Do not mark the in-memory mock as a reference production implementation.

## 6. Tracking

- #24 — identify the consuming implementation and evidence handoff.
- #32 — Ghif route/semantic compatibility strategy and mapping.
- #18 — verified identity and tenant authorization.
- #19 — durable upload, idempotency and recovery.
- #20 — receipt/cursor cryptography and abuse controls.
- #21 — provider erasure, backup retention and incident operations.
- #12 — stable-v1 security/release gate.

This map is an assessment, not an implementation acceptance. Re-audit against the exact Ghif commit before each release candidate.
