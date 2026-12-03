# Agent instructions

Before creating a human-authored branch:

1. Read [Branch Naming Policy](docs/branch-naming-policy.md).
2. Find or create a real, relevant Issue in this repository.
3. Create a branch matching exactly:
   \`^(main|(feat|fix|test|docs|refactor|perf|ci|build|chore|audit|quality)/issue-[0-9]+-[a-z0-9]+(-[a-z0-9]+)*)$\`
4. Validate the proposed name with \`bash scripts/check-branch-name.sh <branch>\` before creating the ref.
5. Never use \`work/\`, \`agent/\`, command/session identifiers, dates, or opaque IDs in human branch names.
6. Preserve legacy branches with open PRs; do not rename, delete, force-push, or rewrite their history without an explicitly safe migration.

The validator is authoritative. CI validates PR head names after PR creation; it does not block arbitrary ref creation.
