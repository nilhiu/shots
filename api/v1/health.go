package v1

import (
	"encoding/json"
	"net/http"
)

type healthHandler struct{}

type healthResponse struct {
	Status string `json:"status"`
}

func (h *healthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	healthResp := healthResponse{
		Status: "ok",
	}
	b, err := json.Marshal(healthResp)
	if err != nil {
		http.Error(w, "failed to marshal", http.StatusInternalServerError)
		return
	}

	w.Header().Add("Content-Type", "application/json")
	_, err = w.Write(b)
	if err != nil {
		http.Error(w, "failed to respond", http.StatusInternalServerError)
		return
	}
}

func NewHealthHandler() http.Handler {
	return &healthHandler{}
}
