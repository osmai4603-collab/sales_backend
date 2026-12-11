package contract

import (
	"os"
	"regexp"
	"testing"
)

func TestP2P3OpenAPIRoutesMatchSource(t *testing.T) {
	routesSource, err := os.ReadFile("../../internal/transport/httpapi/routes.go")
	if err != nil {
		t.Fatal(err)
	}
	openAPI, err := os.ReadFile("../../docs/openapi/v1/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}

	paths := []string{
		"POST /api/v1/customers",
		"POST /api/v1/quotations",
		"POST /api/v1/orders",
		"POST /api/v1/orders/{id}/deliveries",
		"POST /api/v1/invoices",
		"POST /api/v1/refunds",
		"POST /api/v1/returns",
		"GET /api/v1/uoms",
		"GET /api/v1/customers",
		"GET /api/v1/customers/{id}",
		"GET /api/v1/quotations",
		"GET /api/v1/quotations/{id}",
		"GET /api/v1/orders",
		"GET /api/v1/orders/{id}",
		"GET /api/v1/deliveries",
		"GET /api/v1/deliveries/{id}",
		"GET /api/v1/invoices",
		"GET /api/v1/invoices/{id}",
		"GET /api/v1/payments",
		"GET /api/v1/payments/{id}",
		"GET /api/v1/returns",
		"GET /api/v1/returns/{id}",
	}

	for _, route := range paths {
		if !regexp.MustCompile(regexp.QuoteMeta(route)).Match(routesSource) {
			t.Errorf("route missing from routes.go: %s", route)
		}
		methodPath := regexp.MustCompile(`^([^ ]+) (.+)$`).FindStringSubmatch(route)
		if len(methodPath) != 3 {
			t.Fatalf("invalid route fixture: %s", route)
		}
		path := "  " + methodPath[2] + ":"
		if !regexp.MustCompile(regexp.QuoteMeta(path)).Match(openAPI) {
			t.Errorf("path missing from openapi.yaml: %s", methodPath[2])
		}
	}
}
