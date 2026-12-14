# GPP examples

Most standalone `.gpp` files can be compiled with:

```bash
gpp examples/<name>.gpp
(cd .gpp && go run .)
```

For a complete build or run, use the CLI subcommands. They clear stale
generated source and resolve Go dependencies automatically:

```bash
gpp build examples/hello.gpp
gpp run examples/hello.gpp
```

The examples cover:

- `hello.gpp` — classes, methods, implicit `this`, imports, and interpolation.
- `classes.gpp` — constructors for a class, a single-parent child, and a
  multiple-parent child using `super(...)` and `super[Parent](...)`.
- `assignments.gpp` — arithmetic, bitwise, and shift compound assignments.
- `or_assignment.gpp` — `||=` defaults boolean values when false and pointer values when nil.
- `operators.gpp` — compound assignments, increment/decrement, boolean/nil `||=`, ternary expressions, safe access, and multi-result error fallback with `??`.
- `multi_error_fallback.gpp` — chained error fallback for functions returning multiple values.
- `foo.gpp` — import and call the companion `foo.bar.gpp` package by its GPP
  logical name; the compiler supplies the generated Go path internally.
- `constructors.gpp` — positional and named construction.
- `init_constructors.gpp` — overloaded `init` constructors selected by
  argument type and count, including a constructor with multiple arguments.
- `generics.gpp` — generic `Stack[T]`, constrained `Index[K comparable, V]`,
  multi-parameter `Pair[A, B]`, explicit type arguments, and methods whose
  fields and signatures use those parameters; also generic free and static
  functions.
- `containers.gpp` — typed containers from the bundled `gpp/container` package,
  storing primitive values, classes, named structs, and anonymous structs.
- `cache.gpp` — an experimental typed cache with GOB serialization, TTLs, and
  load-on-miss behavior.
- `static_methods.gpp` — class-qualified factory and parsing methods.
- `inheritance.gpp` — multiple parent fields and methods, overrides dispatched
  through both parent types, and qualified parent access.
- `composition_conflicts.gpp` — conflicting parent fields and methods,
  per-parent `super` initialization, override dispatch, and typed overloads.
- `imports.gpp` — ordinary grouped Go imports and aliases.
- `overloading.gpp` — method/function overloading, typed overloads, named calls,
  and default parameters.
- `polymorphism.gpp` — derived instances flowing through base-typed variables,
  parameters, results, and fields; virtual dispatch and shared mutation.
- `safe_access.gpp` — explicit `?.` safe access for nullable class values.
- `structs.gpp` — named and anonymous structs flowing through function
  parameters and return values.
- `interfaces.gpp` — concise named interface declarations and implicit Go
  interface satisfaction.
- `introspection.gpp` — runtime class names, parent classes, inherited field
  ownership and access, method and parameter metadata, and annotation lookup.
- `extension_methods.gpp` — extensions on strings and GPP classes.
- `multi_extension.gpp` — one extension block shared by strings and slices,
  including a generic extension method.
- `enums.gpp` — typed enum declarations, explicit values, lookup, iteration,
  and JSON encoding.
- `annotations.gpp` — declared annotations, target restrictions, field/method
  usage, and annotation introspection.
- `annotation_inheritance.gpp` — direct class annotations, inherited field and
  method metadata, original owners, parameter annotations, and unannotated
  overrides.
- `orm.gpp` — a mini in-memory SQLite app with annotated `Employee` and
  `Department` models, CRUD, condition-based queries, ordering and paging, and
  a full-SQL employee query joined to departments with `orm.Get` and
  `orm.Select`.
  It uses the pure-Go `modernc.org/sqlite` driver; `gpp build` and `gpp run`
  resolve it through `go mod tidy`.
  Query filters use numbered `$1`, `$2`, ... placeholders shared by SQLite and
  PostgreSQL. Generic scalar and struct SQL results are demonstrated in
  `sql.gpp`.
- `http_basic.gpp` — a small HTTP server with one annotated GET route that
  returns a plain text response.
- `sql.gpp` — direct full-SQL access through `gpp/sql`, with typed scalar and
  struct results, the shared `Executor` interface, and queries through both a
  database handle and an active transaction.
- `csv.gpp` — streaming CSV rows into a class with an `init` and `_afterInit`,
  or directly into an anonymous struct.
- `prelude.gpp` — implicit slice, string, and map helpers from the GPP prelude.
- `lambdas.gpp` — expression and block lambdas, contextual typing, explicit
  parameter types, ordinary function arguments, and closure capture.
- `exceptions.gpp` — automatic trailing-error promotion, `throw`, typed,
  multi-type, and catch-all handlers, `finally`, custom GPP errors, and
  explicit error capture.
- `cron.gpp` — related annotated jobs grouped on a `cron.Cron` instance,
  explicit startup, context-aware callbacks, and graceful shutdown.
