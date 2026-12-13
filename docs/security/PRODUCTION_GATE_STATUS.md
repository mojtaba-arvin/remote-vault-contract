# Production security gate execution status

**Status date:** 2026-12-13  
**Contract:** `1.0.0-draft.7`; contract `main` at this evidence sync is `0196238a28618921baedaaf25dca95603cdf7b7f`; Ghif live workflow contract pin remains `6b92b8f024851b3b2f21fc0b773b1a1f25ec6af6`.  
**Ghif exact current main:** `46ae769c1adc4989aa5a2ab1fc2166f219ce3b06`.  
**Latest exact-main-tree live adapter verification:** [Ghif Actions #49142399039](https://github.com/mojtaba-arvin/ghif/actions/runs/49142399039) passed on PR head `062b962ec36baf488dd3743f9904d25cf8179514`, whose Git tree `e5a5251cf461d06ed6b36bcf4dbe28fbd43fb993` is identical to current `main` at `46ae769c1adc4989aa5a2ab1fc2166f219ce3b06`: Kotlin 50/50 and Swift 50/50 applicable cases, four disposable synthetic identities, disposable PostgreSQL/MinIO, and successful cleanup. The workflow checked out contract SHA `6b92b8f024851b3b2f21fc0b773b1a1f25ec6af6` (`1.0.0-draft.7`).  
**Latest exact-main-tree Go/durability verification:** [Ghif Actions #49142399048](https://github.com/mojtaba-arvin/ghif/actions/runs/49142399048) passed on the same PR head/tree: `go test -p 1 -race ./...`, paired backup/restore and tombstone pre-replay drill, static analysis, Compose E2E, container/runtime profile and multi-architecture builds, plus the required policy gate. The recordings integration package passed against disposable PostgreSQL and MinIO. The run exercises the shared DUR-001..015 scenarios; vector-to-test mapping is recorded in contract issue #19.  
**Immutable test inputs:** PostgreSQL `postgres@sha256:3267c505060a0052e5aa6e5175a7b41ab6b04da2f8c4540fc6e98a37210aa2d3`; MinIO `ghcr.io/coollabsio/minio@sha256:69b55a1c1c5dc285ce04db96689f5b2102317fc77a50680a1874ca6efd1c87f9`; Swift `swift:6.0.3-jammy@sha256:ae8eacc602559b7060d5aabdfcdf69f79a9fcaac778162ec1be291b71c018331`; Kotlin compiler archive SHA-256 `eed3e0c994d7588d27f74e80c5623a97118006d78ed2c5bb756af97903815a27`.  
**Latest merged implementation evidence:** Ghif PRs #222 (identity/receipt-keyring), #228 (durability crash/restart), #252 (distributed receipt-abuse controls), #276 (HTTP identity authorization matrix) and #278 (ambiguous bearer/JWT algorithm rejection) are merged. Latest merge `46ae769c1adc4989aa5a2ab1fc2166f219ce3b06`; exact tested head `062b962ec36baf488dd3743f9904d25cf8179514`; Go/race/Compose run [#49142399048](https://github.com/mojtaba-arvin/ghif/actions/runs/49142399048) and live adapter run [#49142399039](https://github.com/mojtaba-arvin/ghif/actions/runs/49142399039) passed on that exact main tree.  
**Historical source-tree reconciliation (2026-12-12 checkpoint):** PR #252 head `0c20b343e2767921fed0f4d439589f7fc5dad151` and merge commit `0b16ca9ab95cae493e644a3453fd299fccb9787b` have identical tree SHA `ea2350b2f8afa9aa8012553beda6437097db17ed`. At that checkpoint, Ghif main `b0b4b9cdacac9fef8be837f6ed36162205f1126d` differed from that merge only in documentation and `internal/telemetry/http_integration_test.go`; that comparison is historical and is superseded by the exact-current-main-tree evidence above.  
**Documentation synchronization:** [PR #137](https://github.com/mojtaba-arvin/remote-vault-contract/pull/137) merged as `0196238a28618921baedaaf25dca95603cdf7b7f` (squash merge; evidence documentation only). Contract remains `1.0.0-draft.7`; no stable release or version bump was made.

This document is an evidence ledger, not a declaration of conformance. The latest exact-main-tree live adapter run [#49142399039](https://github.com/mojtaba-arvin/ghif/actions/runs/49142399039) passed 50 listed applicable cases in each of Kotlin and Swift on PR head `062b962ec36baf488dd3743f9904d25cf8179514`, whose tree is identical to Ghif `main` at `46ae769c1adc4989aa5a2ab1fc2166f219ce3b06`. The exact-main-tree Go/race/Compose run [#49142399048](https://github.com/mojtaba-arvin/ghif/actions/runs/49142399048) also passed and executes the current disposable PostgreSQL+MinIO DUR-001..015 test suite; the exact vector mapping is in issue #19. The expanded HTTP identity matrix is in issues #18 and #12. These results do not establish production JWKS trust, production storage/backup guarantees, off-host backup expiry, measured RPO/RTO, or CRY-001..016. Keep #18–#21 and umbrella #12 open until their remaining acceptance criteria are independently evidenced.

## Five production gate decisions

| Gate | Current disposition | Evidence that exists | Remaining release acceptance |
|---|---|---|---|
| **Security** | **Open — implementation controls are partial** | Test-only mock is loopback-only; Ghif has verified bearer identity, bounded keysets, HMAC receipts, abuse controls and disposable integration evidence. | Independent review of the deployable implementation and deployment configuration; close/accept every Critical/High finding; verify log/trace redaction, external alert delivery and incident/runbook ownership. |
| **Durability** | **Open — DUR-001..015 exercised on disposable PostgreSQL+MinIO; production acceptance remains open** | Current-main-tree run [#49142399048](https://github.com/mojtaba-arvin/ghif/actions/runs/49142399048) passed Go/race, Compose E2E, backup/restore and pinned PostgreSQL/MinIO integration. The 15 vector IDs map to explicit lost-response, concurrency, crash/restart, finalization, cleanup, acknowledgement-failure, idempotency, quota and slow-body tests; see #19. | Record and accept the production storage profile and guarantees; measure production RPO/RTO; attach authoritative backup/restore and off-host expiry evidence. |
| **Identity** | **Open — HTTP authorization matrix expanded; trust-model and production acceptance outstanding** | Ghif PRs #276/#278 add database-backed HTTP coverage for bearer parsing, issuer/audience, expiry, signature, key ID, token type, scope, revocation, cross-subject access, subject override, duplicate headers and disallowed algorithms. Go/race run #49142399048 and live Kotlin/Swift run #49142399039 passed on the current main tree. | Complete and record IDN-001..014; independently accept the configured local-key-set trust model or implement trusted JWKS discovery/cache/outage behavior; verify production issuer, key retirement, rollout and revocation bounds. |
| **Cryptography** | **Open — receipt/cursor mechanisms advanced** | AES-256-GCM cursor protection/rotation (#150), HMAC receipt digests (#196), per-IP/per-receipt limits (#198), receipt keyring (#222), distributed abuse controls (#252). | CRY-001..016; canonical/cross-context receipt verification, digest-at-rest and redaction review; external alert delivery; operational key custody, overlap/retirement and compromise drills. |
| **Operations** | **Open — no authoritative provider/backup proof** | Disposable restore/tombstone/legal-hold drills and local deletion projection; VoxPipe has cross-runner CI and disposable S3-compatible lifecycle coverage. | Authoritative provider deletion receipts, off-host backup inventory and elapsed expiry/restore evidence, operator-verified legal-hold lifecycle, production RPO/RTO, named incident/recovery owners and tested runbooks. |

These are five separate acceptance decisions. Passing the 50-case disposable adapter suite does not satisfy the profile-specific IDN/DUR/CRY vectors, provider erasure, backup expiry or Production Acceptance.

## Evidence provenance

- Historical exact-current-main snapshot: Ghif main `e4f8d5cd1eda0908888d814b7c32d2121dad01ea` passed Kotlin/Swift 50/50 in [#49138862380](https://github.com/mojtaba-arvin/ghif/actions/runs/49138862380). This historical run is superseded for current-main evidence by [#49142399039](https://github.com/mojtaba-arvin/ghif/actions/runs/49142399039) on PR head `062b962ec36baf488dd3743f9904d25cf8179514`, whose tree equals current main `46ae769c1adc4989aa5a2ab1fc2166f219ce3b06`. Neither adapter run executes the complete IDN/DUR/CRY profiles. PR #252's exact PR-head policy run remains separately recorded.
- The source-level compatibility audit remains pinned to Ghif `f73f8688706656ede5a94e6789f84f18698b9208`. Comparing that audit revision to current main `46ae769c1adc4989aa5a2ab1fc2166f219ce3b06` shows material changes to identity/token handling, receipt-abuse controls, upload/finalization/recovery, media delivery and Telemetry. The operation-by-operation map is a historical source audit, not a fresh operation-by-operation audit of current main; the latest live adapter run verifies only the listed 50 applicable adapter cases.
- Historical exact-current-main live run [#49138862380](https://github.com/mojtaba-arvin/ghif/actions/runs/49138862380) passed the same 50 listed Kotlin/Swift adapter cases on Ghif SHA `e4f8d5cd1eda0908888d814b7c32d2121dad01ea`. It used four disposable synthetic identities; PostgreSQL `postgres@sha256:3267c505060a0052e5aa6e5175a7b41ab6b04da2f8c4540fc6e98a37210aa2d3`; MinIO `ghcr.io/coollabsio/minio@sha256:69b55a1c1c5dc285ce04db96689f5b2102317fc77a50680a1874ca6efd1c87f9`; Swift `swift:6.0.3-jammy@sha256:ae8eacc602559b7060d5aabdfcdf69f79a9fcaac778162ec1be291b71c018331`; Kotlin compiler archive SHA-256 `eed3e0c994d7588d27f74e80c5623a97118006d78ed2c5bb756af97903815a27`; cleanup completed. Contract checkout: `6b92b8f024851b3b2f21fc0b773b1a1f25ec6af6` (`1.0.0-draft.7`). This run is historical and is superseded for current-main-tree adapter evidence by #49142399039 above; no IDN/DUR/CRY profile cases are implied.
- Ghif PR #196 merged as `2f311e87781d1a49d571906313153014c986be68`. Exact PR head `575b33f65fc24537f8ec57267e7cd14ff784d93e` has the same tree as its merge (`b11bf9bc87cc030e3c5b810ee68bc5b41de3a2cf`); live Kotlin/Swift run #48945889737 and full policy/Go/race/Compose/container run #48945889721 passed.
- Ghif PR #198 merged as `b1f2e810bc4013b67fdf23952fb1bf05eea6335c`. Exact PR head `d925f19752a686b329d757ac7529c76b1f196166` has the same tree as its merge (`7db32bcb1f56b35727112418dfbf1cc9cf30b18d`); live Kotlin/Swift run #48947647005 and full policy/Go/race/Compose/container run #48947647002 passed. These are disposable CI results against exact merged trees, not production certification.
- Separate restore-from-before-deletion drill [#48817501877](https://github.com/mojtaba-arvin/ghif/actions/runs/48817501877): PostgreSQL/MinIO restore, tombstone replay, partial-failure retry, repeated replay idempotency, tenant isolation, active/released/expired holds and signed receipt passed. This is disposable drill evidence, not provider erasure, off-host backup expiry or production RPO/RTO evidence.

## Gate ownership

The current disposition and evidence for each gate are maintained in the **Five production gate decisions** table above. This table records ownership only to avoid duplicating acceptance prose.

| Contract gate | Runtime implementation owner | Related tracking |
|---|---|---|
| [#18 Identity](https://github.com/mojtaba-arvin/remote-vault-contract/issues/18) | [Ghif #192](https://github.com/mojtaba-arvin/ghif/issues/192), under [Ghif #99](https://github.com/mojtaba-arvin/ghif/issues/99) | Local-keyset/JWKS decision and IDN vectors |
| [#19 Durability](https://github.com/mojtaba-arvin/remote-vault-contract/issues/19) | [Ghif #194](https://github.com/mojtaba-arvin/ghif/issues/194), under [Ghif #99](https://github.com/mojtaba-arvin/ghif/issues/99) | DUR-001..015 disposable matrix; production profile/RPO/RTO |
| [#20 Receipt/Cursor crypto](https://github.com/mojtaba-arvin/remote-vault-contract/issues/20) | [Ghif #193](https://github.com/mojtaba-arvin/ghif/issues/193), under [Ghif #99](https://github.com/mojtaba-arvin/ghif/issues/99) | CRY-001..016, receipt/cursor key lifecycle |
| [#21 Provider/backup/operations](https://github.com/mojtaba-arvin/remote-vault-contract/issues/21) | [Ghif #68](https://github.com/mojtaba-arvin/ghif/issues/68), with [VoxPipe #312](https://github.com/mojtaba-arvin/voxpipe/issues/312), [#327](https://github.com/mojtaba-arvin/voxpipe/issues/327), [#328](https://github.com/mojtaba-arvin/voxpipe/issues/328) | Provider receipts, off-host backup expiry, legal hold and operator evidence |

## Required execution sequence

1. **#18 Identity:** complete IDN-001..014 evidence and obtain an explicit trust-model decision: independently accept the configured local key set or implement trusted JWKS discovery/cache/outage behavior. Record production issuer, key retirement, rollout, revocation and emergency-invalidation bounds.
2. **#19 Durability:** the disposable PostgreSQL+MinIO DUR-001..015 matrix has passed on the current main tree. Remaining work is production storage-profile acceptance, measured RPO/RTO, and authoritative backup/restore plus off-host expiry evidence.
3. **#20 Cryptography:** execute CRY-001..016; verify receipt/cursor parsing, tamper, expiry, replay, canonical/cross-context behavior, key overlap/retirement and redaction; add external alert routing/runbooks and operational key-compromise drills.
4. **#21 Operations:** reconcile Ghif #68 and VoxPipe #312/#327/#328; obtain authoritative provider deletion receipts, elapsed off-host backup expiry/restore evidence, legal-hold operator proof and named incident/recovery ownership. Keep unknown/retained-by-policy states until then.
5. For each new evidence run, record exact Ghif source SHA/tree, configuration revision, contract pin, workflow URL, image digests, case IDs and pass/fail/skipped counts. Update the corresponding contract issue only after read-back of exact-head results.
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


## Historical cross-repository security gate checkpoint — 2026-12-13 (pre-PR #276/#278)

This snapshot predates the latest Ghif identity matrix merges and the current DUR-001..015 run. It is retained for audit history only. The authoritative current disposition is in the top-level **Five production gate decisions** table and the current evidence block above; do not use the historical SHA/status statements below as current.

### Ghif current source and completed implementation slices

- Ghif current `main` is `b0b4b9cdacac9fef8be837f6ed36162205f1126d`; PR #252 is in its merged ancestry. Source-equivalent live adapter run #49063167533 passed 50/50 Kotlin and 50/50 Swift applicable cases on parent `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e`; PRs #256 and #259 are docs-only successors. PR #253 mobile-telemetry tests are outside Remote Vault gate evidence. The separate PR #252 full policy run remains exact PR-head evidence.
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


### Historical consumer and contract pin reconciliation — 2026-12-13 (superseded)

This reconciliation predates Ghif PRs #276/#278 and current main SHA `46ae769c1adc4989aa5a2ab1fc2166f219ce3b06`. Current source/tree and contract pin evidence is recorded at the top of this document.

- Ghif `main` `b0b4b9cdacac9fef8be837f6ed36162205f1126d` contains the merged PR #222 identity/keyring work, PR #228 durability work and PR #252 distributed receipt-abuse controls. PRs #256 and #259 are docs-only successors to source-tested SHA `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e`; live run #49063167533 passed on that unchanged code tree.
- The current Ghif live-conformance workflow pins Remote Vault Contract commit `6b92b8f024851b3b2f21fc0b773b1a1f25ec6af6` (`1.0.0-draft.7`). Contract `main` at the start of this evidence sync was `f85f7e4f68b06c2f7be650a2b17c3de7fcd473dc`; this evidence-only PR adds the adapter matrix, gate ledger, security review and versioning documentation. OpenAPI, normative spec, fixtures and adapter sources are unchanged, so the pinned contract behavior is the same draft. The exact contract pin must still be recorded in every live run.
- Current Ghif main `b0b4b9cdacac9fef8be837f6ed36162205f1126d` is source-equivalent to parent `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e`; live run #49063167533 passed 50/50 Kotlin and 50/50 Swift applicable cases on that code tree. This does not execute IDN/DUR/CRY profile vectors or prove Production Acceptance.
- The source-level compatibility audit remains pinned to Ghif `f73f8688706656ede5a94e6789f84f18698b9208`. Comparing that audit revision to current main `b0b4b9cdacac9fef8be837f6ed36162205f1126d` shows material changes in identity/token handling, receipt controls, upload/finalization/recovery and media delivery. The source-tested parent `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e` is followed only by documentation changes in PRs #256 and #259; do not present the old operation-by-operation source map as a fresh audit of current main.

### Version and migration decision — 2026-12-13

- Contract version remains `1.0.0-draft.7`; this evidence refresh does not change public routes, schemas, normative behavior, OpenAPI operations, fixtures, vector expectations or adapter behavior.
- No MAJOR/MINOR/PATCH or draft increment is warranted, no migration is required, and no consumer contract-version change is required. Ghif continues to pin the draft contract by immutable commit SHA; its current workflow pin is recorded above.
- Stable `v1.0.0` remains prohibited until #18–#21 and umbrella #12 meet their independent production acceptance criteria and the release owner approves the immutable release commit.
