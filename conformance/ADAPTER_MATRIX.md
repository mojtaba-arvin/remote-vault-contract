# Executable adapter coverage matrix

This matrix records case IDs exercised by the Go mock server and Kotlin/Swift HTTP adapters. A `yes` means the case is executed and asserted in that language. ERR and CRY adapter rows are live-only: they run when `REMOTE_VAULT_LIVE_SERVER=true` against disposable Ghif, not against the deterministic contract mock. This is not a stable-v1 or production-conformance claim.

| Case IDs | Go mock-server tests | Kotlin adapter | Swift adapter |
|---|---:|---:|---:|
| AUTH-001..003 | yes | yes | yes |
| SESS-001..002 | yes | yes | yes |
| DEV-001..010 | yes | yes | yes |
| IDEM-001..002 | yes | yes | yes |
| REC-001 | yes | yes | yes |
| UP-001..008, UP-010..011 | yes | yes | yes |
| UP-009 | mock-only | mock-only | mock-only |
| PAGE-001..002 | yes | yes | yes |
| DEL-001..002 | yes | yes | yes |
| DEL-003 | no | no | no |
| DEL-004..012 | mock-only | mock-only | mock-only |
| COMP-001..002 | yes | yes | yes |
| DL-001..006, DL-008 | yes | yes | yes |
| DL-007, DL-009 | no | yes | yes |
| DL-010 | yes | yes | yes |
| DL-011 | mock-only | no | no |
| SIZE-001 | yes | yes | yes |
| ACCDEL-001..005 | yes | yes | yes |
| CRY-001 | no | no | no |
| CRY-002..006 | no | yes | yes |
| CRY-007..008 | no | no | no |
| CRY-009 | no | yes | yes |
| CRY-010 | no | no | no |
| CRY-011 | no | yes | yes |
| CRY-012 | no | yes | yes |
| CRY-013 | no | no | no |
| CRY-014..015 | no | yes | yes |
| CRY-016 | no | yes | yes |
| ERR-001 | no | yes | yes |

## Error envelope request ID

ERR-001 is asserted by both live adapters against disposable Ghif: an idempotency conflict must carry the stable `IDEMPOTENCY_CONFLICT` code, `retryable:false`, a non-empty opaque `error.request_id`, and a matching `X-Request-Id` response header. The generic contract keeps `X-Request-Id` as SHOULD; the Ghif compatibility profile requires it. This case is live-only because the deterministic mock server does not model Ghif's request-ID middleware.

## CRY adapter applicability

- The live Kotlin and Swift adapters execute CRY-002/003 canonical receipt rejection, CRY-004 uniform malformed/unknown receipt responses, CRY-005 cross-subject receipt non-rebinding, CRY-006 invalid-receipt abuse throttling, CRY-009 cursor ciphertext tampering, CRY-011 cross-subject cursor rejection (also PAGE-002), CRY-012 query/page-size binding, CRY-014 unknown cursor key ID, CRY-015 stable cursor replay, and CRY-016 application-log redaction canaries.
- CRY-001 keyed receipt-digest-at-rest inspection, CRY-007 receipt key rotation, CRY-008 compromise/retirement, CRY-010 cursor expiry, and CRY-013 cursor key rotation are server-side/key-operations cases. They are not adapter responsibilities; GHif Go implementation tests and the production key-operations gate remain authoritative.
- CRY-016 adapter checks cover the GHif application log only. Reverse-proxy/load-balancer redaction remains a separate deployment gate under #20.
- These CRY adapter cases are enabled only in disposable live-Ghif mode. The deterministic mock adapter CI continues to validate the existing portable API contract without pretending to simulate key custody, rate-limit internals or deployed logs.

## Session-only live mode

Kotlin and Swift also expose `REMOTE_VAULT_SESSION_ONLY=true`, which executes AUTH-001 and SESS-001/002 using separate `REMOTE_VAULT_SESSION_TOKEN_A/B` credentials. CI runs this isolated mode against the mock server before the full adapter suite. Live Ghif execution has been performed against disposable identities; the mode revokes session A and must never target production. The full mutating conformance adapters also reject non-loopback targets unless both `REMOTE_VAULT_ALLOW_MUTATING_CONFORMANCE=true` and `REMOTE_VAULT_DISPOSABLE_IDENTITIES=true` are set.

