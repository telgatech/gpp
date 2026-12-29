# Classes

GPP classes bring fields and methods into one declaration. They are useful
when a value has behavior that belongs with its state, such as a domain model,
service, or application component. A class compiles to Go data structures and
methods, so it stays connected to the Go packages and runtime around it.

## Compare a struct with a class

Go uses separate declarations for a struct and its methods. GPP puts those
methods in the class declaration and makes the receiver available as `this`:

::: code-group
```go [GPP]
class User {
    Name string

    func Greeting() string {
        return "Hello, " + this.Name
    }
}
```

```go [Go]
type User struct {
    Name string
}

func (user *User) Greeting() string {
    return "Hello, " + user.Name
}
```
:::

## Define a class

Declare fields as you would in a Go struct and put methods inside the class.
The method receiver is available as `this`:

```go
class User {
    Name string
    Age int

    func Greeting() string {
        return "Hello, " + this.Name
    }
}
```

The compiler emits a Go struct for the fields and Go receiver methods for the
behavior. That makes the relationship clear in source while preserving Go's
types and execution model in the result.

### `String()` and `Dump()`

Unless a class provides or inherits these methods, GPP generates `String()`
and `Dump()` for it. `String()` gives a compact representation and implements
Go's `fmt.Stringer` convention, so printing a class with `fmt.Print`,
`fmt.Println`, or `%v` uses it automatically:

```gpp
import "fmt"

class Person {
    Name string
    Age int
}

person := Person(Name: "Ada", Age: 36)
fmt.Println(person) // Person{Name: "Ada", Age: 36}
```

Call `Dump()` when you want a multiline GPP constructor form. It puts each
field on its own line, includes trailing commas, and expands nested classes;
that makes the fields easier to inspect or copy into a constructor call:

```text
Person(
    Name: "Ada",
    Age: 36,
)
```

`Dump()` is a debugging and editing aid. Its output is not JSON or a stable
serialization format.

## Generics

A class can declare type parameters after its name. Use them for fields and
instance method parameters or results, just as you would in a Go generic type:

```go
class Box[T] {
    Value T

    func Get() T {
        return this.Value
    }

    func Set(value T) {
        this.Value = value
    }
}

numberBox := Box[int](Value: 42)
nameBox := Box[string](Value: "Ada")
fmt.Println(numberBox.Get(), nameBox.Get())
```

Generic classes can also be parent classes. Specify the parent's type arguments
in the inheritance list; inherited fields, methods, and constructors use those
instantiated types. The arguments can refer to the child class's type
parameters or provide concrete types:

```go
class NamedBox[T] : Box[T] {
    Label string
}

class IntBox : Box[int] {}

named := NamedBox[int](Value: 42, Label: "answer")
fixed := IntBox(Value: 7)
fmt.Println(named.Get(), fixed.Get())
```

An omitted constraint defaults to `any`. Add a Go-compatible constraint when
an operation requires one. For example, map keys must be `comparable`:

```go
class Index[K comparable, V] {
    Entries map[K]V

    func Get(key K) (V, bool) {
        value, found := this.Entries[key]
        return value, found
    }
}

ages := Index[string, int](Entries: map[string]int{"Ada": 36})
age, found := ages.Get("Ada")
```

### Operators on type parameters

An operator must be valid for every type allowed by the parameter's
constraint. `comparable` allows `==` and `!=`, but not ordering. Use
`cmp.Ordered` from Go's standard library for `<`, `<=`, `>`, and `>=`:

```go
import "cmp"

func max[T cmp.Ordered](a, b T) T {
    return a > b ? a : b
}
```

`cmp.Ordered` also allows `+`, which works for all its types, including
strings. It does not allow operators such as `-`, `*`, `/`, or `%` across its
whole type set. For those, define a constraint containing only types that
support the operator. These are Go's generic operator rules, and they apply to
generic functions and methods as well as classes.

Generic class constructor calls require explicit type arguments, even when the
constructor fields might appear to determine them. Once instantiated, the
class type arguments supply the types used by its fields and ordinary instance
methods.

An instance method may also declare its own type parameters, separate from
those on its class. GPP infers method type arguments from arguments when
possible, or you can write them explicitly:

```go
class Echo {
    func Identity[T](value T) T {
        return value
    }
}

echo := Echo()
word := echo.Identity("hello")
number := echo.Identity[int](42)
```

