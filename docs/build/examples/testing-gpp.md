# Suite-based tests

`test.Suite` lifecycle, inherited assertion helpers, suite, tag, and priority discovery through `gpp test`.

Run it from the repository root:

```bash
gpp test examples/testing.gpp
```

## `testing.gpp`

```go
// Run this example with: gpp test examples/testing.gpp

import "gpp/test"

class UserTest : test.Suite @{
	test.Tag("users"),
	test.Priority(test.High)
} {
	Name string

	func _setup() {
		this.Name = "Bob"
	}

	func Create() @{
		test.Tag("crud")
	} {
		Equal("Bob", this.Name)
		True(this.Name != "")
	}

	func EmptyName() @{
		test.Priority(test.Low)
	} {
		this.Name = ""
		Empty(this.Name)
	}
}
```
