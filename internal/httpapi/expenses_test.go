package httpapi_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCampaignBudget(t *testing.T) {
	h, _ := setup(t)
	const list = campaign + "/expenses"
	const expense = list + "/1"
	remaining := func(want int64) {
		t.Helper()
		got := call(t, h, "GET", campaign, "", 200)
		var c struct {
			Remaining     *int64
			Spent, Budget int64
		}
		if err := json.Unmarshal([]byte(got), &c); err != nil || c.Remaining == nil || *c.Remaining != want || c.Budget != 100000 || c.Spent != 100000-want {
			t.Fatalf("want %d remaining, got %s", want, got)
		}
	}
	call(t, h, "POST", base, winter, 201)
	remaining(100000)
	call(t, h, "POST", list, `{"description":"Поиск","amount":30000}`, 201)
	remaining(70000)
	if got := call(t, h, "POST", list, `{"description":"Видео","amount":80000}`, 400); !strings.Contains(got, "limit_exceeded") {
		t.Fatal(got)
	}
	remaining(70000)
	call(t, h, "PUT", expense, `{"description":"Поиск","amount":40000}`, 200)
	remaining(60000)
	call(t, h, "PUT", campaign, `{"name":"Зима","budget":39999}`, 400)
	remaining(60000)
	call(t, h, "PUT", expense, `{"description":"Поиск","amount":100000}`, 200)
	remaining(0)
	call(t, h, "DELETE", expense, "", 204)
	remaining(100000)
	call(t, h, "GET", expense, "", 404)
}
