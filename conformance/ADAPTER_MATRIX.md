# Executable adapter coverage matrix

This matrix records only case IDs exercised by the current Go mock tests and Kotlin/Swift HTTP adapters. A `yes` means the case is executed and asserted in that language. This is not a stable-v1 conformance claim.

| Case IDs | Go mock-server tests | Kotlin adapter | Swift adapter |
|---|---:|---:|---:|
| AUTH-001..003 | yes | yes | yes |
| SESS-001..002 | yes | yes | yes |
| DEV-001..002 | yes | yes | yes |
| IDEM-001..002 | yes | yes | yes |
| UP-001..008 | yes | yes | yes |
| UP-009 | no | no | no |
| PAGE-001..002 | yes | yes | yes |
| DEL-001..002 | yes | yes | yes |
| DEL-003..004 | no | no | no |
| COMP-001..002 | yes | yes | yes |
| SIZE-001 | yes | yes | yes |
| ACCDEL-001..005 | yes | yes | yes |

## Explicitly deferred cases

The following cases are not represented as passing because the current in-memory mock cannot establish their required semantics:

- **UP-009:** expiry and durable cleanup scheduling need an injectable clock and a cleanup lifecycle; the current mock uses a fixed clock and has no cleanup worker.
- **DEL-003:** crash/retry safety after object deletion requires a durable storage adapter and a restartable cleanup worker.
- **DEL-004:** provider retention exceptions require a real provider adapter and evidence-backed retention state.
- **COMP-001/002:** defined normatively in `spec/v1.md` and `openapi/v1.yaml`; Go mock tests and Kotlin/Swift adapters exercise the shared synthetic unknown-field fixture and unsupported `/v2` response. These tests establish draft conformance behavior only, not stable-v1 approval.

UP-009 and DEL-003/004 remain production/runtime release gates tracked by #12. COMP-001/002 are implemented in the draft compatibility harness. Production behavior still requires the production implementation and security gates in #12. None of the mock results may be reported as production acceptance. The Go server is an in-memory deterministic fixture; it cannot prove durable object storage, production authentication, worker crash recovery, backup expiry or provider-side erasure. Kotlin and Swift adapters use the same local mock service and synthetic values.

The mock-specific UP-008 test simulates a client losing the PUT response after the server accepted the part, then verifies that GET upload state exposes the received part. It does not claim process-crash durability.
