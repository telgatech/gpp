# `gpp/http`

Starting an HTTP server in Go is easy. Turning it into an application means making a series of connected decisions: route registration, shared request behavior, authentication, static assets and templates, API documentation, TLS, error responses, and graceful termination. Those concerns tend to spread across handlers, middleware stacks, setup functions, and signal code.

`gpp/http` brings much of that application shape into one GPP server class. Annotations declare routes and server features, `Listen(...)` selects the listener addresses, and lifecycle hooks provide places for app-wide behavior. The package wires these into Go's `net/http` server. You can keep using ordinary Go handlers, middleware, listeners, and libraries when a deployment needs something more specific.

## Why use it

The goal is to make the routine shape of a service easy to see and maintain. A route lives beside its handler, a class-level annotation configures the server, and built-in integrations such as OAuth/OIDC and Swagger do not need hand-written infrastructure routes. The result is less setup code between the application and Go's HTTP primitives.

## HTTP client

The experimental HTTP client and Accounts service are provided by [`gpp/exp/http`](/library/exp-http). The `gpp/http` package documented here provides the server, request context, and annotations.

## Side by side: wire a service

A conventional Go service composes its mux, handler middleware, server, and shutdown path explicitly:

::: code-group
```go [GPP]
import http "gpp/http"

class App : http.Server @{
	http.Prefix("/api"),
	http.Files("/static/", "./public"),
	http.OpenAPI,
	http.Swagger
} {
	func User(ctx *http.Context) error @{http.GET("/users/{id}")} {
		user := loadUser(ctx.Param("id"))
		return ctx.JSON(user)
	}

	func CreateUser(ctx *http.Context) error @{http.POST("/users")} {
		return ctx.JSON(201, struct(OK: true))
	}

	func Echo(ctx *http.Context) error @{http.WebSocket("/ws/echo")} {
		for {
			var message string
			if err := ctx.Conn.Read(&message); err != nil {
				return nil
			}
			if err := ctx.Conn.Write("echo: " + message); err != nil {
				return err
			}
		}
	}
}

func main() {
	app := App()
	app.Listen(8080)
}
```

```go [Go]
mux := http.NewServeMux()
mux.Handle("GET /api/users/{id}", logging(authenticate(
	http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(loadUser(r.PathValue("id")))
	}),
)))

mux.Handle("POST /api/users", logging(authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]bool{"OK": true})
}))))

mux.Handle("GET /api/ws/echo", websocket.Handler(func(conn *websocket.Conn) {
	var message string
	for {
		if err := websocket.Message.Receive(conn, &message); err != nil {
			return
		}
		if err := websocket.Message.Send(conn, "echo: "+message); err != nil {
			return
		}
	}
}))

server := &http.Server{Addr: ":8080", Handler: mux}
go waitForSignalAndShutdown(server)
return server.ListenAndServe()
```
:::

## Configure a listener

Use `Listen` with a TCP port, selected IP addresses, or a Unix socket. Supplying
both certificate paths enables HTTPS; use `Serve` or `ServeTLS` for an existing
listener. The API reference documents listener options and server fields.

```gpp
app.Listen(8443, certFile: "server.crt", keyFile: "server.key")
app.Listen(8080, ips: string["127.0.0.1", "192.168.1.10"])
app.Listen(unix: "./app.sock")
```

Set `BaseURL` when handlers or mountables need canonical absolute links. Static
files can be served from `PublicDir` or mounted with `http.Files`.

## Limit a route

Class and method limits stack, so a server can set a broad budget and a handler
can add a tighter limit:

```gpp
class App : http.Server @{http.RateLimit(600, time.Minute)} {
    func SignIn(ctx *http.Context) error @{http.POST("/signin"), http.RateLimit(5, time.Minute)} {
        return ctx.Text(200, "signed in")
    }
}
```

The API reference documents rate-limit scope and behavior. Keep deployment-wide
limits at a trusted proxy when requests can reach multiple server processes.

## HTTP annotations

