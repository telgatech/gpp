# Runnable examples

The example pages show complete source files and the command to run each example from a repository checkout.

## Language

- [Hello, GPP](/examples/hello-gpp) — classes, methods, implicit `this`, imports, and interpolation.
- [Structs](/examples/structs-gpp) — named and anonymous structs flowing through function parameters and return values.
- [Classes and inheritance](/examples/classes-gpp) — constructors for a class, a single-parent child, and a multiple-parent child using `super(...)` and `super[Parent](...)`.
- [Constructors](/examples/constructors-gpp) — positional and named construction.
- [Slices and arrays](/examples/slices-gpp) — typed slice and array literals, nested slices, generic and inherited class elements, and slice operations including append, range slicing, deletion, search, sorting, and zip.
- [Compound assignments](/examples/assignments-gpp) — arithmetic, bitwise, and shift compound assignments.
- [Conditional defaults](/examples/or-assignment-gpp) — `||=` defaults boolean values when false and pointer values when nil.
- [Operators](/examples/operators-gpp) — compound assignments, increment/decrement, boolean/nil `||=`, ternary expressions, safe access, and multi-result error fallback with `??`.
- [String interpolation](/examples/string-interpolation-gpp) — basic and formatted interpolation, raw multiline strings, and escaped delimiters for generated template source.
- [Enums](/examples/enums-gpp) — typed enum declarations, explicit values, lookup, iteration, and JSON encoding.
- [Interfaces](/examples/interfaces-gpp) — concise named interface declarations and implicit Go interface satisfaction.
- [Model a domain with classes](/examples/classes) — Model a domain with classes.
- [Represent a process with enums](/examples/enums) — Represent a process with enums.
- [Safe access](/examples/safe-access-gpp) — explicit `?.` safe access for nullable class values.
- [Exception handling](/examples/exceptions-gpp) — automatic trailing-error promotion, `throw`, typed, multi-type, and catch-all handlers, `finally`, custom GPP errors, and explicit error capture.
- [Catch errors in expressions](/examples/expr-catch-gpp) — error-only `??` fallbacks, chaining, and a successful nil result that passes through without evaluating the fallback.
- [Error fallback with multiple results](/examples/multi-error-fallback-gpp) — chained error fallback for functions returning multiple values.
- [Work safely with optional data](/examples/optional-data) — Work safely with optional data.
- [Handle errors where you can recover](/examples/exceptions) — Handle errors where you can recover.
- [Provide fallbacks for failed operations](/examples/fallbacks) — Provide fallbacks for failed operations.
- [Regular expressions](/examples/regexp-gpp) — `string.CompileRegex()`, `regexp(pattern)`, and regex switch captures through `match.Items` and named capture fields.
- [Extension methods](/examples/extension-methods-gpp) — extensions on strings and GPP classes.
- [Generics](/examples/generics-gpp) — generic `Stack[T]`, constrained `Index[K comparable, V]`, multi-parameter `Pair[A, B]`, explicit type arguments, and methods whose fields and signatures use those parameters; also generic free and static functions.
- [Lambdas](/examples/lambdas-gpp) — expression and block lambdas, contextual typing, explicit parameter types, ordinary function arguments, and closure capture.
- [Match text with regular expressions](/examples/regular-expressions) — Match text with regular expressions.
- [Write reusable generic code](/examples/generics) — Write reusable generic code.
- [Function and method overloading](/examples/overloading-gpp) — method/function overloading, typed overloads, named calls, and default parameters.
- [Class composition](/examples/inheritance-gpp) — multiple parent fields and methods, overrides dispatched through both parent types, and qualified parent access.
- [Resolve composition conflicts](/examples/composition-conflicts-gpp) — conflicting parent fields and methods, per-parent `super` initialization, override dispatch, and typed overloads.
- [Constructor overloading](/examples/init-constructors-gpp) — overloaded `init` constructors selected by argument type and count, including a constructor with multiple arguments.
- [Polymorphism](/examples/polymorphism-gpp) — derived instances flowing through base-typed variables, parameters, results, and fields; virtual dispatch and shared mutation.
- [Multi-type extension methods](/examples/multi-extension-gpp) — one extension block shared by strings and slices, including a generic extension method.
- [Static methods](/examples/static-methods-gpp) — class-qualified factory and parsing methods.
- [Annotations](/examples/annotations-gpp) — declared annotations, target restrictions, field/method usage, and annotation introspection.
- [Annotation introspection](/examples/introspection-gpp) — runtime class names, parent classes, inherited field ownership and access, method and parameter metadata, and annotation lookup.
- [Annotation inheritance](/examples/annotation-inheritance-gpp) — direct class annotations, inherited field and method metadata, original owners, parameter annotations, and unannotated overrides.
- [Add metadata to models and routes](/examples/metadata) — Add metadata to models and routes.
- [Serialize application data](/examples/serialization) — Serialize application data.
## Standard Library