- `queue.gpp` — durable messages with priorities and bounded draining;
  retries and dead-letter handling are checked in `tests/queue.gpp`.
- `workflow.gpp` — order fulfillment across durable workflow steps; process
  crash recovery is tested in `tests/workflow.gpp`.
- `todo-app.gpp` — a server-rendered SQLite todo app with a JSON API, OpenAPI
  and Swagger UI, ORM static query methods with exception-based error handling,
  and a context-aware cron cleanup job.
- `accounts.gpp` — an experimental SQLite-backed `gpp/exp/http.Accounts` service
  with an application `_notify` hook, automatic verification/welcome/reset/deletion
  emails, account lifecycle hooks, a sign-in aware landing page, and a profile
  page with password management. It uses a server-configured admin policy. It can
  enable email OTP and authenticator TOTP with a stable `GPP_ACCOUNTS_OTP_KEY`,
  require enrollment app-wide with `GPP_ACCOUNTS_REQUIRE_2FA=true`, and enable
  optional JWT bearer sign-in with `GPP_ACCOUNTS_JWT_KEY`. The
  example prints notifications to the console; run it with `GPP_ADMIN_EMAIL=you@example.com`.
- `todo-app.go` — the standard Go counterpart to `todo-app.gpp`, with the same
  pages, SQLite model, API routes, OpenAPI document, and cleanup job. It uses
  package-level functions instead of app/store types, and `modernc.org/sqlite`;
  see the file header for run instructions.
- `expr_catch.gpp` — error-only `??` fallbacks, chaining, and a successful nil
  result that passes through without evaluating the fallback.
- `testing.gpp` — `test.Suite` lifecycle, inherited assertion helpers, suite,
  tag, and priority discovery through `gpp test`.
- `embed.gpp` — source-level file and directory embedding with rooted `fs.FS`
  and `[]byte` values using standard Go filesystem APIs.
- `tpl.gpp` — typed template declarations, standard `html/template` actions,
  typed `TypedTemplates.Name` rendering, dynamic `tpl.Execute`, path metadata, ad-hoc
  source execution, and registered template functions.
- `tpl_external.gpp.tpl` — an external template source compiled alongside the
  GPP application template example.
- `serialization.gpp` — opt-in JSON/YAML/GOB serialization, generated class
  methods, renamed fields, ignored fields, and omitted empty fields. YAML uses
  `gopkg.in/yaml.v3`; run `go get gopkg.in/yaml.v3` in the generated module
  before running it.
- `slices.gpp` — typed slice and array literals, nested slices, generic and
  inherited class elements, and slice operations including append, range
  slicing, deletion, search, sorting, and zip.
- `string_interpolation.gpp` — basic and formatted interpolation, raw
  multiline strings, and escaped delimiters for generated template source.
- `regexp.gpp` — `string.CompileRegex()`, `regexp(pattern)`, and regex switch
  captures through `match.Items` and named capture fields.
- `interop/` — a Go-only reference project that checks `gpp build` on existing
  Go source, plus examples showing Go and GPP code calling across package
  boundaries.
- `http.gpp` — an advanced example of the bundled `gpp/http` module with an inherited server,
  annotated HTTP and WebSocket handlers, path parameters, status-aware JSON and text responses,
  standard `html/template` views selected by name or `{id}` path pattern,
  custom error templates, request context values, lifecycle hooks, graceful
  shutdown, configurable ports, copyable flash-toast markup and script, path and hostname mounts for independent route
  classes, and opt-in OpenAPI JSON plus self-contained Swagger UI endpoints
  under the configured prefix.
- `blog/` — a dummy company landing page at `/` alongside a mountable Markdown
  blog with frontmatter-driven posts, automatic author and tag archives,
  search, a sitemap, and shared site templates. Its blog uses a responsive card
  grid with optional frontmatter cover images. Run it from the repository root
  with `(cd examples/blog && gpp run .)`.
- `html_template.gpp` — passes a standard `html/template` set to
  `http.Context` and matches a `/users/{id}` definition against `/users/123`.
- `sse.gpp` — a GET endpoint that streams periodic multiline events with
  incrementing IDs and retry delay using the optional `http.SSE` marker.
- `oauth.gpp` — the bundled `gpp/http` OAuth/OIDC login flow with a built-in
  provider, PKCE, callback state, normalized identity, and login/error hooks.

The `foo` dotted-package example is compiled as a pair:

```bash
gpp run examples/foo.gpp examples/foo.bar.gpp
```

The `packages/` example is also compiled as a pair:

```bash
gpp examples/packages/people.gpp examples/packages/main.gpp
(cd .gpp && go run .)
```

It demonstrates logical dotted packages and a qualified cross-package class
constructor. The CLI uses the default `generated` module path; pass `-module`
when the example imports a different generated module path.
