# Contributing

Before creating a branch or opening a pull request, read:

- [Branch Naming Policy](docs/branch-naming-policy.md)
- [Commit Message Policy](docs/commit-message-policy.md)

Every human-authored task branch must match the exact issue-linked format:

\`\`\`text
<feat|fix|test|docs|refactor|perf|ci|build|chore|audit|quality>/issue-<number>-<lowercase-kebab-slug>
\`\`\`

Create or reuse a real Issue first, then validate the proposed name before creating the branch:

\`\`\`bash
bash scripts/check-branch-name.sh docs/issue-126-update-contributor-guide
bash scripts/install-git-hooks.sh
bash tests/test-governance.sh
\`\`\`

Use a Conventional Commit subject that follows the canonical commit policy. PR CI checks the PR title and every commit subject. Do not rewrite shared history or rename open-PR branches without a safe, explicitly authorized migration.
