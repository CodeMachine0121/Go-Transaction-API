package transaction

import (
	"net/http"

	domain "go-test-gin/internal/transaction/model/domain"
	dto "go-test-gin/internal/transaction/model/dto"
	viewmodel "go-test-gin/internal/transaction/model/viewmodel"

	"github.com/gin-gonic/gin"
)

var transactionService ITransactionService = NewTransactionService()

// RegisterRoutes wires transaction-related routes
func RegisterRoutes(r *gin.Engine) {
	r.POST("/transactions/deposit", deposit)
	r.POST("/transactions/withdraw", withdraw)
	r.POST("/transactions/transfer", transfer)
}

func toViewModel(t domain.Transaction) viewmodel.TransactionResponse {
	return viewmodel.TransactionResponse{
		ID:        t.ID,
		Balance:   t.Balance,
		FromID:    t.FromID,
		ToID:      t.ToID,
		CreatedOn: t.CreatedOn,
		Type:      t.Type,
	}
}

func deposit(c *gin.Context) {
	var req viewmodel.DepositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trx, err := transactionService.Create(dto.CreateInput{
		Balance: req.Balance,
		ToID:    req.ToID,
		Type:    "deposit",
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, toViewModel(trx))
}

func withdraw(c *gin.Context) {
	var req viewmodel.WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trx, err := transactionService.Create(dto.CreateInput{
		Balance: req.Balance,
		FromID:  req.FromID,
		Type:    "withdraw",
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, toViewModel(trx))
}

func transfer(c *gin.Context) {
	var req viewmodel.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trx, err := transactionService.Create(dto.CreateInput{
		Balance: req.Balance,
		FromID:  req.FromID,
		ToID:    req.ToID,
		Type:    "transfer",
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, toViewModel(trx))
}
