package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/osmai4603-collab/sales_backend/internal/modules/credit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

const (
	creditSyncInterval = time.Minute
	creditSyncTimeout  = 2 * time.Minute
	creditSyncPageSize = 100
	creditSyncWorkers  = 5
)

type creditExposureResponse struct {
	TenantID          uuid.UUID `json:"tenant_id"`
	CompanyID         uuid.UUID `json:"company_id"`
	CustomerRef       string    `json:"customer_ref"`
	Currency          string    `json:"currency"`
	OpenARBalance     string    `json:"open_ar_balance"`
	OverdueAmount     string    `json:"overdue_amount"`
	OldestOverdueDays int       `json:"oldest_overdue_days"`
	AsOf              time.Time `json:"as_of"`
	SourceSequence    int64     `json:"source_sequence"`
}

func creditSyncLoop(ctx context.Context, pool *pgxpool.Pool, baseURL string) {
	ticker := time.NewTicker(creditSyncInterval)
	defer ticker.Stop()
	httpClient := &http.Client{Timeout: 15 * time.Second}
	for {
		cycleCtx, cancel := context.WithTimeout(ctx, creditSyncTimeout)
		err := syncCreditExposure(cycleCtx, pool, httpClient, baseURL)
		cancel()
		if err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("sync credit exposure: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func syncCreditExposure(ctx context.Context, pool *pgxpool.Pool, httpClient *http.Client, baseURL string) error {
	if pool == nil || httpClient == nil || strings.TrimSpace(baseURL) == "" {
		return fmt.Errorf("database pool, HTTP client, and accountant integration URL are required")
	}
	uow := db.NewUnitOfWork(pool)
	syncer := credit.NewPostgresExposureSnapshotSyncer(uow)
	var after *customers.ActiveCustomerScope
	for {
		scopes, err := customers.ListActiveScopes(ctx, uow, after, creditSyncPageSize)
		if err != nil {
			return err
		}
		if len(scopes) == 0 {
			return nil
		}
		if err := processCreditExposureBatch(ctx, scopes, creditSyncWorkers, func(ctx context.Context, customer customers.ActiveCustomerScope) error {
			return syncCreditExposureCustomer(ctx, httpClient, strings.TrimRight(baseURL, "/"), syncer, customer)
		}); err != nil {
			return err
		}
		last := scopes[len(scopes)-1]
		after = &last
		if len(scopes) < creditSyncPageSize {
			return nil
		}
	}
}

func processCreditExposureBatch(
	ctx context.Context,
	scopes []customers.ActiveCustomerScope,
	workerCount int,
	process func(context.Context, customers.ActiveCustomerScope) error,
) error {
	if workerCount < 1 || process == nil {
		return fmt.Errorf("credit exposure worker count and processor are required")
	}
	if workerCount > len(scopes) {
		workerCount = len(scopes)
	}
	if workerCount == 0 {
		return nil
	}

	jobs := make(chan customers.ActiveCustomerScope)
	var workers sync.WaitGroup
	workers.Add(workerCount)
	for range workerCount {
		go func() {
			defer workers.Done()
			for customer := range jobs {
				if err := process(ctx, customer); err != nil && ctx.Err() == nil {
					log.Printf("sync credit exposure for customer %s: %v", customer.CustomerRef, err)
				}
			}
		}()
	}

sendJobs:
	for _, scope := range scopes {
		select {
		case jobs <- scope:
		case <-ctx.Done():
			break sendJobs
		}
	}
	close(jobs)
	workers.Wait()
	return ctx.Err()
}

func syncCreditExposureCustomer(
	ctx context.Context,
	httpClient *http.Client,
	baseURL string,
	syncer credit.ExposureSnapshotSyncer,
	customer customers.ActiveCustomerScope,
) error {
	endpoint := baseURL + "/v1/outbound/customers/" + url.PathEscape(customer.CustomerRef) + "/exposure"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("X-Tenant-ID", customer.TenantID.String())
	req.Header.Set("X-Company-ID", customer.CompanyID.String())
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request accountant integration: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("accountant integration returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil {
		return fmt.Errorf("read accountant exposure: %w", err)
	}
	if len(body) > 1<<20 {
		return fmt.Errorf("accountant exposure response exceeds 1 MiB")
	}
	var exposure creditExposureResponse
	if err := json.Unmarshal(body, &exposure); err != nil {
		return fmt.Errorf("decode accountant exposure: %w", err)
	}
	if exposure.TenantID != customer.TenantID || exposure.CompanyID != customer.CompanyID ||
		exposure.CustomerRef != customer.CustomerRef || exposure.Currency == "" ||
		exposure.OldestOverdueDays < 0 || exposure.SourceSequence <= 0 ||
		exposure.AsOf.IsZero() || exposure.AsOf.After(time.Now().Add(time.Minute)) {
		return fmt.Errorf("accountant exposure has invalid scope or values")
	}
	openAR, err := decimal.NewFromString(exposure.OpenARBalance)
	if err != nil {
		return fmt.Errorf("parse open AR balance: %w", err)
	}
	overdue, err := decimal.NewFromString(exposure.OverdueAmount)
	if err != nil {
		return fmt.Errorf("parse overdue amount: %w", err)
	}
	err = syncer.Sync(ctx, credit.ExposureSnapshotInput{
		TenantID: customer.TenantID, CompanyID: customer.CompanyID,
		CustomerRef: exposure.CustomerRef, Currency: exposure.Currency,
		OpenARBalance: openAR, OverdueAmount: overdue,
		OldestOverdueDays: exposure.OldestOverdueDays,
		AsOf:              exposure.AsOf,
		SourceSequence:    exposure.SourceSequence,
	})
	if err != nil {
		return fmt.Errorf("store credit exposure: %w", err)
	}
	return nil
}
