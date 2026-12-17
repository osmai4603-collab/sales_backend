package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	"github.com/osmai4603-collab/sales_backend/internal/modules/payments"
	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/quotations"
	"github.com/osmai4603-collab/sales_backend/internal/modules/returns"
	"github.com/osmai4603-collab/sales_backend/internal/modules/sales_reporting"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/observability"
	httpmiddleware "github.com/osmai4603-collab/sales_backend/internal/transport/httpapi/middleware"
	"github.com/shopspring/decimal"
)

type TokenIssuer func(user security.AuthenticatedUser) (token string, expiresIn int64, err error)

type RouteDependencies struct {
	Authorizer       security.Authorizer
	AuthService      security.AuthService
	IssueToken       TokenIssuer
	UnitOfWork       db.UnitOfWork
	MetricsReader    integration.MetricsReader
	CustomerFacade   customers.CustomerFacade
	CatalogService   catalog.CatalogService
	PricingEngine    pricing.PricingEngine
	QuotationService quotations.QuotationService
	OrderService     orders.OrderService
	Fulfillment      fulfillment.FulfillmentService
	Invoicing        invoicing.InvoicingService
	Payments         payments.PaymentService
	Returns          returns.ReturnsService
	Reporting        sales_reporting.ReportingQueries
}

func RegisterRoutes(
	register func(string, http.HandlerFunc),
	dependencies RouteDependencies,
) {
	registerAPIHandler := func(pattern, permission string, handler http.HandlerFunc) {
		RegisterAPIHandler(register, dependencies.Authorizer, pattern, permission, handler)
	}
	var idempotencyStore httpmiddleware.IdempotencyStore
	if dependencies.UnitOfWork != nil {
		idempotencyStore = httpmiddleware.NewPostgresIdempotencyStore(dependencies.UnitOfWork)
	}
	registerIdempotentAPIHandler := func(pattern, permission string, handler http.HandlerFunc) {
		RegisterAPIHandler(register, dependencies.Authorizer, pattern, permission, httpmiddleware.Idempotency(idempotencyStore, pattern, handler).ServeHTTP)
	}

	customerFacade := dependencies.CustomerFacade
	catalogService := dependencies.CatalogService
	pricingEngine := dependencies.PricingEngine
	quotationService := dependencies.QuotationService
	orderService := dependencies.OrderService
	fulfillmentService := dependencies.Fulfillment
	invoicingService := dependencies.Invoicing
	paymentService := dependencies.Payments
	returnsService := dependencies.Returns
	reportingQueries := dependencies.Reporting

	register("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		if dependencies.AuthService == nil || dependencies.IssueToken == nil {
			WriteClientError(w, r, http.StatusInternalServerError, "internal_error", "authentication unavailable")
			return
		}
		var input struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid request body")
			return
		}
		input.Username = strings.TrimSpace(input.Username)
		if input.Username == "" || input.Password == "" {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "username and password are required")
			return
		}
		user, err := dependencies.AuthService.Authenticate(r.Context(), input.Username, input.Password)
		if err != nil {
			if errors.Is(err, security.ErrUnauthorized) {
				WriteClientError(w, r, http.StatusUnauthorized, "unauthorized", "invalid username or password")
				return
			}
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		token, expiresIn, err := dependencies.IssueToken(user)
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"access_token": token,
			"token_type":   "Bearer",
			"expires_in":   expiresIn,
			"user":         user,
		})
	})

	registerAPIHandler("GET /metrics", "integration.read", func(w http.ResponseWriter, r *http.Request) {
		var metrics observability.Metrics
		if dependencies.MetricsReader == nil {
			log.Printf("read API metrics: metrics reader is not configured")
			http.Error(w, "metrics unavailable", http.StatusInternalServerError)
			return
		}
		integrationMetrics, err := dependencies.MetricsReader.ReadMetrics(r.Context())
		if err != nil {
			log.Printf("read API metrics: %v", err)
			http.Error(w, "metrics unavailable", http.StatusInternalServerError)
			return
		}
		metrics.PendingOutbox = integrationMetrics.PendingOutbox
		metrics.DLQOutbox = integrationMetrics.DLQOutbox
		metrics.OutboxLagSeconds = integrationMetrics.OutboxLagSeconds
		metrics.ReconciliationNeeded = integrationMetrics.ReconciliationNeeded
		observability.WritePrometheus(w, metrics)
	})

	registerIdempotentAPIHandler("POST /api/v1/customers", "sales.create", func(w http.ResponseWriter, r *http.Request) {
		var input customers.CreateCustomer
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		profile, err := customerFacade.CreateCustomer(r.Context(), input)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, profile)
	})
	registerAPIHandler("GET /api/v1/customers", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		pagination, err := ParsePagination(r)
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid pagination")
			return
		}
		items, total, err := customerFacade.ListCustomers(r.Context(), r.URL.Query().Get("status"), pagination.Q, pagination.Page, pagination.PageSize)
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"page": pagination.Page, "page_size": pagination.PageSize, "total": total, "items": items})
	})
	registerAPIHandler("GET /api/v1/customers/{id}", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid customer id")
			return
		}
		profile, err := customerFacade.GetCustomerProfile(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, profile)
	})
	registerAPIHandler("PATCH /api/v1/customers/{id}/status", "sales.modify", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid customer id")
			return
		}
		var input struct {
			Status customers.Status `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		profile, err := customerFacade.ChangeCustomerStatus(r.Context(), id, input.Status)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusOK, profile)
	})

	registerAPIHandler("POST /api/v1/products", "sales.modify", func(w http.ResponseWriter, r *http.Request) {
		var input catalog.CreateProduct
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		item, err := catalogService.CreateProduct(r.Context(), input)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, item)
	})
	registerAPIHandler("GET /api/v1/products/{id}", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid product id")
			return
		}
		item, err := catalogService.GetProduct(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, item)
	})
	registerAPIHandler("GET /api/v1/uoms", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		uoms, err := catalogService.ListUOMs(r.Context())
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, uoms)
	})
	registerAPIHandler("GET /api/v1/products", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		items, err := catalogService.GetSellableItems(r.Context())
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, items)
	})

	registerAPIHandler("POST /api/v1/pricing/quotes", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		var input pricing.PricingRequest
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		breakdown, err := pricingEngine.QuoteLines(r.Context(), input)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusOK, breakdown)
	})

	registerAPIHandler("GET /api/v1/quotations", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		pagination, err := ParsePagination(r)
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid pagination")
			return
		}
		var customerID uuid.UUID
		if raw := r.URL.Query().Get("customer_id"); raw != "" {
			customerID, err = uuid.Parse(raw)
			if err != nil {
				WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid customer id")
				return
			}
		}
		items, total, err := quotationService.ListQuotations(r.Context(), customerID, pagination.Status, pagination.Q, pagination.Page, pagination.PageSize)
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"page": pagination.Page, "page_size": pagination.PageSize, "total": total, "items": items})
	})
	registerAPIHandler("GET /api/v1/quotations/{id}", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid quotation id")
			return
		}
		quotation, err := quotationService.GetQuotationSnapshot(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, quotation)
	})
	registerIdempotentAPIHandler("POST /api/v1/quotations", "sales.create", func(w http.ResponseWriter, r *http.Request) {
		var input quotations.Quotation
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		created, err := quotationService.CreateQuotation(r.Context(), input)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	registerAPIHandler("POST /api/v1/quotations/{id}/confirm", "sales.modify", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid quotation id")
			return
		}
		confirmed, err := quotationService.ConfirmQuotation(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, confirmed)
	})

	registerAPIHandler("GET /api/v1/orders", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		pagination, err := ParsePagination(r)
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid pagination")
			return
		}
		items, total, err := orderService.ListOrders(r.Context(), pagination.Status, pagination.Page, pagination.PageSize)
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"page": pagination.Page, "page_size": pagination.PageSize, "total": total, "items": items})
	})
	registerAPIHandler("GET /api/v1/orders/{id}", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid order id")
			return
		}
		order, err := orderService.GetOrderSnapshot(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, order)
	})
	registerIdempotentAPIHandler("POST /api/v1/orders", "sales.create", func(w http.ResponseWriter, r *http.Request) {
		var input orders.SalesOrder
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		created, err := orderService.CreateOrder(r.Context(), &input)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	registerAPIHandler("POST /api/v1/orders/{id}/confirm", "sales.modify", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid order id")
			return
		}
		confirmed, err := orderService.ConfirmOrder(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, confirmed)
	})
	registerAPIHandler("POST /api/v1/orders/{id}/approve", "sales.approve", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid order id")
			return
		}
		var input struct {
			ApprovalType string    `json:"approval_type"`
			RequesterID  uuid.UUID `json:"requested_by"`
			ApproverID   uuid.UUID `json:"decided_by"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		approved, err := orderService.ApproveOrder(r.Context(), id, input.ApprovalType, input.RequesterID, input.ApproverID)
		if err != nil {
			WriteError(w, r, err, http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, approved)
	})
	registerAPIHandler("POST /api/v1/orders/{id}/cancel", "sales.modify", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid order id")
			return
		}
		cancelled, err := orderService.CancelOrder(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, cancelled)
	})
	registerAPIHandler("GET /api/v1/deliveries", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		pagination, err := ParsePagination(r)
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid pagination")
			return
		}
		var orderID uuid.UUID
		if raw := r.URL.Query().Get("order_id"); raw != "" {
			orderID, err = uuid.Parse(raw)
			if err != nil {
				WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid order id")
				return
			}
		}
		items, total, err := fulfillmentService.ListDeliveries(r.Context(), orderID, pagination.Page, pagination.PageSize)
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"page": pagination.Page, "page_size": pagination.PageSize, "total": total, "items": items})
	})
	registerAPIHandler("GET /api/v1/deliveries/{id}", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid delivery id")
			return
		}
		delivery, err := fulfillmentService.GetDelivery(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, delivery)
	})
	registerIdempotentAPIHandler("POST /api/v1/orders/{id}/deliveries", "sales.modify", func(w http.ResponseWriter, r *http.Request) {
		orderID, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid order id")
			return
		}
		var input struct {
			Delivery fulfillment.Delivery `json:"delivery"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		created, err := fulfillmentService.RecordDelivery(r.Context(), fulfillment.RecordDeliveryCommand{
			OrderID: orderID, Delivery: &input.Delivery,
		})
		if err != nil {
			WriteError(w, r, err, http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	registerAPIHandler("GET /api/v1/invoices", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		pagination, err := ParsePagination(r)
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid pagination")
			return
		}
		items, total, err := invoicingService.ListInvoices(r.Context(), pagination.Status, pagination.Page, pagination.PageSize)
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"page": pagination.Page, "page_size": pagination.PageSize, "total": total, "items": items})
	})
	registerAPIHandler("GET /api/v1/invoices/{id}", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid invoice id")
			return
		}
		invoice, err := invoicingService.GetInvoiceSummary(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, invoice)
	})
	registerIdempotentAPIHandler("POST /api/v1/invoices", "sales.create", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Invoice invoicing.SalesInvoice `json:"invoice"`
			Policy  string                 `json:"policy"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		created, err := invoicingService.CreateInvoice(r.Context(), &input.Invoice, input.Policy)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	registerAPIHandler("POST /api/v1/invoices/{id}/approve", "sales.approve", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid invoice id")
			return
		}
		var input struct {
			ApproverID uuid.UUID `json:"approver_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		approved, err := invoicingService.ApproveAndPostInvoice(r.Context(), id, input.ApproverID)
		if err != nil {
			WriteError(w, r, err, http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, approved)
	})
	registerAPIHandler("POST /api/v1/credit-notes", "sales.modify", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			CreditNote invoicing.CreditNote    `json:"credit_note"`
			Original   *invoicing.SalesInvoice `json:"original"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		created, err := invoicingService.IssueCreditNote(r.Context(), &input.CreditNote, input.Original)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	registerAPIHandler("POST /api/v1/debit-notes", "sales.modify", func(w http.ResponseWriter, r *http.Request) {
		var input invoicing.DebitNote
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		created, err := invoicingService.IssueDebitNote(r.Context(), &input)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	registerAPIHandler("POST /api/v1/payments", "sales.payment.record", func(w http.ResponseWriter, r *http.Request) {
		var input payments.Payment
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		created, err := paymentService.RecordPayment(r.Context(), &input)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	registerAPIHandler("GET /api/v1/payments", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		pagination, err := ParsePagination(r)
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid pagination")
			return
		}
		items, total, err := paymentService.ListPayments(r.Context(), pagination.Status, pagination.Page, pagination.PageSize)
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"page": pagination.Page, "page_size": pagination.PageSize, "total": total, "items": items})
	})
	registerAPIHandler("GET /api/v1/payments/{id}", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid payment id")
			return
		}
		payment, err := paymentService.GetPayment(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, payment)
	})
	registerAPIHandler("POST /api/v1/payments/{id}/allocate", "sales.payment.record", func(w http.ResponseWriter, r *http.Request) {
		paymentID, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid payment id")
			return
		}
		var input struct {
			InvoiceID    uuid.UUID       `json:"invoice_id"`
			Amount       decimal.Decimal `json:"amount"`
			AllocationID uuid.UUID       `json:"allocation_id,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		if input.AllocationID == uuid.Nil {
			input.AllocationID = uuid.New()
		}
		allocated, err := paymentService.AllocatePayment(r.Context(), paymentID, input.AllocationID, input.InvoiceID, input.Amount)
		if err != nil {
			WriteError(w, r, err, http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, allocated)
	})
	registerAPIHandler("POST /api/v1/advances", "sales.payment.record", func(w http.ResponseWriter, r *http.Request) {
		var input payments.Payment
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		created, err := paymentService.RecordAdvance(r.Context(), &input)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	registerIdempotentAPIHandler("POST /api/v1/refunds", "sales.modify", func(w http.ResponseWriter, r *http.Request) {
		var input payments.Refund
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		created, err := paymentService.RecordRefund(r.Context(), &input)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	registerAPIHandler("GET /api/v1/returns", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		pagination, err := ParsePagination(r)
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid pagination")
			return
		}
		items, total, err := returnsService.ListReturns(r.Context(), pagination.Status, pagination.Page, pagination.PageSize)
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"page": pagination.Page, "page_size": pagination.PageSize, "total": total, "items": items})
	})
	registerAPIHandler("GET /api/v1/returns/{id}", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid return id")
			return
		}
		ret, err := returnsService.GetReturnSummary(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, ret)
	})
	registerIdempotentAPIHandler("POST /api/v1/returns", "sales.create", func(w http.ResponseWriter, r *http.Request) {
		var input returns.SalesReturn
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			WriteError(w, r, err, http.StatusBadRequest)
			return
		}
		created, err := returnsService.RequestReturn(r.Context(), &input)
		if err != nil {
			WriteError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	registerAPIHandler("POST /api/v1/returns/{id}/approve", "sales.approve", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid return id")
			return
		}
		approved, err := returnsService.ApproveReturn(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, approved)
	})
	registerAPIHandler("POST /api/v1/returns/{id}/inspect", "sales.modify", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid return id")
			return
		}
		inspected, err := returnsService.InspectReturn(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, inspected)
	})
	registerAPIHandler("POST /api/v1/returns/{id}/complete", "sales.modify", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid return id")
			return
		}
		completed, err := returnsService.CompleteReturn(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, completed)
	})
	registerAPIHandler("POST /api/v1/returns/{id}/reject", "sales.approve", func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "invalid return id")
			return
		}
		rejected, err := returnsService.RejectReturn(r.Context(), id)
		if err != nil {
			WriteError(w, r, err, http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, rejected)
	})
	registerAPIHandler("GET /api/v1/reports/sales-summary", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		scope, err := reportingScope(r, dependencies.Authorizer)
		if err != nil {
			WriteError(w, r, err, http.StatusForbidden)
			return
		}
		from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
		if _, err := time.Parse("2006-01-02", from); err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "from must be YYYY-MM-DD")
			return
		}
		if _, err := time.Parse("2006-01-02", to); err != nil {
			WriteClientError(w, r, http.StatusBadRequest, "bad_request", "to must be YYYY-MM-DD")
			return
		}
		result, err := reportingQueries.GetSalesSummary(r.Context(), scope.TenantID, scope.CompanyID, from, to)
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
	registerAPIHandler("GET /api/v1/reports/fulfillment-backlog", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		scope, err := reportingScope(r, dependencies.Authorizer)
		if err != nil {
			WriteError(w, r, err, http.StatusForbidden)
			return
		}
		result, err := reportingQueries.GetFulfillmentBacklog(r.Context(), scope.TenantID, scope.CompanyID)
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
	registerAPIHandler("GET /api/v1/reports/commercial-aging", "sales.read", func(w http.ResponseWriter, r *http.Request) {
		scope, err := reportingScope(r, dependencies.Authorizer)
		if err != nil {
			WriteError(w, r, err, http.StatusForbidden)
			return
		}
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
		result, err := reportingQueries.GetCommercialAging(r.Context(), scope.TenantID, scope.CompanyID, page, pageSize)
		if err != nil {
			WriteError(w, r, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})

}

func reportingScope(r *http.Request, authorizer security.Authorizer) (security.Scope, error) {
	if _, ok := security.FromContext(r.Context()); !ok {
		return security.Scope{}, security.ErrUnauthorized
	}
	if err := authorizer.Authorize(r.Context(), "sales.read"); err != nil {
		return security.Scope{}, err
	}
	return authorizer.ExtractScope(r.Context())
}

func RegisterAPIHandler(register func(string, http.HandlerFunc), authorizer security.Authorizer, pattern, permission string, handler http.HandlerFunc) {
	protected := httpmiddleware.Authorization(authorizer, permission, handler)
	register(pattern, protected.ServeHTTP)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
