package rbac

import "strings"

func IsReadPermission(permission string) bool {
	return strings.HasPrefix(permission, "audit.") ||
		strings.HasSuffix(permission, ".read") ||
		permission == "sales.read" ||
		permission == "pricing.read" ||
		permission == "customer.read"
}
