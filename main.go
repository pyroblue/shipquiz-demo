package main

import (
	"log"
	"net/http"
)

func main() {
	store := NewStore()
	mux := http.NewServeMux()

	mux.Handle("GET /invoices/{id}", requireAuth(getInvoice(store)))
	mux.Handle("DELETE /invoices/{id}", requireAuth(deleteInvoice(store)))
	mux.Handle("GET /invoices/{id}/pdf", exportInvoicePDF(store))

	log.Fatal(http.ListenAndServe(":8080", mux))
}
