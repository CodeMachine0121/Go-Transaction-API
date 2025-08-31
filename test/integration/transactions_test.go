//go:build integration
// +build integration

package integration

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	depositReq struct {
		Balance float64 `json:"balance"`
		ToID    int64   `json:"toId"`
	}
	withdrawReq struct {
		Balance float64 `json:"balance"`
		FromID  int64   `json:"fromId"`
	}
	transferReq struct {
		Balance float64 `json:"balance"`
		FromID  int64   `json:"fromId"`
		ToID    int64   `json:"toId"`
	}
	trxResp struct {
		ID        int64     `json:"id"`
		Balance   float64   `json:"balance"`
		FromID    int64     `json:"fromId"`
		ToID      int64     `json:"toId"`
		CreatedOn time.Time `json:"createdOn"`
		Type      string    `json:"type"`
	}
)

func createUser(t *testing.T, name string, balance float64) userResp {
	t.Helper()
	resp, body, err := doJSON(http.MethodPost, "/users", userCreateReq{Name: name, Balance: balance})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode, "body=%s", string(body))
	var u userResp
	require.NoError(t, json.Unmarshal(body, &u))
	require.Greater(t, u.ID, int64(0))
	return u
}

func TestDeposit_Success(t *testing.T) {
	user := createUser(t, "Bob", 1)

	resp, body, err := doJSON(http.MethodPost, "/transactions/deposit", depositReq{Balance: 150, ToID: user.ID})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode, "body=%s", string(body))

	var got trxResp
	require.NoError(t, json.Unmarshal(body, &got))
	assert.Greater(t, got.ID, int64(0))
	assert.Equal(t, float64(150), got.Balance)
	assert.Equal(t, user.ID, got.ToID)
	assert.Equal(t, "deposit", got.Type)
	assert.False(t, got.CreatedOn.IsZero())
}

func TestWithdraw_Success(t *testing.T) {
	user := createUser(t, "Carol", 1)
	// Fund the account first
	_, _, err := doJSON(http.MethodPost, "/transactions/deposit", depositReq{Balance: 80, ToID: user.ID})
	require.NoError(t, err)

	resp, body, err := doJSON(http.MethodPost, "/transactions/withdraw", withdrawReq{Balance: 30, FromID: user.ID})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode, "body=%s", string(body))

	var got trxResp
	require.NoError(t, json.Unmarshal(body, &got))
	assert.Greater(t, got.ID, int64(0))
	assert.Equal(t, float64(30), got.Balance)
	assert.Equal(t, user.ID, got.FromID)
	assert.Equal(t, "withdraw", got.Type)
	assert.False(t, got.CreatedOn.IsZero())
}

func TestTransfer_Success(t *testing.T) {
	sender := createUser(t, "Dave", 1)
	receiver := createUser(t, "Eve", 1)
	// Fund sender first
	_, _, err := doJSON(http.MethodPost, "/transactions/deposit", depositReq{Balance: 200, ToID: sender.ID})
	require.NoError(t, err)

	resp, body, err := doJSON(http.MethodPost, "/transactions/transfer", transferReq{Balance: 60, FromID: sender.ID, ToID: receiver.ID})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode, "body=%s", string(body))

	var got trxResp
	require.NoError(t, json.Unmarshal(body, &got))
	assert.Greater(t, got.ID, int64(0))
	assert.Equal(t, float64(60), got.Balance)
	assert.Equal(t, sender.ID, got.FromID)
	assert.Equal(t, receiver.ID, got.ToID)
	assert.Equal(t, "transfer", got.Type)
	assert.False(t, got.CreatedOn.IsZero())
}
