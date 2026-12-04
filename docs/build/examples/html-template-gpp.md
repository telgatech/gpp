# HTML templates

passes a standard `html/template` set to `http.Context` and matches a `/users/{id}` definition against `/users/123`.

Run it from the repository root:

```bash
gpp run examples/html_template.gpp
```

## `html_template.gpp`

```go
package main

import (
	"fmt"
	http "gpp/http"
	"html/template"
	"net/http/httptest"
)

func main() {
	views := template.Must(template.New("/users/{id}").Parse(`<h1>Hello, {{.Name}}</h1>`))
	request := httptest.NewRequest("GET", "/users/123", nil)
	response := httptest.NewRecorder()
	ctx := &http.Context{
		Response: response,
		Request: request,
		Templates: views,
	}

	if err := ctx.HTML(200, struct(Name: "Ada")); err != nil {
		panic(err)
	}
	fmt.Println(response.Code, response.Body.String())
}
```
