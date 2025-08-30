package main

import (
	"errors"
	"time"
)

// Transaction represents a money movement between parties (domain model)
type Transaction struct {
	Balance   float64   `json:"balance"`
	From      string    `json:"from,omitempty"`
	To        string    `json:"to,omitempty"`
	CreatedOn time.Time `json:"createdOn"`
	Type      string    `json:"type"`
}

// CreateTransactionInput is the domain input for creating a transaction
// This is framework-agnostic and contains business validation rules.
type CreateTransactionInput struct {
	Balance float64
	From    string
	To      string
	Type    string // allowed: "deposit" | "withdraw"
}

// simple in-memory transaction store; replace with a repository/DB in real apps
var transactions = make([]Transaction, 0)

// CreateTransaction validates and persists a new transaction in the store
func CreateTransaction(input CreateTransactionInput) (Transaction, error) {
	if input.Balance <= 0 {
		return Transaction{}, errors.New("balance must be greater than 0")
	}
	if input.Type != "deposit" && input.Type != "withdraw" {
		return Transaction{}, errors.New("type must be 'deposit' or 'withdraw'")
	}

	trx := Transaction{
		Balance:   input.Balance,
		From:      input.From,
		To:        input.To,
		CreatedOn: time.Now().UTC(),
		Type:      input.Type,
	}

	transactions = append(transactions, trx)
	return trx, nil
}
