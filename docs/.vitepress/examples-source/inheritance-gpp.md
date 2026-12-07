# Class composition

multiple parent fields and methods, overrides dispatched through both parent types, and qualified parent access.

Run it from the repository root:

```bash
gpp run examples/inheritance.gpp
```

## `inheritance.gpp`

```go
import "fmt"

class Named {
	Name string

	func Description() string {
		return "named: " + this.Name
	}
}

class Salaried {
	Name string
	Salary int

	func AnnualPay() int {
		return this.Salary
	}
}

class Employee : Named, Salaried {
	Role string

	func Description() string {
		// Uncommenting this line stops compilation: both parents declare Name.
		// _ = this.Name
		return "employee: " + this.Named.Name + " (" + this.Role + ")"
	}

	func AnnualPay() int {
		return this.Salary + 5000
	}
}

func Describe(value Named) string {
	return value.Description()
}

func Pay(value Salaried) int {
	return value.AnnualPay()
}

func main() {
	employee := Employee(
		Named.Name: "Ada",
		Salaried.Name: "Payroll record",
		Salaried.Salary: 120000,
		Role: "engineer",
	)

	// Employee can be used through either parent type.
	fmt.Println(Describe(employee))
	fmt.Println(Pay(employee))

	var named Named = employee
	var salaried Salaried = employee
	fmt.Println(named.Description())
	fmt.Println(salaried.AnnualPay())

	// Explicit parent qualification reaches the inherited implementation
	// and data even when Employee overrides Description.
	fmt.Println(employee.Named.Description())
	fmt.Println(employee.Salaried.AnnualPay())
	fmt.Println(employee.Salaried.Salary)
}
```
