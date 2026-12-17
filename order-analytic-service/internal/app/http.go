package app

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/Egor-Pomidor-pdf/db_project/order-analytic-service/internal/application"
)

func Routes(s application.Service, key string, ping func(context.Context) error) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if ping(ctx) != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	for _, name := range []string{"revenue", "top-products", "cancellations", "payment-conversion", "delivery-time", "customer-activity", "unpaid-orders", "sales-dynamics"} {
		mux.HandleFunc("GET /order-analytics/"+name, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			if key == "" || subtle.ConstantTimeCompare([]byte(key), []byte(r.Header.Get("X-Analytics-Key"))) != 1 {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			params, err := url.ParseQuery(r.URL.RawQuery)
			if err != nil {
				http.Error(w, "invalid query", http.StatusBadRequest)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
			defer cancel()
			page, err := s.Run(ctx, name, params)
			if errors.Is(err, application.ErrInvalid) {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if err != nil {
				slog.Error("reading report", "report", name, "error", err)
				http.Error(w, "report unavailable", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(page); err != nil {
				slog.Warn("write response", "error", err)
			}
		})
	}
	return mux
}
