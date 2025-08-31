//go:build integration
// +build integration

package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type userCreateReq struct {
	Name    string  `json:"name"`
	Balance float64 `json:"balance"`
}

type userResp struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	Balance float64 `json:"balance"`
}

func TestCreateUser_Success(t *testing.T) {
	req := userCreateReq{Name: "Alice", Balance: 100}

	resp, body, err := doJSON(http.MethodPost, "/users", req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode, "unexpected status. body=%s", string(body))

	var got userResp
	err = json.Unmarshal(body, &got)
	require.NoError(t, err, "failed to unmarshal response: body=%s", string(body))

	assert.Greater(t, got.ID, int64(0), "id should be > 0")
	assert.Equal(t, req.Name, got.Name)
	assert.Equal(t, req.Balance, got.Balance)
}
