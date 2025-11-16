package handlers

import (
	"net/http"
)

func NewRouter(
	teamHandler *TeamHandler,
	userHandler *UserHandler,
	prHandler *PRHandler,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/team/add", teamHandler.CreateTeam)
	mux.HandleFunc("/team/get", teamHandler.GetTeam)
	
	mux.HandleFunc("/users/setIsActive", userHandler.SetUserActive) 
	mux.HandleFunc("/users/getReview", userHandler.GetUserReviews)

	mux.HandleFunc("/pullRequest/create", prHandler.CreatePRWithAutoReviewers)
	mux.HandleFunc("/pullRequest/merge", prHandler.MergePR)
	mux.HandleFunc("/pullRequest/reassign", prHandler.ReassignReviewer)

	return mux
}
