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
