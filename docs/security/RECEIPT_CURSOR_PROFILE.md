# Production deletion-receipt and pagination-cursor security profile

**Status:** normative proposal for production implementations; the in-memory mock does not implement or prove this profile. Release gate: #20 under umbrella #12.

## 1. Key separation and configuration

A deployment MUST use cryptographically secure randomness and independent key material for:

- Deletion-receipt lookup HMAC.
- Cursor authenticated encryption or integrity protection.
- Token/JWKS trust and any other application cryptographic purpose.

Keys MUST be generated and stored in a managed secret/key service, not in source control, fixtures, images, database rows or logs. Each key MUST have a stable non-secret key identifier and lifecycle state (active, decrypt/verify-only, retired, compromised). Key identifiers are selectors within a fixed configured key ring; they MUST NOT select arbitrary algorithms or external key locations.

Use separate keys per environment and preferably per deployment trust boundary. Access to key material MUST be least-privilege and audited. Rotation, emergency revocation, backup/recovery and destruction procedures MUST be documented and tested.

## 2. Deletion receipt format and storage

The API contract uses a client-generated 256-bit deletion receipt encoded as canonical unpadded base64url. A production implementation MUST:

- Decode strictly and require exactly 32 bytes.
- Reject padding, non-base64url characters, alternate/non-canonical encodings and incorrect lengths.
- Treat the decoded value as a bearer secret; it grants access only to the associated deletion status operation.
- Never store or log the raw receipt, including in traces, analytics, exception messages, support exports or audit events.
- Store a keyed digest such as HMAC-SHA-256 over a domain-separated, versioned input. An unkeyed SHA-256 digest is not the production profile.
- Persist the digest key version with the deletion operation and compare candidate digests in constant time.
- Bind receipt lookup to one deletion operation and its owning subject/operation context; receipt use MUST NOT authorize general API access.
- Apply request-size limits and uniform error responses so malformed and unknown receipts do not disclose whether an operation exists.

Example conceptual derivation (not a wire format):

`HMAC-SHA-256(receipt_key_vN, "remote-vault/deletion-receipt/v1" || 0x00 || receipt_bytes)`

The domain label and key version prevent accidental cross-purpose use. Deployments MUST NOT reuse the receipt key for cursor encryption, JWT signing, password hashing or unrelated MACs.

The receipt is a high-entropy secret, not a password. It MUST be generated with a cryptographically secure random number generator; user-chosen or timestamp-derived values are forbidden.

## 3. Receipt key rotation and compromise

- New receipts MUST use the active key version.
- Existing receipts MUST remain verifiable during the declared retention period using the version recorded with the stored digest.
- During planned rotation, old keys MAY remain verify-only until all associated receipts expire or are safely re-keyed using a protocol that does not require storing raw receipts.
- Because raw receipts are not stored, re-keying old HMAC digests is generally impossible; deployments MUST retain the old verification key for the required receipt lifetime or explicitly invalidate the associated receipt with a documented recovery path.
- Compromised keys MUST be disabled according to an incident runbook. The deployment MUST identify which receipts/cursors are affected and how users can recover status without weakening authorization.
- Key destruction MUST account for backups, replicas and disaster-recovery copies.

## 4. Receipt polling and abuse controls

Receipt status is a narrowly scoped unauthenticated endpoint because account sessions may already have been revoked. It MUST have stronger abuse controls than ordinary authenticated reads:

- Apply per-IP, per-network and global rate limits, with additional adaptive throttling for repeated failures.
- Bound request body/header size and processing cost before cryptographic work.
- Use constant-time digest comparison and avoid distinguishable responses for malformed, unknown, expired or cross-context receipts.
- Do not reveal deletion IDs, subject IDs, recording IDs, counts or provider references to an invalid receipt.
- Do not allow receipt polling to mutate deletion state or trigger unbounded provider calls.
- Record security telemetry with request ID, coarse outcome and abuse signals only; never record receipt bytes or derived digest values.
- Alert on distributed guessing, unusual polling volume and repeated invalid receipts.
- Define retention for rate-limit counters and security telemetry.

A valid receipt MAY poll only its associated deletion status. It MUST NOT be accepted as a bearer API access token or as proof of tenant membership.

## 5. Cursor protection

Pagination cursors are opaque continuation tokens, not authorization credentials. A production cursor MUST be bound to:

- The authenticated subject and tenant context (when multi-tenant).
- The canonical query/filter/sort parameters and API major version.
- The stable ordering and last-seen position needed to continue without duplicates or omissions.
- An explicit issued-at and expiry time.
- A key version and format version.

Where cursor contents could reveal identifiers, offsets or query information, deployments SHOULD use authenticated encryption (AEAD) so both confidentiality and integrity are protected. A deployment that chooses integrity-only protection MUST document why cursor contents are non-sensitive and why disclosure does not create privacy or enumeration risk.

