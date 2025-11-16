package migrations

import (
	"database/sql"
)

func RunMigrations(db *sql.DB) error {
	migrationSQL := `
	CREATE TABLE IF NOT EXISTS teams (
		team_name VARCHAR(100) PRIMARY KEY,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS users (
		user_id VARCHAR(255) PRIMARY KEY,
		username VARCHAR(100) NOT NULL,
		team_name VARCHAR(100) NOT NULL REFERENCES teams(team_name) ON DELETE CASCADE,
		is_active BOOLEAN DEFAULT TRUE,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS pull_requests (
		pull_request_id VARCHAR(100) PRIMARY KEY,
		pull_request_name VARCHAR(200) NOT NULL,
		author_id VARCHAR(255) NOT NULL REFERENCES users(user_id),
		status VARCHAR(20) NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN', 'MERGED')),
		assigned_reviewers JSONB NOT NULL DEFAULT '[]',
		merged_at TIMESTAMP WITH TIME ZONE
	);
	`

	_, err := db.Exec(migrationSQL)
	return err
}