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

if [[ "$branch" =~ ^(work|feat|fix|test|docs|refactor|perf|ci|build|chore|audit|quality)/[0-9]+-[a-z0-9]+(-[a-z0-9]+)*$ ]]; then
  echo "branch name is valid"
  exit 0
fi

echo "invalid branch name: use work/<issue>-<lowercase-kebab-slug> (or a repository-approved semantic prefix); do not use agent/ or automation identifiers" >&2
exit 1
