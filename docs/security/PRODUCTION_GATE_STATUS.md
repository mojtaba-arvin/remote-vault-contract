# Production security gate execution status

**Status date:** 2026-12-13  
**Contract:** `1.0.0-draft.7`; contract `main` at the start of this evidence sync was `f85f7e4f68b06c2f7be650a2b17c3de7fcd473dc`; Ghif live workflow contract pin `6b92b8f024851b3b2f21fc0b773b1a1f25ec6af6` (normative OpenAPI/spec/fixtures unchanged between these commits).  
**Ghif exact current main:** `cfe532518777baba6dd9bd396d771b87ea42ca51`.  
**Latest source-equivalent live adapter verification:** [Ghif Actions #49063167533](https://github.com/mojtaba-arvin/ghif/actions/runs/49063167533) passed on parent `main` SHA `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e`: Kotlin 50/50 and Swift 50/50 applicable cases, four disposable identities, disposable PostgreSQL/MinIO, and successful cleanup. The only commit from that tested SHA to current main `cfe532518777baba6dd9bd396d771b87ea42ca51` is PR #256, which changes documentation only. The test does not execute IDN-001..014, DUR-001..015 or CRY-001..016.  
**Immutable test inputs:** PostgreSQL `postgres@sha256:3267c505060a0052e5aa6e5175a7b41ab6b04da2f8c4540fc6e98a37210aa2d3`; MinIO `ghcr.io/coollabsio/minio@sha256:69b55a1c1c5dc285ce04db96689f5b2102317fc77a50680a1874ca6efd1c87f9`; Swift `swift:6.0.3-jammy@sha256:ae8eacc602559b7060d5aabdfcdf69f79a9fcaac778162ec1be291b71c018331`; Kotlin compiler archive SHA-256 `eed3e0c994d7588d27f74e80c5623a97118006d78ed2c5bb756af97903815a27`.  
**Latest merged implementation evidence:** Ghif PR #222 (identity/receipt-keyring), #228 (durability crash/restart slices) and #252 (distributed receipt-abuse controls) are merged. PR #252 merge `0b16ca9ab95cae493e644a3453fd299fccb9787b`, exact head `0c20b343e2767921fed0f4d439589f7fc5dad151`; policy run [#49055387305](https://github.com/mojtaba-arvin/ghif/actions/runs/49055387305) and disposable live adapter run [#49055387323](https://github.com/mojtaba-arvin/ghif/actions/runs/49055387323) passed on that exact PR head.  
**Documentation synchronization:** [PR #134](https://github.com/mojtaba-arvin/remote-vault-contract/pull/134) is open with the current evidence, version policy and changelog refresh; no stable release is authorized.

This document is an evidence ledger, not a declaration of conformance. The latest exact-current-main disposable run passed 50 listed applicable cases in each of Kotlin and Swift. The shared case set includes AUTH/SESS/DEV, upload/idempotency/size, pagination, compatibility, download, deletion projection and account-deletion cases. It does not execute the complete IDN, DUR or CRY profiles, and it does not establish production deployment controls. Keep #18–#21 and umbrella #12 open until their own acceptance criteria are independently evidenced.

## Five production gate decisions

| Gate | Current disposition | Evidence that exists | Remaining release acceptance |
|---|---|---|---|
| **Security** | <strong>Open — implementation controls are partial</strong> | Test-only mock is loopback-only; Ghif has verified bearer identity, bounded keysets, HMAC receipts, abuse controls and disposable integration evidence. | Independent review of the deployable implementation and deployment configuration; close/accept every Critical/High finding; verify log/trace redaction, external alert delivery and incident/runbook ownership. |
| **Durability** | <strong>Open — crash/restart implementation advanced</strong> | Ghif PRs #204/#225/#228 implement DUR-001..015 slices with hard process-exit and Compose PostgreSQL/MinIO tests; exact-head CI passed. | Execute and record the complete shared DUR-001..015 matrix against the current exact source/contract/image provenance; measure production RPO/RTO separately. |
| **Identity** | <strong>Open — token profile implemented, full vectors outstanding</strong> | Ghif PRs #201/#222 deliver Ed25519 `at+jwt`, issuer/audience/scopes, bounded local key overlap and signed negative-claim tests; current main live adapter run passes AUTH/SESS/DEV subset. | IDN-001..014, independent acceptance of the local-key-set trust model or implementation of trusted JWKS discovery/cache/outage behavior, and measured rollout/revocation/emergency-invalidation bounds. |
| **Cryptography** | <strong>Open — receipt/cursor mechanisms advanced</strong> | AES-256-GCM cursor protection/rotation (#150), HMAC receipt digests (#196), per-IP/per-receipt limits (#198), receipt keyring (#222), distributed abuse controls (#252). | CRY-001..016; canonical/cross-context receipt verification, digest-at-rest and redaction review; external alert delivery; operational key custody, overlap/retirement and compromise drills. |
| **Operations** | <strong>Open — no authoritative provider/backup proof</strong> | Disposable restore/tombstone/legal-hold drills and local deletion projection; VoxPipe has cross-runner CI and disposable S3-compatible lifecycle coverage. | Authoritative provider deletion receipts, off-host backup inventory and elapsed expiry/restore evidence, operator-verified legal-hold lifecycle, production RPO/RTO, named incident/recovery owners and tested runbooks. |

These are five separate acceptance decisions. Passing the 50-case disposable adapter suite does not satisfy the profile-specific IDN/DUR/CRY vectors, provider erasure, backup expiry or Production Acceptance.

## Evidence provenance

- Ghif current main is `cfe532518777baba6dd9bd396d771b87ea42ca51`. PR #222, #228 and #252 are merged into its ancestry. PR #256 is a documentation-only commit after source-tested SHA `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e`; exact live adapter run #49063167533 passed on that unchanged code tree. PR #252's exact PR-head policy run remains separately recorded and is not relabeled as a current-main policy run.
- The source-level compatibility audit remains pinned to Ghif `f73f8688706656ede5a94e6789f84f18698b9208`. Comparing that audit revision to current main `cfe532518777baba6dd9bd396d771b87ea42ca51` shows material changes to identity/token handling, receipt-abuse controls, upload/finalization/recovery and media delivery. The source-tested parent `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e` differs only by documentation in PR #256. The operation-by-operation map is a historical source audit, not a fresh audit of current main.
- Latest source-equivalent live run [#49063167533](https://github.com/mojtaba-arvin/ghif/actions/runs/49063167533): Kotlin and Swift each passed the same 50 listed cases on tested source SHA `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e`; current main `cfe532518777baba6dd9bd396d771b87ea42ca51` adds only documentation via PR #256. Four disposable identities; PostgreSQL/MinIO/Swift/Kotlin inputs pinned as recorded above; cleanup completed. Cases: AUTH-001..003, SESS-001..002, DEV-001..010, IDEM-001..002, PAGE-001..002, DEL-001..002, UP-001..011, COMP-001..002, DL-001..010, SIZE-001 and ACCDEL-001..005. No IDN/DUR/CRY profile cases are implied.
- Ghif PR #196 merged as `2f311e87781d1a49d571906313153014c986be68`. Exact PR head `575b33f65fc24537f8ec57267e7cd14ff784d93e` has the same tree as its merge (`b11bf9bc87cc030e3c5b810ee68bc5b41de3a2cf`); live Kotlin/Swift run #48945889737 and full policy/Go/race/Compose/container run #48945889721 passed.
- Ghif PR #198 merged as `b1f2e810bc4013b67fdf23952fb1bf05eea6335c`. Exact PR head `d925f19752a686b329d757ac7529c76b1f196166` has the same tree as its merge (`7db32bcb1f56b35727112418dfbf1cc9cf30b18d`); live Kotlin/Swift run #48947647005 and full policy/Go/race/Compose/container run #48947647002 passed. These are disposable CI results against exact merged trees, not production certification.
- Separate restore-from-before-deletion drill [#48817501877](https://github.com/mojtaba-arvin/ghif/actions/runs/48817501877): PostgreSQL/MinIO restore, tombstone replay, partial-failure retry, repeated replay idempotency, tenant isolation, active/released/expired holds and signed receipt passed. This is disposable drill evidence, not provider erasure, off-host backup expiry or production RPO/RTO evidence.

## Gate status and executable ownership

| Contract gate | Ghif implementation owner | Evidence already verified | Remaining acceptance (must not be inferred) |
|---|---|---|---|
| [#18 Identity](https://github.com/mojtaba-arvin/remote-vault-contract/issues/18) | [Ghif #192](https://github.com/mojtaba-arvin/ghif/issues/192) under [Ghif #99](https://github.com/mojtaba-arvin/ghif/issues/99) | PR #201 implements Ed25519 `at+jwt`, issuer/audience checks, explicit scopes, public-only JWKS publication and bounded active/previous local verification keys; PR #222 adds signed negative-claim vectors. Source-equivalent run #49063167533 passes AUTH-001..003, SESS-001..002 and DEV-001..010 in both adapters. | Execute IDN-001..014; independently accept the out-of-band local-key-set trust profile or implement trusted JWKS discovery/cache/unknown-kid refresh/outage behavior; record rollout/cache freshness, revocation propagation, key retirement and emergency invalidation bounds. No production issuer/key custody is claimed. |
| [#19 Durability](https://github.com/mojtaba-arvin/remote-vault-contract/issues/19) | [Ghif #194](https://github.com/mojtaba-arvin/ghif/issues/194) under [Ghif #99](https://github.com/mojtaba-arvin/ghif/issues/99) | PRs #204/#225/#228 implement DUR-001..015 slices with hard process-exit/restart hooks and Compose PostgreSQL/MinIO integration tests; exact-head policy/Compose run #48981154550 and adapter run #48981154504 passed on PR #228 head. Source-equivalent run #49063167533 passes UP/IDEM/SIZE subsets. | Execute the complete shared DUR-001..015 live-vector matrix on current exact Ghif main with exact contract pin, service image digests and per-vector pass/fail/skipped counts; separately measure production RPO/RTO and supported storage-profile guarantees. |
| [#20 Receipt/Cursor crypto](https://github.com/mojtaba-arvin/remote-vault-contract/issues/20) | [Ghif #193](https://github.com/mojtaba-arvin/ghif/issues/193) under [Ghif #99](https://github.com/mojtaba-arvin/ghif/issues/99) | PR #150 AES-256-GCM cursor protection/rotation; #196 HMAC receipt digests; #198 per-IP/per-receipt abuse limits; #222 bounded receipt-key keyring; #252 per-network/global limits, adaptive throttling, distributed-guessing detection, pseudonymous security events and bounded retention. PR #252 exact-head runs #49055387305/#49055387323 passed. | Execute CRY-001..016; verify canonical/cross-context receipt handling, digest-at-rest and constant-time comparison, app/edge log redaction; deliver external alert routing/runbooks; prove operational key custody, overlap/retirement and emergency-compromise drills. Cursor and receipt profiles remain separately open. |
| [#21 Provider/backup/operations](https://github.com/mojtaba-arvin/remote-vault-contract/issues/21) | [Ghif #68](https://github.com/mojtaba-arvin/ghif/issues/68), with [VoxPipe #312](https://github.com/mojtaba-arvin/voxpipe/issues/312), [#327](https://github.com/mojtaba-arvin/voxpipe/issues/327), [#328](https://github.com/mojtaba-arvin/voxpipe/issues/328) | Local deletion projection and disposable restore/tombstone/legal-hold drill. | Authoritative provider deletion receipts for each supported provider/data class; off-host backup inventory and expiry/restore evidence; operator-verified legal-hold lifecycle; named incident/key-compromise/recovery owners and tested runbooks. Until then provider and backup state remain pending/unknown; MIP opt-out, local deletion and disposable S3-compatible tests are not provider deletion receipts. |

## Required execution sequence

1. **#18 Identity:** run IDN-001..014 against the identity-enabled adapter; resolve independent trust-model acceptance versus trusted JWKS discovery/cache/outage behavior; attach key rollout, revocation and emergency invalidation evidence.
2. **#19 Durability:** execute the complete shared DUR-001..015 matrix on current Ghif main using the same disposable PostgreSQL/MinIO state and record each crash boundary, exact image digests and case counts; measure production RPO/RTO separately.
3. **#20 Cryptography:** execute CRY-001..016; verify receipt/cursor parsing, tamper, expiry, replay, key overlap/retirement and redaction; add external alert routing/runbooks and operational key-compromise drills.
4. **#21 Operations:** reconcile Ghif #68 and VoxPipe #312/#327/#328; obtain authoritative provider deletion receipts, elapsed off-host backup expiry/restore evidence, legal-hold operator proof and named incident/recovery ownership. Keep unknown/retained-by-policy states until then.
5. For each gate, record exact Ghif source SHA, configuration revision, contract pin, workflow URL, image digests, case IDs and pass/fail/skipped counts. Update the corresponding contract issue only after read-back of exact-head results.
6. Close child gates only after independent review of their complete acceptance criteria. Close #12 and create an immutable stable tag only after all four gates, the production security review and explicit release-owner approval pass.

## Release and safety invariants

- Contract remains `1.0.0-draft.7`; no Stable v1 tag or release is authorized by this evidence.
- #18, #19, #20, #21 and umbrella #12 remain open for independent production acceptance.
- Cross-repository conformance tracker #24 completed and closed after exact-current-main run #48822014885; documentation synchronization #112 completed and closed after PR #113.
- Mock-only vectors and disposable integration tests are not production security certification.
- Unknown backup inventory is not zero. Provider opt-out requests, local object deletion, restore drills and local retention counters are not provider-side erasure receipts.
- No production credentials, real user identities or shared storage are to be used in CI.
- This repository owns the contract and evidence ledger; Ghif owns runtime implementation; VoxPipe/providers/operators own their respective provider and backup evidence.


## Contract evidence checkpoint — 2026-12-12 (PR #120)

Contract PR [#120](https://github.com/mojtaba-arvin/remote-vault-contract/pull/120) merged as `d63e8ecb1666432de8cc6727f304ba0547b6b23a` after contract, Kotlin, Swift and all Governance checks passed on exact head `ece31fdf36b30bb82f8aac534e5cffffc9f4d346`. The updated [adapter matrix](../../conformance/ADAPTER_MATRIX.md) pins Ghif main `3995bf37c8ac843aa0c0edb7a9d0c56cdad17927`, records exact merged-tree test evidence for Ghif PRs #196/#198, and keeps the earlier full live run on `0309999c847e97e39637b92f417db3709768066c` distinct. It explicitly preserves the remaining IDN-001..014, crash/restart durability, CRY-001..016, receipt-key lifecycle, provider erasure, off-host backup expiry and production RPO/RTO gaps.

This contract-side update is documentation and evidence provenance only. It does not change any gate disposition: #18–#21 and umbrella #12 remain open, and `1.0.0-draft.7` remains the current contract version; stable v1 is not approved.


## Cross-repository evidence refresh — 2026-12-12 (contract main `6b92b8f024851b3b2f21fc0b773b1a1f25ec6af6`)

This section supersedes earlier "current main" snapshots in this ledger where their implementation SHAs predate the merged Ghif PR #244. It does not change any production gate disposition.

### Ghif — merged implementation and exact-main verification

- Ghif PR [#244](https://github.com/mojtaba-arvin/ghif/pull/244) merged to `main` at `cdcbb72ff20131200270da848f30c91624218f33`.
- Exact-head Go/race, PostgreSQL/MinIO backup-restore drill and policy evidence passed in [run #49004251258](https://github.com/mojtaba-arvin/ghif/actions/runs/49004251258). The drill verified six tombstone events, source deletion, pre-replay resurrection detection, retry/idempotency, tenant isolation, legal-hold lifecycle, signed receipt, and restore of 2 users, 2 devices and 5 recordings.
- Post-merge Kotlin/Swift live adapter conformance passed on the exact Ghif main SHA in [run #49004940363](https://github.com/mojtaba-arvin/ghif/actions/runs/49004940363), using four disposable authenticated subjects.
- These results advance identity/tenant-isolation and disposable recovery evidence. They do not prove production issuer/JWKS trust, key rotation/revocation freshness, process-kill recovery at every upload/finalize/cleanup boundary, production RPO/RTO, or provider-side erasure.

### VoxPipe — storage and cross-runner recovery evidence

- VoxPipe main is `fe276a2460e73a013ac3ae5f54a48244300e15a9`.
- S3-compatible runtime integration passed in [run #49001608039](https://github.com/mojtaba-arvin/voxpipe/actions/runs/49001608039), covering Silo SSE, API/worker bucket interoperability, least-privilege identities, read-only retention audit, versioned hard deletion, isolated deployment, staging reconciliation and durable object retention.
- Cross-runner PostgreSQL backup/restore passed in [run #49002105221](https://github.com/mojtaba-arvin/voxpipe/actions/runs/49002105221). The GitHub Artifact expiry audit was skipped because the configured retention window had not elapsed.
- These are disposable S3-compatible and GitHub-hosted-runner results. They do not establish an operator-controlled off-host backup destination, elapsed artifact/provider retention expiry, production RPO/RTO, or authoritative provider deletion receipts.

### Gate disposition after this refresh

- **#18 Identity:** tenant-isolation and tested live adapter scenarios have current-main evidence. Production issuer/JWKS and identity-provider acceptance, key trust/rotation/retirement, scopes and revocation freshness remain open.
- **#19 Durability:** the merged Ghif restore drill and post-merge adapter run are verified. Explicit process termination/restart at each acknowledged-write, finalize, object-publication/metadata-commit and cleanup boundary, plus production RPO/RTO, remain open.
- **#20 Receipt/Cursor crypto:** PRs #196/#198 remain the verified implementation slices. Full CRY-001..016, per-network/global throttling, adaptive controls, security telemetry/alerting and receipt-key rotation/retirement remain open. The configured receipt key is single-key; do not rotate it without a reviewed migration/overlap procedure.
- **#21 Provider/backup/operations:** disposable S3 lifecycle and cross-runner restore evidence are recorded. Provider deletion receipts, elapsed off-host backup expiry, operator legal-hold evidence and tested incident/recovery ownership remain open.
- **#12 Stable-v1 release:** remains open. Contract stays `1.0.0-draft.7`; do not create or publish a stable tag.

No production credentials or real user identities were used or inferred. Unknown provider/backup state remains unknown, not zero or complete.


## Cross-repository security gate refresh — 2026-12-13

This checkpoint supersedes the 2026-12-12 current-main snapshots above. It is an evidence refresh only; it does not change any production gate disposition.

### Ghif current source and completed implementation slices

- Ghif current `main` is `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e`; PR #252 is in its merged ancestry. Exact-current-main live adapter run #49063167533 passed 50/50 Kotlin and 50/50 Swift applicable cases. PR #253 mobile-telemetry tests are outside Remote Vault gate evidence. The separate PR #252 full policy run remains exact PR-head evidence, not an exact-current-main policy run.
- Identity: PR [#201](https://github.com/mojtaba-arvin/ghif/pull/201) delivered the strict Ed25519 `at+jwt` profile, exact issuer/audience checks, `vault:read` / `vault:write` scopes, public-only JWKS publication and bounded active/previous local verification-key overlap. PR [#222](https://github.com/mojtaba-arvin/ghif/pull/222) added signed negative-claim vectors (wrong issuer, expiry, future `nbf`, invalid `exp/iat`, excessive lifetime and future issue time) and merged at `c48d210d52915ef06d1775daa6ca4a5f67a00949`. Exact-head policy run [#48971855146](https://github.com/mojtaba-arvin/ghif/actions/runs/48971855146) and Kotlin/Swift adapter run [#48971855150](https://github.com/mojtaba-arvin/ghif/actions/runs/48971855150) passed on PR head `1437c9c6e1f4dd80ccdd39bdff13ede2ad3a118f`. Remaining: full IDN-001..014 against the identity-enabled live adapter; independent acceptance of the out-of-band local-key-set trust profile (Ghif does not implement remote-JWKS discovery/cache/unknown-kid refresh/outage behavior); and measured deployment rollout, cache freshness, revocation and emergency-compromise timing.
- Durability: PR [#228](https://github.com/mojtaba-arvin/ghif/pull/228) merged at `e6dbcdfc7ccf9c6e6503ce6be6dd778eec1dc988`. Together with PRs #204/#206/#225, implementation slices cover DUR-001..015, including hard process-exit/restart hooks and Compose E2E against disposable PostgreSQL + MinIO. Exact-head policy/Compose run [#48981154550](https://github.com/mojtaba-arvin/ghif/actions/runs/48981154550) and live adapter run [#48981154504](https://github.com/mojtaba-arvin/ghif/actions/runs/48981154504) passed on PR head `5bfaba12b3cb4c1d0d3bb0c7b474b6dbc5845c6a`. PR #225 separately covers DUR-011..015 with runs [#48974495518](https://github.com/mojtaba-arvin/ghif/actions/runs/48974495518) and [#48974495522](https://github.com/mojtaba-arvin/ghif/actions/runs/48974495522). Remaining: execute and record the complete shared DUR-001..015 live-vector matrix with exact source SHA, contract pin, service-image digests and case counts; independent Contract #19 acceptance and production RPO/RTO remain open.
- Receipt/cursor crypto: PR #222 added a bounded receipt HMAC keyring (one active plus up to three verify-only keys), persisted key-ID selection for existing receipt rows, active-key issuance for new receipts and fail-closed ambiguous-configuration handling. PR #252 merged at `0b16ca9ab95cae493e644a3453fd299fccb9787b` (exact PR head `0c20b343e2767921fed0f4d439589f7fc5dad151`) adds per-network/global polling and invalid-attempt limits, adaptive throttling, distributed-guessing detection, pseudonymous security events and bounded event/counter retention. Exact-head policy/Go/race/Compose run [#49055387305](https://github.com/mojtaba-arvin/ghif/actions/runs/49055387305) and live Kotlin/Swift adapter run [#49055387323](https://github.com/mojtaba-arvin/ghif/actions/runs/49055387323) passed on the PR head. Remaining: full CRY-001..016 live acceptance, canonical/cross-context receipt review, log-redaction evidence, external alert delivery/runbooks, operational key ownership/overlap/retirement and emergency-compromise drills. Do not claim the entire crypto gate complete.
- Ghif PR [#249](https://github.com/mojtaba-arvin/ghif/pull/249) adds optional authenticated mobile telemetry ingestion for the separate mobile telemetry roadmap. It is not Remote Vault gate evidence and does not change #18–#21.

### VoxPipe/provider and backup boundary

- VoxPipe current `main` was read as `5ed471b98854a372847358edfb5f862c9835b507`; PR [#430](https://github.com/mojtaba-arvin/voxpipe/pull/430) adds a pinned full Neyshekar V6 ASR evaluation and is unrelated to Remote Vault provider-erasure/backup acceptance.
- VoxPipe #327 remains open: cross-class restore/erasure consistency and authoritative backup expiry are unproven. #328 (legal-hold registry lifecycle) is closed; worker-side destructive-boundary enforcement is tracked separately in #353 and must not be inferred from registry delivery. #362 remains open and explicitly lacks an approved dedicated S3-compatible backup endpoint/bucket, provider immutability/versioning evidence, separately escrowed recovery material and clean external restore. The GitHub Actions artifact-expiry timestamp is configured, not observed expiry.
- Deepgram/provider deletion receipts and off-host backup expiry remain unverified. Keep provider and backup dispositions `unknown`, `provider_pending` or `retained_by_policy` as applicable; local deletion, MIP opt-out, disposable Silo/MinIO tests and scheduled retention configuration are not authoritative provider receipts or elapsed expiry evidence.

### Gate disposition

- **#18:** implementation profile improved; full live IDN-001..014 and independent local-key-set trust-profile acceptance remain open.
- **#19:** DUR-001..015 implementation slices exist; complete shared-vector execution/provenance and independent acceptance remain open.
- **#20:** receipt HMAC keyring, per-IP/per-receipt and per-network/global limits, adaptive throttling, distributed-guessing detection, pseudonymous security events and bounded retention are implemented in merged Ghif PRs #196/#198/#222/#252. Full CRY-001..016 live acceptance, redaction review, external alert delivery/runbooks and operational key lifecycle remain open.
- **#21:** legal-hold registry implementation and disposable recovery evidence exist; provider receipts, cross-class restore/erasure consistency, actual off-host expiry and operator recovery evidence remain open.
- **#12:** remains open; contract stays `1.0.0-draft.7`. No stable tag or release is authorized.

No production credentials, real user identities or real provider mutation were used or inferred. The implementation and CI evidence above is not production certification.


### Exact consumer and contract pin reconciliation — 2026-12-13

- Ghif `main` `cfe532518777baba6dd9bd396d771b87ea42ca51` contains the merged PR #222 identity/keyring work, PR #228 durability work and PR #252 distributed receipt-abuse controls. PR #256 is a docs-only successor to source-tested SHA `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e`; live run #49063167533 passed on that unchanged code tree.
- The current Ghif live-conformance workflow pins Remote Vault Contract commit `6b92b8f024851b3b2f21fc0b773b1a1f25ec6af6` (`1.0.0-draft.7`). Contract `main` at the start of this evidence sync was `f85f7e4f68b06c2f7be650a2b17c3de7fcd473dc`; this evidence-only PR adds the adapter matrix, gate ledger, security review and versioning documentation. OpenAPI, normative spec, fixtures and adapter sources are unchanged, so the pinned contract behavior is the same draft. The exact contract pin must still be recorded in every live run.
- Current Ghif main `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e` passed exact-main live adapter run #49063167533 (50/50 Kotlin and 50/50 Swift applicable cases). This does not execute IDN/DUR/CRY profile vectors or prove Production Acceptance. The image-publication job remains build evidence only.
- The source-level compatibility audit remains pinned to Ghif `f73f8688706656ede5a94e6789f84f18698b9208`. Comparing that audit revision to current main `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e` shows material changes in identity/token handling, receipt controls, upload/finalization/recovery and media delivery. The source-tested parent `e27d86066af6ee774d094bef44f69a72dec32880` is followed only by documentation changes; do not present the old operation-by-operation source map as a fresh audit of current main.

### Version and migration decision — 2026-12-13

- Contract version remains `1.0.0-draft.7`; this evidence refresh does not change public routes, schemas, normative behavior, OpenAPI operations, fixtures, vector expectations or adapter behavior.
- No MAJOR/MINOR/PATCH or draft increment is warranted, no migration is required, and no consumer contract-version change is required. Ghif continues to pin the draft contract by immutable commit SHA; its current workflow pin is recorded above.
- Stable `v1.0.0` remains prohibited until #18–#21 and umbrella #12 meet their independent production acceptance criteria and the release owner approves the immutable release commit.
