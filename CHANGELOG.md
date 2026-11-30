# Changelog

All notable changes to this project will be documented in this file.

This project has not had its first tagged release yet. Starting with
`v0.1.0`, this file's content is superseded by the
[GitHub Releases](https://github.com/jokibln/kforwardctl/releases) page, whose
release notes are generated automatically from
[Conventional Commits](https://www.conventionalcommits.org/) by
[GoReleaser](https://goreleaser.com) (see `.goreleaser.yaml`).

## [Unreleased]

- Initial public release preparation: LICENSE, README, CI, GoReleaser-based
  release automation, `--version` flag, human-friendly CLI output.
- Config lookup: `--config`, then `./.kforwardctl.yaml`, then
  `$XDG_CONFIG_HOME/kforwardctl/config.yaml` (`~/.config/...`).
- Supervisor resets the restart back-off after a stable run.
- `up` exits with an error if `kubectl` is not found in the `PATH`.
- Much more detailed `--help` output (purpose, config lookup, examples).
- New `kforwardctl config example` command prints the embedded example config.
