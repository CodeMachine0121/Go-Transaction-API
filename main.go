package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// setupRouter builds and returns the Gin engine; kept separate for testing.
func setupRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "hello world",
		})
	})

	// register user-related routes from users.go
	registerUserRoutes(r)
	// register transaction-related routes from transactions.go
	registerTransactionRoutes(r)

	return r
}

func main() {
	r := setupRouter()
	// Default Run listens on :8080
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
