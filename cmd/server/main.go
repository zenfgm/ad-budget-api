package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := repository.Open(ctx, path)
	if err != nil {
		return err
	}
	defer db.Close()
	svc := budget.New(db)
	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.Site(httpapi.New(svc)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	fmt.Printf("Ad Budget API   http://%s/\n", addr)
	fmt.Printf("Demo            http://%s/demo\n", addr)
	fmt.Printf("Docs            http://%s/docs\n", addr)
	fmt.Printf("Campaigns       http://%s/api/campaigns\n", addr)
	fmt.Printf("SQLite          %s\nCtrl+C to stop\n", path)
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
