#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 || ! -f "$1" || ! -f "$2" ]]; then
  echo "usage: $0 <pr-title-file> <commit-subjects-file>" >&2
  exit 2
fi

if [[ ! -s "$2" ]]; then
  echo "commit subject list is empty; refusing incomplete PR metadata" >&2
  exit 1
fi

bash "$(dirname "$0")/check-commit-message.sh" "$1"
count=0
while IFS= read -r subject; do
  count=$((count + 1))
  printf '%s\n' "$subject" > "$2.subject.tmp"
  bash "$(dirname "$0")/check-commit-message.sh" "$2.subject.tmp"
done < "$2"
rm -f "$2.subject.tmp"
echo "validated PR title and $count commit subjects"
