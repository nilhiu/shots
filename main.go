package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/nilhiu/shots/api"
	"github.com/nilhiu/shots/store"
)

const databaseDSNEnvKey = "DATABASE_DSN"

func main() {
	if err := run(); err != nil {
		slog.Error("failed to start up the server", "err", err)
		os.Exit(1)
	}
}

func run() error {
	s, err := newStore()
	if err != nil {
		return err
	}
	defer s.Close()

	srv := &http.Server{
		Addr:              "0.0.0.0:8080",
		Handler:           api.New(s),
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       5 * time.Second,
	}
	defer srv.Close()

	slog.Info("starting server", "host", "0.0.0.0", "port", "8080")
	if err := srv.ListenAndServe(); err != nil {
		return err
	}
	return nil
}

func newStore() (store.Store, error) {
	if dsn := os.Getenv(databaseDSNEnvKey); dsn != "" {
		slog.Info("setting up store", "type", "persistent")
		return store.NewPersistentStore(dsn)
	}

	slog.Warn("falling back to in-memory store", "reason", "missing env var", "env", databaseDSNEnvKey)
	slog.Info("setting up store", "type", "hard")
	return store.NewHardStore(map[string]string{}), nil
}
