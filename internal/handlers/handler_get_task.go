package handlers

import (
	"net/http"
	"strconv"

	"github.com/englandrecoil/go-ecom-tech/internal/models"
	"github.com/englandrecoil/go-ecom-tech/internal/response"
)

func (cfg *ApiConfig) HandlerGetAllTasks(w http.ResponseWriter, r *http.Request) {
	tasks := cfg.Store.GetAll()
	response.RespondWithJSON(w, http.StatusOK, models.GetAllTasksResp{Tasks: tasks})
}

func (cfg *ApiConfig) HandlerGetTaskByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.RespondWithError(w, http.StatusBadRequest, "invalid resource identifier (id) type", err)
		return
	}

	task, exists := cfg.Store.GetByID(id)
	if !exists {
		response.RespondWithError(w, http.StatusNotFound, "task with provided id not found", err)
		return
	}

	response.RespondWithJSON(w, http.StatusOK, task)
}
