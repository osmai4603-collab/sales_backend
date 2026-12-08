package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/configs"
	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/quotations"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/clock"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/server"
)

func main() {
	cfg, err := configs.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	httpServer := server.New(server.Config{
		Addr:              cfg.Addr,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		DrainDelay:        cfg.DrainDelay,
		ShutdownTimeout:   cfg.ShutdownTimeout,
	}, pool.Ping, func(next http.Handler) http.Handler {
		return security.JWTClaimsMiddleware(next, []byte(cfg.JWTSecret))
	})

	customerFacade := customers.NewCustomerFacade()
	catalogService := catalog.NewCatalogService()
	pricingEngine := pricing.NewPricingEngine()
	quotationService := quotations.NewQuotationService(clock.SystemClock{})

	httpServer.HandleFunc("POST /api/v1/customers", func(w http.ResponseWriter, r *http.Request) {
		var input customers.CreateCustomer
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		profile, err := customerFacade.CreateCustomer(r.Context(), input)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, profile)
	})
	httpServer.HandleFunc("GET /api/v1/customers/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid customer id", http.StatusBadRequest)
			return
		}
		profile, err := customerFacade.GetCustomerProfile(r.Context(), id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, profile)
	})
	httpServer.HandleFunc("PATCH /api/v1/customers/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid customer id", http.StatusBadRequest)
			return
		}
		var input struct {
			Status customers.Status `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		profile, err := customerFacade.ChangeCustomerStatus(r.Context(), id, input.Status)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusOK, profile)
	})

	httpServer.HandleFunc("POST /api/v1/products", func(w http.ResponseWriter, r *http.Request) {
		var input catalog.CreateProduct
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		item, err := catalogService.CreateProduct(r.Context(), input)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, item)
	})
	httpServer.HandleFunc("GET /api/v1/products/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid product id", http.StatusBadRequest)
			return
		}
		item, err := catalogService.GetProduct(r.Context(), id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, item)
	})
	httpServer.HandleFunc("GET /api/v1/products", func(w http.ResponseWriter, r *http.Request) {
		items, err := catalogService.GetSellableItems(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, items)
	})

	httpServer.HandleFunc("POST /api/v1/pricing/quotes", func(w http.ResponseWriter, r *http.Request) {
		var input pricing.PricingRequest
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		breakdown, err := pricingEngine.QuoteLines(r.Context(), input)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusOK, breakdown)
	})

	httpServer.HandleFunc("POST /api/v1/quotations", func(w http.ResponseWriter, r *http.Request) {
		var input quotations.Quotation
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created, err := quotationService.CreateQuotation(r.Context(), input)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	httpServer.HandleFunc("POST /api/v1/quotations/{id}/confirm", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid quotation id", http.StatusBadRequest)
			return
		}
		confirmed, err := quotationService.ConfirmQuotation(r.Context(), id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, confirmed)
	})

	log.Printf("sales backend API listening on %s", cfg.Addr)
	if err := httpServer.RunUntilSignal(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
