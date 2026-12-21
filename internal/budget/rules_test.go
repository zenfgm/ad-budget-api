package budget

import (
	"context"
	"strings"
	"testing"
)

// Only storage is replaced. Every validation and spending decision is real.
type stub struct {
	Tx
	campaign Campaign
	expense  Expense
	writes   int
}

func (f *stub) Write(_ context.Context, fn func(Tx) error) error { return fn(f) }
func (f *stub) Campaign(_ context.Context, id int64) (Campaign, error) {
	if id != f.campaign.ID {
		return Campaign{}, ErrNotFound
	}
	return f.campaign, nil
}
func (f *stub) Expense(_ context.Context, cid, id int64) (Expense, error) {
	if id != f.expense.ID || cid != f.expense.CampaignID {
		return Expense{}, ErrNotFound
	}
	return f.expense, nil
}
func (f *stub) SaveExpense(_ context.Context, e Expense) (Expense, error) { f.writes++; return e, nil }
func (f *stub) SaveCampaign(_ context.Context, c Campaign) (Campaign, error) {
	f.writes++
	return c, nil
}
func fixture() *stub {
	return &stub{campaign: Campaign{1, "Зима", 100000, 30000}, expense: Expense{2, 1, "Баннер", 25000}}
}
func TestExpenseRules(t *testing.T) {
	for _, tc := range []struct {
		name            string
		cid, id, amount int64
		desc            string
		want            error
	}{
		{"exact balance", 1, 0, 70000, "Баннер", nil},
		{"over by one", 1, 0, 70001, "Баннер", ErrLimit},
		{"demonstration", 1, 0, 80000, "Баннер", ErrLimit},
		{"restore old amount", 1, 2, 95000, "Баннер", nil},
		{"update over budget", 1, 2, 95001, "Баннер", ErrLimit},
		{"zero", 1, 0, 0, "Баннер", ErrMoney},
		{"negative", 1, 0, -1, "Баннер", ErrMoney},
		{"too large", 1, 0, MaxMoney + 1, "Баннер", ErrMoney},
		{"empty", 1, 0, 10, "  ", ErrDescription},
		{"too long", 1, 0, 10, strings.Repeat("Я", 121), ErrDescription},
		{"unknown campaign", 8, 0, 1, "Баннер", ErrNotFound},
		{"unknown expense", 1, 7, 1, "Баннер", ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture()
			_, err := New(f).SaveExpense(context.Background(), tc.cid, tc.id, tc.desc, tc.amount)
			if err != tc.want || (err == nil && f.writes != 1) || (err != nil && f.writes != 0) {
				t.Fatalf("error %v, writes %d", err, f.writes)
			}
		})
	}
}
func TestCampaignLimits(t *testing.T) {
	for _, tc := range []struct {
		name      string
		id, limit int64
		title     string
		want      error
	}{
		{"trim", 0, 100, "  Зима ", nil},
		{"spent exactly", 1, 30000, "Зима", nil},
		{"below spent", 1, 29999, "Зима", ErrBudget},
		{"embedded null", 0, 100, "Тест\x00", ErrName},
		{"not found", 7, 100, "Зима", ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture()
			c, err := New(f).SaveCampaign(context.Background(), tc.id, tc.title, tc.limit)
			if err != tc.want || (err == nil && f.writes != 1) || (err != nil && f.writes != 0) {
				t.Fatalf("error %v, writes %d", err, f.writes)
			}
			if err == nil && (c.Name != "Зима" || c.Remaining() != map[int64]int64{0: 100, 1: 0}[tc.id]) {
				t.Fatalf("bad campaign: %+v", c)
			}
		})
	}
}
