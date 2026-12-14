# Extra 11: settings

- Every action in `.github/workflows` is pinned to a full commit SHA, with the version as a comment. A tag like `v7` can be moved to other code, a commit SHA can't.
- `.github/dependabot.yml` opens pull requests for new action versions, Go modules and base images. Check **Insights > Dependency graph > Dependabot**.
- **Settings > General > Releases**: tick **Enable release immutability**. A published release and its tag can then no longer be changed or moved. Only releases published after you turn it on are immutable.
- Optional: **Settings > Actions > General > Require actions to be pinned to a full-length commit SHA** makes the pinning mandatory.