Generic methods work on concrete class instances, including child instances
that inherit the method. They cannot be called through an interface-dispatched
base-class value because Go interfaces cannot declare generic methods. The
project requires Go 1.27 or newer. See the
[generic classes specification](/reference/specifications/generic-classes)
and runnable [generics example](https://github.com/telgatech/gpp/blob/main/build/examples/generics.gpp)
for further details.

Inside an instance method, class fields can be used without writing `this.`.
Unqualified calls to other instance methods use the same receiver. An explicit
`this.` remains valid when it makes the receiver clearer, and parameters or
local variables take precedence when they share a member's name:

```go
class User {
    Name string

    func Greeting() string {
        return "Hello, " + Name
    }

    func Rename(Name string) {
        this.Name = Name
    }
}
```

## Access: public, private, and protected

GPP uses member names to express access; these are conventions enforced by
the compiler, not declaration keywords. It follows Go's familiar
capitalization convention: names beginning with an uppercase letter are
exported, while lowercase names are unexported. GPP makes lowercase class
members private to their declaring class, and uses `_` as an additional
marker for subclass-only protected members.

- Names beginning with an uppercase letter are **public**. Callers and child
  classes can use them.
- Names beginning with a lowercase letter are **private**. Only the class that
  declares them can use them; child classes do not inherit them.
- Names beginning with `_` are **protected**. The declaring class and its
  descendants can use them, but ordinary callers cannot.

```go
class Account {
    Name string
    pin string
    _balance int

    func Deposit(amount int) { this._balance += amount }
    func _reset() { this._balance = 0 }
    func validPin() bool { return this.pin != "" }
}

class SavingsAccount : Account {
    func AddBonus(amount int) {
        this._balance += amount // valid: protected field
        this._reset()           // valid: protected method
        // this.pin = "1234"    // invalid: private to Account
    }
}

func show(account Account, savings SavingsAccount) {
    _ = account.Name       // valid: public
    _ = account._balance   // invalid: protected
    savings._reset()       // invalid: protected, even on a child value
    _ = account.pin        // invalid: private
}
```

The declaring class can use its own private and protected members. A child can
use public and protected inherited members, but cannot use private members.
Code outside the class hierarchy can use only public members. The compiler
also filters private and protected members from ordinary caller completions,
while showing protected members inside descendant classes. Constructor
argument completions follow the constructor rules below and include inherited
protected fields accepted by the child constructor.

A protected method can serve as a subclass extension point. Callers use the
public method; a child overrides the protected method to change its behavior:

```gpp
class Greeting {
    func Message() string {
        return this._message()
    }

    func _message() string {
        return "Hello"
    }
}

class PersonalizedGreeting : Greeting {
    func _message() string {
        return "Hello, Ada"
    }
}

fmt.Println(PersonalizedGreeting().Message()) // Hello, Ada
```

Visibility controls member access and inheritance. Constructor arguments are a
separate access path: callers can pass public and protected fields accepted by
the constructor; private fields can be passed only from a method of the class
that declares them. A child constructor cannot accept a parent's private
fields. This does not make those fields readable or writable through the
resulting value. Class composite literal field keys follow ordinary access
rules.
See the [class visibility specification](/reference/specifications/class-visibility)
for the complete rules.

## Construct values

GPP offers positional and named class construction. These constructor calls
return pointers to mutable class instances. Positional construction follows
declared field order; named construction can list fields in any order and makes
call sites easier to scan when a class has several fields:

```go
first := User("Ada", 36)
second := User(Age: 36, Name: "Ada")

fmt.Println(first.Greeting())
fmt.Println(second.Greeting())
```

A class may define one or more instance `init` methods. These are constructor
overloads selected by argument types and count:

```go
class User {
    Name string
    Age int

    func init(name string) {
        this.Name = name
    }

    func init(name string, age int) {
        this.Name = name
        this.Age = age
    }
}

guest := User("Guest")
ada := User("Ada", 36)
```

When a class declares any `init` method, every `Type(...)` call must match one
of those overloads. Construction does not fall back to assigning fields when
no overload matches, and field names cannot be passed as constructor
arguments. Instead, constructor calls may pass initializer parameters by
position or by their parameter names:

```go
ada := User("Ada", 36)
alsoAda := User(age: 36, name: "Ada")
```

The same forms work with `this(...)`, `super(...)`, and
`super[Parent](...)`; names refer to the selected initializer's parameters,
not its fields. A call cannot mix positional and named arguments. This lets a
class control which values callers can provide. If a class declares no
`init`, `Type(...)` assigns fields by position or name as shown above. Classes
that do not need custom initialization can still be declared with `var`.

This pointer result is specific to classes. Constructor-style calls for named
structs return struct values; see [named struct construction](./structs#declare-and-construct-named-structs).

GPP checks the class fields and constructor argument count while compiling.
Named fields can appear in any order; positional construction follows field
order. A call cannot mix positional and named arguments. Ordinary Go composite
literals remain available for interoperability and produce ordinary Go
values. Use `*User` in an explicit type annotation when storing a constructed
instance; `User{...}` remains a `User` value:

```go
user := User{
    Name: "Ada",
    Age: 36,
}
```

For classes without `init`, named construction can set inherited public and
protected fields too. Private fields stay with their declaring class and are
not constructor arguments on child classes. A leading underscore marks a
protected member: descendants can use it, while ordinary callers cannot. For
example, `this._reset()` inside a derived class is valid; `server._reset()` in
an ordinary function is not, even when `server` has the derived type. See
[Access: public, private, and protected](#access-public-private-and-protected)
for examples.
If multiple parents expose a field with the same name, qualify it with the
parent name:

```go
class Named { Name string }
class Audited { CreatedAt time.Time }

class User : Named, Audited {
    Email string
}

user := User(
    Named.Name: "Ada",
    CreatedAt: time.Now(),
    Email: "ada@example.com",
)
```

## Constructors: `init(...)`

Go commonly uses `NewUser(...)` functions to allocate and validate values. In
GPP, an `init` method is a constructor: it defines how a class instance and
its parent classes are initialized. `Type(...)` allocates the object and calls
the matching initializer. Its arguments match the initializer's parameters;
they are not assigned to fields automatically. Pass arguments positionally in
parameter order or by parameter name. Do not mix the two forms in one call.

A Go composite literal such as `User{Name: "Ada"}` can still initialize fields
directly, but it bypasses `init` and produces a `User` value rather than the
pointer returned by `User(...)`.

This follows the runnable
[classes example](https://github.com/telgatech/gpp/blob/main/build/examples/classes.gpp):

```gpp
class Greeting {
    Name string

    func init(name string) {
        this.Name = name
    }

    func Message() string {
        return this._message() + ", " + this.Name
    }
}

class PersonalizedGreeting : Greeting {
    Prefix string

    func init(name string, prefix string) {
        super(name)
        this.Prefix = prefix
    }

    func _message() string {
        return this.Prefix
    }
}

class Locale {
    Language string
    func init(language string) { this.Language = language }
}

class LocalizedGreeting : PersonalizedGreeting, Locale {
    func init(name string, prefix string, language string) {
        super[PersonalizedGreeting](name, prefix)
        super[Locale](language)
    }
}

greeting := Greeting("Ada")
personalized := PersonalizedGreeting(prefix: "Welcome", name: "Ada")
localized := LocalizedGreeting("Ada", "Welcome", "en")
```

`init` can be overloaded; a construction call must match an overload. Named
arguments refer to parameter names, as in `PersonalizedGreeting` above. If a
class has no `init`, `Type(...)` instead initializes fields by position or
name. Ordinary Go composite literals such as `Greeting{Name: "Ada"}` remain
unchanged and bypass initializers.

Parent initializers run base-first and then in parent declaration order. A
single parent is selected with `super(...)`; with multiple parents, name the
parent as in `super[Locale](language)`. A parent with a zero-argument init is
called automatically if omitted. Use `this(...)` as the first statement to
delegate to another initializer in the same class. These calls also accept
named parameters. An initializer does not need an `error` result for fallible
calls: uncaptured errors propagate as exceptions. Declare `error` only when
the caller should capture the constructor error or handle it with `??`. See the
[constructor specification](/reference/specifications/constructors) for the
complete rules.

Use `_afterInit()` for setup that should run after the whole object is ready,
including setup shared by field-based construction and `init` constructors.
After the selected initializer and parent constructor chain, parent hooks run
base-first in declaration order, followed by the class's own hook. A child
hook does not replace parent hooks; the compiler invokes every class's hook,
so do not call `super._afterInit()`. For example, a server can register its
mountables internally while callers still configure public fields:

```gpp
class App : http.Server {
    func _afterInit() {
        this.Mount(http.Blog(contentDir: "./content"), "/blog")
    }
}

app := App(PublicDir: "./public")
```

## When a builder pattern helps

An initializer fits work every instance should share. A builder solves a
different problem: it lets callers assemble a more complicated value in
stages, particularly when it has many optional fields or dependent options.

A GPP builder API might look like this:

```go
request := NewRequestBuilder().
    URL(target).
    Header("Accept", "application/json").
    Timeout(5 * time.Second).
    Build()
```

`Build()` can validate combinations of options and return an error before it
calls the class constructor. This example shows the familiar builder pattern,
not a built-in GPP API. It can already be implemented using ordinary classes
and methods.

## Put creation rules beside the type

For named alternate creation paths, a static factory keeps creation policy
next to the class without introducing a separate builder framework:

```go
class User {
    Name string

    static func Guest() *self {
        return self(Name: "Guest")
    }
}

guest := User.Guest()
```

## When to use a class

Use a class when behavior and state form one concept or when you want to extend
that concept through inheritance and polymorphism. For simple data transfer,
GPP also supports anonymous [structs](/guide/structs), and ordinary Go
structs remain fully usable.

Continue with [polymorphism](/guide/polymorphism),
[class composition](/guide/class-composition), and the exact
[class and constructor rules](/reference/specifications/constructors).
