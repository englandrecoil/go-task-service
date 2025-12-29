package response

import (
	"encoding/json"
	"log"
	"net/http"
)

func RespondWithJSON(w http.ResponseWriter, code int, payload any) {
	if payload == nil {
		w.WriteHeader(code)
		return
	}

	data, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(code)

	if _, err = w.Write(data); err != nil {
		log.Printf("error writing data: %v\n", err)
	}
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func RespondWithError(w http.ResponseWriter, code int, msg string, err error) {
	if code > 499 && err != nil {
		log.Printf("server error: %v", err)
	}

	RespondWithJSON(w, code, ErrorResponse{Error: msg})
}
