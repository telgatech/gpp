# GPP HTTP OpenAPI and Swagger Specification

## 1. Overview

`gpp/http.Server` may automatically expose OpenAPI descriptions for its own routes and for mounted route groups that opt in.

Place `http.OpenAPI` and `http.Swagger` on the class that owns the documented
routes. A server class documents routes declared directly on it. A class marked
`http.Mountable` documents only its own routes; its documentation URLs and
OpenAPI paths include the effective mount address and route prefixes.

The feature is enabled declaratively using a server annotation:

```gpp
class App : http.Server @{
    http.OpenAPI
}
```

or with an explicit path:

```gpp
class App : http.Server @{
    http.OpenAPI("/openapi.json")
}
```

No explicit route handler is required.

When `http.OpenAPI` is present, the HTTP runtime automatically registers a GET endpoint serving the generated OpenAPI document.

Optional Swagger UI support may be enabled separately:

```gpp
class App : http.Server @{
    http.OpenAPI("/openapi.json")
    http.Swagger("/swagger")
}
```

The OpenAPI document is the machine-readable API description.

Swagger is an optional interactive UI consuming that OpenAPI document.

These annotations add the OpenAPI document and Swagger UI as separate HTTP endpoints; they do not rewrite or capture application routes. The server continues to serve every declared route normally. Each annotated class's generated OpenAPI document includes only routes whose `http.RequestBody` or `http.ResponseBody` declares a JSON media type. HTML pages and other routes without a JSON contract remain available but are omitted from the API document.

`http.Prefix` on a server class applies to its routes and documentation endpoints. For a mountable class, the server prefix, mount address, and class prefix are combined and applied to its routes and documentation endpoints. Applications that serve pages at `/` and keep JSON routes and docs under `/api` can put the documentation annotations on a mountable API class and mount it at `/api`.

---

# 2. Design Principle

The API description must be derived from the same metadata used to implement the HTTP server.

There must not be a separate API-definition file that developers have to keep synchronized manually.

The model is:

```text
GPP handler declarations
        ↓
HTTP semantic metadata
        ↓
runtime routing
        +
OpenAPI generation
        ↓
/openapi.json
```

The route metadata is the source of truth.

---

# 3. `http.OpenAPI`

Declare:

```gpp
class App : http.Server @{
    http.OpenAPI
}
```

to enable the default OpenAPI endpoint:

```text
GET /openapi.json
```

Equivalent explicit declaration:

```gpp
class App : http.Server @{
    http.OpenAPI("/openapi.json")
}
```

---

# 4. Annotation Declaration

Conceptually:

```gpp
annotation (
    OpenAPI(path string = "/openapi.json") on class
)
```

The annotation is valid only on classes derived from:

```gpp
http.Server
```

Example:

```gpp
class App : http.Server @{
    http.OpenAPI
}
```

---

# 5. Automatic Route Registration

When:

```gpp
@{http.OpenAPI("/openapi.json")}
```

is present, the server automatically exposes:

```text
GET /openapi.json
```

No source-level method is required.

The route behaves like a normal server route for:

```text
routing
middleware
request lifecycle hooks
logging
metrics
shutdown behavior
```

unless explicitly excluded by the HTTP runtime specification.

---

# 6. Response

The OpenAPI endpoint should return:

```text
HTTP 200
Content-Type: application/json
```

with a valid OpenAPI document.

JSON should be the canonical automatically exposed representation.

YAML output is not required for v1.

---

# 7. No Annotation, No Endpoint

If the server does not declare:

```gpp
@{http.OpenAPI}
```

then no OpenAPI route is automatically exposed.

OpenAPI generation is opt-in.

---

# 8. Canonical HTTP Path Syntax

GPP HTTP routes use brace parameters.

Example:

```gpp
func User(ctx *http.Context, id int @{http.Path}) error @{
    http.GET("/users/{id}")
}
```

The canonical syntax is:

```text
/users/{id}
```

not:

```text
/users/:id
```

All HTTP documentation, route metadata, Swagger output, and OpenAPI generation should use `{name}` consistently.

---

# 9. Path Parameter Inference

Given:

```gpp
func User(id int) User @{
    http.GET("/users/{id}")
}
```

the compiler knows:

```text
HTTP method:
    GET

path:
    /users/{id}

path parameter:
    id

type:
    int

response:
    User
```

Therefore the generated OpenAPI operation should include an `id` path parameter automatically.

Conceptually:

