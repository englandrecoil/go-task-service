package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/englandrecoil/go-ecom-tech/internal/models"
	"github.com/englandrecoil/go-ecom-tech/internal/response"
	"github.com/englandrecoil/go-ecom-tech/internal/store"
)

type ApiConfig struct {
	Store *store.Store
}

func (cfg *ApiConfig) HandlerCreateTask(w http.ResponseWriter, r *http.Request) {
	reqCreateTask := models.CreateOrUpdateTaskReqParams{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&reqCreateTask); err != nil {
		// we don't need to log EOF error so we are passing err=nil to respond function
		if errors.Is(err, io.EOF) {
			response.RespondWithError(w, http.StatusBadRequest, "invalid request body", nil)
			return
		}
		response.RespondWithError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	if reqCreateTask.Title == "" {
		response.RespondWithError(w, http.StatusBadRequest, "invalid request body: missing title", nil)
		return
	}

	task, err := cfg.Store.Create(r.Context(), reqCreateTask)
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

	response.RespondWithJSON(w, http.StatusCreated, task)
}
