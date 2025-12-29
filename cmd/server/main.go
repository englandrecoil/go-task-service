package main

import (
	"log"
	"net/http"

	"github.com/englandrecoil/go-ecom-tech/internal/handlers"
	"github.com/englandrecoil/go-ecom-tech/internal/store"
)

func main() {
	port := "8080"
	apiCfg := handlers.ApiConfig{
		Store: store.NewStore(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos", apiCfg.HandlerCreateTask)
	mux.HandleFunc("PUT /todos/{id}", apiCfg.HandlerUpdateTask)
	mux.HandleFunc("DELETE /todos/{id}", apiCfg.HandlerDeleteTask)
	mux.HandleFunc("GET /todos", apiCfg.HandlerGetAllTasks)
	mux.HandleFunc("GET /todos/{id}", apiCfg.HandlerGetTaskByID)
	mux.HandleFunc("PATCH /todos/{id}", apiCfg.HandlerPatchTask)

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(server.ListenAndServe())
}
