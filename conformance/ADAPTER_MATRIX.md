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
| DEL-004..009 | mock-only | mock-only | mock-only |
| DEL-010..012 | mock-only | mock-only | mock-only |
| COMP-001..002 | yes | yes | yes |
| DL-001..006, DL-008 | yes | yes | yes |
| DL-007, DL-009 | no | yes | yes |
| DL-010 | yes | no | no |
| DL-011 | mock-only | no | no |
| SIZE-001 | yes | yes | yes |
| ACCDEL-001..005 | yes | yes | yes |

## Session-only live mode

Kotlin and Swift also expose `REMOTE_VAULT_SESSION_ONLY=true`, which executes AUTH-001 and SESS-001/002 using separate `REMOTE_VAULT_SESSION_TOKEN_A/B` credentials. CI runs this isolated mode against the mock server before the full adapter suite. A live Ghif execution has not yet been performed; the mode revokes session A and must use disposable identities. The full mutating conformance adapters also reject non-loopback targets unless both `REMOTE_VAULT_ALLOW_MUTATING_CONFORMANCE=true` and `REMOTE_VAULT_DISPOSABLE_IDENTITIES=true` are set. CI always uses the deterministic loopback mock; no live device-write execution is claimed.

## Production-deferred cases

The cases below remain production-deferred regardless of mock adapter coverage. A `yes` in the matrix means only deterministic mock behavior is covered; it does not change production acceptance.

- **UP-009:** Go asserts the internal cleanup-scheduled transition. Kotlin/Swift use the loopback-only, token-gated mock clock to assert the public expired state, retained part receipt pending cleanup, and rejected part/finalize writes. Durable cleanup, persistence, crash/restart and recovery acceptance remain open under #19.
- **DEL-003:** crash/retry safety after object deletion requires a durable storage adapter and a restartable cleanup worker; tracked by #19.
- **DL-001..009:** the mock/adapters exercise byte/range/redirect behavior with synthetic content only. Production object-store streaming, per-range authorization/revocation, deletion-race fencing, origin controls, rate/quota enforcement and real-object integrity remain deployment acceptance under #18–#21/#24.
- **DEL-004..009:** adapters assert deterministic synthetic state projections and precedence only. Real provider erasure, backup expiry, legal-hold enforcement, restored-backup tombstone replay and operational evidence remain production-deferred under #21. The test-control endpoint is loopback-mock-only and is not part of the public API.

The production security profiles and evidence gates are split across #18 (identity/tenant authorization), #19 (durability/recovery), #20 (receipt/cursor cryptography and abuse controls) and #21 (provider erasure, retention and incident operations), under umbrella #12. COMP-001/002 are implemented in the draft compatibility harness and tracked by #15. None of these mock results may be reported as production acceptance.

The Go server is an in-memory deterministic fixture; it cannot prove durable object storage, production authentication, worker crash recovery, backup expiry or provider-side erasure. Kotlin and Swift adapters use the same local mock service and synthetic values.

The mock-specific UP-008 test simulates a client losing the PUT response after the server accepted the part, then verifies that GET upload state exposes the received part. It does not claim process-crash durability.
