package architecture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

const projectPrefix = "github.com/osmai4603-collab/sales_backend"
const modulePrefix = "github.com/osmai4603-collab/sales_backend/internal/modules/"

var allowedDependencies = map[string]map[string]bool{
	"customers":       {"security": true, "audit": true},
	"catalog":         {"security": true, "audit": true},
	"pricing":         {"catalog": true, "customers": true, "security": true},
	"credit":          {"customers": true, "security": true},
	"quotations":      {"customers": true, "catalog": true, "pricing": true, "security": true, "audit": true},
	"orders":          {"customers": true, "catalog": true, "pricing": true, "credit": true, "quotations": true, "security": true, "audit": true},
	"fulfillment":     {"orders": true, "security": true, "audit": true},
	"invoicing":       {"orders": true, "fulfillment": true, "pricing": true, "customers": true, "security": true, "audit": true},
	"payments":        {"customers": true, "invoicing": true, "security": true, "audit": true},
	"returns":         {"orders": true, "fulfillment": true, "invoicing": true, "security": true, "audit": true},
	"integration":     {},
	"sales_reporting": {},
	"audit":           {},
	"security":        {},
}

var commercialModules = map[string]bool{
	"customers": true, "catalog": true, "pricing": true, "quotations": true,
	"credit": true, "orders": true, "fulfillment": true, "invoicing": true,
	"payments": true, "returns": true,
}

func TestModuleBoundaries(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatalf("get test working directory: %v", err)
	}
	cfg := &packages.Config{
		Dir:  root + "/../..",
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports | packages.NeedDeps,
	}
	pkgs, err := packages.Load(cfg,
		"./cmd/...",
		"./internal/...",
		"./integration/...",
	)
	if err != nil {
		t.Fatalf("load module packages: %v", err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("scanned Go packages contain load errors")
	}

	if len(pkgs) == 0 {
		t.Fatal("no Go packages found")
	}

	for _, pkg := range pkgs {
		sourceModule, ok := moduleName(pkg.PkgPath)

		if isDomainPackage(pkg.PkgPath) {
			for importPath := range pkg.Imports {
				if isForbiddenDomainImport(importPath) {
					t.Errorf("domain purity violation: %s imports %s", pkg.PkgPath, importPath)
				}
			}
		}

		for importPath := range pkg.Imports {
			if strings.HasPrefix(pkg.PkgPath, projectPrefix+"/internal/platform/") &&
				strings.HasPrefix(importPath, modulePrefix) {
				t.Errorf("reverse dependency violation: platform package %s imports module %s", pkg.PkgPath, importPath)
			}

			if ok && strings.HasPrefix(importPath, projectPrefix+"/internal/platform/observability") {
				t.Errorf("module infrastructure violation: %s imports observability package %s", pkg.PkgPath, importPath)
			}

			if !ok {
				continue
			}

			targetModule, isModuleImport := moduleName(importPath)
			if !isModuleImport {
				continue
			}
			if targetModule == sourceModule {
				continue
			}

			if sourceModule == "integration" || sourceModule == "sales_reporting" {
				t.Errorf("sink isolation violation: %s imports module %s", pkg.PkgPath, targetModule)
				continue
			}

			allowed, known := allowedDependencies[sourceModule]
			if !known {
				t.Errorf("unknown source module %q in %s", sourceModule, pkg.PkgPath)
				continue
			}
			if !allowed[targetModule] {
				t.Errorf("DAG violation: %s imports %s", pkg.PkgPath, importPath)
			}

			if commercialModules[sourceModule] && (targetModule == "integration" || targetModule == "sales_reporting") {
				t.Errorf("sink isolation violation: %s imports %s", pkg.PkgPath, importPath)
			}
			if (sourceModule == "security" || sourceModule == "audit") && commercialModules[targetModule] {
				t.Errorf("cross-cutting leaf violation: %s imports %s", pkg.PkgPath, importPath)
			}
		}
	}
}

func moduleName(importPath string) (string, bool) {
	if !strings.HasPrefix(importPath, modulePrefix) {
		return "", false
	}
	remainder := strings.TrimPrefix(importPath, modulePrefix)
	name, _, _ := strings.Cut(remainder, "/")
	return name, name != ""
}

func isForbiddenDomainImport(importPath string) bool {
	return importPath == "github.com/jackc/pgx/v5" ||
		strings.HasPrefix(importPath, "github.com/jackc/pgx/v5/") ||
		importPath == "database/sql" ||
		importPath == "net/http"
}

func isDomainPackage(packagePath string) bool {
	if strings.Contains(packagePath, "/internal/domain") {
		return true
	}
	remainder, ok := strings.CutPrefix(packagePath, modulePrefix)
	if !ok {
		return false
	}
	module, _, found := strings.Cut(remainder, "/")
	return found == false && module != ""
}

var sqlTableReferencePattern = regexp.MustCompile(`(?i)\b(?:from|join|update|insert\s+into|delete\s+from)\s+(?:only\s+)?(?:public\.)?([a-zA-Z_][a-zA-Z0-9_]*)`)

