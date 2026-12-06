# Multi-type extension methods

one extension block shared by strings and slices, including a generic extension method.

Run it from the repository root:

```bash
gpp run examples/multi_extension.gpp
```

## `multi_extension.gpp`

```go
package main

import "fmt"

extend string, []byte, []rune {
	func Empty() bool {
		return len(this) == 0
	}

	func Size() int {
		return len(this)
	}

	func Identity[T](value T) T {
		return value
	}
}

func main() {
	text := "GPP"
	bytes := []byte{'g', 'o'}
	runes := []rune{'g', 'o', '+'}

	fmt.Println(text.Empty(), text.Size())
	fmt.Println(bytes.Empty(), bytes.Size())
	fmt.Println(runes.Empty(), runes.Size())
	fmt.Println(text.Identity("multi-target"))
	fmt.Println(bytes.Identity(42))
}
```
