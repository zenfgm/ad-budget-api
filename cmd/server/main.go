package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"adbudget/internal/budget"
	"adbudget/internal/httpapi"
	"adbudget/internal/repository"
)

func main() {
	if err := run(); err != nil {
		slog.Error("startup or shutdown failed", "error", err)
		os.Exit(1)
	}
}
func run() error {
	addr := os.Getenv("AD_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	path := os.Getenv("AD_DB")
	if path == "" {
		path = filepath.Join("data", "budget.db")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	db, err := repository.Open(ctx, path)
	if err != nil {
		return err
	}
	defer db.Close()
	svc := budget.New(db)
	srv := &http.Server{Addr: addr, Handler: httpapi.Site(httpapi.New(svc)), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	fmt.Printf("Ad Budget API   http://%s/\nCampaigns       http://%s/api/campaigns\nSQLite          %s\nCtrl+C to stop\n", addr, addr, path)
	select {
	case err = <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