Use annotations to declare routes, parameter bindings, response policies, and
optional integrations beside the server class and its handlers. The generated
API reference below lists every annotation and its behavior. The dedicated
[Markdown blog](/library/http/markdown-blog), [OpenAPI and Swagger](/library/http/openapi-swagger),
and [OAuth and OIDC](/library/http/oauth-oidc) pages cover those integrations.

## Bind handler parameters

Put `*http.Context` first, then annotate each request value you want injected.
The route's `{name}` wildcard maps to `http.Path`; query values map to
`http.Query`; and `http.Body` decodes the request body into a struct or class.
An optional annotation name overrides the parameter name:

```gpp
class CreateUserRequest {
	Name string
	Email string
}

class App : http.Server {
	func User(ctx *http.Context, id int @{http.Path}) error @{http.GET("/users/{id}")} {
		return ctx.JSON(struct(ID: id))
	}

	func Search(ctx *http.Context, term string @{http.Query("q")}, active bool @{http.Query}) error @{http.GET("/users")} {
		return ctx.JSON(struct(Term: term, Active: active))
	}

	func Create(ctx *http.Context, input *CreateUserRequest @{http.Body}) error @{http.POST("/users")} {
		return ctx.JSON(201, input)
	}
}
```

Parameter conversion, content types, and binding errors are documented in the
`Path`, `Query`, and `Body` annotation and `Context.Bind` references.

## Routing and request context

GPP builds on `http.ServeMux` and uses standard method-and-path behavior. Path parameters are declared in the route and read by name. The context also exposes query values and the underlying Go request and response writer:

## Server-Sent Events

Declare an ordinary GET route and write events through `ctx.SSE.Write`. The
optional `http.SSE` marker makes the route's purpose visible in the declaration;
it does not register the route or change runtime behavior. The writer frames
multiline data, optional event names, IDs, and retry delays, then flushes each
event:

```gpp
import "time"

class App : http.Server {
	func Events(ctx *http.Context) error @{
		http.GET("/events"),
		http.SSE
	} {
		retryMS := 3000
		counter := 0
		for {
			counter++
			id := "{{counter}}"
			try {
				ctx.SSE.Write("update {{counter}}\nstream is active", "update", &id, &retryMS)
			} catch {
				return nil // the client disconnected
			}
			time.Sleep(time.Second)
		}
	}
}
```

SSE is normally a GET endpoint for browser `EventSource` clients. See the
See the
[Server-Sent Events specification](/reference/specifications/std.http.sse)
and [runnable example](/examples/sse-gpp).

## WebSocket handlers

Mark a normal handler method with `http.WebSocket(path)`. The framework upgrades
the GET request and provides `ctx.Conn`; the method owns the connection loop
and any per-connection local state:

```gpp
class App : http.Server {
	func Echo(ctx *http.Context) error @{http.WebSocket("/echo")} {
		received := 0
		for {
			var message string
			if err := ctx.Conn.Read(&message); err != nil {
				return nil // the connection closed
			}

			received++
			if err := ctx.Conn.Write(fmt.Sprintf("message %d: %s", received, message)); err != nil {
				return err
			}
		}
	}
}
```

The framework closes the connection when the handler returns. Each connection
runs independently, so local variables are not shared; mutable fields on the
server instance are shared and need synchronization. The API reference lists
the string extensions; use the underlying WebSocket package for binary frames.

WebSocket support uses `golang.org/x/net/websocket`; `gpp build` and `gpp run`
resolve this generated Go dependency through Go modules. HTTP response helpers
such as `ctx.Text` and `ctx.JSON` should not be used after the upgrade. The
request hooks run before the handshake and after the handler returns. An error
after upgrade is logged and closes the socket because an HTTP error response
can no longer be sent. See the [WebSocket specification](/reference/specifications/std.http.websocket)
for full lifecycle behavior.

When returning an anonymous struct through `ctx.JSON`, capitalize fields that should appear in the response. Go structs preserve Go's export rules, and `encoding/json` omits lowercase, unexported fields.

```go
class App : http.Server @{http.Prefix("/api")} {
	func Search(ctx *http.Context) error @{http.GET("/search")} {
		term := ctx.Query("q")
		return ctx.JSON(struct(Term: term, Results: search(term)))
	}

	func Hello(ctx *http.Context) error @{http.GET("/hello/{name}")} {
		return ctx.Text("Hello " + ctx.Param("name"))
	}
}
```

