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
