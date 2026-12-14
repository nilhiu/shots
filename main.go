package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/nilhiu/shots/api"
	"github.com/nilhiu/shots/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("failed to start up the server", "err", err)
		os.Exit(1)
	}
}

func run() error {
	hs := store.NewHardStore(map[string]string{})

	srv := &http.Server{
		Addr:              "0.0.0.0:8080",
		Handler:           api.New(hs),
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
