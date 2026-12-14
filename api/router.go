package api

import (
	"net/http"

	v1 "github.com/nilhiu/shots/api/v1"
	"github.com/nilhiu/shots/store"
)

func New(s store.Store) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /{id}", NewRedirectHandler(s))
	mux.Handle("POST /api/v1/url", v1.NewURLHandler(s))
	mux.Handle("GET /api/v1/health", v1.NewHealthHandler())

	return mux
}
