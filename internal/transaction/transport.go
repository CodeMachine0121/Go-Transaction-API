package transaction

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// createRequest is the HTTP payload for creating a transaction
// Note: CreatedOn is set by the server.
type createRequest struct {
	Balance float64 `json:"balance" binding:"required,gt=0"`
	From    string  `json:"from,omitempty"`
	To      string  `json:"to,omitempty"`
	Type    string  `json:"type" binding:"required,oneof=deposit withdraw"`
}

// RegisterRoutes wires transaction-related routes
func RegisterRoutes(r *gin.Engine) {
	r.POST("/transactions", create)
}

// create handles POST /transactions
func create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := CreateInput{
		Balance: req.Balance,
		From:    req.From,
		To:      req.To,
		Type:    req.Type,
	}

	trx, err := Create(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, trx)
}
