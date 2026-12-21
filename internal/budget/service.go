// Package budget defines the spending rules and storage contracts.
package budget

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

const MaxMoney int64 = 1_000_000_000_000

var (
	ErrNotFound    = errors.New("Ресурс не найден")
	ErrName        = errors.New("Название кампании должно содержать от 1 до 80 символов")
	ErrDescription = errors.New("Описание расхода должно содержать от 1 до 120 символов")
	ErrMoney       = errors.New("Укажите целую сумму от 1 до 1 000 000 000 000 тенге")
	ErrLimit       = errors.New("Расход превышает доступный остаток")
	ErrBudget      = errors.New("Лимит не может быть меньше уже потраченной суммы")
)

type Campaign struct {
	ID            int64
	Name          string
	Budget, Spent int64
}

func (c Campaign) Remaining() int64 { return c.Budget - c.Spent }

type Expense struct {
	ID, CampaignID int64
	Description    string
	Amount         int64
}

type Reader interface {
	Campaign(context.Context, int64) (Campaign, error)
	Campaigns(context.Context) ([]Campaign, error)
	Expense(ctx context.Context, campaignID, id int64) (Expense, error)
	Expenses(context.Context, int64) ([]Expense, error)
}

type Tx interface {
	Reader
	SaveCampaign(context.Context, Campaign) (Campaign, error)
	SaveExpense(context.Context, Expense) (Expense, error)
	DeleteCampaign(context.Context, int64) error
	DeleteExpense(ctx context.Context, campaignID, id int64) error
}

type Repository interface {
	Reader
	Write(context.Context, func(Tx) error) error
}

type Service struct{ repo Repository }

func New(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Campaigns(ctx context.Context) ([]Campaign, error) { return s.repo.Campaigns(ctx) }
func (s *Service) Campaign(ctx context.Context, id int64) (Campaign, error) {
	return s.repo.Campaign(ctx, id)
}
func (s *Service) Expenses(ctx context.Context, cid int64) ([]Expense, error) {
	return s.repo.Expenses(ctx, cid)
}
func (s *Service) Expense(ctx context.Context, cid, id int64) (Expense, error) {
	return s.repo.Expense(ctx, cid, id)
}

func validMoney(n int64) bool { return n > 0 && n <= MaxMoney }

// SaveCampaign creates a campaign for id=0 and replaces an existing one otherwise.
func (s *Service) SaveCampaign(ctx context.Context, id int64, name string, limit int64) (Campaign, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsRune(name, 0) || utf8.RuneCountInString(name) > 80 {
		return Campaign{}, ErrName
	}
	if !validMoney(limit) {
		return Campaign{}, ErrMoney
	}
	c := Campaign{ID: id, Name: name, Budget: limit}
	err := s.repo.Write(ctx, func(tx Tx) error {
		if id != 0 {
			prev, err := tx.Campaign(ctx, id)
			if err != nil {
				return err
			}
			if limit < prev.Spent {
				return ErrBudget
			}
			c.Spent = prev.Spent
		}
		var err error
		c, err = tx.SaveCampaign(ctx, c)
		return err
	})
	if err != nil {
		return Campaign{}, err
	}
	return c, nil
}

func (s *Service) SaveExpense(ctx context.Context, cid, id int64, description string, amount int64) (Expense, error) {
	description = strings.TrimSpace(description)
	if description == "" || strings.ContainsRune(description, 0) || utf8.RuneCountInString(description) > 120 {
		return Expense{}, ErrDescription
	}
	if !validMoney(amount) {
		return Expense{}, ErrMoney
	}
	e := Expense{ID: id, CampaignID: cid, Description: description, Amount: amount}
	err := s.repo.Write(ctx, func(tx Tx) error {
		c, err := tx.Campaign(ctx, cid)
		if err != nil {
			return err
		}
		available := c.Remaining()
		if id != 0 {
			prev, err := tx.Expense(ctx, cid, id)
			if err != nil {
				return err
			}
			// The new amount replaces the old one. Never count the same expense twice.
			available += prev.Amount
		}
		if amount > available {
			return ErrLimit
		}
		e, err = tx.SaveExpense(ctx, e)
		return err
	})
	if err != nil {
		return Expense{}, err
	}
	return e, nil
}
func (s *Service) DeleteCampaign(ctx context.Context, id int64) error {
	return s.repo.Write(ctx, func(tx Tx) error { return tx.DeleteCampaign(ctx, id) })
}
func (s *Service) DeleteExpense(ctx context.Context, cid, id int64) error {
	return s.repo.Write(ctx, func(tx Tx) error { return tx.DeleteExpense(ctx, cid, id) })
}
