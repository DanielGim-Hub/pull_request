package handlers

import (
	"avito/api"
	"encoding/json"
	"net/http"
)

// Server реализует методы интерфейса ServerInterface
type Server struct {
	teams map[string]api.Team
	users map[string]api.User
	prs   map[string]api.PullRequest
}

func NewServer() *Server {
	return &Server{
		teams: make(map[string]api.Team),
		users: make(map[string]api.User),
		prs:   make(map[string]api.PullRequest),
	}
}

func WriteError(w http.ResponseWriter, status int, errorCode api.ErrorResponseErrorCode, message string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(api.ErrorResponse{
		Error: struct {
			Code    api.ErrorResponseErrorCode `json:"code"`
			Message string                     `json:"message"`
		}{
			Code:    errorCode,
			Message: message,
		},
	})
}
