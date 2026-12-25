# `gpp/tpl`

`gpp/tpl` renders GPP templates using typed arguments and Go's template execution model. Templates can be declared in source or loaded from `.gpp.tpl` files, composed through layouts, and served by the HTTP package.

## Why use it

HTML often mixes presentation with application logic. Templates provide an explicit presentation layer, while typed template parameters make the data expected by a page visible in the source. GPP templates retain Go template execution semantics and can be used without adopting a separate web framework.

## Side by side: render a page

GPP connects a typed template declaration to its invocation. Select the Go tab to compare it with explicit `html/template` setup:

::: code-group

```go [GPP]
class Post { Title string }

template Page(post Post) {
	<h1>{{.Title}}</h1>
}

var output bytes.Buffer
TypedTemplates.Page(&output, Post(Title: "Hello"))
```

```go [Go]
tmpl := template.Must(template.New("page").Parse(`<h1>{{.Title}}</h1>`))
err := tmpl.Execute(&output, post)
```

:::

## The `TypedTemplates` namespace

`template` is a recognized GPP declaration keyword, not a function call or a
string passed to a registration API. This lets a template be written in the
same source file as the code that uses it, with a function-like signature that
makes its inputs and purpose clear:

```go
template Page(post Post) {
	<h1>{{.Title}}</h1>
}

TypedTemplates.Page(&output, post)
```

The body accepts HTML or XML markup directly; you do not wrap it in quotes or
escape it into a string. That gives a similar inline-markup convenience to
JSX, while keeping GPP template bodies in Go's `html/template` syntax and
using its standard actions to access template data.

Here `Page` declares a renderer that expects a `Post`; the template body uses
that value as `.`. The declaration can live in a `.gpp` file or in a dedicated
`.gpp.tpl` file.

`TypedTemplates` is GPP's generated namespace for compile-time templates. You
do not construct it or register each source template by hand: every template
known at compile time is exposed as a statically typed method under its name.
For example, `template Page(post Post)` provides
`TypedTemplates.Page(...)`. In another package, call it through the importing
package, such as `blog.TypedTemplates.Page(...)`. GPP checks the template name,
argument count, and argument types during compilation.

Import `gpp/tpl` separately for runtime operations such as `tpl.Execute`,
`tpl.Funcs`, and `tpl.Path` annotations.

Every generated template function takes an `io.Writer` as its first argument,
followed by the values declared in the template signature. The source-level
binding has a signature equivalent to:

```go
func Page(w io.Writer, post Post) error
```

That writer-first rule applies even to templates with no data parameters. It
lets a template render directly to a buffer, file, or HTTP response without
building an intermediate string. The renderer returns an error; GPP
propagates it automatically when the call does not capture it:

```go
var output bytes.Buffer
TypedTemplates.Page(&output, Post(Title: "Hello"))
```

Use `tpl.Execute(writer, name, args...)` when the template name is only known
at runtime. Runtime-loaded templates do not receive statically generated
`TypedTemplates.Name` members.

::: warning Template bodies are not statically type-checked

The compiler validates the template body's `html/template` syntax, and direct
calls to generated renderers get ordinary compile-time argument checking. It
does **not** yet check expressions inside the body against the declared
parameter types—for example, whether `.Title` exists on `Post`.
`html/template` reports those data-access errors when the template executes.
Static checking of template-body expressions against the declared types is
planned.

:::

## Layouts, paths, and functions

```go
template Layout() {
	<html><body><main>{{body}}</main></body></html>
}

template Listing(title string): Layout {
	<h1>{{.}}</h1>
}

tpl.Funcs.Add("upper", strings.ToUpper)
TypedTemplates.Listing(&output, "Bicycles")
```

## Bind a template to a URL path

