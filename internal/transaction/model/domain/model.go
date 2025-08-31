package domain

import "time"

// Transaction is the domain model for a money movement
type Transaction struct {
	ID        int64     `json:"id"`
	Balance   float64   `json:"balance"`
	FromID    int64     `json:"fromId,omitempty"`
	ToID      int64     `json:"toId,omitempty"`
	CreatedOn time.Time `json:"createdOn"`
	Type      string    `json:"type"`
}
