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
<tr><td><a href="docs/features/classes.md">Classes</a></td><td><pre><code class="language-go">type User struct { Name string }
func (u *User) Greet() string { return "Hi, " + u.Name }</code></pre></td><td><pre><code class="language-go">class User {
    Name string
    func Greet() string { return "Hi, " + this.Name }
}</code></pre></td></tr>
<tr><td><a href="docs/features/classes.md#access-public-private-and-protected">Access control</a></td><td><pre><code class="language-go">type Account struct {
    Name string
    pin  string // package-private
}</code></pre></td><td><pre><code class="language-go">class Account {
    Name string
    pin string      // class-private
    _balance int    // subclass-protected
}</code></pre></td></tr>
<tr><td><a href="docs/features/classes.md#constructors-init">Constructors</a></td><td><pre><code class="language-go">func NewUser(name string) *User {
    return &amp;User{Name: name}
}</code></pre></td><td><pre><code class="language-go">class User {
    Name string
    func init(name string) { this.Name = name }
}
user := User("Ada")</code></pre></td></tr>
<tr><td><a href="docs/features/multiple-inheritance.md">Multiple inheritance</a></td><td><pre><code class="language-go">type User struct { Name string }
type Audited struct { AuditID string }
type Admin struct { User; Audited }</code></pre></td><td><pre><code class="language-go">class User { Name string }
class Audited { AuditID string }
class Admin : User, Audited {}</code></pre></td></tr>
<tr><td><a href="docs/features/polymorphism.md">Polymorphism</a></td><td><pre><code class="language-go">type Notifier interface { Send() }
type EmailNotifier struct{}
func (EmailNotifier) Send() {}
type App struct { Notifier Notifier }
app := App{Notifier: EmailNotifier{}}</code></pre></td><td><pre><code class="language-go">class Notifier { func Send() {} }
class EmailNotifier : Notifier { func Send() {} }
class App { Notifier Notifier }
app := App(Notifier: EmailNotifier())</code></pre></td></tr>
<tr><td><a href="docs/features/overloading.md">Overloading</a></td><td><pre><code class="language-go">func FormatInt(value int) string { return strconv.Itoa(value) }
func FormatText(value string) string { return value }</code></pre></td><td><pre><code class="language-go">func Format(value int) string { return strconv.Itoa(value) }
func Format(value string) string { return value }</code></pre></td></tr>
<tr><td><a href="docs/features/named-arguments.md">Named arguments and defaults</a></td><td><pre><code class="language-go">func Resize(width, height int) {}
Resize(640, 480)</code></pre></td><td><pre><code class="language-go">func Resize(width int, height int = 480) {}
Resize(width: 640)</code></pre></td></tr>
<tr><td><a href="docs/features/structs.md">Anonymous structs</a></td><td><pre><code class="language-go">user := struct {
    Name string
    Active bool
}{Name: "Ada", Active: true}</code></pre></td><td><pre><code class="language-go">user := struct(
    Name: "Ada",
    Active: true,
)</code></pre></td></tr>
<tr><td><a href="docs/features/enums.md">Enums</a></td><td><pre><code class="language-go">type Status string
const Draft Status = "draft"
const Published Status = "published"</code></pre></td><td><pre><code class="language-go">enum Status string {
    Draft
    Published
}</code></pre></td></tr>
<tr><td><a href="docs/features/classes.md#generics">Generic classes</a></td><td><pre><code class="language-go">type Box[T any] struct { Value T }</code></pre></td><td><pre><code class="language-go">class Box[T] {
    Value T
    func Get() T { return this.Value }
}</code></pre></td></tr>
<tr><td><a href="docs/features/lambdas.md">Lambdas</a></td><td><pre><code class="language-go">active := Filter(users, func(u User) bool {
    return u.Active
})</code></pre></td><td><pre><code class="language-go">active := users.Filter(user =&gt; user.Active)</code></pre></td></tr>
<tr><td><a href="docs/features/extensions.md">Extension methods</a></td><td><pre><code class="language-go">func IsBlank(value string) bool {
    return strings.TrimSpace(value) == ""
}
blank := IsBlank(input)</code></pre></td><td><pre><code class="language-go">extend string {
    func IsBlank() bool { return this.TrimSpace() == "" }
}
blank := input.IsBlank()</code></pre></td></tr>
<tr><td><a href="docs/features/interpolation.md">String interpolation</a></td><td><pre><code class="language-go">message := fmt.Sprintf("Hello %s", user.Name)</code></pre></td><td><pre><code class="language-go">message := "Hello {{user.Name}}"</code></pre></td></tr>
<tr><td><a href="docs/features/regular-expressions.md">Regex switch and captures</a></td><td><pre><code class="language-go">func userID(path string) string {
    match := regexp.MustCompile(`^/users/([^/]+)$`).FindStringSubmatch(path)
    if len(match) &gt; 1 { return match[1] }
    return ""
}</code></pre></td><td><pre><code class="language-go">func userID(path string) string {
    switch path {
case regexp(`^/users/([^/]+)$`):
        return match.Items[1]
    }
    return ""
}</code></pre></td></tr>
<tr><td><a href="docs/features/safe-access.md">Safe access</a></td><td><pre><code class="language-go">var name string
if user != nil { name = user.Name }</code></pre></td><td><pre><code class="language-go">name := user?.Name</code></pre></td></tr>
<tr><td><a href="docs/features/error-fallback.md">Error fallback</a></td><td><pre><code class="language-go">port, err := strconv.Atoi(raw)
if err != nil { port = 8080 }</code></pre></td><td><pre><code class="language-go">port := strconv.Atoi(raw) ?? 8080</code></pre></td></tr>
<tr><td><a href="docs/features/exceptions.md">Exceptions</a></td><td><pre><code class="language-go">func Read() error {
    value, err := Load()
    if err != nil { return err }
    use(value)
    return nil
}</code></pre></td><td><pre><code class="language-go">func Read() {
    try {
        value := Load()
        use(value)
    } catch os.PathError, os.SyscallError err {
        log.Println(err)
    } finally { release() }
}</code></pre></td></tr>
<tr><td><a href="docs/features/conditional-expressions.md">Conditional expressions</a></td><td><pre><code class="language-go">var label string
if enabled { label = "on" } else { label = "off" }</code></pre></td><td><pre><code class="language-go">label := enabled ? "on" : "off"</code></pre></td></tr>
<tr><td><a href="docs/features/operators.md">Operators</a></td><td><pre><code class="language-go">if !enabled { enabled = loadEnabled() }</code></pre></td><td><pre><code class="language-go">enabled ||= loadEnabled()</code></pre></td></tr>
<tr><td><a href="docs/guide/language.md#typed-slices-and-arrays">Typed slice literals</a></td><td><pre><code class="language-go">scores := []int{3, 1, 2}
empty := []int{}</code></pre></td><td><pre><code class="language-go">scores := int[3, 1, 2]
empty := int[]</code></pre></td></tr>
<tr><td><a href="docs/features/annotations.md">ORM metadata</a></td><td><pre><code class="language-go">type Employee struct {
    Name string `db:"employee_name"`
}</code></pre></td><td><pre><code class="language-go">class Employee : orm.Model @{orm.Table("employees")} {
    Name string @{orm.Column("employee_name")}
}</code></pre></td></tr>
<tr><td><a href="docs/features/serialization.md">Generated serialization</a></td><td><pre><code class="language-go">data, err := json.Marshal(user)</code></pre></td><td><pre><code class="language-go">class User @{encoding.Serializable} { Name string }
data := user.ToJSON()</code></pre></td></tr>
<tr><td><a href="docs/features/static-methods.md">Static methods and `self`</a></td><td><pre><code class="language-go">func NewUser(name string) *User {
    return &amp;User{Name: name}
}
user := NewUser("Ada")</code></pre></td><td><pre><code class="language-go">class EntityFactory {
    static func Create(name string) *self {
        return self(name)
    }
}
class User : EntityFactory {
    Name string
    func init(name string) { this.Name = name }
}
user := User.Create("Ada")</code></pre></td></tr>
<tr><td><a href="docs/features/polymorphism.md#define-a-shared-contract">Interfaces</a></td><td><pre><code class="language-go">type Greeter interface {
    Greet() string
}</code></pre></td><td><pre><code class="language-go">interface Greeter {
    Greet() string
}</code></pre></td></tr>
</tbody>
</table>

