# GPP calling Go

Call native Go functions from GPP and catch a Go error as a GPP exception.

Run it from the repository root:

```bash
# Runs main.gpp with native.go compiled alongside it.
gpp run examples/interop/go_from_gpp
```

## `interop/go_from_gpp/main.gpp`

```go
package main

import "fmt"

func main() {
	greeting := NativeGreeting("Ada")
	fmt.Println(greeting)
	try {
		NativeGreeting(" ")
	} catch err {
		fmt.Println("GPP caught native Go error:", err)
	}
	fmt.Println("native sum:", NativeAdd(20, 22))
}
```

## `interop/go_from_gpp/native.go`

```go
package main

import (
	"errors"
	"strings"
)

func NativeGreeting(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("name is required")
	}
	return "Hello, " + name + " from native Go", nil
}

func NativeAdd(left int, right int) int {
	return left + right
}
```
