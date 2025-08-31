package user

import (
	"errors"

	domain "go-test-gin/internal/user/model/domain"
	dto "go-test-gin/internal/user/model/dto"
)

// simple in-memory storage; replace with a repository/DB in real apps
var users = make([]domain.User, 0)
var nextUserID int64 = 1

// Service defines behavior for user domain operations
type IUserService interface {
	Create(input dto.CreateInput) (domain.User, error)
	GetByID(id int64) (domain.User, error)
}
type UserService struct{}

func (UserService) Create(input dto.CreateInput) (domain.User, error) {
	if input.Name == "" {
		return domain.User{}, errors.New("name is required")
	}
	u := domain.User{
		ID:      nextUserID,
		Name:    input.Name,
		Balance: input.Balance,
	}
	nextUserID++
	users = append(users, u)
	return u, nil
}

func (UserService) GetByID(id int64) (domain.User, error) {
	if id <= 0 {
		return domain.User{}, errors.New("invalid id")
	}
	for _, u := range users {
		if u.ID == id {
			return u, nil
		}
	}
	return domain.User{}, errors.New("user not found")
}

func CreateUserService() IUserService {
	return &UserService{}
}
