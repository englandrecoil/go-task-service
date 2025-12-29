package handlers

import (
	"net/http"

	"github.com/englandrecoil/go-ecom-tech/internal/models"
	"github.com/englandrecoil/go-ecom-tech/internal/response"
)

func (cfg *ApiConfig) HandlerGetAllTasks(w http.ResponseWriter, r *http.Request) {
	tasks := cfg.Store.GetAll()
	response.RespondWithJSON(w, http.StatusOK, models.GetAllTasksResp{Tasks: tasks})
}