Use a standard, maintained AEAD construction such as AES-GCM or ChaCha20-Poly1305 with unique nonces and strict key/nonce handling. The algorithm is deployment configuration, not token-controlled input. The cursor MUST include a format/key identifier, nonce and ciphertext/tag in a canonical bounded encoding. It MUST NOT contain access tokens, receipts, object keys or personal data.

On every cursor request, the server MUST:

1. Enforce a strict maximum encoded length and canonical decoding.
2. Select a key only from the configured cursor key ring.
3. Authenticate/decrypt before interpreting cursor fields.
4. Check format version, issued-at, expiry and maximum lifetime.
5. Compare the embedded subject/tenant and canonical filter/sort hash with the current request.
6. Reject altered, expired, wrong-subject, wrong-tenant, wrong-filter and unsupported-major cursors with a stable non-enumerating invalid-cursor response.
7. Re-apply normal authorization to every returned resource; a cursor never bypasses resource authorization.

A cursor MUST NOT be accepted for a different subject or filter. A client MUST treat it as opaque and MUST NOT edit, decode, persist indefinitely or synthesize it.

## 6. Cursor replay and key rotation

Cursors are read continuation state and MAY be replayed by the same subject for the same query until expiry unless a deployment explicitly chooses one-time cursors. Replays MUST NOT widen access or change the filter. If one-time cursors are used, the server MUST document retry behavior for lost responses and maintain durable replay state.

During planned rotation, the active key encrypts new cursors; previous keys remain decrypt-only until all cursors they issued have expired plus allowed clock skew. Unknown/retired key IDs fail closed. Emergency key compromise MUST invalidate affected cursors and be observable without disclosing key material.

## 7. Required conformance vectors

Run these against the production cryptographic implementation and attach exact deployment/configuration and commit evidence. The machine-readable scenario manifest is [`fixtures/receipt-cursor-vectors.json`](../../fixtures/receipt-cursor-vectors.json); its validator enforces the exact CRY-001..016 set and expected outcome classes. Implementation runs must use the [CRY execution-report schema](CRY_EXECUTION_REPORT.schema.json), which requires per-vector pass/fail/skipped/not-run states, exact source and contract SHAs, workflow-run URL, immutable image digests, disposable synthetic identities, reconciled counts, and a permanent `production_acceptance: not-established` boundary. The contract repository validates the report format; it does not manufacture implementation results. It contains scenario metadata only, not receipt bytes or key material, and is explicitly `specification-only` until a production implementation runner supplies evidence.

| Vector | Input condition | Required result |
|---|---|---|
| CRY-001 | Canonical 32-byte receipt | Stored lookup value is keyed digest only; status access is limited to the associated operation |
| CRY-002 | Receipt contains padding, invalid alphabet or non-canonical encoding | Reject uniformly; no state mutation |
| CRY-003 | Receipt decodes to fewer/more than 32 bytes | Reject uniformly; no state mutation |
| CRY-004 | Wrong receipt | Same externally visible invalid-receipt behavior; no existence disclosure |
| CRY-005 | Receipt from another deletion operation/subject context | Reject; no cross-operation or cross-subject status |
| CRY-006 | High-volume invalid receipt polling | Rate limits/throttling activate; telemetry contains no receipt secret |
| CRY-007 | Receipt key rotates while old receipts remain valid | Old receipts validate only under retained verify key; new receipts use active key |
| CRY-008 | Receipt key is compromised/retired | Emergency procedure invalidates affected credentials and emits auditable events |
| CRY-009 | Cursor modified in transit | Authentication fails; no page data returned |
| CRY-010 | Cursor expired or issued-at is implausible | Reject uniformly; no page data returned |
| CRY-011 | Cursor replayed by another subject or tenant | Reject; no cross-tenant data |
| CRY-012 | Cursor replayed with changed filter/sort/API major | Reject; no query widening |
| CRY-013 | Cursor key rotates | Old cursor accepted only during configured decrypt-only overlap; new cursor uses active key |
| CRY-014 | Unknown key ID, unsupported format or malformed ciphertext | Fail closed; no key fetch from token-controlled location |
| CRY-015 | Cursor replayed by same subject with same query before expiry | Stable continuation semantics; no authorization bypass |
| CRY-016 | Receipt or cursor appears in application/edge logs | Automated redaction test proves secret is absent |

## 8. Required operational evidence

Record key owner, key service, key IDs (never key material), activation/retirement times, rotation overlap, maximum cursor lifetime, receipt retention, rate-limit policy, monitoring and incident procedures. Attach test run IDs and exact commit SHAs for all vectors. Perform planned rotation and emergency compromise drills.

All fixtures MUST use synthetic receipts, test-only keys and synthetic subjects. No real receipt, production key or user data may appear in source, CI logs or artifacts.

## 9. Acceptance boundary

This document defines the contract-side profile and expected vectors. It does not implement production key management, receipt storage, cursor encryption or rate limiting. Issue #20 remains open until the vectors pass against production implementations and key lifecycle/abuse controls are operationally evidenced. Issue #12 remains the stable-v1 umbrella gate.
