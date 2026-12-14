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
