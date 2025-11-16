package domain
import "time"

type User struct {
	UserID   string
	Username string
	TeamName string
	IsActive bool
}

type Team struct {
	TeamName string
	Members  []User
}

type PRStatus string

const (
	PRStatusOpen   PRStatus = "OPEN"
	PRStatusMerged PRStatus = "MERGED"
)

type PullRequest struct {
	PullRequestID     string
	PullRequestName   string
	AuthorID          string
	Status            PRStatus
	AssignedReviewers []string
	MergedAt *time.Time
}
