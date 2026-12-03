#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 || ! -f "$1" ]]; then
  echo "usage: $0 <commit-message-file>" >&2
  exit 2
fi

message=$(cat "$1")
header=${message%%$'\n'*}
if [[ -z "$header" ]]; then
  echo "commit message header must not be empty" >&2
  exit 1
fi
if (( ${#header} > 100 )); then
  echo "commit message header exceeds 100 characters" >&2
  exit 1
fi
if [[ "$header" == *. ]]; then
  echo "commit message header must not end with a period" >&2
  exit 1
fi
if [[ ! "$header" =~ ^([a-z]+)(\(([a-z0-9]+(-[a-z0-9]+)*)\))?(!)?:[[:space:]]+[^[:space:]].*$ ]]; then
  echo "invalid Conventional Commit header: $header" >&2
  exit 1
fi

type=${BASH_REMATCH[1]}
breaking=${BASH_REMATCH[5]:-}
case "$type" in
  feat|fix|docs|test|refactor|perf|ci|build|chore|revert|ops|security) ;;
  *) echo "unsupported commit type: $type" >&2; exit 1 ;;
esac

if [[ -n "$breaking" ]] && ! grep -Eq '^BREAKING CHANGE:[[:space:]]+[^[:space:]].*$' "$1"; then
  echo "breaking header requires a non-empty BREAKING CHANGE: footer" >&2
  exit 1
fi

echo "commit message is valid"
