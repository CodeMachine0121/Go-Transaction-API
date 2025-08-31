package dto

// CreateInput holds domain-agnostic input data for user creation (DTO)
type CreateInput struct {
	Name    string  `json:"name" binding:"required"`
	Balance float64 `json:"balance" binding:"required"`
}
