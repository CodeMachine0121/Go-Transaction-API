package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Transaction represents a money movement between parties
type Transaction struct {
	Balance   float64   `json:"balance"`
	From      string    `json:"from,omitempty"`
	To        string    `json:"to,omitempty"`
	CreatedOn time.Time `json:"createdOn"`
	Type      string    `json:"type"`
}

// TransactionCreateRequest is the payload for creating a transaction
// Note: CreatedOn is set by the server.
type TransactionCreateRequest struct {
	Balance float64 `json:"balance" binding:"required,gt=0"`
	From    string  `json:"from,omitempty"`
	To      string  `json:"to,omitempty"`
	Type    string  `json:"type" binding:"required,oneof=deposit withdraw"`
}

// simple in-memory transaction store
var transactions = make([]Transaction, 0)

// registerTransactionRoutes wires transaction-related routes
func registerTransactionRoutes(r *gin.Engine) {
	r.POST("/transactions", createTransaction)
}

// createTransaction handles POST /transactions
func createTransaction(c *gin.Context) {
	var req TransactionCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Build the Transaction with server-side CreatedOn
	trx := Transaction{
		Balance:   req.Balance,
		From:      req.From,
		To:        req.To,
		CreatedOn: time.Now().UTC(),
		Type:      req.Type,
	}

	transactions = append(transactions, trx)
	c.JSON(http.StatusCreated, trx)
}
