package transaction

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

// CreateInput is the domain input for creating a transaction
// This is framework-agnostic and contains business validation rules.
type CreateInput struct {
	Balance float64
	From    string
	To      string
	Type    string // allowed: "deposit" | "withdraw"
}

// simple in-memory transaction store; replace with a repository/DB in real apps
var transactions = make([]Transaction, 0)

// calculateBalanceOf calculates the current balance for a given account based on prior transactions
func calculateBalanceOf(account string) float64 {
	var total float64
	for _, t := range transactions {
		if t.Type == "deposit" && t.To == account {
			total += t.Balance
		}
		if t.Type == "withdraw" && t.From == account {
			total -= t.Balance
		}
	}
	return total
}

// Create validates and persists a new transaction in the store
func Create(input CreateInput) (Transaction, error) {

	if input.Balance <= 0 {
		return Transaction{}, errors.New("balance must be greater than 0")
	}
	if input.Type != "deposit" && input.Type != "withdraw" {
		return Transaction{}, errors.New("type must be 'deposit' or 'withdraw'")
	}

	// For withdrawals, ensure the sender has enough balance
	if input.Type == "withdraw" {
		if input.From == "" {
			return Transaction{}, errors.New("from is required for withdraw")
		}
		if calculateBalanceOf(input.From) < input.Balance {
			return Transaction{}, errors.New("insufficient balance")
		}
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
