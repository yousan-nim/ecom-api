package repo

import (
	"context"
	"database/sql"
	"time"

	"ecom-api/domain"
)

type CouponRepo interface {
	Create(ctx context.Context, c *domain.Coupon) error
	FindAll(ctx context.Context, activeOnly bool) ([]*domain.Coupon, error)
	FindByID(ctx context.Context, id string) (*domain.Coupon, error)
	FindByCode(ctx context.Context, code string) (*domain.Coupon, error)
	Update(ctx context.Context, c *domain.Coupon) error
	IncrementUsage(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
	ValidateCoupon(ctx context.Context, code string, orderAmountCents int) (*domain.Coupon, error)
}

type CouponRepoPG struct {
	DB *sql.DB
}

func (r *CouponRepoPG) Create(ctx context.Context, c *domain.Coupon) error {
	q := `INSERT INTO coupons (code, name, description, type, value, minimum_cents, max_usage_count, is_active, start_date, end_date)
		  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		  RETURNING id, created_at, updated_at`
	return r.DB.QueryRowContext(ctx, q, c.Code, c.Name, c.Description, c.Type, c.Value, c.MinimumCents, c.MaxUsageCount, c.IsActive, c.StartDate, c.EndDate).
		Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

func (r *CouponRepoPG) FindAll(ctx context.Context, activeOnly bool) ([]*domain.Coupon, error) {
	q := `SELECT id, code, name, description, type, value, minimum_cents, max_usage_count, current_usage_count, is_active, start_date, end_date, created_at, updated_at
		  FROM coupons`
	args := []interface{}{}

	if activeOnly {
		q += ` WHERE is_active = true`
	}
	q += ` ORDER BY created_at DESC`

	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var coupons []*domain.Coupon
	for rows.Next() {
		var c domain.Coupon
		err := rows.Scan(&c.ID, &c.Code, &c.Name, &c.Description, &c.Type, &c.Value, &c.MinimumCents, &c.MaxUsageCount, &c.CurrentUsageCount, &c.IsActive, &c.StartDate, &c.EndDate, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		coupons = append(coupons, &c)
	}

	return coupons, rows.Err()
}

func (r *CouponRepoPG) FindByID(ctx context.Context, id string) (*domain.Coupon, error) {
	q := `SELECT id, code, name, description, type, value, minimum_cents, max_usage_count, current_usage_count, is_active, start_date, end_date, created_at, updated_at
		  FROM coupons WHERE id = $1`
	var c domain.Coupon
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&c.ID, &c.Code, &c.Name, &c.Description, &c.Type, &c.Value, &c.MinimumCents, &c.MaxUsageCount, &c.CurrentUsageCount, &c.IsActive, &c.StartDate, &c.EndDate, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CouponRepoPG) FindByCode(ctx context.Context, code string) (*domain.Coupon, error) {
	q := `SELECT id, code, name, description, type, value, minimum_cents, max_usage_count, current_usage_count, is_active, start_date, end_date, created_at, updated_at
		  FROM coupons WHERE code = $1`
	var c domain.Coupon
	err := r.DB.QueryRowContext(ctx, q, code).Scan(&c.ID, &c.Code, &c.Name, &c.Description, &c.Type, &c.Value, &c.MinimumCents, &c.MaxUsageCount, &c.CurrentUsageCount, &c.IsActive, &c.StartDate, &c.EndDate, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CouponRepoPG) Update(ctx context.Context, c *domain.Coupon) error {
	q := `UPDATE coupons SET name=$2, description=$3, type=$4, value=$5, minimum_cents=$6, max_usage_count=$7, is_active=$8, start_date=$9, end_date=$10, updated_at=NOW()
		  WHERE id=$1 RETURNING updated_at`
	return r.DB.QueryRowContext(ctx, q, c.ID, c.Name, c.Description, c.Type, c.Value, c.MinimumCents, c.MaxUsageCount, c.IsActive, c.StartDate, c.EndDate).
		Scan(&c.UpdatedAt)
}

func (r *CouponRepoPG) IncrementUsage(ctx context.Context, id string) error {
	q := `UPDATE coupons SET current_usage_count = current_usage_count + 1, updated_at = NOW() WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}

func (r *CouponRepoPG) Delete(ctx context.Context, id string) error {
	q := `DELETE FROM coupons WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}

func (r *CouponRepoPG) ValidateCoupon(ctx context.Context, code string, orderAmountCents int) (*domain.Coupon, error) {
	now := time.Now()
	q := `SELECT id, code, name, description, type, value, minimum_cents, max_usage_count, current_usage_count, is_active, start_date, end_date, created_at, updated_at
		  FROM coupons
		  WHERE code = $1
		    AND is_active = true
		    AND (start_date IS NULL OR start_date <= $2)
		    AND (end_date IS NULL OR end_date >= $2)
		    AND (max_usage_count IS NULL OR current_usage_count < max_usage_count)
		    AND (minimum_cents IS NULL OR $3 >= minimum_cents)`

	var c domain.Coupon
	err := r.DB.QueryRowContext(ctx, q, code, now, orderAmountCents).
		Scan(&c.ID, &c.Code, &c.Name, &c.Description, &c.Type, &c.Value, &c.MinimumCents, &c.MaxUsageCount, &c.CurrentUsageCount, &c.IsActive, &c.StartDate, &c.EndDate, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}