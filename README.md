<div align="center">
  <img src="docs/public/logo.png" alt="GPP logo" height="96">
  <h1>GPP</h1>
  <p><strong>A superset of Go with modern language features.</strong><br>
  Keep Go packages, generated Go code, and the familiar toolchain.</p>
  <p>
    <a href="https://github.com/telgatech/gpp/actions/workflows/ci.yml"><img src="https://github.com/telgatech/gpp/actions/workflows/ci.yml/badge.svg" alt="Build and smoke tests"></a>
    <a href="https://github.com/telgatech/gpp/actions/workflows/docs.yml"><img src="https://github.com/telgatech/gpp/actions/workflows/docs.yml/badge.svg" alt="Documentation deployment"></a>
    <img src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go" alt="Go 1.27 or newer">
    <a href="LICENSE"><img src="https://img.shields.io/github/license/telgatech/gpp" alt="BSD 3-Clause License"></a>
  </p>
</div>

> **Notice:** GPP is an independent open source project and is not affiliated
> with or endorsed by Google or the Go project.


GPP is a playful nod to Go++ echoing how C++ grew from C. GPP is distributed under the [BSD 3-Clause License](LICENSE), the same license as Go. Bundled third-party components may have separate licenses; see their notices.

## What's implemented?

GPP adds expressive language features while keeping Go packages, generated
code, and the familiar build toolchain in reach. The guides below explain each
feature with comparisons and examples.

## Go vs GPP

