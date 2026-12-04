# Server-sent events

a GET endpoint that streams periodic multiline events with incrementing IDs and retry delay using the optional `http.SSE` marker.

Run it from the repository root:

```bash
gpp run examples/sse.gpp
```

## `sse.gpp`

```go
package main

import "fmt"
import "time"
import http "gpp/http"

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
				// A failed write means the client disconnected.
				return nil
			}
			time.Sleep(time.Second)
		}
	}
}

func main() {
	try {
		app := App()
		app.Listen(port: 8080, ips: string["127.0.0.1"])
	} catch err {
		fmt.Println("SSE example:", err)
	}
}
```
