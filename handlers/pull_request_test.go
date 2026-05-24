package handlers

import (
	"avito/api"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPostPullRequestCreate(t *testing.T) {
	server := NewServer()
	testNumber := 0

	// 1. Пользователь не существует
	body := []byte(`{"author_id": "u1", "pull_request_id": "pr1", "pull_request_name": "pull_request"}`)
	testCreatePR(t, &testNumber, server, body, http.StatusNotFound)

	// 2. Создание PR с 0 ревьюерами
	team := api.Team{
		TeamName: "backend",
		Members: []api.TeamMember{
			{UserId: "u1", Username: "Alice", IsActive: true},
		},
	}
	server.addNewTeam(team)

	body = []byte(`{"author_id": "u1", "pull_request_id": "pr1", "pull_request_name": "pull_request"}`)
	testCreatePR(t, &testNumber, server, body, http.StatusCreated)
	testCheckReviewers(t, testNumber, server.prs["u1"], 0)

	// 3. Повторное создание такого же PR
	body = []byte(`{"author_id": "u1", "pull_request_id": "pr1", "pull_request_name": "pull_request"}`)
	testCreatePR(t, &testNumber, server, body, http.StatusConflict)

	// 4. Создание PR неактивным пользователем
	server.users["u1"] = api.User{
		UserId: "u1", Username: "Alice", TeamName: "backend", IsActive: false,
	}
	body = []byte(`{"author_id": "u1", "pull_request_id": "pr2", "pull_request_name": "pull_request"}`)
	testCreatePR(t, &testNumber, server, body, http.StatusNotFound)

	// 5. Создание PR с 1 ревьюером (только активные участники)
	team = api.Team{
		TeamName: "frontend",
		Members: []api.TeamMember{
			{UserId: "u2", Username: "Ann", IsActive: true},
			{UserId: "u3", Username: "Bob", IsActive: true},
			{UserId: "u4", Username: "Viktor", IsActive: false},
		},
	}
	server.addNewTeam(team)

	body = []byte(`{"author_id": "u2", "pull_request_id": "pr2", "pull_request_name": "pull_request"}`)
	testCreatePR(t, &testNumber, server, body, http.StatusCreated)
	testCheckReviewers(t, testNumber, server.prs["pr2"], 1)

	// 6. Создание PR с 3 потенциальными ревьюерами
	team = api.Team{
		TeamName: "mobile",
		Members: []api.TeamMember{
			{UserId: "u5", Username: "Mariel", IsActive: true},
			{UserId: "u6", Username: "Henry", IsActive: true},
			{UserId: "u7", Username: "Antony", IsActive: true},
			{UserId: "u8", Username: "Kate", IsActive: true},
		},
	}
	server.addNewTeam(team)

	body = []byte(`{"author_id": "u7", "pull_request_id": "pr3", "pull_request_name": "pull_request"}`)
	testCreatePR(t, &testNumber, server, body, http.StatusCreated)
	testCheckReviewers(t, testNumber, server.prs["pr3"], 2)

	// 7. Создание PR пользователем несуществующей команды
	server.users["u9"] = api.User{
		UserId:   "u9",
		TeamName: "devops",
		Username: "Nikolay",
		IsActive: true,
	}
	body = []byte(`{"author_id": "u9", "pull_request_id": "pr4", "pull_request_name": "pull_request"}`)
	testCreatePR(t, &testNumber, server, body, http.StatusNotFound)

	// 8. Ошибка при парсинге
	body = []byte(`{"author_id": "u8", "pull_request_id": "pr5"`)
	testCreatePR(t, &testNumber, server, body, http.StatusBadRequest)
}

func testCreatePR(t *testing.T, testNumber *int, server *Server, body []byte, wantStatus int) {
	*testNumber++
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/pullRequest/create", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	server.PostPullRequestCreate(rr, req)
	if rr.Code != wantStatus {
		t.Errorf("%d. Expected status %d, got %d", *testNumber, wantStatus, rr.Code)
	}
}

func testCheckReviewers(t *testing.T, testNumber int, pr api.PullRequest, expectedCount int) {
	reviwers := len(pr.AssignedReviewers)
	if reviwers != expectedCount {
		t.Errorf("%d. Expected %d reviewers, got %d", testNumber, expectedCount, reviwers)
	}
}

func TestPostPullRequestMerge(t *testing.T) {
	server := NewServer()
	testNumber := 0

	// 1. Ошибка парсинга
	body := []byte(`{"pull_request_id": `)
	testMergePR(t, &testNumber, server, body, http.StatusBadRequest, "")

	// 2. Pull Request не найден
	body = []byte(`{"pull_request_id": "pr1"}`)
	testMergePR(t, &testNumber, server, body, http.StatusNotFound, api.NOTFOUND)

	// 3. Успешный Merge
	server.prs["pr1"] = api.PullRequest{
		PullRequestId: "pr1",
		Status:        api.PullRequestStatusOPEN,
	}
	testMergePR(t, &testNumber, server, body, http.StatusOK, "")

	// 4. Повторный Merge
	testMergePR(t, &testNumber, server, body, http.StatusOK, "")
}

func testMergePR(t *testing.T, testNumber *int, server *Server, body []byte, wantStatus int, wantErr api.ErrorResponseErrorCode) {
	*testNumber++
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/pullRequest/merge", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	server.PostPullRequestMerge(rr, req)

	if rr.Code != wantStatus {
		t.Errorf("%d. Expected status %d, got %d", *testNumber, wantStatus, rr.Code)
	}

	if wantErr != "" {
		var err api.ErrorResponse
		if json.Unmarshal(rr.Body.Bytes(), &err) != nil {
			t.Errorf("%d. Expected error response, got different format", *testNumber)
			return
		}
		if err.Error.Code != wantErr {
			t.Errorf("%d. Expected error code %s, got %s", *testNumber, wantErr, err.Error.Code)
		}
	}
}

func TestPostPullRequestReassign(t *testing.T) {
	server := NewServer()
	testNumber := 0

	// 1. Ошибка при парсинге
	body := []byte(`{"pull_request_id": `)
	testReassignPR(t, &testNumber, server, body, http.StatusBadRequest, "")

	// 2. Pull Request не найден
	body = []byte(`{"pull_request_id": "pr1", "old_user_id": "u1"}`)
	testReassignPR(t, &testNumber, server, body, http.StatusNotFound, api.NOTFOUND)

	// 3. Pull Request Merged
	server.prs["pr1"] = api.PullRequest{
		PullRequestId: "pr1",
		Status:        api.PullRequestStatusMERGED,
	}

	testReassignPR(t, &testNumber, server, body, http.StatusConflict, api.PRMERGED)

	// 4. Ревьюер не привязан к Pull Request
	pr := server.prs["pr1"]
	pr.Status = api.PullRequestStatusOPEN
	server.prs["pr1"] = pr

	testReassignPR(t, &testNumber, server, body, http.StatusConflict, api.NOTASSIGNED)

	// 5. Пользоватлеь не найден в базе
	pr.AssignedReviewers = []string{"u1"}
	server.prs["pr1"] = pr

	testReassignPR(t, &testNumber, server, body, http.StatusNotFound, api.NOTFOUND)

	// 6. Команда не найдена в базе
	server.users["u1"] = api.User{
		UserId: "u1", TeamName: "backend", IsActive: true,
	}

	testReassignPR(t, &testNumber, server, body, http.StatusNotFound, api.NOTFOUND)

	// 7. Нет активных кандидатов к команде
	server.teams["backend"] = api.Team{
		TeamName: "backend",
		Members: []api.TeamMember{
			{UserId: "u1", IsActive: true},
		},
	}

	testReassignPR(t, &testNumber, server, body, http.StatusConflict, api.NOCANDIDATE)

	// 8. Успешное изменение ревьюера
	server.users["u2"] = api.User{
		UserId: "u2", TeamName: "backend", IsActive: true,
	}
	team := server.teams["backend"]
	team.Members = append(team.Members, api.TeamMember{
		UserId: "u2", IsActive: true,
	})
	server.teams["backend"] = team

	testReassignPR(t, &testNumber, server, body, http.StatusOK, "")
}

func testReassignPR(t *testing.T, testNumber *int, server *Server, body []byte, wantStatus int, wantErr api.ErrorResponseErrorCode) {
	*testNumber++
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/pullRequest/reassign", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	server.PostPullRequestReassign(rr, req)

	if rr.Code != wantStatus {
		t.Errorf("%d. Expected status %d, got %d", *testNumber, wantStatus, rr.Code)
	}

	if wantErr != "" {
		var err api.ErrorResponse
		if json.Unmarshal(rr.Body.Bytes(), &err) != nil {
			t.Errorf("%d. Expected error response, got different format", *testNumber)
			return
		}

		if err.Error.Code != wantErr {
			t.Errorf("%d. Expected error code %s, got %s", *testNumber, wantErr, err.Error.Code)
		}
	}
}
