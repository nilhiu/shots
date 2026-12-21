package store

import (
	"errors"
	"sync"
	"testing"
)

func TestHardStorePutLongURL(t *testing.T) {
	expected := "https://nilhiu.live"
	hs := NewHardStore(map[string]string{})

	id, err := hs.PutLongURL(expected)
	if err != nil {
		t.Fatalf("got unexpected error: %v", err)
	}

	if url := hs.(*hardStore).m[id]; url != expected {
		t.Fatalf("expected long url %q, got %q", expected, url)
	}
}

func TestHardStoreGetLongURL(t *testing.T) {
	hs := NewHardStore(map[string]string{
		"nilhiu": "https://nilhiu.live",
	})

	tests := []struct {
		name        string
		id          string
		expectedURL string
		wantErr     error
	}{
		{
			name:        "url exists in store",
			id:          "nilhiu",
			expectedURL: "https://nilhiu.live",
			wantErr:     nil,
		},
		{
			name:        "url doesn't exist in store",
			id:          "none",
			expectedURL: "",
			wantErr:     ErrLongURLNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url, err := hs.GetLongURL(tt.id)
			if err != nil {
				if errors.Is(err, tt.wantErr) {
					return
				}
				t.Fatalf("got error %v, expected %v", err, tt.wantErr)
			}

			if url != tt.expectedURL {
				t.Fatalf("expected long url %q, got %q", tt.expectedURL, url)
			}
		})
	}
}

func TestHardStoreConcurrency(t *testing.T) {
	hs := NewHardStore(map[string]string{
		"seed": "https://nilhiu.live",
	})

	var wg sync.WaitGroup
	const workers = 10
	const iterations = 100

	for range workers {
		wg.Go(func() {
			for range iterations {
				_, err := hs.PutLongURL("https://nilhiu.live")
				if err != nil {
					t.Errorf("PutLongURL unexpected error: %v", err)
				}
			}
		})

		wg.Go(func() {
			for range iterations {
				_, err := hs.GetLongURL("seed")
				if err != nil {
					t.Errorf("GetLongURL unexpected error: %v", err)
				}
			}
		})
	}

	wg.Wait()
}
