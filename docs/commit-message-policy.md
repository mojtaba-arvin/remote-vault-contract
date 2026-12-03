# Commit Message Policy

This repository uses a small Conventional Commits profile. This policy applies prospectively; historical merged messages are not rewritten.

## Header

```text
<type>(<optional-scope>)<optional-breaking-marker>: <imperative summary>
```

- Allowed types: `feat`, `fix`, `test`, `refactor`, `docs`, `chore`, `ci`, `perf`, `build`, and `revert`.
- Scope is optional. When present, it must be lowercase kebab-case.
- Keep the header at 72 characters or fewer.
- Use a concise, specific, action-oriented summary; imperative wording is reviewed editorially.
- Do not end the header with a period.
- Avoid vague subjects such as `updates`, `work`, `misc`, `fix stuff`, and `WIP`.
- Use `!` before the colon for a breaking change and include a non-empty `BREAKING CHANGE:` footer explaining incompatibility and migration impact.

Examples:

```text
feat(api): add version negotiation
fix(schema): reject malformed contract versions
docs(governance): define branch naming rules
test(conformance): cover provider error responses
ci(workflows): validate pull request metadata
build(sdk): publish generated client package
chore(git): document local hook setup
revert(api): restore the previous response field
feat(api)!: remove the legacy response field

BREAKING CHANGE: clients must use the replacement field
```

The validator checks deterministic syntax, type, scope, length, punctuation, and breaking-footer structure. It cannot reliably prove imperative mood or semantic quality; those remain contributor/reviewer responsibilities.

## Command attribution

When a real commands Command ID is explicitly supplied and the suffix fits within the 72-character limit, append ` [CMD-<id>]` to the subject. If the ID is unavailable, do not invent one; record available command/session provenance in the pull-request body's Internal trace section instead. Add `Cmd-Id`, `Cmd-Session`, `Cmd-Revision`, and `Cmd-Tracking-Issue` trailers only when the target policy permits them and the exact values are known.

## Local validation

Install the repository's local hook:

```bash
bash scripts/install-git-hooks.sh
```

Run the policy tests:

```bash
bash tests/test-governance.sh
```

The hook is advisory and can be bypassed or omitted. PR CI validates the PR title and every commit subject; merge protection is only established when the aggregate check is required by GitHub branch protection/rulesets.

## Historical messages

Do not rewrite merged/default-branch history or shared commits to retrofit this policy. Existing historical messages are retained; all new commit subjects and applicable squash PR titles must comply.
