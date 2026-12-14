package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nilhiu/shots/store"
)

func TestRedirectHandler(t *testing.T) {
	hs := store.NewHardStore(map[string]string{
		"nilhiu": "https://nilhiu.live",
	})
	rh := NewRedirectHandler(hs)

	tests := []struct {
		name         string
		id           string
		expectedUrl  string
		expectedCode int
	}{
		{
			name:         "url exists in store",
			id:           "nilhiu",
			expectedUrl:  "https://nilhiu.live",
			expectedCode: http.StatusFound,
		},
		{
			name:         "url doesn't exist in store",
			id:           "none",
			expectedUrl:  "",
			expectedCode: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/"+tt.id, nil)
			req.SetPathValue("id", tt.id)
			rec := httptest.NewRecorder()

			rh.ServeHTTP(rec, req)

			resp := rec.Result()
			defer resp.Body.Close()

			if resp.StatusCode != tt.expectedCode {
				t.Fatalf("got status %d, expected %d", resp.StatusCode, tt.expectedCode)
			}

			if loc := resp.Header.Get("Location"); loc != tt.expectedUrl {
				t.Fatalf("got long url %q, expected %q", loc, tt.expectedUrl)
			}
		})
	}
}
