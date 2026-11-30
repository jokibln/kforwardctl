# Contributing to kforwardctl

> **Note:** This project is maintained by its owner only. External
> contributions (pull requests, feature requests, and code changes) are
> **not accepted**, and unsolicited pull requests will be closed without
> review. You are welcome to fork the repository under the terms of the
> [LICENSE](LICENSE).

This document summarizes the conventions used in this repository for the
maintainer and automated tooling.

## Language

All contributions — code, comments, commit messages, PR descriptions, issues
— are written in English.

## Development workflow

```sh
go mod download
go mod tidy
go vet ./...
golangci-lint run
go test ./... -race -count=1
```

A change is only considered done when:

- `go build ./...` succeeds.
- `go fmt ./...` and `go vet ./...` produce no diff/warnings.
- `golangci-lint run` passes.
- `go test ./... -race` is green, with new code covered by tests.
- Public API changes are documented (GoDoc + README, and CHANGELOG if
  user-facing).
- No secrets, debug prints, or commented-out code are left behind.

## Branches, commits, PRs

- Branch names: `feature/...`, `fix/...`, `chore/...`.
- Commits follow [Conventional Commits](https://www.conventionalcommits.org/):
  `feat:`, `fix:`, `chore:`, `docs:`, `test:`, `refactor:`, `build:`, `ci:`.
  The changelog for releases is generated from these prefixes, so accurate
  commit types matter.
- Never commit directly to `main` — always use a branch + pull request.
- Pull requests should have a short description and test notes. CI must be
  green before merging.
- Don't force-push to shared branches.

## Releasing

Releases are built by [GoReleaser](https://goreleaser.com) whenever a tag
matching `v*` (e.g. `v0.1.0`) is pushed, see
`.github/workflows/release.yml` / `.goreleaser.yaml`. You can dry-run the
release build locally with:

```sh
goreleaser release --snapshot --clean
```

## Reporting issues

Bug reports may be filed as issues, but there is no guarantee of a response
or a fix. Please include your `kforwardctl` version (`kforwardctl --version`), OS/architecture, the
relevant part of your `.kforwardctl.yaml`, and the command you ran.
