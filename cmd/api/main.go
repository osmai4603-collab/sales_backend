package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/configs"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	"github.com/osmai4603-collab/sales_backend/internal/modules/payments"
	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/quotations"
	"github.com/osmai4603-collab/sales_backend/internal/modules/returns"
	"github.com/osmai4603-collab/sales_backend/internal/modules/sales_reporting"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/clock"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/osmai4603-collab/sales_backend/internal/platform/observability"
	"github.com/osmai4603-collab/sales_backend/internal/platform/server"
	"github.com/shopspring/decimal"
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
		return observability.CorrelationMiddleware(next)
	}, func(next http.Handler) http.Handler {
		return security.JWTClaimsMiddleware(next, []byte(cfg.JWTSecret))
	})

	httpServer.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		var metrics observability.Metrics
		_ = pool.Raw().QueryRow(r.Context(), `
			SELECT
			  COALESCE(COUNT(*) FILTER (WHERE status IN ('PENDING','PUBLISH_RETRY_WAIT','RECONCILIATION_REQUIRED')),0),
			  COALESCE(COUNT(*) FILTER (WHERE status='DLQ'),0)
			FROM integration_outbox`).Scan(&metrics.PendingOutbox, &metrics.DLQOutbox)
		_ = pool.Raw().QueryRow(r.Context(), `
			SELECT COALESCE(EXTRACT(EPOCH FROM (NOW()-MIN(created_at)))::bigint,0)
			FROM integration_outbox
			WHERE status IN ('PENDING','PUBLISH_RETRY_WAIT')`).Scan(&metrics.OutboxLagSeconds)
		_ = pool.Raw().QueryRow(r.Context(), `
			SELECT COUNT(*) FROM accounting_references
			WHERE accounting_status='RECONCILIATION_REQUIRED'`).Scan(&metrics.ReconciliationNeeded)
		observability.WritePrometheus(w, metrics)
	})

	customerFacade := customers.NewCustomerFacade()
	catalogService := catalog.NewCatalogService()
	pricingEngine := pricing.NewPricingEngine()
	quotationService := quotations.NewQuotationService(clock.SystemClock{})
	orderAudit := audit.NewPostgresRecorder(pool.Raw())
	orderOutbox := eventbus.New()
	if err := orders.RegisterEventListeners(orderOutbox); err != nil {
		log.Fatal(err)
	}
	if err := invoicing.RegisterReturnApprovalHandler(orderOutbox, orderOutbox, orderAudit); err != nil {
		log.Fatal(err)
	}
	if err := sales_reporting.RegisterProjectionHandlers(orderOutbox); err != nil {
		log.Fatal(err)
	}
	orderService := orders.NewPostgresOrderService(pool, orderOutbox, orderAudit)
	fulfillmentService := fulfillment.NewPostgresFulfillmentService(pool, orderOutbox, orderAudit)
	invoicingService := invoicing.NewPostgresInvoicingService(pool, orderOutbox, orderAudit)
	paymentService := payments.NewPostgresPaymentService(pool, orderOutbox, orderAudit)
	returnsService := returns.NewPostgresReturnsService(pool, orderOutbox, orderAudit)
	reportingQueries := sales_reporting.ReportingQueries{Pool: pool.Raw()}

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

	httpServer.HandleFunc("POST /api/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		var input orders.SalesOrder
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created, err := orderService.CreateOrder(r.Context(), &input)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	httpServer.HandleFunc("POST /api/v1/orders/{id}/confirm", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid order id", http.StatusBadRequest)
			return
		}
		confirmed, err := orderService.ConfirmOrder(r.Context(), id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, confirmed)
	})
	httpServer.HandleFunc("POST /api/v1/orders/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid order id", http.StatusBadRequest)
			return
		}
		var input struct {
			ApprovalType string    `json:"approval_type"`
			RequesterID  uuid.UUID `json:"requested_by"`
			ApproverID   uuid.UUID `json:"decided_by"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		approved, err := orderService.ApproveOrder(r.Context(), id, input.ApprovalType, input.RequesterID, input.ApproverID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, approved)
	})
	httpServer.HandleFunc("POST /api/v1/orders/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid order id", http.StatusBadRequest)
			return
		}
		cancelled, err := orderService.CancelOrder(r.Context(), id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, cancelled)
	})
	httpServer.HandleFunc("POST /api/v1/orders/{id}/deliveries", func(w http.ResponseWriter, r *http.Request) {
		orderID, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid order id", http.StatusBadRequest)
			return
		}
		var input struct {
			OrderStatus string                        `json:"order_status"`
			Delivery    fulfillment.Delivery          `json:"delivery"`
			Ordered     map[uuid.UUID]decimal.Decimal `json:"ordered"`
			Delivered   map[uuid.UUID]decimal.Decimal `json:"delivered"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created, err := fulfillmentService.RecordDelivery(r.Context(), orderID, input.OrderStatus, &input.Delivery, input.Ordered, input.Delivered)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	httpServer.HandleFunc("POST /api/v1/invoices", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Invoice invoicing.SalesInvoice `json:"invoice"`
			Policy  string                 `json:"policy"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created, err := invoicingService.CreateInvoice(r.Context(), &input.Invoice, input.Policy, nil, nil, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	httpServer.HandleFunc("POST /api/v1/invoices/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid invoice id", http.StatusBadRequest)
			return
		}
		var input struct {
			ApproverID uuid.UUID `json:"approver_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		approved, err := invoicingService.ApproveAndPostInvoice(r.Context(), id, input.ApproverID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, approved)
	})
	httpServer.HandleFunc("POST /api/v1/credit-notes", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			CreditNote invoicing.CreditNote    `json:"credit_note"`
			Original   *invoicing.SalesInvoice `json:"original"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created, err := invoicingService.IssueCreditNote(r.Context(), &input.CreditNote, input.Original)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	httpServer.HandleFunc("POST /api/v1/debit-notes", func(w http.ResponseWriter, r *http.Request) {
		var input invoicing.DebitNote
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created, err := invoicingService.IssueDebitNote(r.Context(), &input)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	httpServer.HandleFunc("POST /api/v1/payments", func(w http.ResponseWriter, r *http.Request) {
		var input payments.Payment
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created, err := paymentService.RecordPayment(r.Context(), &input)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	httpServer.HandleFunc("POST /api/v1/payments/{id}/allocate", func(w http.ResponseWriter, r *http.Request) {
		paymentID, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid payment id", http.StatusBadRequest)
			return
		}
		var input struct {
			Allocation                 payments.PaymentAllocation `json:"allocation"`
			CustomerID                 uuid.UUID                  `json:"customer_id"`
			CompanyID                  uuid.UUID                  `json:"company_id"`
			Currency, CommercialStatus string
			OpenBalance, Amount        decimal.Decimal
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		allocated, err := paymentService.AllocatePayment(r.Context(), paymentID, input.Allocation.ID, input.Allocation.InvoiceID, input.CustomerID, input.CompanyID, input.Currency, input.CommercialStatus, input.OpenBalance, input.Amount)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, allocated)
	})
	httpServer.HandleFunc("POST /api/v1/advances", func(w http.ResponseWriter, r *http.Request) {
		var input payments.Payment
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created, err := paymentService.RecordAdvance(r.Context(), &input)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	httpServer.HandleFunc("POST /api/v1/refunds", func(w http.ResponseWriter, r *http.Request) {
		var input payments.Refund
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created, err := paymentService.RecordRefund(r.Context(), &input)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	httpServer.HandleFunc("POST /api/v1/returns", func(w http.ResponseWriter, r *http.Request) {
		var input returns.SalesReturn
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created, err := returnsService.RequestReturn(r.Context(), &input, nil, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	httpServer.HandleFunc("POST /api/v1/returns/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid return id", http.StatusBadRequest)
			return
		}
		approved, err := returnsService.ApproveReturn(r.Context(), id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, approved)
	})
	httpServer.HandleFunc("POST /api/v1/returns/{id}/inspect", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid return id", http.StatusBadRequest)
			return
		}
		inspected, err := returnsService.InspectReturn(r.Context(), id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, inspected)
	})
	httpServer.HandleFunc("POST /api/v1/returns/{id}/complete", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid return id", http.StatusBadRequest)
			return
		}
		completed, err := returnsService.CompleteReturn(r.Context(), id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, completed)
	})
	httpServer.HandleFunc("POST /api/v1/returns/{id}/reject", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid return id", http.StatusBadRequest)
			return
		}
		rejected, err := returnsService.RejectReturn(r.Context(), id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, rejected)
	})
	httpServer.HandleFunc("GET /api/v1/reports/sales-summary", func(w http.ResponseWriter, r *http.Request) {
		scope, err := reportingScope(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
		if _, err := time.Parse("2006-01-02", from); err != nil {
			http.Error(w, "from must be YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		if _, err := time.Parse("2006-01-02", to); err != nil {
			http.Error(w, "to must be YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		result, err := reportingQueries.GetSalesSummary(r.Context(), scope.TenantID, scope.CompanyID, from, to)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
	httpServer.HandleFunc("GET /api/v1/reports/fulfillment-backlog", func(w http.ResponseWriter, r *http.Request) {
		scope, err := reportingScope(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		result, err := reportingQueries.GetFulfillmentBacklog(r.Context(), scope.TenantID, scope.CompanyID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
	httpServer.HandleFunc("GET /api/v1/reports/commercial-aging", func(w http.ResponseWriter, r *http.Request) {
		scope, err := reportingScope(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
		result, err := reportingQueries.GetCommercialAging(r.Context(), scope.TenantID, scope.CompanyID, page, pageSize)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})

	log.Printf("sales backend API listening on %s", cfg.Addr)
	if err := httpServer.RunUntilSignal(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func reportingScope(r *http.Request) (security.Scope, error) {
	if _, ok := security.FromContext(r.Context()); !ok {
		return security.Scope{}, security.ErrUnauthorized
	}
	if err := security.NewAuthorizer().Authorize(r.Context(), "sales.read"); err != nil {
		return security.Scope{}, err
	}
	return security.NewAuthorizer().ExtractScope(r.Context())
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
