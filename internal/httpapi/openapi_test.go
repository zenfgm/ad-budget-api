package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"adbudget/internal/httpapi"
)

type documentedOperation struct {
	ID          string                     `json:"operationId"`
	Responses   map[string]json.RawMessage `json:"responses"`
	RequestBody struct {
		Content map[string]struct {
			Example json.RawMessage `json:"example"`
		} `json:"content"`
	} `json:"requestBody"`
}

// Use the published examples to exercise each documented method against SQLite.
func TestOpenAPIExamples(t *testing.T) {
	api, _ := setup(t)
	site := httpapi.Site(api)
	var spec struct {
		OpenAPI string                                    `json:"openapi"`
		Paths   map[string]map[string]documentedOperation `json:"paths"`
	}
	raw := call(t, site, "GET", "/openapi.json", "", 200)
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		t.Fatal(err)
	}
	if spec.OpenAPI != "3.0.3" {
		t.Fatalf("unexpected version %q", spec.OpenAPI)
	}

	const one = base + "/{id}"
	const expenses = one + "/expenses"
	const expense = expenses + "/{eid}"
	cases := []struct {
		method, path string
		status       int
	}{
		{"POST", base, 201}, {"GET", base, 200}, {"GET", one, 200}, {"PUT", one, 200},
		{"POST", expenses, 201}, {"GET", expenses, 200}, {"GET", expense, 200},
		{"PUT", expense, 200}, {"DELETE", expense, 204}, {"DELETE", one, 204},
	}
	count := 0
	for _, methods := range spec.Paths {
		count += len(methods)
	}
	if count != len(cases) {
		t.Fatalf("expected %d operations, got %d", len(cases), count)
	}
	seen := make(map[string]bool)
	for _, step := range cases {
		op := spec.Paths[step.path][strings.ToLower(step.method)]
		if op.ID == "" || seen[op.ID] {
			t.Fatalf("missing or duplicate operation: %s %s", step.method, step.path)
		}
		seen[op.ID] = true
		if _, ok := op.Responses[strconv.Itoa(step.status)]; !ok {
			t.Fatalf("%s: missing status %d", op.ID, step.status)
		}
		path := strings.NewReplacer("{id}", "1", "{eid}", "1").Replace(step.path)
		input := string(op.RequestBody.Content["application/json"].Example)
		got := call(t, site, step.method, path, input, step.status)
		if step.status != 204 && !json.Valid([]byte(got)) {
			t.Fatalf("%s: expected JSON, got %s", op.ID, got)
		}
	}
}

func TestDocumentationAssets(t *testing.T) {
	site := httpapi.Site(http.NotFoundHandler())
	for path, typ := range map[string]string{
		"/docs": "text/html", "/docs.js": "text/javascript", "/docs.css": "text/css", "/openapi.json": "application/json",
	} {
		w := httptest.NewRecorder()
		site.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || w.Body.Len() == 0 || !strings.HasPrefix(w.Header().Get("Content-Type"), typ) {
			t.Errorf("invalid asset %s (status %d)", path, w.Code)
		}
	}
}
