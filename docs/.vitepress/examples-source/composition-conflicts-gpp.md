# Resolve composition conflicts

conflicting parent fields and methods, per-parent `super` initialization, override dispatch, and typed overloads.

Run it from the repository root:

```bash
gpp run examples/composition_conflicts.gpp
```

## `composition_conflicts.gpp`

```go
import "fmt"

class Animal {
	func Kind() string {
		return "animal"
	}

	func Describe() string {
		return this.Kind()
	}
}

class Dog : Animal {
	Name string

	func init(name string) {
		this.Name = name
	}

	func Kind() string {
		return "dog"
	}

	func Lookup(id int) string {
		return "id: " + fmt.Sprint(id)
	}
}

class Cat {
	Name string

	func init(name string) {
		this.Name = name
	}

	func Kind() string {
		return "cat"
	}

	func Lookup(name string) string {
		return "name: " + name
	}
}

// Creature composes Dog and Cat, which both define Kind and Name.
// Within Creature, unqualified access to either member is ambiguous.
// An override can resolve Kind; qualify Name to select a parent's field.
// If you prefer not to override, you may call a parent explicitly
// such as creature.Cat.Kind() to choose the right implementation
class Creature : Dog, Cat {
	func init(dogName, catName string) {
		super[Dog](dogName)
		super[Cat](catName)
	}

	func Kind() string {
		return this.Cat.Kind()
	}

	func Names() string {
		return this.Dog.Name + " / " + this.Cat.Name
	}

	func FindBoth() string {
		return this.Lookup(7) + " / " + this.Lookup("Ada")
	}
}

func main() {
	creature := Creature("Rex", "Milo")

	fmt.Println(creature.Names())
	fmt.Println(creature.Kind(), creature.Describe())
	fmt.Println(creature.Cat.Kind())
	fmt.Println(creature.FindBoth())
	fmt.Println(creature.Lookup(42))
	fmt.Println(creature.Lookup("Grace"))
}
```
