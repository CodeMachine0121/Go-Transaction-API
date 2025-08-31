package transaction

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// depositRequest is the HTTP payload for creating a deposit
// Note: CreatedOn is set by the server.
type depositRequest struct {
	Balance float64 `json:"balance" binding:"required,gt=0"`
	ToID    int64   `json:"toId" binding:"required"`
}

// withdrawRequest is the HTTP payload for creating a withdraw
type withdrawRequest struct {
	Balance float64 `json:"balance" binding:"required,gt=0"`
	FromID  int64   `json:"fromId" binding:"required"`
}

// transferRequest is the HTTP payload for creating a transfer
type transferRequest struct {
	Balance float64 `json:"balance" binding:"required,gt=0"`
	FromID  int64   `json:"fromId" binding:"required"`
	ToID    int64   `json:"toId" binding:"required"`
}

// RegisterRoutes wires transaction-related routes
func RegisterRoutes(r *gin.Engine) {
	r.POST("/transactions/deposit", deposit)
	r.POST("/transactions/withdraw", withdraw)
	r.POST("/transactions/transfer", transfer)
}

func deposit(c *gin.Context) {
	var req depositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trx, err := Create(CreateInput{
		Balance: req.Balance,
		ToID:    req.ToID,
		Type:    "deposit",
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, trx)
}

func withdraw(c *gin.Context) {
	var req withdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trx, err := Create(CreateInput{
		Balance: req.Balance,
		FromID:  req.FromID,
		Type:    "withdraw",
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, trx)
}

func transfer(c *gin.Context) {
	var req transferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trx, err := Create(CreateInput{
		Balance: req.Balance,
		FromID:  req.FromID,
		ToID:    req.ToID,
		Type:    "transfer",
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, trx)
}
