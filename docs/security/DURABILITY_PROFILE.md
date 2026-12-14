# Production durability, upload and idempotency profile

**Status:** normative proposal for production implementations; the in-memory mock does not implement or prove this profile. Release gate: #19 under umbrella #12.

## 1. Guarantees and vocabulary

A production implementation MUST document its durability boundary for metadata and object bytes. “Accepted” means the server has crossed the documented durable boundary and can recover the operation after process or host restart within the supported storage failure model. An in-memory acknowledgement is not durable.

The deployment MUST identify its metadata database, object store, consistency guarantees, transaction isolation, multipart semantics, retention policy, maximum object size, per-tenant quotas, and recovery objectives. It MUST NOT claim stronger durability than the selected providers guarantee.

## 2. Durable metadata

The metadata store MUST persist, at minimum:

- Tenant/subject ownership and resource state.
- Upload session identity, expected size/digest, part size/count, expiry and lifecycle state.
- Per-part number, byte range, byte length, digest, durable object reference and accepted timestamp.
- Idempotency key scope, normalized request digest, operation/resource identifier, stable response projection and retention expiry.
- Finalization state, lease/fencing token, verified object metadata and publication state.
- Deletion jobs/outbox events, retry count, next-attempt time, provider/backup state and completion evidence.

Uniqueness constraints MUST prevent duplicate active resources for the same (subject, operation, idempotency_key) and duplicate part numbers within an upload. The stored idempotency record MUST bind the key to a canonical request digest; same key/same request replays the original operation, while same key/different request returns 409 IDEMPOTENCY_CONFLICT.

Idempotency records MUST outlive the maximum client retry horizon and the operation's nonterminal lifetime. A record MUST NOT expire while an operation can still be replayed or recovered. The deployment MUST document retention and behavior after expiry.

## 3. Upload part acceptance

1. Authenticate and authorize the upload owner before consuming the request body.
2. Enforce declared and observed content length, total upload limit, per-tenant quota, concurrency limits, timeouts and rate limits while streaming. Do not buffer an unbounded body in memory.
3. Validate part number, expected range, total size and part-size rules before accepting bytes.
4. Stream bytes to a private staging object while calculating the part digest. Do not make staging objects publicly retrievable.
5. Verify the supplied digest and exact byte count.
6. Ensure the staged object has crossed the object store's documented durable-write boundary.
7. Persist the part receipt and object reference transactionally, with uniqueness protection for the upload/part number.
8. Return success only after both the durable object and durable metadata receipt are recoverable.

The metadata database and object store generally do not share one atomic transaction. Implementations MUST therefore define an explicit reconciliation strategy for partial success. If the object write succeeds but metadata commit fails, the staged object is an orphan and MUST be discoverable and safely collectible. If metadata says a part is accepted, the referenced object MUST exist and pass digest/length verification after restart.

A retry of identical bytes for an already accepted part MUST return the stable receipt. Different bytes for the same part number MUST return 409 PART_CONFLICT without replacing the accepted bytes.

## 4. Finalization and publication

Finalization MUST be idempotent and use a durable state machine, for example:

"open → finalizing → completed" or "open → expired/cancelled".

- A worker claims finalization using a lease plus a monotonically increasing fencing token or equivalent compare-and-swap protection.
- Concurrent finalizers MUST NOT publish multiple objects or overwrite newer state.
- The worker verifies that every expected part is present exactly once, ranges are contiguous/non-overlapping, total bytes match, and the complete SHA-256 matches the declared digest.
- The final object MUST be durably committed before the metadata transaction changes the recording to "available".
- The metadata commit MUST atomically record final object identity, verified size/digest and terminal upload state.
- If the process crashes after writing the final object but before metadata commit, a retry/reconciler MUST safely verify and adopt the same object or delete it as an orphan; it MUST NOT create duplicate visible recordings.
- If the metadata commit succeeds, the final object MUST remain readable under the deployment's declared durability model.
- Partial, unverified or abandoned objects MUST never be exposed as "available".

A successful HTTP response MUST correspond to a persisted state transition. A lost response is handled by replaying the same idempotency key or querying upload state, not by guessing.

## 5. Expiry, cancellation and cleanup

Upload expiry and cancellation MUST create durable cleanup work. A timer in a process, an in-memory queue or a best-effort goroutine is insufficient.

The state transition that marks an upload expired/cancelled and enqueues cleanup MUST be atomic in the metadata store, typically through a transactional outbox. Workers MUST be restartable and idempotent. Cleanup MUST:

