package pr

import "pr_service/internal/domain"

type PRRepository interface {
	CreatePR(pr *domain.PullRequest) error
	GetPR(prID string) (*domain.PullRequest, error)
	UpdatePR(pr *domain.PullRequest) error
	GetPRsByReviewer(reviewerID string) ([]domain.PullRequest, error)
}
