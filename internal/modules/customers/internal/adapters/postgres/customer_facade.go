package postgres

import (
	"context"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type customerFacade struct {
	uow db.UnitOfWork
}

func NewCustomerFacade(uow db.UnitOfWork) contracts.CustomerFacade {
	return &customerFacade{uow: uow}
}

func customerScope(ctx context.Context) (uuid.UUID, uuid.UUID, error) {
	auth, ok := security.FromContext(ctx)
	if !ok || auth.TenantID == uuid.Nil || auth.CompanyID == uuid.Nil {
		return uuid.Nil, uuid.Nil, security.ErrInvalidScope
	}
	return auth.TenantID, auth.CompanyID, nil
}

func (f *customerFacade) CreateCustomer(ctx context.Context, in contracts.CreateCustomer) (contracts.CustomerProfile, error) {
	tenantID, companyID, err := customerScope(ctx)
	if err != nil {
		return contracts.CustomerProfile{}, err
	}
	in.TenantID, in.CompanyID = tenantID, companyID
	if err := contracts.ValidateCreate(in); err != nil {
		return contracts.CustomerProfile{}, err
	}
	id := uuid.New()
	now := time.Now()
	profile := contracts.CustomerProfile{
		ID: id, TenantID: tenantID, CompanyID: companyID,
		CustomerCode: in.CustomerCode, CustomerRef: in.CustomerRef, Name: in.Name,
		DefaultCurrency: in.DefaultCurrency, PaymentTermsDays: in.PaymentTermsDays,
		Status: contracts.StatusActive, CreatedAt: now, UpdatedAt: now,
	}
	err = f.uow.WithinTx(ctx, func(tx db.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO customers
				(id,tenant_id,company_id,customer_code,customer_ref,name,default_currency,payment_terms_days,status)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'Active')`,
			id, tenantID, companyID, in.CustomerCode, in.CustomerRef, in.Name,
			in.DefaultCurrency, in.PaymentTermsDays); err != nil {
			return contracts.ErrValidation
		}
		if in.Address != nil {
			address := *in.Address
			address.ID = uuid.New()
			addressType := address.AddressType
			if addressType == "" {
				addressType = "Other"
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO customer_addresses
					(id,customer_id,address_type,line1,city,country_code,postal_code,is_billing_default)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
				address.ID, id, addressType, address.Line1, address.City,
				address.CountryCode, address.PostalCode, address.IsBillingDefault); err != nil {
				return contracts.ErrValidation
			}
			profile.Addresses = []contracts.CustomerAddress{address}
		}
		return nil
	})
	if err != nil {
		return contracts.CustomerProfile{}, err
	}
	return profile, nil
}

func (f *customerFacade) ListCustomers(ctx context.Context, status, query string, page, pageSize int) ([]contracts.CustomerProfile, int, error) {
	tenantID, companyID, err := customerScope(ctx)
	if err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	items := make([]contracts.CustomerProfile, 0)
	var total int
	err = f.uow.WithinTx(ctx, func(tx db.Tx) error {
		where := "tenant_id=$1 AND company_id=$2"
		args := []any{tenantID, companyID}
		arg := 3
		if status != "" {
			where += " AND status=$" + strconv.Itoa(arg)
			args = append(args, status)
			arg++
		}
		if query != "" {
			where += " AND (name ILIKE $" + strconv.Itoa(arg) + " OR customer_code ILIKE $" + strconv.Itoa(arg) + " OR customer_ref ILIKE $" + strconv.Itoa(arg) + ")"
			args = append(args, "%"+query+"%")
			arg++
		}
		countArgs := append([]any(nil), args...)
		countRows, err := tx.Query(ctx, "SELECT count(*) FROM customers WHERE "+where, countArgs...)
		if err != nil {
			return err
		}
		if countRows.Next() {
			if err := countRows.Scan(&total); err != nil {
				countRows.Close()
				return err
			}
		}
		if err := countRows.Err(); err != nil {
			countRows.Close()
			return err
		}
		countRows.Close()
		queryArgs := append(countArgs, pageSize, offset)
		rows, err := tx.Query(ctx, `SELECT id,tenant_id,company_id,customer_code,customer_ref,name,default_currency,
			payment_terms_days,status,created_at,updated_at
			FROM customers WHERE `+where+` ORDER BY name,id LIMIT $`+strconv.Itoa(arg)+` OFFSET $`+strconv.Itoa(arg+1), queryArgs...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var profile contracts.CustomerProfile
			if err := rows.Scan(&profile.ID, &profile.TenantID, &profile.CompanyID, &profile.CustomerCode,
				&profile.CustomerRef, &profile.Name, &profile.DefaultCurrency, &profile.PaymentTermsDays,
				&profile.Status, &profile.CreatedAt, &profile.UpdatedAt); err != nil {
				return err
			}
			items = append(items, profile)
		}
		return rows.Err()
	})
	return items, total, err
}

func (f *customerFacade) GetCustomerProfile(ctx context.Context, id uuid.UUID) (contracts.CustomerProfile, error) {
	tenantID, companyID, err := customerScope(ctx)
	if err != nil {
		return contracts.CustomerProfile{}, err
	}
	var profile contracts.CustomerProfile
	err = f.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id,tenant_id,company_id,customer_code,customer_ref,name,default_currency,
			       payment_terms_days,status,created_at,updated_at
			FROM customers WHERE id=$1 AND tenant_id=$2 AND company_id=$3`,
			id, tenantID, companyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return contracts.ErrCustomerNotFound
		}
		if err := rows.Scan(&profile.ID, &profile.TenantID, &profile.CompanyID,
			&profile.CustomerCode, &profile.CustomerRef, &profile.Name, &profile.DefaultCurrency,
			&profile.PaymentTermsDays, &profile.Status, &profile.CreatedAt, &profile.UpdatedAt); err != nil {
			return err
		}
		addressRows, err := tx.Query(ctx, `
			SELECT id,address_type,line1,coalesce(city,''),coalesce(country_code,''),coalesce(postal_code,''),is_billing_default
			FROM customer_addresses WHERE customer_id=$1`, id)
		if err != nil {
			return err
		}
		defer addressRows.Close()
		for addressRows.Next() {
			var address contracts.CustomerAddress
			if err := addressRows.Scan(&address.ID, &address.AddressType, &address.Line1,
				&address.City, &address.CountryCode, &address.PostalCode, &address.IsBillingDefault); err != nil {
				return err
			}
			profile.Addresses = append(profile.Addresses, address)
		}
		return addressRows.Err()
	})
	if err != nil {
		return contracts.CustomerProfile{}, err
	}
	return profile, nil
}

