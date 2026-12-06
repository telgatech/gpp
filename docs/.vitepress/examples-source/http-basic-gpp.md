# HTTP server

a small HTTP server with one annotated GET route that returns a plain text response.

Run it from the repository root:

```bash
gpp run examples/http_basic.gpp
```

## `http_basic.gpp`

```go
package main

import (
	"fmt"
	http "gpp/http"
)

class App : http.Server {
	func Home(ctx *http.Context) error @{http.GET("/")} {
		return ctx.Text("Hello from GPP!")
	}
}

func main() {
	try {
		app := App()
		app.Listen(port: 8080)
	} catch err {
		fmt.Println("HTTP example:", err)
	}
}
```
