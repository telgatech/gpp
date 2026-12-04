# Annotation introspection

runtime class names, parent classes, inherited field ownership and access, method and parameter metadata, and annotation lookup.

Run it from the repository root:

```bash
gpp run examples/introspection.gpp
```

## `introspection.gpp`

```go
package main

import "fmt"

annotation (
	Entity(table string) on class
	PrimaryKey on field
	Required on field, parameter
	Trace on method
)

class Model @{Entity("models")} {
	Id string @{PrimaryKey}
}

class Employee : Model @{Entity("employees")} {
	Name string @{Required}
	Age int

	func Label(prefix string @{Required}) string @{Trace} {
		return prefix + this.Name
	}

	func IsAdult() bool {
		return this.Age >= 18
	}
}

func main() {
	employee := Employee("id-1", "Bob", 42)
	descriptor := employee.Class

	fmt.Println("class", descriptor.Name)
	fmt.Println("table", descriptor.Annotations.Find(Entity).Args[0])
	for parent := range descriptor.Parents {
		fmt.Println("parent", parent.Name, "table", parent.Annotations.Find(Entity).Args[0])
	}

	fmt.Println("fields")
	for field := range descriptor.Fields {
		fmt.Println(" ", field.Owner.Name+"."+field.Name, field.Type.Name, field.Get(employee))
		if field.Annotations.Has(PrimaryKey) {
			fmt.Println("  primary key")
		}
		if field.Annotations.Has(Required) {
			fmt.Println("  required")
		}
	}

	fmt.Println("methods")
	for method := range descriptor.Methods {
		fmt.Println(" ", method.Owner.Name+"."+method.Name, "->", method.Result.Name)
		if method.Annotations.Has(Trace) {
			fmt.Println("  traced")
		}
		for parameter := range method.Parameters {
			fmt.Println("  parameter", parameter.Name, parameter.Type.Name,
				"required:", parameter.Annotations.Has(Required))
		}
	}

	fmt.Println(employee.Label("Employee:"), employee.IsAdult())
}
```
