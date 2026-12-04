# Conditional defaults

`||=` defaults boolean values when false and pointer values when nil.

Run it from the repository root:

```bash
gpp run examples/or_assignment.gpp
```

## `or_assignment.gpp`

```go
package main

import "fmt"

class Foo {}

func main() {
	var enabled bool
	enabled ||= true

	var count *int
	count ||= new(int)

	var foo *Foo
	foo ||= Foo()

	fmt.Println(enabled, count != nil, foo != nil)
}
```
