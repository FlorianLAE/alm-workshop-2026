# Extra 4: settings

- **Settings > Actions > General > Workflow permissions**: tick **Allow GitHub Actions to create and approve pull requests**. Without it release-please fails with `GitHub Actions is not permitted to create or approve pull requests`.
- `.release-please-manifest.json` holds the last released version (`1.1.0`). release-please starts counting from there.
- `include-v-in-tag: false` keeps the tags in the same `1.2.0` style as the releases from Task 2.

How to use it:

1. Merge commits to `main` with Conventional Commit messages, for example `feat: add a sweater colour` or `fix: reject an empty name`.
2. release-please opens or updates a pull request `chore(main): release 1.2.0` with the changelog.
3. Merge that pull request. release-please creates the release and tag `1.2.0`, and the `docker` job pushes the image `1.2.0` to Quay.

Release-please works with `GITHUB_TOKEN`, so nothing it creates starts another workflow:

- With the ruleset from Extra 2, the required `docker` check never runs on the release pull request. Add yourself as bypass actor on the ruleset, or give release-please a GitHub App token or PAT via its `token` input.
- The release doesn't start the `release: published` trigger of Extra 5. With an App token or PAT it does.
