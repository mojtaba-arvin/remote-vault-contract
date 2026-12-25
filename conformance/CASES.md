# Remote Vault v1 conformance cases — draft

A conforming implementation MUST pass these cases for every supported language adapter. Test inputs use synthetic identifiers and byte strings only.

| ID | Scenario | Expected invariant |
|---|---|---|
| AUTH-001 | Missing bearer token | 401 `UNAUTHENTICATED`; no resource lookup |
| AUTH-002 | Caller supplies another subject ID | Server ignores it; subject comes only from verified credential |
| AUTH-003 | Cross-user recording/device/upload ID | 404 `NOT_FOUND`, no existence disclosure |
| DEV-001 | Register the same active subject/client_device_id with a new idempotency key | 200; same device_id; no duplicate |
| DEV-002 | Revoke a device | 204; device and all bound sessions become unusable |
| DEV-003 | First device registration with a valid Idempotency-Key | 201 with a new opaque device_id |
| DEV-004 | Replay the same subject/key/normalized body | 200 with the original device_id |
| DEV-005 | Reuse a subject/key with a different normalized body | 409 IDEMPOTENCY_CONFLICT |
| DEV-006 | Missing, short, long or whitespace-containing Idempotency-Key | 400 INVALID_REQUEST |
| DEV-007 | Reuse the same Idempotency-Key under a different subject | Independent 201 resource; no cross-subject replay |
| DEV-008 | Delete an owned device once and repeatedly | 204 on every owner retry |
| DEV-009 | Delete an unknown or cross-subject device_id | 404 NOT_FOUND without ownership disclosure |
| DEV-010 | Use a session bound to a revoked device | Session projection active=false; subsequent requests 401 UNAUTHENTICATED |
| IDEM-001 | Replay create request with same key and same body | Same resource and stable response semantics |
| IDEM-002 | Replay create request with same key and changed body | 409 `IDEMPOTENCY_CONFLICT` |
| REC-001 | Create metadata-only recording before any upload | State is `created`; `expected_size_bytes`, `size_bytes`, `sha256` and verified `content_type` are null; no upload session exists |
| UP-001 | Upload valid first and final parts | Durable receipts contain exact lengths and SHA-256 values |
| UP-002 | Repeat identical part PUT | Idempotent success; no duplicate object |
| UP-003 | Repeat part number with different bytes | 409 `PART_CONFLICT` |
| UP-004 | Wrong Content-Range or total size | 400 `INVALID_REQUEST` |
| UP-005 | Validly encoded `Content-Digest` with the wrong SHA-256 value | 422 `INTEGRITY_MISMATCH`; part not accepted |
| UP-010 | Missing `Content-Digest` | 400 `INVALID_REQUEST`; part not accepted |
| UP-011 | Malformed `Content-Digest` or legacy `Digest` header only | 400 `INVALID_REQUEST`; part not accepted |
| UP-006 | Omit a part then finalize | Finalization remains incomplete; recording not available |
| UP-007 | Full-object digest differs from declared digest | 422 `INTEGRITY_MISMATCH`; recording not available |
| UP-008 | Timeout after durable part write | GET upload reports the part; client does not need to guess |
| UP-009 | Expired upload session | GET reports `expired`; further parts/finalization fail with 409 `STATE_CONFLICT`; cleanup is scheduled. Durable cleanup remains a production-adapter acceptance under #19. |
| PAGE-001 | Page through a stable recording collection | No duplicates or omissions while cursor remains valid |
| PAGE-002 | Reuse cursor under another subject | Cursor rejected or yields only that subject's records; no cross-user data |
| DEL-001 | Delete recording | 202 and state `deletion_pending` until object absence is verified |
| DEL-002 | Retry deletion request | Same deletion operation; no duplicate cleanup |
| DEL-003 | Cleanup worker crashes after object deletion | Retry is safe; absence is verified before `deleted` |
| DEL-004 | External provider copy remains | Account deletion remains `provider_pending` with a non-zero provider count; no false completion |
| DEL-005 | Local copy is deleted but a required backup snapshot remains | Account deletion reports `backup_retention_pending` with a non-zero backup count; not completed |
| DEL-006 | A documented legal hold prevents deletion of a required copy | Account deletion reports `retention_exception` with a non-zero exception count; not completed |
| DEL-007 | Backup retention expires or legal hold is released | Cleanup is scheduled; `completed` is reported only after absence is verified |
| DEL-008 | Provider and backup copies remain simultaneously | Aggregate counts report both categories; provider-pending takes precedence over backup-retention-pending |
| DEL-009 | A backup copy is restored after deletion was accepted | Restored copy is surfaced as outstanding backup retention; tombstone replay and re-erasure are required before completion |
| DEL-010 | Backup inventory is unknown at account deletion time | `backup_retention_pending` is `null`; state remains `backup_retention_pending`; never infer zero or completion |
| DEL-011 | Backup inventory is authoritatively known to be zero and all other counts are zero | `completed` is allowed only after absence verification; `completed_at` is present |
| DEL-012 | Backup inventory authoritatively reports one or more retained copies | `backup_retention_pending` remains positive and state is `backup_retention_pending` |
| COMP-001 | A supported-version response contains an unknown optional property at the top level or nested object | Client parses required/known properties and continues; it does not reject or round-trip the unknown property. Missing required or malformed known properties still fail. |
| COMP-002 | Request targets a syntactically valid but unsupported path major (for example `/v2/session`) | Server returns 400 with `UNSUPPORTED_API_VERSION` and `retryable:false` before lookup/mutation; client surfaces a terminal compatibility failure and never retries/falls back to `/v1`. |
| DL-001 | Owner downloads an available recording without Range | 200; exact verified bytes, Content-Length, strong SHA-256 ETag and Content-Digest |
| DL-002 | Missing, expired or revoked bearer on full or range request | 401 before object-store read; no bytes |
| DL-003 | Another subject requests an existing recording's content | 404 NOT_FOUND; no existence disclosure or object-store read |
| DL-004 | Owner requests one satisfiable byte range | 206 with exact Content-Range, Content-Length, range Content-Digest and unchanged strong full-object ETag |
| DL-005 | Resume with matching If-Range ETag, then retry with a stale ETag | Matching ETag returns 206; stale ETag ignores Range and returns the full 200 representation |
| DL-006 | Multiple, malformed or unsatisfiable range | 416 RANGE_NOT_SATISFIABLE with `Content-Range: bytes */<total>`; no partial bytes |
| DL-007 | Client assembles a resumed download | Temporary file is promoted only after exact full size and SHA-256 match recording metadata |
| DL-008 | Download a recording that is not available or has entered deletion | 409 STATE_CONFLICT; no media bytes |
| DL-009 | API attempts a cross-origin redirect for an authenticated download | Server emits no redirect; client does not follow 3xx or forward Authorization to another origin |
| DL-010 | A valid single range exceeds the 8 MiB response limit | 413 `SIZE_LIMIT`; no partial bytes |
| DL-011 | Account deletion is active with backup retention or a legal hold | Retention does not grant user download access; revoked bearer returns 401 (or 409 during a fenced revocation race), with no bytes |
| SIZE-001 | Oversized request or part | 413 before unbounded buffering |

