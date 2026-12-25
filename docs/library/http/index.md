# `gpp/http`

Starting an HTTP server in Go is easy. Turning it into an application means making a series of connected decisions: route registration, shared request behavior, authentication, static assets and templates, API documentation, TLS, error responses, and graceful termination. Those concerns tend to spread across handlers, middleware stacks, setup functions, and signal code.

`gpp/http` brings much of that application shape into one GPP server class. Annotations declare routes and server features, `Listen(...)` selects the listener addresses, and lifecycle hooks provide places for app-wide behavior. The package wires these into Go's `net/http` server. You can keep using ordinary Go handlers, middleware, listeners, and libraries when a deployment needs something more specific.

## Why use it

The goal is to make the routine shape of a service easy to see and maintain. A route lives beside its handler, a class-level annotation configures the server, and built-in integrations such as OAuth/OIDC and Swagger do not need hand-written infrastructure routes. The result is less setup code between the application and Go's HTTP primitives.

## HTTP client

The experimental HTTP client and Accounts service are provided by [`gpp/exp/http`](./exp-http). The `gpp/http` package documented here provides the server, request context, and annotations.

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

`Listen()` creates the listener and runs the server. Its optional `port` defaults to `0`, letting the operating system choose an available port; with multiple `ips`, the first listener chooses a free port and the others use that same port. `this.HTTPServer.Addr` contains the first listener address for lifecycle hooks such as `_afterListen()`. With no `ips` argument, it listens on all available local addresses. Pass an IP list to bind the same port on selected interfaces, or pass `unix` to bind a Unix-domain socket. Pass both `certFile` and `keyFile` to serve HTTPS directly; without them, `Listen` serves HTTP. Set the optional `Logger` field to a `*log.Logger` to receive request access lines, failure details, template reload errors, and the startup message. When `Logger` is nil, the server prints only its startup message to standard output; request and failure logs are suppressed, and the Go global logger is not used. By default, access lines use a compact key-value format such as `API: GET /users status=200 bytes=42 duration=3ms`. Set `CombinedLogFormat: true` to use Apache/Nginx Combined Log Format instead. Set the optional `Name` field to prefix compact log messages; Combined Log Format access lines omit the name so they remain compatible with log parsers. Configure the supplied logger without a prefix or flags for parser-ready Combined Log Format output. If the listener is bound to every interface, the startup message uses `http://localhost:8080` instead of an unspecified wildcard address.

Set the server's `BaseURL` to its canonical public origin when the app needs
absolute links, such as verification and recovery links from a mounted Accounts
service. It must be an absolute HTTP or HTTPS URL; the server passes it to each
request context, so mountables use the same configured origin.

```gpp
app.Listen(8443, certFile: "server.crt", keyFile: "server.key")
```

GPP loads the certificate and key, enforces TLS 1.2 or newer, and logs an HTTPS address. `Serve(listener)` accepts a plain listener; use `ServeTLS(listener)` when you have already wrapped a listener with Go's `tls.NewListener` and need custom TLS configuration. Certificate renewal and automatic certificate provisioning remain the deployment's responsibility.

Choose one listener configuration per server. To bind multiple interfaces to
the same port, pass an IP list:

```gpp
app.Listen(8080, ips: string["127.0.0.1", "192.168.1.10"])
```

To use a Unix socket, pass `unix` instead; it cannot be combined with `ips` or HTTPS certificate arguments:

```gpp
app.Listen(unix: "./app.sock")
```

Static files are checked before `_handle(ctx)` and route dispatch, regardless of whether they come from `PublicDir` or an `http.Files` annotation. A matching GET or HEAD file is served first; directory requests serve `index.html`, or `index.htm` when `index.html` is absent. Directory listings are disabled by default, so a directory without an index falls through to the handler and then registered routes. Set `DirListing: true` on the server or on an `http.Files` annotation to enable listings for that mount. Static responses use `Cache-Control: public, max-age=300` by default, retain `FileServer` conditional caching, and use gzip for compressible content when requested. Range responses are not compressed.

