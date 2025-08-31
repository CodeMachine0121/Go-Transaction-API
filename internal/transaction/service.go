package transaction

import (
	"errors"
	"log"
	"time"

	domain "go-test-gin/internal/transaction/model/domain"
	dto "go-test-gin/internal/transaction/model/dto"
)

// simple in-memory transaction store; replace with a repository/DB in real apps
var transactions = make([]domain.Transaction, 0)
var nextTransactionID int64 = 1

// default repositories
var (
	txRepo TransactionRepository = NewInMemoryTransactionRepo()
)

// Service defines behavior for transaction operations
type ITransactionService interface {
	Create(input dto.CreateInput) (domain.Transaction, error)
	CalculateBalanceOf(userID int64) float64
}

// InMemoryService is a simple in-memory implementation of Service
type TransactionService struct{}

// NewTransactionService returns a new in-memory transaction service
func NewTransactionService() ITransactionService { return &TransactionService{} }

func (t *TransactionService) CalculateBalanceOf(userID int64) float64 {
	// O(1) via cache repository
	return balanceCache.BalanceOf(userID)
}

func (t *TransactionService) Create(input dto.CreateInput) (domain.Transaction, error) {
	if err := t.ValidateCreate(input); err != nil {
		return domain.Transaction{}, err
	}

	// build transaction and persist under lock, then update cache
	txMu.Lock()
	id := txRepo.NextID()
	trx := domain.Transaction{
		ID:        id,
		Balance:   input.Balance,
		FromID:    input.FromID,
		ToID:      input.ToID,
		CreatedOn: time.Now().UTC(),
		Type:      input.Type,
	}
	txRepo.Append(trx)
	balanceCache.OnAppend(trx)
	txMu.Unlock()

	// Log the creation of the transaction
	log.Printf("transaction created: id=%d type=%s amount=%.2f from=%d to=%d", trx.ID, trx.Type, trx.Balance, trx.FromID, trx.ToID)

	return trx, nil
}

// validateCreate performs domain validation for creating a transaction
func (t *TransactionService) ValidateCreate(input dto.CreateInput) error {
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
		if t.CalculateBalanceOf(input.FromID) < input.Balance {
			return errors.New("insufficient balance")
		}
	case "transfer":
		if input.FromID == 0 || input.ToID == 0 {
			return errors.New("fromId and toId are required for transfer")
		}
		if input.FromID == input.ToID {
			return errors.New("fromId and toId cannot be the same")
		}
		if t.CalculateBalanceOf(input.FromID) < input.Balance {
			return errors.New("insufficient balance")
		}
	}
	return nil
}
