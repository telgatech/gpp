# Contributing to GPP

Thanks for helping improve GPP. Bug reports, documentation fixes, examples,
and code changes are all welcome.

## Report a bug or propose a change

Before opening an issue, search the existing issues to see whether the topic
is already being discussed. For a bug report, include the GPP and Go versions,
operating system, command you ran, and a small source example that reproduces
the problem. Include the output you expected and what happened instead.

For changes to language behavior or public APIs, open an issue first so the
design can be discussed before implementation. Smaller fixes and documentation
updates can go directly through a pull request.

## Set up the repository

The compiler and examples require Go 1.27 or newer. Building the documentation
site also requires Node.js 20 or newer.

```bash
git clone https://github.com/telgatech/gpp.git
cd gpp
go run . doctor
```

You can run the compiler directly from the checkout with `go run .`. For
example:

```bash
go run . run examples/hello.gpp
```

## Make and validate changes

Format changed GPP files with `gpp fmt` (or `go run . fmt`). To check a changed
file without modifying it, run:

```bash
go run . fmt --check examples/hello.gpp
```

Replace `examples/hello.gpp` with the GPP files changed by your pull request.

Format changed Go files with `gofmt`. Add or update tests alongside compiler
or library behavior changes. Before opening a pull request, run the same checks
used by CI:

```bash
go test ./...
go vet ./...
./scripts/smoke-examples.sh
```

The smoke script builds and runs the examples in a temporary project. It may
download Go modules used by examples on the first run.

## Update documentation

Edit the guide or library page under `docs/`. Runnable source examples live
under `examples/`; the documentation example pages and indexes are synchronized
from those files.

Library API reference entries are generated from comments in the bundled
`.gpp` sources under `compiler/stdlib/`. Update those comments when changing an
API description, then regenerate the documentation with:

```bash
npm ci --no-audit --no-fund
npm run docs:sync
npm run docs:build
```

For a local preview, run `npm run docs:dev` and open the URL it prints.

## Open a pull request

Create a branch for your change and keep the pull request focused. Describe the
problem, the change, and any behavior or API decisions. Link the related issue
when there is one, and list the validation commands you ran. Update examples
and documentation when a user-visible behavior changes. Each pull request
should address one issue at a time; split unrelated fixes into separate pull
requests.

The pull request checks run the Go tests, `go vet`, and the example smoke test.
Documentation changes are built by the documentation workflow.