```yaml
/users/{id}:
  get:
    parameters:
      - name: id
        in: path
        required: true
        schema:
          type: integer
```

No duplicate path-parameter annotation should be necessary.

---

# 10. Path Parameter Validation

Every route path variable must correspond to a handler-bound value.

Example:

```gpp
func User(id int) User @{
    http.GET("/users/{id}")
}
```

is valid.

This should be rejected:

```gpp
func User(ctx *http.Context) error @{
    http.GET("/users/{id}")
}
```

unless another explicit binding mechanism supplies `id`.

OpenAPI generation should use the already validated HTTP route model rather than independently guessing parameter bindings.

---

# 11. Route Example

Given:

```gpp
class App : http.Server @{
    http.OpenAPI
} {

    func User(ctx *http.Context, id int @{http.Path}) error @{
        http.GET("/users/{id}")
    }

}
```

the server exposes:

```text
GET /users/{id}
GET /openapi.json
```

The generated OpenAPI document contains the `/users/{id}` operation.

---

# 12. Method Mapping

HTTP route annotations map directly to OpenAPI operations.

For example:

```gpp
@{http.GET("/users")}
@{http.POST("/users")}
@{http.PUT("/users/{id}")}
@{http.PATCH("/users/{id}")}
@{http.DELETE("/users/{id}")}
```

map to:

```text
get
post
put
patch
delete
```

under the corresponding OpenAPI paths.

---

# 13. Typed Parameters

Handler parameter types drive OpenAPI parameter schemas when present in the
HTTP operation model. Runtime binding is opt-in through parameter annotations:
`http.Path` binds a route wildcard and `http.Query` binds a query value. Each
annotation accepts an optional source-name override and otherwise uses the
parameter name. `http.Body` binds a typed request body. The first route
parameter remains `*http.Context`.

Examples:

```gpp
func User(ctx *http.Context, id int @{http.Path})
```

becomes an integer parameter.

```gpp
func Search(ctx *http.Context, q string @{http.Query})
```

becomes a string parameter.

```gpp
func Enabled(ctx *http.Context, active bool @{http.Query})
```

becomes a boolean parameter.

The HTTP binding model determines whether each value comes from:

```text
path
query
header
cookie
request body
```

OpenAPI should reuse that binding information.

---

# 14. Request Bodies

Runtime request decoding can use a handler parameter annotated with
`http.Body`, or be performed explicitly through `ctx.Bind`, `ctx.BindJSON`, or
`ctx.BindForm`. `http.RequestBody(contentType, description, example)` documents
the body for OpenAPI and Swagger UI, but does not decode it at runtime. Its
example value supplies the schema and media-type example. When a parameter has
`http.Body` and no `http.RequestBody` annotation is present, OpenAPI derives the
request schema from that parameter's declared type.

Example:

```gpp
func CreateUser(ctx *http.Context) error @{
    http.POST("/users"),
    http.RequestBody("application/json", "The user to create", struct(Name: "Ada"))
}
```

The generated operation should use the annotation's content type, description,
and example for its request-body documentation. Since the runtime binder accepts
an arbitrary target through `any`, the OpenAPI generator must not claim that
the target type is statically known from the call to `ctx.Bind`.

---

# 15. Response Types

Handler return types should contribute response schemas.

Example:

```gpp
func User(id int) User @{
    http.GET("/users/{id}")
}
```

implies a successful response whose body schema is derived from:

```gpp
User
```

---

# 16. Classes as Schemas

Given:

```gpp
class User {
    ID int
    Name string
    Email string
}
```

OpenAPI generation should produce a corresponding object schema.

Conceptually:

```yaml
User:
  type: object
  properties:
    ID:
      type: integer
    Name:
      type: string
    Email:
      type: string
```

Visibility and serialization annotations must be respected.

---

# 17. Anonymous Struct Schemas

Anonymous structs used in HTTP-visible signatures should also generate schemas.

Example:

```gpp
func Status() struct {
    return struct(
        Status: "ok",
        Version: version,
    )
}
```

may expose a structural OpenAPI schema equivalent to:

```text
struct{
    Status string
    Version string
}
```

Internal generated anonymous struct type names must not appear in OpenAPI.

---

# 18. Enum Schemas

Given:

```gpp
enum Status string {
    Pending
    Active
    Disabled
}
```

OpenAPI should represent the enum using its backing type and values.

Conceptually:

```yaml
type: string
enum:
  - Pending
  - Active
  - Disabled
```

Explicit enum backing values should be preserved.

---

# 19. Collections

