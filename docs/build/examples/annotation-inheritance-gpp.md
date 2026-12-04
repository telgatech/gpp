# Annotation inheritance

direct class annotations, inherited field and method metadata, original owners, parameter annotations, and unannotated overrides.

Run it from the repository root:

```bash
gpp run examples/annotation_inheritance.gpp
```

## `annotation_inheritance.gpp`

```go
package main

import "fmt"

annotation (
	Foo on class, field, method
	Bar on class
	Query on parameter
)

class Base @{Foo} {
	Id int @{Foo}

	func Search(q string @{Query}) string @{Foo} {
		return q
	}

	func Run() string @{Foo} {
		return "base"
	}
}

class Child : Base @{Bar} {
	func Run() string {
		return "child"
	}
}

func main() {
	fmt.Println("child-direct", Child.Class.Annotations.Has(Foo), Child.Class.Annotations.Has(Bar))
	for parent := range Child.Class.Parents {
		fmt.Println("parent", parent.Name, parent.Annotations.Has(Foo))
	}
	for field := range Child.Class.Fields {
		fmt.Println("field", field.Name, field.Owner.Name, field.Annotations.Has(Foo))
	}
	for method := range Child.Class.Methods {
		fmt.Println("method", method.Name, method.Owner.Name, method.Annotations.Has(Foo))
		for parameter := range method.Parameters {
			fmt.Println("parameter", parameter.Name, parameter.Annotations.Has(Query))
		}
	}
}
```
