package user

import (
	"net/http"

	dto "go-test-gin/internal/user/model/dto"
	viewmodel "go-test-gin/internal/user/model/viewmodel"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes wires user-related routes to the router
func RegisterRoutes(r *gin.Engine) {
	r.POST("/users", create)
}

// create handles POST /users
func create(c *gin.Context) {
	var payload viewmodel.CreateUserRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userService := CreateUserService()

	input := dto.CreateInput{Name: payload.Name, Balance: payload.Balance}
	u, err := userService.Create(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp := viewmodel.UserResponse{ID: u.ID, Name: u.Name, Balance: u.Balance}
	c.JSON(http.StatusCreated, resp)
}
