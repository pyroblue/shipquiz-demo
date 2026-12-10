package main

import "fmt"

// renderPDF is a stand-in for a real PDF renderer.
func renderPDF(inv Invoice) []byte {
	return []byte(fmt.Sprintf("%%PDF-1.4\n%% Invoice %s for %s: $%.2f\n", inv.ID, inv.Customer, inv.Total))
}
