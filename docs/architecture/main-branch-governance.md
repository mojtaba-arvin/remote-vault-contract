# Main branch governance

The protected default branch is `main`. Repository-level ruleset `main-governance` (ID `28694160`) is the authoritative pull-request gate. It must remain strict and must not grant bypass actors.

## Required status checks

Every pull request targeting `main` must pass all four independently reported status contexts:

- `governance` — aggregate policy gate, including commit-message audit, branch-name policy, and governance tests.
- `contract` — Go contract/mock tests, manifest and fixture validation, OpenAPI parsing and linting.
- `kotlin-adapter` — Kotlin adapter compilation and mock conformance.
- `swift-adapter` — Swift adapter compilation and mock conformance.

The aggregate `governance` check does not replace the three `contract checks` jobs. Requiring only `governance` permits a merge before contract and adapter validation has completed.

## Change control and verification

- Preserve the ruleset's existing target-branch, pull-request, strict-status, and no-bypass settings when updating required checks.
- Do not use a protection bypass, direct push to `main`, or immediate merge as a fallback.
- Enable per-PR Auto-merge only after the PR exists; GitHub must continue enforcing all required checks.
- Verify the live ruleset after every administrative change and confirm the exact four status contexts are present.
- A successful run on `main` after merge is post-merge evidence; it does not replace the exact PR-head checks.

## Scope boundary

This policy governs repository merge integrity only. It does not change the normative Remote Vault API, the `1.0.0-draft.7` contract version, or the independent production acceptance requirements in Issues #18–#21 and umbrella Issue #12. Passing these checks is not Stable v1 or production approval.

## Check-context compatibility

The four context names are part of the repository's merge-gate contract. Renaming a workflow job must update the active `main-governance` ruleset and this document in the same reviewed change; never leave the ruleset pointing at a retired context or replace the four explicit contexts with the aggregate check alone.
