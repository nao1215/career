# Contributing Guide

## Development Environment

- Go 1.23.12 or later (the go directive in go.mod)
- `make`
- `git`

Clone the repository and install the helper tools. This installs the linter,
the coverage tool, and `atago` (used by the end-to-end tests):

```bash
make tools
```

## Common Commands

```bash
make build      # build the career binary
make test       # unit tests with coverage (writes coverage.out / coverage.html)
make e2e        # atago end-to-end tests against a freshly built binary
make lint       # golangci-lint
```

The end-to-end tests live under `e2e/atago/` as plain-YAML
[atago](https://github.com/nao1215/atago) specs and exercise the built binary
the way a user does (subcommands, flags, exit codes, files on disk) using the
fixtures in `examples/`. Run them with `make e2e`, or directly with
`go run ./e2e/runner` (which also accepts atago flags, e.g. `go run ./e2e/runner --filter init`).

## Layout

- `internal/cmd/` — the CLI: command dispatch, flag parsing, and the `generate` command.
- `internal/resume` — the YAML data model and loader.
- `internal/pdf` — the 履歴書 and 職務経歴書 renderers and the template registry.
- `internal/font` — the embedded IPAex fonts.
- `examples/` — sample resume YAML files (also used by the e2e tests).

## Pull Request Expectations

- keep CLI behavior and error messages consistent
- add or update tests for new behavior, including an `e2e/atago/` spec for CLI changes
- run `make test` and `make e2e` before opening a PR
- run `make lint` when changing Go code
- update `CHANGELOG.md` under `[Unreleased]`

## CI

GitHub Actions runs the following workflows, and every gate is reproducible
locally with the `make` targets above:

- `build.yml`: verifies the project builds on Linux
- `unit_test.yml`: runs `go test ./...` on Linux, macOS, and Windows (`make test`)
- `e2e_test.yml`: runs the atago end-to-end tests on Linux and macOS (`make e2e`)
- `coverage.yml`: reports coverage with octocov
- `reviewdog.yml`: comments on lint, misspell, and workflow issues in pull requests
- `release.yml`: publishes tagged release artifacts with GoReleaser

## AI assistants

You may use an LLM to write a contribution. Do not add a `Co-authored-by:` trailer or a "Generated with" line for an AI tool. A pull request that has one is closed, because it shows this file was not read.