- Re-check ownership and current state before destructive action.
- Delete only the exact staging object references recorded for that upload.
- Treat already-absent objects as an idempotent success after verifying absence.
- Persist per-object results and retry transient failures with bounded exponential backoff and jitter.
- Avoid marking cleanup complete while required objects remain.
- Expose a truthful terminal state and stable operational request/correlation ID without leaking object keys.

Deletion jobs for recordings MUST use the same durable outbox/retry principle. Provider and backup deletion remain separately tracked under #21.

## 6. Quotas and bounded resource use

The deployment MUST enforce configurable per-tenant limits for concurrent uploads, total staged bytes, object size, part size/count, upload duration, request rate and outstanding cleanup work. Quota reservations MUST be concurrency-safe and released only after the relevant durable state is cleaned up or the reservation is reconciled.

Streaming implementations MUST cap memory per request independently of declared object size. They MUST apply backpressure, request deadlines and cancellation handling. Failed/cancelled uploads MUST not leak reservations indefinitely.

## 7. Crash/restart acceptance vectors

Run these vectors against every supported metadata/object-storage adapter and record exact deployment/configuration and commit SHAs. The machine-readable scenario manifest is [`fixtures/durability-vectors.json`](../../fixtures/durability-vectors.json); its unit tests enforce the exact DUR-001..015 set and expected outcome classes. It contains synthetic scenario metadata only and remains `specification-only` until a durable implementation runner supplies evidence.

| Vector | Failure injection | Required result after restart/retry |
|---|---|---|
| DUR-001 | Client loses response after part object and receipt are durable | GET upload shows the exact part; identical retry returns same receipt |
| DUR-002 | Two concurrent identical part PUTs | One accepted part; both callers receive stable equivalent result |
| DUR-003 | Two concurrent different payloads for same part number | Exactly one payload wins; other receives 409 PART_CONFLICT; no overwrite |
| DUR-004 | Crash after object write before metadata receipt commit | Reconciler finds orphan or safely completes receipt; no false acknowledged part |
| DUR-005 | Crash after metadata receipt commit | Referenced part exists and verifies; acknowledged data is not lost |
| DUR-006 | Crash during finalization before final object write | Retry resumes from durable state without duplicate publication |
| DUR-007 | Crash after final object write before metadata publication | Retry verifies/adopts one object or safely cleans orphan; never duplicate visible recording |
| DUR-008 | Crash after metadata publication | Recording remains available and object integrity is verified |
| DUR-009 | Expiry worker crashes after claiming cleanup | Durable lease expires/reclaims; cleanup resumes idempotently |
| DUR-010 | Object delete succeeds but worker crashes before recording result | Retry verifies absence and advances state exactly once |
| DUR-011 | Metadata store unavailable during acknowledgement | Server does not return success for an unrecorded durable part |
| DUR-012 | Same idempotency key with changed normalized payload | 409 IDEMPOTENCY_CONFLICT; no second resource |
| DUR-013 | Idempotency retry after process restart | Original operation/resource and stable response are returned |
| DUR-014 | Quota race across concurrent uploads | Aggregate committed/reserved usage never exceeds configured limit |
| DUR-015 | Oversized or slow streaming request | Bounded memory and time; stable 413/429/timeout behavior; no leaked reservation |

UP-009 and DEL-003 remain mock-deferred until the lifecycle/worker behavior is exercised against a real durable implementation. UP-008 in the in-memory mock only simulates a lost client response; it does not satisfy DUR-001 or prove restart durability.

## 8. Required evidence

For every supported storage profile, attach:

- Exact API, metadata adapter, object adapter and worker versions/configuration.
- Schema/index/transaction guarantees and object-store consistency/durability documentation.
- Test run IDs and exact commit SHAs for all applicable DUR vectors.
- Crash-injection method and observed persisted state before/after restart.
- Maximum object/part sizes, memory bounds, quotas and concurrency limits.
- Orphan-object and stuck-job reconciliation evidence.
- Retention of idempotency records and cleanup jobs.
- A reviewed failure-mode matrix and recovery runbook.

Evidence MUST use synthetic data. No production recordings, real credentials or provider secrets may appear in fixtures or CI artifacts.

## 9. Acceptance boundary

This document defines the contract-side durability profile and expected vectors. It does not implement a database, object store, upload worker or production service. Issue #19 remains open until the vectors pass against each supported durable adapter and the deployment profile is reviewed. Issue #12 remains the stable-v1 umbrella gate.
