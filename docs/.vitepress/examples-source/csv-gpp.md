# CSV parsing

streaming CSV rows into a class with an `init` and `_afterInit`, or directly into an anonymous struct.

Run it from the repository root:

```bash
gpp run examples/csv.gpp
```

## `csv.gpp`

```go
package main

import (
	"strings"

	"gpp/csv"
)

class Person {
	Name string
	Age int
}

func main() {
	people := csv.Parse[Person](strings.NewReader("name,age\nAda,36\nGrace,85\n"))
	people.Each(person => println(person.Name, person.Age))

	rows := csv.Parse[struct(name: string, age: int)](strings.NewReader("name,age\nLinus,56\nMargaret,86\n"))
	rows.Each(row => println(row.name, row.age))
}
```