### Language features

- **[Classes](docs/features/classes.md)** — Group fields and methods around an
  implicit `this`, with concise construction and generated Go structs.
- **[Static methods](docs/features/static-methods.md)** — Put
  type-level operations on a class and provide named ways to construct values.
- **[Polymorphism](docs/features/polymorphism.md)** — Use class values through
  compatible base types and interfaces, including when calling methods.
- **[Class inheritance](docs/features/multiple-inheritance.md)** — Compose
  behavior from multiple base classes, with qualified access when members conflict.
- **[Overloaded functions](docs/features/overloading.md)** — Reuse a function or method
  name for different arities and statically distinguishable argument types.
- **[Named arguments and defaults](docs/features/named-arguments.md)** — Make
  call sites clearer and omit arguments that have a declared default.
- **[Anonymous structs](docs/features/structs.md)** — Pass composite values
  without declaring one-off structs for every function boundary.
- **[Enums](docs/features/enums.md)** — Define typed value sets with validation,
  ordered members, and exhaustive switch checking.
- **[Generic classes and functions](spec/generic-classes.md)** — Reuse
  type-safe classes and functions across value types, with Go-compatible type
  constraints and explicit constructor type arguments.
- **[Lambdas and the prelude](docs/features/lambdas.md)** — Write concise
  functions and use familiar collection, string, and map helpers.
