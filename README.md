# kforwardctl

`kforwardctl` is a small CLI that supervises multiple `kubectl port-forward` processes
at once. It restarts forwards automatically when `kubectl` exits or the local
port stops responding, using exponential back-off, and gives you a clean,
human-readable overview of what's happening — no more juggling several
terminal tabs full of raw `kubectl port-forward` output.

```
▶ starting 2 port-forward(s)
✓ api                 started   127.0.0.1:8080 → svc/api:80
✓ db                  started   127.0.0.1:5432 → svc/postgres:5432
⚠ db                  health check failing (1/3)
↻ db                  restarting in 1s (local port became unhealthy)
✓ db                  started   127.0.0.1:5432 → svc/postgres:5432
```

## Features

- Supervises any number of `kubectl port-forward` processes in parallel.
- Automatic restart with exponential back-off on `kubectl` exit or local-port
  health-check failure.
- TCP health checks against the forwarded local port.
- Per-forward Kubernetes context override, with a global fallback.
- Human-friendly, colored status output by default; structured JSON logging
  (`--log-json`) for automation and log aggregation.
- Graceful shutdown on `Ctrl+C` / `SIGTERM`.

## Requirements

- `kubectl` on your `PATH`, configured with access to the target cluster(s).
- Go 1.26+ (only if building from source).

## Installation

### Go install

```sh
go install github.com/jokibln/kforwardctl/cmd/kforwardctl@latest
```

### From a release

Prebuilt binaries for macOS and Linux (amd64/arm64) are attached to each
[GitHub Release](https://github.com/jokibln/kforwardctl/releases). Download the
archive for your platform, extract it, and put the `kforwardctl` binary on your
`PATH`.

### Homebrew (macOS)

Install via the personal tap:

```sh
brew install --cask jokibln/tap/kforwardctl
```

This installs the binary (`$(brew --prefix)/bin/kforwardctl`). `kubectl` is not
installed automatically; install it separately (e.g. `brew install kubernetes-cli`).
It does not create a config file. See [Quick start](#quick-start) below.

On Linux, use the release archive or `go install` instead; the Homebrew cask
is only supported on macOS.

### From source

```sh
git clone https://github.com/jokibln/kforwardctl.git
cd kforwardctl
go build -o build/kforwardctl ./cmd/kforwardctl
```

## Quick start

```sh
mkdir -p ~/.config/kforwardctl
kforwardctl config example > ~/.config/kforwardctl/config.yaml
$EDITOR ~/.config/kforwardctl/config.yaml
kforwardctl up
```

## Usage

```sh
kforwardctl up
```

| Flag          | Env                     | Default              | Description                                        |
|---------------|-------------------------|-----------------------|-----------------------------------------------------|
| `--config,-c` | `KFORWARDCTL_CONFIG`    | see [Configuration](#configuration) | Path to the YAML config file.         |
| `--log-level` | `KFORWARDCTL_LOG_LEVEL` | `info`                | `debug`, `info`, `warn`, or `error`.                 |
| `--log-json`  | `KFORWARDCTL_LOG_JSON`  | `false`               | Emit structured JSON logs instead of human output.   |
| `--version`   | –                       | –                     | Print version information and exit.                 |

Other commands: `kforwardctl config example` prints an annotated example
config to stdout. Run `kforwardctl --help` or `kforwardctl <command> --help`
for details and examples.

By default, `kforwardctl` prints compact, colored status lines meant for interactive
terminal use. Colors are automatically disabled when stderr isn't a terminal
or when `NO_COLOR` is set. Pass `--log-level debug` to also see the raw
`kubectl` output for each forward. Pass `--log-json` to get one structured
JSON object per line instead — useful when running `kforwardctl` under a process
manager or shipping logs to a log aggregator.

## Configuration

`kforwardctl` reads a YAML file. It is looked up in this order:

1. `--config` / `KFORWARDCTL_CONFIG`
2. `./.kforwardctl.yaml` (current directory)
3. `$XDG_CONFIG_HOME/kforwardctl/config.yaml`, or `~/.config/kforwardctl/config.yaml`

See [`configs/kforwardctl.example.yaml`](configs/kforwardctl.example.yaml) for
a fully annotated example:

```yaml
kubeContext: "" # Optional: global kube context, can be overridden per forward

restart:
  initialDelayMs: 500     # Initial back-off after a failed start
  maxDelayMs: 10000        # Upper bound for the back-off
  healthCheckIntervalMs: 5000
  unhealthyThreshold: 3    # Consecutive failed checks before restart

forwards:
  - name: api
    namespace: default
    resource: svc/api
    localAddress: 127.0.0.1
    localPort: 8080
    port: 80

  - name: db
    namespace: data
    resource: svc/postgres
    localPort: 5432
    port: 5432
```

Each entry under `forwards` maps 1:1 to a `kubectl port-forward` invocation.
`localAddress` defaults to `127.0.0.1` if omitted. `kubeContext` can be set
globally and/or overridden per forward.

## Contributing

This project does not accept external contributions. See
[`CONTRIBUTING.md`](CONTRIBUTING.md) for details and the maintainer's
development workflow. See
[`docs/RELEASE_CHECKLIST.md`](docs/RELEASE_CHECKLIST.md) for the maintainer
release process.

## License

MIT — see [`LICENSE`](LICENSE).
