# Provider erasure, backup retention and incident operations profile

**Status:** normative proposal for production deployments. The in-memory mock has no provider adapter, backup platform or operational worker and cannot satisfy this profile. Release gate: #21 under umbrella #12.

## 1. Deletion is a distributed lifecycle

A deletion request is not proof of erasure. Production implementations MUST track local object copies, provider copies, replicas, backups and legal-hold/mandatory-retention exceptions as distinct obligations.

The public status MUST remain truthful when any obligation is outstanding. It MUST NOT report completed because an API request was accepted, a queue message was sent, a live object was deleted, or a provider returned an asynchronous acknowledgement.

The aggregate AccountDeletionStatus summary state follows this precedence:

1. local_cleanup_pending when local cleanup remains;
2. provider_pending when provider erasure remains;
3. backup_retention_pending when backup copies remain;
4. retention_exception when an approved legal hold or mandatory-retention exception remains;
5. completed only when all required copies are absent and no exception remains.

Because categories may coexist, the response MUST expose separate non-negative aggregate counts for local cleanup, provider erasure, backup retention and retention exceptions. A summary state MUST NOT hide a non-zero count. The draft OpenAPI schema has been extended with backup_retention_pending and retention_exception states and aggregate counters; consuming implementations must adopt and test these semantics.

## 2. Provider adapter contract

Each provider adapter MUST document:

- Provider identity and adapter version.
- What constitutes a deletion request, accepted acknowledgement and verified erasure.
- Whether deletion is synchronous or asynchronous and how status is polled.
- Idempotency key and retry semantics.
- Rate limits, timeout behavior, transient/permanent error classification and backoff.
- Provider-side retention, legal exceptions, replicas and backup behavior.
- Evidence available to prove completion without exposing provider credentials or user identifiers.

Provider adapters MUST use least-privilege credentials, store them in a managed secret service and redact them from logs/traces. A provider outage MUST leave deletion pending; it MUST NOT be converted to success. Retries MUST be bounded and observable, with dead-letter/manual recovery paths for exhausted attempts.

## 3. Backup and restore policy

The deployment MUST identify backup types (snapshots, replicas, archives, point-in-time recovery), retention periods, immutability, geographic copies and restore procedures.

- A live-object delete MUST NOT be counted as backup erasure.
- Backup expiry MUST be driven by a documented retention schedule and verifiable expiration evidence.
- Restore procedures MUST reapply deletion tombstones and retention state before serving traffic or exposing restored objects.
- A backup restore MUST NOT resurrect content whose deletion/retention obligation was already completed.
- Legal holds MUST be explicit, scoped, authorized, auditable and periodically reviewed. They MUST NOT silently become indefinite.
- When a hold expires or is released, remaining erasure MUST be durably scheduled and verified.
- If a provider/backup system cannot erase an immutable copy immediately, status MUST expose the approved exception and expected review/expiry without claiming completion.

Retention policy MUST define the minimum tombstone/audit data retained after content erasure and why it is necessary. Tombstones MUST not contain the erased content or unnecessary personal data.

## 4. Operational security

The service MUST define per-tenant and global limits for deletion requests, provider polling, upload concurrency and outstanding cleanup work. It MUST prevent one tenant or failing provider from exhausting worker capacity for all tenants.

Logs and traces MUST exclude bearer tokens, deletion receipts, raw recording content, object keys, provider credentials and unnecessary personal data. Security events SHOULD include request/correlation ID, operation category, outcome and timestamps only.

Operational dashboards and alerts MUST cover:

- Age and count of local cleanup, provider erasure and backup retention queues.
- Retry rates, exhausted retries, dead-letter items and provider outages.
- Retention exceptions and legal holds approaching review/expiry.
- Restore events and tombstone-reapplication failures.
- Key/credential rotation deadlines and suspected compromise.
- Quota/rate-limit abuse and anomalous deletion polling.

Alerts MUST have an actionable runbook and an accountable operational owner.

## 5. Incident playbooks

### Provider credential compromise
1. Revoke/rotate the affected credential at the provider.
2. Disable or constrain the affected adapter while preserving durable deletion jobs.
3. Review access/audit events for the compromise window.
4. Reconcile all in-flight operations with the provider.
5. Resume with least-privilege credentials and record exact adapter/configuration versions.

### Provider outage or deletion backlog
1. Keep affected operations pending and expose accurate aggregate counts.
2. Apply bounded backoff and provider-specific rate limits.
3. Alert when age/count thresholds are crossed.
4. Reconcile acknowledgements after recovery; never assume a timed-out request failed or succeeded.
5. Escalate dead-letter items with a documented manual recovery path.

### Backup restore or accidental resurrection
1. Stop serving restored objects until deletion tombstones are reapplied.
2. Reconcile restored object inventory against durable deletion records.
3. Remove resurrected copies and verify absence.
4. Record evidence and identify the restore procedure gap before resuming service.

### Suspected data exposure
1. Preserve security evidence without copying raw user recordings or secrets into tickets/logs.
2. Contain compromised identities, credentials or provider integrations.
3. Determine affected data categories and tenants using minimized metadata.
4. Follow the deployment's notification/legal process.
5. Rotate affected keys, remediate the boundary and conduct a post-incident review.

### Signing/receipt/cursor key compromise
Follow the key lifecycle procedures in IDENTITY_PROFILE.md and RECEIPT_CURSOR_PROFILE.md. Revoke affected keys, bound token/cursor/receipt exposure, preserve required deletion status access through a documented recovery process, and record the affected key IDs (never key material).

## 6. Required tests and evidence

The mock-only projection vectors in `fixtures/deletion-retention-state-vectors.json` encode the state precedence and aggregate obligation counts. The contract manifest validator checks the actual fixture for precedence consistency; this is fixture validation only and is not provider or backup erasure evidence.

Run these against the actual provider/backup adapters and deployment:

- Provider deletion request accepted but status remains pending until verified.
- Duplicate provider deletion request is idempotent.
- Provider timeout after remote success reconciles without duplicate side effects.
- Provider outage does not mark deletion completed.
- Backup copy remains pending until expiry/verified erasure.
- Legal hold remains visible and cannot be bypassed by a normal delete request.
- Hold release schedules and verifies erasure.
- Backup restore reapplies tombstones before serving requests.
- Provider credentials are least-privilege and absent from logs/artifacts.
- Cleanup queue backlog, dead-letter and manual recovery alerts are exercised.
- Incident drills demonstrate credential rotation and provider outage recovery.

Each evidence record MUST include adapter/provider version, deployment configuration version, exact API and worker commits, test run ID, timestamps and aggregate outcome. Evidence MUST use synthetic data and test-only credentials.

## 7. Acceptance boundary

This profile defines contract and operational expectations; it does not implement a provider adapter, backup system or incident response team. Issue #21 remains open until named owners, supported provider/backup profiles, tested runbooks and exact deployment evidence exist. Issue #12 remains the stable-v1 umbrella gate.
