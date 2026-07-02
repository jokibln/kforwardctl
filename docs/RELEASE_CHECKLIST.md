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

## Later: Homebrew distribution

Once `v0.1.0` (or later) exists as a GitHub Release, Homebrew installation
can be added without re-doing the above:

1. Create a tap repository, e.g. `jokibln/homebrew-tap`.
2. Add a `brews:` section to `.goreleaser.yaml` pointing at that tap
   (GoReleaser can auto-generate and push the formula on every release).
3. Add a `HOMEBREW_TAP_GITHUB_TOKEN` secret (a PAT with `repo` scope for the
   tap repo) to this repository's Actions secrets, and reference it in
   `.github/workflows/release.yml`.
4. Users can then install via:
   ```sh
   brew install jokibln/tap/kforwardctl
   ```
