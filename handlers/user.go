package handlers

import (
	"avito/api"
	"encoding/json"
	"net/http"
	"slices"
)

// Установить флаг активности пользователя
// (POST /users/setIsActive)
func (s Server) PostUsersSetIsActive(w http.ResponseWriter, r *http.Request) {
	var request api.PostUsersSetIsActiveJSONBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	user, exists := s.users[request.UserId]
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(api.ErrorResponse{
			Error: struct {
				Code    api.ErrorResponseErrorCode `json:"code"`
				Message string                     `json:"message"`
			}{
				Code:    api.NOTFOUND,
				Message: "user not found",
			},
		})
		return
	}

	user.IsActive = request.IsActive
	s.users[request.UserId] = user

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user": user,
	})
}

// Получить PR'ы, где пользователь назначен ревьювером
// (GET /users/getReview)
func (s *Server) GetUsersGetReview(w http.ResponseWriter, r *http.Request, params api.GetUsersGetReviewParams) {
	if _, exists := s.users[params.UserId]; !exists {
		WriteError(w, http.StatusNotFound, api.NOTFOUND, "user not found")
		return
	}

	userPRs := []api.PullRequestShort{}
	for _, pr := range s.prs {
		if slices.Contains(pr.AssignedReviewers, params.UserId) &&
			pr.Status == api.PullRequestStatusOPEN {
			userPRs = append(userPRs, api.PullRequestShort{
				PullRequestId:   pr.PullRequestId,
				PullRequestName: pr.PullRequestName,
				AuthorId:        pr.AuthorId,
				Status:          api.PullRequestShortStatus(pr.Status),
			})
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":       params.UserId,
		"pull_requests": userPRs,
	})
}
