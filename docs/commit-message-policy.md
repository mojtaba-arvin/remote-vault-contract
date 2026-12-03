# Commit and Branch Naming Policy

This is the canonical source of truth for commit subjects and topic branch names in this repository. Contributor instructions and automation must link here rather than maintain competing rule lists.

## Commit subjects

Use Conventional Commits:

```text
<type>(<optional-scope>)<optional-breaking-marker>: <short description>
```

- Allowed types: `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `ci`, `build`, `chore`, `revert`, `ops`, and `security`.
- Scope is optional. When present, use lowercase kebab-case.
- Keep the header at 100 characters or fewer.
- Use a specific, action-oriented summary; lowercase wording is preferred. Imperative quality and whether a change is meaningful remain editorial review responsibilities.
- Do not end the header with a period. Avoid vague subjects such as `updates`, `work`, `misc`, `fix stuff`, and `WIP`.
- Use `!` immediately before the colon for a breaking change and include a non-empty `BREAKING CHANGE:` footer describing incompatibility and migration impact.
- Put explanatory details and trailers in the body/footer, not in the header.

Examples:

```text
feat(api): add version negotiation
fix(schema): reject malformed contract versions
docs(governance): define branch naming rules
test(conformance): cover provider error responses
security(auth): reject unsigned capability tokens
ops(release): document compatibility publication
feat(api)!: remove the legacy response field

BREAKING CHANGE: clients must use the replacement field
```

The validator checks deterministic syntax, type, scope, length, punctuation, and breaking-footer structure. It does not claim to prove imperative mood or semantic quality.

## Topic branches

Use a real Issue number and a short lowercase kebab-case slug:

```text
work/<issue>-<slug>
```

Use a semantic prefix only when the repository later establishes a specific requirement for it; the shared fallback is `work/`. Valid semantic prefixes, when explicitly required, are `feat/`, `fix/`, `test/`, `docs/`, `refactor/`, `perf/`, `ci/`, `build/`, `chore/`, `audit/`, and `quality/`, followed by `<issue>-<slug>`.

Examples: `work/12-versioned-contract`, `docs/13-provider-conformance-guide`.

Do not use `agent/`, `cmd/`, opaque session suffixes, or automation identity in public branch names. Track command/session identity in PR metadata and permitted commit metadata instead. Do not invent an Issue number or use a command/session ID in its place.

The default branch is not a work branch. Existing public or shared history is not rewritten to retrofit this policy.

## Enforcement boundaries

- `scripts/check-commit-message.sh` is the deterministic validator used by the local hook and PR CI.
- `scripts/check-branch-name.sh` validates topic branch names.
- `scripts/install-git-hooks.sh` configures the repository-local `.githooks` directory.
- The PR workflow validates the PR title and every commit subject using paginated GitHub API enumeration, and validates the head branch name.
- CI is not a merge restriction unless the corresponding aggregate check is explicitly required by GitHub branch protection or rulesets. The current protection state must be verified separately.

The existing initial commit predates this policy and is retained as historical legacy; this policy applies prospectively.
