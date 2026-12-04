# Go importing GPP

Import a GPP package from Go, use its Greeting class, and handle returned errors in Go.

Run it from the repository root:

```bash
# Compiles greeting.gpp, then runs the Go main.go entry point.
gpp run examples/interop/go_imports_gpp
```

## `interop/go_imports_gpp/go.mod`

```go
module example.com/gpp-go-imports-gpp

go 1.27
```

## `interop/go_imports_gpp/greeting.gpp`

```go
package greeting

import "errors"

class Greeting {
	Name string

	func Message() string {
		return "Hello " + this.Name + " from GPP"
	}
}

func New(name string) (*Greeting, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	greeting := Greeting(Name: name)
	return greeting, nil
}

// Hello promotes New's trailing error to an exception.
func Hello(name string) string {
	try {
		greeting := New(name)
		return greeting.Message()
	} catch err {
		return "GPP caught exception: " + err.Error()
	}
}
```

## `interop/go_imports_gpp/main.go`

```go
package main

import (
	"fmt"

	"example.com/gpp-go-imports-gpp/greeting"
)

func main() {
	fmt.Println(greeting.Hello("Grace"))

	// Demonstrate how Go handles errors returned from GPP functions
	fmt.Println(greeting.Hello(""))

	if person, err := greeting.New("Grace"); err != nil {
		fmt.Println("Go handled returned error:", err)
	} else {
		fmt.Println("Go received GPP class:", person.Name, ";", person.Message())
	}

	if _, err := greeting.New(""); err != nil {
		fmt.Println("Go handled returned error:", err)
	}
}
```
