package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/osmai4603-collab/sales_backend/configs"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog"
	"github.com/osmai4603-collab/sales_backend/internal/modules/credit"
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
	securitypostgres "github.com/osmai4603-collab/sales_backend/internal/modules/security/postgres"
	"github.com/osmai4603-collab/sales_backend/internal/platform/clock"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/osmai4603-collab/sales_backend/internal/platform/observability"
	"github.com/osmai4603-collab/sales_backend/internal/platform/server"
	"github.com/osmai4603-collab/sales_backend/internal/transport/httpapi"
	httpmiddleware "github.com/osmai4603-collab/sales_backend/internal/transport/httpapi/middleware"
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

	// DB-backed RBAC: permissions are resolved from user_role_assignments/roles/
	// role_permissions/permissions with a short TTL cache.
	authorizer := security.NewAuthorizerWithResolver(securitypostgres.NewCachedPermissionResolver(pool.Raw(), 30*time.Second))

	httpServer := server.New(server.Config{
		Addr:              cfg.Addr,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		DrainDelay:        cfg.DrainDelay,
		ShutdownTimeout:   cfg.ShutdownTimeout,
	}, pool.Ping, func(next http.Handler) http.Handler {
		return httpmiddleware.JWTClaimsWithOptions(next, []byte(cfg.JWTSecret), httpmiddleware.JWTOptions{
			Issuer:   cfg.JWTIssuer,
			Audience: cfg.JWTAudience,
		})
	}, observability.CorrelationMiddlewareWithTenantExtractor(func(r *http.Request) (string, string, bool) {
		auth, ok := security.FromContext(r.Context())
		if !ok {
			return "", "", false
		}
		return auth.TenantID.String(), auth.CompanyID.String(), true
	}))

	customerFacade := customers.NewPostgresCustomerFacade(pool)
	catalogService := catalog.NewPostgresCatalogService(pool)
	customerReader := customers.NewPostgresCustomerReader()
	catalogReader := catalog.NewPostgresCatalogReader()
	pricingEngine := pricing.NewPostgresPricingEngine(pool, catalogReader)
	pricingReader := pricing.NewPostgresPricingReader()
	creditReader := credit.NewPostgresCreditReader()
	orderReader := orders.NewPostgresOrderReader(customerReader, catalogReader)
	deliveryReader := fulfillment.NewPostgresDeliveryReader(pool)
	invoiceReader := invoicing.NewPostgresInvoiceReader()
	quotationService := quotations.NewPostgresQuotationService(pool, clock.SystemClock{})
	orderAudit := audit.NewPostgresRecorder(pool)
	orderOutbox := eventbus.New()
	if err := integration.RegisterOutboxSubscriber(orderOutbox); err != nil {
		log.Fatal(err)
	}
	if err := orders.RegisterEventListeners(orderOutbox); err != nil {
		log.Fatal(err)
	}
	if err := invoicing.RegisterReturnApprovalHandler(orderOutbox, orderOutbox, orderAudit, customerReader, orderReader); err != nil {
		log.Fatal(err)
	}
	if err := sales_reporting.RegisterProjectionHandlers(orderOutbox); err != nil {
		log.Fatal(err)
	}
	orderService := orders.NewPostgresOrderService(pool, orderOutbox, orderAudit, customerReader, catalogReader, pricingReader, creditReader, authorizer)
	fulfillmentService := fulfillment.NewPostgresFulfillmentService(pool, orderOutbox, orderAudit, orderReader)
	invoicingService := invoicing.NewPostgresInvoicingService(pool, orderOutbox, orderAudit, orderReader, customerReader, authorizer)
	paymentService := payments.NewPostgresPaymentService(pool, orderOutbox, orderAudit, customerReader, invoiceReader)
	returnsService := returns.NewPostgresReturnsService(pool, orderOutbox, orderAudit, invoiceReader, deliveryReader, orderReader)
	reportingQueries := sales_reporting.ReportingQueries{DB: pool}

	httpapi.RegisterRoutes(httpServer.HandleFunc, httpapi.RouteDependencies{
		Authorizer:       authorizer,
		AuthService:      securitypostgres.NewAuthService(pool.Raw()),
		IssueToken: func(user security.AuthenticatedUser) (string, int64, error) {
			return httpmiddleware.IssueJWT(user, []byte(cfg.JWTSecret), httpmiddleware.JWTOptions{Issuer: cfg.JWTIssuer, Audience: cfg.JWTAudience}, cfg.JWTTTL)
		},
		UnitOfWork:       pool,
		MetricsReader:    integration.NewMetricsReader(pool),
		CustomerFacade:   customerFacade,
		CatalogService:   catalogService,
		PricingEngine:    pricingEngine,
		QuotationService: quotationService,
		OrderService:     orderService,
		Fulfillment:      fulfillmentService,
		Invoicing:        invoicingService,
		Payments:         paymentService,
		Returns:          returnsService,
		Reporting:        reportingQueries,
	})

	log.Printf("sales backend API listening on %s", cfg.Addr)
	if err := httpServer.RunUntilSignal(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