The context can return a fixed representation with `Text`, `JSON`, or `HTML`,
or negotiate HTML and JSON with `Respond`:

```gpp
func Download(ctx *http.Context) error @{http.GET("/download")} {
    data := os.ReadFile("report.bin")
    return ctx.Write(200, data, "application/octet-stream")
}
```

```gpp
func Profile(ctx *http.Context) error @{http.GET("/profile")} {
    ctx.Data["Name"] = "Ada"
    ctx.Data["Active"] = true
    return nil
}
```

The API reference documents response negotiation and status behavior. `Context`
also exposes the underlying request and response writer for standard Go APIs.

Use `ctx.Flash(kind, value)` before a redirect to set a short-lived, one-time
message cookie for a toast on the next page. The kind selects its style, such
as `success` or `error`. Templates render and dismiss the toast with their own
markup and script; `examples/http.gpp` has a copyable toast template and demos
both kinds. Render flash values as text, not HTML.

## Mount route modules

Keep routes on the server class for small applications. For larger services, put a related set of routes in any class marked `http.Mountable`, then mount an instance before calling `Listen` or `Serve`:

```gpp
class AdminRoutes @{http.Mountable, http.Prefix("/v1")} {
	func Status(ctx *http.Context) error @{http.GET("/status")} {
		return ctx.JSON(struct(Area: "admin"))
	}
}

app := App()
app.Mount(AdminRoutes(), "/admin", "admin.example.com")
app.Listen()
```

`http.Mountable` is a marker annotation; the class does not need to inherit from a router base type. Each mount address sends requests to the same class instance. A leading slash mounts by path; a hostname mounts by the request host, and `host/path` combines both. For the example above, the route is available at `/api/admin/v1/status` and at `admin.example.com/api/v1/status` when the server also has `http.Prefix("/api")`. Host mounts select requests by hostname; configure the listener with `Listen(...)` as usual. Pass several addresses to expose a mountable class at local and deployed entry points.

The server's `_beforeRequest`, `_afterRequest`, and `Error` hooks also apply to mounted routes. `http.Prefix` on the server is prepended before the mount path and the mounted class's own prefix. Mounting must happen before `Listen` or `Serve`; conflicting route patterns are reported as errors when the server is prepared. OpenAPI and Swagger annotations on a mountable describe only that route group and include its effective mount path.

## Bind a request body into a class

Use a GPP class as the typed shape for a JSON request. `Context.Bind` decodes the request into an instance:

```gpp
import (
	http "gpp/http"
)

class CreateUserRequest {
	Name string
	Email string
}

class App : http.Server {
	func CreateUser(ctx *http.Context) error @{http.POST("/users")} {
		input := CreateUserRequest()
		if err := ctx.Bind(input); err != nil {
			return err
		}
		if input.Name.IsBlank() {
			return ctx.JSON(400, struct(Message: "name is required"))
		}

		return ctx.JSON(201, struct(Name: input.Name, Email: input.Email))
	}
}
```

Binding failures are wrapped in `http.BindError`, which keeps the original error available through `Unwrap`. Catch it separately from persistence or application errors when they need different responses:

```gpp
try {
    input := ctx.Bind[CreateUserRequest]()
    SaveUser(input)
} catch http.BindError err {
    log.Printf("invalid request: %v", err)
    return ctx.JSON(400, struct(Message: "invalid request body"))
} catch err {
    log.Printf("save user: %v", err)
    return ctx.JSON(500, struct(Message: "could not save user"))
}
```

For a query endpoint, bind directly into a request class:

```gpp
class UserSearch {
	Name string
	Active bool
}

func SearchUsers(ctx *http.Context) error @{http.GET("/users")} {
	query := UserSearch()
	if err := ctx.Bind(query); err != nil {
		return err
	}
	return ctx.JSON(200, users.Search(query))
}
```

## Shared request behavior and middleware

