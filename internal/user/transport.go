package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// createRequest represents the HTTP payload for creating a user
type createRequest struct {
	Name    string  `json:"name" binding:"required"`
	Balance float64 `json:"balance" binding:"required"`
}

// RegisterRoutes wires user-related routes to the router
func RegisterRoutes(r *gin.Engine) {
	r.POST("/users", create)
}

// create handles POST /users
func create(c *gin.Context) {
	var payload createRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userService := CreateUserService()

	input := CreateInput(payload)

	u, err := userService.Create(input)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, u)
}
