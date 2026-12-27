# OpenAPI and Swagger UI

[Back to the `gpp/http` overview](/library/http/).

OpenAPI and Swagger solve related but different problems. OpenAPI is a machine-readable contract describing an API's paths, HTTP methods, inputs, and responses. It can be consumed by API clients, validators, documentation tools, and code generators. Swagger UI is a browser application that reads that contract and lets a developer explore and call the API.

`http.OpenAPI` serves the generated contract as JSON; `http.Swagger` serves an
interactive browser UI for it. The API reference documents which route
annotations contribute request and response schemas.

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

Use `Summary`, `Description`, `Tags`, `RequestBody`, and `ResponseBody` to make
operations useful in Swagger UI. `RequestBody` describes data decoded by the
handler; it does not perform request binding. Custom endpoint paths are
available through the two annotations.

The UI is bundled with GPP and sends real requests to the running service; it
does not mock handlers or validate application behavior against every declared
schema.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/http`. This section lists exported declarations and their source signatures.

### Annotations

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Description(text string) on method</code></p>
<div class="api-signature-description">
<p>Description adds a route description for generated documentation and navigation.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation OpenAPI(path string = "/openapi.json") on class</code></p>
<div class="api-signature-description">
<p>OpenAPI enables a generated OpenAPI 3.0.3 document at path for routes with a
JSON RequestBody or ResponseBody contract.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation RequestBody(contentType string, description string, example any) on method</code></p>
<div class="api-signature-description">
<p>RequestBody documents a route's request contract for OpenAPI; it does not
decode the request at runtime. A route is included only when it has a JSON
RequestBody or ResponseBody media type.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation ResponseBody(<br>&nbsp;&nbsp;    status int, description string, contentType string, example any<br>&nbsp;&nbsp;) on method</code></p>
<div class="api-signature-description">
<p>ResponseBody documents response status, schema, and example for OpenAPI; it
does not write the response. A JSON media type includes the route in the document.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Summary(text string) on method</code></p>
<div class="api-signature-description">
<p>Summary adds a short display summary to a route.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Swagger(path string = "/swagger") on class</code></p>
<div class="api-signature-description">
<p>Swagger serves the bundled Swagger UI at path and loads the generated OpenAPI
document. OpenAPI must also be enabled.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Tags(names ...string) on method</code></p>
<div class="api-signature-description">
<p>Tags adds category labels to a route.</p>
</div>
</div>

<!-- generated-library-api:end -->
