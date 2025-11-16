package pr

import (
	"database/sql"
	"encoding/json"
	"pr_service/internal/domain"
	"sync"
)

type PostgresPRRepository struct {
	db *sql.DB
	mu sync.RWMutex
}

func NewPostgresPRRepository(db *sql.DB) PRRepository {
	return &PostgresPRRepository{db: db}
}

func (r *PostgresPRRepository) CreatePR(pr *domain.PullRequest) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	reviewersJSON, err := json.Marshal(pr.AssignedReviewers)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(
		`INSERT INTO pull_requests 
		 (pull_request_id, pull_request_name, author_id, status, assigned_reviewers, merged_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		pr.PullRequestID, pr.PullRequestName, pr.AuthorID, pr.Status, reviewersJSON, pr.MergedAt,
	)
	return err
}

func (r *PostgresPRRepository) GetPR(prID string) (*domain.PullRequest, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var pr domain.PullRequest
	var reviewersJSON []byte
	var mergedAt sql.NullTime

	err := r.db.QueryRow(
		`SELECT pull_request_id, pull_request_name, author_id, status, 
		 assigned_reviewers, merged_at
		 FROM pull_requests WHERE pull_request_id = $1`,
		prID,
	).Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status,
		&reviewersJSON, &mergedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(reviewersJSON, &pr.AssignedReviewers); err != nil {
		return nil, err
	}

	if mergedAt.Valid {
		pr.MergedAt = &mergedAt.Time
	}

	return &pr, nil
}

func (r *PostgresPRRepository) UpdatePR(pr *domain.PullRequest) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	reviewersJSON, err := json.Marshal(pr.AssignedReviewers)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(
		`UPDATE pull_requests SET 
		 pull_request_name = $1, author_id = $2, status = $3, 
		 assigned_reviewers = $4, merged_at = $5
		 WHERE pull_request_id = $6`,
		pr.PullRequestName, pr.AuthorID, pr.Status, reviewersJSON, pr.MergedAt, pr.PullRequestID,
	)
	return err
}

func (r *PostgresPRRepository) GetPRsByReviewer(reviewerID string) ([]domain.PullRequest, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()


	rows, err := r.db.Query(
		`SELECT pull_request_id, pull_request_name, author_id, status, 
		 assigned_reviewers, merged_at
		 FROM pull_requests`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []domain.PullRequest
	for rows.Next() {
		var pr domain.PullRequest
		var reviewersJSON []byte
		var mergedAt sql.NullTime

		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status,
			&reviewersJSON, &mergedAt); err != nil {
			return nil, err
		}

		if err := json.Unmarshal(reviewersJSON, &pr.AssignedReviewers); err != nil {
			return nil, err
		}

		if mergedAt.Valid {
			pr.MergedAt = &mergedAt.Time
		}

		for _, reviewer := range pr.AssignedReviewers {
			if reviewer == reviewerID {
				prs = append(prs, pr)
				break
			}
		}
	}

	return prs, nil
}
