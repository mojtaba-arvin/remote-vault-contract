# Changelog

## Unreleased

- 2026-12-26: refreshed the production gate ledger against current protected-main revisions. Recorded Ghif PR #533's merged trusted-JWKS implementation and exact-head IDN/CRY/adapter/product/policy evidence; refreshed VoxPipe current-main CI provenance; retained production-only identity, durability, cryptography and provider/backup acceptance gates. Contract remains `1.0.0-draft.7`; no stable release or normative version change.
- 2026-12-26: reconciled the identity profile and adapter matrix with Ghif PR #533, exact-head IDN-001..014 and CRY-001..016 results, Kotlin/Swift live adapter coverage, and the remaining production-only gates. Older dated gate tables and adapter snapshots are explicitly marked historical.
- 2026-12-26: refreshed the README's live-conformance evidence from Ghif PR #533 and exact-head IDN/CRY/adapter/product/policy runs; retained the explicit disposable-CI versus production-acceptance boundary.
- 2026-12-26: reconciled the Ghif/VoxPipe compatibility map against current protected-main revisions, confirming unchanged Remote Vault route mapping while documenting the trusted-JWKS and provider-erasure source deltas and current CI evidence.

- As of 2026-12-22, refreshed the Ghif/VoxPipe source compatibility audit and production security ledger to current protected-main revisions; recorded local VoxPipe erasure E2E, 15/15 disposable DUR vectors, and targeted CRY integration/runbook evidence. Production gates #18–#21 and stable-v1 umbrella #12 remain open. No normative contract or version change.


- Added contract-side CRY execution-report schema and identifier validation evidence from PRs #161/#163; exact post-merge contract checks passed on `bca5876516efd7962d32bdfb183d20d847904170`. This is report-format regression coverage only; CRY production acceptance remains open and no contract version change was made.

- Re-audited downstream source at 2026-12-16 Ghif main `0c0bb73a5a9c0ca115871156c7eb5b45d1d27ff4` and VoxPipe main `c06995cede2fcb4074446fd1054b32315c9411b4`; confirmed Remote Vault routes/config remain unchanged, recorded the VoxPipe read-only erasure-status scope, and tracked the open Ghif #359 local-erasure E2E failure under existing Ghif #346. Production gates remain open. No normative contract change.

- Completed the #32 current-source audit for all 18 Remote Vault operations against Ghif main `2503b616aaa5a062bfcc25de890139168d469297`; recorded exact OpenAPI/profile identity and updated the production gate ledger with the successful current-main adapter run. Production gates remain open. No contract version change.


- Re-audited all 18 Remote Vault OpenAPI operations against Ghif main `2503b616aaa5a062bfcc25de890139168d469297`; refreshed exact source links, handler/test crosswalk and feature-flag boundary. Updated the production gate ledger with successful exact-main Kotlin/Swift run #49297313790 (50/50 each). No normative contract change.


- Reopened compatibility-map follow-up #32 and refreshed current Ghif main provenance to `2503b616aaa5a062bfcc25de890139168d469297`; recorded the exact-main IDN Go/race run #49293472741 and the successful exact-main Kotlin/Swift adapter run #49297313790 (50/50 each) without overstating source audit or production acceptance. No contract version change.


- Added post-merge exact-current-main IDN Go/race evidence from Ghif [run #49293472741](https://github.com/mojtaba-arvin/ghif/actions/runs/49293472741) on main SHA `2503b616aaa5a062bfcc25de890139168d469297`; current-main live adapter dispatch through Gateway #5999 passed on exact Ghif main SHA `2503b616aaa5a062bfcc25de890139168d469297` (Kotlin 50/50; Swift 50/50). No contract version change.


- Refreshed the identity gate with Ghif PR #305's explicit IDN-001..014 mapping, dedicated PostgreSQL Go/race run (#49291633773), live adapter run (#49291633926) and full policy run (#49292195084); IDN-007/012/013 remain partial or N/A as recorded. No contract version change.


- Refreshed exact contract and Ghif main provenance after PR #302; confirmed the workflow-only Gateway run-name change leaves receipt/cursor runtime and vector evidence unchanged. No contract version change.


- Added exact-head CRY implementation evidence from Ghif PR #301: targeted Go/race receipt-cursor integration (#49287888758), live Kotlin/Swift regression (#49287888774), and full policy/Compose/container validation (#49288488780). Current Ghif main includes the merged test matrix and redaction/future-cursor coverage; CRY-008 and CRY-016 remain partial. No contract version change.


- Refreshed the production security ledger to exact current contract, Ghif and VoxPipe main SHAs; compared downstream changes and confirmed the Ghif/VoxPipe successors are metadata/documentation-only for Remote Vault runtime evidence. No contract version change.


- Reconciled Remote Vault operations evidence: VoxPipe legal-hold registry/worker enforcement (#357), cross-class restore/erasure replay (#432), and disposable S3-compatible PITR integration (#444) are merged; provider deletion, actual expiry, recovery-key custody and representative RPO/RTO remain operator-owned gates. No contract version change.


- Refreshed Remote Vault crypto evidence from Ghif PRs #288 and #290: exact-head disposable runs cover canonical receipt rejection (CRY-002/003) and cross-subject receipt ownership/concurrency (CRY-005). The full CRY-001..016 matrix and operational key/alert/redaction acceptance remain open; no contract version change.


- Corrected the mock-only DEL-004..DEL-009 deletion projection fixture to include the local-cleanup obligation count and match normative state precedence; added validation of the checked-in manifest. No API or contract-version change.

- Added a repository-level regression test that loads the checked-in identity and receipt/cursor manifests and validates the actual JSON fixtures against the normative validator; no API, schema, or contract-version change.

- Merged contract PR #143 at `4bd885a352b63351e27b2a0d9999efee98ce8102`, adding the synthetic DUR-001..015 manifest and exact-set/outcome-class tests; all seven required checks passed on the exact PR head.

- Reconciled production-security evidence with Ghif current main `b0b4b9cdacac9fef8be837f6ed36162205f1126d`, including merged distributed receipt-abuse controls from PR #252.
- Clarified the distinction between current implementation head, exact PR-head disposable test evidence, and the older source-audit pin.
- Documented the canonical contract version source, SemVer draft/stable policy, consumer pinning, and migration requirements.
- Added a synthetic machine-readable DUR-001..015 scenario manifest and manifest unit tests; no normative API, OpenAPI, schema, conformance semantics, or adapter behavior changed. Contract version remains `1.0.0-draft.7`; no consumer migration is required.
- Evidence-sync PR #134 was squash-merged as `a2812e2621f3bd052258d09275f3dfd83eb7be07`; no stable release or version increment was created.