- **[Typed slices and arrays](docs/guide/language.md#typed-slices-and-arrays)** —
  Declare slices, nested slices, fixed arrays, and empty slices with their type
  written once.
- **[Extension methods](docs/features/extensions.md)** — Add compile-time
  methods to existing types, including several types in one extension block.
- **[String interpolation](docs/features/interpolation.md)** — Embed values in
  double-quoted strings, with formatting and `String()` support. Raw strings
  retain their literal Go behavior.
- **[Regular expressions](docs/features/regular-expressions.md)** — Compile
  and use regular expressions through concise prelude helpers.
- **[Safe access](docs/features/safe-access.md)** — Use `?.` to access members
  of nullable class values without repeating explicit nil checks.
- **[Error fallback](docs/features/error-fallback.md)** — Use `??` to
  evaluate a fallback only when the value on its left is absent or erroneous.
- **[Exception handling](docs/features/exceptions.md)** — Keep Go-style error
  values while adding `throw`, `try`, typed `catch`, and `finally` syntax.
- **[Annotations and introspection](docs/features/annotations.md)** — Declare
  typed metadata, validate its targets, and inspect it at runtime.
- **[Program exit hook](docs/features/at-exit.md)** — Register `atExit` work
  that runs during normal program shutdown.

### Application features and standard library

- **[Serialization](docs/features/serialization.md)** — Generate JSON, YAML,
  and GOB conversion methods from class annotations and field metadata.
- **[HTTP servers and routes](docs/features/http.md)** — Build servers with
  annotated routing, request binding, middleware, and lifecycle hooks.
- **[OpenAPI, Swagger, and OAuth](docs/features/api-documentation.md)** —
  Generate API documentation and interactive Swagger UI, with OAuth/OIDC support.
- **[Typed SQL queries](docs/features/sql.md)** — Return scalars, anonymous or
  named structs, or models from full SQL statements.
- **[ORM models](docs/features/orm.md)** — Map annotated models to tables and
  use model-oriented queries and persistence hooks.
- **[Embedded assets](docs/features/embedded-assets.md)** — Include files and
  directories in the program through source-level declarations.
- **[Cron scheduling](docs/guide/standard-library/cron.md)** — Schedule
  annotated functions or dynamic jobs with explicit start and stop controls.
- **[Experimental packages](docs/guide/standard-library/exp.md)** — Explore
  experimental packages, including the HTTP client and durable work queue.
- **[Suite-based tests](docs/features/testing.md)** — Organize tests into
  suites, methods, and annotations, then run them through `gpp test`.
- **[Typed templates](docs/features/templates.md)** — Define HTML/XML templates
  as functions and render them with Go's `html/template` protections.
- **[External template reloads](docs/features/template-reload.md)** — Reload
  `.gpp.tpl` files during development without rebuilding the server.

### Go compatibility and tooling

- **[Go compatibility](docs/features/packages.md)** — Use ordinary Go imports
  and dotted GPP packages mapped to module paths; standalone programs can omit
  `package main`.
- **[Go and GPP interop](docs/features/interop.md)** — Call Go from GPP
  and GPP from Go while compiling both languages in one project.
- **[Project CLI](docs/features/project-cli.md)** — Initialize, build, run,
  test, format, and inspect GPP projects with the `gpp` command.
- **[Formatter](docs/features/formatter.md)** — Format GPP syntax consistently
  and check formatting in CI.
- **[Source documentation](docs/features/source-docs.md)** — Read declarations
  and API documentation directly from GPP source.
- **[Language server](docs/features/language-server.md)** — Get editor
  diagnostics, completion, navigation, semantic highlighting, and quick fixes.

### Visual Studio Code

The [GPP VS Code extension](https://github.com/telgatech/gpp-vscode) provides
GPP syntax highlighting, snippets, formatting, and optional language-server
support for diagnostics, completion, and navigation.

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
landing page, getting-started and language guides, compiler/tooling notes, and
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