Use the `tpl.Path` annotation when a GPP-declared template should be selected
by the incoming URL path. The annotation records a route-shaped pattern on the
template; it does not register an HTTP handler by itself. For traditional Go
`html/template` sets passed through `http.Server.Template`, define named Go
templates with route-shaped names instead; see the [HTTP guide](/library/http#templates-and-error-pages). For example, this GPP template is associated with any `/posts/{id}` request:

```go
template PostPage(post Post) @{tpl.Path("/posts/{id}")} {
	<h1>{{.Title}}</h1>
}
```

When `http.Server.Template` is nil, `ctx.HTML(200, post)` uses the current
request path to find the matching `tpl.Path` annotation, supplies the matched
path parameters, and writes the rendered template as an HTML response. If no
template matches, it returns an error to the handler. The handler does not need
to pass `ctx.Request.URL.Path` itself:

```go
class App : http.Server {
	func ShowPost(ctx *http.Context) error @{http.GET("/posts/{id}")} {
		post := LoadPost(ctx.Param("id"))
		return ctx.HTML(200, post)
	}
}
```

When the handler already knows which template it wants, pass its declared name
as `key`:

```go
return ctx.HTML(200, post, "PostPage")
```

The helper defaults to status 200. Set `status` directly when needed, as in
`ctx.HTML(404, data, "NotFound")`. The corresponding
non-HTTP API is `tpl.Execute(writer, key, args...)`, where `key` can be a
template name, a URL path matched by `tpl.Path`, or inline template source.
Typed calls such as `TypedTemplates.PostPage(writer, post)` remain available when the
template is known at compile time. For path matching rules and parameter
access, see the [template specification](/reference/specifications/tpl).

External template files can be watched during development when using the
watch tooling.

See the [template specification](/reference/specifications/tpl), [HTTP integration](/reference/specifications/tpl.http), [watch support](/reference/specifications/tpl.watch), and [ad hoc templates](/reference/specifications/tpl.adhoc).

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/tpl`. This section lists exported declarations and their source signatures.

### Functions

#### `Execute`


```gpp
func Execute(writer io.Writer, key string, args ...any) error
```
Defined in [tpl.gpp:175](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L175).

#### `ExecuteIn`


```gpp
func ExecuteIn(scope string, writer io.Writer, key string, args ...any) error
```
Defined in [tpl.gpp:186](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L186).

#### `HasIn`


```gpp
func HasIn(scope string, name string) bool
```
Defined in [tpl.gpp:179](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L179).

#### `LoadDir`


```gpp
func LoadDir(source any) error
```
Defined in [tpl.gpp:414](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L414).

#### `LoadDirIn`


```gpp
func LoadDirIn(scope string, source any) error
```
Defined in [tpl.gpp:418](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L418).

#### `LoadFile`


```gpp
func LoadFile(source any, names ...string) error
```
Defined in [tpl.gpp:388](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L388).

#### `LoadFileIn`


```gpp
func LoadFileIn(scope string, source any, names ...string) error
```
Defined in [tpl.gpp:392](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L392).

#### `ManagedSourcePaths`


```gpp
func ManagedSourcePaths() []string
```
Defined in [tpl.gpp:233](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L233).

#### `Param`


```gpp
func Param(name string) string
```
Defined in [tpl.gpp:333](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L333).

#### `Register`


```gpp
func Register(name string, pattern string, render templateRenderer) error
```
Defined in [tpl.gpp:151](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L151).

#### `RegisterIn`


```gpp
func RegisterIn(scope string, name string, pattern string, render templateRenderer) error
```
Defined in [tpl.gpp:155](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L155).

#### `RegisterManaged`


```gpp
func RegisterManaged(name string, pattern string, source string, render templateRenderer) error
```
Defined in [tpl.gpp:212](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L212).

#### `RegisterManagedIn`


```gpp
func RegisterManagedIn(scope string, name string, pattern string, source string, render templateRenderer) error
```
Defined in [tpl.gpp:216](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L216).

#### `Reload`


```gpp
func Reload() error
```
Defined in [tpl.gpp:250](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L250).

#### `ReloadIn`


```gpp
func ReloadIn(scope string) error
```
Defined in [tpl.gpp:270](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L270).

#### `Render`

Render is retained as a source-compatible alias for older GPP programs.


```gpp
func Render(writer io.Writer, key string, args ...any) error
```
Defined in [tpl.gpp:207](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L207).

### Annotations

#### `Path`


```gpp
annotation Path(pattern string) on template
```
Defined in [tpl.gpp:19](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L19).

### Values

#### `Funcs`


```gpp
var Funcs = functionRegistry{values: map[string]any{}}
```
Defined in [tpl.gpp:54](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/tpl/tpl.gpp#L54).

<!-- generated-library-api:end -->
