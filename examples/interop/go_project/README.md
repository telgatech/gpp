# Go-only project

This is an ordinary multi-package Go module. Every source and test file is Go;
the project contains no GPP source. It exists as a reproducible check that
`gpp build` can build an existing Go project unchanged, helping validate GPP's
viability as a drop-in replacement. Run the same package targets through Go or
GPP:

```sh
cd examples/interop/go_project
go test ./...
gpp test ./...
go build -o /tmp/go-project ./cmd/shop
gpp build -o /tmp/gpp-go-project ./cmd/shop
go run ./cmd/shop
gpp run ./cmd/shop
```

The Go and GPP commands use the same `go.mod`, packages, and tests. The two run
commands print the same report.
