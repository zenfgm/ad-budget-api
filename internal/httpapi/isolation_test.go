package httpapi_test

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExpenseCannotCrossCampaigns(t *testing.T) {
	h, _ := setup(t)
	for _, name := range []string{"One", "Two"} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", base, strings.NewReader(`{"name":"`+name+`","budget":100}`))
		r.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(w, r)
		if w.Code != 201 {
			t.Fatal(w.Body.String())
		}
	}
	call(t, h, "POST", campaign+"/expenses", `{"description":"Клик","amount":70}`, 201)
	wrong := base + "/2/expenses/1"
	call(t, h, "GET", wrong, "", 404)
	call(t, h, "PUT", wrong, `{"description":"Клик","amount":1}`, 404)
	call(t, h, "DELETE", wrong, "", 404)
	if got := call(t, h, "GET", campaign, "", 200); !strings.Contains(got, `"remaining":30`) {
		t.Fatal(got)
	}
}
