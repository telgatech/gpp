# Interfaces

concise named interface declarations and implicit Go interface satisfaction.

Run it from the repository root:

```bash
gpp run examples/interfaces.gpp
```

## `interfaces.gpp`

```go
import "fmt"

interface Greeter {
	Greet() string
}

struct Person {
	Name string
}

func (person Person) Greet() string {
	return "Hello, " + person.Name
}

func greet(value Greeter) {
	fmt.Println(value.Greet())
}

func main() {
	greet(Person(Name: "Ada"))
}
```
