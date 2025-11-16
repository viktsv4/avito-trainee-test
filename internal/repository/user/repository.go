package user

import (
	"database/sql"
	"pr_service/internal/domain"
	"sync"
)

type PostgresUserRepository struct {
	db *sql.DB
	mu sync.RWMutex
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}


func (r *PostgresUserRepository) GetUser(userID string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var user domain.User
	err := r.db.QueryRow(
		"SELECT user_id, username, team_name, is_active FROM users WHERE user_id = $1",
		userID,
	).Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}
func (r *PostgresUserRepository) UpdateUser(user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, err := r.db.Exec(
		"UPDATE users SET username = $1, team_name = $2, is_active = $3 WHERE user_id = $4",
		user.Username, user.TeamName, user.IsActive, user.UserID,
	)
	return err
}

