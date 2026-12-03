# Contributing

Before opening a pull request, read the [commit and branch naming policy](docs/commit-message-policy.md).

For each task:
1. Open or use a real GitHub Issue.
2. Create a topic branch named `work/<issue>-<slug>` unless a repository-specific semantic prefix is required.
3. Install the local commit hook with `bash scripts/install-git-hooks.sh`.
4. Run `bash tests/test-governance.sh` before submitting.
5. Use a Conventional Commit subject and a matching pull-request title.

The local hook is developer feedback and can be bypassed; PR CI independently validates the PR title and every commit subject. Do not rewrite shared or merged history to retrofit the policy.
