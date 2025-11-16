package user

import "pr_service/internal/domain"

type UserRepository interface {
	UpdateUser(user *domain.User) error
	GetUser(userID int) (*domain.User, error)

}
