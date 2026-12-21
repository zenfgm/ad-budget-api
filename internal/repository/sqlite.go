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

// LevelSerializable starts BEGIN IMMEDIATE in this driver. The lock is taken
// before reading the balance and is held until commit or rollback.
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

const campaignsSQL = `SELECT c.id,c.name,c.budget,
 COALESCE((SELECT SUM(e.amount) FROM expenses e WHERE e.campaign_id=c.id),0)
 FROM campaigns c`

func (q queries) Campaign(ctx context.Context, id int64) (budget.Campaign, error) {
	var c budget.Campaign
	err := q.db.QueryRowContext(ctx, campaignsSQL+" WHERE c.id=?", id).Scan(&c.ID, &c.Name, &c.Budget, &c.Spent)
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
		if err = rows.Scan(&c.ID, &c.Name, &c.Budget, &c.Spent); err != nil {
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
func (q queries) Expense(ctx context.Context, cid, id int64) (budget.Expense, error) {
	var e budget.Expense
	err := q.db.QueryRowContext(ctx, "SELECT id,campaign_id,description,amount FROM expenses WHERE campaign_id=? AND id=?", cid, id).Scan(&e.ID, &e.CampaignID, &e.Description, &e.Amount)
	return e, mapped(err)
}
func (q queries) Expenses(ctx context.Context, cid int64) ([]budget.Expense, error) {
	// LEFT JOIN distinguishes an empty campaign from an unknown one in one snapshot.
	rows, err := q.db.QueryContext(ctx, `SELECT c.id,COALESCE(e.id,0),COALESCE(e.description,''),COALESCE(e.amount,0)
 FROM campaigns c LEFT JOIN expenses e ON c.id=e.campaign_id WHERE c.id=? ORDER BY e.id DESC`, cid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []budget.Expense{}
	found := false
	for rows.Next() {
		var e budget.Expense
		if err = rows.Scan(&e.CampaignID, &e.ID, &e.Description, &e.Amount); err != nil {
			return nil, err
		}
		found = true
		if e.ID > 0 {
			result = append(result, e)
		}
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if !found {
		return nil, budget.ErrNotFound
	}
	return result, nil
}
func (q queries) SaveExpense(ctx context.Context, e budget.Expense) (budget.Expense, error) {
	var row *sql.Row
	if e.ID == 0 {
		row = q.db.QueryRowContext(ctx, "INSERT INTO expenses(campaign_id,description,amount) VALUES(?,?,?) RETURNING id", e.CampaignID, e.Description, e.Amount)
	} else {
		row = q.db.QueryRowContext(ctx, "UPDATE expenses SET description=?,amount=? WHERE campaign_id=? AND id=? RETURNING id", e.Description, e.Amount, e.CampaignID, e.ID)
	}
	err := row.Scan(&e.ID)
	return e, mapped(err)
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
func (q queries) DeleteExpense(ctx context.Context, cid, id int64) error {
	return q.remove(ctx, "DELETE FROM expenses WHERE campaign_id=? AND id=?", cid, id)
}
