//go:build integration
// +build integration

package integration

import (
	"net/http/httptest"
	"os"
	"testing"

	"go-test-gin/internal/httpserver"

	"github.com/gin-gonic/gin"
)

// Server is the in-process HTTP server used by integration tests.
var Server *httptest.Server

// BaseURL is the base URL of the in-process server.
var BaseURL string

// TestMain sets up and tears down the in-process HTTP server for integration tests.
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)

	r := httpserver.SetupRouter()
	Server = httptest.NewServer(r)
	BaseURL = Server.URL

	code := m.Run()

	Server.Close()
	os.Exit(code)
}
