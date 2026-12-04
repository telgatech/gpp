# Runnable examples

These examples are copied directly from the repository source during the docs build. Each page includes complete source files with copy buttons and the command to run the example from a repository checkout.

## Language features

- [Annotation inheritance](/build/examples/annotation-inheritance-gpp) — direct class annotations, inherited field and method metadata, original owners, parameter annotations, and unannotated overrides.
- [Annotations](/build/examples/annotations-gpp) — declared annotations, target restrictions, field/method usage, and annotation introspection.
- [Compound assignments](/build/examples/assignments-gpp) — arithmetic, bitwise, and shift compound assignments.
- [Classes and inheritance](/build/examples/classes-gpp) — constructors for a class, a single-parent child, and a multiple-parent child using `super(...)` and `super[Parent](...)`.
- [Constructors](/build/examples/constructors-gpp) — positional and named construction.
- [Enums](/build/examples/enums-gpp) — typed enum declarations, explicit values, lookup, iteration, and JSON encoding.
- [Exception handling](/build/examples/exceptions-gpp) — automatic trailing-error promotion, `throw`, typed, multi-type, and catch-all handlers, `finally`, custom GPP errors, and explicit error capture.
- [Catch errors in expressions](/build/examples/expr-catch-gpp) — error-only `??` fallbacks, chaining, and a successful nil result that passes through without evaluating the fallback.
- [Extension methods](/build/examples/extension-methods-gpp) — extensions on strings and GPP classes.
- [Generics](/build/examples/generics-gpp) — generic `Stack[T]`, constrained `Index[K comparable, V]`, multi-parameter `Pair[A, B]`, explicit type arguments, and methods whose fields and signatures use those parameters; also generic free and static functions.
- [Hello, GPP](/build/examples/hello-gpp) — classes, methods, implicit `this`, imports, and interpolation.
- [Multiple inheritance](/build/examples/inheritance-gpp) — multiple parent fields and methods, overrides dispatched through both parent types, and qualified parent access.
- [Constructor overloading](/build/examples/init-constructors-gpp) — overloaded `init` constructors selected by argument type and count, including a constructor with multiple arguments.
- [Interfaces](/build/examples/interfaces-gpp) — concise named interface declarations and implicit Go interface satisfaction.
- [Annotation introspection](/build/examples/introspection-gpp) — runtime class names, parent classes, inherited field ownership and access, method and parameter metadata, and annotation lookup.
- [Lambdas](/build/examples/lambdas-gpp) — expression and block lambdas, contextual typing, explicit parameter types, ordinary function arguments, and closure capture.
- [Error fallback with multiple results](/build/examples/multi-error-fallback-gpp) — chained error fallback for functions returning multiple values.
- [Multi-type extension methods](/build/examples/multi-extension-gpp) — one extension block shared by strings and slices, including a generic extension method.
- [Operators](/build/examples/operators-gpp) — compound assignments, increment/decrement, boolean/nil `||=`, ternary expressions, safe access, and multi-result error fallback with `??`.
- [Conditional defaults](/build/examples/or-assignment-gpp) — `||=` defaults boolean values when false and pointer values when nil.
- [Function and method overloading](/build/examples/overloading-gpp) — method/function overloading, typed overloads, named calls, and default parameters.
- [Polymorphism](/build/examples/polymorphism-gpp) — derived instances flowing through base-typed variables, parameters, results, and fields; virtual dispatch and shared mutation.
- [Regular expressions](/build/examples/regexp-gpp) — `string.CompileRegex()`, `regexp(pattern)`, and regex switch captures through `match.Items` and named capture fields.
- [Safe access](/build/examples/safe-access-gpp) — explicit `?.` safe access for nullable class values.
- [Slices and arrays](/build/examples/slices-gpp) — typed slice and array literals, nested slices, generic and inherited class elements, and slice operations including append, range slicing, deletion, search, sorting, and zip.
- [Static methods](/build/examples/static-methods-gpp) — class-qualified factory and parsing methods.
- [String interpolation](/build/examples/string-interpolation-gpp) — basic and formatted interpolation, raw multiline strings, and escaped delimiters for generated template source.
- [Structs](/build/examples/structs-gpp) — named and anonymous structs flowing through function parameters and return values.
## Packages and interop

- [Import a dotted GPP package](/build/examples/foo-gpp) — import and call the companion `foo.bar.gpp` package by its GPP logical name; the compiler supplies the generated Go path internally. The page also includes its companion resource files: `foo.bar.gpp`.
- [Go imports](/build/examples/imports-gpp) — ordinary grouped Go imports and aliases.
- [Dotted packages](/build/examples/packages) — A two-file example of logical dotted packages and a qualified cross-package class constructor.
- [GPP calling Go](/build/examples/interop-go-from-gpp) — Call native Go functions from GPP and catch a Go error as a GPP exception.
- [Go importing GPP](/build/examples/interop-go-imports-gpp) — Import a GPP package from Go, use its Greeting class, and handle returned errors in Go.
## Standard library

