package handlers

import (
	"avito/api"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPostUsersSetIsActive(t *testing.T) {
	server := NewServer()
	testNumber := 0

	// 1. Изменение несуществующего пользователя
	body := []byte(`{"user_id": "u1", "is_active": false}`)
	testUserSetIsActive(t, &testNumber, server, body, http.StatusNotFound)

	// 2. Изменение существующего пользователя
	team := api.Team{
		TeamName: "backend",
		Members: []api.TeamMember{
			{UserId: "u1", Username: "Alice", IsActive: true},
		},
	}
	server.teams["backend"] = team
	server.users["u1"] = api.User{
		UserId: "u1", Username: "Alice", TeamName: "backend", IsActive: true,
	}

	body = []byte(`{"user_id": "u1", "is_active": false}`)
	testUserSetIsActive(t, &testNumber, server, body, http.StatusOK)

	// 3. Повторное изменение существующего пользователя
	body = []byte(`{"user_id": "u1", "is_active": true}`)
	testUserSetIsActive(t, &testNumber, server, body, http.StatusOK)

	// 4. Повторный запрос
	body = []byte(`{"user_id": "u1", "is_active": true}`)
	testUserSetIsActive(t, &testNumber, server, body, http.StatusOK)

	// 5. Изменение удалённого пользователя
	delete(server.teams, "backend")
	delete(server.users, "u1")

	body = []byte(`{"user_id": "u1", "is_active": false}`)
	testUserSetIsActive(t, &testNumber, server, body, http.StatusNotFound)

	// 6. Ошибка при парсинге
	body = []byte(`{"user_id": "u`)
	testUserSetIsActive(t, &testNumber, server, body, http.StatusBadRequest)
}

func testUserSetIsActive(t *testing.T, testNumber *int, server *Server, body []byte, wantStatus int) {
	*testNumber++
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/users/setIsActive", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	server.PostUsersSetIsActive(rr, req)
	if rr.Code != wantStatus {
		t.Errorf("%d. Expected status %d, got %d", *testNumber, wantStatus, rr.Code)
	}
}

func TestGetUsersGetReview(t *testing.T) {
	server := NewServer()
	testNumber := 0

	// 1. Обращение к несуществующему пользователю
	testUserReviews(t, &testNumber, server, api.GetUsersGetReviewParams{UserId: "u1"}, http.StatusNotFound, 0)

	// 2. Возврат пустого списка PR
	server.users["u1"] = api.User{UserId: "u1"}
	server.prs["pr1"] = api.PullRequest{
		PullRequestId: "pr1", AuthorId: "u1", AssignedReviewers: []string{}, Status: api.PullRequestStatusOPEN,
	}

	testUserReviews(t, &testNumber, server, api.GetUsersGetReviewParams{UserId: "u1"}, http.StatusOK, 0)

	// 3. Получение PR
	server.users["u2"] = api.User{UserId: "u2"}
	server.prs["pr2"] = api.PullRequest{
		PullRequestId: "pr2", AuthorId: "u2", AssignedReviewers: []string{"u1"}, Status: api.PullRequestStatusOPEN,
	}

	testUserReviews(t, &testNumber, server, api.GetUsersGetReviewParams{UserId: "u1"}, http.StatusOK, 1)

	// 4. Возврат пустого списка PR после Merge
	pr := server.prs["pr2"]
	pr.Status = api.PullRequestStatusMERGED
	server.prs["pr2"] = pr

	testUserReviews(t, &testNumber, server, api.GetUsersGetReviewParams{UserId: "u1"}, http.StatusOK, 0)

	// 5. Получение нескольких PR
	server.prs["pr3"] = api.PullRequest{
		PullRequestId: "pr3", AuthorId: "u1", AssignedReviewers: []string{"u2"}, Status: api.PullRequestStatusOPEN,
	}
	server.prs["pr4"] = api.PullRequest{
		PullRequestId: "pr4", AuthorId: "u1", AssignedReviewers: []string{"u2"}, Status: api.PullRequestStatusOPEN,
	}

	testUserReviews(t, &testNumber, server, api.GetUsersGetReviewParams{UserId: "u2"}, http.StatusOK, 2)
}

func testUserReviews(t *testing.T, testNumber *int, server *Server, params api.GetUsersGetReviewParams, wantStatus, wantCount int) {
	*testNumber++
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/users/getReview?user_id="+params.UserId, nil)
	server.GetUsersGetReview(rr, req, params)
	if rr.Code != wantStatus {
		t.Errorf("%d. Expected status %d, got %d", *testNumber, wantStatus, rr.Code)
	}

	if wantStatus == http.StatusOK {
		var response struct {
			UserID       string                 `json:"user_id"`
			PullRequests []api.PullRequestShort `json:"pull_requests"`
		}
		json.Unmarshal(rr.Body.Bytes(), &response)

		if len(response.PullRequests) != wantCount {
			t.Errorf("%d. Expected %d PRs, got %d", *testNumber, wantCount, len(response.PullRequests))
		}
	}
}
