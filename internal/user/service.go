package user

import "errors"

// User is the domain model for a user (framework-agnostic)
type User struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	Balance float64 `json:"balance"`
}

// CreateInput holds the input fields required to create a user
// Separate from transport-specific DTOs to keep domain clean.
type CreateInput struct {
	Name    string
	Balance float64
}

// simple in-memory storage; replace with a repository/DB in real apps
var users = make([]User, 0)
var nextUserID int64 = 1

// Create validates and persists a new user
func Create(input CreateInput) (User, error) {
	if input.Name == "" {
		return User{}, errors.New("name is required")
	}
	// Additional domain rules can be placed here (e.g., non-negative balance)

	u := User{
		ID:      nextUserID,
		Name:    input.Name,
		Balance: input.Balance,
	}
	nextUserID++
	users = append(users, u)
	return u, nil
}
