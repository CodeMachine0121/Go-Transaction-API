package user

import (
	"net/http"
	"strconv"

	dto "go-test-gin/internal/user/model/dto"
	viewmodel "go-test-gin/internal/user/model/viewmodel"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes wires user-related routes to the router
func RegisterRoutes(r *gin.Engine) {
	r.POST("/users", create)
	r.GET("/users/:id", getByID)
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

// getByID handles GET /users/:id
func getByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	userService := CreateUserService()
	u, err := userService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	resp := viewmodel.UserResponse{ID: u.ID, Name: u.Name, Balance: u.Balance}
	c.JSON(http.StatusOK, resp)
}