For common app-wide work, the server calls `_beforeRequest(ctx)` before request handling and `_afterRequest(ctx)` after the request is handled. The inherited `_handle(ctx)` method runs before route dispatch and returns `nil` by default. Override it for a procedural handler: if it writes a response, annotated routes are skipped; if it returns without writing, routes are tried. Return an error to invoke the server's error handler. `_handle` can be the app's only handler or work with annotated routes as fallbacks. These hooks are useful for metrics, auditing, and application checks:

```go
class App : http.Server {
	func _beforeRequest(ctx *http.Context) error {
		ctx.Set("request-id", newRequestID())
		return nil
	}

	func _afterRequest(ctx *http.Context) error {
		logRequest(ctx.Get("request-id"), ctx.Status)
		return nil
	}
}
```

Existing Go middleware remains usable. `_beforeListen()` runs after the underlying `HTTPServer` and its handler have been prepared, so it can wrap the handler with a standard middleware stack:

```go
class App : http.Server {
	func _beforeListen() error {
		this.HTTPServer.Handler = Logging(Recover(this.HTTPServer.Handler))
		return nil
	}
}
```

There is no special middleware annotation: use the hooks for the simple lifecycle cases and ordinary `net/http` middleware when you need composable or third-party behavior.

### OpenTelemetry

