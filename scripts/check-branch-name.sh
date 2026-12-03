#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "usage: $0 <branch-name>" >&2
  exit 2
fi

branch=$1
if [[ "$branch" == "main" ]]; then
  echo "default branch name is valid"
  exit 0
fi

if [[ "$branch" =~ ^(feat|fix|test|docs|refactor|perf|ci|build|chore|audit|quality)/issue-[0-9]+-[a-z0-9]+(-[a-z0-9]+)*$ ]]; then
  echo "branch name is valid"
  exit 0
fi

echo "invalid branch name: use <feat|fix|test|docs|refactor|perf|ci|build|chore|audit|quality>/issue-<number>-<lowercase-kebab-slug>; only main is exempt" >&2
exit 1
