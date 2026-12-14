# Build a Go-only project with GPP

A Go-only reference project for checking that gpp build handles an existing multi-package Go project unchanged, with matching build, run, and test commands through Go and GPP.

Run it from the repository root:

```bash
cd examples/interop/go_project
go test ./...
gpp test ./...
go build -o /tmp/go-project ./cmd/shop
gpp build -o /tmp/gpp-go-project ./cmd/shop
go run ./cmd/shop
gpp run ./cmd/shop
```

## `interop/go_project/cmd/shop/main.go`

```go
package main

import (
	"fmt"

	"example.com/gpp-go-project/internal/inventory"
	"example.com/gpp-go-project/internal/report"
)

func main() {
	items := inventory.Featured()
	fmt.Println(report.Summary(items))
}
```

## `interop/go_project/go.mod`

```go
module example.com/gpp-go-project

go 1.27
```

## `interop/go_project/internal/inventory/inventory_test.go`

```go
package inventory

import "testing"

func TestFeatured(t *testing.T) {
	items := Featured()
	if len(items) != 3 {
		t.Fatalf("Featured() returned %d items, want 3", len(items))
	}
	if items[0].Name != "Notebook" {
		t.Fatalf("first item = %q, want Notebook", items[0].Name)
	}
}
```

## `interop/go_project/internal/inventory/inventory.go`

```go
package inventory

type Item struct {
	Name       string
	PriceCents int
}

func Featured() []Item {
	return []Item{
		{Name: "Notebook", PriceCents: 800},
		{Name: "Pen set", PriceCents: 600},
		{Name: "Desk lamp", PriceCents: 1200},
	}
}
```

## `interop/go_project/internal/pricing/pricing_test.go`

```go
package pricing

import (
	"testing"

	"example.com/gpp-go-project/internal/inventory"
)

func TestTotal(t *testing.T) {
	items := inventory.Featured()
	if got, want := Total(items), 2400; got != want {
		t.Fatalf("Total(Featured()) = %d, want %d", got, want)
	}
}
```

## `interop/go_project/internal/pricing/pricing.go`

```go
package pricing

import "example.com/gpp-go-project/internal/inventory"

func Subtotal(items []inventory.Item) int {
	var total int
	for _, item := range items {
		total += item.PriceCents
	}
	return total
}

func Discount(subtotal int) int {
	if subtotal >= 2500 {
		return 200
	}
	return 0
}

func Total(items []inventory.Item) int {
	subtotal := Subtotal(items)
	return subtotal - Discount(subtotal)
}
```

## `interop/go_project/internal/report/report.go`

```go
package report

import (
	"fmt"

	"example.com/gpp-go-project/internal/inventory"
	"example.com/gpp-go-project/internal/pricing"
)

func Summary(items []inventory.Item) string {
	total := pricing.Total(items)
	return fmt.Sprintf("%d featured items; total $%d.%02d", len(items), total/100, total%100)
}
```
