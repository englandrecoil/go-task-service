package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/englandrecoil/go-ecom-tech/internal/response"
)

func (cfg *ApiConfig) HandlerDeleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.RespondWithError(w, http.StatusBadRequest, "invalid resource identifier (id) type", err)
		return
	}

	if err := cfg.Store.Delete(r.Context(), id); err != nil {
		if errors.Is(err, context.Canceled) {
			response.RespondWithError(w, http.StatusRequestTimeout, "request canceled", err)
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			response.RespondWithError(w, http.StatusGatewayTimeout, "request timeout", err)
			return
		}
		response.RespondWithError(w, http.StatusNotFound, "task with provided id not found", err)
		return
	}

	response.RespondWithJSON(w, http.StatusNoContent, nil)
}
