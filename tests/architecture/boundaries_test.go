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

		if isStrictDomainPackage(pkg.PkgPath) {
			for importPath := range pkg.Imports {
				if isForbiddenDomainImport(importPath) {
					t.Errorf("domain purity violation: %s imports %s", pkg.PkgPath, importPath)
				}
			}
		}
		if isModuleRootPackage(pkg.PkgPath) {
			for importPath := range pkg.Imports {
				if isForbiddenModuleRootImport(importPath) {
					t.Errorf("module root purity violation: %s imports %s", pkg.PkgPath, importPath)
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
		importPath == "net/http" ||
		strings.HasPrefix(importPath, "net/http/") ||
		importPath == "os" ||
		strings.HasPrefix(importPath, projectPrefix+"/internal/platform/")
}

func isForbiddenModuleRootImport(importPath string) bool {
	return importPath == "github.com/jackc/pgx/v5/pgxpool" ||
		strings.HasPrefix(importPath, "github.com/jackc/pgx/v5/pgxpool/") ||
		importPath == "net/http" ||
		strings.HasPrefix(importPath, "net/http/")
}

func isStrictDomainPackage(packagePath string) bool {
	return strings.Contains(packagePath, "/internal/domain")
}

func isModuleRootPackage(packagePath string) bool {
	remainder, ok := strings.CutPrefix(packagePath, modulePrefix)
	if !ok {
		return false
	}
	module, _, found := strings.Cut(remainder, "/")
	return found == false && module != ""
}

var sqlTableReferencePattern = regexp.MustCompile(`(?i)\b(?:from|join|update|insert\s+into|delete\s+from)\s+(?:only\s+)?(?:public\.)?([a-zA-Z_][a-zA-Z0-9_]*)`)
var sqlQueryPattern = regexp.MustCompile(`(?is)^\s*(?:select\b.*?\bfrom\b|insert\s+into\b|update\s+[a-z_][a-z0-9_]*\s+set\b|delete\s+from\b|with\b[\s\S]*?\b(?:select\b.*?\bfrom\b|insert\s+into\b|update\s+[a-z_][a-z0-9_]*\s+set\b|delete\s+from\b))`)
var cteNamePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bwith\s+(?:recursive\s+)?([a-zA-Z_][a-zA-Z0-9_]*)\s*(?:\([^)]*\)\s*)?as\s*\(`),
	regexp.MustCompile(`(?i),\s*([a-zA-Z_][a-zA-Z0-9_]*)\s*(?:\([^)]*\)\s*)?as\s*\(`),
}

func TestModuleRootsContainNoSQLQueries(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatalf("get test working directory: %v", err)
	}
	root = filepath.Clean(root + "/../..")
	modulesRoot := filepath.Join(root, "internal", "modules")
	sqlBoundaryModules := map[string]bool{
		"customers": true,
		"catalog":   true,
		"orders":    true,
	}

	err = filepath.Walk(modulesRoot, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		relativePath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		parts := strings.Split(filepath.ToSlash(relativePath), "/")
		if len(parts) != 4 || !sqlBoundaryModules[parts[2]] {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			literal, ok := node.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			query, err := strconv.Unquote(literal.Value)
			if err == nil && sqlQueryPattern.MatchString(query) {
				t.Errorf("module root SQL violation: %s contains a SQL query; move it to internal/adapters/postgres", relativePath)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("scan module roots for SQL: %v", err)
	}
}

func TestSQLQueryDetection(t *testing.T) {
	if !sqlQueryPattern.MatchString("  SELECT id FROM customers WHERE id=$1") {
		t.Fatal("SELECT query was not detected")
	}
	if !sqlQueryPattern.MatchString("UPDATE products SET is_sellable=false") {
		t.Fatal("UPDATE query was not detected")
	}
	if !sqlQueryPattern.MatchString("WITH active AS (SELECT id FROM customers) SELECT id FROM active") {
		t.Fatal("CTE query was not detected")
	}
	if sqlQueryPattern.MatchString("the selected customer was updated") {
		t.Fatal("plain text was incorrectly detected as SQL")
	}
}

func TestModuleRootsDoNotExposeInMemoryServiceConstructors(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatalf("get test working directory: %v", err)
	}
	root = filepath.Clean(root + "/../..")
	modulesRoot := filepath.Join(root, "internal", "modules")
	forbiddenConstructors := map[string]bool{
		"NewCustomerFacade": true,
		"NewCatalogService": true,
		"NewOrderService":   true,
	}

	err = filepath.Walk(modulesRoot, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		relativePath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if len(strings.Split(filepath.ToSlash(relativePath), "/")) != 4 {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if ok && function.Recv == nil && forbiddenConstructors[function.Name.Name] {
				t.Errorf("module root %s exposes in-memory service constructor %s", relativePath, function.Name.Name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan module roots for in-memory constructors: %v", err)
	}
}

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
	"auth_users":                 "security",
	"audit_logs":                 "audit",
	"document_state_transitions": "audit",
	"integration_outbox":         "integration",
	"integration_attempts":       "integration",
	"accounting_references":      "integration",
	"sales_report_projections":   "sales_reporting",
	"processed_reporting_events": "sales_reporting",
	"sales_reporting_outbox":     "sales_reporting",
	"http_idempotency_keys":      "httpapi",
}

func TestTableOwnershipContainment(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatalf("get test working directory: %v", err)
	}
	root = filepath.Clean(root + "/../..")

	migrationFiles, err := filepath.Glob(filepath.Join(root, "migrations", "*.sql"))
	if err != nil {
		t.Fatalf("glob migration files: %v", err)
	}
	if len(migrationFiles) == 0 {
		t.Fatal("no migration files found")
	}
	migrationTablePattern := regexp.MustCompile(`(?i)\bcreate\s+table\s+(?:if\s+not\s+exists\s+)?([a-zA-Z_][a-zA-Z0-9_]*)`)
	for _, migrationFile := range migrationFiles {
		content, err := os.ReadFile(migrationFile)
		if err != nil {
			t.Fatalf("read migration %s: %v", migrationFile, err)
		}
		for _, match := range migrationTablePattern.FindAllSubmatch(content, -1) {
			table := strings.ToLower(string(match[1]))
			if _, registered := tableOwners[table]; !registered {
				t.Errorf("migration table %s in %s is missing from tableOwners", table, filepath.Base(migrationFile))
			}
		}
	}

	scanRoots := []string{
		filepath.Join(root, "cmd"),
		filepath.Join(root, "internal"),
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
				for _, violation := range ownedTableReferences(value, sourceModule) {
					table, owner := violation.table, violation.owner
					t.Errorf("table ownership violation: %s references %s owned by %s", path, table, owner)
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

var acceptedCrossModuleForeignKeys = map[string]bool{
	"credit_limits:customer_id:customers":              true,
	"price_lists:customer_id:customers":                true,
	"price_list_items:product_id:products":             true,
	"price_list_items:uom_id:units_of_measure":         true,
	"quotations:customer_id:customers":                 true,
	"quotation_lines:product_id:products":              true,
	"quotation_lines:uom_id:units_of_measure":          true,
	"sales_orders:customer_id:customers":               true,
	"sales_orders:quotation_id:quotations":             true,
	"sales_order_lines:product_id:products":            true,
	"sales_order_lines:uom_id:units_of_measure":        true,
	"deliveries:order_id:sales_orders":                 true,
	"delivery_lines:order_line_id:sales_order_lines":   true,
	"sales_invoices:customer_id:customers":             true,
	"sales_invoices:order_id:sales_orders":             true,
	"payment_allocations:invoice_id:sales_invoices":    true,
	"refunds:customer_id:customers":                    true,
	"refunds:credit_note_id:credit_notes":              true,
	"payments:customer_id:customers":                   true,
	"sales_returns:original_invoice_id:sales_invoices": true,
	"sales_returns:delivery_id:deliveries":             true,
}

var migrationCreateTablePattern = regexp.MustCompile(`(?i)\bcreate\s+table\s+(?:if\s+not\s+exists\s+)?([a-zA-Z_][a-zA-Z0-9_]*)\s*\(`)
var migrationForeignKeyPattern = regexp.MustCompile(`(?im)^\s*([a-zA-Z_][a-zA-Z0-9_]*)\s+[^,\n]*?\breferences\s+(?:public\.)?([a-zA-Z_][a-zA-Z0-9_]*)\b`)

func TestAcceptedCrossModuleForeignKeys(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatalf("get test working directory: %v", err)
	}
	root = filepath.Clean(root + "/../..")

	migrationFiles, err := filepath.Glob(filepath.Join(root, "migrations", "*.sql"))
	if err != nil {
		t.Fatalf("glob migration files: %v", err)
	}

	found := make(map[string]bool)
	for _, migrationFile := range migrationFiles {
		content, err := os.ReadFile(migrationFile)
		if err != nil {
			t.Fatalf("read migration %s: %v", migrationFile, err)
		}

		currentTable := ""
		for _, line := range strings.Split(string(content), "\n") {
			if tableMatch := migrationCreateTablePattern.FindStringSubmatch(line); tableMatch != nil {
				currentTable = strings.ToLower(tableMatch[1])
			}
			if currentTable == "" {
				continue
			}

			sourceOwner, sourceOwned := tableOwners[currentTable]
			if !sourceOwned {
				currentTable = ""
				continue
			}

			for _, fkMatch := range migrationForeignKeyPattern.FindAllStringSubmatch(line, -1) {
				column := strings.ToLower(string(fkMatch[1]))
				referencedTable := strings.ToLower(string(fkMatch[2]))
				referencedOwner, referencedOwned := tableOwners[referencedTable]
				if !referencedOwned || sourceOwner == referencedOwner {
					continue
				}

				key := currentTable + ":" + column + ":" + referencedTable
				found[key] = true
				if !acceptedCrossModuleForeignKeys[key] {
					t.Errorf(
						"unreviewed cross-module foreign key: %s.%s REFERENCES %s (owned by %s, source owned by %s) in %s",
						currentTable,
						column,
						referencedTable,
						referencedOwner,
						sourceOwner,
						filepath.Base(migrationFile),
					)
				}
			}

			if strings.TrimSpace(line) == ");" {
				currentTable = ""
			}
		}
	}

	for key := range acceptedCrossModuleForeignKeys {
		if !found[key] {
			t.Errorf("accepted cross-module foreign key registry entry no longer exists: %s", key)
		}
	}
}

type ownedTableReferenceViolation struct {
	table string
	owner string
}

func extractCTENames(sqlText string) map[string]bool {
	names := make(map[string]bool)
	for _, pattern := range cteNamePatterns {
		for _, match := range pattern.FindAllStringSubmatch(sqlText, -1) {
			if len(match) >= 2 {
				names[strings.ToLower(match[1])] = true
			}
		}
	}
	return names
}

func ownedTableReferences(sqlText, sourceModule string) []ownedTableReferenceViolation {
	cteNames := extractCTENames(sqlText)
	violations := make([]ownedTableReferenceViolation, 0)
	for _, match := range sqlTableReferencePattern.FindAllStringSubmatch(sqlText, -1) {
		if len(match) < 2 {
			continue
		}
		table := strings.ToLower(match[1])
		if cteNames[table] {
			continue
		}
		owner, owned := tableOwners[table]
		if owned && sourceModule != owner {
			violations = append(violations, ownedTableReferenceViolation{table: table, owner: owner})
		}
	}
	return violations
}

func TestOwnedTableReferenceDetection(t *testing.T) {
	violations := ownedTableReferences("SELECT * FROM customers", "orders")
	if len(violations) != 1 || violations[0].table != "customers" || violations[0].owner != "customers" {
		t.Fatalf("cross-module customers reference not detected: %#v", violations)
	}

	cteSQL := `
		WITH payments AS (
			SELECT 1 AS invoice_id
		)
		SELECT * FROM confirmed_orders
		LEFT JOIN payments ON payments.invoice_id = confirmed_orders.invoice_id`
	if violations := ownedTableReferences(cteSQL, "sales_reporting"); len(violations) != 0 {
		t.Fatalf("local CTE payments was reported as an owned table: %#v", violations)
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
	if strings.HasPrefix(relative, "internal/transport/httpapi/") {
		return "httpapi"
	}
	const prefix = "internal/modules/"
	if !strings.HasPrefix(relative, prefix) {
		return ""
	}
	remainder := strings.TrimPrefix(relative, prefix)
	module, _, _ := strings.Cut(remainder, "/")
	return module
}
