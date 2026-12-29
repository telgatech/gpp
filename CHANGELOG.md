# Changelog

## 2026-12-29

- Generate class `String()` output directly and format `Dump()` as a nested, copyable GPP constructor with trailing commas; use primitive formatting fast paths and retain comma-separated collection values.
- Emit exception runtime helpers only when generated code uses them.
- Clarified when SQL queries should use `db.Get`/`db.Select` versus ORM-aware `orm.Get`/`orm.Select`, and removed the duplicate typed-result-sets cookbook entry.
- Documented the default class `String()` and `Dump()` methods.

## 2026-12-27

- Removed the legacy `/learn` pages and made strict dead-link checking part of the documentation build.
- Standardized generated API reference cards for functions, annotations, classes, and structs; moved the HTTP blog, OpenAPI/Swagger, and OAuth/OIDC references to their dedicated pages.
- Grouped extension references that share the same API, matched struct heading sizes to class headings, and moved the `gpp/exp/http` API details into source comments.

## 2026-12-25 @v1.0.0-rc1

- Expanded the standard library package guides with package descriptions, usage examples, and generated type and function references linked to their GPP source declarations.
- Added `gpp doc gpp/prelude` support and wired the API reference generator into the documentation sync and build workflows.

## 2026-12-13

- Exposed compile-time template renderers through each package's `TypedTemplates` namespace, enabling calls such as `blog.TypedTemplates.Post(w, post)` across packages while keeping dynamic template operations in `gpp/tpl`.

## 2026-12-09

- Added GPP-style `struct(...)` type arguments for generic container declarations and clearer type mismatch diagnostics that show record shapes instead of generated Go names.
- Expanded the containers example and reference to cover classes, named and anonymous structs, and the public API for each container.
- Removed the duplicate “Transform collections” recipe; the slices example remains under “Slices and arrays.”

## 2026-12-07

- Added `gpp run -` to compile and run GPP source from stdin, then discard the temporary source and generated workspace by default.
- Reworked class composition guidance and examples to explain parent relationships, override dispatch, and how GPP behavior differs from Go embedding; renamed the guide to `class-composition`.
- Fixed inherited method resolution bug so same-signature methods from conflicting parent paths remain ambiguous instead of silently selecting the first parent; a child method can resolve the conflict, as required by the spec.
- Updated the example smoke script to build `http_basic` instead of running its blocking HTTP listener.

## 2026-12-05

- Made serialization annotations inherited by subclasses work with the package alias already imported by the source file; expanded the serialization example to round-trip subclasses through JSON, YAML, and Gob.
- Kept generated `go:embed` directives valid and serialization struct tags gofmt-compatible during AST emission.
- Added page-specific Open Graph and X large-image metadata using the GPP banner.

## 2026-12-03

- Updated `gpp fmt` to use `gofmt`-style tab indentation for GPP source.
- Updated static factory examples to use `self(...)` so inherited factories construct the calling class.
- `gpp/exp/http.Accounts` notifications now use the overridable `_notify(email, action, data)` method.
- Kept the styled sign-in OTP form open after an invalid code and showed an inline error while the challenge remains active.
- Made build and run cache invalidation track the GPP compiler build, so `gpp clean` is not needed after compiler changes.
- Added `gpp/csv` for streaming CSV rows into GPP classes and anonymous structs, including class initializers.
- Added a use-case Cookbook linked from the documentation hero, with runnable examples and guides for app patterns and language features.

## 2026-12-01

