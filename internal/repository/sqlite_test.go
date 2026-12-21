package repository

import (
	"adbudget/internal/budget"
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func openTest(t *testing.T, path string) *SQLite {
	t.Helper()
	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestRollback(t *testing.T) {
	ctx := context.Background()
	db := openTest(t, filepath.Join(t.TempDir(), "test.db"))
	stop := errors.New("rollback")
	err := db.Write(ctx, func(tx budget.Tx) error {
		if _, e := tx.SaveCampaign(ctx, budget.Campaign{Name: "A", Budget: 10}); e != nil {
			return e
		}
		return stop
	})
	cs, e := db.Campaigns(ctx)
	if err != stop || e != nil || len(cs) != 0 {
		t.Fatal(err, e, cs)
	}
}
func TestRequestCancellation(t *testing.T) {
	db := openTest(t, filepath.Join(t.TempDir(), "test.db"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := db.Campaigns(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestWindowsDrivePath(t *testing.T) {
	got := dataSource("C:/Ad Budget/test#1.db")
	want := "file:C:/Ad%20Budget/test%231.db?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	if got != want {
		t.Fatalf("DSN %q", got)
	}
}
