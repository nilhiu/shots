package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/nilhiu/shots/store"
)

type redirectHandler struct {
	s store.Store
}

func (h *redirectHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	url, err := h.s.GetLongURL(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrLongURLNotFound):
			http.Error(w, "not found", http.StatusNotFound)
		case errors.Is(err, context.DeadlineExceeded):
			http.Error(w, "request timed out", http.StatusGatewayTimeout)
		case errors.Is(err, context.Canceled):
			return
		default:
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}

func NewRedirectHandler(s store.Store) http.Handler {
	return &redirectHandler{s}
}
