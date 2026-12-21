package httpapi_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"adbudget/internal/httpapi"
)

func TestDemoPage(t *testing.T) {
	api, _ := setup(t)
	h := httpapi.Site(api)
	for _, page := range []string{"/", "/docs"} {
		if !strings.Contains(call(t, h, "GET", page, "", 200), `href="/demo"`) {
			t.Errorf("missing link to demo on %s", page)
		}
	}
	html := call(t, h, "GET", "/demo", "", 200)
	for _, file := range []string{"/demo.js", "/demo.css"} {
		if !strings.Contains(html, file) || call(t, h, "GET", file, "", 200) == "" {
			t.Errorf("missing demo asset %s", file)
		}
	}
}

func TestDemoIsolation(t *testing.T) {
	api, _ := setup(t)
	h := httpapi.Site(api)
	create := func(path, body string) string {
		t.Helper()
		result := call(t, h, "POST", path, body, 201)
		var row struct{ ID int }
		if err := json.Unmarshal([]byte(result), &row); err != nil {
			t.Fatal(err)
		}
		return path + "/" + strconv.Itoa(row.ID)
	}
	const demo = `{"name":"Зимняя распродажа","budget":100000}`
	const search = `{"description":"Поиск","amount":30000}`

	// Same name and expense as the demo. Only the IDs distinguish these records.
	original := create(base, demo)
	oldExpense := create(original+"/expenses", search)
	before := call(t, h, "GET", base, "", 200)
	beforeExpense := call(t, h, "GET", oldExpense, "", 200)

	for range 2 {
		current := create(base, demo)
		list := current + "/expenses"
		item := create(list, search)
		balance := func(want int) {
			t.Helper()
			body := call(t, h, "GET", current, "", 200)
			var row struct{ Remaining int }
			if err := json.Unmarshal([]byte(body), &row); err != nil || row.Remaining != want {
				t.Fatalf("expected %d remaining, got %s", want, body)
			}
		}
		balance(70000)
		failure := call(t, h, "POST", list, `{"description":"Видео","amount":80000}`, 400)
		if !strings.Contains(failure, `"limit_exceeded"`) {
			t.Fatal(failure)
		}
		balance(70000)
		call(t, h, "PUT", item, `{"description":"Поиск","amount":40000}`, 200)
		balance(60000)
		call(t, h, "DELETE", item, "", 204)
		balance(100000)
		call(t, h, "DELETE", current, "", 204)
		call(t, h, "GET", current, "", 404)
		if call(t, h, "GET", base, "", 200) != before || call(t, h, "GET", oldExpense, "", 200) != beforeExpense {
			t.Fatal("demo changed existing data")
		}
	}
}
