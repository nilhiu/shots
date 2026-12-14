package v1

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nilhiu/shots/store"
)

func TestURLHandler(t *testing.T) {
	urlReq := urlRequest{URL: "https://nilhiu.live"}
	uh := NewURLHandler(store.NewHardStore(map[string]string{}))
	b, err := json.Marshal(urlReq)
	if err != nil {
		t.Fatalf("got unexpected error: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/url", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	uh.ServeHTTP(rec, req)
	resp := rec.Result()

	dec := json.NewDecoder(resp.Body)
	defer resp.Body.Close()

	urlResp := &urlResponse{}
	err = dec.Decode(urlResp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	if urlResp.URL != "https://nilhiu.live" {
		t.Fatalf("expected url %q, got %q", "https://nilhiu.live", urlResp.URL)
	}
}
