package handlers

import (
	"avito/api"
	"encoding/json"
	"fmt"
	"net/http"
)

// Создать команду с участниками (создаёт/обновляет пользователей)
// (POST /team/add)
func (s *Server) PostTeamAdd(w http.ResponseWriter, r *http.Request) {
	var team api.Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		w.WriteHeader(http.StatusBadRequest)
	}

	if _, exists := s.teams[team.TeamName]; exists {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(api.ErrorResponse{
			Error: struct {
				Code    api.ErrorResponseErrorCode `json:"code"`
				Message string                     `json:"message"`
			}{
				Code:    api.TEAMEXISTS,
				Message: fmt.Sprintf("team %s already exists", team.TeamName),
			},
		})
		return
	}

	for _, member := range team.Members {
		if _, exists := s.users[member.UserId]; exists {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(api.ErrorResponse{
				Error: struct {
					Code    api.ErrorResponseErrorCode `json:"code"`
					Message string                     `json:"message"`
				}{
					Code:    api.TEAMEXISTS,
					Message: fmt.Sprintf("user %s already exists", member.UserId),
				},
			})
			return
		}
	}

	s.addNewTeam(team)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"team": team,
	})
}

func (s *Server) addNewTeam(team api.Team) {
	s.teams[team.TeamName] = team
	for _, member := range team.Members {
		s.users[member.UserId] = api.User{
			IsActive: member.IsActive,
			TeamName: team.TeamName,
			UserId:   member.UserId,
			Username: member.Username,
		}
	}
}

// Получить команду с участниками
// (GET /team/get)
func (s *Server) GetTeamGet(w http.ResponseWriter, r *http.Request, params api.GetTeamGetParams) {
	teamName := string(params.TeamName)

	team, exists := s.teams[teamName]
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(api.ErrorResponse{
			Error: struct {
				Code    api.ErrorResponseErrorCode `json:"code"`
				Message string                     `json:"message"`
			}{
				Code:    api.NOTFOUND,
				Message: "team not found",
			},
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"team_name": team.TeamName,
		"members":   team.Members,
	})
}
