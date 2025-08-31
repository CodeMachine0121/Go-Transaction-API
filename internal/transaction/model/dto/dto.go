package dto

// CreateInput holds the input needed to create a transaction (DTO)
type CreateInput struct {
	Balance float64
	FromID  int64
	ToID    int64
	Type    string // allowed: "deposit" | "withdraw" | "transfer"
}
