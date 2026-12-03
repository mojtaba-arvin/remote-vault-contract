#!/usr/bin/env bash
set -euo pipefail

repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root"
chmod +x scripts/check-commit-message.sh scripts/check-branch-name.sh .githooks/commit-msg
git config --local core.hooksPath .githooks
echo "Configured .githooks as the local Git hooks directory."