- Added `http.Title` route metadata and automatic profile links for titled, described GET routes on `exp/http.Accounts` subclasses.
- Moved the optional canonical public `BaseURL` for absolute links to `http.Server`; mounted Accounts services fall back to the request origin, including dynamically assigned ports.
- Added one-time `http.Context.Flash` cookies for template-rendered toast messages and used them for Accounts password-change confirmation.
- Added a built-in authenticated Accounts profile at the mount root, overridable with a matching server template.
- Replaced the Accounts sessions JSON dump in browser navigation with a session list, individual sign-out actions, and sign-out-all.
- Applied Pico CSS to the built-in Accounts pages and Accounts example for a shared site style.
- Changed Accounts `jwtKey` and `otpKey` constructor arguments to strings for direct environment-variable configuration.
- Added cancel actions to account deletion, password, and email-change forms.
- Applied the profile page's responsive card styling to all built-in Accounts pages.
- Defaulted Accounts sign-in and sign-out redirects to the service's mount root.
- Defaulted signup redirects to the built-in verification page with an email-specific confirmation and resend action.
- Use typed toasts for built-in Accounts notices and password validation; remove signup type labels and redundant Home links.
- Made Accounts email-address changes opt-in with `allowEmailChange`.
- Renamed the pre-parsed HTML template set on `http.Server` from `Templates` to `Template`.
- Trimmed built-in Accounts navigation to actions relevant to the current auth flow.
- Replaced the plain-text account deletion response with a confirmation page.
- Show a toast when a signup email is already registered and clarify the email-change confirmation message.
- Redirected unverified Accounts sign-ins to the verification page with a resend form and post-submit confirmation.
- Made Accounts request preparation idempotent to keep signup CSRF tokens consistent.
- Restored Accounts CSRF and same-origin checks for cookie-backed requests.
- Verification links now show the verification result immediately.
- Sign-up forms use the allowlisted account type selected by `?type=` without a dropdown.
- Simplified optional Accounts JWT setup to a signing key; Accounts supplies token metadata and lifetimes.
- Made `/2fa` a two-factor control center with direct email enable/disable actions, a dedicated authenticator setup page, and a scannable TOTP QR with a manual-key fallback.
- Added a Recovery codes row with one-time downloads during enrollment and password-confirmed regeneration that invalidates the old set.
- Expanded the Accounts example with a sign-in-aware landing page using the built-in profile view.
- Added per-route-group OpenAPI and Swagger annotations, including on mounted routers.
- Fixed the HTTP example's root handler so it doesn't intercept mounted API requests.
- Added server-wide and per-route response cache policies with `http.CacheControl`; experimental Accounts routes default to `no-store`.
- Replaced the HTTP error-template hook with automatic lookup of a conventional `error` template and a built-in fallback.
- Added password-reset completion notifications and database-backed per-email throttling for password recovery.
- Added server-class, mountable-class, and route-level HTTP token-bucket limits with `http.RateLimit`.
- Moved HTTP listener configuration to optional `Listen` arguments for ports, multiple IPs, Unix sockets, and HTTPS certificates; port `0` remains the default.
- Added a `ServeTLS` path for caller-configured TLS listeners.

## 2026-11-30

- Added owner-scoped session listing and revocation, plus explicitly authorized recovery for lost two-factor credentials in experimental `gpp/exp/http.Accounts`.
- Added verified email changes with one-time confirmation links and notifications to both addresses in experimental `gpp/exp/http.Accounts`.
- Added authenticated password changes to experimental `gpp/exp/http.Accounts`, with current-password confirmation and session revocation.
- Allowed `http.Auth` to accept multiple roles, granting access when any listed role is authorized.
- Exposed persisted Accounts roles on `http.Account` with `Roles` and `HasRole`.
- Added constructor-aware `self(...)` calls to static class factories.
- Added provider-specific `Resend`, `Mailjet`, and `SMTP` constructors returning the email-specific `Notifier` interface in experimental `gpp/exp/notify/email`.
- Added Postmark, Brevo, and SendGrid delivery providers to experimental `gpp/exp/notify/email`.
- Added `http.Context.Session` metadata for authenticated sessions in experimental `gpp/exp/http.Accounts`.
- Required an email notifier for experimental `gpp/exp/http.Accounts` so account verification and recovery messages can be delivered.
- Added optional email OTP and authenticator-app TOTP sign-in, recovery codes, and an app-wide two-factor enrollment requirement to experimental `gpp/exp/http.Accounts`.
- Added configurable Accounts session cookie attributes and optional HS256 JWT bearer access with rotating, revocable refresh tokens.

