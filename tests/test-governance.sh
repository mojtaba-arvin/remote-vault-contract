#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp)
subjects=$(mktemp)
trap 'rm -f "$tmp" "$subjects"' EXIT

pass_commit() { printf '%s\n' "$2" > "$tmp"; bash "$root/scripts/check-commit-message.sh" "$tmp" >/dev/null; }
fail_commit() { printf '%s\n' "$2" > "$tmp"; if bash "$root/scripts/check-commit-message.sh" "$tmp" >/dev/null 2>&1; then echo "unexpected commit-message pass: $1" >&2; exit 1; fi; }

pass_commit valid-with-scope 'feat(api): add version negotiation'
pass_commit valid-without-scope 'docs: clarify contract versioning'
pass_commit valid-breaking $'feat(api)!: remove legacy field\n\nBREAKING CHANGE: clients must use the replacement field'
pass_commit valid-revert 'revert(api): restore previous response field'
fail_commit invalid-type 'update(api): add version negotiation'
fail_commit unsupported-security-type 'security(auth): reject unsigned tokens'
fail_commit uppercase-type 'Feat(api): add version negotiation'
fail_commit malformed-scope 'feat(API Scope): add version negotiation'
fail_commit missing-summary 'feat(api): '
fail_commit trailing-period 'fix(api): reject invalid versions.'
fail_commit breaking-without-footer 'feat(api)!: remove legacy field'
fail_commit empty-header ''

# Subject length is exactly 72 characters at the boundary.
length_72="docs: $(printf '%066d' 0)"
pass_commit length-72 "$length_72"
length_73="docs: $(printf '%067d' 0)"
fail_commit length-73 "$length_73"

# Every allowed human prefix accepts an issue-linked lowercase kebab slug.
for prefix in feat fix test docs refactor perf ci build chore audit quality; do
  bash "$root/scripts/check-branch-name.sh" "$prefix/issue-12-valid-slug" >/dev/null
done
bash "$root/scripts/check-branch-name.sh" main >/dev/null

for branch in \
  'work/12-versioned-contract' \
  'feat/12-versioned-contract' \
  'chore/issue-12' \
  'feature/issue-12-versioned-contract' \
  'agent/issue-12-versioned-contract' \
  'release/issue-12-versioned-contract' \
  'feat/issue-add-version' \
  'feat/issue-12-' \
  'feat/issue-12-Uppercase' \
  'feat/issue-12-bad_slug' \
  'feat/issue-12--double' \
  'feat/issue-12-good/extra' \
  'feat/issue-12-good ' \
  $'feat/issue-12-good\n'; do
  if bash "$root/scripts/check-branch-name.sh" "$branch" >/dev/null 2>&1; then
    echo "unexpected branch-name pass: $branch" >&2
    exit 1
  fi
done

# Exercise the exact reusable PR metadata contract used by CI.
printf '%s\n' 'feat(api): add version negotiation' 'docs: clarify contract versioning' > "$subjects"
printf '%s\n' 'docs(governance): establish commit policy' > "$tmp"
bash "$root/scripts/check-pr-commit-subjects.sh" "$tmp" "$subjects" >/dev/null
printf '%s\n' 'not-a-valid-title' > "$tmp"
if bash "$root/scripts/check-pr-commit-subjects.sh" "$tmp" "$subjects" >/dev/null 2>&1; then
  echo "unexpected valid result for invalid PR title" >&2
  exit 1
fi
printf '%s\n' 'docs(governance): establish commit policy' > "$tmp"
printf '%s\n' 'feat(api): add version negotiation' 'updates' > "$subjects"
if bash "$root/scripts/check-pr-commit-subjects.sh" "$tmp" "$subjects" >/dev/null 2>&1; then
  echo "unexpected valid result for invalid non-head PR commit" >&2
  exit 1
fi

echo "governance tests passed"
