package transaction

import (
	"sync"

	domain "go-test-gin/internal/transaction/model/domain"
)

// txMu protects access to the global transactions slice and nextTransactionID.
var txMu sync.RWMutex

// TransactionRepository defines operations for persisting and retrieving transactions.
type TransactionRepository interface {
	Append(tx domain.Transaction)
	List() []domain.Transaction
	NextID() int64
}

// InMemoryTransactionRepo is a simple in-memory implementation of TransactionRepository.
type InMemoryTransactionRepo struct{}

func NewInMemoryTransactionRepo() *InMemoryTransactionRepo { return &InMemoryTransactionRepo{} }

func (r *InMemoryTransactionRepo) Append(tx domain.Transaction) {
	transactions = append(transactions, tx)
}

func (r *InMemoryTransactionRepo) List() []domain.Transaction {
	// return a copy to avoid external mutation
	out := make([]domain.Transaction, len(transactions))
	copy(out, transactions)
	return out
}

func (r *InMemoryTransactionRepo) NextID() int64 {
	id := nextTransactionID
	nextTransactionID++
	return id
}
