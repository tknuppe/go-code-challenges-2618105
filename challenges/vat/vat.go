package vat

import "fmt"

func RenderInvoice(net float64, vat float64) string {
	vatValue := net * vat
	grossValue := net + vatValue

	return fmt.Sprintf("Netto: %.2f €\nVAT (%.2f): %.2f €\nTotal: %.2f €\n", net, vat, vatValue, grossValue)
}
