# Contract versioning and release policy

## Version identity

- Canonical source: `openapi/v1.yaml`, field `info.version`.
- Normative companion: `spec/v1.md`; repository-facing copy: `README.md`.
- The first path segment (`/v1`) identifies the API major line. It is not the document pre-release identifier.
- Current version: `1.0.0-draft.7`. This is a SemVer pre-release and carries no stable-v1 compatibility promise.

## Draft progression

Before the first stable release, use `1.0.0-draft.N` and increment N only when normative contract behavior, OpenAPI schemas/operations, fixtures, or conformance expectations change. Record breaking changes and consumer migration steps in the changelog and compatibility map. Evidence-only refreshes and non-normative documentation corrections do not increment the contract version.

Draft consumers MUST pin the exact contract commit as well as record the version. A moving branch name is not a reproducible contract dependency.

## Stable SemVer

After all production gates pass, use immutable Git tags `vMAJOR.MINOR.PATCH` and a matching GitHub Release, both bound to the exact reviewed source commit.

- MAJOR: incompatible routes, schemas, required fields, authorization semantics, state transitions, or other normative behavior.
- MINOR: backward-compatible operations or optional capabilities.
- PATCH: backward-compatible corrections that do not alter established consumer obligations.

Never move, delete-and-recreate, or reuse a published tag. Correct an erroneous release with a new version and explicit supersession notes.

## Compatibility and migration

- `/v1` remains the API major path. Unsupported major versions fail closed with `400 UNSUPPORTED_API_VERSION`; clients MUST NOT silently fall back.
- Unknown optional response fields are ignored as specified by the normative contract.
- Any breaking draft change must identify every affected consumer, old/new contract SHA, data/configuration/API impact, migration sequence, rollback boundary and compatibility window before merge.
- Consumers record their product version independently from the Remote Vault contract version. A consumer's implementation release does not implicitly upgrade its contract pin.
- The current Ghif live-conformance workflow pins `6b92b8f024851b3b2f21fc0b773b1a1f25ec6af6` at `1.0.0-draft.7`. Contract main at the start of this evidence sync `f85f7e4f68b06c2f7be650a2b17c3de7fcd473dc` differed from that pin only in the evidence ledger and adapter matrix; the normative OpenAPI/spec/fixtures/adapters are unchanged. This evidence-only change requires no consumer migration.

## Publication and approval

This repository publishes the contract source and conformance suite. Its release surface is the immutable Git tag and matching GitHub Release; package registries and container registries are not applicable unless a future distributable is explicitly introduced.

Stable release requires all of the following:

1. Contract security gates #18–#21 independently accepted with exact source, contract, configuration, image and run provenance.
2. All Critical/High findings in `SECURITY_REVIEW.md` resolved or explicitly accepted by the release authority.
3. Production conformance, provider erasure, backup expiry and recovery claims supported by their own evidence; mocks, disposable CI and image publication are not substitutes.
4. Changelog, compatibility and migration notes reviewed against the exact release commit.
5. Explicit release-owner approval before creating the immutable tag and GitHub Release.

Until then, retain the draft version and do not publish a stable tag or release.