## 2026-11-29

- Added experimental `gpp/exp/notify/email` with a channel-specific notifier for SMTP, Mailjet, Resend, Postmark, Brevo, and SendGrid.
- Added named mail templates loaded from a file and used by `gpp/exp/http.Accounts` when a notifier is injected.
- Moved Accounts to `gpp/exp/http` and added automatic account emails through an injected notifier.

## 2026-11-28

- Added experimental `gpp/exp/http.Accounts` for mounted signup, sign-in, verification, password recovery, sessions, and role-protected routes, with a SQLite and queued-email example.

## 2026-11-26

- Added a Markdown blog example card to the docs landing page.

## 2026-11-25

- Fixed function and extension-method calls inside string interpolation, including required prelude helpers and generated `fmt` imports.
- Fixed semicolon handling after blocks, including inline function literals passed to class constructors.
- Fixed `fiximports` to recognize imports used by GPP annotations such as `std.Hook`.
- Added the `_afterInit()` class hook, called after construction for each class in the parent chain.
- Added `http.Blog(...)` as a mountable route group for `Server.Mount`.
- Added optional image and alt text frontmatter to blog posts, exposed in templates and rendered in blog cards and article pages.
- Expanded the blog example with a company landing page and image-based card grid.

## 2026-11-24

- Added configurable `http.Blog` pages with Markdown posts, archives, search, pagination, sitemap generation, and shared server templates.
- Treat intentional HTTP server shutdown as a normal return.
- Removed grouped enum declarations; each enum now has its own declaration.
- Added concise named Go interface declarations with `interface Name { ... }` syntax.
- Added experimental typed cache support in `gpp/exp/cache` with overloaded constructors, GOB encoding, TTL pruning, regex deletion, a replaceable store, and a bounded default 1 GiB LRU payload budget.
- Fixed implicit error promotion for generic methods on imported classes, including factory-returned receivers.
- Renamed mixed Go/GPP examples and docs to interop, added module-path auto-detection, and demonstrated GPP classes crossing into Go.
- Bumped the build-cache schema so mixed Go source discovery changes invalidate generated output.

## 2026-11-23

- Fixed generic class inheritance with parent type arguments applied to inherited members and constructors.
- Fixed metadata field names for public scoping. Added exported enum and reflection metadata selectors with read-only GPP access.
- Added experimental `gpp/exp/workflow` durable state machines with branching, signal and timeout waits, retries, and crash recovery on the work queue.

## 2026-11-22

- Updated feature documentation with clearer explanations and examples.
- Added case-local `match` captures for named and positional groups in regex switches.
- Removed compiler reflection and source round-trips from statement and slice-literal handling.
- Fixed LSP completion state to avoid copying a mutex and added `go vet ./...` to CI.
- Added LSP type inference for bracket-based slice literals.
- Updated the docs navigation logo to the isometric mark.

## 2026-11-21

- Added cron and experimental work queue examples to the documentation landing page.
- Refined landing page examples for generics, inheritance, error handling, and operators.
- Added typed slice and array literals with nested type inference and class construction.
- Preserved grouped parameter declarations alongside typed slice and array literals.
- Fixed parent-class slices to accept child class values and documented the pattern.

## 2026-11-20

- Updated docs landing examples for constructors, multi-value error fallbacks, and HTTP server startup.

## 2026-11-19

- Added overloaded `init(...)` class constructors with explicit `this(...)` delegation and parent super[T](...) constructor calls.
- Refined class, constructor, and static factory documentation and examples.
- Added compile-time enum switch exhaustiveness checks with diagnostics listing missing cases.
- Added source diagnostics for invalid enum member selectors.
- Improved compiler diagnostic reporting to match that of Go: one per line, capped at 10 errors.
- Made `gpp fiximports` remove unused imports and added Go-style import sorting to `gpp fmt`.