- [Typed cache](/build/examples/cache-gpp) — an experimental typed cache with GOB serialization, TTLs, and load-on-miss behavior.
- [Generic containers](/build/examples/containers-gpp) — typed `Set`, `Stack`, `Queue`, `Deque`, `List`, and comparator-based `PriorityQueue` from the bundled `gpp/container` package.
- [Scheduled jobs](/build/examples/cron-gpp) — related annotated jobs grouped on a `cron.Cron` instance, explicit startup, context-aware callbacks, and graceful shutdown.
- [CSV parsing](/build/examples/csv-gpp) — streaming CSV rows into a class with an `init` and `_afterInit`, or directly into an anonymous struct.
- [Embedded assets](/build/examples/embed-gpp) — source-level file and directory embedding with rooted `fs.FS` and `[]byte` values using standard Go filesystem APIs. The page also includes its companion resource files: `embed_assets/index.html`, `embed_schema.sql`.
- [HTML templates](/build/examples/html-template-gpp) — passes a standard `html/template` set to `http.Context` and matches a `/users/{id}` definition against `/users/123`.
- [HTTP server](/build/examples/http-gpp) — the bundled `gpp/http` module with an inherited server, annotated HTTP and WebSocket handlers, path parameters, status-aware JSON and text responses, standard `html/template` views selected by name or `{id}` path pattern, custom error templates, request context values, lifecycle hooks, graceful shutdown, configurable ports, copyable flash-toast markup and script, path and hostname mounts for independent route classes, and opt-in OpenAPI JSON plus self-contained Swagger UI endpoints under the configured prefix.
- [OAuth and OIDC](/build/examples/oauth-gpp) — the bundled `gpp/http` OAuth/OIDC login flow with a built-in provider, PKCE, callback state, normalized identity, and login/error hooks.
- [ORM models](/build/examples/orm-gpp) — a mini in-memory SQLite app with annotated `Employee` and `Department` models, CRUD, condition-based queries, ordering and paging, and a full-SQL employee query joined to departments with `orm.Get` and `orm.Select`. It uses the pure-Go `modernc.org/sqlite` driver; `gpp build` and `gpp run` resolve it through `go mod tidy`. Query filters use numbered `$1`, `$2`, ... placeholders shared by SQLite and PostgreSQL. Generic scalar and struct SQL results are demonstrated in `sql.gpp`.
- [GPP prelude](/build/examples/prelude-gpp) — implicit slice, string, and map helpers from the GPP prelude.
- [Durable work queue](/build/examples/queue-gpp) — durable messages with priorities and bounded draining; retries and dead-letter handling are checked in `tests/queue.gpp`.
- [Serialization](/build/examples/serialization-gpp) — opt-in JSON/YAML/GOB serialization, generated class methods, renamed fields, ignored fields, and omitted empty fields. YAML uses `gopkg.in/yaml.v3`; run `go get gopkg.in/yaml.v3` in the generated module before running it.
- [Typed SQL queries](/build/examples/sql-gpp) — direct full-SQL access through `gpp/sql`, with typed scalar and struct results, the shared `Executor` interface, and queries through both a database handle and an active transaction.
- [Server-sent events](/build/examples/sse-gpp) — a GET endpoint that streams periodic multiline events with incrementing IDs and retry delay using the optional `http.SSE` marker.
- [Typed templates](/build/examples/tpl-gpp) — typed template declarations, standard `html/template` actions, static `tpl.Name` execution, dynamic `tpl.Execute`, path metadata, ad-hoc source execution, and registered template functions. The page also includes its companion resource files: `tpl_external.gpp.tpl`.
- [Durable workflows](/build/examples/workflow-gpp) — order fulfillment across durable workflow steps; process crash recovery is tested in `tests/workflow.gpp`.
## Applications and testing

- [User accounts](/build/examples/accounts-gpp) — an experimental SQLite-backed `gpp/exp/http.Accounts` service with an application `_notify` hook, automatic verification/welcome/reset/deletion emails, account lifecycle hooks, a sign-in aware landing page, and a profile page with password management. It uses a server-configured admin policy. It can enable email OTP and authenticator TOTP with a stable `GPP_ACCOUNTS_OTP_KEY`, require enrollment app-wide with `GPP_ACCOUNTS_REQUIRE_2FA=true`, and enable optional JWT bearer sign-in with `GPP_ACCOUNTS_JWT_KEY`. The example prints notifications to the console; run it with `GPP_ADMIN_EMAIL=you@example.com`.
- [Todo application](/build/examples/todo-app-gpp) — a server-rendered SQLite todo app with a JSON API, OpenAPI and Swagger UI, ORM static query methods with exception-based error handling, and a context-aware cron cleanup job.
- [Suite-based tests](/build/examples/testing-gpp) — `test.Suite` lifecycle, inherited assertion helpers, suite, tag, and priority discovery through `gpp test`.
