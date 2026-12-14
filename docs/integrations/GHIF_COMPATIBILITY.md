# Ghif reference implementation compatibility map

**Audit date:** 2026-12-14 (current-main source re-audit)  
**Ghif current main (2026-12-14):** `2503b616aaa5a062bfcc25de890139168d469297`  
**Normative contract profile:** `f5b780e1542ae781812fc6e2b9c456aecd7fc825` (`1.0.0-draft.7`); current contract repository main at this audit: `d72705d2f46eab582b79d17df15b7e9acda5bc8e`  
**Current Ghif workflow contract pin:** `f5b780e1542ae781812fc6e2b9c456aecd7fc825` (`1.0.0-draft.7`); this is the immutable normative profile used by current live and receipt/cursor workflows.  
**Latest relevant security implementation:** Ghif PRs [#252](https://github.com/mojtaba-arvin/ghif/pull/252) (distributed receipt-abuse controls), [#301](https://github.com/mojtaba-arvin/ghif/pull/301) (receipt/cursor vector coverage), and [#305](https://github.com/mojtaba-arvin/ghif/pull/305) (IDN-001..014 implementation matrix and dedicated PostgreSQL Go/race workflow) are merged. Exact current-main identity and adapter evidence is recorded below.  
**Ghif main revision audited:** `2503b616aaa5a062bfcc25de890139168d469297` (tree `4932a60c5d563b825a31bb069f1f759559acfbc5`)  
**Assessment:** source-level route and behavior audit. This is not a production-conformance or stable-v1 approval.

**Audit provenance boundary:** the 18-operation route/handler map below has now been re-reviewed against Ghif protected `main` at exact SHA `2503b616aaa5a062bfcc25de890139168d469297`. Source links in sections 1–3 point to that immutable revision. The audit covers registration/mounting, bearer and operation-scope enforcement, idempotency, cursor and receipt protection, upload/finalization, deletion projection, and authenticated media delivery. It is still a source-level assessment: disposable adapter and vector runs are separate evidence, and no production acceptance or stable-v1 approval is inferred.

## 1. Ownership and deployment boundary

The Remote Vault repository owns the provider-neutral HTTP contract, OpenAPI description, fixtures and Go/Kotlin/Swift conformance clients. Ghif owns the consuming Go service, authentication, PostgreSQL persistence, object storage, cleanup and provider integration. This repository must not duplicate Ghif runtime code or its database model.

Ghif exposes the public projection only when both `GHIF_REMOTE_VAULT_API_ENABLED=true` and `GHIF_AUTH_ENABLED=true`. Its public adapter base path is `/remote-vault`; the contract's `/v1` routes are mounted below that prefix. The default remains disabled. The implementation delegates to existing identity, recording, PostgreSQL and object-store services; it does not expose storage keys or provider URLs as contract resources.

Relevant source at the audited Ghif SHA:
- [route composition and feature gate](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/cmd/ghif/main.go)
- [Remote Vault route handlers](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/remote_vault_http.go)
- [identity projection](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/http.go)
- [metadata persistence and authenticated cursor implementation](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/metadata.go)
- [upload lifecycle](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/remote_vault_upload.go)
- [completion persistence](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/remote_vault_completion.go)
- [recording deletion](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/remote_vault_deletion.go)
- [account deletion projection](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/deletion_http.go)
- [keyed receipt digest and legacy compatibility implementation](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/deletion.go)
- [receipt key configuration](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/config/config.go)
- [receipt digest migration](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/database/migrations/000036_remote_vault_receipt_hmac.up.sql)
- [receipt abuse-limit repository operations](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/repository.go)
- [receipt rate-limit migration](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/database/migrations/000037_remote_vault_receipt_rate_limits.up.sql)
- [media delivery](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/mediadelivery/http.go)
- [restore replay CLI](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/cmd/ghif-tombstones/restore.go)
- [PostgreSQL/MinIO restore target](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/restoretarget/target.go)
- [signed tombstone replay coordinator](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/tombstones/apply.go)
- [version-aware MinIO operations](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/objectstore/minio.go)

## 2. Operation-by-operation route matrix

The table covers all 18 operations in the audited OpenAPI document. “Implemented” means the corresponding opt-in HTTP route and handler exist in the audited Ghif source; it does not mean every production security or operational acceptance gate is closed.

| Contract operation | Public contract route | Ghif route after `/remote-vault` mount | Route status | Contract HTTP success / key failure statuses | Remaining semantic / evidence boundary |
|---|---|---|---|---|
| `getCurrentSession` | `GET /v1/session` | Same | Implemented | 200; 401 | Uses the verified bearer principal and returns the Remote Vault session projection. Identity key trust, revocation freshness and production scope acceptance remain #18. |
| `revokeCurrentSession` | `DELETE /v1/session` | Same | Implemented | 204; 401 | Revokes the current session through Ghif's identity service. |
| `requestAccountDeletion` | `POST /v1/account/deletions` | Same | Implemented | 202; 409 | Authenticated initial request; receipt + idempotency key. New receipts persist only a dedicated-key HMAC-SHA-256 digest with digest version and key ID; legacy SHA-256 rows remain readable through an explicit compatibility path. A receipt-bound retry may be replayed after session revocation. Receipt-key operational custody/retirement, external alert delivery and full CRY-001..016 remain open under #20; provider/backup evidence remains #21. |
| `getAccountDeletionStatus` | `GET /v1/account/deletions/status` | Same | Implemented | 200; 401 | Receipt-authenticated polling (`X-Deletion-Receipt`); no bearer session is required. Dedicated-key HMAC verification is implemented. PR #198 adds 60 polls/IP/minute, 30 polls/canonical receipt/minute, 10 invalid attempts/IP/minute, uniform invalid-receipt errors and `429 Retry-After: 60`. PR #252 now implements per-network/global limits, adaptive throttling, distributed-guessing detection, pseudonymous security events and bounded event/counter retention. External alert delivery/runbooks, redaction review and full CRY-001..016 remain open under #20. A local projection is not proof of provider erasure or off-host backup expiry. |
| `listDevices` | `GET /v1/devices` | Same | Implemented | 200 | Lists only active devices belonging to the authenticated subject. |
| `registerDevice` | `POST /v1/devices` | Same | Implemented | 201; 200 replay; 409 | Subject-scoped idempotency and conflicting-key rejection are implemented; live conformance is covered by the disposable adapter suite. |
| `revokeDevice` | `DELETE /v1/devices/{device_id}` | Same | Implemented | 204; 404 | Owner-scoped, repeatable revocation; bound sessions are invalidated. |
| `createRecording` | `POST /v1/recordings` | Same | Implemented | 201; 200 replay; 409 | Metadata-only creation is PostgreSQL-backed and idempotent. Declared metadata is not treated as verified media facts. |
| `listRecordings` | `GET /v1/recordings` | Same | Implemented | 200 | Stable subject-scoped ordering and authenticated, expiring cursors are implemented. |
| `getRecording` | `GET /v1/recordings/{recording_id}` | Same | Implemented | 200; 404 | Subject-scoped lookup; unknown and cross-subject IDs are non-enumerating. |
| `deleteRecording` | `DELETE /v1/recordings/{recording_id}` | Same | Implemented | 202; 404 | Returns an asynchronous deletion projection. Finalization without an object is allowed only after cleanup jobs/parts and active holds are absent and object/version checks succeed; provider references keep individual deletion pending. Provider and backup completion remain external evidence. |
| `downloadRecordingContent` | `GET /v1/recordings/{recording_id}/content` | Same | Implemented | 200; 206; 401/404/409/413/416 | Authenticated same-origin media path, range and digest behavior are present. Real-provider, origin, quota and deletion-race acceptance remain deployment concerns. |
| `createUpload` | `POST /v1/recordings/{recording_id}/uploads` | Same | Implemented | 201; 200 replay; 409; 413 | Attaches a resumable upload to an existing metadata recording. |
| `getUpload` | `GET /v1/uploads/{upload_id}` | Same | Implemented | 200; 404 | Returns upload state and received-part receipts. |
| `cancelUpload` | `DELETE /v1/uploads/{upload_id}` | Same | Implemented | 202; 404 | Prevents further upload work and schedules cleanup. Cleanup can be drained per recording and refuses success while jobs remain; versioned object deletion removes all versions. Durable cleanup/restart acceptance remains #19. |
| `putUploadPart` | `PUT /v1/uploads/{upload_id}/parts/{part_number}` | Same | Implemented | 200; 409; 413; 422 | Enforces byte-range, content-length and RFC 9530 `Content-Digest` semantics; durable acknowledgement and crash recovery remain #19. |
| `completeUpload` | `POST /v1/uploads/{upload_id}/complete` | Same | Implemented | 200; 202; 409; 422 | Verifies the complete object and integrity before publication. Retry/recovery and production durability remain #19. |
| `getDeletionStatus` | `GET /v1/recording-deletions/{deletion_id}` | Same | Implemented | 200; 404 | Exposes the recording-deletion projection; provider erasure and backup expiry are not inferred from local completion. |

The route registration is explicit in [`NewRemoteVaultRecordingHandlerWithUploads`](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/remote_vault_http.go) and [`NewRemoteVaultProjectionHandler`](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/http.go). The main router mounts these handlers under `/remote-vault` only when the opt-in flag and authentication are enabled.

### Request/response headers and authorization crosswalk

The OpenAPI security default is bearer authentication. Ghif validates the signed identity and derives the subject from the token; client-supplied user IDs do not authorize resource access. `GET /v1/account/deletions/status` is the deliberate exception: it has `security: []` and uses the high-entropy `X-Deletion-Receipt` as its polling credential. The initial `POST /v1/account/deletions` is authenticated; a receipt/idempotency-bound retry can be replayed after the session has been revoked.

| Operation group | Contract request headers / parameters | Contract response headers / behavior |
|---|---|---|
| Session and ordinary protected reads/writes | `Authorization: Bearer`; no client-selected subject | Identity, upload and deletion responses are non-cacheable; `X-Request-Id` is returned for diagnostics. |
| Account deletion request | `Authorization: Bearer`, `Idempotency-Key`, `X-Deletion-Receipt`; JSON body requires `confirm: true` | `202` with deletion status; replay/conflict is distinguished. |
| Account deletion polling | `X-Deletion-Receipt`; no bearer token | `200` with status, `401` for an invalid receipt, or `429` with `Retry-After` when limited. Per-IP, per-receipt, per-network and global limits, adaptive throttling, distributed-guessing signals and bounded security-event retention are implemented; external alert delivery, edge-log review and operator runbooks remain #20. |
| Device registration, recording creation, upload creation and upload completion | `Idempotency-Key` on each creating POST; upload creation also carries the recording ID path parameter | First creation and exact replay are distinguished by `201` / `200`; conflicting reuse is `409`. |
| Recording list | `limit` (1–100, default 20) and opaque `cursor` query parameters | Stable page, opaque `next_cursor`, and applied `limit`. |
| Upload part transfer | Exact `Content-Length`, `Content-Range` and RFC 9530 `Content-Digest: sha-256=:...:`; legacy `Digest` is not a substitute | `200` on accepted/replayed part; conflicts, size errors and digest mismatch use `409`, `413` and `422` respectively. |
| Media download | `Authorization: Bearer`; optional single `Range` and `If-Range` | `200` or `206`, strong `ETag`, `Content-Length`, `Accept-Ranges`, `Content-Digest`, `Cache-Control: private, no-store`; a partial response includes `Content-Range`. Unsatisfiable range is `416` with `Content-Range: bytes */total`. |

The contract error object is `error.code`, `error.message`, `error.retryable` and `error.request_id`; the HTTP response also carries `X-Request-Id`. Ghif must preserve stable public codes and retryability while keeping SQL, storage and provider diagnostics private. This crosswalk records the public draft requirements; production acceptance remains gated by the issue evidence listed below.

## 3. Cross-cutting semantic assessment

### Identity and tenant isolation

Ghif's Remote Vault handlers derive the principal from verified bearer authentication; resource access is scoped to the authenticated subject, and cross-subject identifiers must not disclose resource existence. Device revocation invalidates bound sessions. The implementation has an Ed25519 JWT identity profile with configured issuer/audience and expiry checks.

This source-level alignment does not close the production identity gate. Trusted-key/JWKS lifecycle, rotation/retirement, revocation freshness, scopes and complete negative-case acceptance must be evidenced against the deployed adapter under [#18](https://github.com/mojtaba-arvin/remote-vault-contract/issues/18).

### Metadata, pagination and idempotency

Metadata creation is persisted in PostgreSQL with a subject/operation-scoped idempotency record. A replay with the same normalized request returns the existing recording; reuse with different input is rejected. A metadata-only recording keeps expected size, actual size, digest and verified media type unknown until the relevant upload/finalization boundary.

Listing is ordered by `(created_at,id)`, scoped to one subject and uses an AEAD-protected cursor. The audited implementation has a 15-minute cursor TTL, key IDs and a bounded keyring; key rotation must retain old keys for the validity window. This is stronger than the previously audited unkeyed base64 cursor, but does not by itself close the full receipt/cursor, abuse-control and operational key-lifecycle gate in [#20](https://github.com/mojtaba-arvin/remote-vault-contract/issues/20).

### Upload and integrity

Ghif's upload projection implements the contract resource hierarchy:
- upload creation attaches a session to an existing metadata recording;
- part transfer validates `Content-Range`, exact `Content-Length` and RFC 9530 `Content-Digest` over the request bytes;
- upload state exposes accepted part receipts;
- finalization verifies the assembled object before making the recording available;
- cancellation prevents further writes and schedules staged-object cleanup.

The adapter must not substitute the legacy `Digest` header for `Content-Digest`. A successful part response is a durability promise, so PostgreSQL/MinIO persistence, duplicate/concurrent writes, finalize retries, crash windows and restart reconciliation remain required evidence under [#19](https://github.com/mojtaba-arvin/remote-vault-contract/issues/19). Mock-only tests are not a substitute.

### Download and restore

The public media route is authenticated and same-origin; it must not redirect clients to an object-store URL. The projection supports full and ranged responses with strong validators and digest metadata. A recording that is not available must not be streamed. The disposable live suite exercises HTTP media behavior against MinIO; it does not prove production object-store authorization, provider origin controls, quotas, deletion-race fencing or recovery of off-host backups.

### Errors and request IDs

The Remote Vault handlers emit the contract error envelope and request identifier rather than exposing internal SQL, object-store or provider errors. The exact status/code/retryability mapping must continue to be tested at the HTTP boundary; Ghif's unrelated legacy `/v1` endpoints are not evidence of Remote Vault compatibility. Oversized JSON is rejected before unbounded decoding and maps to HTTP 413 / `SIZE_LIMIT`.

### Recording/account deletion and retention

Recording deletion and account deletion have public status projections. Ghif #184 adds a no-object finalization path that refuses to mark a recording deleted while cleanup jobs/parts, active holds, or object versions remain; it scopes cleanup draining to one recording and refreshes the account-deletion projection after restore replay. Provider references keep an individual recording pending; account deletion can accurately expose local completion while provider work remains pending. Unknown backup inventory must remain unknown (`null`), not be represented as zero; provider or backup copies prevent a truthful overall `completed` claim until authoritative evidence exists. Local deletion, a provider opt-out request, a MinIO test, or a successful restore drill is not a provider-erasure receipt or proof of off-host backup expiry.

New account-deletion receipts now use dedicated-key HMAC-SHA-256 digests, with versioned metadata and legacy SHA-256 lookup compatibility (Ghif PR #196). PR #198 adds per-IP/per-canonical-receipt polling limits, invalid-attempt limits, uniform invalid-receipt responses, domain-separated HMAC counter identifiers, 24-hour pruning, saturating counters and Retry-After. Per-network/global limits, adaptive throttling, security telemetry/alerting, full CRY-001..016 and operational receipt-key rotation remain open under [#20](https://github.com/mojtaba-arvin/remote-vault-contract/issues/20). The configured receipt key is currently single-key with no rotation; do not rotate it while HMAC-backed rows remain. Provider deletion, retention, legal-hold, restore/tombstone replay and incident evidence remain open under [#21](https://github.com/mojtaba-arvin/remote-vault-contract/issues/21). The umbrella stable-v1 gate remains [#12](https://github.com/mojtaba-arvin/remote-vault-contract/issues/12).


### Restore replay and versioned object storage

Ghif main `f73f8688706656ede5a94e6789f84f18698b9208` adds an operator CLI with `snapshot`, `apply` and `verify-restore` commands backed by a PostgreSQL/MinIO restore target. Apply is fail-closed: it requires the exact configured backup ID, a verified independent absolute tombstone-register path, an exact read-only plan hash confirmation, `GHIF_RESTORE_RECONCILIATION_REQUIRED=true`, and a separate absolute receipt path. The coordinator revalidates the signed register and checkpoint, applies tenant-scoped actions, writes a signed receipt and verifies receipt coverage against the current register head.

The MinIO restore target refuses to create a missing backup bucket, checks all object versions (including non-current versions and delete markers), and deletes all versions when cleanup is authorized. The source also refuses unreconstructable legacy hold releases. These are meaningful implementation and test improvements, not proof of an operator-run disaster-recovery drill. The Ghif runbook still leaves the disposable restore-from-before-deletion drill (#117) and final operator acceptance outstanding. This contract repository must not claim backup restore or provider erasure as accepted solely from the merged source and CI.

## 4. Executable evidence and exact revision boundaries

- Contract CI passed on pinned contract revision `5c4fb2ebce3857a9ade68f55ddb7852c0ed7d44d` (`1.0.0-draft.7`): [run #48758185520](https://github.com/mojtaba-arvin/remote-vault-contract/actions/runs/48758185520). Subsequent contract-repository changes in this audit stream are documentation-only; the pinned OpenAPI/client contract content remains unchanged.
- Ghif PR #179 merged as `2761e713ca2e66efc03294603b9b38084af21c62`. Its exact final PR head was `f497124684fc7a1e856fb666af0b14ebf8d2ec22`; the successful live-conformance run on that exact head is [#48775979915](https://github.com/mojtaba-arvin/ghif/actions/runs/48775979915). The run executes Kotlin and Swift against a disposable Ghif API, PostgreSQL and MinIO with four isolated synthetic identities.
- Ghif PR #184 merged as `f73f8688706656ede5a94e6789f84f18698b9208`; its exact final PR head was `e12cec0e5800f550d97cbd1c9f2ae7e718051a73`. The successful live-conformance run on that exact head is [#48810426965](https://github.com/mojtaba-arvin/ghif/actions/runs/48810426965). The PR head and current main have identical tree `fb3fb6c4beb753b9eb0ce9b39b9695eefe6d38c6`, so the tested source tree matches main even though the run's head SHA is the PR SHA.
- Audited Ghif `main` is `f73f8688706656ede5a94e6789f84f18698b9208`. Since PR #179, main includes the separate mobile session-inspection change and commit #184 (`feat(restore): add postgresql and minio replay target`). The #184 diff changes account-deletion state refresh, no-object recording-deletion finalization, per-recording cleanup draining, version-aware object-presence checks and restore replay. The public Remote Vault route paths remain unchanged, but deletion and cleanup semantics have materially advanced. The cited live run is still a PR-head run before #184, not a workflow run on exact current Ghif main.
- Ghif's current [live-conformance workflow](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/.github/workflows/remote-vault-live-conformance.yml) pins contract SHA `5c4fb2ebce3857a9ade68f55ddb7852c0ed7d44d`, creates disposable dependencies and identities, masks ephemeral credentials and cleans up services.
- The previous exact-current-main baseline was Ghif `main` SHA `0309999c847e97e39637b92f417db3709768066c` in [run #48822014885](https://github.com/mojtaba-arvin/ghif/actions/runs/48822014885), dispatched through Gateway request [#2835](https://github.com/mojtaba-arvin/github-agent-gateway/issues/2835). Contract tracker [#24](https://github.com/mojtaba-arvin/remote-vault-contract/issues/24) is complete and closed.
- Ghif PR #196 merged as `2f311e87781d1a49d571906313153014c986be68`. Its exact PR head `575b33f65fc24537f8ec57267e7cd14ff784d93e` has an identical Git tree to merged `main`; live Kotlin/Swift conformance passed in [run #48945889737](https://github.com/mojtaba-arvin/ghif/actions/runs/48945889737), and full Go/race, Compose, container-image and policy checks passed in [run #48945889721](https://github.com/mojtaba-arvin/ghif/actions/runs/48945889721). These are PR-head tests of the exact tree now on main, not a workflow run whose head SHA is the merge commit.

## 5. Remaining work and ownership

| Work | Owner | Current disposition |
|---|---|---|
| Exact-current-main disposable Go/Kotlin/Swift live run, pinned SHA and pass/fail/skip evidence | Contract #24 + Ghif workflow | **Completed:** previous exact-main SHA `0309999c847e97e39637b92f417db3709768066c`, Gateway request #2835, run #48822014885; latest merged tree from PR #196 also passed exact PR-head Kotlin/Swift and full CI (#48945889737 / #48945889721). |
| Identity trust, key lifecycle, revocation freshness and tenant negative cases | Ghif + Contract #18 | Production acceptance open |
| PostgreSQL/MinIO durability, idempotency, crash/restart and cleanup recovery | Ghif + Contract #19 | Production acceptance open |
| Receipt/cursor cryptography, rotation, abuse controls and redaction | Ghif + Contract #20 | PR #196 merged dedicated-key HMAC-SHA-256 receipt digests, digest version/key ID, legacy SHA-256 lookup compatibility and constant-time verification. PR #198 merged per-IP/per-receipt polling and invalid-attempt limits, uniform errors, HMAC-pseudonymous counters, 24-hour pruning, saturation and Retry-After. Exact PR-head Kotlin/Swift and full CI passed on trees identical to merge commits. | Per-network/global limits, adaptive throttling, security telemetry/alerting; full CRY-001..016; receipt-key rotation/overlap/retirement or approved single-key operational control; canonical parsing, uniform failures and redaction review. Production acceptance remains open. |
| Provider erasure, off-host backup expiry/restore, legal hold and incident operations | Ghif/operators/providers + Contract #21 | External evidence open |
| Stable v1 security review and explicit release approval | Contract #12 | Not approved; do not create a stable tag |

## 6. Explicit non-goals

- Do not implement Ghif runtime, identity, persistence, object-store or worker code in this repository.
- Do not duplicate Ghif SQL models, internal routes, provider IDs, object keys or deployment credentials in the public contract.
- Do not claim provider-side erasure from local cleanup or cancellation.
- Do not claim off-host backup deletion from MinIO integration tests.
- Do not claim stable-v1 compatibility from route presence, source inspection, mock tests or a PR-head live run.
- Keep the opt-in adapter disabled by default until the consuming deployment owner deliberately enables it after its own acceptance.

## 7. Tracking

- [#24](https://github.com/mojtaba-arvin/remote-vault-contract/issues/24) — exact-current-main live conformance and evidence handoff (completed 2026-12-12).
- [#32](https://github.com/mojtaba-arvin/remote-vault-contract/issues/32) — this source-pinned compatibility map.
- [#18](https://github.com/mojtaba-arvin/remote-vault-contract/issues/18) — identity and tenant isolation.
- [#19](https://github.com/mojtaba-arvin/remote-vault-contract/issues/19) — durability and recovery.
- [#20](https://github.com/mojtaba-arvin/remote-vault-contract/issues/20) — receipt/cursor cryptography and abuse controls.
- [#21](https://github.com/mojtaba-arvin/remote-vault-contract/issues/21) — provider erasure, retention and incident operations.
- [#12](https://github.com/mojtaba-arvin/remote-vault-contract/issues/12) — stable-v1 security and release gate.

This document is a source-level assessment only. Re-audit against exact source SHAs before each release candidate.


## 8. Current-main delta and security gate handoff — 2026-12-12

The original audit was pinned to Ghif `f73f8688706656ede5a94e6789f84f18698b9208`; the current-source re-audit at `2503b616aaa5a062bfcc25de890139168d469297` is recorded in section 10 below. Earlier PR and run references in this section remain historical provenance, not current-main source claims. The previous exact-main baseline was `0309999c847e97e39637b92f417db3709768066c`. PR #196 merged as `2f311e87781d1a49d571906313153014c986be68`, adding dedicated receipt-HMAC storage. PR #198 merged as `b1f2e810bc4013b67fdf23952fb1bf05eea6335c`, adding per-IP/per-receipt polling limits, invalid-attempt limits, uniform errors, HMAC-pseudonymous counters, pruning, saturation and Retry-After. Current Ghif main is `3995bf37c8ac843aa0c0edb7a9d0c56cdad17927`; the only commit after PR #198 changes `docs/ROADMAP.md` and does not change runtime code.

PR #196's final head `575b33f65fc24537f8ec57267e7cd14ff784d93e` and its merge commit have identical tree `b11bf9bc87cc030e3c5b810ee68bc5b41de3a2cf`. PR #198's final head `d925f19752a686b329d757ac7529c76b1f196166` and its merge commit have identical tree `7db32bcb1f56b35727112418dfbf1cc9cf30b18d`. Current main `3995bf37c8ac843aa0c0edb7a9d0c56cdad17927` has a later docs-only `docs/ROADMAP.md` commit; [image publication run #48948254548](https://github.com/mojtaba-arvin/ghif/actions/runs/48948254548) completed successfully on that exact main SHA. Live Kotlin/Swift conformance passed for PR #196 in [#48945889737](https://github.com/mojtaba-arvin/ghif/actions/runs/48945889737) and for PR #198 in [#48947647005](https://github.com/mojtaba-arvin/ghif/actions/runs/48947647005). Full Go/race/integration, Compose, documentation, multi-architecture images and policy checks passed in [#48945889721](https://github.com/mojtaba-arvin/ghif/actions/runs/48945889721) and [#48947647002](https://github.com/mojtaba-arvin/ghif/actions/runs/48947647002). These are disposable CI results against exact merged trees, not production security certification or full CRY-001..016 acceptance.

Exact-current-main live adapter run [#48822014885](https://github.com/mojtaba-arvin/ghif/actions/runs/48822014885), dispatched through Gateway request [#2835](https://github.com/mojtaba-arvin/github-agent-gateway/issues/2835), passed 49/49 applicable Kotlin and 49/49 applicable Swift cases against disposable PostgreSQL/MinIO using four synthetic identities and immutable toolchain/service inputs. Separate restore drill [#48817501877](https://github.com/mojtaba-arvin/ghif/actions/runs/48817501877) passed replay, partial-failure retry, idempotency, tenant isolation, hold lifecycle and signed receipt. These results remain disposable integration evidence, not production certification.

Security follow-up ownership is now explicit:
- Contract #18 ↔ [Ghif #192](https://github.com/mojtaba-arvin/ghif/issues/192) (identity trust, scope and key lifecycle).
- Contract #19 ↔ [Ghif #194](https://github.com/mojtaba-arvin/ghif/issues/194) (crash/restart durability).
- Contract #20 ↔ [Ghif #193](https://github.com/mojtaba-arvin/ghif/issues/193) (keyed receipt digest and CRY vectors).
- Contract #21 ↔ [Ghif #68](https://github.com/mojtaba-arvin/ghif/issues/68), [VoxPipe #312](https://github.com/mojtaba-arvin/voxpipe/issues/312), [#327](https://github.com/mojtaba-arvin/voxpipe/issues/327), [#328](https://github.com/mojtaba-arvin/voxpipe/issues/328) (provider, backup and legal-hold operations).

See [PRODUCTION_GATE_STATUS.md](../security/PRODUCTION_GATE_STATUS.md) for the consolidated gate evidence ledger, acceptance sequence and release boundary.

## 3. Current-main evidence overlay — 2026-12-13

This section updates implementation and run provenance without changing the historical source-audit boundary above.

- Current Ghif main is `b0b4b9cdacac9fef8be837f6ed36162205f1126d`. PR #222 (identity/receipt-keyring), #228 (durability crash/restart slices) and #252 (distributed receipt-abuse controls) are in its merged history. PR #252 merged at `0b16ca9ab95cae493e644a3453fd299fccb9787b` from exact head `0c20b343e2767921fed0f4d439589f7fc5dad151`; exact-head policy run #49055387305 and disposable adapter run #49055387323 passed. PR head and merge commit have identical tree SHA `ea2350b2f8afa9aa8012553beda6437097db17ed`; current main `b0b4b9cdacac9fef8be837f6ed36162205f1126d` adds only documentation and one telemetry integration test, with no Remote Vault runtime changes. Source-tested parent `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e` differs only in documentation via PR #256; live run #49063167533 passed on that unchanged code tree.
- Source-equivalent live run [#49063167533](https://github.com/mojtaba-arvin/ghif/actions/runs/49063167533) passed 50 listed applicable cases in both Kotlin and Swift on source-tested SHA `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e`; current main `b0b4b9cdacac9fef8be837f6ed36162205f1126d` differs only by documentation in PRs #256 and #259. The exact case list and immutable test inputs are in [the adapter matrix](../../conformance/ADAPTER_MATRIX.md).
- This current-main run is not IDN-001..014, DUR-001..015 or CRY-001..016 acceptance. The historical 2026-12-13 overlay was not a line-by-line source audit; the current-source re-audit at `2503b616aaa5a062bfcc25de890139168d469297` is now recorded in section 10.
- The current Ghif workflow contract pin is `6b92b8f024851b3b2f21fc0b773b1a1f25ec6af6` at `1.0.0-draft.7`. Contract main at audit time `f85f7e4f68b06c2f7be650a2b17c3de7fcd473dc` had only documentation/matrix changes relative to that pin; no normative contract or consumer migration occurred.
- PR #252's merged code adds the PostgreSQL migration `000039_remote_vault_abuse_controls`, per-network/global receipt limits, adaptive throttling, distributed-guessing signals, pseudonymous security events and bounded retention. External alert delivery, actionable runbooks and operational key custody/compromise procedures remain open.


## 9. Current-main identity evidence refresh — 2026-12-14

This overlay records exact-current-main identity and adapter evidence. The operation-by-operation source audit has since been re-reviewed at Ghif `2503b616aaa5a062bfcc25de890139168d469297`; see section 10.

- **Current Ghif main:** `2503b616aaa5a062bfcc25de890139168d469297` (tree `4932a60c5d563b825a31bb069f1f759559acfbc5`).
- **Contract main at this source-audit start:** `d72705d2f46eab582b79d17df15b7e9acda5bc8e`; the public contract remains `1.0.0-draft.7`.
- **Identity implementation mapping:** Ghif PR [#305](https://github.com/mojtaba-arvin/ghif/pull/305) merged the explicit [IDN-001..014 matrix](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/docs/security/IDN_CONFORMANCE_MATRIX.md) and a dedicated PostgreSQL-backed Go/race workflow. The matrix records IDN-001..006, IDN-008..011 and IDN-014 as implementation/test PASS; IDN-007 and IDN-013 remain PARTIAL; IDN-012 remains N/A pending independent acceptance of the out-of-band local-key-set trust model.
- **Exact-current-main identity run:** Gateway request [#5983](https://github.com/mojtaba-arvin/github-agent-gateway/issues/5983) dispatched the dedicated workflow on the exact current main SHA. [Run #49293472741](https://github.com/mojtaba-arvin/ghif/actions/runs/49293472741) completed successfully against digest-pinned disposable PostgreSQL. This is implementation evidence, not production issuer/JWKS acceptance.
- **Live Kotlin/Swift current-main run:** Gateway request [#5999](https://github.com/mojtaba-arvin/github-agent-gateway/issues/5999) dispatched exact Ghif `main` SHA `2503b616aaa5a062bfcc25de890139168d469297`. [Run #49297313790](https://github.com/mojtaba-arvin/ghif/actions/runs/49297313790) completed successfully: Kotlin 50/50 and Swift 50/50 applicable cases, four isolated disposable identities, and successful service cleanup. The workflow checked out contract profile `f5b780e1542ae781812fc6e2b9c456aecd7fc825` (`1.0.0-draft.7`). This does not execute the full IDN/DUR/CRY profiles or establish production acceptance.
- **Remaining identity acceptance:** independent acceptance of the local-key-set trust profile or implementation of trusted JWKS discovery/refresh/outage handling; IDN-007/012 disposition; measured replica rollout, cache freshness, key retirement and emergency invalidation bounds; production issuer/key custody evidence. Contract #18 and umbrella #12 remain open.
- **Source-audit boundary:** the route-level source links and semantic statements in sections 1–3 have now been re-reviewed at exact Ghif main SHA `2503b616aaa5a062bfcc25de890139168d469297`; see section 10 for the operation-group evidence map. The IDN matrix and live adapter run remain separate implementation/test evidence and do not establish production acceptance.

No normative OpenAPI or API behavior changed in this evidence refresh; contract version remains `1.0.0-draft.7`.


## 10. Current-main operation-level source re-audit — 2026-12-14

**Reviewed revisions:** Ghif `2503b616aaa5a062bfcc25de890139168d469297`; contract repository main `d72705d2f46eab582b79d17df15b7e9acda5bc8e`; normative OpenAPI profile `f5b780e1542ae781812fc6e2b9c456aecd7fc825` (`1.0.0-draft.7`). The OpenAPI document contains exactly 18 operation IDs. The current Ghif route registrations cover all 18; no operation was found missing or mapped to an unrelated legacy endpoint.

### Current source and test crosswalk

| Contract operation group | Current Ghif source evidence | Current implementation disposition | Test/evidence reference and remaining boundary |
|---|---|---|---|
| `getCurrentSession`, `revokeCurrentSession` | [identity/http.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/http.go), [tokens.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/tokens.go), [main.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/cmd/ghif/main.go) | Implemented; verified bearer principal, Ed25519 signature, issuer/audience, expiry, `kid`, `at+jwt`, session-active check and scope enforcement. | [IDN matrix](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/docs/security/IDN_CONFORMANCE_MATRIX.md), [identity integration matrix](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/remote_vault_identity_matrix_test.go). Production issuer/JWKS trust and revocation-freshness acceptance remain #18. |
| `listDevices`, `registerDevice`, `revokeDevice` | [identity/http.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/http.go), [service.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/service.go), [repository.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/repository.go) | Implemented; subject-scoped listing/revocation, device-bound sessions and request-fingerprint idempotency are present. | IDN matrix plus device/tenant negative cases. Production tenant-source and issuer acceptance remain #18. |
| `requestAccountDeletion`, `getAccountDeletionStatus` | [deletion_http.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/deletion_http.go), [deletion.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/deletion.go), [receipt abuse controls](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/receipt_abuse_repository.go) | Implemented; canonical 32-byte base64url receipt, HMAC-SHA-256 digest keyring with version/key ID and legacy lookup, receipt-bound replay after session revocation, constant-time idempotency comparison, uniform invalid-receipt response, per-IP/receipt/network/global throttles and adaptive blocking. | [CRY matrix](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/docs/security/CRY_CONFORMANCE_MATRIX.md), [receipt abuse integration tests](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/identity/receipt_abuse_integration_test.go). CRY-008/016 remain partial; external alert delivery, edge-proxy redaction and production key custody/compromise drills remain #20. Provider erasure and backup expiry remain #21. |
| `createRecording`, `listRecordings`, `getRecording` | [remote_vault_http.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/remote_vault_http.go), [metadata.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/metadata.go) | Implemented; owner-scoped metadata, operation/subject idempotency, stable `(created_at,id)` pagination and AEAD cursor bound to subject, limit and expiry. | [metadata integration tests](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/metadata_integration_test.go), CRY-009..015 mapping. Cursor key custody/retirement remains an operational #20 gate. |
| `createUpload`, `getUpload`, `putUploadPart`, `cancelUpload`, `completeUpload` | [remote_vault_http.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/remote_vault_http.go), [remote_vault_upload.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/remote_vault_upload.go), [remote_vault_completion.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/remote_vault_completion.go), [service.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/service.go), [repository.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/repository.go) | Implemented; exact Content-Range/Length and RFC 9530 Content-Digest checks; part receipts; durable completion idempotency key reservation; finalization lease/recovery; cleanup job retries and restart reconciliation. | [DUR integration tests](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/crash_restart_integration_test.go), [finalization/cleanup crash tests](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/finalization_cleanup_crash_integration_test.go). Disposable PostgreSQL/MinIO tests do not establish production storage guarantees, backup expiry or measured RPO/RTO; #19 remains open. |
| `downloadRecordingContent` | [remote_vault_http.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/remote_vault_http.go), [recordings service](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/service.go) | Implemented; authenticated same-origin path, owner/device checks, verified local media materialization, strong SHA-256 ETag, Content-Digest, no-store, bounded single byte ranges and no object-store redirect. | Live adapter run [#49297313790](https://github.com/mojtaba-arvin/ghif/actions/runs/49297313790) passed the applicable download cases against disposable services. Production provider/origin, quota and deletion-race acceptance remain #19/#21. |
| `deleteRecording`, `getDeletionStatus` | [remote_vault_deletion.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/remote_vault_deletion.go), [repository.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/repository.go), [service.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/service.go) | Implemented as a truthful projection; local cleanup jobs and provider work are separate, retention exceptions are represented, and completion requires zero remaining local/provider obligations. | [DUR crash/restart tests](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/recordings/crash_restart_integration_test.go). Provider deletion receipts and off-host backup expiry remain unknown until external evidence is supplied; #21 remains open. |

### Deployment and compatibility checks

- [main.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/cmd/ghif/main.go) mounts the Remote Vault projections below `/remote-vault` only when `GHIF_REMOTE_VAULT_API_ENABLED=true`; [config.go](https://github.com/mojtaba-arvin/ghif/blob/2503b616aaa5a062bfcc25de890139168d469297/internal/config/config.go) defaults the flag to false and rejects enabling it without `GHIF_AUTH_ENABLED=true`. No provider URL, object key or credential is exposed by the contract projection.
- The current workflow checks out immutable contract profile `f5b780e1542ae781812fc6e2b9c456aecd7fc825` (`1.0.0-draft.7`). The current OpenAPI contains 18 operation IDs; its blob SHA `7277d0ec6a1c6e2319de3545765186a719573bc0` exactly matches the pinned normative profile. Contract main's later commits are evidence/documentation-only.
- Exact-current-main disposable evidence: IDN Go/race [#49293472741](https://github.com/mojtaba-arvin/ghif/actions/runs/49293472741); Kotlin/Swift live adapters [#49297313790](https://github.com/mojtaba-arvin/ghif/actions/runs/49297313790) passed 50/50 applicable cases in each language on Ghif SHA `2503b616aaa5a062bfcc25de890139168d469297`, using four disposable identities and cleanup. This does not execute full IDN/DUR/CRY profiles or close production gates.
- Contract compatibility remains `1.0.0-draft.7`; no normative OpenAPI, schema, route, error or fixture change was made. Do not publish or tag stable v1 until #18–#21 and umbrella #12 meet independent production acceptance.

The 18 operation IDs were extracted from the pinned OpenAPI file and reconciled with the current Ghif route registrations in `identity/http.go` and `remote_vault_http.go`. No missing route was found. This is a current-source mapping, not a declaration of live full-profile or production conformance.
