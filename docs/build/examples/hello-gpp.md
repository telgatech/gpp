# Hello, GPP

classes, methods, implicit `this`, imports, and interpolation.

Run it from the repository root:

```bash
gpp run examples/hello.gpp
```

## `hello.gpp`

```go
import "fmt"

class Person {
	Name string
	Age int

	func Greet() string {
		return "Hello {{this.Name}}, age {{this.Age}}"
	}
}

func main() {
	p := Person("Bob", 42)

	fmt.Println(p.Greet())
}
```
