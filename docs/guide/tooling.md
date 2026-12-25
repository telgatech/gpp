# Tooling

The `gpp` command provides the everyday workflow for GPP projects. Use this
page as a quick command overview; the sidebar has detailed guides for project
builds, formatting, source documentation, and editor support.

## Commands

Run `gpp --help` to list commands or `gpp help <command>` for command-specific
usage.

| Command | Purpose |
| --- | --- |
| `gpp init [directory]` | Create a starter project and Go module. |
| `gpp compile <source>` | Compile GPP source to generated Go. |
| `gpp build [source]` | Build a native executable. |
| `gpp run [source|-] [-- args...]` | Build and run a program; `-` reads GPP source from stdin. |
| `gpp test [directory]` | Discover and run GPP tests. |
| `gpp fmt [paths...]` | Format GPP files. |
| `gpp fiximports [paths...]` | Add and remove imports in GPP files. |
| `gpp doc [symbol]` | Display or search source-level API documentation. |
| `gpp lsp` | Start the editor language server. |
| `gpp clean` | Remove generated build artifacts. |
| `gpp doctor` | Diagnose the Go toolchain and bundled standard library. |
| `gpp env` | Show GPP environment information. |
| `gpp version` | Show version information. |
| `gpp help [command]` | Show general or command-specific help. |

Build and run default to the current directory. They delegate dependency
resolution and final builds to Go, and refresh generated output when source
files or the compiler change. See the [project CLI guide](/guide/project-cli)
for project setup, build options, and generated-code caching.

Use `-` as the only source to compile GPP source from stdin, run it, and discard
the temporary source and generated workspace:

```bash
gpp run - <<'GPP'
func main() {
    println("Hello from stdin")
}
GPP
```

The source is read through EOF, so the running program cannot also read runtime
input from that same stdin stream. Use a source file when the program needs
stdin for its own input. Passing `-output` keeps the generated workspace for
inspection; the temporary source is still removed.

## Detailed guides

- [Formatter and import repair](/guide/formatter)
- [Testing](/guide/testing)
- [Source documentation](/guide/source-docs)
- [Language server and diagnostics](/guide/language-server)
- [Go compatibility](/guide/packages) and [Go/GPP interop](/guide/interop)

## Developing the documentation site

This site requires Go 1.27 or newer to generate the bundled standard-library
API references, and Node.js 20 or newer to build VitePress. Install the site
dependencies and start VitePress:

```bash
npm install
npm run docs:dev
```

Build and preview the static site with `npm run docs:build` and
`npm run docs:preview`. The `docs:sync` step mirrors specifications into the
site before development and production builds.
