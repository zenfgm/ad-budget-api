// Package budget defines the campaign rules and storage contracts.
package budget

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

const MaxMoney int64 = 1_000_000_000_000

var (
	ErrNotFound = errors.New("Ресурс не найден")
	ErrName     = errors.New("Название кампании должно содержать от 1 до 80 символов")
	ErrMoney    = errors.New("Укажите целую сумму от 1 до 1 000 000 000 000 тенге")
)

type Campaign struct {
	ID     int64
	Name   string
	Budget int64
}

type Reader interface {
	Campaign(context.Context, int64) (Campaign, error)
	Campaigns(context.Context) ([]Campaign, error)
}

type Tx interface {
	Reader
	SaveCampaign(context.Context, Campaign) (Campaign, error)
	DeleteCampaign(context.Context, int64) error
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
			_, err := tx.Campaign(ctx, id)
			if err != nil {
				return err
			}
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

func (s *Service) DeleteCampaign(ctx context.Context, id int64) error {
	return s.repo.Write(ctx, func(tx Tx) error { return tx.DeleteCampaign(ctx, id) })
}
