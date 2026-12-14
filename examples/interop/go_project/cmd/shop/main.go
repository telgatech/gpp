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
