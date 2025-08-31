package transaction

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// createRequest is the HTTP payload for creating a transaction
// Note: CreatedOn is set by the server.
type createRequest struct {
	Balance float64 `json:"balance" binding:"required,gt=0"`
	FromID  int64   `json:"fromId,omitempty"`
	ToID    int64   `json:"toId,omitempty"`
	Type    string  `json:"type" binding:"required,oneof=deposit withdraw transfer"`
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
		FromID:  req.FromID,
		ToID:    req.ToID,
		Type:    req.Type,
	}

	trx, err := Create(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, trx)
}
