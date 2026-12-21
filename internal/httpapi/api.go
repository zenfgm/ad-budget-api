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
	case errors.Is(err, badMethod):
		status, code = 405, "method_not_allowed"
	case errors.Is(err, badType):
		status, code = 415, "unsupported_media_type"
	case errors.Is(err, badID), errors.Is(err, badJSON), errors.Is(err, budget.ErrName), errors.Is(err, budget.ErrMoney):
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
	mux.HandleFunc(base, h.route(false))
	mux.HandleFunc(base+"/{id}", h.route(true))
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

func (h handler) route(item bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				send(w, r, failure(fmt.Errorf("handler panic: %v", v)))
			}
		}()
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		r.Body = http.MaxBytesReader(w, r.Body, 65536)
		out, err := h.handle(r.WithContext(ctx), item)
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
func (h handler) handle(r *http.Request, item bool) (response, error) {
	ctx := r.Context()
	var id int64
	var err error
	if item {
		id, err = parseID(r.PathValue("id"))
		if err != nil {
			return response{}, err
		}
	}
	switch {
	case r.Method == http.MethodGet && !item:
		cs, err := h.svc.Campaigns(ctx)
		if err != nil {
			return response{}, err
		}
		items := make([]campaignOutput, len(cs))
		for i, c := range cs {
			items[i] = campaignDTO(c)
		}
		return response{status: 200, body: items}, nil
	case r.Method == http.MethodGet:
		c, err := h.svc.Campaign(ctx, id)
		return response{status: 200, body: campaignDTO(c)}, err
	case r.Method == http.MethodPost && !item, r.Method == http.MethodPut && item:
		var in campaignInput
		if err := decode(r, &in); err != nil {
			return response{}, err
		}
		c, err := h.svc.SaveCampaign(ctx, id, in.Name, in.Budget)
		if err != nil {
			return response{}, err
		}
		out := response{status: 200, body: campaignDTO(c)}
		if !item {
			out.status = 201
			out.location = fmt.Sprintf("%s/%d", r.URL.Path, c.ID)
		}
		return out, nil
	case r.Method == http.MethodDelete && item:
		return response{status: 204}, h.svc.DeleteCampaign(ctx, id)
	default:
		return response{}, badMethod
	}
}
