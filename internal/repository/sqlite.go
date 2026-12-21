// Package repository provides the SQLite implementation of the budget contracts.
package repository

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"net/url"
	"path/filepath"

	"adbudget/internal/budget"
	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

//go:embed schema.sql
var schema string

type executor interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}
type queries struct{ db executor }
type SQLite struct {
	queries
	pool *sql.DB
}

// Keep Windows drive letters at the start of the path understood by the Go VFS.
// Escape URL delimiters in filenames before appending SQLite parameters.
func dataSource(path string) string {
	u := url.URL{Path: path}
	return "file:" + u.EscapedPath() + "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
}

func Open(ctx context.Context, path string) (*SQLite, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	uri := dataSource(filepath.ToSlash(abs))
	db, err := sql.Open("sqlite3", uri)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	if _, err = db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, err
	}
	return &SQLite{queries{db}, db}, nil
}
func (s *SQLite) Close() error { return s.pool.Close() }

// Keep both the lookup and the update in one transaction.
func (s *SQLite) Write(ctx context.Context, fn func(budget.Tx) error) error {
	tx, err := s.pool.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = fn(queries{tx}); err != nil {
		return err
	}
	return tx.Commit()
}
func mapped(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return budget.ErrNotFound
	}
	return err
}

const campaignsSQL = "SELECT c.id,c.name,c.budget FROM campaigns c"

func (q queries) Campaign(ctx context.Context, id int64) (budget.Campaign, error) {
	var c budget.Campaign
	err := q.db.QueryRowContext(ctx, campaignsSQL+" WHERE c.id=?", id).Scan(&c.ID, &c.Name, &c.Budget)
	return c, mapped(err)
}
func (q queries) Campaigns(ctx context.Context) ([]budget.Campaign, error) {
	rows, err := q.db.QueryContext(ctx, campaignsSQL+" ORDER BY c.id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []budget.Campaign{}
	for rows.Next() {
		var c budget.Campaign
		if err = rows.Scan(&c.ID, &c.Name, &c.Budget); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}
func (q queries) SaveCampaign(ctx context.Context, c budget.Campaign) (budget.Campaign, error) {
	var row *sql.Row
	if c.ID == 0 {
		row = q.db.QueryRowContext(ctx, "INSERT INTO campaigns(name,budget) VALUES(?,?) RETURNING id", c.Name, c.Budget)
	} else {
		row = q.db.QueryRowContext(ctx, "UPDATE campaigns SET name=?,budget=? WHERE id=? RETURNING id", c.Name, c.Budget, c.ID)
	}
	err := row.Scan(&c.ID)
	return c, mapped(err)
}
func (q queries) remove(ctx context.Context, query string, args ...any) error {
	res, err := q.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return budget.ErrNotFound
	}
	return nil
}
func (q queries) DeleteCampaign(ctx context.Context, id int64) error {
	return q.remove(ctx, "DELETE FROM campaigns WHERE id=?", id)
}
