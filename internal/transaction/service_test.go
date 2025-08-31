package transaction

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCreate_InsufficientBalance_ReturnsError ensures a sender cannot transfer/withdraw
// more than their available balance. This is a TDD-style test and will fail until
// Create enforces balance checks per sender.
func TestCreate_InsufficientBalance_ReturnsError(t *testing.T) {
	// reset in-memory store
	transactions = make([]Transaction, 0)

	// seed: Alice has 100 via a deposit
	_, err := Create(CreateInput{
		Balance: 100,
		To:      "alice",
		Type:    "deposit",
	})
	require.NoError(t, err, "seed deposit failed")

	// attempt to transfer/withdraw 150 from Alice to Bob -> expect error
	_, err = Create(CreateInput{
		Balance: 150,
		From:    "alice",
		To:      "bob",
		Type:    "withdraw",
	})
	require.Error(t, err, "expected error due to insufficient balance")
}

func TestCreate_BalanceCalculation_Correct(t *testing.T) {
	// reset in-memory store
	transactions = make([]Transaction, 0)

	// deposit 200 to Alice
	_, err := Create(CreateInput{
		Balance: 200,
		To:      "alice",
		Type:    "deposit",
	})
	require.NoError(t, err)

	// withdraw 50 from Alice to Bob
	_, err = Create(CreateInput{
		Balance: 50,
		From:    "alice",
		To:      "bob",
		Type:    "withdraw",
	})
	require.NoError(t, err)

	// deposit 20 to Bob
	_, err = Create(CreateInput{
		Balance: 20,
		To:      "bob",
		Type:    "deposit",
	})
	require.NoError(t, err)

	// balances should be: Alice 150, Bob 20
	require.Equal(t, 150.0, calculateBalanceOf("alice"))
	require.Equal(t, 20.0, calculateBalanceOf("bob"))

	// and total transactions recorded should be 3
	require.Len(t, transactions, 3)
}
