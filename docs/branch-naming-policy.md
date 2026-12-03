# Branch Naming Policy

This document defines the only permitted human-authored branch naming contract for this repository.

## Canonical pattern

The full branch name must match:

\`\`\`regex
^(main|(feat|fix|test|docs|refactor|perf|ci|build|chore|audit|quality)/issue-[0-9]+-[a-z0-9]+(-[a-z0-9]+)*)$
\`\`\`

Allowed prefixes are exactly:

- \`feat\`
- \`fix\`
- \`test\`
- \`docs\`
- \`refactor\`
- \`perf\`
- \`ci\`
- \`build\`
- \`chore\`
- \`audit\`
- \`quality\`

The only exception is the exact default branch name \`main\`. The repository default branch must remain \`main\`.

## Issue and slug requirements

- Create or reuse a real, relevant Issue in this repository before creating a human-authored task branch.
- The branch must contain the literal \`issue-\` marker followed by the Issue number.
- Use a concise lowercase ASCII kebab-case slug that describes the work.
- Do not use uppercase, underscores, whitespace, empty segments, repeated separators, extra path segments, or trailing separators.
- Do not include agent names, command IDs, session IDs, dates, or opaque automation identifiers.
- Do not add \`work/\`, \`agent/\`, \`release/\`, \`hotfix/\`, or any other prefix outside the exact allowlist.

## Examples

Valid:

\`\`\`text
main
feat/issue-123-add-version-negotiation
fix/issue-124-reject-invalid-signatures
test/issue-125-cover-provider-timeouts
docs/issue-126-update-contributor-guide
chore/issue-127-refresh-ci-cache
audit/issue-128-review-compatibility
quality/issue-129-improve-contract-linting
\`\`\`

Invalid:

\`\`\`text
work/123-add-version-negotiation
feat/123-add-version-negotiation
feat/issue-add-version-negotiation
feature/issue-123-add-version-negotiation
agent/issue-123-add-version-negotiation
feat/issue-123-Add-Version
feat/issue-123_bad-slug
feat/issue-123-add-version/extra
\`\`\`

## Validation and enforcement boundary

Run locally:

\`\`\`bash
bash scripts/check-branch-name.sh docs/issue-126-update-contributor-guide
\`\`\`

The \`branch-name-policy\` GitHub Actions job validates the actual PR head branch name. This is a PR-time gate after a branch and PR exist; it does not prevent arbitrary Git refs from being created. The validator itself has no bot exception. If this repository later uses GitHub-generated bot branches, any CI exemption must be narrow, explicitly documented, and must not broaden the human branch regex.

## Legacy transition

The policy applies immediately to all newly created human-authored branches and PR heads. Existing nonconforming branches are inventoried as legacy; they are not valid naming alternatives.

- Preserve open-PR branches during rollout. Do not silently rename or delete them.
- A legacy open PR may be migrated only through a controlled replacement PR that preserves the exact commit history and records the old/new PR relationship. Verify the replacement before closing the old PR.
- Do not rewrite commits, force-push, or delete unique work.
- Historical branches without open PRs remain preserved unless a separate safe cleanup is authorized.
- Never claim repository-wide compliance while a human-authored open PR head remains nonconforming.

This document is the single source of truth. The validator and tests must implement this exact contract; other guidance must link here rather than maintain alternate prefix lists.
