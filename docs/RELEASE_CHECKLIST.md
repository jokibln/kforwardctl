# Release checklist (manual, one-time)

This project is not yet pushed to GitHub. These steps are for you to run
manually — nothing here is automated by the AI/agent.

1. **Create the repository** (public):
   ```sh
   gh repo create jokibln/kforwardctl --public --source=. --remote=origin --description "Kubernetes port-forward supervisor with human-friendly CLI output"
   ```
2. **Push the code:**
   ```sh
   git push -u origin main
   ```
3. **Set repository topics** (Settings → General, or via `gh`):
   ```sh
   gh repo edit jokibln/kforwardctl --add-topic kubernetes --add-topic kubectl --add-topic cli --add-topic port-forward --add-topic go
   ```
4. **Enable branch protection on `main`** (Settings → Branches): require
   the `tidy`, `lint`, `test`, and `build` CI checks to pass before merging,
   disable force-pushes.
5. **Cut the first release:**
   ```sh
   git tag v0.1.0
   git push origin v0.1.0
   ```
   This triggers `.github/workflows/release.yml`, which runs GoReleaser and
   publishes binaries + checksums + changelog to the GitHub Releases page.
6. **Verify** the release assets and `kforwardctl --version` output of a downloaded
   binary.

## Homebrew distribution

The repo is already prepared (`homebrew_casks:` in `.goreleaser.yaml`, token wired in
`.github/workflows/release.yml`). One-time manual steps:

1. Create the tap repository (public, must start with `homebrew-`):
   ```sh
   gh repo create jokibln/homebrew-tap --public --description "Homebrew tap" --add-readme
   ```
2. Create a fine-grained PAT limited to `jokibln/homebrew-tap` with
   `Contents: Read and write`, then store it as a secret here:
   ```sh
   gh secret set HOMEBREW_TAP_GITHUB_TOKEN --repo jokibln/kforwardctl
   ```
3. Push a new `v*` tag. GoReleaser pushes the formula to the tap.
4. Users can then install via:
   ```sh
   brew install --cask jokibln/tap/kforwardctl
   ```
