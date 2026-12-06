# Polymorphism

derived instances flowing through base-typed variables, parameters, results, and fields; virtual dispatch and shared mutation.

Run it from the repository root:

```bash
gpp run examples/polymorphism.gpp
```

## `polymorphism.gpp`

```go
import "fmt"

class Animal {
	Name string

	func Kind() string {
		return "animal"
	}

	func Describe() string {
		return this.Name + ":" + this.Kind()
	}

	func Rename(name string) {
		this.Name = name
	}
}

class Dog : Animal {
	func Kind() string {
		return "dog"
	}
}

class Cat : Animal {
	func Kind() string {
		return "cat"
	}
}

class Shelter {
	Resident Animal
}

func DescribeAnimal(animal Animal) string {
	return animal.Describe()
}

func MakeAnimal(name string) Animal {
	return Dog(Name: name)
}

class AnimalFactory {
	func Make() Animal {
		return Cat(Name: "Mittens")
	}
}

func main() {
	// A constructed derived value can flow into a base-typed variable.
	dog := Dog(Name: "Rex")
	fmt.Println(DescribeAnimal(dog))
	var animal Animal = dog
	fmt.Println(DescribeAnimal(animal))

	// Calls through the base dispatch the derived override. The base method
	// Describe calls Kind, which must also dispatch to Dog.Kind.
	animal.Rename("Max")
	fmt.Println(dog.Name)

	// Derived values can be returned as the base type and passed directly.
	fmt.Println(DescribeAnimal(MakeAnimal("Buddy")))
	factory := AnimalFactory()
	fmt.Println(DescribeAnimal(factory.Make()))

	// A base-typed field can hold a derived value and dispatch through it.
	shelter := Shelter(Resident: dog)
	fmt.Println(DescribeAnimal(shelter.Resident))

	// The same base-typed variable can hold a different derived class later.
	animal = Cat(Name: "Mittens")
	fmt.Println(DescribeAnimal(animal))
}
```
