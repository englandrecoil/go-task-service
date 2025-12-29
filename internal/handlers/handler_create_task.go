package handlers

import (
	"net/http"

	"github.com/englandrecoil/go-ecom-tech/internal/store"
)

type ApiConfig struct {
	store *store.Store
}

func (cfg *ApiConfig) HandlerCreateTask(w http.ResponseWriter, r *http.Request) {
}