## 2026-11-18

- Improved the Todo example’s validation, error handling, and API responses to use new language capabilities.
- Added FAQ guidance for reporting experimental bugs and regressions.
- Added `Any()` for slices to check whether they contain elements.
- Added reusable `orm.ValidationError` with multiple messages per field.
- Added `http.BindError` so handlers can distinguish request binding failures from application and database errors.
- Made HTTP, ORM, queue execution, and test setup/teardown hooks protected methods called by their frameworks.
- Replaced reflective OAuth login-hook dispatch with typed protected hooks for identity-only and token-aware login.

## 2026-11-17

- Added `Type(...)` construction through overloaded static `New` factories.
- Added seeded constructors for sequence containers and initial values for priority queues.
- Kept HTTP startup addresses visible when `Server.Logger` is nil while suppressing request logs.
- Made `??` error-only with matching multi-value fallbacks; fixed ternary expressions combined with `||=`.
- Added an Operators feature guide, expanded operator examples, and made `??` searchable in the documentation.

## 2026-11-16

- Added non-mutating `Set.Union`, `Set.Intersect`, and `Set.Minus` operations to gpp/container Set.
- Added boolean and nilable `||=` assignment support with formatter spacing.
- Replaced reflection-based HTTP lifecycle hook dispatch with typed calls and fixed pointer type spacing in the formatter.
- Added completions for imported Go package members and preserved existing call arguments.

## 2026-11-15

- Added experimental durable work queues in `gpp/exp/queue`.
- Reduced reflection-based metadata access in the HTTP and ORM libraries.
- Extended serialization to subclasses of serializable classes.
- Extended default argument lowering to imported functions.

## 2026-11-13

- Added `http.Server.TemplateFiles` for live development template reloads and one-time parsing when `ENV=production`; `Templates` and `TemplateFiles` are mutually exclusive.
- Added an optional `http.Server.Name` for identifying server startup, SSE, and WebSocket logs.
- Added an optional `http.Server.Logger` for request access lines and failure details; server logging is silent when no logger is supplied.
- Added `http.Server.CombinedLogFormat` to emit Apache/Nginx Combined Log Format access lines.
- Added opt-in SQL statement and bound argument logging through `gpp/sql.WithLogger`.
- Added automatic HTTP response finalization from map-backed `Context.Data`, with registered HTML views available as GET/HEAD fallbacks when no explicit route matches.
- Extended overload lowering to native Go declarations, including GPP receiver types inferred through helper returns and nested function literals; bumped compiler and build cache versions to regenerate existing output.
- Made backtick strings literal so Go template delimiters and other raw content pass through unchanged; double-quoted strings retain GPP interpolation.
- Added `http.Server.Templates` for standard Go `html/template` sets, including named `define` execution and `{id}` path-pattern view lookup through `Context.HTML`.
- Fixed trailing-error promotion for calls nested in `go` statement arguments; argument errors propagate before the goroutine starts while the launched function's own error remains discarded.
- Added the general `regexp(pattern)` builtin and regex matching in tagged switches; literal switch patterns compile once per source file and are reused, while dynamic patterns compile when their case is checked.
- Consolidated regex demonstrations into `examples/regexp.gpp`, including `CompileRegex()`, native `regexp` selectors, and regex switch cases.
- Removed legacy `record(...)` construction and `record` collection markers in favor of anonymous struct syntax.

## 2026-11-12

- Improved native Go field and method navigation in template-based GPP files, and showed documentation for Go struct fields on hover.
- Added lazy, right-associative conditional expressions with the `condition ? value : fallback` syntax.
- Corrected generated source mappings for exception runtime and boundary frames so panic stack traces no longer point to unrelated GPP lines.

## 2026-11-10

