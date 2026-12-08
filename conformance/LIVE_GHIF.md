# Live Ghif adapter conformance

The Kotlin and Swift conformance adapters support a live Ghif HTTP target in addition to the deterministic mock server.

Use only a disposable local Ghif instance backed by disposable PostgreSQL and MinIO data. Never point this mutating suite at production or a shared tenant.

Required environment:

```sh
REMOTE_VAULT_BASE_URL=http://127.0.0.1:8080/remote-vault
REMOTE_VAULT_LIVE_SERVER=true
REMOTE_VAULT_TOKEN_A=<ephemeral bearer for disposable subject A>
REMOTE_VAULT_TOKEN_B=<ephemeral bearer for disposable subject B>
REMOTE_VAULT_ALLOW_MUTATING_CONFORMANCE=true
REMOTE_VAULT_DISPOSABLE_IDENTITIES=true
```

The live mode rejects non-loopback targets and refuses fallback mock tokens. Ghif mounts the versioned Remote Vault API under `/remote-vault`, so the base URL must include that prefix; the adapters append `/v1/...` to it. It runs the real identity/device, recording metadata, cursor/pagination, upload/finalize, download/range/digest, recording deletion, and receipt-authorized account deletion operations against the supplied HTTP server.

The mock-only controls are intentionally skipped in live mode: synthetic redirect injection, synthetic deletion-state projection, and clock manipulation. Those remain covered by the deterministic contract/mock suite and Ghif's PostgreSQL/MinIO expiry/restart integration tests. Live account deletion accepts only a pending state (`provider_pending`, `backup_retention_pending`, or `retention_exception`); `completed` is never accepted merely because a provider opt-out was requested or backup inventory is unknown.

The suite requires the two tokens to belong to isolated disposable subjects and does not print bearer values. Use fresh users/devices and destroy the disposable database/bucket after the run. The current live mode is a client runner; it does not provision tokens or a server by itself.
