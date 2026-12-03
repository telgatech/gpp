# OpenAPI, Swagger, and OAuth

GPP can generate API documentation from the routes that serve requests and
host Swagger UI for interactive exploration. Put the documentation annotations
on the server class or mountable route class that owns those routes. OAuth and
OIDC providers can be configured on the server, reducing drift between a
running API and its published description.

## Compare separate API docs with route-driven docs

Without generated docs, route behavior and API schemas need parallel updates.
For routes declared directly on a server class, enable OpenAPI and Swagger
there:

::: code-group
```go [GPP]
class App : http.Server @{
    http.Prefix("/api"),
    http.OpenAPI,
    http.Swagger,
} {}
```

```go [Go]
// Register routes in the HTTP server.
// Maintain an OpenAPI document separately.
// Host Swagger UI that loads that document.
```
:::

Route annotations provide the input for the generated document:

```go
class App : http.Server @{http.OpenAPI, http.Swagger} {
    func Health(ctx *http.Context) error
        @{http.GET("/health")} {
        return ctx.JSON(struct(ok: true))
    }
}
```

For a reusable API group, put the same annotations on its `http.Mountable`
class. When mounted at `/api`, its default docs are served at
`/api/openapi.json` and `/api/swagger`, and its OpenAPI document describes
that route group.

OAuth can be enabled with provider configuration on the same server. The HTTP
integration supports provider setup and callback handling. Built-in providers
require provider-specific client ID and client secret environment variables;
see the [OAuth and OIDC guide](/guide/standard-library/http#oauth-and-oidc) for
the exact names. See [OpenAPI and Swagger](/reference/specifications/openapi-swagger)
and [OAuth](/reference/specifications/http.oauth) for configuration details.
