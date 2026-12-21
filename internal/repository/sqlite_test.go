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

func TestConcurrentSpend(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "кампании 1.db")
	a, b := budget.New(openTest(t, path)), budget.New(openTest(t, path))
	c, err := a.SaveCampaign(ctx, 0, "Конкурентный доступ", 100000)
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, svc := range []*budget.Service{a, b} {
		go func() { <-start; _, err := svc.SaveExpense(ctx, c.ID, 0, "Показ", 60000); results <- err }()
	}
	close(start)
	first, second := <-results, <-results
	if !((first == nil && second == budget.ErrLimit) || (first == budget.ErrLimit && second == nil)) {
		t.Fatalf("errors: %v / %v", first, second)
	}
	saved, err := a.Campaign(ctx, c.ID)
	if err != nil || saved.Remaining() != 40000 {
		t.Fatal(saved, err)
	}
}
func TestPersistenceAndCascade(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db.sqlite")
	db := openTest(t, path)
	s := budget.New(db)
	c, err := s.SaveCampaign(ctx, 0, "Тест", 500)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.SaveExpense(ctx, c.ID, 0, "Клики", 250)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	db = openTest(t, path)
	s = budget.New(db)
	c, err = s.Campaign(ctx, c.ID)
	if err != nil || c.Spent != 250 {
		t.Fatal(c, err)
	}
	if err = s.DeleteCampaign(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = db.pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM expenses").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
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
