# Remote Vault Contract

An independently versioned, provider-neutral HTTP contract for user-owned recordings and resumable uploads. The contract is designed for independent server and mobile implementations; it does not expose Ghif internals or VoxPipe processing identifiers.

## Status

**Draft: `1.0.0-draft.1`. Not a stable v1 release.** The repository is public and MIT-licensed. The normative draft, OpenAPI description, synthetic fixtures, and initial conformance cases are published here for review. A stable release requires review of identity/session lifecycle, resumable upload edge cases, retention/deletion semantics, pagination, errors, compatibility, security, and executable conformance adapters.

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

The cases are currently a language-neutral draft. Kotlin, Swift, and Go executable adapters plus a deterministic mock server are still required before claiming implementation conformance. Until then, implementations must not advertise stable v1 compatibility.

## Versioning

The draft identifier is `remote-vault`; the current document version is `1.0.0-draft.1`. Breaking changes may occur before the first stable release. Stable releases will use immutable Git tags and a documented compatibility policy.

## License

MIT. See [LICENSE](LICENSE).


## Local mock server

The in-memory mock server is a development/conformance aid, not a production service. It uses deterministic IDs and timestamps and accepts test credentials in the form `Bearer mock:<subject>`.

```sh
go run ./cmd/mock-server
```

The default listen address is `127.0.0.1:8090`. `REMOTE_VAULT_MOCK_ADDR` may override the port or select another loopback address only; the server rejects wildcard and non-loopback binds. Health check: `GET /healthz`.

Run the current Go tests with `go test ./...`. The mock intentionally does not prove stable v1 conformance; the language-neutral cases and executable Kotlin/Swift adapters remain under development.