func (f *customerFacade) ChangeCustomerStatus(ctx context.Context, id uuid.UUID, status contracts.Status) (contracts.CustomerProfile, error) {
	if status != contracts.StatusActive && status != contracts.StatusSuspended && status != contracts.StatusBlocked {
		return contracts.CustomerProfile{}, contracts.ErrValidation
	}
	tenantID, companyID, err := customerScope(ctx)
	if err != nil {
		return contracts.CustomerProfile{}, err
	}
	err = f.uow.WithinTx(ctx, func(tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE customers SET status=$1,updated_at=now()
			WHERE id=$2 AND tenant_id=$3 AND company_id=$4`,
			status, id, tenantID, companyID)
		return err
	})
	if err != nil {
		return contracts.CustomerProfile{}, err
	}
	return f.GetCustomerProfile(ctx, id)
}

func (f *customerFacade) UpdateCustomer(ctx context.Context, id uuid.UUID, in contracts.UpdateCustomer) (contracts.CustomerProfile, error) {
	tenantID, companyID, err := customerScope(ctx)
	if err != nil {
		return contracts.CustomerProfile{}, err
	}
	if in.CustomerRef != nil {
		return contracts.CustomerProfile{}, contracts.ErrValidation
	}
	err = f.uow.WithinTx(ctx, func(tx db.Tx) error {
		if in.Name != nil {
			if _, err := tx.Exec(ctx, `UPDATE customers SET name=$1,updated_at=now() WHERE id=$2 AND tenant_id=$3 AND company_id=$4`,
				*in.Name, id, tenantID, companyID); err != nil {
				return err
			}
		}
		if in.PaymentTermsDays != nil {
			if *in.PaymentTermsDays < 0 {
				return contracts.ErrValidation
			}
			if _, err := tx.Exec(ctx, `UPDATE customers SET payment_terms_days=$1,updated_at=now() WHERE id=$2 AND tenant_id=$3 AND company_id=$4`,
				*in.PaymentTermsDays, id, tenantID, companyID); err != nil {
				return err
			}
		}
		if in.DefaultCurrency != nil {
			if len(*in.DefaultCurrency) != 3 {
				return contracts.ErrValidation
			}
			if _, err := tx.Exec(ctx, `UPDATE customers SET default_currency=$1,updated_at=now() WHERE id=$2 AND tenant_id=$3 AND company_id=$4`,
				*in.DefaultCurrency, id, tenantID, companyID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return contracts.CustomerProfile{}, err
	}
	return f.GetCustomerProfile(ctx, id)
}

func (f *customerFacade) EnsureCustomerActive(ctx context.Context, id uuid.UUID) error {
	profile, err := f.GetCustomerProfile(ctx, id)
	if err != nil {
		return err
	}
	return contracts.ValidateStatusForNewSale(profile)
}
