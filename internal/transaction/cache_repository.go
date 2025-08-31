package transaction

import (
	"sync"

	domain "go-test-gin/internal/transaction/model/domain"
)

// BalanceCacheRepository defines operations for a balance cache.
type BalanceCacheRepository interface {
	BalanceOf(userID int64) float64
	OnAppend(tx domain.Transaction)
	EnsureUpToDate()
}

// BalanceCache provides O(1) balance lookup per user by maintaining
// an incrementally updated in-memory aggregate of balances.
// It also supports delta rebuild if the underlying transactions slice
// has been reset (e.g., in tests).
type BalanceCache struct {
	mu       sync.Mutex
	balances map[int64]float64
	applied  int // number of transactions applied into the cache
}

func NewBalanceCache() *BalanceCache {
	return &BalanceCache{balances: make(map[int64]float64)}
}

func (c *BalanceCache) apply(tx domain.Transaction) {
	switch tx.Type {
	case "deposit":
		if tx.ToID != 0 {
			c.balances[tx.ToID] += tx.Balance
		}
	case "withdraw":
		if tx.FromID != 0 {
			c.balances[tx.FromID] -= tx.Balance
		}
	case "transfer":
		if tx.FromID != 0 {
			c.balances[tx.FromID] -= tx.Balance
		}
		if tx.ToID != 0 {
			c.balances[tx.ToID] += tx.Balance
		}
	}
}

// EnsureUpToDate updates cache with any unapplied transactions.
func (c *BalanceCache) EnsureUpToDate() {
	txMu.RLock()
	c.mu.Lock()
	if c.applied > len(transactions) {
		c.balances = make(map[int64]float64)
		c.applied = 0
	}
	for i := c.applied; i < len(transactions); i++ {
		c.apply(transactions[i])
	}
	c.applied = len(transactions)
	c.mu.Unlock()
	txMu.RUnlock()
}

func (c *BalanceCache) BalanceOf(userID int64) float64 {
	c.EnsureUpToDate()
	c.mu.Lock()
	v := c.balances[userID]
	c.mu.Unlock()
	return v
}

// OnAppend applies a just-appended transaction to the cache.
// PRECONDITION: caller already holds txMu.Lock around append.
func (c *BalanceCache) OnAppend(tx domain.Transaction) {
	c.mu.Lock()
	c.apply(tx)
	c.applied++
	c.mu.Unlock()
}

// package-level cache instance used by the service
var balanceCache BalanceCacheRepository = NewBalanceCache()
