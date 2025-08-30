package main

import "errors"

// User is the domain model for a user (framework-agnostic)
type User struct {
	Name    string  `json:"name"`
	Balance float64 `json:"balance"`
}

// CreateUserInput holds the input fields required to create a user
// Separate from transport-specific DTOs to keep domain clean.
type CreateUserInput struct {
	Name    string
	Balance float64
}

// simple in-memory storage; replace with a repository/DB in real apps
var users = make([]User, 0)

// CreateUser validates and persists a new user
func CreateUser(input CreateUserInput) (User, error) {
	if input.Name == "" {
		return User{}, errors.New("name is required")
	}
	// Additional domain rules can be placed here (e.g., non-negative balance)

	u := User{
		Name:    input.Name,
		Balance: input.Balance,
	}
	users = append(users, u)
	return u, nil
}