Deletion summary precedence is deterministic: `local_cleanup_pending` > `provider_pending` > `backup_retention_pending` > `retention_exception` > `completed`. Aggregate counters MUST be reported independently of the summary state. A zero counter set MUST NOT produce `completed` unless the implementation has verified absence of every required local, provider and backup copy. Releasing a hold or reaching backup expiry schedules cleanup; it is not proof that cleanup has finished.

Each test MUST assert status, stable error code, ownership behavior and idempotency. Tests MUST NOT depend on a specific database schema, object-store product, mobile framework or cloud provider.

| SESS-001 | Read current session | Returns only the current subject's session projection |
| SESS-002 | Revoke current session | Current bearer token becomes unusable immediately |
| ACCDEL-001 | Request account deletion | Sessions/devices are revoked before local cleanup begins |
| ACCDEL-002 | Poll after session revocation | High-entropy deletion receipt authorizes status without a user JWT |
| ACCDEL-003 | Provider erasure is outstanding | State remains `provider_pending`; no false completion |
| ACCDEL-004 | Repeat same idempotency key and receipt | Same deletion operation is returned |
| ACCDEL-005 | Use a different receipt for an existing operation | 409 conflict; no second deletion operation |
| CRY-001 | Persist a canonical 32-byte account-deletion receipt | Persist only a keyed digest; receipt status remains scoped to its deletion operation |
| CRY-002 | Submit a padded, invalid-alphabet or noncanonical receipt | Uniform rejection; no deletion-state mutation |
| CRY-003 | Submit a receipt decoding to fewer or more than 32 bytes | Uniform rejection; no deletion-state mutation |
| CRY-004 | Poll with an unknown canonical receipt | Same externally visible invalid-receipt behavior; disclose no operation existence |
| CRY-005 | Reuse a receipt bound to another operation or subject | Reject cross-operation and cross-subject status access |
| CRY-006 | Perform high-volume invalid-receipt polling | Activate rate limits or adaptive throttling; telemetry contains no receipt secret |
| CRY-007 | Rotate receipt keys while receipts remain unexpired | Old receipts verify only with retained verify-only keys; new receipts use the active key |
| CRY-008 | Compromise or retire a receipt key | Emergency procedure invalidates affected credentials and emits auditable secret-free events |
| CRY-009 | Modify a cursor in transit | Fail authentication and return no page data |
| CRY-010 | Use an expired cursor or implausible issued-at timestamp | Uniform rejection and no page data |
| CRY-011 | Replay a cursor under another subject or tenant | Reject cross-subject and cross-tenant continuation |
| CRY-012 | Replay a cursor with changed filter, sort or API major | Reject query changes; do not widen the result set |
| CRY-013 | Rotate cursor keys | Accept old cursors only during configured decrypt-only overlap; issue new cursors with the active key |
| CRY-014 | Use an unknown key ID, unsupported format or malformed ciphertext | Fail closed; never fetch keys from token-controlled locations |
| CRY-015 | Replay the same cursor for the same subject and query before expiry | Preserve stable continuation without bypassing resource authorization |
| CRY-016 | Include a receipt or cursor in application or edge logs | Automated redaction checks prove raw receipt and cursor secrets are absent |
| ERR-001 | Reuse an idempotency key with a changed request body | Return 409 IDEMPOTENCY_CONFLICT, retryable=false, non-empty error.request_id, and matching X-Request-Id in the GHif compatibility profile |


## Compatibility vector details

- **COMP-001 fixture:** `fixtures/compat-unknown-response-field.json`. The known session projection remains valid while `future_optional` is unknown. The same tolerance applies recursively to response objects, but not to malformed JSON or invalid known fields. Request schemas declaring `additionalProperties: false` remain strict.
- **COMP-002 request:** `GET /v2/session` with an otherwise valid bearer token against a server that currently supports only `/v1`. Assert HTTP 400, error code `UNSUPPORTED_API_VERSION`, and `retryable:false`. Do not issue a fallback request to `/v1/session`.
- Version selection is path-only. No negotiation header, query parameter, payload property, or automatic fallback is part of this contract.