- Raised the minimum Go version to 1.27 and enabled generic methods declared directly on classes; generated workspaces now use Go 1.27 and invalidate older cached output.
- Extended method overload resolution to distinguish generic and non-generic overloads through explicit type arguments, including methods with trailing defaults.
- Added inferred `map(...)` literals to the prelude, with strongly typed homogeneous maps, `any` fallback for mixed values, and generic `Each`, `Get`, `Keys`, `Values`, and `Delete` helpers. `Get(key)` returns `(value, found)`; `Get(key, fallback)` returns the fallback when absent.
- Added the experimental `gpp/exp/http.Client` with base URL and timeout constructor arguments, cookie persistence, overloaded raw and generic JSON `Get`/`Post` methods, optional request contexts, typed anonymous-struct form and upload fields, and streamed multipart file uploads.
- Added `http.Context.Respond(status, data)` to negotiate HTML or JSON from `Accept`, with JSON as the fallback and `406 Not Acceptable` for unsupported formats.
- Added per-instance `gpp/cron.Cron` schedulers that discover annotated class methods through generic runtime metadata and bind typed invokers to each instance.

## 2026-11-09

- Renamed full-SQL ORM model query helpers to `orm.Get[T]` and `orm.Select[T]`.
- Kept the ORM example focused on model operations, with a joined full-SQL model query; generic scalar and struct SQL queries are demonstrated in `examples/sql.gpp`.
- Added generic insertion-ordered maps and circular rings to `gpp/container`.
- Added Homebrew install and update instructions, and changed the first-program guide to start with `gpp init`.
- Updated BSD-3-Clause attribution to name Telga Technologies Pvt Ltd, aligned the docs footer, and clarified source redistribution notices in the README.
- Expanded prelude string helpers with Unicode code-point reversal, cut/trim/split/search operations, rune transforms, string joining, fallback-based string parsing, and scalar-to-string formatting.
- Added anonymous `struct(...)` values, short `struct Name { ... }` declarations, and named struct construction with `Name(...)`; retained compiler-internal shape metadata for static inference.
- Improved prelude extension lowering in expression and block lambdas and nested anonymous struct fields; backend diagnostics no longer expose generated helper names.
- Fixed LSP member completion after generic callback calls such as `Map(value => value.ToUpper()).`.
- Added whole-source compiler fuzzing alongside regression fuzzers for callback lowering and inherited default-method calls.
- Fixed inherited static method lowering when calls pass multiple values to a variadic parameter, including ORM model `Select` queries.
- Added `examples/sql.gpp` to demonstrate typed full-SQL queries through `gpp/sql` and shared execution across database handles and transactions.
- Updated managed incremental build workspaces when the project module path changes, avoiding stale generated `go.mod` mismatches.
- Fixed generic extension lowering and callback overload selection inside `try` blocks, including inline `.Each(...)` calls.
- Specified and fixed implicit error promotion for generic imported calls with multiple variadic arguments; bumped the build-cache schema so compiler updates regenerate stale Go output.

## 2026-11-08

- Expanded LSP editor support with semantic token range and delta updates, inlay hints, selection ranges, code lenses, signature help, inline completions, and range/on-type formatting.
- Added workspace-aware GPP and native Go hover, completion, navigation, references, rename, type/call hierarchy, and implementation support across files and packages.
- Fixed member completions for class constructor call results, including inherited methods when completion is triggered immediately after the selector dot.
- Enforced lowercase class-member privacy across inheritance and completions; made HTTP shutdown/watcher state private, limited imported-package completions to exported symbols, and matched generic slice/map extensions.
- Limited constructor-field completions to open constructor argument lists, preserving member completions after a completed constructor call.
- Added completion for exported fields and methods on native Go values returned by imported Go functions, such as `sql.Open`.
- Added the `std.Hook` method annotation to hide framework callback methods from completion lists while keeping them callable and overridable.
- Restricted direct GPP calls to annotated hooks to the class that first declares each hook; framework dispatch and overrides remain supported.
- Moved ORM lifecycle hook ordering into `Model.Insert`, `Update`, and `Destroy`; a required interface dispatch preserves child overrides, and SQL helpers now only perform persistence.
- Refactored the ORM/SQL boundary so `gpp/orm` depends on the shared executor in `gpp/sql`; full-SQL model queries use `orm.Get`/`orm.Select`.
- Improved LSP code actions and diagnostics, including generated-Go type errors, pull diagnostics, watched-file and workspace-folder updates, and request cancellation.
- Fixed formatter spacing around inheritance colons in class declarations and collapsed repeated blank lines to match gofmt.
- Enforced class member visibility across selectors, composite literals, templates, extensions, constructors, and Go declarations embedded in `.gpp`: uppercase is public, lowercase is private, and a leading underscore marks protected members visible to subclasses. Updated generated Go names and LSP completions.
- Improved LSP navigation and completion for imported Go methods and types, chained call results, callback lambdas, and inferred return bindings that preserve GPP error promotion.

