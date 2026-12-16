# Extra 6: settings

**Settings > Environments > New environment**

- Name: `tst`
- Tick **Required reviewers** and add yourself.
- Optional: untick **Allow administrators to bypass configured protection rules**, otherwise you can skip your own approval.

Publish a release. `deploy-release-dev` deploys it to DEV, then `promote-release-tst` shows **Review deployments** on the run page and waits for your approval.

If you stored `OPENSHIFT_TOKEN` as an environment secret on `development`, add it to `tst` as well. A repository secret works for both.

## From Extra 5

Create the release with **Target: main**: `main` has the CD workflow, so the release deploys to DEV and then waits for your approval for TST.