<table>
<thead><tr><th>Feature</th><th>Go</th><th>GPP</th></tr></thead>
<tbody>
<tr><td><a href="docs/learn/classes.md">Classes</a></td><td><code>type User struct { Name string }<br>func (u *User) Greet() string { return "Hi, " + u.Name }</code></td><td><code>class User {<br>&nbsp;&nbsp;&nbsp;&nbsp;Name string<br>&nbsp;&nbsp;&nbsp;&nbsp;func Greet() string { return "Hi, " + this.Name }<br>}</code></td></tr>
<tr><td><a href="docs/learn/classes.md#access-public-private-and-protected">Access control</a></td><td><code>type Account struct {<br>&nbsp;&nbsp;&nbsp;&nbsp;Name string<br>&nbsp;&nbsp;&nbsp;&nbsp;pin  string // package-private<br>}</code></td><td><code>class Account {<br>&nbsp;&nbsp;&nbsp;&nbsp;Name string<br>&nbsp;&nbsp;&nbsp;&nbsp;pin string      // class-private<br>&nbsp;&nbsp;&nbsp;&nbsp;_balance int    // subclass-protected<br>}</code></td></tr>
<tr><td><a href="docs/learn/classes.md#constructors-init">Constructors</a></td><td><code>func NewUser(name string) *User {<br>&nbsp;&nbsp;&nbsp;&nbsp;return &amp;User{Name: name}<br>}</code></td><td><code>class User {<br>&nbsp;&nbsp;&nbsp;&nbsp;Name string<br>&nbsp;&nbsp;&nbsp;&nbsp;func init(name string) { this.Name = name }<br>}<br>user := User("Ada")</code></td></tr>
<tr><td><a href="docs/learn/multiple-inheritance.md">Multiple inheritance</a></td><td><code>type User struct { Name string }<br>type Audited struct { AuditID string }<br>type Admin struct { User; Audited }</code></td><td><code>class User { Name string }<br>class Audited { AuditID string }<br>class Admin : User, Audited {}</code></td></tr>
<tr><td><a href="docs/learn/polymorphism.md">Polymorphism</a></td><td><code>type Notifier interface { Send() }<br>type EmailNotifier struct{}<br>func (EmailNotifier) Send() {}<br>type App struct { Notifier Notifier }<br>app := App{Notifier: EmailNotifier{}}</code></td><td><code>class Notifier { func Send() {} }<br>class EmailNotifier : Notifier { func Send() {} }<br>class App { Notifier Notifier }<br>app := App(Notifier: EmailNotifier())</code></td></tr>
<tr><td><a href="docs/learn/overloading.md">Overloading</a></td><td><code>func FormatInt(value int) string { return strconv.Itoa(value) }<br>func FormatText(value string) string { return value }</code></td><td><code>func Format(value int) string { return strconv.Itoa(value) }<br>func Format(value string) string { return value }</code></td></tr>
<tr><td><a href="docs/learn/named-arguments.md">Named arguments and defaults</a></td><td><code>func Resize(width, height int) {}<br>Resize(640, 480)</code></td><td><code>func Resize(width int, height int = 480) {}<br>Resize(width: 640)</code></td></tr>
<tr><td><a href="docs/learn/structs.md">Anonymous structs</a></td><td><code>user := struct {<br>&nbsp;&nbsp;&nbsp;&nbsp;Name string<br>&nbsp;&nbsp;&nbsp;&nbsp;Active bool<br>}{Name: "Ada", Active: true}</code></td><td><code>user := struct(<br>&nbsp;&nbsp;&nbsp;&nbsp;Name: "Ada",<br>&nbsp;&nbsp;&nbsp;&nbsp;Active: true,<br>)</code></td></tr>
<tr><td><a href="docs/learn/enums.md">Enums</a></td><td><code>type Status string<br>const Draft Status = "draft"<br>const Published Status = "published"</code></td><td><code>enum Status string {<br>&nbsp;&nbsp;&nbsp;&nbsp;Draft<br>&nbsp;&nbsp;&nbsp;&nbsp;Published<br>}</code></td></tr>
<tr><td><a href="docs/learn/classes.md#generics">Generic classes</a></td><td><code>type Box[T any] struct { Value T }</code></td><td><code>class Box[T] {<br>&nbsp;&nbsp;&nbsp;&nbsp;Value T<br>&nbsp;&nbsp;&nbsp;&nbsp;func Get() T { return this.Value }<br>}</code></td></tr>
<tr><td><a href="docs/learn/lambdas.md">Lambdas</a></td><td><code>active := Filter(users, func(u User) bool {<br>&nbsp;&nbsp;&nbsp;&nbsp;return u.Active<br>})</code></td><td><code>active := users.Filter(user =&gt; user.Active)</code></td></tr>
<tr><td><a href="docs/learn/extensions.md">Extension methods</a></td><td><code>func IsBlank(value string) bool {<br>&nbsp;&nbsp;&nbsp;&nbsp;return strings.TrimSpace(value) == ""<br>}<br>blank := IsBlank(input)</code></td><td><code>extend string {<br>&nbsp;&nbsp;&nbsp;&nbsp;func IsBlank() bool { return this.TrimSpace() == "" }<br>}<br>blank := input.IsBlank()</code></td></tr>
<tr><td><a href="docs/learn/interpolation.md">String interpolation</a></td><td><code>message := fmt.Sprintf("Hello %s", user.Name)</code></td><td><code>message := "Hello {{user.Name}}"</code></td></tr>
<tr><td><a href="docs/learn/regular-expressions.md">Regex switch and captures</a></td><td><code>func userID(path string) string {<br>&nbsp;&nbsp;&nbsp;&nbsp;match := regexp.MustCompile(`^/users/([^/]+)$`).FindStringSubmatch(path)<br>&nbsp;&nbsp;&nbsp;&nbsp;if len(match) &gt; 1 { return match[1] }<br>&nbsp;&nbsp;&nbsp;&nbsp;return ""<br>}</code></td><td><code>func userID(path string) string {<br>&nbsp;&nbsp;&nbsp;&nbsp;switch path {<br>case regexp(`^/users/([^/]+)$`):<br>&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;return match.Items[1]<br>&nbsp;&nbsp;&nbsp;&nbsp;}<br>&nbsp;&nbsp;&nbsp;&nbsp;return ""<br>}</code></td></tr>
<tr><td><a href="docs/learn/safe-access.md">Safe access</a></td><td><code>var name string<br>if user != nil { name = user.Name }</code></td><td><code>name := user?.Name</code></td></tr>
<tr><td><a href="docs/learn/error-fallback.md">Error fallback</a></td><td><code>port, err := strconv.Atoi(raw)<br>if err != nil { port = 8080 }</code></td><td><code>port := strconv.Atoi(raw) ?? 8080</code></td></tr>
<tr><td><a href="docs/learn/exceptions.md">Exceptions</a></td><td><code>func Read() error {<br>&nbsp;&nbsp;&nbsp;&nbsp;value, err := Load()<br>&nbsp;&nbsp;&nbsp;&nbsp;if err != nil { return err }<br>&nbsp;&nbsp;&nbsp;&nbsp;use(value)<br>&nbsp;&nbsp;&nbsp;&nbsp;return nil<br>}</code></td><td><code>func Read() {<br>&nbsp;&nbsp;&nbsp;&nbsp;try {<br>&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;value := Load()<br>&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;use(value)<br>&nbsp;&nbsp;&nbsp;&nbsp;} catch os.PathError, os.SyscallError err {<br>&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;log.Println(err)<br>&nbsp;&nbsp;&nbsp;&nbsp;} finally { release() }<br>}</code></td></tr>
<tr><td><a href="docs/learn/conditional-expressions.md">Conditional expressions</a></td><td><code>var label string<br>if enabled { label = "on" } else { label = "off" }</code></td><td><code>label := enabled ? "on" : "off"</code></td></tr>
<tr><td><a href="docs/learn/operators.md">Operators</a></td><td><code>if !enabled { enabled = loadEnabled() }</code></td><td><code>enabled ||= loadEnabled()</code></td></tr>
<tr><td><a href="docs/reference/specifications/slice-array-literals.md">Typed slice literals</a></td><td><code>scores := []int{3, 1, 2}<br>empty := []int{}</code></td><td><code>scores := int[3, 1, 2]<br>empty := int[]</code></td></tr>
<tr><td><a href="docs/learn/annotations.md">ORM metadata</a></td><td><code>type Employee struct {<br>&nbsp;&nbsp;&nbsp;&nbsp;Name string `db:"employee_name"`<br>}</code></td><td><code>class Employee : orm.Model @{orm.Table("employees")} {<br>&nbsp;&nbsp;&nbsp;&nbsp;Name string @{orm.Column("employee_name")}<br>}</code></td></tr>
<tr><td><a href="docs/learn/serialization.md">Generated serialization</a></td><td><code>data, err := json.Marshal(user)</code></td><td><code>class User @{encoding.Serializable} { Name string }<br>data := user.ToJSON()</code></td></tr>
<tr><td><a href="docs/learn/static-methods.md">Static methods and `self`</a></td><td><code>func NewUser(name string) *User {<br>&nbsp;&nbsp;&nbsp;&nbsp;return &amp;User{Name: name}<br>}<br>user := NewUser("Ada")</code></td><td><code>class EntityFactory {<br>&nbsp;&nbsp;&nbsp;&nbsp;static func Create(name string) *self {<br>&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;return self(name)<br>&nbsp;&nbsp;&nbsp;&nbsp;}<br>}<br>class User : EntityFactory {<br>&nbsp;&nbsp;&nbsp;&nbsp;Name string<br>&nbsp;&nbsp;&nbsp;&nbsp;func init(name string) { this.Name = name }<br>}<br>user := User.Create("Ada")</code></td></tr>
<tr><td><a href="docs/learn/polymorphism.md#define-a-shared-contract">Interfaces</a></td><td><code>type Greeter interface {<br>&nbsp;&nbsp;&nbsp;&nbsp;Greet() string<br>}</code></td><td><code>interface Greeter {<br>&nbsp;&nbsp;&nbsp;&nbsp;Greet() string<br>}</code></td></tr>
</tbody>
</table>

### Language features

- **[Classes](docs/learn/classes.md)** — Group fields and methods around an
  implicit `this`, with concise construction and generated Go structs.
- **[Static methods](docs/learn/static-methods.md)** — Put
  type-level operations on a class and provide named ways to construct values.
- **[Polymorphism](docs/learn/polymorphism.md)** — Use class values through
  compatible base types and interfaces, including when calling methods.
- **[Class inheritance](docs/learn/multiple-inheritance.md)** — Compose
  behavior from multiple base classes, with qualified access when members conflict.
- **[Overloaded functions](docs/learn/overloading.md)** — Reuse a function or method
  name for different arities and statically distinguishable argument types.
- **[Named arguments and defaults](docs/learn/named-arguments.md)** — Make
  call sites clearer and omit arguments that have a declared default.
- **[Anonymous structs](docs/learn/structs.md)** — Pass composite values
  without declaring one-off structs for every function boundary.
- **[Enums](docs/learn/enums.md)** — Define typed value sets with validation,
  ordered members, and exhaustive switch checking.
- **[Generic classes and functions](spec/generic-classes.md)** — Reuse
  type-safe classes and functions across value types, with Go-compatible type
  constraints and explicit constructor type arguments.
- **[Lambdas and the prelude](docs/learn/lambdas.md)** — Write concise
  functions and use familiar collection, string, and map helpers.
- **[Typed slices and arrays](docs/reference/specifications/slice-array-literals.md)** —
  Declare slices, nested slices, fixed arrays, and empty slices with their type
  written once.
- **[Extension methods](docs/learn/extensions.md)** — Add compile-time
  methods to existing types, including several types in one extension block.
- **[String interpolation](docs/learn/interpolation.md)** — Embed values in
  double-quoted strings, with formatting and `String()` support. Raw strings
  retain their literal Go behavior.
- **[Regular expressions](docs/learn/regular-expressions.md)** — Compile
  and use regular expressions through concise prelude helpers.
- **[Safe access](docs/learn/safe-access.md)** — Use `?.` to access members
  of nullable class values without repeating explicit nil checks.
- **[Error fallback](docs/learn/error-fallback.md)** — Use `??` to
  evaluate a fallback only when the value on its left is absent or erroneous.
- **[Exception handling](docs/learn/exceptions.md)** — Keep Go-style error
  values while adding `throw`, `try`, typed `catch`, and `finally` syntax.
- **[Annotations and introspection](docs/learn/annotations.md)** — Declare
  typed metadata, validate its targets, and inspect it at runtime.
- **[Program exit hook](docs/learn/at-exit.md)** — Register `atExit` work
  that runs during normal program shutdown.

### Application features and standard library

- **[Serialization](docs/learn/serialization.md)** — Generate JSON, YAML,
  and GOB conversion methods from class annotations and field metadata.
- **[HTTP servers and routes](docs/learn/http.md)** — Build servers with
  annotated routing, request binding, middleware, and lifecycle hooks.
- **[OpenAPI, Swagger, and OAuth](docs/learn/api-documentation.md)** —
  Generate API documentation and interactive Swagger UI, with OAuth/OIDC support.
- **[Typed SQL queries](docs/learn/sql.md)** — Return scalars, anonymous or
  named structs, or models from full SQL statements.
- **[ORM models](docs/learn/orm.md)** — Map annotated models to tables and
  use model-oriented queries and persistence hooks.
- **[Embedded assets](docs/learn/embedded-assets.md)** — Include files and
  directories in the program through source-level declarations.
- **[Cron scheduling](docs/library/cron.md)** — Schedule
  annotated functions or dynamic jobs with explicit start and stop controls.
- **[Experimental packages](docs/library/exp.md)** — Explore
  experimental packages, including the HTTP client and durable work queue.
- **[Suite-based tests](docs/learn/testing.md)** — Organize tests into
  suites, methods, and annotations, then run them through `gpp test`.
- **[Typed templates](docs/learn/templates.md)** — Define HTML/XML templates
  as functions and render them with Go's `html/template` protections.
- **[External template reloads](docs/learn/template-reload.md)** — Reload
  `.gpp.tpl` files during development without rebuilding the server.

### Go compatibility and tooling

- **[Go compatibility](docs/learn/packages.md)** — Use ordinary Go imports
  and dotted GPP packages mapped to module paths; standalone programs can omit
  `package main`.
- **[Go and GPP interop](docs/learn/interop.md)** — Call Go from GPP
  and GPP from Go while compiling both languages in one project.
- **[Project CLI](docs/learn/project-cli.md)** — Initialize, build, and run
  GPP projects while keeping generated Go in a system-cache workspace.
- **[Formatter](docs/learn/formatter.md)** — Format GPP syntax consistently
  and check formatting in CI.
- **[Source documentation](docs/learn/source-docs.md)** — Read declarations
  and API documentation directly from GPP source.
- **[Language server](docs/learn/language-server.md)** — Get editor
  diagnostics, completion, navigation, semantic highlighting, and quick fixes.

### Visual Studio Code

The [GPP VS Code extension](
https://marketplace.visualstudio.com/items?itemName=telgatech.telga-goplusplus-vscode
) provides GPP syntax highlighting, snippets, formatting, and optional
language-server support for diagnostics, completion, and navigation.

The editor view below shows the [`Todo` model in the full example](examples/todo-app.gpp).

![GPP syntax highlighting in Visual Studio Code, showing Todo ORM validation and lifecycle hooks](docs/public/vscode_highlighting.png)

## Install and build

GPP requires Go 1.27 or newer. This enables generic methods declared directly
on classes in generated projects, alongside generic free functions, static
methods, and extension methods.

<table>
<tr>
<td valign="top">
<h3><img src="docs/public/homebrew.svg" width="28" height="28" alt="Homebrew icon"> Homebrew</h3>
<ol>
<li><a href="https://brew.sh/">Install Homebrew</a> if needed.</li>
<li>Add the GPP tap:<pre><code>brew tap telgatech/gpp</code></pre></li>
<li>Install and verify GPP:<pre><code>brew install --HEAD telgatech/gpp/gpp
gpp version</code></pre></li>
<li>Update to the latest commit on <code>main</code>:<pre><code>brew update
brew upgrade --fetch-HEAD telgatech/gpp/gpp</code></pre></li>
</ol>
<p>The formula currently tracks <code>main</code>, so <code>--HEAD</code> is required until a versioned release. Homebrew Core also has an unrelated formula named <code>gpp</code>; uninstall it first if present, since Homebrew cannot install both same-named formulae side by side.</p>
</td>
</tr>
<tr>
<td valign="top">
<h3><img src="docs/public/go.svg" width="28" height="28" alt="Go icon"> Go install</h3>
<p>For Go developers who already have Go 1.27 or newer and want to try GPP quickly:</p>
<pre><code>go install github.com/telgatech/gpp@main</code></pre>
</td>
</tr>
</table>

It provides one `gpp` executable with project commands:

```text
gpp init|compile|build|run|clean|fmt|fiximports|test|doc|env|doctor|version|lsp
```

Create and run a starter project:

```bash
gpp init hello
cd hello
gpp run
```

`gpp init` creates a root `go.mod` and initializes a Git repository with an
`init` commit when the target is not already inside a Git worktree. Dependency
resolution happens when you build or run the project. The initial commit
includes only the generated project files.

Build a native executable. Intermediate Go source remains in the hidden
compiler workspace rather than beside the GPP source:

```bash
gpp build examples/hello.gpp -o ./hello
```

Compiler warnings are hidden by default. Pass `-warnings` to show them:

```bash
gpp build -warnings examples/hello.gpp
```

`gpp build` reuses generated Go and the executable while its inputs remain
unchanged. After a GPP source edit, the compiler reuses generated output for
unaffected packages, and Go's build cache reuses unaffected Go packages. Native
Go helper or embedded file changes are tracked as build inputs. The running GPP
compiler build is tracked too, so `gpp build` and `gpp run` regenerate output
automatically after compiler changes. `gpp clean` is optional and only needed
when you want to remove the generated workspace explicitly.

Use `gpp doctor` to check the Go toolchain and embedded standard library.

Format GPP source with the shared canonical formatter. It uses four-space
indentation, preserves comments and opaque literal/template content, and
supports CI-friendly check mode:

```bash
gpp fmt examples/hello.gpp
gpp fmt --check ./...
gpp fmt --stdout examples/hello.gpp
```

Use `gpp fiximports` to add missing imports, remove unused named imports, and
resolve package-name clashes when a unique available package matches qualified
names in GPP source. It prefers bundled GPP packages and uses `std`-prefixed
aliases for colliding standard-library imports. It supports `--check` and
`--stdout` modes.

Pass `-emit-go` to `gpp build` when you want the generated Go workspace path
reported for inspection.

GPP tests use the bundled `gpp/test` suite library and ordinary Go test
execution underneath:

```bash
gpp test examples/testing.gpp
gpp test --tag crud examples/testing.gpp
gpp test --priority high examples/testing.gpp
```

The compiler's CI also runs `go test ./...` and
[`scripts/smoke-examples.sh`](scripts/smoke-examples.sh). That smoke test creates
a fresh project with `gpp init`, copies in the complete examples tree, then
runs or builds every example (and executes the GPP testing example). Run it
locally before submitting compiler changes:

```bash
./scripts/smoke-examples.sh
```

Inspect GPP source-level documentation without exposing generated Go:

```bash
gpp doc gpp/http.Server
gpp doc string.TrimSpace
gpp doc --json gpp/http.Server
gpp doc --search template
```

Start the editor language server over standard input/output:

```bash
gpp lsp
```

The server keeps open-document overlays in memory and provides diagnostics,
completion, hover, navigation, references, rename, symbols, formatting, and
signature help without running a Go backend build on every change. Use
`gpp lsp --log=/tmp/gpp-lsp.log` when protocol-side diagnostics are needed;
logs never go to stdout.

## Documentation site

The technical documentation is built with VitePress. It includes a practical
landing page, installation, feature, and tooling guides, compiler notes, and
the specifications mirrored from `spec/` at build time:

```bash
npm install
npm run docs:dev
```

Build and preview the static site locally:

```bash
npm run docs:build
npm run docs:preview
```

Pushes to `main` build and deploy the site through GitHub Pages using the
workflow in `.github/workflows/docs.yml`. In the repository settings, set
Pages → Build and deployment → Source to **GitHub Actions** once.

## Build and run

For a complete project build, use the `build` subcommand. It clears stale
generated source, runs `go mod tidy` to resolve imports, and runs `go build`:

```bash
gpp build examples/hello.gpp
```

Use `run` for the same generation and dependency setup followed by execution:

```bash
gpp run examples/hello.gpp
```

`gpp run` also accepts `.go` files and Go-only directories. Those files go
through the GPP compiler before the generated Go is built and run:

```bash
gpp run ./main.go -- program-argument
gpp run ./cmd/server
```

During `gpp run`, external `.gpp.tpl` sources are watched when used with
`gpp/http.Server`; valid edits reload automatically and invalid edits leave
the previous templates active. Production `gpp build` uses the compiled
template sources without starting a watcher.

Use a separate output directory when switching between standalone examples:

```bash
gpp run -output /tmp/gpp-orm examples/orm.gpp
```

Multiple GPP files can be passed to the same build. For example, the
cross-package example is built and run as one generated project:

```bash
gpp run \
  examples/packages/people.gpp \
  examples/packages/main.gpp
```

GPP and Go can also live in the same build. The mixed-compilation examples
demonstrate both directions:

```bash
gpp run examples/interop/go_from_gpp
gpp run examples/interop/go_imports_gpp
```

The first lets GPP call functions from `native.go`; the second lets ordinary
Go import the generated `example.com/gpp-go-imports-gpp/greeting` package.

The ORM example also resolves its SQLite dependency automatically:

```bash
gpp run -output /tmp/gpp-orm examples/orm.gpp
```

Build an executable at a chosen path with `-o`:

```bash
gpp build -o ./hello examples/hello.gpp
```

Generated Go is written to a stable, per-project workspace under the system
cache. The CLI creates that workspace's `go.mod` with the default module path
`generated`; choose another path with `-module` when local Go package imports
need a real module path. Set `GPP_CACHE` to choose the cache root:

```bash
GPP_CACHE=/var/cache/gpp gpp -module example.com/myapp examples/*.gpp
```

Choose a different generated output directory with `-output`:

```bash
gpp -output build/gpp examples/hello.gpp
```

The standard GPP prelude is available automatically. Disable it for minimal
or diagnostic builds with `-no-prelude`.

The enum example demonstrates implicit and explicit values, grouped enum
declarations, validated conversion, and metadata:

```bash
gpp run examples/enums.gpp
```

Expression-level error fallback is demonstrated by:

```bash
gpp run examples/expr_catch.gpp
```

Class introspection exposes generated `name`, `fields`, `methods`,
`annotations`, `owner`, `type`, `get`, `set`, and `addr` metadata while
preserving ordinary Go structs and stdlib interoperability.

## License

GPP is released under the BSD 3-Clause License.

Copyright (c) 2026 Telga Technologies Pvt Ltd
and GPP contributors.

See [LICENSE](LICENSE) for details.

When redistributing source code from this GPP compiler project, retain the
copyright notice, all three license conditions, and the warranty disclaimer
from [LICENSE](LICENSE).
