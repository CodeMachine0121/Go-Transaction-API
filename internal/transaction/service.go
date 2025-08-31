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
	ToID      int64     `json:"toId,omitempty"`
	CreatedOn time.Time `json:"createdOn"`
	Type      string    `json:"type"`
}

// CreateInput is the domain input for creating a transaction
// This is framework-agnostic and contains business validation rules.
type CreateInput struct {
	Balance float64
	FromID  int64
	ToID    int64
	Type    string // allowed: "deposit" | "withdraw" | "transfer"
}

// simple in-memory transaction store; replace with a repository/DB in real apps
var transactions = make([]Transaction, 0)
var nextTransactionID int64 = 1

// Service defines behavior for transaction operations
type Service interface {
	Create(input CreateInput) (Transaction, error)
	CalculateBalanceOf(userID int64) float64
}

// InMemoryService is a simple in-memory implementation of Service
type InMemoryService struct{}

// NewTransactionService returns a new in-memory transaction service
func NewTransactionService() Service { return InMemoryService{} }

// default service used by package-level functions
var defaultService Service = InMemoryService{}

func (InMemoryService) CalculateBalanceOf(userID int64) float64 {
	var total float64
	for _, t := range transactions {
		switch t.Type {
		case "deposit":
			if t.ToID == userID {
				total += t.Balance
			}
		case "withdraw":
			if t.FromID == userID {
				total -= t.Balance
			}
		case "transfer":
			if t.FromID == userID {
				total -= t.Balance
			}
			if t.ToID == userID {
				total += t.Balance
			}
		}
	}
	return total
}

func (InMemoryService) Create(input CreateInput) (Transaction, error) {
	if err := validateCreate(input); err != nil {
		return Transaction{}, err
	}
	trx := Transaction{
		ID:        nextTransactionID,
		Balance:   input.Balance,
		FromID:    input.FromID,
		ToID:      input.ToID,
		CreatedOn: time.Now().UTC(),
		Type:      input.Type,
	}
	nextTransactionID++
	transactions = append(transactions, trx)
	return trx, nil
}

// calculateBalanceOf calculates the current balance for a given account based on prior transactions
func calculateBalanceOf(userID int64) float64 {
	return defaultService.CalculateBalanceOf(userID)
}

// validateCreate performs domain validation for creating a transaction
func validateCreate(input CreateInput) error {
	if input.Balance <= 0 {
		return errors.New("balance must be greater than 0")
	}
	if input.Type != "deposit" && input.Type != "withdraw" && input.Type != "transfer" {
		return errors.New("type must be 'deposit', 'withdraw' or 'transfer'")
	}
	switch input.Type {
	case "deposit":
		if input.ToID == 0 {
			return errors.New("toId is required for deposit")
		}
	case "withdraw":
		if input.FromID == 0 {
			return errors.New("fromId is required for withdraw")
		}
		if defaultService.CalculateBalanceOf(input.FromID) < input.Balance {
			return errors.New("insufficient balance")
		}
	case "transfer":
		if input.FromID == 0 || input.ToID == 0 {
			return errors.New("fromId and toId are required for transfer")
		}
		if input.FromID == input.ToID {
			return errors.New("fromId and toId cannot be the same")
		}
		if defaultService.CalculateBalanceOf(input.FromID) < input.Balance {
			return errors.New("insufficient balance")
		}
	}
	return nil
}

// Create validates and persists a new transaction in the store
func Create(input CreateInput) (Transaction, error) {
	return defaultService.Create(input)
}
