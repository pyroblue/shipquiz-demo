package main

import (
	"encoding/json"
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
