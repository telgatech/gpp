# Safe access

explicit `?.` safe access for nullable class values.

Run it from the repository root:

```bash
gpp run examples/safe_access.gpp
```

## `safe_access.gpp`

```go
import "fmt"

class Person {
	Name string
	Manager *Person

	func Speak() string {
		return "Hello " + this.Name
	}
}

func main() {
	var person *Person

	// Safe access returns the member's zero value when person is nil.
	fmt.Println(person?.Name)
	fmt.Println(person?.Speak())

	person = &Person{Name: "Ada"}
	fmt.Println(person?.Name)

	var manager *Person
	fmt.Println(manager?.Name)
}
```