Add inbound tracing and HTTP metrics by wrapping the prepared server handler with
[`otelhttp`](https://pkg.go.dev/go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp):

```gpp
import (
    http "gpp/http"
    otelhttp "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

class App : http.Server {
    func _beforeListen() error {
        this.HTTPServer.Handler = otelhttp.NewHandler(
            this.HTTPServer.Handler,
            "my-app",
        )
        return nil
    }
}
```

`_beforeListen()` runs after `http.Server` has assembled its handler, so this
wrapper covers server routes, mounted route groups, and static files. The active
trace context is available to handlers through `ctx.Request.Context()`. Add the
`otelhttp` module to your application's Go dependencies, initialize an
OpenTelemetry SDK and exporter (commonly OTLP) before calling `Listen()`, and
shut down the SDK after `Listen()` returns so it can flush telemetry. The
[`OpenTelemetry Go getting-started guide`](https://opentelemetry.io/docs/languages/go/getting-started/)
covers SDK setup and the [exporter guide](https://opentelemetry.io/docs/languages/go/exporters/)
covers sending telemetry to a collector or backend. Long-lived WebSocket
connections keep the server span open for the lifetime of the connection.

## Accounts

The mountable Accounts service is experimental and lives in [`gpp/exp/http`](/library/exp-http). It works with this package’s `http.Server`, `http.Context`, and `http.Auth` annotation. See the [Accounts guide](/library/exp-http#accounts) for setup and hooks.

## Templates and error pages

`http.Server` accepts either a pre-parsed `Template *html/template.Template`
set or `TemplateFiles []string`. Assign `Template` when reusing a parsed set;
`TemplateFiles` are reparsed on every request so edits appear without restarting
the server, which is useful during development. When `ENV=production`, the files
are parsed once and reused. Do not set both. For example,
assign a parsed Go template set to use standard template names and `define`
blocks with `ctx.HTML`:

```gpp
import "html/template"

views := template.New("views")
if _, err := views.Parse(`
{{define "Page"}}<h1>{{.}}</h1>{{end}}
{{define "error"}}<h1>{{.Code}} {{.Message}}</h1>{{end}}
{{define "/users/{id}"}}<h1>{{.Name}}</h1>{{end}}
`); err != nil {
    panic(err)
}
app := App(Template: views)
```

For live template edits, pass the source files instead:

```gpp
app := App(TemplateFiles: []string{"views/users.html", "views/errors.html"})
```

`ctx.HTML` first looks up the supplied key as an exact Go template name. If the
key is a request path and has no exact match, it checks named templates with
`{id}` path segments, such as `/users/{id}` matching `/users/123`; patterns
with more literal segments take precedence. Path values are not merged into the
template data, so pass them from the route handler as usual. Go `define` blocks
remain available to each executed template through the shared set.

When `Template` is nil, `ctx.HTML` continues to use GPP's registered template
system. A handler can render a GPP-declared template with typed application data:

```go
template ProfilePage(user User) {
	<h1>{{.Name}}</h1>
	<p>{{.Email}}</p>
}

class App : http.Server {
	func Profile(ctx *http.Context) error @{http.GET("/profile/{id}")} {
		user := loadUser(ctx.Param("id"))
		return ctx.HTML(200, user, "ProfilePage")
	}
}
```

`ctx.HTML` takes optional `status`, `data`, and `key` arguments in that order. Status defaults to 200, data defaults to `nil`, and an omitted key uses the current request path. With a standard `Template` set, the path can match a named `{id}` pattern; with `Template` unset, it can match a GPP `tpl.Path` declaration. `ctx.HTML(404, data, "NotFound")` selects a named template and status, and `ctx.HTML(201)` sets a status without passing data. `ctx.Template` remains an obsolete alias for `ctx.HTML`. For server-generated errors, GPP automatically uses a template named `error` when one is defined in the configured template set or current GPP template scope; otherwise it renders the built-in error page. For GPP URL-bound templates and generated `TypedTemplates.Name` functions, see the [template guide](/library/templates). When managed GPP template source files are present, the server lifecycle starts a watcher that reloads them after edits.

## HTTPS and deployment boundaries

For direct HTTPS, pass both certificate files to `Listen`:

```gpp
App().Listen(8443, certFile: "server.crt", keyFile: "server.key")
```

GPP loads the key pair and serves TLS 1.2 or newer. Certificate provisioning and renewal remain explicit; for automatic certificates or edge-wide rate limits, terminate HTTPS at a reverse proxy or load balancer. If you need a custom TLS configuration such as SNI-based certificate selection, create a `tls.Listener` in Go and pass it to `ServeTLS(listener)`.

## Graceful termination

The server installs SIGINT and SIGTERM handling and begins a bounded graceful shutdown when either signal arrives. It calls `_beforeShutdown`, drains requests through Go's `http.Server.Shutdown`, then calls `_afterShutdown`. Override the hooks for readiness changes, worker cleanup, or final logging; override `Shutdown(ctx)` only when the application needs a different shutdown trigger or policy.

```go
class App : http.Server {
	func _beforeShutdown() error {
		markNotReady()
		return nil
	}

	func _afterShutdown() error {
		flushTelemetry()
		return nil
	}
}
```

The default signal path uses a ten-second context. For tests or application-controlled termination, call `app.Shutdown(ctx)` directly.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/http`. This section lists exported declarations and their source signatures.

### Classes

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Account</code></p>
<div class="api-declaration-description">
<p>Account is the authenticated identity shared by the HTTP server and account services.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>ID</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Email</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>SignupType</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Verified</code></td>
<td><code>bool</code></td>
<td></td>
</tr>
<tr>
<td><code>Roles</code></td>
<td><code>[]string</code></td>
<td></td>
</tr>
</tbody>
</table>
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func HasRole(role string) bool</code></p>
<div class="api-signature-description">
<p>HasRole reports whether the account has the named role.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class BindError</code></p>
<div class="api-declaration-description">
<p>BindError wraps a request binding failure while preserving its cause.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>Cause</code></td>
<td><code>error</code></td>
<td></td>
</tr>
</tbody>
</table>
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Error() string</code></p>
<div class="api-signature-description">
<p>Error formats the binding failure and its cause.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Unwrap() error</code></p>
<div class="api-signature-description">
<p>Unwrap returns the original request binding cause.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Context</code></p>
<div class="api-declaration-description">
<p>Context provides request data and response helpers to an HTTP handler.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>Response</code></td>
<td><code>stdhttp.ResponseWriter</code></td>
<td></td>
</tr>
<tr>
<td><code>Request</code></td>
<td><code>*stdhttp.Request</code></td>
<td></td>
</tr>
<tr>
<td><code>BaseURL</code></td>
<td><code>string</code></td>
<td>BaseURL is the optional canonical public origin configured on the hosting Server.</td>
</tr>
<tr>
<td><code>Values</code></td>
<td><code>map[string]any</code></td>
<td></td>
</tr>
<tr>
<td><code>Data</code></td>
<td><code>map[string]any</code></td>
<td></td>
</tr>
<tr>
<td><code>Status</code></td>
<td><code>int</code></td>
<td></td>
</tr>
<tr>
<td><code>Written</code></td>
<td><code>bool</code></td>
<td></td>
</tr>
<tr>
<td><code>Conn</code></td>
<td><code>*websocket.Conn</code></td>
<td></td>
</tr>
<tr>
<td><code>SSE</code></td>
<td><code>*SSEStream</code></td>
<td></td>
</tr>
<tr>
<td><code>TemplateScope</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Templates</code></td>
<td><code>*htmltemplate.Template</code></td>
<td></td>
</tr>
<tr>
<td><code>Account</code></td>
<td><code>*Account</code></td>
<td></td>
</tr>
<tr>
<td><code>Session</code></td>
<td><code>*Session</code></td>
<td></td>
</tr>
<tr>
<td><code>CSRFToken</code></td>
<td><code>string</code></td>
<td></td>
</tr>
</tbody>
</table>
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Set(name string, value any)</code></p>
<div class="api-signature-description">
<p>Set stores a value for use by other handlers during the same request.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Get(name string) any</code></p>
<div class="api-signature-description">
<p>Get returns a value previously stored on this request context.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Flash(kind string, value string) error</code></p>
<div class="api-signature-description">
<p>Flash sets a short-lived, one-time cookie for a template to display after a redirect.
The kind selects the toast style; values are plain text, never secrets.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Param(name string) string</code></p>
<div class="api-signature-description">
<p>Param returns the named wildcard path value for this request.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Query(name string) string</code></p>
<div class="api-signature-description">
<p>Query returns the first URL query value with the given name.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Bind(target any) error</code></p>
<div class="api-signature-description">
<p>Bind decodes GET and HEAD query values, JSON bodies, or URL-encoded and
multipart form bodies according to the request. JSON and form bodies are
limited to 1 MiB; failures are wrapped in BindError.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func BindQuery(target any) error</code></p>
<div class="api-signature-description">
<p>BindQuery decodes URL query values into target. Repeated values can bind to slices.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func BindJSON(target any) error</code></p>
<div class="api-signature-description">
<p>BindJSON decodes a JSON request body into target, limited to 1 MiB.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func BindForm(target any) error</code></p>
<div class="api-signature-description">
<p>BindForm decodes URL-encoded or multipart form fields into target, limited to 1 MiB.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Write(status int, body []byte, contentType string) error</code></p>
<div class="api-signature-description">
<p>Write sends a response body with the given status and content type.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Text(value string) error</code></p>
<div class="api-signature-description">
<p>Text writes value as a plain-text response with status 200.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Text(status int, value string) error</code></p>
<div class="api-signature-description">
<p>Text writes value as a plain-text response with the given status.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func JSON(value any) error</code></p>
<div class="api-signature-description">
<p>JSON encodes value as a JSON response with status 200.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func JSON(status int, value any) error</code></p>
<div class="api-signature-description">
<p>JSON encodes value as a JSON response with the given status.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Respond(status int, data any) error</code></p>
<div class="api-signature-description">
<p>Respond negotiates HTML or JSON from the request's Accept header. JSON is
the default when either format is acceptable; unsupported formats get 406.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Respond() error</code></p>
<div class="api-signature-description">
<p>Respond writes the context's data using the negotiated response format.
The server calls this automatically when a handler returns without writing.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func HTML(status int = 200, data any = nil, key string = "") error</code></p>
<div class="api-signature-description">
<p>HTML renders a template as an HTML response. An empty key uses the request
path; a path key can match a registered GPP template or a named template
pattern such as /users/{id}.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Template(status int = 200, data any = nil, key string = "") error</code></p>
<div class="api-signature-description">
<p>Template is deprecated; use HTML with the same arguments.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Redirect(url string, status int)</code></p>
<div class="api-signature-description">
<p>Redirect sends the client to url using the supplied HTTP status code.
Redirect sends a redirect response to url with the given status.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Server</code></p>
<div class="api-declaration-description">
<p>Server runs an HTTP application with annotated routes, middleware hooks, and mounted routers.
A server handles its routes before registered mountables and serves matching
static files before handlers. Call Listen or Serve to start it.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>HTTPServer</code></td>
<td><code>*stdhttp.Server</code></td>
<td></td>
</tr>
<tr>
<td><code>Name</code></td>
<td><code>string</code></td>
<td>Name identifies this server in compact log messages; combined log output omits it.</td>
</tr>
<tr>
<td><code>Logger</code></td>
<td><code>*log.Logger</code></td>
<td>Logger receives request access lines and server failures. Nil suppresses request and failure logs and prints only startup output.</td>
</tr>
<tr>
<td><code>CombinedLogFormat</code></td>
<td><code>bool</code></td>
<td>CombinedLogFormat writes Apache/Nginx Combined Log Format; false uses compact key-value access lines.</td>
</tr>
<tr>
<td><code>BaseURL</code></td>
<td><code>string</code></td>
<td>BaseURL optionally sets the canonical public origin used to generate absolute links.</td>
</tr>
<tr>
<td><code>Template</code></td>
<td><code>*htmltemplate.Template</code></td>
<td>Template is the html/template set used by Context.HTML. Parse named views into it before serving.</td>
</tr>
<tr>
<td><code>TemplateFiles</code></td>
<td><code>[]string</code></td>
<td>TemplateFiles are parsed on every request so edits appear without restarting the server. Use Template to reuse a pre-parsed set.</td>
</tr>
<tr>
<td><code>PublicDir</code></td>
<td><code>string</code></td>
<td>PublicDir optionally serves a directory from the root URL before handlers and routes.</td>
</tr>
<tr>
<td><code>DirListing</code></td>
<td><code>bool</code></td>
<td>DirListing enables directory listings for the PublicDir mount; disabled by default.</td>
</tr>
<tr>
<td><code>PublicCacheControl</code></td>
<td><code>string</code></td>
<td>PublicCacheControl overrides the default public, max-age=300 policy for static files.</td>
</tr>
</tbody>
</table>
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Mount(router any, addresses ...string) error</code></p>
<div class="api-signature-description">
<p>Mount registers a Mountable GPP class at one or more host and path addresses.
Call it before Listen or Serve; each address may select a host and path prefix.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Listen(<br>&nbsp;&nbsp;    port int = 0, certFile string = "", keyFile string = "", ips []string = nil,<br>&nbsp;&nbsp;    unix string = ""<br>&nbsp;&nbsp;) error</code></p>
<div class="api-signature-description">
<p>Listen binds TCP listeners on port and optional IP addresses, or a Unix
socket. Port zero selects an available port; multiple IP listeners share
the selected port. Supplying both certFile and keyFile enables HTTPS on TCP.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Serve(listener net.Listener) error</code></p>
<div class="api-signature-description">
<p>Serve runs the application using an existing plain listener.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func ServeTLS(listener net.Listener) error</code></p>
<div class="api-signature-description">
<p>ServeTLS runs the application on an existing TLS listener.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Shutdown(ctx context.Context) error</code></p>
<div class="api-signature-description">
<p>Shutdown gracefully stops the server and runs its shutdown hooks.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Session</code></p>
<div class="api-declaration-description">
<p>Session describes the authenticated session without exposing its cookie token.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>CreatedAt</code></td>
<td><code>time.Time</code></td>
<td></td>
</tr>
<tr>
<td><code>ExpiresAt</code></td>
<td><code>time.Time</code></td>
<td></td>
</tr>
<tr>
<td><code>SetupOnly</code></td>
<td><code>bool</code></td>
<td></td>
</tr>
<tr>
<td><code>Bearer</code></td>
<td><code>bool</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class SSEStream</code></p>
<div class="api-declaration-description">
<p>SSEStream writes server-sent events to the current HTTP response. The first
write sets event-stream and no-cache headers; each event is flushed immediately.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>Context</code></td>
<td><code>*Context</code></td>
<td></td>
</tr>
<tr>
<td><code>Started</code></td>
<td><code>bool</code></td>
<td></td>
</tr>
</tbody>
</table>
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Write(data string, event string = "", id *string = nil, retryMS *int = nil) error</code></p>
<div class="api-signature-description">
<p>Write sends one event and flushes it. Data may contain multiple lines;
event names cannot contain line breaks, IDs cannot contain NUL or line
breaks, and retryMS must not be negative.</p>
</div>
</div>
</div>
</div>

### Extensions

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend *Context</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Bind[T any]() (T, error)</code></p>
<div class="api-signature-description">
<p>Bind decodes the request into T using the request method and content type.</p>
</div>
</div>

</div>
</div>

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend *websocket.Conn</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Read(message *string) error</code></p>
<div class="api-signature-description">
<p>Read receives a text message from the WebSocket connection.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Write(message string) error</code></p>
<div class="api-signature-description">
<p>Write sends a text message to the WebSocket connection.</p>
</div>
</div>

</div>
</div>

### Annotations

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Auth(roles ...string) on class, method</code></p>
<div class="api-signature-description">
<p>Auth requires a signed-in account and, when roles are supplied, one of those roles.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Body() on parameter</code></p>
<div class="api-signature-description">
<p>Body binds a JSON or form request body to a handler parameter.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation CacheControl(policy string) on class, method</code></p>
<div class="api-signature-description">
<p>CacheControl sets the response cache policy; method metadata overrides the
class default. It also applies to static responses when set on the server.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation DELETE(path string) on method</code></p>
<div class="api-signature-description">
<p>DELETE binds a handler method to a DELETE route.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Files(path string, dir string, DirListing bool = false) on class</code></p>
<div class="api-signature-description">
<p>Files mounts a static directory under path before handler routing. Directory
listings are disabled by default; static responses use the server cache and
compression behavior.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation GET(path string) on method</code></p>
<div class="api-signature-description">
<p>GET binds a handler method to a GET route.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Mountable() on class</code></p>
<div class="api-signature-description">
<p>Mountable marks a class that a Server can mount as a route module.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation PATCH(path string) on method</code></p>
<div class="api-signature-description">
<p>PATCH binds a handler method to a PATCH route.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Path(name string = "") on parameter</code></p>
<div class="api-signature-description">
<p>Path binds a route wildcard to a handler parameter; the parameter name is the default.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation POST(path string) on method</code></p>
<div class="api-signature-description">
<p>POST binds a handler method to a POST route.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Prefix(path string) on class</code></p>
<div class="api-signature-description">
<p>Prefix prepends a shared path to routes declared on a server or mountable class.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation PUT(path string) on method</code></p>
<div class="api-signature-description">
<p>PUT binds a handler method to a PUT route.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Query(name string = "") on parameter</code></p>
<div class="api-signature-description">
<p>Query binds a query value to a handler parameter; the parameter name is the default.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation RateLimit(requests int, window time.Duration) on class, method</code></p>
<div class="api-signature-description">
<p>RateLimit adds a per-client-IP token bucket at class or route scope. Limits
stack across server, mountable, and handler scopes; rejections return 429 and
Retry-After. The limiter is in-process and does not trust X-Forwarded-For.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation SSE() on method</code></p>
<div class="api-signature-description">
<p>SSE marks a GET handler that writes an event stream through Context.SSE.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Title(text string) on method</code></p>
<div class="api-signature-description">
<p>Title adds a human-readable title to a route.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation WebSocket(path string) on method</code></p>
<div class="api-signature-description">
<p>WebSocket binds a handler to a WebSocket upgrade route.</p>
</div>
</div>

<!-- generated-library-api:end -->
## Further reading

- [HTTP specification](/reference/specifications/std.http)
- [Server-Sent Events](/reference/specifications/std.http.sse)
- [WebSocket handlers](/reference/specifications/std.http.websocket)
- [Server lifecycle, middleware, and shutdown](/reference/specifications/std.http.lifecycle)
- [OpenAPI and Swagger](/reference/specifications/openapi-swagger)
- [OAuth/OIDC](/reference/specifications/http.oauth)
- [HTTP template integration](/reference/specifications/tpl.http)
- [HTTP feature guide](/guide/http)
