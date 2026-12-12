# Executable adapter coverage matrix

This matrix records only case IDs exercised by the current Go mock tests and Kotlin/Swift HTTP adapters. A `yes` means the case is executed and asserted in that language. This is not a stable-v1 or production-conformance claim.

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

## Session-only live mode

Kotlin and Swift also expose `REMOTE_VAULT_SESSION_ONLY=true`, which executes AUTH-001 and SESS-001/002 using separate `REMOTE_VAULT_SESSION_TOKEN_A/B` credentials. CI runs this isolated mode against the mock server before the full adapter suite. Live Ghif execution has been performed against disposable identities; the mode revokes session A and must never target production. The full mutating conformance adapters also reject non-loopback targets unless both `REMOTE_VAULT_ALLOW_MUTATING_CONFORMANCE=true` and `REMOTE_VAULT_DISPOSABLE_IDENTITIES=true` are set. Exact-current-main run [#48822014885](https://github.com/mojtaba-arvin/ghif/actions/runs/48822014885) on Ghif SHA `0309999c847e97e39637b92f417db3709768066c` passed 49/49 applicable Kotlin and 49/49 Swift cases using four disposable identities and immutable PostgreSQL/MinIO/toolchain inputs. This is partial live adapter evidence; it does not execute all IDN-001..014 or CRY-001..016 cases and does not close production security gates #18–#21.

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


## Security gate implementation ownership — 2026-12-12

- [Contract #18](https://github.com/mojtaba-arvin/remote-vault-contract/issues/18) ↔ [Ghif #192](https://github.com/mojtaba-arvin/ghif/issues/192): full IDN-001..014, key trust/rotation, token type/scopes and revocation freshness remain unverified.
- [Contract #19](https://github.com/mojtaba-arvin/remote-vault-contract/issues/19) ↔ [Ghif #194](https://github.com/mojtaba-arvin/ghif/issues/194): process-kill/restart at durable upload/finalize/cleanup boundaries remains unverified; UP-008 is not a crash test.
- [Contract #20](https://github.com/mojtaba-arvin/remote-vault-contract/issues/20) ↔ [Ghif #193](https://github.com/mojtaba-arvin/ghif/issues/193): PR #196 delivered keyed receipt HMAC storage; PR #198 delivered per-IP/per-receipt limits, uniform invalid responses and pseudonymous counters. Per-network/global limits, adaptive throttling, telemetry/alerting, receipt-key rotation/retirement and full CRY-001..016 remain open.
- [Contract #21](https://github.com/mojtaba-arvin/remote-vault-contract/issues/21) ↔ [Ghif #68](https://github.com/mojtaba-arvin/ghif/issues/68) and VoxPipe #312/#327/#328: provider receipts, off-host backup expiry and operator legal-hold/incident evidence remain unknown.

Current Ghif `main` is `3995bf37c8ac843aa0c0edb7a9d0c56cdad17927`. Exact merged-tree adapter and policy evidence for PRs #196/#198 is recorded above; the newer main commit changes documentation only and has no new full live-adapter run. Restore drill [#48817501877](https://github.com/mojtaba-arvin/ghif/actions/runs/48817501877) is separate disposable evidence. None of these runs closes any production gate. See [the consolidated production gate ledger](../docs/security/PRODUCTION_GATE_STATUS.md) for exact evidence boundaries and next steps.