# Security review — draft contract and conformance harness

**Review status:** security review started; stable v1 release is **not approved**.

This review covers the published normative draft, OpenAPI document, deterministic mock server and executable adapters. It is not a penetration test or a certification of a production deployment.

## Findings and release gates

| ID | Severity | Finding | Required disposition |
|---|---|---|---|
| RV-SEC-001 | Critical | The mock accepts intentionally forgeable `Bearer mock:<subject>` credentials. Its listener is restricted to loopback, but it has no issuer, audience, signature or expiry proof. | Keep test-only and loopback-only. Production MUST validate verified bearer credentials and MUST NOT reuse the mock parser. Track profile and integration evidence in #18. |
| RV-SEC-002 | High | The mock validates upload ranges, part digests, boundaries, duplicate conflicts and complete-object SHA-256. It is in-memory and does not prove bounded streaming, durable writes or crash recovery. | Define and verify durable upload behavior against actual storage adapters in #19. |
| RV-SEC-003 | High | Mock idempotency is scoped to subject, operation and normalized request, but its ledger is in-memory. | Prove persistence, transactional boundaries and restart replay against production adapters in #19. |
| RV-SEC-004 | High | Mock receipts use canonical 256-bit base64url values and digest-only lookup. Ghif's production adapter now stores domain-separated HMAC-SHA-256 receipt digests, compares digests in constant time, and enforces bounded per-IP/per-receipt/invalid-attempt limits. Per-network/global limits, adaptive throttling, distributed-guessing detection, pseudonymous security-event telemetry and bounded event/counter retention were implemented in Ghif PR #252 (merge `0b16ca9ab95cae493e644a3453fd299fccb9787b`; exact head `0c20b343e2767921fed0f4d439589f7fc5dad151`; policy run #49055387305 and live adapter run #49055387323 passed on that PR head). External alert delivery/runbooks, receipt-key operational ownership/retirement drills, redaction review and full CRY-001..016 acceptance remain open under #20. | Define and test the production receipt profile in #20. |
| RV-SEC-005 | High | Mock cursors are subject-bound but unsigned, unencrypted and non-expiring. | Define authenticated/expiring cursors, scope binding and replay policy in #20. |
| RV-SEC-006 | High | The in-memory mock cannot prove durability, crash recovery, transactional ownership boundaries or deletion completion. | Require durable adapter, worker, backup and provider-erasure evidence; coordinate #19 and #21. |
| RV-SEC-007 | Medium | Mock errors include request IDs. Ghif PR #252 adds per-network/global receipt polling and invalid-attempt limits, adaptive throttling, distributed-guessing signals and pseudonymous event retention. External alert delivery, broader API-wide limits, safe log-redaction review and operator runbooks remain unverified. | Define API abuse, request-ID, logging and operational controls in #21; retain schema validation as a CI requirement. |
| RV-SEC-008 | Medium | Receipt HMAC and first-slice polling/invalid-attempt controls are implemented in Ghif; external alert delivery, broader abuse monitoring, receipt-key rotation/retirement procedures and incident runbooks still need production-specific ownership and evidence. | Maintain the threat model in `docs/security/THREAT_MODEL.md`; operational controls and tested runbooks are tracked in #21. |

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

These changes close mock/test-harness portions of the findings. Separately, Ghif PR #196 added keyed HMAC-SHA-256 receipt digests and constant-time verification, and PR #198 added bounded per-IP/per-receipt/invalid-attempt limits. Those are partial production implementation advances, not full CRY-001..016 acceptance: receipt-key rotation/retirement, per-network/global limits, adaptive throttling and security telemetry/alerting remain open. Production identity, durable storage/crash recovery, provider erasure and backup-retention requirements also remain open.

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


## Historical evidence snapshot — 2026-12-11 (superseded by the 2026-12-12 execution ledger below)

The 2026-12-04 production inventory above describes this repository's deterministic mock. It is not an inventory of the separate Ghif implementation. Ghif owns the deployable opt-in adapter and its PostgreSQL, MinIO, identity and cleanup integrations.