Standard collection mappings should include:

```text
[]T
    OpenAPI array of T

map[string]T
    OpenAPI object with additionalProperties T
```

Nested combinations should work recursively.

---

# 20. Primitive Mapping

At minimum, map common Go/GPP primitive types:

```text
string
    string

bool
    boolean

int
int8
int16
int32
int64
uint...
    integer

float32
float64
    number
```

More specific OpenAPI formats may be used where clearly appropriate.

---

# 21. Standard Library Types

Common standard types should receive useful OpenAPI schemas.

Examples may include:

```text
time.Time
    string / date-time

[]byte
    encoded binary/string representation as appropriate
```

The mapping table should remain explicit and deterministic.

---

# 22. Serialization Metadata

OpenAPI property names must match actual HTTP serialization behavior.

If:

```gpp
class User @{
    encoding.Serializable
} {
    Name string @{
        encoding.Name("name")
    }
}
```

serializes as:

```json
{
  "name": "..."
}
```

then OpenAPI must also describe the field as:

```text
name
```

not:

```text
Name
```

The API contract must match actual wire behavior.

---

# 23. Ignored Fields

Fields excluded from serialization should also be excluded from generated API schemas.

For example:

```gpp
PasswordHash string @{
    encoding.Ignore
}
```

must not appear in the OpenAPI schema.

---

# 24. Required Fields

Where the GPP type/binding model can determine requiredness, OpenAPI should represent it.

Do not mark every property required merely because it exists as a field.

Requiredness should follow actual request/serialization semantics.

---

# 25. Status Codes

OpenAPI response status codes should come from the HTTP route's response semantics.

Where a handler has a canonical success status, describe it automatically.

Examples:

```text
GET
    normally 200

POST creating a resource
    may be 201 if declared by HTTP metadata

DELETE
    may be 204 if declared
```

Do not infer status semantics merely from the HTTP verb if the runtime does not enforce them.

---

# 26. Explicit HTTP Response Metadata

`http.ResponseBody(status, description, contentType, example)` contributes one OpenAPI response. Multiple declarations describe alternate outcomes. For example:

```gpp
func CreateUser(ctx *http.Context) error @{
    http.POST("/users"),
    http.ResponseBody(201, "User created", "application/json", struct(Id: 1, Name: "Ada")),
    http.ResponseBody(400, "The request is invalid", "application/json", struct(Error: "invalid user"))
}
```

The example value determines the response schema and is included as the media type's OpenAPI `example`. A `struct(...)` literal can provide an inline shape and sample without defining a helper function or a one-use response class. It does not set or validate the handler's runtime status. Use an empty content type and nil example for a response with no body.

---

# 27. Error Responses

Known framework-generated responses may be included where appropriate.

For example:

```text
400
    request binding/validation failure

401
    authentication required

403
    permission denied

404
    route/resource behavior where declared

500
    server error
```

However, OpenAPI generation should not claim application-specific responses that cannot be inferred from the route metadata.

---

# 28. Authentication

HTTP authentication annotations should automatically contribute OpenAPI security metadata.

For example, if a route requires a bearer token, generated OpenAPI should describe that requirement.

The security description should come from the same metadata enforcing authentication at runtime.

---

# 29. Roles and Permissions

Role/permission annotations may contribute documentation extensions or operation descriptions where useful.

However, OpenAPI security semantics should not be distorted merely to encode GPP-specific authorization details.

Standard OpenAPI constructs should be preferred.

---

# 30. Operation IDs

Each operation should receive a stable operation ID.

By default, the source handler name is a natural choice.

Example:

```gpp
func GetUser(id int) User @{
    http.GET("/users/{id}")
}
```

may produce:

```text
operationId: GetUser
```

Operation IDs must be unique within the generated document.

---

# 31. Handler Documentation

Each route may carry OpenAPI documentation annotations alongside its HTTP method annotation. These annotations describe the operation without changing its runtime behavior.

```gpp
func User(ctx *http.Context) error @{
    http.GET("/users/{id}"),
    http.Summary("Get a user"),
    http.Description("Returns the user identified by the path parameter."),
    http.Tags("Users"),
    http.ResponseBody(200, "User returned", "application/json", struct(Id: 1, Name: "Ada")),
    http.ResponseBody(404, "No user exists with that ID", "application/json", struct(Error: "user not found"))
} {
    // Handle the request.
}
```

The annotations map to standard OpenAPI operation fields:

