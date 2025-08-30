package httpserver

import (
	"net/http"

	"go-test-gin/internal/transaction"
	"go-test-gin/internal/user"

	"github.com/gin-gonic/gin"
)

// SetupRouter builds and returns the Gin engine; kept separate for testing.
func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "hello world",
		})
	})

	// register routes from internal packages
	user.RegisterRoutes(r)
	transaction.RegisterRoutes(r)

	return r
}