The latest exact-current-main live adapter evidence is Ghif commit `0309999c847e97e39637b92f417db3709768066c`, workflow run [#48822014885](https://github.com/mojtaba-arvin/ghif/actions/runs/48822014885), dispatched through Gateway request [#2835](https://github.com/mojtaba-arvin/github-agent-gateway/issues/2835). Kotlin passed 49/49 applicable cases and Swift passed the same 49/49 cases using four disposable identities. The run used immutable PostgreSQL, MinIO and Swift images and a checksum-pinned Kotlin compiler; the disposable adapter job and cleanup completed. This is live integration evidence against disposable services, not production deployment certification.

| Gate | Evidence now available | Still release-blocking |
|---|---|---|
| #18 identity | Exact-main AUTH/SESS/DEV live cases pass; Ghif uses its verified bearer principal and tenant-scoped resource access. | The live adapter suite does not establish all IDN-001..014 requirements, production JWKS/trusted-key lifecycle, rotation/retirement, revocation freshness or production scope policy. |
| #19 durability | Exact-main live upload/idempotency/size cases pass against disposable PostgreSQL + MinIO. Ghif PR #188 and run [#48817501877](https://github.com/mojtaba-arvin/ghif/actions/runs/48817501877) prove a disposable pre-deletion restore/replay drill, partial-failure retry, idempotency, tenant isolation and hold lifecycle. | Acknowledged-part survival across arbitrary process/storage crashes and every upload/finalize/cleanup crash window still need explicit adapter-level restart evidence; disposable tests are not production RPO/RTO evidence. |
| #20 cryptography | Ghif PR #150 merged at `ae7dcfeb31c094931c1b97864ab33bbd711929a3` with AES-256-GCM cursor authentication, expiry, subject/page-size binding, key IDs and overlapping key rotation. | The live Kotlin/Swift suite does not execute CRY-001..016; keyed digest-only receipt storage, constant-time receipt verification, redaction, operational key-manager rotation and abuse/rate-limit behavior remain unverified. |
| #21 operations | Local deletion projections and the disposable restore/tombstone replay + legal-hold drill are evidenced. | No authoritative provider deletion receipt, off-host backup expiry, production legal-hold operation, named incident ownership or production recovery evidence has been supplied. Coordinate Ghif #68 and VoxPipe #312/#327/#328. |

The live run's 49-case count is not a count of the complete security profiles. In particular, it does not close #18–#21, and no child issue or umbrella #12 should be closed on that basis. Mock-only DEL-004..012 state projection coverage remains synthetic. Provider erasure and backup completion must remain pending/unknown without authoritative evidence.

The latest Ghif source pin recorded in the compatibility map is `f73f8688706656ede5a94e6789f84f18698b9208`; the newer exact-current-main dispatch above targets `0309999c847e97e39637b92f417db3709768066c`. Keep source-audit provenance and workflow-run provenance distinct.

## Execution ledger refresh — 2026-12-12

This section supersedes the 2026-12-11 cross-repository evidence snapshot above. The authoritative per-gate acceptance matrix, owners and next executable evidence remain in [docs/security/PRODUCTION_GATE_STATUS.md](docs/security/PRODUCTION_GATE_STATUS.md).

- Ghif PR [#196](https://github.com/mojtaba-arvin/ghif/pull/196) merged as `2f311e87781d1a49d571906313153014c986be68`; exact PR head `575b33f65fc24537f8ec57267e7cd14ff784d93e` is tree-identical to the merge. It adds dedicated-key HMAC-SHA-256 receipt digests, digest version/key ID, constant-time comparison and legacy SHA-256 lookup compatibility. Live Kotlin/Swift run [#48945889737](https://github.com/mojtaba-arvin/ghif/actions/runs/48945889737) and full Go/race/Compose/container/policy run [#48945889721](https://github.com/mojtaba-arvin/ghif/actions/runs/48945889721) passed on the exact PR head.
- Ghif PR [#198](https://github.com/mojtaba-arvin/ghif/pull/198) merged as `b1f2e810bc4013b67fdf23952fb1bf05eea6335c`; exact PR head `d925f19752a686b329d757ac7529c76b1f196166` is tree-identical to the merge. It adds 60 polls/IP/minute, 30 polls/canonical receipt/minute and 10 invalid receipt attempts/IP/minute, uniform invalid responses, `Retry-After: 60`, domain-separated HMAC counters, 24-hour pruning and saturating counters. Live Kotlin/Swift run [#48947647005](https://github.com/mojtaba-arvin/ghif/actions/runs/48947647005) and full Go/race/Compose/container/policy run [#48947647002](https://github.com/mojtaba-arvin/ghif/actions/runs/48947647002) passed on the exact PR head.
- Current Ghif main at this evidence snapshot is `3995bf37c8ac843aa0c0edb7a9d0c56cdad17927`; the subsequent delta after PR #198 is documentation-only. Image publication/attestation run [#48948254548](https://github.com/mojtaba-arvin/ghif/actions/runs/48948254548) succeeded on that main SHA. This is artifact provenance, not a fresh full CRY-vector run or production certification.
- Remaining #20 acceptance: full CRY-001..016 against the live adapter; per-network/global limits; adaptive throttling; security telemetry/alerting; receipt-key rotation/overlap/retirement with a safe migration procedure. Cursor and receipt acceptance must remain separately evidenced.
- #18, #19 and #21 remain independent open gates. Provider deletion receipts, off-host backup expiry, legal-hold/operator evidence, arbitrary crash-window recovery, production RPO/RTO and incident ownership are not established by disposable CI.

Contract version remains `1.0.0-draft.7`. Keep #18–#21 and umbrella #12 open; do not create or publish a stable-v1 tag from this evidence.


## Implementation evidence refresh — 2026-12-13

Ghif PR #252 merged distributed receipt-abuse controls at `0b16ca9ab95cae493e644a3453fd299fccb9787b` from exact PR head `0c20b343e2767921fed0f4d439589f7fc5dad151`. The PR head and merge commit share tree SHA `ea2350b2f8afa9aa8012553beda6437097db17ed`; current main `b0b4b9cdacac9fef8be837f6ed36162205f1126d` adds no Remote Vault runtime changes after that tested tree. The exact PR head passed Go/race/integration/restore/static/Compose/policy checks in [run #49055387305](https://github.com/mojtaba-arvin/ghif/actions/runs/49055387305) and disposable Kotlin/Swift live adapters in [run #49055387323](https://github.com/mojtaba-arvin/ghif/actions/runs/49055387323). The implementation includes per-network/global receipt polling and invalid-attempt limits, adaptive throttling, distributed-guessing detection, pseudonymous security events and bounded retention with a cancellable worker.

These are implementation and disposable test results, not full CRY-001..016 acceptance or production alert delivery. Receipt/cursor redaction review, operational key ownership/retirement and emergency-compromise drills, external alert routing and production operations remain open. Provider deletion and off-host backup expiry remain separate and unproven.

The latest exact-current-main disposable adapter run [#49063167533](https://github.com/mojtaba-arvin/ghif/actions/runs/49063167533) passed 50 applicable cases in each of Kotlin and Swift on source-tested Ghif SHA `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e` (current main `b0b4b9cdacac9fef8be837f6ed36162205f1126d` differs only by PRs #256 and #259 documentation), using four disposable identities and pinned PostgreSQL/MinIO/toolchain inputs. It does not execute IDN-001..014, DUR-001..015 or CRY-001..016 and is not Production Acceptance.


## Current downstream evidence reconciliation — 2026-12-16

The production security review remains open. This update refreshes source and integration provenance; it does not close any Critical/High finding or authorize stable v1.

- Current protected Ghif main is `0c0bb73a5a9c0ca115871156c7eb5b45d1d27ff4`. A 16-commit comparison against the prior audited main found no changes to Remote Vault route/handler, identity projection, receipt/cursor, recording upload/deletion, media-delivery, tombstone or restore code. The Remote Vault configuration block is byte-identical. Main image-publication and pending-index runs [#49714284768](https://github.com/mojtaba-arvin/ghif/actions/runs/49714284768) and [#49714284851](https://github.com/mojtaba-arvin/ghif/actions/runs/49714284851) succeeded; neither is a fresh live adapter run.
- Ghif [PR #359](https://github.com/mojtaba-arvin/ghif/pull/359) remains open at head `5e1bb86bc88a0a8f009b3d21924c3072ed59c05f`. Its exact-head Remote Vault adapter run [#49718962452](https://github.com/mojtaba-arvin/ghif/actions/runs/49718962452) passed, but the local GHif/VoxPipe erasure E2E [#49718962424](https://github.com/mojtaba-arvin/ghif/actions/runs/49718962424) failed with `provider_erasure_contract_error`, no erasure ID and `local_state=unknown`; the recording remained `deletion_pending`. The disposable stack was cleaned up. Existing Ghif #346 owns this local-erasure integration; PR-head conformance is not current-main or production acceptance.
- Current protected VoxPipe main is `c06995cede2fcb4074446fd1054b32315c9411b4`. The erasure request remains protected by `ingestion:erase`; the read-only erasure-status endpoint uses `ingestion:read`. VoxPipe #361 and #362 remain open for operator-approved RPO/RTO and off-host PITR/recovery-key evidence. Current-main workflow runs had not reached terminal conclusions at the audit checkpoint.
- The latest exact-current-main live adapter run recorded before this update remains [Ghif #49297313790](https://github.com/mojtaba-arvin/ghif/actions/runs/49297313790) on older SHA `2503b616aaa5a062bfcc25de890139168d469297`; do not relabel it as a run on current main. PR #359's successful adapter run is tied to its exact PR head.

RV-SEC-001 through RV-SEC-006 remain release gates until their independent implementation evidence is complete. Receipt/cursor key lifecycle, redaction, external alert delivery and incident runbooks remain open. Provider deletion receipts, off-host backup expiry, legal-hold operations and production RPO/RTO remain unproven. Keep #18–#21 and umbrella #12 open; contract remains `1.0.0-draft.7`.


## Current downstream evidence reconciliation — 2026-12-22

The source and implementation evidence has advanced, but no production security finding or stable-v1 release gate is closed by disposable CI.

- Current protected Ghif main is `9bf5912040fca6e703185f50fdf06c80d9af401f`; current VoxPipe main is `a792a570ee0a183757f57917b93c03fa7302c6d5`. Ghif PR #359 merged the durable local VoxPipe erasure path and its exact-head local product E2E passed in [run #49742516715](https://github.com/mojtaba-arvin/ghif/actions/runs/49742516715). VoxPipe PR #498 fixed RFC3339 erasure timestamp serialization. These changes establish local erasure integration only; Ghif #68 and VoxPipe #339 remain open for provider retention/deletion evidence.
- Ghif PR #424's exact-head PostgreSQL/MinIO workflow [#50472675582](https://github.com/mojtaba-arvin/ghif/actions/runs/50472675582) passed all 15 DUR-001..015 vectors. Production storage guarantees, off-host expiry and measured RPO/RTO remain unproven.
- Ghif PR #422 added the receipt-key operations runbook; exact-head receipt/cursor integration [#50468508109](https://github.com/mojtaba-arvin/ghif/actions/runs/50468508109) succeeded. The CRY matrix still marks CRY-008 and CRY-016 partial. A runbook is not proof of key custody, external alert delivery, edge redaction or a completed incident drill.
- The last exact-current-main Kotlin/Swift live adapter run remains #49297313790 on older Ghif SHA `2503b616aaa5a062bfcc25de890139168d469297`; do not relabel it as a run on current main. Current-main image/index checks are not a substitute for live conformance.

RV-SEC-001 through RV-SEC-006 remain release gates pending independent production evidence. Keep #18–#21 and umbrella #12 open; contract remains `1.0.0-draft.7`.
