package api

import (
	"net/http"

	"github.com/nilhiu/shots/store"
)

type redirectHandler struct {
	s store.Store
}

func (h *redirectHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	url, err := h.s.GetLongURL(id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}

func NewRedirectHandler(s store.Store) http.Handler {
	return &redirectHandler{s}
}
