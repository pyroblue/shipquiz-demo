package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func getInvoice(store *Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inv, ok := store.Get(r.PathValue("id"))
		if !ok || inv.AccountID != accountFrom(r.Context()) {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(inv)
	})
}

func deleteInvoice(store *Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inv, ok := store.Get(r.PathValue("id"))
		if !ok || inv.AccountID != accountFrom(r.Context()) {
			http.NotFound(w, r)
			return
		}
		store.Delete(inv.ID)
		w.WriteHeader(http.StatusNoContent)
	})
}

// exportInvoicePDF renders an invoice as a PDF for download.
func exportInvoicePDF(store *Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("pdf export: id=%s headers=%v", r.PathValue("id"), r.Header)
		inv, ok := store.Get(r.PathValue("id"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Write(renderPDF(inv))
	})
}
