# Constructor overloading

overloaded `init` constructors selected by argument type and count, including a constructor with multiple arguments.

Run it from the repository root:

```bash
gpp run examples/init_constructors.gpp
```

## `init_constructors.gpp`

```go
import "fmt"

class Sample {
	Value int

	func init(value int) {
		this(value, 1)
	}

	func init(value string) {
		this.Value = len(value)
	}

	func init(value int, bonus int) {
		this.Value = value + bonus
	}
}

func main() {
	fromInteger := Sample(4)
	fromString := Sample("four")
	fromTwoArguments := Sample(4, 2)

	fmt.Println(fromInteger.Value)
	fmt.Println(fromString.Value)
	fmt.Println(fromTwoArguments.Value)
}
```
