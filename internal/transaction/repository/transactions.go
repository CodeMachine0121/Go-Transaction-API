package repository

import (
	"sync"

	domain "go-test-gin/internal/transaction/model/domain"
)

// txMu protects access to the in-memory transactions slice and nextTransactionID.
var txMu sync.RWMutex

var transactions = make([]domain.Transaction, 0)
var nextTransactionID int64 = 1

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
	txMu.Lock()
	transactions = append(transactions, tx)
	txMu.Unlock()
}

func (r *InMemoryTransactionRepo) List() []domain.Transaction {
	txMu.RLock()
	defer txMu.RUnlock()
	out := make([]domain.Transaction, len(transactions))
	copy(out, transactions)
	return out
}

func (r *InMemoryTransactionRepo) NextID() int64 {
	txMu.Lock()
	defer txMu.Unlock()
	id := nextTransactionID
	nextTransactionID++
	return id
}

// Test helpers
func Reset() {
	txMu.Lock()
	transactions = make([]domain.Transaction, 0)
	nextTransactionID = 1
	txMu.Unlock()
}

func Count() int {
	txMu.RLock()
	n := len(transactions)
	txMu.RUnlock()
	return n
}
