// Package httpapi 把 billing 的用例挂到 HTTP 上。
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"example.com/clean/billing"
)

// invoiceResponse 是发票的响应体。
type invoiceResponse struct {
	ID       string `json:"id"`
	Customer string `json:"customer"`
	Cents    int64  `json:"cents"`
	Status   string `json:"status"`
}

// Handler 处理发票相关的请求。
type Handler struct {
	service *billing.Service
	repo    billing.Repository
	logger  *slog.Logger
}

// NewHandler 返回一个 Handler。
func NewHandler(service *billing.Service, repo billing.Repository, logger *slog.Logger) *Handler {
	return &Handler{service: service, repo: repo, logger: logger}
}

// Register 把路由注册到 mux。
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /invoices/{id}", h.get)
	mux.HandleFunc("POST /invoices/{id}/pay", h.pay)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	inv, err := h.repo.Invoice(r.Context(), r.PathValue("id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	resp := invoiceResponse{
		ID:       inv.ID,
		Customer: inv.Customer,
		Cents:    inv.Cents,
		Status:   inv.Status.String(),
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.logger.ErrorContext(r.Context(), "encode invoice", slog.Any("error", err))
	}
}

func (h *Handler) pay(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Pay(r.Context(), r.PathValue("id")); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, billing.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, billing.ErrNotOpen):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		h.logger.ErrorContext(r.Context(), "request failed", slog.String("path", r.URL.Path), slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}
