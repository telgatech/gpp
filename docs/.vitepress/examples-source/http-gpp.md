# Advanced HTTP server

an advanced example of the bundled `gpp/http` module with an inherited server, annotated HTTP and WebSocket handlers, path parameters, status-aware JSON and text responses, standard `html/template` views selected by name or `{id}` path pattern, custom error templates, request context values, lifecycle hooks, graceful shutdown, configurable ports, copyable flash-toast markup and script, path and hostname mounts for independent route classes, and opt-in OpenAPI JSON plus self-contained Swagger UI endpoints under the configured prefix.

Run it from the repository root:

```bash
gpp run examples/http.gpp
```

## `http.gpp`

```go
package main

import (
	"fmt"
	http "gpp/http"
	htmltemplate "html/template"
	stdhttp "net/http"
	"time"
)

func exampleTemplates() *htmltemplate.Template {
	views := htmltemplate.New("views")
	if _, err := views.Parse(`
        {{define "/"}}
            <h1>{{.}}</h1>
            <h2>Works!</h2>
            <ul>
                <li><a href="/api">GET /api</a></li>
                <li><a href="/api/health">GET /api/health</a></li>
                <li><a href="/api/hello/Ada">GET /api/hello/{name}</a></li>
                <li><a href="/api/users?name=Ada&amp;active=true">GET /api/users</a></li>
                <li><a href="/api/users/42">GET /api/users/{id}</a></li>
                <li>POST /api/users</li>
                <li>POST /api/users/record</li>
                <li>POST /api/created</li>
                <li><a href="/api/does-not-exist">404 example: /api/does-not-exist</a></li>
                <li><a href="/api/server-error">500 example: /api/server-error</a></li>
                <li><a href="/flash-demo">Success toast</a> · <a href="/flash-demo?kind=error">Error toast</a></li>
                <li><a href="/api/openapi.json">OpenAPI JSON</a></li>
                <li><a href="/api/swagger">Swagger UI</a></li>
                <li>WebSocket /api/ws/echo</li>
                <li><a href="/admin/v1/status">GET /admin/v1/status</a></li>
            </ul>
            {{template "flash-toasts" .}}
            {{end}}

        {{define "flash-toasts"}}
            <style>
                #gpp-toast-region{position:fixed;top:1rem;right:1rem;z-index:1000;display:grid;gap:.6rem;max-width:min(24rem,calc(100vw - 2rem))}
                .gpp-toast{padding:.85rem 1rem;border-radius:.6rem;background:#172033;color:white;box-shadow:0 8px 28px #15223833;opacity:0;transform:translateY(-.5rem);transition:opacity .2s,transform .2s}
                .gpp-toast.visible{opacity:1;transform:translateY(0)}
                .gpp-toast[data-kind="success"]{background:#166534}
                .gpp-toast[data-kind="error"]{background:#991b1b}
            </style>
            <div id="gpp-toast-region" role="status" aria-live="polite"></div>
            <script>
                (function(){
                    var region=document.getElementById("gpp-toast-region");
                    if(!region)return;
                    document.cookie.split(";").forEach(function(part){
                        var item=part.trim(),separator=item.indexOf("=");
                        if(separator<0)return;
                        var name=item.slice(0,separator);
                        if(name.indexOf("gpp_flash_")!==0)return;
                        var kind=name.slice("gpp_flash_".length),message;
                        try{message=decodeURIComponent(item.slice(separator+1).replace(/\+/g," "))}catch(_){return}
                        var toast=document.createElement("div");
                        toast.className="gpp-toast";
                        toast.dataset.kind=kind;
                        toast.textContent=message;
                        region.appendChild(toast);
                        window.requestAnimationFrame(function(){toast.classList.add("visible")});
                        window.setTimeout(function(){toast.classList.remove("visible");window.setTimeout(function(){toast.remove()},250)},4000);
                        document.cookie=name+"=; Path=/; Max-Age=0; SameSite=Lax"+(location.protocol==="https:"?"; Secure":"");
                    });
                })();
            </script>
        {{end}}

        {{define "error"}}
            <h1>{{.Code}} {{.Message}}</h1><p>{{.Path}}</p>
        {{end}}
	`); err != nil {
		panic(err)
	}
	return views
}

class CreateUserRequestPayload {
	Name string
	Email string
}

class AdminRoutes @{http.Mountable, http.Prefix("/v1")} {
	func Status(ctx *http.Context) error @{http.GET("/status")} {
		return ctx.JSON(struct(Area: "admin"))
	}
}

class APIRoutes @{http.Mountable, http.OpenAPI("/openapi.json"), http.Swagger("/swagger")} {
	func Home(ctx *http.Context, name string @{http.Path}) error @{
		http.GET("/hello/{name}"),
		http.ResponseBody(200, "Greeting returned", "application/json", struct(Source: "GPP", Message: "GPP says hello to Ada", Name: "Ada"))
	} {
		return ctx.JSON(struct(
				Source: ctx.Get("request-source"),
				Message: fmt.Sprintf("%s says hello to %s", ctx.Get("request-source"), name),
				Name: name
		))
	}

	func APIIndex(ctx *http.Context) error @{
		http.GET("/"),
		http.ResponseBody(200, "API route index", "application/json", struct(Health: "/api/health", Greeting: "/api/hello/{name}", Users: "/api/users", Admin: "/admin/v1/status", OpenAPI: "/api/openapi.json", Swagger: "/api/swagger"))
	} {
		return ctx.JSON(struct(
				Health: "/api/health",
				Greeting: "/api/hello/{name}",
				Users: "/api/users",
				Admin: "/admin/v1/status",
				OpenAPI: "/api/openapi.json",
				Swagger: "/api/swagger"
		))
	}

	func Health(ctx *http.Context) error @{
		http.GET("/health"),
		http.ResponseBody(200, "Service health", "application/json", struct(OK: true))
	} {
		return ctx.JSON(struct(OK: true))
	}

	func SearchUsers(ctx *http.Context, name string @{http.Query}, active bool @{http.Query}) error @{
		http.GET("/users"),
		http.ResponseBody(200, "Matching user", "application/json", struct(Name: "Ada", Active: true))
	} {
		return ctx.JSON(200, struct(Name: name, Active: active))
	}

	func UserProfile(ctx *http.Context, id string @{http.Path}) error @{
		http.GET("/users/{id}"),
		http.ResponseBody(200, "User profile", "application/json", struct(ID: "42", Name: "Ada"))
	} {
		return ctx.JSON(struct(ID: id, Name: id))
	}

	func CreateUser(ctx *http.Context, input *CreateUserRequestPayload @{http.Body}) error @{
		http.POST("/users"),
		http.RequestBody("application/json", "User details", struct(Name: "Ada", Email: "ada@example.com")),
		http.ResponseBody(201, "User created", "application/json", struct(Name: "Ada", Email: "ada@example.com")),
		http.RateLimit(10, time.Minute)
	} {
		return ctx.JSON(201, input)
	}

	func CreateUserFromRecord(ctx *http.Context) error @{
		http.POST("/users/record"),
		http.ResponseBody(201, "User created", "application/json", struct(Name: "Ada", Email: "ada@example.com"))
	} {
		input := ctx.Bind[struct(Name: string, Email: string)]()
		return ctx.JSON(201, input)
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

	func Created(ctx *http.Context) error @{
		http.POST("/created"),
		http.ResponseBody(201, "Resource created", "application/json", struct(OK: true))
	} {
		return ctx.JSON(201, struct(OK: true))
	}

	func ServerError(ctx *http.Context) error @{http.GET("/server-error")} {
		return fmt.Errorf("demonstration server error")
	}
}

class App : http.Server @{
	http.RateLimit(600, time.Minute)
} {
	func FlashDemo(ctx *http.Context) error @{http.GET("/flash-demo")} {
		kind := ctx.Query("kind")
		message := "This success toast came from a one-time flash message."
		if kind == "error" {
			message = "This error toast uses the same flash API with a different kind."
		} else {
			kind = "success"
		}
		if err := ctx.Flash(kind, message); err != nil { return err }
		ctx.Redirect("/", 303)
		return nil
	}

	func _beforeRequest(ctx *http.Context) error {
		ctx.Set("request-source", "GPP")
		return nil
	}

	func _handle(ctx *http.Context) error {
		if ctx.Request.URL.Path == "/" {
			return ctx.HTML(200)
		}
		return nil
	}

	func _afterRequest(ctx *http.Context) error {
		return nil
	}

	func _beforeShutdown() error {
		fmt.Println("server shutting down")
		return nil
	}

	func _afterShutdown() error {
		fmt.Println("server stopped")
		return nil
	}
}

func main() {
	try {
		app := App(Template: exampleTemplates())
		app.Mount(APIRoutes(), "/api")
		app.Mount(AdminRoutes(), "/admin", "admin.localhost")
		app.Listen()
	} catch err {
		if err != stdhttp.ErrServerClosed {
			fmt.Println("HTTP example:", err)
		}
	}
}
```
