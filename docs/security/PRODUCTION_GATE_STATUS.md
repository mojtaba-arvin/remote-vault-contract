# Production security gate execution status

**Status date:** 2026-12-12  
**Contract:** `1.0.0-draft.7` (contract content pin `5c4fb2ebce3857a9ade68f55ddb7852c0ed7d44d`)  
**Ghif exact current main:** `2f311e87781d1a49d571906313153014c986be68`  
**Previous exact-main baseline:** [Ghif Actions #48822014885](https://github.com/mojtaba-arvin/ghif/actions/runs/48822014885), dispatched by [Gateway request #2835](https://github.com/mojtaba-arvin/github-agent-gateway/issues/2835)  
**Latest merged-tree evidence:** PR #196 merge `2f311e87781d1a49d571906313153014c986be68`; exact PR head `575b33f65fc24537f8ec57267e7cd14ff784d93e` tree-identical to main; live run [#48945889737](https://github.com/mojtaba-arvin/ghif/actions/runs/48945889737), full policy run [#48945889721](https://github.com/mojtaba-arvin/ghif/actions/runs/48945889721)  
**Completed documentation handoff:** [PR #113](https://github.com/mojtaba-arvin/remote-vault-contract/pull/113) merged; tracking issue [#112](https://github.com/mojtaba-arvin/remote-vault-contract/issues/112) closed.

This document is an evidence ledger, not a declaration of conformance. The disposable live run passed 49 applicable cases in each of Kotlin and Swift using four disposable identities and disposable PostgreSQL/MinIO. It does not execute the complete security profiles or establish production deployment controls. Keep #18–#21 and umbrella #12 open until their own acceptance criteria are independently evidenced.

## Evidence provenance

- Previous exact-main baseline was Ghif `0309999c847e97e39637b92f417db3709768066c`; current main is `2f311e87781d1a49d571906313153014c986be68` after PR #196.
- Comparing Ghif `f73f8688706656ede5a94e6789f84f18698b9208` to `0309999c847e97e39637b92f417db3709768066c` shows four commits ahead and no divergence. The delta is limited to the live-conformance workflow, the PostgreSQL/MinIO backup-restore drill CLI, the roadmap and restore-reconciliation documentation. The previously audited Remote Vault runtime source paths are unchanged by this delta; the compatibility map retains its earlier source-audit provenance rather than pretending that a new line-by-line code audit occurred.
- Previous exact-current-main baseline run [#48822014885](https://github.com/mojtaba-arvin/ghif/actions/runs/48822014885): Kotlin 49/49 and Swift 49/49 applicable cases passed; four synthetic identities; immutable PostgreSQL, MinIO and Swift images plus checksum-pinned Kotlin compiler; disposable services cleaned up.
- Ghif PR #196 merged as `2f311e87781d1a49d571906313153014c986be68`. Exact PR head `575b33f65fc24537f8ec57267e7cd14ff784d93e` has the same tree as merged main (`b11bf9bc87cc030e3c5b810ee68bc5b41de3a2cf`). Live Kotlin/Swift conformance passed in #48945889737; full Go/race/integration, Compose, documentation, multi-architecture images and policy gates passed in #48945889721. This is disposable CI evidence against the exact merged tree, not production certification.
- Separate restore-from-before-deletion drill [#48817501877](https://github.com/mojtaba-arvin/ghif/actions/runs/48817501877): PostgreSQL/MinIO restore, tombstone replay, partial-failure retry, repeated replay idempotency, tenant isolation, active/released/expired holds and signed receipt passed. This is disposable drill evidence, not provider erasure, off-host backup expiry or production RPO/RTO evidence.

## Gate status and executable ownership

| Contract gate | Ghif implementation owner | Evidence already verified | Remaining acceptance (must not be inferred) |
|---|---|---|---|
| [#18 Identity](https://github.com/mojtaba-arvin/remote-vault-contract/issues/18) | [Ghif #192](https://github.com/mojtaba-arvin/ghif/issues/192) under [Ghif #99](https://github.com/mojtaba-arvin/ghif/issues/99) | AUTH/SESS/DEV applicable live cases; verified bearer principal and PostgreSQL-backed session/device revocation path. | IDN-001..014 against the actual identity-enabled adapter; issuer/audience/signature/key trust; explicit access-token type and operation scopes; overlapping trusted-key rotation/retirement; revocation freshness and fail-closed JWKS/key-set outage; tenant and non-enumerating negative cases. The single configured EdDSA key and lack of scope/type lifecycle are recorded implementation gaps, not accepted substitutes for the profile. |
| [#19 Durability](https://github.com/mojtaba-arvin/remote-vault-contract/issues/19) | [Ghif #194](https://github.com/mojtaba-arvin/ghif/issues/194) under [Ghif #99](https://github.com/mojtaba-arvin/ghif/issues/99) | Live UP/IDEM/SIZE applicable cases against disposable PostgreSQL/MinIO; separate restore/tombstone drill #48817501877. | Explicit process termination/restart at each part-write/receipt, post-acknowledgement, finalize, object-publication/metadata-commit and cleanup boundary; same DB/bucket after restart; stable receipts/idempotency and no orphan/duplicate/premature completion; exact vector IDs, service digests and cleanup evidence. No production RPO/RTO claim from disposable CI. |
| [#20 Receipt/Cursor crypto](https://github.com/mojtaba-arvin/remote-vault-contract/issues/20) | [Ghif #193](https://github.com/mojtaba-arvin/ghif/issues/193) under [Ghif #99](https://github.com/mojtaba-arvin/ghif/issues/99) | Ghif PR #150 adds AES-256-GCM cursor protection, expiry, subject/filter/page-size binding, key IDs and overlapping cursor-key rotation. PR #196 adds dedicated-key HMAC-SHA-256 receipt digests, digest version/key ID, legacy SHA-256 lookup compatibility and constant-time verification. | CRY-001..016 against the real service; bounded polling/invalid-receipt rate limits and abuse telemetry; receipt-key rotation/overlap/retirement or a formally approved single-key operational control; canonical receipt parsing, uniform failures and redaction review. Receipt/cursor production acceptance remains open. |
| [#21 Provider/backup/operations](https://github.com/mojtaba-arvin/remote-vault-contract/issues/21) | [Ghif #68](https://github.com/mojtaba-arvin/ghif/issues/68), with [VoxPipe #312](https://github.com/mojtaba-arvin/voxpipe/issues/312), [#327](https://github.com/mojtaba-arvin/voxpipe/issues/327), [#328](https://github.com/mojtaba-arvin/voxpipe/issues/328) | Local deletion projection and disposable restore/tombstone/legal-hold drill. | Authoritative provider deletion receipts for each supported provider/data class; off-host backup inventory and expiry/restore evidence; operator-verified legal-hold lifecycle; named incident/key-compromise/recovery owners and tested runbooks. Until then provider and backup state remain pending/unknown; MIP opt-out, local deletion and disposable S3-compatible tests are not provider deletion receipts. |

## Required execution sequence

1. **#18:** implement the identity trust/key-set, token profile and operation-scope model in Ghif #192; add isolated positive/negative identity fixtures; execute IDN-001..014 against disposable Ghif.
2. **#19:** implement deterministic crash hooks or process-kill orchestration in Ghif #194; run each DUR vector across restart using the same disposable PostgreSQL and MinIO state.
3. **#20:** receipt HMAC and safe legacy lookup compatibility are merged in Ghif PR #196. Add bounded polling/invalid-receipt abuse controls, implement or formally constrain receipt-key rotation, and execute CRY-001..016 against the real service. Keep cursor and receipt acceptance separately reported.
4. **#21:** reconcile provider capability register and operational owners through Ghif #68/VoxPipe #312/#327/#328; attach actual provider receipts and backup expiry records, or retain explicit unknown/retention-exception states with owner and next action.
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
