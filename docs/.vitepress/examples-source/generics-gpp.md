# Generics

generic `Stack[T]`, constrained `Index[K comparable, V]`, multi-parameter `Pair[A, B]`, explicit type arguments, and methods whose fields and signatures use those parameters; also generic free and static functions.

Run it from the repository root:

```bash
gpp run examples/generics.gpp
```

## `generics.gpp`

```go
// Run with: gpp run examples/generics.gpp
import (
	"cmp"
	"fmt"
)

func max[T cmp.Ordered](a, b T) T {
	return a > b ? a : b
}

func First[T](values []T) T {
	return values[0]
}

class GenericHelpers {
	static func Identity[T](value T) T {
		return value
	}
}

// GenericClient demonstrates a generic method declared directly on a class.
class GenericClient {
	func Echo[T any](value T) T {
		return value
	}
}

// Generic methods remain available on concrete child classes through inheritance.
class AuditedClient : GenericClient {}

// Stack shows one type parameter flowing through a field and method signatures.
class Stack[T] {
	Items []T

	func Push(value T) {
		this.Items = append(this.Items, value)
	}

	func Pop() (T, bool) {
		if len(this.Items) == 0 {
			var zero T
			return zero, false
		}

		last := len(this.Items) - 1
		value := this.Items[last]
		this.Items = this.Items[:last]
		return value, true
	}

	func Len() int {
		return len(this.Items)
	}
}

// Index uses a constrained type parameter as a Go map key.
class Index[K comparable, V] {
	Entries map[K]V

	func Put(key K, value V) {
		if this.Entries == nil {
			this.Entries = make(map[K]V)
		}
		this.Entries[key] = value
	}

	func Get(key K) (V, bool) {
		value, found := this.Entries[key]
		return value, found
	}
}

// Pair demonstrates multiple type parameters on a value type.
class Pair[A, B] {
	First A
	Second B

	func Describe() string {
		return fmt.Sprintf("(%v, %v)", this.First, this.Second)
	}
}

func main() {
	println(max[int](0, 1))

	integers := Stack[int](Items: []int{})
	integers.Push(10)
	integers.Push(20)
	last, ok := integers.Pop()
	fmt.Println("stack:", last, ok, integers.Len())

	words := Stack[string](Items: []string{})
	words.Push("GPP")
	word, ok := words.Pop()
	fmt.Println("string stack:", word, ok, words.Len())

	users := Index[string, int](Entries: map[string]int{})
	users.Put("ada", 37)
	age, found := users.Get("ada")
	fmt.Println("index:", age, found)

	nameAndAge := Pair[string, int](First: "Ada", Second: age)
	fmt.Println("pair:", nameAndAge.Describe())

	first := First[string]([]string{"generic", "function"})
	identity := GenericHelpers.Identity[int](42)

	client := GenericClient()
	echoedWord := client.Echo("generic method")
	echoedNumber := client.Echo[int](42)
	auditedClient := AuditedClient()
	inheritedEcho := auditedClient.Echo("inherited method")
	inheritedEchoExplicit := auditedClient.Echo[int](42)
	fmt.Println("generic callables:", first, identity)
	fmt.Println("generic methods:", echoedWord, echoedNumber, inheritedEcho, inheritedEchoExplicit)
}
```
