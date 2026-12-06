# OpenAPI and Swagger UI

[Back to the `gpp/http` overview](/library/http).

OpenAPI and Swagger solve related but different problems. OpenAPI is a machine-readable contract describing an API's paths, HTTP methods, inputs, and responses. It can be consumed by API clients, validators, documentation tools, and code generators. Swagger UI is a browser application that reads that contract and lets a developer explore and call the API.

`http.OpenAPI` and `http.Swagger` add two documentation endpoints; they do not rewrite or capture the application's routes. The OpenAPI endpoint serves JSON, and Swagger UI is an HTML page that loads that document. OpenAPI currently includes only routes whose `http.RequestBody` or `http.ResponseBody` declares a JSON media type. This keeps server-rendered HTML pages available through the same server without listing them as API operations. The application routes continue to serve normally.

Route inclusion is based on the declared media type: a route appears in OpenAPI when at least one `http.RequestBody` or `http.ResponseBody` uses a JSON media type, such as `application/json` or `application/problem+json`. `http.ResponseBody` contributes its status, description, schema, and example to the OpenAPI response; Swagger UI then displays that generated contract. `http.Summary`, `http.Description`, and `http.Tags` alone do not include a route. For an HTML page or form route, omit `http.ResponseBody` unless you are documenting a JSON response; the route still works, but it stays out of the API document. A non-JSON example such as `text/html` does not qualify the route for inclusion.

The server's `http.Prefix` applies to server routes and its documentation endpoints. A mountable class's prefix and mount address apply to that group's routes and documentation endpoints. If HTML pages should live at `/` while JSON routes and docs live under `/api`, put the documentation annotations on the API mountable and mount it at `/api`.

Add `http.Swagger` to serve the bundled Swagger UI, configured to load that endpoint:

```go
class App : http.Server @{
	http.OpenAPI,
	http.Swagger
} {
	func Health(ctx *http.Context) error @{
		http.GET("/health"),
		http.Summary("Check service health"),
		http.Description("Reports whether the service is available."),
		http.Tags("Health"),
		http.ResponseBody(200, "Service is healthy", "application/json", struct(OK: true))
	} {
		return ctx.JSON(struct(OK: true))
	}
}
```

Starting this app automatically exposes:

| Endpoint | What it provides |
| --- | --- |
| `GET /openapi.json` | An OpenAPI 3.0.3 description of routes that declare a JSON request or response contract |
| `/swagger` | The bundled Swagger UI, already configured to load this server's OpenAPI document |

Operation annotations such as `http.Summary`, `http.Description`, `http.Tags`, `http.RequestBody`, and `http.ResponseBody` give Swagger UI useful guidance about each JSON route, its inputs, and its responses. Request and response examples give the UI concrete payloads to display. `http.RequestBody` documents the shape of a body decoded by the handler; it does not bind or decode the request at runtime. Swagger UI turns the generated contract into an interactive **Try it out** page: select an operation, fill in its documented inputs, submit it to the running service, and inspect the response. There is no handwritten JSON/YAML contract to keep synchronized, no manually registered documentation route, and no Swagger client code or assets to install. Custom paths are available through `http.OpenAPI("/spec.json")` and `http.Swagger("/docs")`; Swagger requires OpenAPI to be enabled.

The UI is served locally from the GPP package, so a service does not need to download its Swagger assets from a CDN at runtime. `Try it out` sends real requests to the running service; it does not mock handler behavior or validate that application logic matches every declared schema. Add the annotations once, and the route inventory, API description, and interactive explorer stay connected without handwritten spec endpoints, browser setup, or bundled UI code that could otherwise grow into hundreds or thousands of lines.