**Latest exact-source live run:** Ghif PR [#533](https://github.com/mojtaba-arvin/ghif/pull/533) merged trusted-JWKS identity support at `ca3bac746fd28566b8c4ec94a9407994fe6f8423` from exact tested head `8d8de3183a07ed2e02e05fcbdaa2e76819d9ce3a`. Its live adapter run [#51936395730](https://github.com/mojtaba-arvin/ghif/actions/runs/51936395730) passed the 50 base applicable cases in both Kotlin and Swift plus ERR-001, applicable CRY-002/003/004/005/006/009/011/012/014/015 checks and CRY-016 application-log redaction canaries, using disposable identities and PostgreSQL/MinIO. The exact-head identity profile [#51936395739](https://github.com/mojtaba-arvin/ghif/actions/runs/51936395739) passed IDN-001..014; receipt/cursor profile [#51936395724](https://github.com/mojtaba-arvin/ghif/actions/runs/51936395724) passed CRY-001..016; local product E2E [#51936395740](https://github.com/mojtaba-arvin/ghif/actions/runs/51936395740) and aggregate Go/race/Compose/container/docs/policy [#51936395784](https://github.com/mojtaba-arvin/ghif/actions/runs/51936395784) also passed. Current Ghif `main` is `4e357bbd14e078179d88753333e6952084e2f56d`; its two commits after the PR merge change only README and roadmap documentation. Contract checkout remains draft.7; these are disposable exact-head results, not production acceptance.

Immutable inputs: PostgreSQL `postgres@sha256:3267c505060a0052e5aa6e5175a7b41ab6b04da2f8c4540fc6e98a37210aa2d3`; MinIO `ghcr.io/coollabsio/minio@sha256:69b55a1c1c5dc285ce04db96689f5b2102317fc77a50680a1874ca6efd1c87f9`; Swift `swift:6.0.3-jammy@sha256:ae8eacc602559b7060d5aabdfcdf69f79a9fcaac778162ec1be291b71c018331`; Kotlin compiler archive SHA-256 `eed3e0c994d7588d27f74e80c5623a97118006d78ed2c5bb756af97903815a27`.

The 50 cases in each adapter are AUTH-001..003, SESS-001..002, DEV-001..010, IDEM-001..002, PAGE-001..002, DEL-001..002, UP-001..011, COMP-001..002, DL-001..010, SIZE-001 and ACCDEL-001..005. The 50-case base suite alone does not execute IDN-001..014, DUR-001..015 or the full CRY-001..016 profile; those have separate exact-head runs above/below. None of these disposable runs establishes production key custody, provider erasure, off-host backup expiry or production RPO/RTO, and they do not close gates #18–#21.

## Production-deferred cases

The cases below remain production-deferred regardless of mock adapter coverage. A `yes` in the matrix means only deterministic mock behavior is covered; it does not change production acceptance.

- **UP-009:** Go asserts the internal cleanup-scheduled transition. Kotlin/Swift use the loopback-only, token-gated mock clock to assert the public expired state, retained part receipt pending cleanup, and rejected part/finalize writes. Durable cleanup, persistence, crash/restart and recovery acceptance remain open under #19.
- **DEL-003:** crash/retry safety after object deletion requires a durable storage adapter and a restartable cleanup worker; tracked by #19.
- **DL-001..009:** the mock/adapters exercise byte/range/redirect behavior with synthetic content only. Production object-store streaming, per-range authorization/revocation, deletion-race fencing, origin controls, rate/quota enforcement and real-object integrity remain deployment acceptance under #18–#21/#24.
- **DEL-004..012:** adapters assert deterministic synthetic state projections and precedence only. Real provider erasure, backup expiry, legal-hold enforcement, restored-backup tombstone replay and operational evidence remain production-deferred under #21. The test-control endpoint is loopback-mock-only and is not part of the public API.

The production security profiles and evidence gates are split across #18 (identity/tenant authorization), #19 (durability/recovery), #20 (receipt/cursor cryptography and abuse controls) and #21 (provider erasure, retention and incident operations), under umbrella #12. COMP-001/002 are implemented in the draft compatibility harness and tracked by #15. None of these mock results may be reported as production acceptance.

The Go server is an in-memory deterministic fixture; it cannot prove durable object storage, production authentication, worker crash recovery, backup expiry or provider-side erasure. Kotlin and Swift adapters use the same local mock service and synthetic values.

The mock-specific UP-008 test simulates a client losing the PUT response after the server accepted the part, then verifies that GET upload state exposes the received part. It does not claim process-crash durability.


## Exact-current-main evidence snapshot (2026-12-12)

- Ghif target: `main` at `3995bf37c8ac843aa0c0edb7a9d0c56cdad17927`.
- The latest runtime changes relevant to this matrix are Ghif PR #196 (receipt HMAC) and PR #198 (receipt polling abuse controls). Their exact PR heads are tree-identical to their merge commits; live adapter runs [#48945889737](https://github.com/mojtaba-arvin/ghif/actions/runs/48945889737) and [#48947647005](https://github.com/mojtaba-arvin/ghif/actions/runs/48947647005) passed on those exact merged trees. Full policy runs [#48945889721](https://github.com/mojtaba-arvin/ghif/actions/runs/48945889721) and [#48947647002](https://github.com/mojtaba-arvin/ghif/actions/runs/48947647002) also passed.
- Ghif `main` is now `3995bf37c8ac843aa0c0edb7a9d0c56cdad17927`; the commit after PR #198 changes only `docs/ROADMAP.md`. Image publication run [#48948254548](https://github.com/mojtaba-arvin/ghif/actions/runs/48948254548) succeeded on that SHA, but it is not a replacement for a full live-adapter conformance run.
- The earlier exact-main live adapter run [#48822014885](https://github.com/mojtaba-arvin/ghif/actions/runs/48822014885), dispatched by Gateway request [#2835](https://github.com/mojtaba-arvin/github-agent-gateway/issues/2835), passed 49/49 applicable cases in each language using four disposable identities and disposable PostgreSQL/MinIO. Its target SHA was `0309999c847e97e39637b92f417db3709768066c`; do not relabel it as a run against the newer main SHA.
- The combined evidence covers only the applicable adapter vectors. It does **not** prove IDN-001..014, CRY-001..016, production key operations, provider erasure, off-host backup expiry or production RPO/RTO.
- Ghif PR #188's separate restore drill run [#48817501877](https://github.com/mojtaba-arvin/ghif/actions/runs/48817501877) provides disposable PostgreSQL/MinIO replay, partial-failure retry, idempotency, tenant isolation and legal-hold lifecycle evidence. It does not substitute for provider receipts or production backup-expiry evidence.


## Historical security gate implementation ownership — 2026-12-12 (superseded)

- [Contract #18](https://github.com/mojtaba-arvin/remote-vault-contract/issues/18) ↔ [Ghif #192](https://github.com/mojtaba-arvin/ghif/issues/192) (software implementation complete) and [Ghif #534](https://github.com/mojtaba-arvin/ghif/issues/534) (production gate): exact-head IDN-001..014 now pass; production issuer/key custody, replica rollout, cache/revocation freshness, tenant-membership source, key retirement and emergency-compromise bounds remain unaccepted.
- [Contract #19](https://github.com/mojtaba-arvin/remote-vault-contract/issues/19) ↔ [Ghif #194](https://github.com/mojtaba-arvin/ghif/issues/194): process-kill/restart at durable upload/finalize/cleanup boundaries remains unverified; UP-008 is not a crash test.
- [Contract #20](https://github.com/mojtaba-arvin/remote-vault-contract/issues/20) ↔ [Ghif #193](https://github.com/mojtaba-arvin/ghif/issues/193): PR #196 delivered keyed receipt HMAC storage; PR #198 delivered per-IP/per-receipt limits, uniform invalid responses and pseudonymous counters. Per-network/global limits, adaptive throttling, telemetry/alerting, receipt-key rotation/retirement and full CRY-001..016 remain open.
- [Contract #21](https://github.com/mojtaba-arvin/remote-vault-contract/issues/21) ↔ [Ghif #68](https://github.com/mojtaba-arvin/ghif/issues/68) and VoxPipe #312/#327/#328: provider receipts, off-host backup expiry and operator legal-hold/incident evidence remain unknown.

Current Ghif `main` is `3995bf37c8ac843aa0c0edb7a9d0c56cdad17927`. Exact merged-tree adapter and policy evidence for PRs #196/#198 is recorded above; the newer main commit changes documentation only and has no new full live-adapter run. Restore drill [#48817501877](https://github.com/mojtaba-arvin/ghif/actions/runs/48817501877) is separate disposable evidence. None of these runs closes any production gate. See [the consolidated production gate ledger](../docs/security/PRODUCTION_GATE_STATUS.md) for exact evidence boundaries and next steps.

## Cross-repository implementation evidence refresh — 2026-12-12

The matrix above remains the case-level Go/Kotlin/Swift adapter coverage record. The following newer implementation and workflow evidence is supplemental; it does not silently expand any case-ID row or convert disposable tests into production acceptance.

- Ghif PR [#244](https://github.com/mojtaba-arvin/ghif/pull/244) merged at `cdcbb72ff20131200270da848f30c91624218f33`. Post-merge live Kotlin/Swift adapter conformance passed on that exact `main` SHA in [run #49004940363](https://github.com/mojtaba-arvin/ghif/actions/runs/49004940363), using four disposable authenticated subjects.
- The matching exact-head Go/race and PostgreSQL/MinIO restore drill passed in [run #49004251258](https://github.com/mojtaba-arvin/ghif/actions/runs/49004251258). It verified tombstone replay, partial-failure retry, idempotency, tenant isolation, legal-hold lifecycle and signed receipt. This is disposable recovery evidence, not production RPO/RTO or provider erasure.
- VoxPipe main `fe276a2460e73a013ac3ae5f54a48244300e15a9` passed S3-compatible runtime integration in [run #49001608039](https://github.com/mojtaba-arvin/voxpipe/actions/runs/49001608039) and cross-runner PostgreSQL backup/restore in [run #49002105221](https://github.com/mojtaba-arvin/voxpipe/actions/runs/49002105221). Artifact expiry audit was skipped because the retention window had not elapsed; no backup-expiry conclusion is permitted.
- Remaining production gates: #18 production issuer/key custody, replica rollout, tenant-membership and revocation acceptance; #19 production storage guarantees, backup expiry and measured recovery objectives; #20 production key custody, compromise/retirement/alert drills and deployed edge redaction; #21 authoritative provider deletion receipts, off-host backup expiry, legal-hold and incident evidence. Umbrella #12 remains open and contract version remains `1.0.0-draft.7`.

The earlier "Exact-current-main evidence snapshot (2026-12-12)" above is a historical snapshot of Ghif `3995bf37c8ac843aa0c0edb7a9d0c56cdad17927`; the newer Ghif `main` SHA and post-merge run are recorded here. No new case-ID coverage is claimed beyond the published run evidence.


## Historical cross-repository implementation checkpoint — 2026-12-13 (superseded)

This checkpoint supplements the case-level adapter matrix. It records implementation and exact-PR-head test evidence without changing any case-ID row or claiming production acceptance.

- Ghif current `main` is `b0b4b9cdacac9fef8be837f6ed36162205f1126d`; source-tested parent `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e` passed 50/50 Kotlin and 50/50 Swift applicable cases in run #49063167533. PRs #256 and #259 add documentation only. PR #253 mobile-telemetry tests are outside this matrix. Earlier exact PR-head runs below retain their own provenance.
- Identity implementation: Ghif PR #201 introduced strict `at+jwt`, issuer/audience, operation scopes and local key overlap. PR #222 merged at `c48d210d52915ef06d1775daa6ca4a5f67a00949`; exact PR head `1437c9c6e1f4dd80ccdd39bdff13ede2ad3a118f` passed policy run [#48971855146](https://github.com/mojtaba-arvin/ghif/actions/runs/48971855146) and Kotlin/Swift adapter run [#48971855150](https://github.com/mojtaba-arvin/ghif/actions/runs/48971855150). Full IDN-001..014 live-vector acceptance and independent local-key-set trust-profile review remain open.
- Durability implementation: Ghif PR #228 merged at `e6dbcdfc7ccf9c6e6503ce6be6dd778eec1dc988`; exact PR head `5bfaba12b3cb4c1d0d3bb0c7b474b6dbc5845c6a` passed policy/Compose run [#48981154550](https://github.com/mojtaba-arvin/ghif/actions/runs/48981154550) and live adapter run [#48981154504](https://github.com/mojtaba-arvin/ghif/actions/runs/48981154504). Together with PRs #204/#206/#225, implementation slices cover DUR-001..015, but the complete shared live-vector matrix with exact contract and image provenance remains outstanding.
- Receipt/cursor implementation: PR #222 adds receipt HMAC keyring overlap mechanics; PRs #196/#198 provide keyed digest storage and per-IP/per-receipt controls; PR #252 adds per-network/global limits, adaptive throttling, distributed-guessing detection, pseudonymous security events and bounded retention. Exact PR #252 head `0c20b343e2767921fed0f4d439589f7fc5dad151` passed policy/Go/race/Compose run [#49055387305](https://github.com/mojtaba-arvin/ghif/actions/runs/49055387305) and live adapter run [#49055387323](https://github.com/mojtaba-arvin/ghif/actions/runs/49055387323); merge commit is `0b16ca9ab95cae493e644a3453fd299fccb9787b`. Full CRY-001..016, redaction review, external alert delivery/runbooks and operational key-compromise/retirement drills remain outstanding.
- Ghif PR #249 is optional mobile telemetry ingestion and is outside this contract's security gate evidence.
- VoxPipe main was read as `5ed471b98854a372847358edfb5f862c9835b507`; its latest PR #430 is an ASR evaluation, not provider-erasure or backup-expiry evidence. VoxPipe #327 and #362 remain open; #328 is closed for legal-hold registry lifecycle. Dedicated off-host S3 backup, authoritative expiry, cross-class restore/erasure consistency and provider deletion receipts remain unproven.

The contract remains `1.0.0-draft.7`; #18–#21 and umbrella #12 remain open. No production certification or stable-v1 approval is implied.


## Exact consumer/contract pin reconciliation — 2026-12-13

- Ghif current `main`: `b0b4b9cdacac9fef8be837f6ed36162205f1126d`. Exact live adapter run #49063167533 passed 50/50 Kotlin and 50/50 Swift cases on its source-equivalent parent `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e`; PR #256 is docs-only. This does not execute IDN/DUR/CRY profile vectors.
- Current Ghif workflow `remote-vault-live-conformance.yml` checks out contract SHA `6b92b8f024851b3b2f21fc0b773b1a1f25ec6af6` (`1.0.0-draft.7`). Contract `main` at the start of this evidence sync was `f85f7e4f68b06c2f7be650a2b17c3de7fcd473dc`; the intervening contract commit changed only this matrix and the production evidence ledger, not OpenAPI/spec/fixtures/adapters. Record the pinned SHA rather than silently relabeling it as current main.
- PR #252 distributed receipt-abuse controls merged at `0b16ca9ab95cae493e644a3453fd299fccb9787b`; exact PR head `0c20b343e2767921fed0f4d439589f7fc5dad151` passed [policy run #49055387305](https://github.com/mojtaba-arvin/ghif/actions/runs/49055387305) and [live adapter run #49055387323](https://github.com/mojtaba-arvin/ghif/actions/runs/49055387323). These adapter results do not execute CRY-001..016. PR head and merge commit have identical tree SHA `ea2350b2f8afa9aa8012553beda6437097db17ed`; current main `b0b4b9cdacac9fef8be837f6ed36162205f1126d` adds only documentation and a telemetry integration test, with no Remote Vault runtime changes.
- Contract source audit `f73f8688706656ede5a94e6789f84f18698b9208` predates current Ghif main `b0b4b9cdacac9fef8be837f6ed36162205f1126d` by many commits and has material runtime-path changes. Source-tested parent `ac48c04f4c96938c9f1991873163dc6c5bdb3b2e` is followed only by documentation changes. The matrix remains a case-coverage record; the compatibility map remains a historical source audit, not a fresh audit of current main.

The contract remains `1.0.0-draft.7`; no breaking contract change or consumer migration occurred in this evidence-only refresh.


## Historical exact-current-main live run — 2026-12-14 (superseded)

Gateway request [#5999](https://github.com/mojtaba-arvin/github-agent-gateway/issues/5999) dispatched the live adapter workflow against Ghif `main` SHA `2503b616aaa5a062bfcc25de890139168d469297`. Exact target run [#49297313790](https://github.com/mojtaba-arvin/ghif/actions/runs/49297313790) completed successfully.

- Kotlin: all 50 listed applicable cases passed.
- Swift: all 50 listed applicable cases passed.
- Four isolated disposable synthetic identities were created; the database was reset between adapters and disposable services were stopped during cleanup.
- The run used PostgreSQL `postgres@sha256:3267c505060a0052e5aa6e5175a7b41ab6b04da2f8c4540fc6e98a37210aa2d3`, MinIO `ghcr.io/coollabsio/minio@sha256:69b55a1c1c5dc285ce04db96689f5b2102317fc77a50680a1874ca6efd1c87f9`, and Swift `swift:6.0.3-jammy@sha256:ae8eacc602559b7060d5aabdfcdf69f79a9fcaac778162ec1be291b71c018331`.
- The workflow checked out contract profile SHA `f5b780e1542ae781812fc6e2b9c456aecd7fc825`, version `1.0.0-draft.7`.

This is exact-current-main disposable adapter regression evidence for the 50 listed cases. It does not execute IDN-001..014, DUR-001..015 or CRY-001..016 as complete independent vector profiles, and it does not close production gates #18–#21 or authorize stable v1.
