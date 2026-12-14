# Extra 9: settings

- **Lint**: the `lint` job in `.github/workflows/ci.yaml` runs golangci-lint. It found 7 unchecked errors (`errcheck`) in the original code, fixed in `main.go` and `workshop.go`. The image is only built when the lint passes.
- **CodeQL**: **Settings > Advanced Security > CodeQL analysis > Set up > Default**. Results appear under **Security > Code scanning**.
- **Quay**: open your repository in Quay, then **Tags**. The **Security Scan** column links to the vulnerability report per tag. Most findings come from the `golang` base image in the run stage (see Extra 12).
