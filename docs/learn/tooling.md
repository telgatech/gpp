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
| `gpp run [source] [-- args...]` | Build and run a program. |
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
files or the compiler change. See the [project CLI guide](/learn/project-cli)
for project setup, build options, and generated-code caching.

## Detailed guides

- [Formatter and import repair](/learn/formatter)
- [Testing](/learn/testing)
- [Source documentation](/learn/source-docs)
- [Language server and diagnostics](/learn/language-server)
- [Go compatibility](/learn/packages) and [Go/GPP interop](/learn/interop)

## Developing the documentation site

This site requires Node.js 20 or newer. Install its dependencies and start
VitePress:

```bash
npm install
npm run docs:dev
```

Build and preview the static site with `npm run docs:build` and
`npm run docs:preview`. The `docs:sync` step mirrors specifications into the
site before development and production builds.