```text
http.Summary(text)                    -> summary
http.Description(text)                -> description
http.Tags(names...)                   -> tags
http.RequestBody(media, text, sample) -> requestBody
http.ResponseBody(code, text, media, ex)  -> responses[code]
```

`Summary` should give the operation a concise, useful label in Swagger UI. `Description` may explain behavior, constraints, side effects, or other details a caller needs. `Tags` group related operations in the UI. Path parameters are inferred from `{name}` in the route, and their schema comes from a matching handler parameter when available.

`ResponseBody` may be applied more than once to document distinct status codes. Its `example` value supplies both the schema type and the OpenAPI media-type example; its value is documentation data and is not sent by the handler. Use a nil example and an empty media type for a response without a body, such as a 204 response. When any explicit response annotations are present, they define the operation's response map. If none are present, the generator keeps its generic 200 response and uses a non-error handler return type as an inferred JSON schema when possible.

Annotations must match what the handler actually sends. OpenAPI metadata does not enforce status codes, content types, or schemas at runtime. Since handlers that write through `ctx.JSON`, `ctx.Text`, or `ctx.HTML` expose those details only in their implementation, annotate them explicitly when Swagger callers need an accurate contract.

---

# 32. Class Documentation

Documentation comments on schema-visible classes and fields should contribute OpenAPI schema descriptions.

Example:

```gpp
// User represents an application account.
class User {

    // Name is the public display name.
    Name string
}
```

The generated schema should preserve those descriptions where practical.

---

# 33. OpenAPI Document Info

The generated document requires API metadata such as:

```text
title
version
description
```

Sensible defaults may come from:

```text
server class name
module metadata
package documentation
build/application metadata
```

Additional HTTP annotations may later customize these values.

Do not require extensive metadata merely to enable OpenAPI.

---

# 34. Default Title

If no explicit title exists:

```gpp
class Shop : http.Server @{
    http.OpenAPI
}
```

may generate a title such as:

```text
Shop API
```

The default should be deterministic.

---

# 35. Default Version

If project/module version information is available, it may be used.

Otherwise a neutral default such as:

```text
0.0.0
```

or another documented default may be supplied.

OpenAPI generation must not fail merely because application version metadata is absent.

---

# 36. OpenAPI Version

The initial implementation should emit one specific supported OpenAPI version consistently.

Prefer a modern OpenAPI 3.x format.

The exact supported version should be exposed as runtime/compiler metadata rather than varying opportunistically.

---

# 37. Endpoint Exclusion

The automatically generated OpenAPI endpoint itself should not normally appear in the generated API description.

Thus:

```text
/openapi.json
```

is infrastructure metadata, not an application API operation.

Likewise the Swagger UI route should normally be excluded.

---

# 38. Route Conflict

Given:

```gpp
class App : http.Server @{
    http.OpenAPI("/openapi.json")
} {

    func Custom() string @{
        http.GET("/openapi.json")
    }

}
```

the compiler should report a route conflict.

Example:

```text
duplicate HTTP route:

GET /openapi.json

automatically registered by:
    @http.OpenAPI

conflicts with:
    App.Custom
```

There must be no silent override or registration-order behavior.

---

# 39. Invalid OpenAPI Path

This should be invalid:

```gpp
@{http.OpenAPI("")}
```

unless an empty path is explicitly defined as meaning the default.

Prefer requiring either:

```gpp
@{http.OpenAPI}
```

or a valid absolute server path:

```gpp
@{http.OpenAPI("/api/openapi.json")}
```

---

# 40. Compile-Time Route Metadata

OpenAPI metadata should be generated primarily from compiler semantic information.

The compiler already knows:

```text
routes
handler signatures
bound parameters
return types
classes
structs
enums
annotations
authentication
serialization metadata
```

Do not rediscover this information through runtime reflection if compile-time metadata is already available.

---

# 41. Runtime Generation

The runtime may construct the final document from compiler-generated metadata.

Conceptually:

```text
compiler
    ↓
static API metadata
    ↓
http.Server runtime
    ↓
OpenAPI JSON
```

This allows runtime server metadata such as configured host information to participate if needed without requiring reflection over handlers.

---

# 42. Deterministic Output

Given the same source program, the OpenAPI document should be deterministic.

Ordering should be stable where JSON generation allows it.

This improves:

```text
source control diffs
API contract tests
generated clients
caching
build reproducibility
```

---

# 43. `http.Swagger`

Swagger UI is optional and separate from OpenAPI generation.

Example:

