# Import a dotted GPP package

import and call the companion `foo.bar.gpp` package by its GPP logical name; the compiler supplies the generated Go path internally. The page also includes its companion resource files: `foo.bar.gpp`.

Run it from the repository root:

```bash
gpp run examples/foo.gpp examples/foo.bar.gpp
```

## `foo.gpp`

```go
package main

import foo.bar

func main() {
	bar.Greet()
}
```

## `foo.bar.gpp`

```go
package foo.bar

import "fmt"

class Customer {
	Name string
}

func Greet() {
	fmt.Println("foo.bar.Greet")
}
```