Set the inherited `PublicDir` field to serve a directory from `/` without route annotations:

```gpp
AppServer(PublicDir: "./public").Listen(8080)
```

Use `AppServer(PublicDir: "./public", DirListing: true)` to enable directory listings for the root mount.

Set `PublicCacheControl` to override the cache policy for static files. For fingerprinted assets, for example, use a longer policy such as `public, max-age=31536000, immutable`. For application routes, `http.CacheControl(policy)` sets a response policy on a method; a class-level annotation provides the default for its routes, and a method-level annotation overrides it. Use `http.CacheControl("no-store")` for private responses and one-time secrets.

`http.RateLimit(requests, window)` uses a token bucket keyed by the connected client's IP address. A server-class annotation sets one shared per-IP budget across requests to the server; a mountable-class annotation sets another budget across that router; a method annotation adds a separate per-route budget. These limits stack. The bucket starts with `requests` tokens and refills at `requests/window`; rejected requests receive `429 Too Many Requests` and a `Retry-After` header.

```gpp
class App : http.Server @{http.RateLimit(600, time.Minute)} {
    func SignIn(ctx *http.Context) error @{http.POST("/signin"), http.RateLimit(5, time.Minute)} {
        // Handle sign-in.
        return nil
    }
}
```

The default limiter is in-process and keeps a bounded set of buckets; process restarts reset it, and separate instances do not share state. Behind a reverse proxy, all clients may appear to have the proxy's IP, because GPP does not trust `X-Forwarded-For` automatically. Use a trusted proxy's rate limiter for broad traffic protection and limits that must span instances.

Use `http.Files(path, directory)` annotations when files should live under specific URL prefixes or when you need multiple static mounts. These mounts use the same precedence and cache/compression behavior as `PublicDir`; pass `DirListing: true` to enable listing for one mount.

The annotations set the URL prefix, static-file mount, OpenAPI document, and Swagger UI. `GET`, `POST`, `PUT`, `PATCH`, and `DELETE` annotations attach routes to methods; the handler still receives a normal request context and can return ordinary Go errors.

**The two API-documentation annotations do a lot of work.** `http.OpenAPI` generates an OpenAPI 3.0.3 document for routes with JSON request or response contracts; `http.Swagger` serves the bundled UI and connects it to that document. Put these annotations on a server class to document routes declared there, or on a mountable class to document that route group. A mountable's docs paths are relative to its mount path, and its document contains that group's routes. Open the UI, choose an operation, and use its **Try it out** control to send a request to the running API and inspect the response.

## HTTP annotation catalog

These are the annotations declared by `gpp/http`. They replace mux registration, static-file wiring, or API-documentation plumbing with metadata beside the server and its methods. Listener addresses are arguments to `Listen`.