```gpp
class App : http.Server @{
    http.OpenAPI("/openapi.json")
    http.Swagger("/swagger")
}
```

This automatically exposes:

```text
GET /openapi.json
GET /swagger
```

`/swagger` serves an interactive Swagger UI configured to consume:

```text
/openapi.json
```

---

# 44. Annotation Declaration

Conceptually:

```gpp
annotation (
    Swagger(path string = "/swagger") on class
)
```

It is valid only on:

```gpp
http.Server
```

derived classes.

---

# 45. `http.Swagger` Requires OpenAPI

This should be invalid:

```gpp
class App : http.Server @{
    http.Swagger("/swagger")
}
```

without:

```gpp
http.OpenAPI
```

because Swagger UI requires an API description source.

The compiler should report:

```text
http.Swagger requires http.OpenAPI
```

rather than silently adding OpenAPI.

This preserves explicit behavior.

---

# 46. Swagger UI Source

The Swagger UI frontend may be:

```text
embedded in gpp/http
served from compiler/runtime resources
```

It should not require application developers to install Node.js, npm, or copy frontend assets manually.

---

# 47. No External CDN Requirement

The default Swagger UI implementation should preferably work without depending on a public CDN at runtime.

Required static resources may be embedded in the GPP HTTP library/application binary.

This preserves GPP's single-binary deployment model.

---

# 48. Swagger Route Conflict

This:

```gpp
@{http.Swagger("/swagger")}
```

must conflict with any existing:

```text
GET /swagger
```

application route.

The conflict should be diagnosed at compile time where possible.

---

# 49. Swagger Does Not Define the API

Swagger UI is a presentation layer.

The relationship is:

```text
GPP HTTP metadata
        ↓
OpenAPI document
        ↓
Swagger UI
```

not:

```text
Swagger annotations
        ↓
application routing
```

Application routing remains defined entirely by GPP HTTP routes.

---

# 50. Example Application

```gpp
class App : http.Server @{
    http.OpenAPI
    http.Swagger
} {

    // ListUsers returns all users.
    func ListUsers() []User @{
        http.GET("/users")
    } {
        return DB.Users()
    }

    // User returns one user by ID.
    func User(id int) User @{
        http.GET("/users/{id}")
    } {
        return DB.User(id)
    }

    // CreateUser creates a user.
    func CreateUser(input CreateUser) User @{
        http.POST("/users")
    } {
        return DB.Create(input)
    }

}
```

This automatically provides:

```text
GET  /users
GET  /users/{id}
POST /users

GET  /openapi.json
GET  /swagger
```

---

# 51. Example OpenAPI Structure

The server above may generate conceptually:

```yaml
openapi: 3.x.x

info:
  title: App API

paths:

  /users:

    get:
      operationId: ListUsers

    post:
      operationId: CreateUser

  /users/{id}:

    get:
      operationId: User

      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: integer
```

Schema details should be generated from the actual source types.

---

# 52. No Duplicate API DSL

GPP should not require code such as:

```gpp
openapi {
    path "/users/{id}" {
        ...
    }
}
```

when the route already exists as:

```gpp
func User(id int) User @{
    http.GET("/users/{id}")
}
```

Duplicating route declarations creates synchronization problems and contradicts the compiler-driven model.

---

# 53. Source of Truth

The source-of-truth hierarchy is:

```text
GPP route declaration
        ↓
HTTP semantic model
        ↓
runtime routing

and

HTTP semantic model
        ↓
OpenAPI metadata
```

OpenAPI is a projection of the application, not an independent application definition.

---

# 54. User Overrides

Where OpenAPI cannot infer sufficient documentation, future annotations may add metadata such as:

```text
summary
description
tags
response descriptions
examples
deprecated
```

These should augment the generated model rather than redefine routing or types.

V1 does not require a large OpenAPI-specific annotation surface.

---

# 55. Avoid Annotation Explosion

Do not introduce dozens of annotations merely to mirror every field in the OpenAPI specification.

GPP should infer the common case automatically.

Application code should normally look like:

```gpp
func User(id int) User @{
    http.GET("/users/{id}")
}
```

not:

```gpp
@{
    http.GET(...)
    openapi.Operation(...)
    openapi.Parameter(...)
    openapi.Response(...)
    openapi.Schema(...)
}
```

The latter defeats the purpose of having typed HTTP declarations.

---

# 56. OpenAPI Access From Code

The runtime may expose the generated OpenAPI document programmatically.

Conceptually:

```gpp
doc := server.OpenAPI()
```

