package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/englandrecoil/go-ecom-tech/internal/handlers"
	"github.com/englandrecoil/go-ecom-tech/internal/middleware"
	"github.com/englandrecoil/go-ecom-tech/internal/store"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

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
		Handler: middleware.Logging(mux),
	}

	slog.Info("Starting server", "port", port)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("server crashed", "error", err)
	}
}
