package store

import (
	"database/sql"
	"errors"
	"os"
	"testing"
)

const testDatabaseDSNEnvKey = "TEST_DATABASE_DSN"

func TestPersistentStorePutLongURL(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping persistent store integration tests in short mode")
	}
	dsn := os.Getenv(testDatabaseDSNEnvKey)
	if dsn == "" {
		t.Fatalf("%s must be set (or run with -short to skip)", testDatabaseDSNEnvKey)
	}

	ps, err := NewPersistentStore(dsn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer ps.Close()
	defer truncateURLsTable(t, ps.(*persistentStore).db)

	expected := "https://nilhiu.live"

	id, err := ps.PutLongURL(t.Context(), expected)
	if err != nil {
		t.Fatalf("got unexpected error: %v", err)
	}

	if url := getURLByID(t, ps.(*persistentStore).db, id); url != expected {
		t.Fatalf("expected long url %q, got %q", expected, url)
	}
}

func TestPersistentStoreGetLongURL(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping persistent store integration tests in short mode")
	}
	dsn := os.Getenv(testDatabaseDSNEnvKey)
	if dsn == "" {
		t.Fatalf("%s must be set (or run with -short to skip)", testDatabaseDSNEnvKey)
	}

	ps, err := NewPersistentStore(dsn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer ps.Close()
	defer truncateURLsTable(t, ps.(*persistentStore).db)
	insertTestData(t, ps.(*persistentStore).db)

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
			url, err := ps.GetLongURL(t.Context(), tt.id)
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

func truncateURLsTable(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.ExecContext(t.Context(), "TRUNCATE TABLE urls"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func insertTestData(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.ExecContext(
		t.Context(),
		"INSERT INTO urls (id, url) VALUES ('nilhiu', 'https://nilhiu.live')",
	); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func getURLByID(t *testing.T, db *sql.DB, id string) (url string) {
	t.Helper()
	if err := db.QueryRowContext(
		t.Context(),
		"SELECT url FROM urls WHERE id = $1",
		id,
	).Scan(&url); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return
}
