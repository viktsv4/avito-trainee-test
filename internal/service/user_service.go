package service

import (
	"fmt"
	"pr_service/internal/domain"
	"pr_service/internal/dto"
)

type UserRepository interface {
	UpdateUser(user *domain.User) error
	GetUser(userID string) (*domain.User, error)
	
}

type userService struct {
	userRepo UserRepository
}

func NewUserService(userRepo UserRepository) *userService {
	return &userService{
		userRepo: userRepo,
	}
}


func (s *userService) UpdateUser(userDTO dto.User) error {
	user := &domain.User{
		UserID:   userDTO.UserID,
		Username: userDTO.Username,
		TeamName: userDTO.TeamName,
		IsActive: userDTO.IsActive,
	}
	return s.userRepo.UpdateUser(user)
}

func (s *userService) GetUser(userID string) (*dto.User, error) {
	user, err := s.userRepo.GetUser(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, nil
	}

	return &dto.User{
		UserID:   user.UserID,
		Username: user.Username,
		TeamName: user.TeamName,
		IsActive: user.IsActive,
	}, nil
}

func (s *userService) SetUserActive(userID string, isActive bool) (*dto.User, error) {
	user, err := s.userRepo.GetUser(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	user.IsActive = isActive
	if err := s.userRepo.UpdateUser(user); err != nil {
		return nil, err
	}

	return &dto.User{
		UserID:   user.UserID,
		Username: user.Username,
		TeamName: user.TeamName,
		IsActive: user.IsActive,
	}, nil
}

