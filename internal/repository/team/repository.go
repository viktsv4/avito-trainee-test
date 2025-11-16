package team

import (
	"database/sql"
	"fmt"
	"pr_service/internal/domain"
	"sync"
)


type PostgresTeamRepository struct {
	db *sql.DB
	mu sync.RWMutex
}

func NewPostgresTeamRepository(db *sql.DB) TeamRepository {
	return &PostgresTeamRepository{db: db}
}

func (r *PostgresTeamRepository) CreateTeam(team *domain.Team) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Println(team)

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		"INSERT INTO teams (team_name) VALUES ($1) ON CONFLICT (team_name) DO NOTHING",
		team.TeamName,
	)
	if err != nil {
		return fmt.Errorf("failed to create team: %w", err)
	}

	for _, member := range team.Members {
		_, err = tx.Exec(
			`INSERT INTO users (user_id, username, team_name, is_active) 
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (user_id) DO UPDATE SET 
			 username = EXCLUDED.username, 
			 team_name = EXCLUDED.team_name, 
			 is_active = EXCLUDED.is_active`,
			member.UserID, member.Username, member.TeamName, member.IsActive,
		)
		if err != nil {
			return fmt.Errorf("failed to create user %s: %w", member.UserID, err)
		}
	}

	return tx.Commit()
}

func (r *PostgresTeamRepository) GetTeam(teamName string) (*domain.Team, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var team domain.Team
	team.TeamName = teamName

	rows, err := r.db.Query(
		"SELECT user_id, username, team_name, is_active FROM users WHERE team_name = $1",
		teamName,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var member domain.User
		if err := rows.Scan(&member.UserID, &member.Username, &member.TeamName, &member.IsActive); err != nil {
			return nil, err
		}
		member.TeamName = teamName
		team.Members = append(team.Members, member)
	}

	if len(team.Members) == 0 {
		return nil, nil
	}

	return &team, nil
}

func (r *PostgresTeamRepository) GetTeamMembers(teamName string) ([]domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	team, err := r.GetTeam(teamName)
	if err != nil || team == nil {
		return nil, err
	}
	return team.Members, nil
}
func (r *PostgresTeamRepository) GetAvailableTeamMembers(teamName string) ([]domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	rows, err := r.db.Query(
		"SELECT user_id, username, is_active FROM users WHERE team_name = $1 AND is_active = true",
		teamName,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var activeMembers []domain.User
	for rows.Next() {
		var member domain.User
		if err := rows.Scan(&member.UserID, &member.Username, &member.IsActive); err != nil {
			return nil, err
		}
		member.TeamName = teamName
		activeMembers = append(activeMembers, member)
	}
	if len(activeMembers) == 0 {
		return nil, nil
	}

	return activeMembers, nil
}