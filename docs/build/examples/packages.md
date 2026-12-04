# Dotted packages

A two-file example of logical dotted packages and a qualified cross-package class constructor.

Run it from the repository root:

```bash
gpp examples/packages/people.gpp examples/packages/main.gpp
(cd .gpp && go run .)
```

Pass `-module` if the example imports a generated package under a different module path.

## `packages/people.gpp`

```go
package demo.people

class Person {
	Name string

	func Greet() string {
		return "Hello " + this.Name
	}
}

class Employee : Person {}
```

## `packages/main.gpp`

```go
package main

import (
	"fmt"
	demo.people
)

func main() {
	person := people.Person("Bob")
	employee := people.Employee("Ada")

	fmt.Println(person.Greet())
	fmt.Println(employee.Greet())
}
```
