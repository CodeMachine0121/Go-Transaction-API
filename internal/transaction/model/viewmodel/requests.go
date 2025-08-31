package viewmodel

// DepositRequest is the HTTP payload for creating a deposit
// Belongs to viewmodel alongside API responses.
type DepositRequest struct {
	Balance float64 `json:"balance" binding:"required,gt=0"`
	ToID    int64   `json:"toId" binding:"required"`
}

// WithdrawRequest is the HTTP payload for creating a withdraw
type WithdrawRequest struct {
	Balance float64 `json:"balance" binding:"required,gt=0"`
	FromID  int64   `json:"fromId" binding:"required"`
}

// TransferRequest is the HTTP payload for creating a transfer
type TransferRequest struct {
	Balance float64 `json:"balance" binding:"required,gt=0"`
	FromID  int64   `json:"fromId" binding:"required"`
	ToID    int64   `json:"toId" binding:"required"`
}
