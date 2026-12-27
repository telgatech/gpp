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

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Suite</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>T</code></td>
<td><code>*testing.T</code></td>
<td></td>
</tr>
</tbody>
</table>
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Attach(t *testing.T)</code></p>
<div class="api-signature-description">
<p>Attach connects the suite to the underlying Go test.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Equal(expected any, actual any, message ...string)</code></p>
<div class="api-signature-description">
<p>Equal fails when expected and actual differ by deep equality.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func NotEqual(expected any, actual any, message ...string)</code></p>
<div class="api-signature-description">
<p>NotEqual fails when expected and actual are deeply equal.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func True(value bool, message ...string)</code></p>
<div class="api-signature-description">
<p>True fails when value is false.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func False(value bool, message ...string)</code></p>
<div class="api-signature-description">
<p>False fails when value is true.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Nil(value any, message ...string)</code></p>
<div class="api-signature-description">
<p>Nil fails unless value is nil, including typed nil values.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func NotNil(value any, message ...string)</code></p>
<div class="api-signature-description">
<p>NotNil fails when value is nil, including typed nil values.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Same(expected any, actual any, message ...string)</code></p>
<div class="api-signature-description">
<p>Same fails unless expected and actual are the same pointer, channel, or unsafe pointer.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func NotSame(expected any, actual any, message ...string)</code></p>
<div class="api-signature-description">
<p>NotSame fails when expected and actual are the same pointer-like value.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Includes(collection any, value any, message ...string)</code></p>
<div class="api-signature-description">
<p>Includes fails unless value occurs in a slice, array, map key/value, or string.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func NotIncludes(collection any, value any, message ...string)</code></p>
<div class="api-signature-description">
<p>NotIncludes fails when value occurs in a supported collection or string.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Empty(value any, message ...string)</code></p>
<div class="api-signature-description">
<p>Empty fails unless value is nil or an empty array, map, slice, string, or channel.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func NotEmpty(value any, message ...string)</code></p>
<div class="api-signature-description">
<p>NotEmpty fails when value is nil or an empty supported collection.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Match(pattern string, value string, message ...string)</code></p>
<div class="api-signature-description">
<p>Match fails unless value matches the regular expression pattern.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func NotMatch(pattern string, value string, message ...string)</code></p>
<div class="api-signature-description">
<p>NotMatch fails when value matches the regular expression pattern.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Throws(fn func()) bool</code></p>
<div class="api-signature-description">
<p>Throws reports whether fn panics.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func InDelta(expected any, actual any, delta float64, message ...string)</code></p>
<div class="api-signature-description">
<p>InDelta fails unless numeric values differ by at most delta.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Fail(message string)</code></p>
<div class="api-signature-description">
<p>Fail marks the test failed and stops the current test immediately.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Skip(message string)</code></p>
<div class="api-signature-description">
<p>Skip marks the test skipped and stops the current test immediately.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Log(args ...any)</code></p>
<div class="api-signature-description">
<p>Log writes test output that is shown when the test fails or verbose output is enabled.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Logf(format string, args ...any)</code></p>
<div class="api-signature-description">
<p>Logf writes formatted test output that is shown when the test fails or verbose output is enabled.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func TempDir() string</code></p>
<div class="api-signature-description">
<p>TempDir creates a temporary directory removed when the test and its subtests finish.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Parallel()</code></p>
<div class="api-signature-description">
<p>Parallel marks the test to run in parallel with other tests.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Helper()</code></p>
<div class="api-signature-description">
<p>Helper marks the calling function as a test helper.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Cleanup(fn func())</code></p>
<div class="api-signature-description">
<p>Cleanup registers fn to run after the test and its subtests finish.</p>
</div>
</div>
</div>
</div>

### Enums

<div class="api-declaration-card">
<div class="api-declaration-header">
<p class="api-signature"><code>enum Priority int</code></p>
<div class="api-declaration-description">
<p>Priority is the execution priority used by the test runner.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Values</strong></p>
<ul>
<li><code>High = 0</code></li>
<li><code>Medium = 1</code></li>
<li><code>Low = 2</code></li>
</ul>
</div>
</div>

### Functions

<div class="api-signature-entry">
<p class="api-signature"><code>func InstanceOf[T any](value any) bool</code></p>
<div class="api-signature-description">
<p>InstanceOf reports whether value can be asserted to T.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func KindOf[T any](value any) bool</code></p>
<div class="api-signature-description">
<p>KindOf reports whether value can be asserted to T.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Throws[T any](fn func()) bool</code></p>
<div class="api-signature-description">
<p>Throws reports whether fn panics.</p>
</div>
</div>

### Annotations

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Priority(level Priority) on class, method</code></p>
<div class="api-signature-description">
<p>Priority orders selected suites or tests.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Tag(name string) on class, method</code></p>
<div class="api-signature-description">
<p>Tag labels suites or tests for filtered runs.</p>
</div>
</div>

<!-- generated-library-api:end -->
