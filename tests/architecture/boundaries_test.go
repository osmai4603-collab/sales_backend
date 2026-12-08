package architecture

import (
	"os"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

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
	pkgs, err := packages.Load(cfg, "./internal/modules/...")
	if err != nil {
		t.Fatalf("load module packages: %v", err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("module packages contain load errors")
	}

	if len(pkgs) == 0 {
		t.Fatal("no module packages found")
	}

	for _, pkg := range pkgs {
		sourceModule, ok := moduleName(pkg.PkgPath)
		if !ok {
			continue
		}

		if strings.Contains(pkg.PkgPath, "/internal/domain") {
			for importPath := range pkg.Imports {
				if isForbiddenDomainImport(importPath) {
					t.Errorf("domain purity violation: %s imports %s", pkg.PkgPath, importPath)
				}
			}
		}

		for importPath := range pkg.Imports {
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
