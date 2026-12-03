# Static methods and factories

Static methods put helpers in a class's namespace without requiring an
instance. They work well for named creation paths, parsing, and operations
that conceptually belong to one type.

## Free helper or class-qualified factory

A free function is already a natural Go option. A static method keeps the
operation discoverable beside the class it creates:

::: code-group
```go [GPP]
class User {
    Name string

    static func Guest() *self {
        return self(Name: "Guest")
    }
}

guest := User.Guest()
```

```go [Go]
type User struct{ Name string }

func GuestUser() *User {
    return &User{Name: "Guest"}
}

guest := GuestUser()
```
:::

## Add named creation paths

Factories can make intent visible at the call site and centralize defaults or
validation:

```go
class User {
    Name string
    Active bool

    static func Guest() *self {
        return self(Name: "Guest", Active: true)
    }

    static func FromName(name string) *self {
        return self(Name: name, Active: true)
    }
}

guest := User.Guest()
ada := User.FromName("Ada")
```

Static methods have no implicit instance receiver. They are selected through
the class name, and their behavior is statically resolved. See [static method
rules](/reference/specifications/static-methods).

Factory methods are ordinary static methods. Give them names that describe the
creation path, such as `Create`, `Guest`, or `FromName`, and call them
explicitly. Use instance `init(...)` overloads when `Type(...)` should select
and run a constructor. See [class constructors](/guide/features/classes#constructors-init)
for those rules and an example.

## Use `self` for the calling class's type

A base class can use `self` when a static method should create or
return the class used at the call site:

```go
class EntityFactory {
    static func Create(name string) *self {
        return self(name)
    }
}

class User : EntityFactory {
    Name string

    func init(name string) {
        this.Name = name
    }
}

user := User.Create("Ada") // user is *User; init runs with name "Ada"
```

`Create` is defined once on `EntityFactory`; the call through `User` makes `self`
refer to `User`, so `Create` returns `*User`. The compiler treats `self` as an
implicit generic type parameter. It can also be used as a type argument inside
the method body, for example `Helper[self](...)`. `self` refers to a type;
`this` refers to an instance. The method implementation remains statically
resolved. Calling `self(...)` constructs the concrete class selected at the
call site, so its matching `init(...)` constructor and the class initialization
hooks run normally. A self-constructing static method currently needs to be
declared and called within the same GPP package.
