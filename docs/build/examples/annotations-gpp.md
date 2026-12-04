# Annotations

declared annotations, target restrictions, field/method usage, and annotation introspection.

Run it from the repository root:

```bash
gpp run examples/annotations.gpp
```

## `annotations.gpp`

```go
package main

import "fmt"

annotation (
	Table(name string) on class
	PK on field
	Required on field, parameter
	Trace on method, function
)

class Employee @{Table("employees")} {
	Id string @{PK}
	Email string @{Required}

	func Label(prefix string @{Required}) string @{Trace} {
		return prefix + this.Email
	}
}

func main() {
	descriptor := Employee.Class
	table := descriptor.Annotations.Find(Table)
	fmt.Println(table.Args[0])

	for field := range descriptor.Fields {
		if field.Annotations.Has(PK) {
			fmt.Println("primary key:", field.Name)
		}
	}
}
```
