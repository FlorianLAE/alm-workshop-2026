# Extra 2: settings

The workflow change is in `.github/workflows/ci.yaml`. The rest is a repository setting.

**Settings > Rules > Rulesets > New ruleset > New branch ruleset**

- Name: `main`, Enforcement status: **Active**
- Target branches: **Include default branch**
- **Require a pull request before merging**
- **Require status checks to pass**, add the check `docker` (it appears after one pull request run)
- Keep **Block force pushes** on

A direct `git push` to `main` is now rejected with `GH013: Repository rule violations found`.
