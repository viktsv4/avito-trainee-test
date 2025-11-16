package handlers

import (
	"encoding/json"
	"net/http"
	"pr_service/internal/dto"
	"strings"
	"time"
)

type PRService interface {

	GetPR(prID string) (*dto.PullRequest, error)
	UpdatePR(pr dto.PullRequest) error
	GetPRsByReviewer(reviewerID string) ([]dto.PullRequest, error)
	CreatePRWithAutoReviewers(pr dto.PullRequestCreateRequest) (*dto.PullRequest, error)
	ReassignReviewer(prID, oldReviewerID string) (*dto.PullRequest, string, error)
}
type PRHandler struct {
	prService PRService
}

func NewPRHandler(prService PRService) *PRHandler {
	return &PRHandler{
		prService: prService,
	}
}

func (h *PRHandler) CreatePRWithAutoReviewers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req dto.PullRequestCreateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	pr, err := h.prService.CreatePRWithAutoReviewers(req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		
		if strings.Contains(err.Error(), "duplicate key") {
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": map[string]string{
					"code":    "PR_EXISTS",
					"message": "PR id already exists",
				},
			})
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"pr": pr})
}

func (h *PRHandler) MergePR(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PullRequestID string `json:"pull_request_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	pr, err := h.prService.GetPR(req.PullRequestID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if pr == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]interface{}{
				"code":    "NOT_FOUND",
				"message": "resource not found",
			},
		})
		return
	}


	pr.Status = "MERGED"
	pr.MergedAt = time.Now().Format(time.RFC3339)

	if err := h.prService.UpdatePR(*pr); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pr": pr,
	})
}
func (h *PRHandler) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PullRequestID string `json:"pull_request_id"`
		OldReviewerID string `json:"old_reviewer_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	pr, newReviewer, err := h.prService.ReassignReviewer(req.PullRequestID, req.OldReviewerID)
	if err != nil {
		switch err.Error() {
		case "PR not found", "user not found":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": map[string]interface{}{
					"code":    "NOT_FOUND",
					"message": "resource not found",
				},
			})
		case "cannot reassign on merged PR":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": map[string]interface{}{
					"code":    "PR_MERGED",
					"message": "cannot reassign on merged PR",
				},
			})
		case "reviewer is not assigned to this PR":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": map[string]interface{}{
					"code":    "NOT_ASSIGNED",
					"message": "reviewer is not assigned to this PR",
				},
			})
		case "no active replacement candidate in team":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": map[string]interface{}{
					"code":    "NO_CANDIDATE",
					"message": "no active replacement candidate in team",
				},
			})
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pr":         pr,
		"replaced_by": newReviewer,
	})
}