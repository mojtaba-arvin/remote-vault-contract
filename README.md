# Remote Vault Contract

An independently versioned, provider-neutral HTTP contract for user-owned recordings, resumable uploads and authenticated media restore. The contract is designed for independent server and mobile implementations; it does not expose Ghif internals or VoxPipe processing identifiers.

## Status

**Draft: `1.0.0-draft.7`. Not a stable v1 release.** The repository is public and MIT-licensed. The normative draft, OpenAPI description, synthetic fixtures, and cross-language conformance cases are published here for review. The Go mock server and Kotlin/Swift HTTP adapters are executable in CI. A stable release still requires production identity/storage/provider integrations, durable recovery evidence, authenticated media-download integration, and security review. COMP-001/002, REC-001, DEL-004..012 and DL-001..010 now have normative draft semantics and Go/Kotlin/Swift mock vectors; DL-011 retention-denied download is covered by the Go mock and a synthetic fixture. Deletion projection tests remain synthetic mock evidence, not provider-erasure or backup-recovery acceptance. REC-001 confirms metadata-only recordings keep `expected_size_bytes` null until upload creation; this is not production conformance evidence.

## Repository layout

- `spec/v1.md` — normative HTTP contract draft
- `openapi/v1.yaml` — OpenAPI 3.1 description
- `fixtures/` — synthetic request and response examples
- `conformance/CASES.md` — initial language-neutral conformance cases

## Ownership boundaries

- Implementations authenticate bearer credentials and derive the subject from verified claims.
- The contract does not define credential issuance or identity-provider administration.
- No Ghif database models, VoxPipe identifiers, storage keys, model outputs, or mobile-specific implementation details are part of the public contract.
- Provider erasure is not represented as complete merely because a local deletion was requested.

## Conformance

The Go deterministic mock server and Kotlin/Swift HTTP adapters run in CI against synthetic data. See `conformance/ADAPTER_MATRIX.md` for exact implemented and deferred case IDs. The in-memory mock is not production evidence; do not advertise stable v1 compatibility until all conformance, security, durability, deletion, and compatibility gates are closed.

## Versioning

The draft identifier is `remote-vault`. The canonical contract version is `openapi/v1.yaml` → `info.version`; `spec/v1.md`, this README and release/evidence records must agree with it. The `/v1` path is the API major line and is independent of the document's pre-release identifier.

The current version is `1.0.0-draft.7`, a SemVer pre-release, not a stable release. Draft revisions may contain breaking changes; consumers must pin an immutable contract commit and must not assume draft-to-draft compatibility. Normative contract changes advance the draft sequence and include migration/compatibility notes. Evidence-only or documentation-only updates do not increment the contract version.

After stable approval, publish immutable `vMAJOR.MINOR.PATCH` tags and a matching GitHub Release from the exact reviewed commit: MAJOR for incompatible contract changes, MINOR for backward-compatible capabilities, and PATCH for compatible corrections. Never move or reuse a published tag. This repository distributes a source contract and conformance suite; no language package or container publication is implied.

Compatibility is fail-closed across API majors: unknown optional response fields are ignored as specified, unsupported major versions return `400 UNSUPPORTED_API_VERSION`, and clients do not automatically fall back to another major. Any breaking draft change must identify affected consumers, exact pinned contract commits, migration steps and a compatibility window before merge. The current Ghif workflow pin and its exact draft version are recorded in `docs/security/PRODUCTION_GATE_STATUS.md`.

Stable `v1.0.0` is prohibited until umbrella Issue #12 and production gates #18–#21 pass independent acceptance and the release owner approves the immutable release commit.

## Integration adapter configuration

The Kotlin and Swift adapters accept `REMOTE_VAULT_BASE_URL`, `REMOTE_VAULT_TOKEN_A` and `REMOTE_VAULT_TOKEN_B`. When the base URL is loopback, the adapters retain their mock-token defaults for local conformance. When targeting any non-loopback host, both bearer tokens are mandatory; the adapters fail closed instead of sending mock credentials to a remote service. The full suite is mutating: it creates/revokes devices, uploads recordings and exercises account deletion. It also requires both `REMOTE_VAULT_ALLOW_MUTATING_CONFORMANCE=true` and `REMOTE_VAULT_DISPOSABLE_IDENTITIES=true` before it will target a non-loopback host.

Run these adapters only against a disposable integration deployment with two isolated synthetic test identities. They create devices and recordings and are not safe to run against production user data. Supply bearer tokens through your CI secret manager; never put tokens in source control, fixtures or command history.

Kotlin:
```sh
kotlinc adapters/kotlin/Conformance.kt -include-runtime -d /tmp/remote-vault-kotlin.jar
REMOTE_VAULT_BASE_URL=https://vault-integration.example REMOTE_VAULT_TOKEN_A="$REMOTE_VAULT_TOKEN_A" REMOTE_VAULT_TOKEN_B="$REMOTE_VAULT_TOKEN_B" java -jar /tmp/remote-vault-kotlin.jar
```

