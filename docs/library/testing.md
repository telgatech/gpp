# `gpp/test`

`gpp/test` provides GPP test suites based on classes, with test methods discovered and run by the `gpp test` command. Assertions, setup hooks, tags, and priority annotations organize the checks without changing the language's class model.

## Why suites?

GPP tests can use Go's `testing` package directly. A suite is useful when related checks share setup or need suite-level metadata, filtering, and a consistent assertion API. The suite remains a concrete class; individual methods describe test cases.

## Side by side: a focused test

A Go test function commonly looks like this, while a GPP suite can put setup and related test cases together:

::: code-group

```go [GPP]
import "gpp/test"

class UserTest : test.Suite @{test.Tag("users")} {
	Name string

	func _setup() {
		this.Name = "Ada"
	}

	func KeepsTheName() {
		Equal("Ada", this.Name)
		True(this.Name != "")
	}
}
```

```go [Go]
func TestUserName(t *testing.T) {
	user := User{Name: "Ada"}
	if user.Name != "Ada" {
		t.Fatalf("got %q, want Ada", user.Name)
	}
}
```

:::

## More examples

Methods may carry their own tags or priority:

```go
func CreatesUser() @{test.Tag("crud"), test.Priority(test.High)} {
	user := NewUser("Ada")
	Equal("Ada", user.Name)
}

func RejectsEmptyName() @{test.Priority(test.Low)} {
	Equal("", User(Name: "").Name)
}
```

Run the suite or narrow execution by metadata:

```sh
gpp test examples/testing.gpp
gpp test --tag crud examples/testing.gpp
gpp test --priority high examples/testing.gpp
```

For tests that need Go testing features directly, a regular Go test function remains available. See the [testing specification](/reference/specifications/testing) and [testing feature guide](/guide/testing).

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/test`. This section lists exported declarations and their source signatures.

### Classes

#### `Suite`


```gpp
class Suite
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `T` | `*testing.T` |  |


**Methods**

- `func Attach(t *testing.T)`
- `func Equal(expected any, actual any, message ...string)`
- `func NotEqual(expected any, actual any, message ...string)`
- `func True(value bool, message ...string)`
- `func False(value bool, message ...string)`
- `func Nil(value any, message ...string)`
- `func NotNil(value any, message ...string)`
- `func Same(expected any, actual any, message ...string)`
- `func NotSame(expected any, actual any, message ...string)`
- `func Includes(collection any, value any, message ...string)`
- `func NotIncludes(collection any, value any, message ...string)`
- `func Empty(value any, message ...string)`
- `func NotEmpty(value any, message ...string)`
- `func Match(pattern string, value string, message ...string)`
- `func NotMatch(pattern string, value string, message ...string)`
- `func Throws(fn func()) bool`
- `func InDelta(expected any, actual any, delta float64, message ...string)`
- `func Fail(message string)`
- `func Skip(message string)`
- `func Log(args ...any)`
- `func Logf(format string, args ...any)`
- `func TempDir() string`
- `func Parallel()`
- `func Helper()`
- `func Cleanup(fn func())`

Defined in [test.gpp:131](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/test/test.gpp#L131).

### Enums

#### `Priority`


```gpp
enum Priority int
```

**Values**

- `High = 0`
- `Medium = 1`
- `Low = 2`

Defined in [test.gpp:18](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/test/test.gpp#L18).

### Functions

#### `InstanceOf`


```gpp
func InstanceOf[T any](value any) bool
```
Defined in [test.gpp:108](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/test/test.gpp#L108).

#### `KindOf`


```gpp
func KindOf[T any](value any) bool
```
Defined in [test.gpp:113](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/test/test.gpp#L113).

#### `Throws`


```gpp
func Throws[T any](fn func()) bool
```
Defined in [test.gpp:118](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/test/test.gpp#L118).

### Annotations

#### `Priority`


```gpp
annotation Priority(level Priority) on class, method
```
Defined in [test.gpp:13](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/test/test.gpp#L13).

#### `Tag`


```gpp
annotation Tag(name string) on class, method
```
Defined in [test.gpp:13](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/test/test.gpp#L13).

<!-- generated-library-api:end -->