However, such an API is optional.

The annotation-driven endpoint is the primary feature.

The presence of:

```gpp
@{http.OpenAPI}
```

must be sufficient by itself.

---

# 57. No Explicit Handler Required

Developers should not need:

```gpp
func OpenAPI(ctx *http.Context) @{
    http.GET("/openapi.json")
} {
    ctx.JSON(this.OpenAPI())
}
```

The annotation replaces all of that boilerplate.

---

# 58. Middleware Behavior

The generated OpenAPI and Swagger routes participate in the server lifecycle.

However, authentication middleware requires careful handling.

By default, API documentation routes should remain accessible unless explicitly protected by application/server configuration.

They should not accidentally inherit endpoint-specific authentication annotations.

Global server middleware may still apply.

---

# 59. Lifecycle Hooks

Generated documentation requests should participate in normal:

```gpp
_beforeRequest
_afterRequest
```

hooks.

This ensures:

```text
request logging
timing
metrics
tracing
```

remain consistent.

---

# 60. Development and Production

The feature should work identically under:

```text
gpp run
gpp build
production binary
```

OpenAPI generation should not depend on source files being present at runtime.

Required metadata must be compiled into the application.

---

# 61. Single-Binary Compatibility

Both:

```text
OpenAPI generation
Swagger UI assets
```

should be compatible with GPP's single executable deployment model.

No external sidecar or documentation server should be required.

---

# 62. OpenAPI Endpoint Performance

The generated document may be constructed once and cached.

Because route/type metadata is normally static after server startup:

```text
first request
    generate + encode

later requests
    serve cached representation
```

is acceptable.

It may alternatively be generated during server initialization.

---

# 63. Development Reload

If `gpp run` supports recompilation/reload of route metadata, the OpenAPI document should naturally reflect the currently running application.

No special OpenAPI watcher is needed independently of the normal application rebuild/reload process.

---

# 64. Invalid API Metadata

If the compiler cannot represent an exported HTTP route faithfully in OpenAPI because of an unsupported type, it should report a useful diagnostic.

Example:

```text
cannot generate OpenAPI schema for response type Foo

route:
    GET /foo

handler:
    App.Foo
```

Do not silently emit a misleading schema.

---

# 65. Unsupported Internal Routes

Routes deliberately excluded from API documentation should only be excluded through explicit HTTP metadata if such a feature is introduced.

Do not guess that routes are "internal" based on their names.

---

# 66. Handwritten Go Handlers

If mixed Go/GPP applications register HTTP routes dynamically through native Go code outside the GPP server's route metadata, those routes may not be representable automatically.

`http.OpenAPI` guarantees documentation for routes known to the GPP HTTP semantic model.

The compiler/runtime should not claim completeness for arbitrary runtime route registration it cannot inspect.

---

# 67. OpenAPI Errors

Failure to encode or serve a compiler-generated OpenAPI document should be considered a framework/runtime error.

It should route through normal server error handling where possible.

A malformed OpenAPI document generated from valid compiler metadata should be treated as a GPP implementation defect.

---

# 68. Suggested Initial Annotation Surface

V1 requires only:

```gpp
annotation (
    OpenAPI(path string = "/openapi.json") on class
    Swagger(path string = "/swagger") on class
)
```

More customization should be added only when real applications require it.

---

# 69. Recommended V1

Typical API server:

```gpp
class App : http.Server @{
    http.OpenAPI
    http.Swagger
}
```

produces:

```text
/openapi.json
/swagger
```

with no explicit documentation handlers.

A production API that wants only the machine-readable contract may use:

```gpp
class App : http.Server @{
    http.OpenAPI
}
```

---

# 70. Design Summary

The model is:

```text
typed GPP handlers
        ↓
HTTP route metadata
        ↓
┌─────────────────────┐
│                     │
runtime router    OpenAPI generator
                      ↓
                /openapi.json
                      ↓
                 Swagger UI
                    /swagger
```

Example:

```gpp
class App : http.Server @{
    http.OpenAPI
    http.Swagger
} {

    func User(id int) User @{
        http.GET("/users/{id}")
    }

}
```

The core rules are:

> `http.OpenAPI` alone enables and automatically exposes the OpenAPI route.

> `http.Swagger` optionally exposes an interactive UI backed by that OpenAPI route.

> OpenAPI is generated from the same typed HTTP metadata that drives routing, so the application has one source of truth.

> GPP HTTP paths use `{name}` syntax consistently, including `/users/{id}`.
