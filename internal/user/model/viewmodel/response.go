package viewmodel

// CreateUserRequest represents the HTTP payload for creating a user
// Moved to viewmodel alongside API responses.
type CreateUserRequest struct {
	Name    string  `json:"name" binding:"required"`
	Balance float64 `json:"balance" binding:"required"`
}

// UserResponse is the API view model returned for a user
// Kept here for backward compatibility; typically also in viewmodel.
type UserResponse struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	Balance float64 `json:"balance"`
}
