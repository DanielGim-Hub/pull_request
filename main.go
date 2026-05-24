package main

import (
	"avito/api"
	server "avito/handlers"
	"log"
	"net/http"
)

//go:generate oapi-codegen -config api/cfg.yaml -o api/api.go api/openapi.yml

func main() {
	s := server.NewServer()
	handler := api.Handler(s)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
