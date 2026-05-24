package handlers

import (
	"avito/api"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"slices"
	"time"
)

// Создать PR и автоматически назначить до 2 ревьюверов из команды автора
// (POST /pullRequest/create)
func (s Server) PostPullRequestCreate(w http.ResponseWriter, r *http.Request) {
	var request api.PostPullRequestCreateJSONBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if _, exists := s.prs[request.PullRequestId]; exists {
		WriteError(w, http.StatusConflict, api.PREXISTS,
			"PR id already exists")
		return
	}

	author, authorExists := s.users[request.AuthorId]
	if !authorExists || !author.IsActive {
		WriteError(w, http.StatusNotFound, api.NOTFOUND,
			"author not found")
		return
	}

	team, exists := s.teams[author.TeamName]
	if !exists {
		WriteError(w, http.StatusNotFound, api.NOTFOUND,
			"team not found")
		return
	}

	reviewers := s.selectReviewers(team, request.AuthorId)

	pr := api.PullRequest{
		PullRequestId:     request.PullRequestId,
		PullRequestName:   request.PullRequestName,
		AuthorId:          request.AuthorId,
		CreatedAt:         func(t time.Time) *time.Time { return &t }(time.Now()),
		AssignedReviewers: reviewers,
		Status:            api.PullRequestStatusOPEN,
	}
	s.prs[request.PullRequestId] = pr

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pr": pr,
	})
}

func (s *Server) selectReviewers(team api.Team, authorId string) []string {
	reviewers := []string{}

	for _, member := range team.Members {
		if !member.IsActive || member.UserId == authorId {
			continue
		}

		reviewers = append(reviewers, member.UserId)
	}

	rand.Shuffle(len(reviewers), func(i, j int) {
		reviewers[i], reviewers[j] = reviewers[j], reviewers[i]
	})
	if len(reviewers) > 2 {
		reviewers = reviewers[:2]
	}

	return reviewers
}

// Пометить PR как MERGED (идемпотентная операция)
// (POST /pullRequest/merge)
func (s Server) PostPullRequestMerge(w http.ResponseWriter, r *http.Request) {
	var request api.PostPullRequestMergeJSONBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	pr, exists := s.prs[request.PullRequestId]
	if !exists {
		WriteError(w, http.StatusNotFound, api.NOTFOUND,
			"PR not found")
		return
	}

	if pr.Status == api.PullRequestStatusMERGED {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"pr": pr,
		})
		return
	}

	pr.Status = api.PullRequestStatusMERGED
	mergedAt := time.Now()
	pr.MergedAt = &mergedAt
	s.prs[request.PullRequestId] = pr

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pr": pr,
	})
}

// Переназначить конкретного ревьювера на другого из его команды
// (POST /pullRequest/reassign)
func (s *Server) PostPullRequestReassign(w http.ResponseWriter, r *http.Request) {
	var request api.PostPullRequestReassignJSONBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	pr, exists := s.prs[request.PullRequestId]
	if !exists {
		WriteError(w, http.StatusNotFound, api.NOTFOUND,
			"PR not found")
		return
	}

	if pr.Status == api.PullRequestStatusMERGED {
		WriteError(w, http.StatusConflict, api.PRMERGED,
			"cannot reassign on merged PR")
		return
	}

	if !slices.Contains(pr.AssignedReviewers, request.OldUserId) {
		WriteError(w, http.StatusConflict, api.NOTASSIGNED,
			"reviewer is not assigned to this PR")
		return
	}

	oldReviewer, exists := s.users[request.OldUserId]
	if !exists {
		WriteError(w, http.StatusNotFound, api.NOTFOUND,
			"user not found")
		return
	}

	team, exists := s.teams[oldReviewer.TeamName]
	if !exists {
		WriteError(w, http.StatusNotFound, api.NOTFOUND,
			"team not found")
		return
	}

	candidates := []string{}
	for _, member := range team.Members {
		if member.IsActive && member.UserId != request.OldUserId &&
			!slices.Contains(pr.AssignedReviewers, member.UserId) {
			candidates = append(candidates, member.UserId)
		}
	}

	if len(candidates) == 0 {
		WriteError(w, http.StatusConflict, api.NOCANDIDATE,
			"no active candidate in team")
		return
	}

	newReviewer := candidates[rand.IntN(len(candidates))]
	for i, reviewer := range pr.AssignedReviewers {
		if reviewer == request.OldUserId {
			pr.AssignedReviewers[i] = newReviewer
			break
		}
	}

	s.prs[request.PullRequestId] = pr

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pr":          pr,
		"replaced_by": newReviewer,
	})
}
