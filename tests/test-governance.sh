#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

pass() { printf '%s\n' "$2" > "$tmp"; bash "$root/scripts/check-commit-message.sh" "$tmp" >/dev/null; }
fail() { printf '%s\n' "$2" > "$tmp"; if bash "$root/scripts/check-commit-message.sh" "$tmp" >/dev/null 2>&1; then echo "unexpected commit-message pass: $1" >&2; exit 1; fi; }

pass valid-with-scope 'feat(api): add version negotiation'
pass valid-without-scope 'docs: clarify contract versioning'
pass valid-breaking $'feat(api)!: remove legacy field\n\nBREAKING CHANGE: clients must use the replacement field'
pass valid-security 'security(auth): reject unsigned tokens'
fail invalid-type 'update(api): add version negotiation'
fail uppercase-type 'Feat(api): add version negotiation'
fail malformed-scope 'feat(API Scope): add version negotiation'
fail missing-summary 'feat(api): '
fail trailing-period 'fix(api): reject invalid versions.'
fail breaking-without-footer 'feat(api)!: remove legacy field'
fail empty-header ''

bash "$root/scripts/check-branch-name.sh" 'work/12-versioned-contract' >/dev/null
bash "$root/scripts/check-branch-name.sh" 'docs/13-provider-guide' >/dev/null
bash "$root/scripts/check-branch-name.sh" 'main' >/dev/null
for branch in 'agent/12-work' 'work/no-issue' 'work/12-Uppercase' 'work/12-bad_slug' 'work/12-' 'feat/13-provider-guide/session-abc'; do
  if bash "$root/scripts/check-branch-name.sh" "$branch" >/dev/null 2>&1; then
    echo "unexpected branch-name pass: $branch" >&2
    exit 1
  fi
done

# Enforce the configured 100-character header boundary.
long="docs: $(printf '%094d' 0)"
pass length-100 "$long"
too_long="docs: $(printf '%095d' 0)"
fail length-101 "$too_long"

echo "governance tests passed"
