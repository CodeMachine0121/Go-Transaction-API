package transaction

import (
	"testing"

	"go-test-gin/internal/transaction/model/domain"
	dto "go-test-gin/internal/transaction/model/dto"

	"github.com/stretchr/testify/require"
)

// TestCreate_InsufficientBalance_ReturnsError ensures a sender cannot transfer/withdraw
// more than their available balance using user IDs.
func TestCreate_InsufficientBalance_ReturnsError(t *testing.T) {
	// reset in-memory store
	transactions = make([]domain.Transaction, 0)
	transactionService := NewTransactionService()

	// seed: user 1 has 100 via a deposit
	_, err := transactionService.Create(dto.CreateInput{
		Balance: 100,
		ToID:    1,
		Type:    "deposit",
	})
	require.NoError(t, err, "seed deposit failed")

	// attempt to withdraw 150 from user 1 -> expect error
	_, err = transactionService.Create(dto.CreateInput{
		Balance: 150,
		FromID:  1,
		Type:    "withdraw",
	})
	require.Error(t, err, "expected error due to insufficient balance")
}

func TestCreate_BalanceCalculation_Correct(t *testing.T) {
	// reset in-memory store
	transactions = make([]domain.Transaction, 0)
	transactionService := NewTransactionService()

	// deposit 200 to user 1
	_, err := transactionService.Create(dto.CreateInput{
		Balance: 200,
		ToID:    1,
		Type:    "deposit",
	})
	require.NoError(t, err)

	// withdraw 50 from user 1
	_, err = transactionService.Create(dto.CreateInput{
		Balance: 50,
		FromID:  1,
		Type:    "withdraw",
	})
	require.NoError(t, err)

	// deposit 20 to user 2
	_, err = transactionService.Create(dto.CreateInput{
		Balance: 20,
		ToID:    2,
		Type:    "deposit",
	})
	require.NoError(t, err)

	// balances should be: user1 150, user2 20
	require.Equal(t, 150.0, transactionService.CalculateBalanceOf(1))
	require.Equal(t, 20.0, transactionService.CalculateBalanceOf(2))

	// and total transactions recorded should be 3
	require.Len(t, transactions, 3)
}

func TestCreate_Transfer_CorrectBalances(t *testing.T) {
	// reset in-memory store
	transactions = make([]domain.Transaction, 0)
	svc := NewTransactionService()

	// user1 deposit 100
	_, err := svc.Create(dto.CreateInput{Balance: 100, ToID: 1, Type: "deposit"})
	require.NoError(t, err)

	// user1 transfer 40 to user2
	_, err = svc.Create(dto.CreateInput{Balance: 40, FromID: 1, ToID: 2, Type: "transfer"})
	require.NoError(t, err)

	// user2 withdraw 10
	_, err = svc.Create(dto.CreateInput{Balance: 10, FromID: 2, Type: "withdraw"})
	require.NoError(t, err)

	// balances: user1 60, user2 30
	require.Equal(t, 60.0, svc.CalculateBalanceOf(1))
	require.Equal(t, 30.0, svc.CalculateBalanceOf(2))

	require.Len(t, transactions, 3)
}
