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
	tests := []struct {
		name         string
		url          string
		expectedCode int
		wantResponse bool
	}{
		{
			name:         "http url returns 201",
			url:          "http://nilhiu.live",
			expectedCode: http.StatusCreated,
			wantResponse: true,
		},
		{
			name:         "https url returns 201",
			url:          "https://nilhiu.live",
			expectedCode: http.StatusCreated,
			wantResponse: true,
		},
		{
			name:         "uppercase scheme https url returns 201",
			url:          "HTTPS://nilhiu.live/path?q=1",
			expectedCode: http.StatusCreated,
			wantResponse: true,
		},
		{
			name:         "empty url returns 400",
			url:          "",
			expectedCode: http.StatusBadRequest,
			wantResponse: false,
		},
		{
			name:         "non-http(s) url returns 400",
			url:          "shots://not-an-http-url",
			expectedCode: http.StatusBadRequest,
			wantResponse: false,
		},
		{
			name:         "scheme only without host returns 400",
			url:          "http://",
			expectedCode: http.StatusBadRequest,
			wantResponse: false,
		},
		{
			name:         "empty host with path returns 400",
			url:          "https:///only-a-path",
			expectedCode: http.StatusBadRequest,
			wantResponse: false,
		},
		{
			name:         "port without hostname returns 400",
			url:          "http://:8080/path",
			expectedCode: http.StatusBadRequest,
			wantResponse: false,
		},
		{
			name:         "url with control character returns 400",
			url:          "https://nilhiu.live/\npath",
			expectedCode: http.StatusBadRequest,
			wantResponse: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uh := NewURLHandler(store.NewHardStore(map[string]string{}))
			urlReq := marshalReaderURLRequest(t, tt.url)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/url", urlReq)
			rec := httptest.NewRecorder()

			uh.ServeHTTP(rec, req)
			resp := rec.Result()

			if resp.StatusCode != tt.expectedCode {
				t.Fatalf("expected status %d, got %d", tt.expectedCode, resp.StatusCode)
			}

			if tt.wantResponse {
				urlResp := unmarshalURLResponse(t, resp)
				if urlResp.URL != tt.url {
					t.Fatalf("expected url %q, got %q", tt.url, urlResp.URL)
				}
			}
		})
	}
}

func marshalReaderURLRequest(t testing.TB, url string) *bytes.Reader {
	t.Helper()

	urlReq := urlRequest{URL: url}
	b, err := json.Marshal(urlReq)
	if err != nil {
		t.Fatalf("got unexpected error: %v", err)
	}

	return bytes.NewReader(b)
}

func unmarshalURLResponse(t testing.TB, resp *http.Response) *urlResponse {
	t.Helper()

	dec := json.NewDecoder(resp.Body)
	defer resp.Body.Close()

	urlResp := &urlResponse{}
	err := dec.Decode(urlResp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	return urlResp
}
