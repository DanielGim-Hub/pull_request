package handlers

import (
	"avito/api"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPostTeamAdd(t *testing.T) {
	server := NewServer()
	testNumber := 0

	// 1. Создание команды
	team := api.Team{
		TeamName: "backend",
		Members: []api.TeamMember{
			{UserId: "u1", Username: "Alice", IsActive: true},
		},
	}
	testTeamAdd(t, &testNumber, server, team, http.StatusCreated)

	// 2. Создание команды с тем же именем
	team = api.Team{
		TeamName: "backend",
		Members: []api.TeamMember{
			{UserId: "u2", Username: "Bob", IsActive: true},
		},
	}
	testTeamAdd(t, &testNumber, server, team, http.StatusBadRequest)

	// 3. Создание новой команды
	team = api.Team{
		TeamName: "frontend",
		Members: []api.TeamMember{
			{UserId: "u2", Username: "Bob", IsActive: true},
		},
	}
	testTeamAdd(t, &testNumber, server, team, http.StatusCreated)

	// 4. Перемещение пользователя из другой команды
	team = api.Team{
		TeamName: "devops",
		Members: []api.TeamMember{
			{UserId: "u1", Username: "Alice", IsActive: true},
		},
	}
	testTeamAdd(t, &testNumber, server, team, http.StatusBadRequest)

	// 5. Создание пустой команды
	team = api.Team{
		TeamName: "devops",
		Members:  []api.TeamMember{},
	}
	testTeamAdd(t, &testNumber, server, team, http.StatusCreated)
}

func testTeamAdd(t *testing.T, testNumber *int, server *Server, team api.Team, wantStatus int) {
	*testNumber++
	rr := httptest.NewRecorder()
	body, _ := json.Marshal(team)
	req := httptest.NewRequest("POST", "/team/add", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	server.PostTeamAdd(rr, req)
	if rr.Code != wantStatus {
		t.Errorf("%d, Expected status %d, got %d", testNumber, wantStatus, rr.Code)
	}
}

func TestGetTeamGet(t *testing.T) {
	server := NewServer()
	testNumber := 0

	// 1. Поиск команды при их отсутствии
	testTeamGet(t, &testNumber, server, "backend", http.StatusNotFound)

	// 2. Добавление новой команды - успешный поиск
	team := api.Team{
		TeamName: "backend",
		Members: []api.TeamMember{
			{UserId: "u1", Username: "Alice", IsActive: true},
		},
	}
	server.teams["backend"] = team

	testTeamGet(t, &testNumber, server, "backend", http.StatusOK)

	// 3. Удаление команды и последующий её поиск
	delete(server.teams, "backend")

	testTeamGet(t, &testNumber, server, "backend", http.StatusNotFound)
}

func testTeamGet(t *testing.T, testNumber *int, server *Server, teamName string, wantStatus int) {
	*testNumber++
	req := httptest.NewRequest("GET", fmt.Sprintf("/team/get?team_name=%s", teamName), nil)
	rr := httptest.NewRecorder()
	server.GetTeamGet(rr, req, api.GetTeamGetParams{TeamName: teamName})
	if rr.Code != wantStatus {
		t.Errorf("%d. Expected status %d, got %d", testNumber, wantStatus, rr.Code)
	}
}
