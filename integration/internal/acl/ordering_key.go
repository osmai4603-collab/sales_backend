package acl

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

const MaxOrderingKeyLength = 256

func BuildOrderingKey(tenantID, companyID, aggregateID string) (string, error) {
	tenantID = strings.TrimSpace(tenantID)
	companyID = strings.TrimSpace(companyID)
	aggregateID = strings.TrimSpace(aggregateID)
	if tenantID == "" || aggregateID == "" {
		return "", fmt.Errorf("ordering key: tenant_id and aggregate_id are required")
	}
	company, err := uuid.Parse(companyID)
	if err != nil {
		return "", fmt.Errorf("ordering key: invalid company_id: %w", err)
	}
	key := fmt.Sprintf("%s:%s:sales:%s", tenantID, company.String(), aggregateID)
	if len(key) > MaxOrderingKeyLength {
		return "", fmt.Errorf("ordering key: exceeds %d characters", MaxOrderingKeyLength)
	}
	return key, nil
}
