package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

var (
	ErrInvalidAuditEntry = errors.New("invalid audit entry")
	ErrInvalidTransition = errors.New("invalid state transition")
	ErrAuditAccessDenied = errors.New("audit trail access denied")
)

type AuditEntry struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	CompanyID     uuid.UUID
	ActorID       uuid.UUID
	Action        string
	AggregateType string
	AggregateID   uuid.UUID
	BeforeState   any
	AfterState    any
	CorrelationID string
	CausationID   string
	OccurredAt    time.Time
}

type TransitionEntry struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	CompanyID     uuid.UUID
	AggregateType string
	AggregateID   uuid.UUID
	FromStatus    string
	ToStatus      string
	ActorID       uuid.UUID
	Reason        string
	CorrelationID string
	OccurredAt    time.Time
}

type AuditFilter struct {
	TenantID      uuid.UUID
	CompanyID     uuid.UUID
	AggregateType string
	AggregateID   uuid.UUID
	CorrelationID string
	ViewerRoles   []string
}

type Recorder struct {
	uow db.UnitOfWork
}

func NewRecorder(uow db.UnitOfWork) *Recorder {
	return &Recorder{uow: uow}
}

func (r *Recorder) Record(ctx context.Context, tx db.Tx, entry AuditEntry) error {
	if err := validateAuditEntry(entry); err != nil {
		return err
	}
	before, err := marshalAuditState(entry.BeforeState)
	if err != nil {
		return fmt.Errorf("marshal before_state: %w", err)
	}
	after, err := marshalAuditState(entry.AfterState)
	if err != nil {
		return fmt.Errorf("marshal after_state: %w", err)
	}
	occurredAt := entry.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	id := entry.ID
	if id == uuid.Nil {
		id = uuid.New()
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs
		(id, tenant_id, company_id, actor_id, action, aggregate_type, aggregate_id,
		 before_state, after_state, correlation_id, causation_id, occurred_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		id, entry.TenantID, entry.CompanyID, entry.ActorID, entry.Action,
		entry.AggregateType, entry.AggregateID, before, after,
		entry.CorrelationID, nullable(entry.CausationID), occurredAt,
	)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}

func (r *Recorder) RecordStateTransition(ctx context.Context, tx db.Tx, entry TransitionEntry) error {
	if entry.TenantID == uuid.Nil || entry.CompanyID == uuid.Nil || entry.ActorID == uuid.Nil ||
		entry.AggregateType == "" || entry.AggregateID == uuid.Nil ||
		entry.FromStatus == "" || entry.ToStatus == "" || entry.CorrelationID == "" {
		return ErrInvalidTransition
	}
	occurredAt := entry.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	id := entry.ID
	if id == uuid.Nil {
		id = uuid.New()
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO document_state_transitions
		(id, tenant_id, company_id, aggregate_type, aggregate_id, from_status, to_status,
		 actor_id, reason, correlation_id, occurred_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		id, entry.TenantID, entry.CompanyID, entry.AggregateType, entry.AggregateID,
		entry.FromStatus, entry.ToStatus, entry.ActorID, nullable(entry.Reason),
		entry.CorrelationID, occurredAt,
	)
	if err != nil {
		return fmt.Errorf("insert document state transition: %w", err)
	}
	return nil
}

func (r *Recorder) QueryAuditTrail(ctx context.Context, filter AuditFilter) ([]AuditEntry, error) {
	if !canViewAudit(filter.ViewerRoles) {
		return nil, ErrAuditAccessDenied
	}
	if r.uow == nil {
		return nil, errors.New("audit pool is not configured")
	}
	queryer, ok := r.uow.(interface {
		Query(context.Context, string, ...any) (pgx.Rows, error)
	})
	if !ok {
		return nil, errors.New("audit query executor is not configured")
	}
	query := `SELECT id, tenant_id, company_id, actor_id, action, aggregate_type, aggregate_id,
		before_state, after_state, correlation_id, causation_id, occurred_at
		FROM audit_logs WHERE tenant_id=$1 AND company_id=$2`
	args := []any{filter.TenantID, filter.CompanyID}
	if filter.AggregateType != "" {
		args = append(args, filter.AggregateType)
		query += fmt.Sprintf(" AND aggregate_type=$%d", len(args))
	}
	if filter.AggregateID != uuid.Nil {
		args = append(args, filter.AggregateID)
		query += fmt.Sprintf(" AND aggregate_id=$%d", len(args))
	}
	if filter.CorrelationID != "" {
		args = append(args, filter.CorrelationID)
		query += fmt.Sprintf(" AND correlation_id=$%d", len(args))
	}
	query += " ORDER BY occurred_at DESC"

	rows, err := queryer.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query audit trail: %w", err)
	}
	defer rows.Close()
	result := []AuditEntry{}
	for rows.Next() {
		var entry AuditEntry
		var before, after []byte
		var causationID *string
		if err := rows.Scan(&entry.ID, &entry.TenantID, &entry.CompanyID, &entry.ActorID,
			&entry.Action, &entry.AggregateType, &entry.AggregateID,
			&before, &after, &entry.CorrelationID, &causationID, &entry.OccurredAt); err != nil {
			return nil, fmt.Errorf("scan audit trail: %w", err)
		}
		entry.BeforeState = unmarshalAuditState(before)
		entry.AfterState = unmarshalAuditState(after)
		if causationID != nil {
			entry.CausationID = *causationID
		}
		result = append(result, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit trail: %w", err)
	}
	return result, nil
}

func canViewAudit(roles []string) bool {
	for _, role := range roles {
		if role == "Sales Auditor" || role == "System Administrator" {
			return true
		}
	}
	return false
}

func validateAuditEntry(entry AuditEntry) error {
	if entry.TenantID == uuid.Nil || entry.CompanyID == uuid.Nil || entry.ActorID == uuid.Nil ||
		entry.Action == "" || entry.AggregateType == "" || entry.AggregateID == uuid.Nil ||
		entry.CorrelationID == "" {
		return fmt.Errorf("%w: required fields are missing", ErrInvalidAuditEntry)
	}
	action := strings.ToLower(entry.Action)
	requiresStates := strings.Contains(action, "price") ||
		strings.Contains(action, "discount") ||
		strings.Contains(action, "customer") ||
		strings.Contains(action, "status")
	if requiresStates && (entry.BeforeState == nil || entry.AfterState == nil) {
		return fmt.Errorf("%w: before_state and after_state are required for %s", ErrInvalidAuditEntry, entry.Action)
	}
	return nil
}

func marshalAuditState(state any) ([]byte, error) {
	if state == nil {
		return []byte("null"), nil
	}
	redacted := RedactSensitiveFields(state)
	return json.Marshal(redacted)
}

func unmarshalAuditState(raw []byte) any {
	if len(raw) == 0 {
		return nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil
	}
	return value
}

func nullable(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func RedactSensitiveFields(payload any) any {
	if payload == nil {
		return nil
	}
	value := reflect.ValueOf(payload)
	return redactValue(value)
}

func redactValue(value reflect.Value) any {
	if !value.IsValid() {
		return nil
	}
	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil
		}
		value = value.Elem()
	}
	if value.Kind() == reflect.Interface {
		if value.IsNil() {
			return nil
		}
		value = value.Elem()
	}
	switch value.Kind() {
	case reflect.Map:
		result := make(map[string]any, value.Len())
		iter := value.MapRange()
		for iter.Next() {
			key := fmt.Sprint(iter.Key().Interface())
			if isSensitiveKey(key) {
				result[key] = "[REDACTED]"
			} else {
				result[key] = redactValue(iter.Value())
			}
		}
		return result
	case reflect.Slice, reflect.Array:
		result := make([]any, value.Len())
		for i := 0; i < value.Len(); i++ {
			result[i] = redactValue(value.Index(i))
		}
		return result
	case reflect.Struct:
		result := make(map[string]any)
		typeOfValue := value.Type()
		for i := 0; i < value.NumField(); i++ {
			fieldType := typeOfValue.Field(i)
			if fieldType.PkgPath != "" {
				continue
			}
			name := fieldType.Name
			if tag := fieldType.Tag.Get("json"); tag != "" {
				tagName := strings.Split(tag, ",")[0]
				if tagName == "-" {
					continue
				}
				if tagName != "" {
					name = tagName
				}
			}
			if isSensitiveKey(name) {
				result[name] = "[REDACTED]"
			} else {
				result[name] = redactValue(value.Field(i))
			}
		}
		return result
	default:
		return value.Interface()
	}
}

func isSensitiveKey(key string) bool {
	normalized := strings.ToLower(strings.TrimSpace(key))
	normalized = strings.NewReplacer("-", "_", " ", "_").Replace(normalized)
	switch normalized {
	case "password", "token", "secret", "api_key", "apikey", "access_token", "refresh_token":
		return true
	default:
		return false
	}
}