| Annotation | Applies to | What it configures | Ceremony it removes |
| --- | --- | --- | --- |
| `http.Prefix(path)` | Server or mountable class | Prefix for its routes | Keeps a common `/api` or `/v1` prefix out of every route declaration. |
| `http.Mountable` | Class | Marks a class as eligible for `Server.Mount`. | Makes the class's annotated routes available as a reusable module. |
| `http.GET(path)` | Handler method | GET route | Replaces explicit mux registration and keeps the route next to its handler. |
| `http.POST(path)` | Handler method | POST route | Same route-to-method declaration for writes and submissions. |
| `http.PUT(path)` | Handler method | PUT route | Same route-to-method declaration for full updates. |
| `http.PATCH(path)` | Handler method | PATCH route | Same route-to-method declaration for partial updates. |
| `http.DELETE(path)` | Handler method | DELETE route | Same route-to-method declaration for deletes. |
| `http.Title(text)` | Handler method | Human-readable route title | Adds a display title to route metadata and to built-in Accounts navigation for subclass routes. |
| `http.Description(text)` | Handler method | Human-readable route description | Describes the route in generated documentation and built-in Accounts navigation. |
| `http.Path(name = "")` | Handler parameter | Binds a route wildcard; defaults to the parameter name. | Avoids a separate `ctx.Param` lookup and string conversion. |
| `http.Query(name = "")` | Handler parameter | Binds query values; defaults to the parameter name. | Avoids manual query lookup and scalar parsing. |
| `http.Body` | Handler parameter | Binds a JSON or form request body into a typed parameter. | Avoids creating and populating a request object inside the handler. |
| `http.WebSocket(path)` | Handler method | WebSocket endpoint that handles a GET upgrade | Sends each connection to the annotated handler method. |
| `http.SSE` | Handler method | Optional Server-Sent Events marker | Documents that a GET handler writes an event stream through `ctx.SSE`; it has no routing effect. |
| `http.Files(path, dir, DirListing = false)` | Server class | Static-file mount | Replaces manual `FileServer` and `StripPrefix` registration; listings are opt-in. |
| `http.Blog(contentDir, title = "Blog", baseURL = "", stylesheet = "", pageSize = 10)` | Mountable route group | Markdown blog routes and content directory | Builds post, author, tag, search, and sitemap pages from Markdown files. |
| `http.OpenAPI(path)` | Server or mountable class | Generated OpenAPI endpoint; defaults to `/openapi.json` under that class's route prefix | Avoids maintaining a separate API description and serving handler. |
| `http.Swagger(path)` | Server or mountable class | Bundled Swagger UI; defaults to `/swagger` under that class's route prefix | Avoids adding Swagger assets, page setup, and spec-loading code. Requires `http.OpenAPI` on the same class. |
| `http.OAuth(options...)` | Server class | OAuth/OIDC provider login and callback routes | Replaces hand-written protocol routes and state/token-exchange plumbing; the app still chooses its user and session behavior. |
| `http.Auth(roles...)` | Server class or handler | Requires sign-in; optionally checks one of several roles | Enforces account and role policy through a mounted `gpp/exp/http.Accounts` service. |

`http.Auth` is enforced by the router when a `gpp/exp/http.Accounts` service is mounted:

```gpp
@{http.Auth}
class App : http.Server {
	@{http.GET("/account")}
	func Account(ctx *http.Context) error {
		return ctx.JSON(ctx.Account)
	}
}
```