- [HTTP server](/examples/http-basic-gpp) — a small HTTP server with one annotated GET route that returns a plain text response.
- [Advanced HTTP server](/examples/http-gpp) — an advanced example of the bundled `gpp/http` module with an inherited server, annotated HTTP and WebSocket handlers, path parameters, status-aware JSON and text responses, standard `html/template` views selected by name or `{id}` path pattern, custom error templates, request context values, lifecycle hooks, graceful shutdown, configurable ports, copyable flash-toast markup and script, path and hostname mounts for independent route classes, and opt-in OpenAPI JSON plus self-contained Swagger UI endpoints under the configured prefix.
- [GPP prelude](/examples/prelude-gpp) — implicit slice, string, and map helpers from the GPP prelude.
- [CSV parsing](/examples/csv-gpp) — streaming CSV rows into a class with an `init` and `_afterInit`, or directly into an anonymous struct.
- [Embedded assets](/examples/embed-gpp) — source-level file and directory embedding with rooted `fs.FS` and `[]byte` values using standard Go filesystem APIs. The page also includes its companion resource files: `embed_assets/index.html`, `embed_schema.sql`.
- [HTML templates](/examples/html-template-gpp) — passes a standard `html/template` set to `http.Context` and matches a `/users/{id}` definition against `/users/123`.
- [Typed templates](/examples/tpl-gpp) — typed template declarations, standard `html/template` actions, typed `TypedTemplates.Name` rendering, dynamic `tpl.Execute`, path metadata, ad-hoc source execution, and registered template functions. The page also includes its companion resource files: `tpl_external.gpp.tpl`.
- [Typed SQL queries](/examples/sql-gpp) — direct full-SQL access through `gpp/sql`, with typed scalar and struct results, the shared `Executor` interface, and queries through both a database handle and an active transaction.
- [Strongly typed result sets](/examples/typed-resultsets) — Strongly typed result sets.
- [Generic containers](/examples/containers-gpp) — typed containers from the bundled `gpp/container` package, storing primitive values, classes, named structs, and anonymous structs.
- [Typed cache](/examples/cache-gpp) — an experimental typed cache with GOB serialization, TTLs, and load-on-miss behavior.
- [Cache expensive results](/examples/cache) — Cache expensive results.
- [Scheduled jobs](/examples/cron-gpp) — related annotated jobs grouped on a `cron.Cron` instance, explicit startup, context-aware callbacks, and graceful shutdown.
- [Run scheduled cleanup or reports](/examples/scheduled-work) — Run scheduled cleanup or reports.
- [Durable work queue](/examples/queue-gpp) — durable messages with priorities and bounded draining; retries and dead-letter handling are checked in `tests/queue.gpp`.
- [Server-sent events](/examples/sse-gpp) — a GET endpoint that streams periodic multiline events with incrementing IDs and retry delay using the optional `http.SSE` marker.
- [Serialization](/examples/serialization-gpp) — opt-in JSON/YAML/GOB serialization, generated class methods, renamed fields, ignored fields, and omitted empty fields. YAML uses `gopkg.in/yaml.v3`; run `go get gopkg.in/yaml.v3` in the generated module before running it.
- [ORM models](/examples/orm-gpp) — a mini in-memory SQLite app with annotated `Employee` and `Department` models, CRUD, condition-based queries, ordering and paging, and a full-SQL employee query joined to departments with `orm.Get` and `orm.Select`. It uses the pure-Go `modernc.org/sqlite` driver; `gpp build` and `gpp run` resolve it through `go mod tidy`. Query filters use numbered `$1`, `$2`, ... placeholders shared by SQLite and PostgreSQL. Generic scalar and struct SQL results are demonstrated in `sql.gpp`.
- [Suite-based tests](/examples/testing-gpp) — `test.Suite` lifecycle, inherited assertion helpers, suite, tag, and priority discovery through `gpp test`.
## Applications

- [Add a Markdown blog](/examples/markdown-blog) — Add a Markdown blog.
- [OAuth and OIDC](/examples/oauth-gpp) — the bundled `gpp/http` OAuth/OIDC login flow with a built-in provider, PKCE, callback state, normalized identity, and login/error hooks.
- [Durable workflows](/examples/workflow-gpp) — order fulfillment across durable workflow steps; process crash recovery is tested in `tests/workflow.gpp`.
- [Build a multi-step order workflow](/examples/workflow) — Build a multi-step order workflow.
- [Process durable background jobs](/examples/durable-jobs) — Process durable background jobs.
- [User accounts](/examples/accounts-gpp) — an experimental SQLite-backed `gpp/exp/http.Accounts` service with an application `_notify` hook, automatic verification/welcome/reset/deletion emails, account lifecycle hooks, a sign-in aware landing page, and a profile page with password management. It uses a server-configured admin policy. It can enable email OTP and authenticator TOTP with a stable `GPP_ACCOUNTS_OTP_KEY`, require enrollment app-wide with `GPP_ACCOUNTS_REQUIRE_2FA=true`, and enable optional JWT bearer sign-in with `GPP_ACCOUNTS_JWT_KEY`. The example prints notifications to the console; run it with `GPP_ADMIN_EMAIL=you@example.com`.
- [Add user accounts](/examples/user-accounts) — Add user accounts.
- [Todo application](/examples/todo-app-gpp) — a server-rendered SQLite todo app with a JSON API, OpenAPI and Swagger UI, ORM static query methods with exception-based error handling, and a context-aware cron cleanup job.
## Tooling

- [Go imports](/examples/imports-gpp) — ordinary grouped Go imports and aliases.
- [Import a dotted GPP package](/examples/foo-gpp) — import and call the companion `foo.bar.gpp` package by its GPP logical name; the compiler supplies the generated Go path internally. The page also includes its companion resource files: `foo.bar.gpp`.
- [Dotted packages](/examples/packages) — A two-file example of logical dotted packages and a qualified cross-package class constructor.
- [Build a Go-only project with GPP](/examples/interop-go-project) — A Go-only reference project for checking that gpp build handles an existing multi-package Go project unchanged, with matching build, run, and test commands through Go and GPP.
- [GPP calling Go](/examples/interop-go-from-gpp) — Call native Go functions from GPP and catch a Go error as a GPP exception.
- [Go importing GPP](/examples/interop-go-imports-gpp) — Import a GPP package from Go, use its Greeting class, and handle returned errors in Go.
- [Use Go and GPP together](/examples/go-interop) — Use Go and GPP together.
