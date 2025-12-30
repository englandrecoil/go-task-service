package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/englandrecoil/go-ecom-tech/internal/models"
	"github.com/englandrecoil/go-ecom-tech/internal/response"
)

func (cfg *ApiConfig) HandlerUpdateTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.RespondWithError(w, http.StatusBadRequest, "invalid resource identifier (id) type", err)
		return
	}

	reqUpdateTask := models.CreateOrUpdateTaskReqParams{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&reqUpdateTask); err != nil {
		if errors.Is(err, io.EOF) {
			response.RespondWithError(w, http.StatusBadRequest, "invalid request body", nil)
			return
		}
		response.RespondWithError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}
	if reqUpdateTask.Title == "" {
		response.RespondWithError(w, http.StatusBadRequest, "invalid request body: missing title", nil)
		return
	}

	updatedTask, err := cfg.Store.Update(id, reqUpdateTask)
	if err != nil {
		response.RespondWithError(w, http.StatusNotFound, "task with provided id not found", err)
		return
	}

	response.RespondWithJSON(w, http.StatusOK, updatedTask)
}

func (cfg *ApiConfig) HandlerPatchTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.RespondWithError(w, http.StatusBadRequest, "invalid resource identifier (id) type", err)
		return
	}

	reqPatchTask := models.PatchTaskReqParams{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&reqPatchTask); err != nil {
		if errors.Is(err, io.EOF) {
			response.RespondWithError(w, http.StatusBadRequest, "invalid request body", nil)
			return
		}
		response.RespondWithError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	patchedTask, err := cfg.Store.Patch(id, reqPatchTask)
	if err != nil {
		response.RespondWithError(w, http.StatusNotFound, "task with provided id not found", err)
		return
	}

	response.RespondWithJSON(w, http.StatusOK, patchedTask)
}
