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
