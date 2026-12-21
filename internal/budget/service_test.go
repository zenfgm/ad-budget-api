package budget

import (
	"context"
	"strings"
	"testing"
)

func TestCampaignValidation(t *testing.T) {
	tests := []struct {
		name   string
		budget int64
		want   error
	}{
		{"    ", 100, ErrName},
		{strings.Repeat("Я", 81), 100, ErrName},
		{"Весна", 0, ErrMoney},
		{"Весна", -50, ErrMoney},
		{"Весна", MaxMoney + 1, ErrMoney},
	}
	for _, tc := range tests {
		_, err := New(nil).SaveCampaign(context.Background(), 0, tc.name, tc.budget)
		if err != tc.want {
			t.Errorf("name %q, budget %d: got %v, want %v", tc.name, tc.budget, err, tc.want)
		}
	}
}
