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