`@{http.Auth}` requires a signed-in account. `@{http.Auth("admin")}` also checks
the `admin` role. `@{http.Auth("admin", "editor")}` allows either role. Mount
`gpp/exp/http.Accounts` on the same server; startup fails if a
protected route has no account service. A method-level `http.Auth` replaces any
class-level role list for that method. There are no `http.NoAuth` or
`http.Role` annotations. On authenticated routes, `ctx.Session` exposes the
current session's `CreatedAt` and `ExpiresAt` timestamps without exposing its
cookie token. `ctx.Account.Roles` lists roles loaded from the configured
Accounts role table, and `ctx.Account.HasRole("admin")` checks that list inside
a handler. Custom `_authorize` policies can grant domain-specific access that
does not appear in `Roles`. See [Accounts](#accounts) for sign-up, sessions, and
role policy.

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

The source name for `http.Path` must match a wildcard in the route, such as
`http.Path("user_id")` for `/{user_id}`. Path values are required and converted
to the declared parameter type. A missing query value remains its Go zero value
(or nil for a pointer); repeated query
values can bind to slice parameters. A body parameter uses the same content-type
selection as `Context.Bind`: JSON and URL encoded or multipart forms are
supported, with a 1 MiB body limit. Invalid values and malformed bodies are
reported through the server's error handler with status 400. Each non-context
handler parameter must have exactly one of these binding annotations.

Use `Context.Bind`, `BindQuery`, `BindJSON`, or `BindForm` when the handler needs
to choose or inspect binding behavior manually.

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

`Write(data, event = "", id *string = nil, retryMS *int = nil)` requires the
data string. Pass nil to omit an ID or retry field; pass a pointer to an empty
ID to reset the client's last event ID. A retry delay below zero is rejected.
SSE is normally a GET endpoint for browser `EventSource` clients. See the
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

`ctx.Conn` is the underlying `*websocket.Conn`. The `gpp/http` package adds
`Read(&message)` and `Write(message)` extensions for strings; the native
`Read([]byte)` and `Write([]byte)` methods remain available for byte I/O and
return `(n, error)`. Use `websocket.Message.Receive` or `Send` directly when
you need whole binary messages. The framework closes the connection when the
handler returns. Each connection runs the method independently, so local
variables are not shared; mutable fields on the server
instance are shared and need synchronization. Store sockets in application
state only when other handlers or background work need to reach them, such as
for broadcasts.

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

The context provides `Write`, `Text`, `JSON`, `HTML`, `Respond`, and `Redirect` response helpers. Use `Write` for binary or other custom response bodies; it takes the status, body bytes, and content type and updates the response state for the server. Add response fields to `ctx.Data` and return without writing to let the server call `Respond()` automatically. A matching registered view can render a static page even when no route is declared for it. `Respond(status, data)` negotiates HTML or JSON from the request's `Accept` header, so one route can serve a template to browsers and JSON to API clients:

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

`text/html` or `text/*` selects `HTML` using the request path as its template key. JSON is selected when the header is missing, accepts `application/json`, `application/*`, or `*/*`, or gives JSON the higher quality value. JSON wins ties. If neither format is acceptable, `Respond` sends `406 Not Acceptable`. It adds `Vary: Accept` so caches keep the negotiated responses separate. Use `JSON` or `HTML` directly when the route should always return one format. `Context` retains `Request` and `Response` for code that needs the full `net/http` API. `PublicDir` serves matching files from `/`; `Files(path, directory)` mounts a directory under a specific URL prefix. Both are checked before app handlers, while `Prefix(path)` applies a common path prefix to application routes.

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

`Context.Bind` chooses query binding for `GET` and `HEAD`, JSON binding for JSON request bodies, and form binding for URL encoded or multipart form bodies. JSON and form bodies are limited to 1 MiB. Use `BindQuery`, `BindJSON`, or `BindForm` when a handler should select the source explicitly. Native Go struct targets can use `query:"..."` and `form:"..."` tags; both also honor `json:"..."` as a fallback. GPP class fields use the lower-camel field name. Repeated values bind to slice fields. Binding errors are returned to the handler, and application validation remains explicit.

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

The mountable Accounts service is experimental and lives in [`gpp/exp/http`](./exp-http). It works with this package’s `http.Server`, `http.Context`, and `http.Auth` annotation. See the [Accounts guide](./exp-http#accounts) for setup and hooks.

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

#### `Account`

Account is the authenticated identity shared by the HTTP server and account services.


```gpp
class Account
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `ID` | `string` |  |
| `Email` | `string` |  |
| `SignupType` | `string` |  |
| `Verified` | `bool` |  |
| `Roles` | `[]string` |  |


**Methods**

- `func HasRole(role string) bool`

Defined in [context.gpp:35](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/context.gpp#L35).

#### `BindError`

BindError wraps a request binding failure while preserving its cause.


```gpp
class BindError
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `Cause` | `error` |  |


**Methods**

- `func Error() string`
- `func Unwrap() error`

Defined in [context.gpp:19](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/context.gpp#L19).

#### `Blog`

Blog is a mountable Markdown blog route group.


```gpp
class Blog
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `ContentDir` | `string` |  |
| `Title` | `string` |  |
| `BaseURL` | `string` |  |
| `Stylesheet` | `string` |  |
| `PageSize` | `int` |  |


**Methods**

- `func init(contentDir string, title string = "Blog", baseURL string = "", stylesheet string = "", pageSize int = 10)`

Defined in [blog.gpp:24](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/blog.gpp#L24).

#### `Context`

Context provides request data and response helpers to an HTTP handler.


```gpp
class Context
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `Response` | `stdhttp.ResponseWriter` |  |
| `Request` | `*stdhttp.Request` |  |
| `BaseURL` | `string` | BaseURL is the optional canonical public origin configured on the hosting Server. |
| `Values` | `map[string]any` |  |
| `Data` | `map[string]any` |  |
| `Status` | `int` |  |
| `Written` | `bool` |  |
| `Conn` | `*websocket.Conn` |  |
| `SSE` | `*SSEStream` |  |
| `TemplateScope` | `string` |  |
| `Templates` | `*htmltemplate.Template` |  |
| `Account` | `*Account` |  |
| `Session` | `*Session` |  |
| `CSRFToken` | `string` |  |


**Methods**

- `func Set(name string, value any)` — Set stores a value for use by other handlers during the same request.
- `func Get(name string) any` — Get returns a value previously stored on this request context.
- `func Flash(kind string, value string) error` — Flash sets a short-lived, one-time cookie for a template to display after a redirect.
The kind selects the toast style; values are plain text, never secrets.
- `func Param(name string) string` — Param returns the named wildcard path value for this request.
- `func Query(name string) string` — Query returns the first URL query value with the given name.
- `func Bind(target any) error` — Bind decodes the request body according to its Content-Type.
- `func BindQuery(target any) error`
- `func BindJSON(target any) error` — BindJSON decodes a JSON request body into target.
- `func BindForm(target any) error` — BindForm decodes form fields into target.
- `func Write(status int, body []byte, contentType string) error` — Write sends a response body with the given status and content type.
- `func Text(value string) error` — Text writes value as a plain-text response with status 200.
- `func Text(status int, value string) error`
- `func JSON(value any) error` — JSON encodes value as a JSON response with status 200.
- `func JSON(status int, value any) error`
- `func Respond(status int, data any) error` — Respond negotiates HTML or JSON from the request's Accept header. JSON is
the default when either format is acceptable; unsupported formats get 406.
- `func Respond() error` — Respond writes the context's data using the negotiated response format.
The server calls this automatically when a handler returns without writing.
- `func HTML(status int = 200, data any = nil, key string = "") error` — HTML renders a template as an HTML response. An empty key uses the request path.
- `func Template(status int = 200, data any = nil, key string = "") error`
- `func Redirect(url string, status int)` — Redirect sends the client to url using the supplied HTTP status code.

Defined in [context.gpp:59](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/context.gpp#L59).

#### `OAuthIdentity`


```gpp
class OAuthIdentity
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `Provider` | `string` |  |
| `ID` | `string` |  |
| `Email` | `string` |  |
| `Name` | `string` |  |
| `Picture` | `string` |  |
| `EmailVerified` | `bool` |  |
| `Claims` | `map[string]any` |  |

Defined in [oauth.gpp:31](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/oauth.gpp#L31).

#### `OAuthToken`


```gpp
class OAuthToken
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `AccessToken` | `string` |  |
| `RefreshToken` | `string` |  |
| `TokenType` | `string` |  |
| `Expiry` | `time.Time` |  |
| `Scopes` | `[]string` |  |

Defined in [oauth.gpp:41](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/oauth.gpp#L41).

#### `Server`

Server runs an HTTP application with annotated routes, middleware hooks, and mounted routers.


```gpp
class Server
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `HTTPServer` | `*stdhttp.Server` |  |
| `Name` | `string` | Name identifies this server in its log messages. |
| `Logger` | `*log.Logger` | Logger receives request access lines and server failure details. Nil prints only the startup message. |
| `CombinedLogFormat` | `bool` | CombinedLogFormat writes access lines in Apache/Nginx Combined Log Format; false uses compact key-value lines. |
| `BaseURL` | `string` | BaseURL optionally sets the canonical public origin used to generate absolute links. |
| `Template` | `*htmltemplate.Template` | Template is the html/template set used by Context.HTML. Parse named views into it before serving. |
| `TemplateFiles` | `[]string` | TemplateFiles are parsed on every request so edits appear without restarting the server. Use Template to reuse a pre-parsed set. |
| `PublicDir` | `string` |  |
| `DirListing` | `bool` |  |
| `PublicCacheControl` | `string` |  |


**Methods**

- `func Mount(router any, addresses ...string) error` — Mount registers a router class at one or more host and path addresses.
- `func Listen(port int = 0, certFile string = "", keyFile string = "", ips []string = nil, unix string = "") error` — Listen binds the configured TCP or Unix listeners and runs the server.
- `func Serve(listener net.Listener) error` — Serve runs the application using an existing listener.
- `func ServeTLS(listener net.Listener) error` — ServeTLS runs the application on an existing TLS listener.
- `func Shutdown(ctx context.Context) error` — Shutdown gracefully stops the server and runs its shutdown hooks.

Defined in [server.gpp:1589](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/server.gpp#L1589).

#### `Session`

Session describes the authenticated session without exposing its cookie token.


```gpp
class Session
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `CreatedAt` | `time.Time` |  |
| `ExpiresAt` | `time.Time` |  |
| `SetupOnly` | `bool` |  |
| `Bearer` | `bool` |  |

Defined in [context.gpp:51](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/context.gpp#L51).

#### `SSEStream`

SSEStream writes server-sent events to the current HTTP response.


```gpp
class SSEStream
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `Context` | `*Context` |  |
| `Started` | `bool` |  |


**Methods**

- `func Write(data string, event string = "", id *string = nil, retryMS *int = nil) error` — Write sends one event and flushes it so the client can receive it immediately.

Defined in [sse.gpp:11](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/sse.gpp#L11).

### Types

#### `BlogPage`

BlogPage is the data passed to a custom HTML template for a blog route.


```gpp
type BlogPage struct {
	Kind         string
	BasePath     string
	BaseURL      string
	SiteTitle    string
	Stylesheet   string
	Title        string
	Description  string
	CanonicalURL string
	Query        string
	Post         *BlogPost
	Posts        []BlogPostSummary
	Page         int
	PageSize     int
	Total        int
	PreviousURL  string
	NextURL      string
}
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `Kind` | `string` |  |
| `BasePath` | `string` |  |
| `BaseURL` | `string` |  |
| `SiteTitle` | `string` |  |
| `Stylesheet` | `string` |  |
| `Title` | `string` |  |
| `Description` | `string` |  |
| `CanonicalURL` | `string` |  |
| `Query` | `string` |  |
| `Post` | `*BlogPost` |  |
| `Posts` | `[]BlogPostSummary` |  |
| `Page` | `int` |  |
| `PageSize` | `int` |  |
| `Total` | `int` |  |
| `PreviousURL` | `string` |  |
| `NextURL` | `string` |  |

Defined in [blog.gpp:87](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/blog.gpp#L87).

#### `BlogPost`

BlogPost is the public data for a rendered blog article.


```gpp
type BlogPost struct {
	Title       string
	Date        string
	Slug        string
	Author      string
	AuthorURL   string
	Tags        []BlogTag
	Description string
	Image       string
	ImageAlt    string
	Body        htmltemplate.HTML
}
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `Title` | `string` |  |
| `Date` | `string` |  |
| `Slug` | `string` |  |
| `Author` | `string` |  |
| `AuthorURL` | `string` |  |
| `Tags` | `[]BlogTag` |  |
| `Description` | `string` |  |
| `Image` | `string` |  |
| `ImageAlt` | `string` |  |
| `Body` | `htmltemplate.HTML` |  |

Defined in [blog.gpp:107](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/blog.gpp#L107).

#### `BlogPostSummary`

BlogPostSummary is a post entry used in blog indexes and archives.


```gpp
type BlogPostSummary struct {
	Title       string
	URL         string
	Date        string
	Author      string
	AuthorURL   string
	Tags        []BlogTag
	Description string
	Image       string
	ImageAlt    string
}
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `Title` | `string` |  |
| `URL` | `string` |  |
| `Date` | `string` |  |
| `Author` | `string` |  |
| `AuthorURL` | `string` |  |
| `Tags` | `[]BlogTag` |  |
| `Description` | `string` |  |
| `Image` | `string` |  |
| `ImageAlt` | `string` |  |

Defined in [blog.gpp:121](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/blog.gpp#L121).

#### `BlogTag`

BlogTag is a tag label and its archive URL.


```gpp
type BlogTag struct {
	Name string
	URL  string
}
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `Name` | `string` |  |
| `URL` | `string` |  |

Defined in [blog.gpp:134](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/blog.gpp#L134).

### Enums

#### `OAuthProvider`


```gpp
enum OAuthProvider string
```

**Values**

- `Google = "google"`
- `Facebook = "facebook"`
- `GitHub = "github"`
- `Microsoft = "microsoft"`
- `Apple = "apple"`

Defined in [oauth.gpp:23](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/oauth.gpp#L23).

### Extensions

#### `*Context.Bind[T any]() (T, error)`


```gpp
extension func *Context.Bind[T any]() (T, error)
```
Defined in [context.gpp:374](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/context.gpp#L374).

#### `*websocket.Conn.Read(message *string) error`

Read receives a text message from the WebSocket connection.


```gpp
extension func *websocket.Conn.Read(message *string) error
```
Defined in [websocket.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/websocket.gpp#L5).

#### `*websocket.Conn.Write(message string) error`

Write sends a text message to the WebSocket connection.


```gpp
extension func *websocket.Conn.Write(message string) error
```
Defined in [websocket.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/websocket.gpp#L5).

### Annotations

#### `Auth`


```gpp
annotation Auth(roles ...string) on class, method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `Body`


```gpp
annotation Body() on parameter
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `CacheControl`


```gpp
annotation CacheControl(policy string) on class, method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `DELETE`


```gpp
annotation DELETE(path string) on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `Description`


```gpp
annotation Description(text string) on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `Files`


```gpp
annotation Files(path string, dir string, DirListing bool = false) on class
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `GET`


```gpp
annotation GET(path string) on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `Mountable`


```gpp
annotation Mountable() on class
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `OAuth`


```gpp
annotation OAuth(options ...any) on class
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `OpenAPI`


```gpp
annotation OpenAPI(path string = "/openapi.json") on class
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `PATCH`


```gpp
annotation PATCH(path string) on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `Path`


```gpp
annotation Path(name string = "") on parameter
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `POST`


```gpp
annotation POST(path string) on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `Prefix`


```gpp
annotation Prefix(path string) on class
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `PUT`


```gpp
annotation PUT(path string) on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `Query`


```gpp
annotation Query(name string = "") on parameter
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `RateLimit`


```gpp
annotation RateLimit(requests int, window time.Duration) on class, method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `RequestBody`


```gpp
annotation RequestBody(contentType string, description string, example any) on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `ResponseBody`


```gpp
annotation ResponseBody(status int, description string, contentType string, example any) on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `SSE`


```gpp
annotation SSE() on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `Summary`


```gpp
annotation Summary(text string) on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `Swagger`


```gpp
annotation Swagger(path string = "/swagger") on class
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `Tags`


```gpp
annotation Tags(names ...string) on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `Title`


```gpp
annotation Title(text string) on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

#### `WebSocket`


```gpp
annotation WebSocket(path string) on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/http/annotations.gpp#L5).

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
