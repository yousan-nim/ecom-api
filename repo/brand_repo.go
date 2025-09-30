package repo

import (
	"context"
	"database/sql"

	"ecom-api/domain"
)

type BrandRepo interface {
	Create(ctx context.Context, b *domain.Brand) error
	FindAll(ctx context.Context, activeOnly bool) ([]*domain.Brand, error)
	FindByID(ctx context.Context, id string) (*domain.Brand, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Brand, error)
	Update(ctx context.Context, b *domain.Brand) error
	Delete(ctx context.Context, id string) error
}

type BrandRepoPG struct {
	DB *sql.DB
}

func (r *BrandRepoPG) Create(ctx context.Context, b *domain.Brand) error {
	q := `INSERT INTO brands (name, slug, description, logo, website, is_active)
		  VALUES ($1, $2, $3, $4, $5, $6)
		  RETURNING id, created_at, updated_at`
	return r.DB.QueryRowContext(ctx, q, b.Name, b.Slug, b.Description, b.Logo, b.Website, b.IsActive).
		Scan(&b.ID, &b.CreatedAt, &b.UpdatedAt)
}

func (r *BrandRepoPG) FindAll(ctx context.Context, activeOnly bool) ([]*domain.Brand, error) {
	q := `SELECT id, name, slug, description, logo, website, is_active, created_at, updated_at
		  FROM brands`
	args := []interface{}{}

	if activeOnly {
		q += ` WHERE is_active = true`
	}
	q += ` ORDER BY name`

	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var brands []*domain.Brand
	for rows.Next() {
		var b domain.Brand
		err := rows.Scan(&b.ID, &b.Name, &b.Slug, &b.Description, &b.Logo, &b.Website, &b.IsActive, &b.CreatedAt, &b.UpdatedAt)
		if err != nil {
			return nil, err
		}
		brands = append(brands, &b)
	}

	return brands, rows.Err()
}

func (r *BrandRepoPG) FindByID(ctx context.Context, id string) (*domain.Brand, error) {
	q := `SELECT id, name, slug, description, logo, website, is_active, created_at, updated_at
		  FROM brands WHERE id = $1`
	var b domain.Brand
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&b.ID, &b.Name, &b.Slug, &b.Description, &b.Logo, &b.Website, &b.IsActive, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BrandRepoPG) FindBySlug(ctx context.Context, slug string) (*domain.Brand, error) {
	q := `SELECT id, name, slug, description, logo, website, is_active, created_at, updated_at
		  FROM brands WHERE slug = $1`
	var b domain.Brand
	err := r.DB.QueryRowContext(ctx, q, slug).Scan(&b.ID, &b.Name, &b.Slug, &b.Description, &b.Logo, &b.Website, &b.IsActive, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BrandRepoPG) Update(ctx context.Context, b *domain.Brand) error {
	q := `UPDATE brands SET name=$2, slug=$3, description=$4, logo=$5, website=$6, is_active=$7, updated_at=NOW()
		  WHERE id=$1 RETURNING updated_at`
	return r.DB.QueryRowContext(ctx, q, b.ID, b.Name, b.Slug, b.Description, b.Logo, b.Website, b.IsActive).
		Scan(&b.UpdatedAt)
}

func (r *BrandRepoPG) Delete(ctx context.Context, id string) error {
	q := `DELETE FROM brands WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}