package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/englandrecoil/go-ecom-tech/internal/models"
	"github.com/englandrecoil/go-ecom-tech/internal/response"
)

func (cfg *ApiConfig) HandlerGetAllTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := cfg.Store.GetAll(r.Context())
	if err != nil {
		if errors.Is(err, context.Canceled) {
			response.RespondWithError(w, http.StatusRequestTimeout, "request canceled", err)
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			response.RespondWithError(w, http.StatusGatewayTimeout, "request timeout", err)
			return
		}
		response.RespondWithError(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
	}
	response.RespondWithJSON(w, http.StatusOK, models.GetAllTasksResp{Tasks: tasks})
}

func (cfg *ApiConfig) HandlerGetTaskByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.RespondWithError(w, http.StatusBadRequest, "invalid resource identifier (id) type", err)
		return
	}

	task, exists, err := cfg.Store.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			response.RespondWithError(w, http.StatusRequestTimeout, "request canceled", err)
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			response.RespondWithError(w, http.StatusGatewayTimeout, "request timeout", err)
			return
		}
		response.RespondWithError(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
	}

	if !exists {
		response.RespondWithError(w, http.StatusNotFound, "task with provided id not found", err)
		return
	}

	response.RespondWithJSON(w, http.StatusOK, task)
}
