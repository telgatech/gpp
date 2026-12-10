# The GPP project CLI

The `gpp` command handles project workflows and delegates dependency
resolution and final builds to the Go toolchain. Generated Go stays in a
per-project workspace under the system cache, keeping projects organized
around their `.gpp` source.

## Start a project

`gpp init` creates a starter source file and Go module. For a new repository,
it also initializes Git and creates an initial commit. Build and run the project
with GPP:

::: code-group
```sh [GPP]
gpp init hello
cd hello
gpp run
gpp build -o ./hello
```

```sh [Go]
go mod init example.com/hello
go mod tidy
go run .
go build -o ./hello .
```
:::

Go resolves dependencies when the project is built or run. GPP can use ordinary
Go packages and Go source files alongside `.gpp` files; see the [Go and GPP
interop guide](/guide/interop).

## Build options and generated code

Build and run commands default to the current directory. `gpp build` writes an
executable named after the project directory; `-o` chooses a different path.
`-module` sets the module path used for generated Go, and `-warnings` enables
compiler warnings:

```sh
gpp build -warnings -module example.com/myapp -o ./app
gpp run -module example.com/myapp
```

For a Go package with no GPP source, `gpp build` forwards the package target and
Go build flags to `go build`, preserving Go's output and exit status. Existing
Go modules can use commands such as `gpp build -race ./...` without changing
their source. Go-only targets passed to `gpp run` and `gpp test` likewise use
`go run` and `go test`. To compile GPP, pass a `.gpp` file or a directory
containing GPP source.

Generated Go is kept in a stable per-project directory under the system cache.
Set `GPP_CACHE` to choose the cache root, or `-output` to select a workspace
directory directly:

```sh
GPP_CACHE=/var/cache/gpp gpp run
gpp run -output build/gpp
```

`gpp run` and `gpp build` refresh generated output when source files or the
compiler change. `gpp clean` is optional and removes the generated workspace
when you want to clear it explicitly. Use `-emit-go` with `gpp build` to retain
and print the generated Go workspace path.

The resulting executable and deployment artifacts remain ordinary Go
programs; see the [packaging specification](/reference/specifications/packaging).
