package service

import (
	"fmt"
	"math/rand"
	"pr_service/internal/domain"
	"pr_service/internal/dto"
	"time"
)

type PRRepository interface {
	CreatePR(pr *domain.PullRequest) error
	GetPR(prID string) (*domain.PullRequest, error)
	UpdatePR(pr *domain.PullRequest) error
	GetPRsByReviewer(reviewerID string) ([]domain.PullRequest, error)
	
}

type prService struct {
	prRepo   PRRepository
	teamRepo TeamRepository
	userRepo UserRepository
	rand     *rand.Rand
}

func NewPRService(prRepo PRRepository, teamRepo TeamRepository, userRepo UserRepository) *prService {
	source := rand.NewSource(time.Now().UnixNano())
	return &prService{
		prRepo:   prRepo,
		teamRepo: teamRepo,
		userRepo: userRepo,
		rand:     rand.New(source),
	}
}

func (s *prService) CreatePR(prDTO dto.PullRequest) error {
	pr := &domain.PullRequest{
		PullRequestID:     prDTO.PullRequestID,
		PullRequestName:   prDTO.PullRequestName,
		AuthorID:          prDTO.AuthorID,
		Status:            domain.PRStatus(prDTO.Status),
		AssignedReviewers: prDTO.AssignedReviewers,
	}
	return s.prRepo.CreatePR(pr)
}

func (s *prService) GetPR(prID string) (*dto.PullRequest, error) {
	pr, err := s.prRepo.GetPR(prID)
	if err != nil {
		return nil, err
	}
	if pr == nil {
		return nil, nil
	}

	return &dto.PullRequest{
		PullRequestID:     pr.PullRequestID,
		PullRequestName:   pr.PullRequestName,
		AuthorID:          pr.AuthorID,
		Status:            string(pr.Status),
		AssignedReviewers: pr.AssignedReviewers,
	}, nil
}

func (s *prService) UpdatePR(prDTO dto.PullRequest) error {
	pr := &domain.PullRequest{
		PullRequestID:     prDTO.PullRequestID,
		PullRequestName:   prDTO.PullRequestName,
		AuthorID:          prDTO.AuthorID,
		Status:            domain.PRStatus(prDTO.Status),
		AssignedReviewers: prDTO.AssignedReviewers,
	}
	return s.prRepo.UpdatePR(pr)
}

func (s *prService) GetPRsByReviewer(reviewerID string) ([]dto.PullRequest, error) {
	prs, err := s.prRepo.GetPRsByReviewer(reviewerID)
	if err != nil {
		return nil, err
	}

	var prDTOs []dto.PullRequest
	for _, pr := range prs {
		prDTOs = append(prDTOs, dto.PullRequest{
			PullRequestID:     pr.PullRequestID,
			PullRequestName:   pr.PullRequestName,
			AuthorID:          pr.AuthorID,
			Status:            string(pr.Status),
			AssignedReviewers: pr.AssignedReviewers,
		})
	}

	return prDTOs, nil
}



func (s *prService) CreatePRWithAutoReviewers(req dto.PullRequestCreateRequest) (*dto.PullRequest, error) {
	author, err := s.userRepo.GetUser(req.AuthorID)
	if err != nil {
		return nil, err
	}
	if author == nil {
		return nil, fmt.Errorf("author not found")
	}

	availableMembers, err := s.teamRepo.GetAvailableTeamMembers(author.TeamName)
	if err != nil {
		return nil, err
	}

	candidates := s.getReviewCandidates(availableMembers, req.AuthorID)
	assignedReviewers := s.selectReviewers(candidates, 2)
	for _, reviewerID := range assignedReviewers {
		reviewer, err := s.userRepo.GetUser(reviewerID)
		if err != nil {
			return nil, err
		}
		if reviewer != nil {
			reviewer.IsActive = false
			if err := s.userRepo.UpdateUser(reviewer); err != nil {
				return nil, fmt.Errorf("failed to set reviewer %s as busy: %w", reviewerID, err)
			}
		}
	}

	pr := &domain.PullRequest{
		PullRequestID: 	req.PullRequestID,
		PullRequestName:   req.PullRequestName,
		AuthorID:          req.AuthorID,
		Status:            domain.PRStatusOpen,
		AssignedReviewers: assignedReviewers,
	}

	err = s.prRepo.CreatePR(pr)
	if err != nil {
		return nil, err
	}

	return &dto.PullRequest{
		PullRequestID:     pr.PullRequestID,
		PullRequestName:   pr.PullRequestName,
		AuthorID:          pr.AuthorID,
		Status:            string(pr.Status),
		AssignedReviewers: pr.AssignedReviewers,
	}, nil
}

func (s *prService) getReviewCandidates(members []domain.User, excludeUserID string) []domain.User {
	candidates := make([]domain.User, 0)
	for _, member := range members {
		if member.UserID != excludeUserID {
			candidates = append(candidates, member)
		}
	}
	return candidates
}

func (s *prService) selectReviewers(candidates []domain.User, max int) []string {
	if len(candidates) == 0 {
		return []string{}
	}

	if len(candidates) <= max {
		max = len(candidates)
	}

	selected := make([]string, max)
	indices := s.rand.Perm(len(candidates))[:max]
	for i, idx := range indices {
		selected[i] = candidates[idx].UserID
	}

	return selected
}
func (s *prService) ReassignReviewer(prID, oldReviewerID string) (*dto.PullRequest, string, error) {
	pr, err := s.GetPR(prID)
	if err != nil {
		return nil, "", err
	}
	if pr == nil {
		return nil, "", fmt.Errorf("PR not found")
	}
	if pr.Status == "MERGED" {
		return nil, "", fmt.Errorf("cannot reassign on merged PR")
	}

	found := false
	for _, reviewer := range pr.AssignedReviewers {
		if reviewer == oldReviewerID {
			found = true
			break
		}
	}
	if !found {
		return nil, "", fmt.Errorf("reviewer is not assigned to this PR")
	}

	oldReviewer, err := s.userRepo.GetUser(oldReviewerID)
	if err != nil {
		return nil, "", err
	}
	if oldReviewer == nil {
		return nil, "", fmt.Errorf("user not found")
	}

	availableMembers, err := s.teamRepo.GetAvailableTeamMembers(oldReviewer.TeamName)
	if err != nil {
		return nil, "", err
	}

	var newReviewer string
	for _, member := range availableMembers {
		if member.UserID != pr.AuthorID && member.UserID != oldReviewerID {
			newReviewer = member.UserID
			break
		}
	}

	if newReviewer == "" {
		return nil, "", fmt.Errorf("no active replacement candidate in team")
	}

	newReviewers := make([]string, len(pr.AssignedReviewers))
	for i, reviewer := range pr.AssignedReviewers {
		if reviewer == oldReviewerID {
			newReviewers[i] = newReviewer
		} else {
			newReviewers[i] = reviewer
		}
	}
	updatedPR := dto.PullRequest{
		PullRequestID:    pr.PullRequestID,
		PullRequestName:  pr.PullRequestName,
		AuthorID:         pr.AuthorID,
		Status:           pr.Status,
		AssignedReviewers: newReviewers,
		MergedAt:         pr.MergedAt,
	}

	if err := s.UpdatePR(updatedPR); err != nil {
		return nil, "", err
	}

	return &updatedPR, newReviewer, nil
}