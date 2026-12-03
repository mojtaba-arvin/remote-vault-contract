# Executable adapter coverage matrix

This matrix records only tests that are actually executed by the current adapters. It is not a stable-v1 conformance claim.

| Case IDs | Go mock-server tests | Kotlin adapter | Swift adapter |
|---|---:|---:|---:|
| AUTH-001 | yes | yes | yes |
| AUTH-003 | yes | yes | yes |
| SESS-001 | not yet | yes | yes |
| DEV-001 | yes | yes | yes |
| IDEM-002 | yes | no | no |
| UP-001 | yes | yes | yes |
| UP-002 | yes | yes | yes |
| UP-003 | yes | yes | yes |
| UP-005 | yes | no | no |
| UP-006 | yes | yes | yes |
| UP-007 | yes | yes | yes |
| ACCDEL-001 | yes | yes | yes |
| ACCDEL-002 | yes | yes | yes |
| ACCDEL-003 | yes | yes | yes |

## Not yet covered across all three adapters

The following normative cases remain open for #11:

- AUTH-002, DEV-002, SESS-002, IDEM-001.
- UP-004, UP-008, UP-009.
- PAGE-001/002.
- DEL-001..004.
- COMP-001/002 and SIZE-001.
- ACCDEL-004/005.

The Go server is an in-memory deterministic fixture. Its behavior cannot prove durable object storage, production authentication, worker crash recovery, backup expiry or provider-side erasure. Kotlin and Swift adapters use the same local mock service and synthetic values.

CI must run the same shared case IDs in each language before this matrix is expanded. See #11 for the remaining parity work and #12 for production security findings.
