package main

import "sync"

type Invoice struct {
	ID        string  `json:"id"`
	AccountID string  `json:"account_id"`
	Customer  string  `json:"customer"`
	Total     float64 `json:"total"`
}

// Store is an in-memory invoice store.
type Store struct {
	mu       sync.RWMutex
	invoices map[string]Invoice
}

func NewStore() *Store {
	return &Store{invoices: map[string]Invoice{
		"inv_1001": {ID: "inv_1001", AccountID: "acct_acme", Customer: "Globex", Total: 1250},
		"inv_1002": {ID: "inv_1002", AccountID: "acct_initech", Customer: "Umbrella", Total: 980},
	}}
}

func (s *Store) Get(id string) (Invoice, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	inv, ok := s.invoices[id]
	return inv, ok
}

func (s *Store) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.invoices, id)
}
