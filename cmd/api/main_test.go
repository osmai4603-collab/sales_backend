package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/observability"
	"github.com/osmai4603-collab/sales_backend/internal/transport/httpapi"
	httpmiddleware "github.com/osmai4603-collab/sales_backend/internal/transport/httpapi/middleware"
)

func TestCorrelationMiddlewareLogsAuthenticatedTenantScope(t *testing.T) {
	secret := []byte("correlation-test-secret")
	tenantID := uuid.New()
	companyID := uuid.New()
	now := time.Now()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":    uuid.NewString(),
		"tenant_id":  tenantID.String(),
		"company_id": companyID.String(),
		"roles":      []string{"Sales Manager"},
		"iat":        now.Unix(),
		"exp":        now.Add(time.Hour).Unix(),
	}).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	previousOutput := log.Writer()
	previousFlags := log.Flags()
	log.SetOutput(&output)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(previousOutput)
		log.SetFlags(previousFlags)
	})

	handler := observability.CorrelationMiddlewareWithTenantExtractor(func(r *http.Request) (string, string, bool) {
		auth, ok := security.FromContext(r.Context())
		if !ok {
			return "", "", false
		}
		return auth.TenantID.String(), auth.CompanyID.String(), true
	})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	handler = httpmiddleware.JWTClaims(handler, secret)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusNoContent)
	}
	for _, field := range []string{
		`"tenant_id":"` + tenantID.String() + `"`,
		`"company_id":"` + companyID.String() + `"`,
		`"event":"http_request"`,
	} {
		if !strings.Contains(output.String(), field) {
			t.Errorf("log output does not contain %s: %s", field, output.String())
		}
	}
}

func TestAPIWriteRoutesRejectUnauthorizedRoles(t *testing.T) {
	source, err := os.ReadFile("../../internal/transport/httpapi/routes.go")
	if err != nil {
		t.Fatal(err)
	}

	unprotectedRoute := regexp.MustCompile(`register\("(GET|POST|PATCH|PUT|DELETE) (/api/v1/[^"]+)"`)
	for _, match := range unprotectedRoute.FindAllSubmatch(source, -1) {
		path := string(match[2])
		// Public authentication endpoint; intentionally unauthenticated.
		if path == "/api/v1/auth/login" {
			continue
		}
		t.Fatalf("API route bypasses authorization registrar: %s", match[0])
	}
	routeRegistration := regexp.MustCompile(`registerAPIHandler\("(GET|POST|PATCH|PUT|DELETE) (/api/v1/[^"]+)",\s*"([^"]+)"`)
	routes := routeRegistration.FindAllSubmatch(source, -1)
	if len(routes) == 0 {
		t.Fatal("no authorized API routes found")
	}

	type route struct {
		pattern    string
		path       string
		method     string
		permission string
	}
	apiRoutes := make([]route, 0, len(routes))
	mux := http.NewServeMux()
	for _, match := range routes {
		method, path, permission := string(match[1]), string(match[2]), string(match[3])
		apiRoutes = append(apiRoutes, route{
			pattern: method + " " + path,
			path:    strings.ReplaceAll(path, "{id}", "test-id"),
			method:  method, permission: permission,
		})
		httpapi.RegisterAPIHandler(func(pattern string, handler http.HandlerFunc) {
			mux.HandleFunc(pattern, handler)
		}, security.NewAuthorizer(), method+" "+path, permission, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	}

	secret := []byte("authorization-test-secret")
	roles := []string{"Sales Auditor", "Cashier", "Integration Operator"}
	for _, apiRoute := range apiRoutes {
		if apiRoute.permission == "sales.read" {
			continue
		}
		for _, role := range roles {
			if role == "Cashier" && apiRoute.permission == "sales.payment.record" {
				continue
			}
			t.Run(apiRoute.pattern+"/"+role, func(t *testing.T) {
				now := time.Now()
				token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"user_id": uuid.NewString(), "tenant_id": uuid.NewString(), "company_id": uuid.NewString(),
					"roles": []string{role},
					"iat":   now.Unix(),
					"exp":   now.Add(time.Hour).Unix(),
				}).SignedString(secret)
				if err != nil {
					t.Fatal(err)
				}
				req := httptest.NewRequest(apiRoute.method, apiRoute.path, nil)
				req.Header.Set("Authorization", "Bearer "+token)
				rec := httptest.NewRecorder()
				httpmiddleware.JWTClaims(mux, secret).ServeHTTP(rec, req)

				if rec.Code != http.StatusForbidden {
					t.Fatalf("got status %d, want %d", rec.Code, http.StatusForbidden)
				}
			})
		}
	}

}

func TestMainOnlyWiresHTTPTransport(t *testing.T) {
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}

	for _, forbidden := range []string{
		"RegisterAPIHandler(",
		"http.Error(",
		"ReadMetrics(",
		"SELECT ",
		"err.Error()",
	} {
		if strings.Contains(string(source), forbidden) {
			t.Errorf("main.go contains transport implementation %q", forbidden)
		}
	}
}
