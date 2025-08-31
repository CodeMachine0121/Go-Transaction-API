package viewmodel

import "time"

// TransactionResponse is the API view model returned to clients
type TransactionResponse struct {
	ID        int64     `json:"id"`
	Balance   float64   `json:"balance"`
	FromID    int64     `json:"fromId,omitempty"`
	ToID      int64     `json:"toId,omitempty"`
	CreatedOn time.Time `json:"createdOn"`
	Type      string    `json:"type"`
}
