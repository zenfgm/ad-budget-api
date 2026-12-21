package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"adbudget/internal/budget"
	"adbudget/internal/httpapi"
	"adbudget/internal/repository"
)

func setup(t *testing.T) (http.Handler, *repository.SQLite) {
	t.Helper()
	db, err := repository.Open(context.Background(), filepath.Join(t.TempDir(), "demo.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return httpapi.New(budget.New(db)), db
}

func call(t *testing.T, h http.Handler, method, path, body string, want int) string {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	got := w.Body.String()
	if w.Code != want {
		t.Fatalf("%s %s got %d, want %d: %s", method, path, w.Code, want, got)
	}
	if want == 201 {
		var row struct{ ID int }
		if json.Unmarshal(w.Body.Bytes(), &row) != nil || row.ID <= 0 || w.Header().Get("Location") != path+"/"+strconv.Itoa(row.ID) {
			t.Fatal(w.Header(), got)
		}
	}
	if want == 204 && got != "" {
		t.Fatalf("DELETE body %s", got)
	}
	if want >= 400 {
		var problem struct{ Code, Message string }
		if json.Unmarshal(w.Body.Bytes(), &problem) != nil || problem.Code == "" || problem.Message == "" {
			t.Fatal(got)
		}
	}
	return got
}

const base = "/api/campaigns"
const campaign = base + "/1"
const winter = `{"name":"Зима","budget":100000}`

func TestCampaignLifecycle(t *testing.T) {
	h, _ := setup(t)
	call(t, h, "POST", base, winter, 201)
	if got := call(t, h, "GET", base, "", 200); !strings.Contains(got, "Зима") {
		t.Fatal(got)
	}
	call(t, h, "PUT", campaign, `{"name":"Весна","budget":125000}`, 200)
	if got := call(t, h, "GET", campaign, "", 200); !strings.Contains(got, "Весна") || !strings.Contains(got, "125000") {
		t.Fatal(got)
	}
	call(t, h, "DELETE", campaign, "", 204)
	call(t, h, "GET", campaign, "", 404)
	if got := call(t, h, "GET", base, "", 200); strings.TrimSpace(got) != "[]" {
		t.Fatal(got)
	}
}
func TestInvalidRequests(t *testing.T) {
	h, _ := setup(t)
	for _, s := range []string{"{", winter + winter, `{"name":"A","budget":3.4}`, `{"name":"A","budget":1,"bogus":1}`, `{}`} {
		call(t, h, "POST", base, s, 400)
	}
	call(t, h, "POST", base, "", 415)
	call(t, h, "GET", base+"/0", "", 400)
	call(t, h, "GET", base+"/abc", "", 400)
	call(t, h, "GET", "/api/invalid", "", 404)
	call(t, h, "PATCH", campaign, "", 405)
}
func TestHiddenDatabaseError(t *testing.T) {
	h, db := setup(t)
	db.Close()
	if s := call(t, h, "GET", base, "", 500); strings.Contains(s, "sql:") {
		t.Fatal(s)
	}
}
