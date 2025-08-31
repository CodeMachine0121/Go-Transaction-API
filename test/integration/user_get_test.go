//go:build integration
// +build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUser_Success(t *testing.T) {
	// Arrange: create a user first
	req := userCreateReq{Name: "Frank", Balance: 42}
	resp, body, err := doJSON(http.MethodPost, "/users", req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode, "body=%s", string(body))

	var created userResp
	require.NoError(t, json.Unmarshal(body, &created))
	require.Greater(t, created.ID, int64(0))

	// Act: fetch the user by ID
	resp, body, err = doJSON(http.MethodGet, fmt.Sprintf("/users/%d", created.ID), nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, "body=%s", string(body))

	var got userResp
	require.NoError(t, json.Unmarshal(body, &got))

	// Assert
	assert.Equal(t, created.ID, got.ID)
	assert.Equal(t, req.Name, got.Name)
	assert.Equal(t, req.Balance, got.Balance)
}

func TestGetUser_NotFound(t *testing.T) {
	resp, body, err := doJSON(http.MethodGet, "/users/999999", nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, resp.StatusCode, "body=%s", string(body))
}

func TestGetUser_InvalidID(t *testing.T) {
	resp, body, err := doJSON(http.MethodGet, "/users/abc", nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, "body=%s", string(body))
}
