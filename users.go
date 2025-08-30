package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// User represents a user payload and storage model
type User struct {
	Name    string  `json:"name" binding:"required"`
	Balance float64 `json:"balance" binding:"required"`
}

// simple in-memory storage; replace with a database in real apps
var users = make([]User, 0)

// registerUserRoutes wires user-related routes to the router
func registerUserRoutes(r *gin.Engine) {
	r.POST("/users", createUser)
}

// createUser handles POST /users
func createUser(c *gin.Context) {
	var payload User
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	users = append(users, payload)
	c.JSON(http.StatusCreated, payload)
}
