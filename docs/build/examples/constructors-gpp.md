# Constructors

positional and named construction.

Run it from the repository root:

```bash
gpp run examples/constructors.gpp
```

## `constructors.gpp`

```go
import "fmt"

class Person {
	Name string
	Age int
}

func main() {
	positional := Person("Bob", 42)
	named := Person(
		Name: "Ada",
		Age: 37,
	)

	fmt.Println(positional.Name, positional.Age)
	fmt.Println(named.Name, named.Age)
}
```