var tableOwners = map[string]string{
	"customers":                  "customers",
	"customer_addresses":         "customers",
	"customer_contacts":          "customers",
	"products":                   "catalog",
	"product_categories":         "catalog",
	"units_of_measure":           "catalog",
	"discount_rules":             "pricing",
	"price_lists":                "pricing",
	"price_list_items":           "pricing",
	"quotations":                 "quotations",
	"quotation_lines":            "quotations",
	"credit_limits":              "credit",
	"credit_exposure_snapshots":  "credit",
	"sales_orders":               "orders",
	"sales_order_lines":          "orders",
	"order_approvals":            "orders",
	"deliveries":                 "fulfillment",
	"delivery_lines":             "fulfillment",
	"sales_invoices":             "invoicing",
	"sales_invoice_lines":        "invoicing",
	"credit_notes":               "invoicing",
	"credit_note_lines":          "invoicing",
	"debit_notes":                "invoicing",
	"debit_note_lines":           "invoicing",
	"payments":                   "payments",
	"payment_allocations":        "payments",
	"refunds":                    "payments",
	"sales_returns":              "returns",
	"sales_return_lines":         "returns",
	"roles":                      "security",
	"permissions":                "security",
	"role_permissions":           "security",
	"user_role_assignments":      "security",
	"audit_logs":                 "audit",
	"document_state_transitions": "audit",
	"integration_outbox":         "integration",
	"integration_attempts":       "integration",
	"accounting_references":      "integration",
	"sales_report_projections":   "sales_reporting",
	"processed_reporting_events": "sales_reporting",
}

func TestTableOwnershipContainment(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatalf("get test working directory: %v", err)
	}
	root = filepath.Clean(root + "/../..")

	scanRoots := []string{
		filepath.Join(root, "cmd"),
		filepath.Join(root, "internal"),
		filepath.Join(root, "integration"),
	}

	for _, scanRoot := range scanRoots {
		err := filepath.Walk(scanRoot, func(path string, info os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}

			relativePath, relErr := filepath.Rel(root, path)
			if relErr == nil {
				relativePath = filepath.ToSlash(relativePath)
				// Read-model queries and projections may combine owned tables;
				// application adapters must go through the owning module's reader.
				if strings.Contains(relativePath, "/internal/queries/") ||
					strings.Contains(relativePath, "/internal/projections/") {
					return nil
				}
			}

			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}

			sourceModule := moduleOwnerForPath(root, path)
			ast.Inspect(file, func(node ast.Node) bool {
				literal, ok := node.(*ast.BasicLit)
				if !ok || literal.Kind != token.STRING {
					return true
				}
				value, err := strconv.Unquote(literal.Value)
				if err != nil {
					return true
				}
				for _, match := range sqlTableReferencePattern.FindAllStringSubmatch(value, -1) {
					if len(match) < 2 {
						continue
					}
					table := strings.ToLower(match[1])
					owner, owned := tableOwners[table]
					if !owned {
						continue
					}
					if sourceModule == "" || sourceModule != owner {
						t.Errorf("table ownership violation: %s references %s owned by %s", path, table, owner)
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", scanRoot, err)
		}
	}
}

func TestReaderImplementationsAreInPostgresAdapters(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatalf("get test working directory: %v", err)
	}
	root = filepath.Clean(root + "/../..")

	readerOwners := map[string]string{
		"GetCustomerRef":             "customers",
		"GetActiveCustomerForOrder":  "customers",
		"GetCustomerPaymentSnapshot": "customers",
		"ResolveProductUnits":        "catalog",
		"GetCustomerCreditState":     "credit",
		"ResolveLinePrice":           "pricing",
		"GetMaximumRoleDiscount":     "pricing",
		"GetInvoiceSnapshotTx":       "invoicing",
		"GetCreditNoteSnapshotTx":    "invoicing",
		"GetDeliverySnapshotTx":      "fulfillment",
		"GetOrderSnapshotTx":         "orders",
		"AddDeliveredQuantitiesTx":   "orders",
	}
	foundMethods := make(map[string]int, len(readerOwners))

	err = filepath.Walk(filepath.Join(root, "internal/modules"), func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		relativePath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relativePath = filepath.ToSlash(relativePath)
		ast.Inspect(file, func(node ast.Node) bool {
			function, ok := node.(*ast.FuncDecl)
			if !ok || function.Recv == nil {
				return true
			}
			owner, isReaderMethod := readerOwners[function.Name.Name]
			if !isReaderMethod {
				return true
			}
			expectedPath := "internal/modules/" + owner + "/internal/adapters/postgres/"
			if !strings.HasPrefix(relativePath, expectedPath) {
				t.Errorf("reader implementation %s must live under %s, found %s", function.Name.Name, expectedPath, relativePath)
				return true
			}
			foundMethods[function.Name.Name]++
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk module sources: %v", err)
	}
	for method := range readerOwners {
		if foundMethods[method] != 1 {
			t.Errorf("expected exactly one %s implementation in its owner's Postgres adapter, found %d", method, foundMethods[method])
		}
	}
}

func moduleOwnerForPath(root, path string) string {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return ""
	}
	relative = filepath.ToSlash(relative)
	const prefix = "internal/modules/"
	if !strings.HasPrefix(relative, prefix) {
		return ""
	}
	remainder := strings.TrimPrefix(relative, prefix)
	module, _, _ := strings.Cut(remainder, "/")
	return module
}
