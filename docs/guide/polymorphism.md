# Polymorphism

Polymorphism lets a function work with a base class while the concrete value
supplies the behavior. It helps keep application code open to new types: a
caller can add another derived class without rewriting every function that
uses the base API.

## Compare interfaces with class inheritance

Go interfaces are an excellent way to define behavior. GPP also lets a base
class contribute state and implementation through composition. A child can
override that behavior and can be used through the parent class type:

::: code-group
```go [GPP]
class Notifier {
    func Send(message string) string {
        return "default: " + message
    }
}

func Deliver(notifier Notifier, message string) string {
    return notifier.Send(message)
}
```

```go [Go]
type Notifier interface {
    Send(message string) string
}

func Deliver(notifier Notifier, message string) string {
    return notifier.Send(message)
}
```
:::

## Define a shared contract

Declare a named Go interface with `interface Name { ... }`. It is equivalent to
Go's `type Name interface { ... }`; matching remains implicit:

```gpp
interface Greeter {
    Greet() string
}

struct Person {
    Name string
}

func (person Person) Greet() string {
    return "Hello, " + person.Name
}

func greet(value Greeter) string {
    return value.Greet()
}
```

A `Person` satisfies `Greeter` because it has the required method. The compiler
emits an ordinary Go interface, so it works with Go APIs and interfaces declared
with the Go spelling.

A parent class declares behavior that derived classes can specialize:

```go
class Notifier {
    func Send(message string) string {
        return "default: " + message
    }
}

class EmailNotifier : Notifier {
    func Send(message string) string {
        return "email: " + message
    }
}

class SMSNotifier : Notifier {
    func Send(message string) string {
        return "sms: " + message
    }
}
```

The derived classes inherit the parent relationship and provide their own
implementation of `Send`.

## Accept the base type

Write the operation once against the parent class. Passing a derived value
preserves its concrete dispatch:

```go
func Deliver(notifier Notifier, message string) string {
    return notifier.Send(message)
}

email := EmailNotifier()
sms := SMSNotifier()

fmt.Println(Deliver(email, "Build finished")) // email: Build finished
fmt.Println(Deliver(sms, "Build finished"))   // sms: Build finished
```

This pattern is useful for notification backends, storage adapters, payment
providers, and other parts of an application where callers should depend on a
small shared API.

## Keep the concrete behavior across the boundary

The derived value keeps its concrete type when it flows through a base-typed
variable, parameter, return value, or field. Method calls through that base
value still dispatch to the derived implementation, including calls made from
another inherited method. Since class instances are shared pointers, mutations
made through the base value are visible through the derived value too.

The [runnable polymorphism example](https://github.com/telgatech/gpp/blob/main/build/examples/polymorphism.gpp)
covers these cases together. Run it from a repository checkout with:

```bash
gpp run examples/polymorphism.gpp
```

Its output demonstrates that `Dog.Kind` and `Cat.Kind` are called through
`Animal`, while renaming an `Animal` also changes the original `Dog` instance.

## Compatible with Go

GPP generates the dispatch support needed for base-typed values. GPP source
does not need a special runtime call at each method invocation, and ordinary
Go functions and libraries remain available at package boundaries.

Use a Go interface directly when an existing API already defines the right
contract. Use a GPP base class when shared implementation or class
inheritance is useful. See the [inheritance and dispatch rules](/reference/specifications/base)
for how class values flow through variables, fields, parameters, and results.