Swift:
```sh
swiftc -parse-as-library adapters/swift/Conformance.swift -o /tmp/remote-vault-swift
REMOTE_VAULT_BASE_URL=https://vault-integration.example REMOTE_VAULT_TOKEN_A="$REMOTE_VAULT_TOKEN_A" REMOTE_VAULT_TOKEN_B="$REMOTE_VAULT_TOKEN_B" /tmp/remote-vault-swift
```

## Session-only live conformance

Both adapters support `REMOTE_VAULT_SESSION_ONLY=true` to run only AUTH-001 and SESS-001/002. This mode revokes the tested session at the end; non-loopback runs therefore require the same explicit mutating-conformance and disposable-identity flags. Use `DeviceListOnly` for read-only live device-list verification.

For a Ghif integration deployment, set `REMOTE_VAULT_BASE_URL` to the URL ending in `/remote-vault`, and provide two access tokens belonging to separate disposable synthetic identities through `REMOTE_VAULT_SESSION_TOKEN_A` and `REMOTE_VAULT_SESSION_TOKEN_B`. The test verifies unauthenticated rejection, both session projections, distinct session IDs, revocation of session A, and continued access for session B. **It revokes session A**, so never use production credentials or real user accounts.

Kotlin:
```sh
REMOTE_VAULT_BASE_URL=https://ghif-integration.example/remote-vault \
REMOTE_VAULT_SESSION_ONLY=true \
REMOTE_VAULT_ALLOW_MUTATING_CONFORMANCE=true \
REMOTE_VAULT_DISPOSABLE_IDENTITIES=true \
REMOTE_VAULT_SESSION_TOKEN_A="$REMOTE_VAULT_SESSION_TOKEN_A" \
REMOTE_VAULT_SESSION_TOKEN_B="$REMOTE_VAULT_SESSION_TOKEN_B" \
java -jar /tmp/remote-vault-kotlin.jar
```

Swift:
```sh
REMOTE_VAULT_BASE_URL=https://ghif-integration.example/remote-vault \
REMOTE_VAULT_SESSION_ONLY=true \
REMOTE_VAULT_ALLOW_MUTATING_CONFORMANCE=true \
REMOTE_VAULT_DISPOSABLE_IDENTITIES=true \
REMOTE_VAULT_SESSION_TOKEN_A="$REMOTE_VAULT_SESSION_TOKEN_A" \
REMOTE_VAULT_SESSION_TOKEN_B="$REMOTE_VAULT_SESSION_TOKEN_B" \
/tmp/remote-vault-swift
```

CI runs this mode against the deterministic mock server. Latest exact-source Ghif live conformance ran on PR [#533](https://github.com/mojtaba-arvin/ghif/pull/533) exact head `8d8de3183a07ed2e02e05fcbdaa2e76819d9ce3a`, merged at `ca3bac746fd28566b8c4ec94a9407994fe6f8423`; current Ghif `main` is `4e357bbd14e078179d88753333e6952084e2f56d`, with only README/roadmap documentation changes after that merge. Live Kotlin/Swift adapter run [#51936395730](https://github.com/mojtaba-arvin/ghif/actions/runs/51936395730) passed the 50 base applicable cases in each language plus ERR-001, the applicable CRY adapter vectors and CRY-016 application-log redaction canaries, using disposable PostgreSQL/MinIO and synthetic identities. Separate exact-head identity [#51936395739](https://github.com/mojtaba-arvin/ghif/actions/runs/51936395739) passed IDN-001..014; receipt/cursor [#51936395724](https://github.com/mojtaba-arvin/ghif/actions/runs/51936395724) passed CRY-001..016; local product E2E [#51936395740](https://github.com/mojtaba-arvin/ghif/actions/runs/51936395740) and aggregate Go/race/Compose/container/docs/policy [#51936395784](https://github.com/mojtaba-arvin/ghif/actions/runs/51936395784) also passed. These are disposable exact-head results, not production acceptance or stable-v1 approval.

The public vectors still require the target implementation to expose the contract routes and semantics. Current Ghif route differences are tracked in [the compatibility map](docs/integrations/GHIF_COMPATIBILITY.md) and implementation work in [Ghif #99](https://github.com/mojtaba-arvin/ghif/issues/99).

## License

MIT. See [LICENSE](LICENSE).


## Local mock server

The in-memory mock server is a development/conformance aid, not a production service. It uses deterministic IDs and timestamps and accepts test credentials in the form `Bearer mock:<subject>`; the mock-only device-bound session vector uses `Bearer mock:<subject>:<device_id>`.

```sh
go run ./cmd/mock-server
```

The default listen address is `127.0.0.1:8090`. `REMOTE_VAULT_MOCK_ADDR` may override the port or select another loopback address only; the server rejects wildcard and non-loopback binds. Health check: `GET /healthz`.

Run the current Go tests with `go test ./...`. The mock intentionally does not prove stable v1 conformance. The executable adapter matrix distinguishes tested mock behavior from deferred production-only and compatibility cases.

## Main branch governance

Pull requests to `main` must pass the complete [main branch governance contract](docs/architecture/main-branch-governance.md): `governance`, `contract`, `kotlin-adapter`, and `swift-adapter`. The aggregate governance check does not replace contract or adapter validation. The live `main-governance` ruleset is authoritative and must retain strict checks with no bypass.