## 2026-11-07

- Fixed resolution of module-local package references during inheritance analysis, including transitive parents and method types from their declaring packages. This works across same-directory packages, conventional directory layouts, and multi-file dotted packages.
- `gpp fiximports` now checks current-module GPP packages before bundled and standard packages, matches candidates by exported symbol, and adds imports to an existing grouped import block.
- Go-compatible source formatting now follows Go tab indentation and trims blank lines at block edges; `gpp init` starters use the same formatting.
- `gpp build`, `gpp run`, and `gpp test` now use the current project's `go.mod` module path by default, improving resolution of local GPP packages.
- Fixed constructor lowering across package boundaries, including inherited fields and method calls with default arguments directly after construction.
- Simplified ORM model declarations: fields map to snake_case columns and classes map to snake_case table names by default. Use `orm.Column` and `orm.Table` to override names, and `orm.Ignore` to omit non-database fields. Schema-qualified table names such as `sales.employees` are supported.
- ORM models now infer the primary key from a persisted `Id` or `ID` field when no `orm.PK` is specified. Keep `orm.PK` for custom key names or to select among multiple candidates.
- Updated the ORM and todo examples to demonstrate inferred mappings, with explicit annotations shown as comments in the todo model.
- Added support for block comments between class header tokens, including between a parent class and the opening brace; compiler and LSP diagnostics now accept this syntax.
- Updated todo validation and normalization to use the GPP string methods `IsBlank()` and `TrimSpace()`.

## 2026-11-06

- Added `ctx.HTML` for HTML responses from named, path-matched, or inline templates; `ctx.Template` remains as an obsolete alias.
- Added class `init()` hooks that run after constructor fields are populated, in base-to-derived order; initializer errors participate in normal error promotion.
- Added the generic return-value form `ctx.Bind[T]()` alongside the existing destination-based binding. It supports GPP classes, Go structs, and structural records, including pointer result types; query, JSON, and form input are selected from the request method and content type.
- Added `http.Server._handle(ctx) error` as a procedural handler; a response skips route dispatch, while an unwritten response falls through to annotated routes (if any).
- Added `http.Server.PublicDir` for root static files and made `http.Files` mounts run before procedural handlers and routes. Both prefer `index.html` then `index.htm`, disable directory listings by default, and use a five-minute cache policy with gzip for compressible responses.
- Simplified `http.Context.Template` to one call with optional status, data, and key arguments; an omitted key uses the request path.
- Split generic typed SQL queries into the new `gpp/sql` package; model mapping and model operations remain in `gpp/orm`.
- `http.Server.Listen(port)` takes the TCP port directly; its default of `0` lets the OS choose an available port. This replaces the `http.Port` annotation.
- Fixed automatic exception promotion for ignored errors returned by lowered calls, including extension calls with callback overloads; added runtime regression coverage.

## 2026-11-05

