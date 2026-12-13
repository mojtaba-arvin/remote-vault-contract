# Changelog

## Unreleased

- Reconciled production-security evidence with Ghif current main `cfe532518777baba6dd9bd396d771b87ea42ca51`, including merged distributed receipt-abuse controls from PR #252.
- Clarified the distinction between current implementation head, exact PR-head disposable test evidence, and the older source-audit pin.
- Documented the canonical contract version source, SemVer draft/stable policy, consumer pinning, and migration requirements.
- No normative API, OpenAPI, schema, fixture, conformance-vector, or adapter behavior changed. Contract version remains `1.0.0-draft.7`; no consumer migration is required.
- Evidence-sync PR #134 was squash-merged as `a2812e2621f3bd052258d09275f3dfd83eb7be07`; no stable release or version increment was created.
