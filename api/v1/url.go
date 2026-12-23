package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/nilhiu/shots/store"
)

type urlHandler struct {
	s store.Store
}

type urlRequest struct {
	URL string `json:"url"`
}

type urlResponse struct {
	URL string `json:"url"`
	ID  string `json:"id"`
}

func (h *urlHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	req, err := getURLRequest(r)
	if err != nil {
		http.Error(w, "malformed request body", http.StatusBadRequest)
		return
	}

	id, err := h.s.PutLongURL(r.Context(), req.URL)
	if err != nil {
		http.Error(w, "failed to store url", http.StatusInternalServerError)
		return
	}

	// WARN/TODO: Currently there's no revert path, so a failure here means that
	// the url/id still stays allocated.
	resp, err := json.Marshal(urlResponse{
		URL: req.URL,
		ID:  id,
	})
	if err != nil {
		http.Error(w, "failed to marshal", http.StatusInternalServerError)
		return
	}

	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_, err = w.Write(resp)
	if err != nil {
		http.Error(w, "failed to respond", http.StatusInternalServerError)
		return
	}
}

func NewURLHandler(s store.Store) http.Handler {
	return &urlHandler{s}
}

func getURLRequest(r *http.Request) (*urlRequest, error) {
	req := &urlRequest{}
	dec := json.NewDecoder(r.Body)

	err := dec.Decode(req)
	if err != nil {
		return nil, err
	}

	u, err := url.Parse(req.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return nil, errors.New("URL is not a valid HTTP(S) URL")
	}

	return req, nil
}
