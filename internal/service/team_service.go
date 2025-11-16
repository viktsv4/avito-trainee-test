package service

import (
	"pr_service/internal/domain"
	"pr_service/internal/dto"
)

type TeamRepository interface {
	CreateTeam(team *domain.Team) error
	GetTeam(teamName string) (*domain.Team, error)
	GetAvailableTeamMembers(teamName string) ([]domain.User, error)
}
type ServiceError struct {
	Code    string
	Message string
}

func (e *ServiceError) Error() string {
	return e.Code + ": " + e.Message
}
type teamService struct {
	teamRepo TeamRepository
}

func NewTeamService(teamRepo TeamRepository) *teamService {
	return &teamService{
		teamRepo: teamRepo,
	}
}
func (s *teamService) CreateTeam(teamDTO dto.Team) (*dto.Team, error) {
	existingTeam, err := s.teamRepo.GetTeam(teamDTO.TeamName)
	if err != nil {
		return nil, err
	}
	if existingTeam != nil {

		return nil, &ServiceError{
			Code:    "TEAM_EXISTS",
			Message: "team_name already exists",
		}
	}

	team := &domain.Team{
		TeamName: teamDTO.TeamName,
		Members:  []domain.User{},
	}

	for i := range teamDTO.Members {
		teamDTO.Members[i].TeamName = teamDTO.TeamName
		
		team.Members = append(team.Members, domain.User{
			UserID:   teamDTO.Members[i].UserID,
			Username: teamDTO.Members[i].Username,
			TeamName: teamDTO.TeamName,
			IsActive: teamDTO.Members[i].IsActive,
		})
	}

	err = s.teamRepo.CreateTeam(team)
	if err != nil {
		return nil, err
	}

	return &teamDTO, nil
}

func (s *teamService) GetTeam(teamName string) (*dto.Team, error) {
	team, err := s.teamRepo.GetTeam(teamName)
	if err != nil {
		return nil, err
	}
	if team == nil {
		return nil, nil
	}

	members := []dto.User{}
	for _, user := range team.Members {
		members = append(members, dto.User{
			UserID:   user.UserID,
			Username: user.Username,
			TeamName: user.TeamName,
			IsActive: user.IsActive,
		})
	}

	return &dto.Team{
		TeamName: team.TeamName,
		Members:  members,
	}, nil
}


func (s *teamService) GetAvailableTeamMembers(teamName string) ([]dto.User, error) {
	members, err := s.teamRepo.GetAvailableTeamMembers(teamName)
	if err != nil {
		return nil, err
	}

	userDTOs := []dto.User{}
	for _, user := range members {
		userDTOs = append(userDTOs, dto.User{
			UserID:   user.UserID,
			Username: user.Username,
			TeamName: user.TeamName,
			IsActive: user.IsActive,
		})
	}

	return userDTOs, nil
}
