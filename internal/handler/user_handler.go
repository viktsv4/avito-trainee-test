package handlers

import (
	"encoding/json"
	"net/http"
	"pr_service/internal/dto"
)

type UserService interface {
	UpdateUser(user dto.User) error
	GetUser(userID string) (*dto.User, error)
	SetUserActive(userID string, isActive bool) (*dto.User, error)
}
type UserHandler struct {
	userService UserService
	 prService PRService
}

func NewUserHandler(userService UserService, prService PRService) *UserHandler {
    return &UserHandler{
        userService: userService,
        prService:   prService, 
    }
}


func (h *UserHandler) SetUserActive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		UserID   string `json:"user_id"`
		IsActive bool   `json:"is_active"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	user, err := h.userService.SetUserActive(req.UserID, req.IsActive)
	if err != nil {
		if err.Error() == "user not found" {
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
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"user": user})
}
func (h *UserHandler) GetUserReviews(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

	prs, err := h.prService.GetPRsByReviewer(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	shortPRs := []map[string]interface{}{}
	for _, pr := range prs {
		shortPRs = append(shortPRs, map[string]interface{}{
			"pull_request_id":   pr.PullRequestID,
			"pull_request_name": pr.PullRequestName,
			"author_id":         pr.AuthorID,
			"status":            pr.Status,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":       userID,
		"pull_requests": shortPRs,
	})
}