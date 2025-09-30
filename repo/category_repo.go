package repo

import (
	"context"
	"database/sql"

	"ecom-api/domain"
)

type CategoryRepo interface {
	Create(ctx context.Context, c *domain.Category) error
	FindAll(ctx context.Context, activeOnly bool) ([]*domain.Category, error)
	FindByID(ctx context.Context, id string) (*domain.Category, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Category, error)
	FindByParentID(ctx context.Context, parentID *string) ([]*domain.Category, error)
	Update(ctx context.Context, c *domain.Category) error
	Delete(ctx context.Context, id string) error
}

type CategoryRepoPG struct {
	DB *sql.DB
}

func (r *CategoryRepoPG) Create(ctx context.Context, c *domain.Category) error {
	q := `INSERT INTO categories (name, slug, description, parent_id, is_active)
		  VALUES ($1, $2, $3, $4, $5)
		  RETURNING id, created_at, updated_at`
	return r.DB.QueryRowContext(ctx, q, c.Name, c.Slug, c.Description, c.ParentID, c.IsActive).
		Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

func (r *CategoryRepoPG) FindAll(ctx context.Context, activeOnly bool) ([]*domain.Category, error) {
	q := `SELECT id, name, slug, description, parent_id, is_active, created_at, updated_at
		  FROM categories`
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

	var categories []*domain.Category
	for rows.Next() {
		var c domain.Category
		err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.ParentID, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		categories = append(categories, &c)
	}

	return categories, rows.Err()
}

func (r *CategoryRepoPG) FindByID(ctx context.Context, id string) (*domain.Category, error) {
	q := `SELECT id, name, slug, description, parent_id, is_active, created_at, updated_at
		  FROM categories WHERE id = $1`
	var c domain.Category
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.ParentID, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepoPG) FindBySlug(ctx context.Context, slug string) (*domain.Category, error) {
	q := `SELECT id, name, slug, description, parent_id, is_active, created_at, updated_at
		  FROM categories WHERE slug = $1`
	var c domain.Category
	err := r.DB.QueryRowContext(ctx, q, slug).Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.ParentID, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepoPG) FindByParentID(ctx context.Context, parentID *string) ([]*domain.Category, error) {
	var q string
	var args []interface{}

	if parentID == nil {
		q = `SELECT id, name, slug, description, parent_id, is_active, created_at, updated_at
			 FROM categories WHERE parent_id IS NULL ORDER BY name`
	} else {
		q = `SELECT id, name, slug, description, parent_id, is_active, created_at, updated_at
			 FROM categories WHERE parent_id = $1 ORDER BY name`
		args = append(args, *parentID)
	}

	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*domain.Category
	for rows.Next() {
		var c domain.Category
		err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.ParentID, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		categories = append(categories, &c)
	}

	return categories, rows.Err()
}

func (r *CategoryRepoPG) Update(ctx context.Context, c *domain.Category) error {
	q := `UPDATE categories SET name=$2, slug=$3, description=$4, parent_id=$5, is_active=$6, updated_at=NOW()
		  WHERE id=$1 RETURNING updated_at`
	return r.DB.QueryRowContext(ctx, q, c.ID, c.Name, c.Slug, c.Description, c.ParentID, c.IsActive).
		Scan(&c.UpdatedAt)
}

func (r *CategoryRepoPG) Delete(ctx context.Context, id string) error {
	q := `DELETE FROM categories WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}