package team

import "pr_service/internal/domain"

type TeamRepository interface {
	CreateTeam(team *domain.Team) error
	GetTeam(teamName string) (*domain.Team, error)
	GetTeamMembers(teamName string) ([]domain.User, error)
	GetAvailableTeamMembers(teamName string) ([]domain.User, error)

}