- Generic ORM queries support pointer-shaped results for models, inline records, and scalar types. Pointer-wrapped inline records are lowered correctly as generic type arguments.
- Generic ORM `Get[T]` and `Select[T]` queries for models, scalars, and inline records.
- Inherited ORM model helpers for find, select, ordering, cursor paging, truncation, and instance persistence.
- Static `self` typing for inherited class methods.
- ORM model writes use instance methods such as `employee.Insert(db)`, `employee.Update(db)`, and `employee.Destroy(db)`.
- Destination-based ORM query overloads are deprecated in favor of generic result types.
- Error/Exception promotion for generic and imported calls that return a trailing error.
- ORM instance forwarding so inherited model operations use the concrete model metadata.
- Source locations and paths in compiler diagnostics.

## 2026-11-04

- Improved record type inference and source mapping for errors from imported functions.
- Added compiler warnings, including an opt-in flag for warnings during `gpp build`; unused Go variables are removed from generated code where possible.
- `gpp run` accepts `.go` files and still processes them through GPP before running.
- Added incremental build caching and a gradual-adoption FAQ explaining how GPP builds on Go.

## 2026-10-23

- Added `gpp fiximports` to resolve package imports and name clashes.
- Fixed dynamically executed templates to retain package scope and preserved Go build constraints when copying native Go files.

## 2026-10-20

- Improved HTTP listener output with clickable local URLs.

## 2026-10-19

- Added annotation-based request binding and user-management endpoints to the HTTP standard library, with improved server security.

## 2026-10-07

- Clarified the language’s experimental status and Go compatibility in the documentation.

## 2026-10-05

- Improved dependency resolution for initialized projects and expanded inheritance and polymorphism coverage.

## 2026-10-04

- Added WebSocket handlers, mountable route classes, and Server-Sent Events support to `gpp/http`.
- Expanded exception matching for named error types and improved pointer handling in models and examples.

## 2026-10-03

- Added generic classes and functions, with compile-time validation for typed templates.
- Added compound assignment operators and the generic `gpp/container` package with sets, stacks, queues, deques, lists, and priority queues.

## 2026-10-02

- Added safe access and fallback expressions (`?.` and `??`), more slice operations, and string blank checks.
- Added `Each` for side-effect iteration and expanded random sampling, serialization, and YAML introspection examples.
- Improved callable, safe-access, and template diagnostics.

## 2026-10-01

- Expanded installation and PATH instructions for Windows, macOS, and Linux, and reorganized compiler source for easier maintenance.

## 2026-09-30

- Added program-exit hooks, semantic tokens, and code actions to the language server.
- Added CI coverage for the compiler and examples, and continued the todo app and documentation site.

## 2026-09-29

- Added `gpp/cron` scheduling and improved exception promotion and logical package imports.
- Improved `gpp init` to create a module-backed starter project with Git history; added workspace and cache management and target-aware binary names.

## 2026-09-28

- Added template rendering by request path and improved Go-compatible assignment and exception documentation.
- Expanded the landing page, FAQ, and annotation/introspection guides.

## 2026-09-27

- Added the VitePress documentation site and guides for the standard libraries, including HTTP, ORM, templates, testing, and the prelude.

## 2026-09-19

- Completed the compiler’s migration to a structured AST, establishing a more consistent basis for language analysis and code generation.

## 2026-09-18

- Added the GPP language server, mixed Go/GPP compilation, OAuth support for `http.Server`, and GPP documentation/OpenAPI tooling.
- Expanded exception handling to catch multiple exception types.

## 2026-09-17

- Added template layout inheritance and enum serialization examples, expanded native type resolution, and improved source-mapped diagnostics.
- Added ergonomic prelude extensions for common Go types.

## 2026-09-16

- Added exceptions and expression-level error fallback, enums, embedded resources, and HTTP template responses.
- Added template watching/reloading, standalone template execution, packaging, and testing workflows.

## 2026-09-15

- Added annotations and runtime metadata, including annotation inheritance, plus static methods and serialization support.
- Added the prelude and lambda expressions, and introduced the bundled `gpp/http` and `gpp/orm` libraries.
- Improved ORM query and transaction support, including portable placeholders and lifecycle hooks.
- Renamed the project to GPP (`gpp`).

## 2026-09-14

- Public repository history begins with the initial GPP source commit.
