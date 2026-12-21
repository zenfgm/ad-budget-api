// Package httpapi translates HTTP requests and responses. SQL lives in repository.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"time"

	"adbudget/internal/budget"
)

type Operations interface {
	Campaigns(context.Context) ([]budget.Campaign, error)
	Campaign(context.Context, int64) (budget.Campaign, error)
	SaveCampaign(context.Context, int64, string, int64) (budget.Campaign, error)
	DeleteCampaign(context.Context, int64) error
	Expenses(context.Context, int64) ([]budget.Expense, error)
	Expense(context.Context, int64, int64) (budget.Expense, error)
	SaveExpense(context.Context, int64, int64, string, int64) (budget.Expense, error)
	DeleteExpense(context.Context, int64, int64) error
}
type handler struct{ svc Operations }
type response struct {
	status   int
	body     any
	location string
}

var (
	badID     = errors.New("Идентификатор должен быть положительным целым числом")
	badJSON   = errors.New("Проверьте поля и типы в JSON. Суммы указываются в целых тенге")
	badType   = errors.New("Укажите Content-Type application/json")
	badMethod = errors.New("Метод для этого адреса не поддерживается")
)

func failure(err error) response {
	status, code, message := 400, "invalid_request", err.Error()
	switch {
	case errors.Is(err, budget.ErrNotFound):
		status, code = 404, "not_found"
	case errors.Is(err, budget.ErrLimit):
		code = "limit_exceeded"
	case errors.Is(err, budget.ErrBudget):
		code = "budget_below_spent"
	case errors.Is(err, badMethod):
		status, code = 405, "method_not_allowed"
	case errors.Is(err, badType):
		status, code = 415, "unsupported_media_type"
	case errors.Is(err, badID), errors.Is(err, badJSON), errors.Is(err, budget.ErrName), errors.Is(err, budget.ErrDescription), errors.Is(err, budget.ErrMoney):
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		status, code, message = 408, "timeout", "Запрос прерван"
	default:
		slog.Error("request failed", "error", err)
		status, code, message = 500, "internal_error", "Внутренняя ошибка сервера"
	}
	return response{status: status, body: problem{code, message}}
}
func New(svc Operations) http.Handler {
	h := handler{svc}
	mux := http.NewServeMux()
	const base = "/api/campaigns"
	const expenses = base + "/{id}/expenses"
	mux.HandleFunc(base, h.route(false, false))
	mux.HandleFunc(base+"/{id}", h.route(false, true))
	mux.HandleFunc(expenses, h.route(true, false))
	mux.HandleFunc(expenses+"/{eid}", h.route(true, true))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { send(w, r, failure(budget.ErrNotFound)) })
	return mux
}

func send(w http.ResponseWriter, r *http.Request, out response) {
	w.Header().Set("Cache-Control", "no-store")
	if out.location != "" {
		w.Header().Set("Location", out.location)
	}
	if out.body != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	}
	w.WriteHeader(out.status)
	if out.body != nil {
		_ = json.NewEncoder(w).Encode(out.body)
	}
	slog.Info("http", "method", r.Method, "path", r.URL.Path, "status", out.status)
}

func (h handler) route(expenses, item bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				send(w, r, failure(fmt.Errorf("handler panic: %v", v)))
			}
		}()
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		r.Body = http.MaxBytesReader(w, r.Body, 65536)
		out, err := h.handle(r.WithContext(ctx), expenses, item)
		if err != nil {
			if errors.Is(err, badMethod) {
				if item {
					w.Header().Set("Allow", "GET, PUT, DELETE")
				} else {
					w.Header().Set("Allow", "GET, POST")
				}
			}
			out = failure(err)
		}
		send(w, r, out)
	}
}
func parseID(raw string) (int64, error) {
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 1 {
		return 0, badID
	}
	return n, nil
}
func decode(r *http.Request, value any) error {
	typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || typ != "application/json" {
		return badType
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(value) != nil || dec.Decode(new(any)) != io.EOF {
		return badJSON
	}
	return nil
}
func (h handler) handle(r *http.Request, expenses, item bool) (response, error) {
	var cid, eid int64
	var err error
	if item || expenses {
		if cid, err = parseID(r.PathValue("id")); err != nil {
			return response{}, err
		}
	}
	if item && expenses {
		if eid, err = parseID(r.PathValue("eid")); err != nil {
			return response{}, err
		}
	}
	switch {
	case r.Method == http.MethodGet:
		return h.read(r.Context(), expenses, item, cid, eid)
	case r.Method == http.MethodPost && !item, r.Method == http.MethodPut && item:
		return h.save(r, expenses, cid, eid)
	case r.Method == http.MethodDelete && item:
		if expenses {
			err = h.svc.DeleteExpense(r.Context(), cid, eid)
		} else {
			err = h.svc.DeleteCampaign(r.Context(), cid)
		}
		return response{status: 204}, err
	default:
		return response{}, badMethod
	}
}
func (h handler) read(ctx context.Context, expenses, item bool, cid, eid int64) (response, error) {
	out := response{status: 200}
	switch {
	case expenses && item:
		e, err := h.svc.Expense(ctx, cid, eid)
		out.body = expenseDTO(e)
		return out, err
	case expenses:
		es, err := h.svc.Expenses(ctx, cid)
		rows := make([]expenseOutput, len(es))
		for i, e := range es {
			rows[i] = expenseDTO(e)
		}
		out.body = rows
		return out, err
	case item:
		c, err := h.svc.Campaign(ctx, cid)
		out.body = campaignDTO(c)
		return out, err
	default:
		cs, err := h.svc.Campaigns(ctx)
		rows := make([]campaignOutput, len(cs))
		for i, c := range cs {
			rows[i] = campaignDTO(c)
		}
		out.body = rows
		return out, err
	}
}
func (h handler) save(r *http.Request, expenses bool, cid, eid int64) (response, error) {
	var id int64
	out := response{status: 200}
	if expenses {
		var in expenseInput
		if err := decode(r, &in); err != nil {
			return response{}, err
		}
		e, err := h.svc.SaveExpense(r.Context(), cid, eid, in.Description, in.Amount)
		if err != nil {
			return response{}, err
		}
		id, out.body = e.ID, expenseDTO(e)
	} else {
		var in campaignInput
		if err := decode(r, &in); err != nil {
			return response{}, err
		}
		c, err := h.svc.SaveCampaign(r.Context(), cid, in.Name, in.Budget)
		if err != nil {
			return response{}, err
		}
		id, out.body = c.ID, campaignDTO(c)
	}
	if r.Method == http.MethodPost {
		out.status = 201
		out.location = fmt.Sprintf("%s/%d", r.URL.Path, id)
	}
	return out, nil
}
