package transaction

import (
	"errors"
	"time"
)

// Transaction represents a money movement between parties (domain model)
type Transaction struct {
	ID        int64     `json:"id"`
	Balance   float64   `json:"balance"`
	FromID    int64     `json:"fromId,omitempty"`
	From      string    `json:"from,omitempty"`
	ToID      int64     `json:"toId,omitempty"`
	To        string    `json:"to,omitempty"`
	CreatedOn time.Time `json:"createdOn"`
	Type      string    `json:"type"`
}

// CreateInput is the domain input for creating a transaction
// This is framework-agnostic and contains business validation rules.
type CreateInput struct {
	Balance float64
	FromID  int64
	From    string
	ToID    int64
	To      string
	Type    string // allowed: "deposit" | "withdraw"
}

// simple in-memory transaction store; replace with a repository/DB in real apps
var transactions = make([]Transaction, 0)
var nextTransactionID int64 = 1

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

// validateCreate performs domain validation for creating a transaction
func validateCreate(input CreateInput) error {
	if input.Balance <= 0 {
		return errors.New("balance must be greater than 0")
	}
	if input.Type != "deposit" && input.Type != "withdraw" {
		return errors.New("type must be 'deposit' or 'withdraw'")
	}
	if input.Type == "withdraw" {
		if input.From == "" {
			return errors.New("from is required for withdraw")
		}
		if calculateBalanceOf(input.From) < input.Balance {
			return errors.New("insufficient balance")
		}
	}
	return nil
}

// Create validates and persists a new transaction in the store
func Create(input CreateInput) (Transaction, error) {

	if err := validateCreate(input); err != nil {
		return Transaction{}, err
	}

	trx := Transaction{
		ID:        nextTransactionID,
		Balance:   input.Balance,
		FromID:    input.FromID,
		From:      input.From,
		ToID:      input.ToID,
		To:        input.To,
		CreatedOn: time.Now().UTC(),
		Type:      input.Type,
	}
	nextTransactionID++

	transactions = append(transactions, trx)
	return trx, nil
}
