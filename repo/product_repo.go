package repo

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"ecom-api/domain"
)

type ProductRepo interface {
	Create(ctx context.Context, p *domain.Product) error
	List(ctx context.Context, filters ProductFilters) ([]*domain.Product, error)
	FindByID(ctx context.Context, id string) (*domain.Product, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Product, error)
	Update(ctx context.Context, p *domain.Product) error
	Delete(ctx context.Context, id string) error
	Search(ctx context.Context, query string, limit, offset int) ([]*domain.Product, error)
	FindFeatured(ctx context.Context, limit int) ([]*domain.Product, error)
	FindByCategory(ctx context.Context, categoryID string, limit, offset int) ([]*domain.Product, error)
	FindByBrand(ctx context.Context, brandID string, limit, offset int) ([]*domain.Product, error)
	Count(ctx context.Context, filters ProductFilters) (int, error)
}

type ProductFilters struct {
	CategoryID    *string
	BrandID       *string
	MinPrice      *int
	MaxPrice      *int
	IsActive      *bool
	IsFeatured    *bool
	Search        *string
	Limit         int
	Offset        int
	SortBy        string // "created_at", "title", "price"
	SortDirection string // "asc", "desc"
}

type ProductRepoPG struct {
	DB *sql.DB
}

func (r *ProductRepoPG) Create(ctx context.Context, p *domain.Product) error {
	q := `INSERT INTO products (slug, title, description, base_price_cents, currency, category_id, brand_id, sku, weight, dimensions, is_active, is_featured)
		  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		  RETURNING id, created_at, updated_at`
	return r.DB.QueryRowContext(ctx, q, p.Slug, p.Title, p.Description, p.BasePriceCents, p.Currency, p.CategoryID, p.BrandID, p.SKU, p.Weight, p.Dimensions, p.IsActive, p.IsFeatured).
		Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *ProductRepoPG) List(ctx context.Context, filters ProductFilters) ([]*domain.Product, error) {
	query := `SELECT p.id, p.slug, p.title, p.description, p.base_price_cents, p.currency, p.category_id, p.brand_id, p.sku, p.weight, p.dimensions, p.is_active, p.is_featured, p.created_at, p.updated_at,
		             c.id, c.name, c.slug,
		             b.id, b.name, b.slug
		      FROM products p
		      LEFT JOIN categories c ON p.category_id = c.id
		      LEFT JOIN brands b ON p.brand_id = b.id`

	var conditions []string
	var args []interface{}
	argIndex := 1

	if filters.CategoryID != nil {
		conditions = append(conditions, fmt.Sprintf("p.category_id = $%d", argIndex))
		args = append(args, *filters.CategoryID)
		argIndex++
	}

	if filters.BrandID != nil {
		conditions = append(conditions, fmt.Sprintf("p.brand_id = $%d", argIndex))
		args = append(args, *filters.BrandID)
		argIndex++
	}

	if filters.MinPrice != nil {
		conditions = append(conditions, fmt.Sprintf("p.base_price_cents >= $%d", argIndex))
		args = append(args, *filters.MinPrice)
		argIndex++
	}

	if filters.MaxPrice != nil {
		conditions = append(conditions, fmt.Sprintf("p.base_price_cents <= $%d", argIndex))
		args = append(args, *filters.MaxPrice)
		argIndex++
	}

	if filters.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("p.is_active = $%d", argIndex))
		args = append(args, *filters.IsActive)
		argIndex++
	}

	if filters.IsFeatured != nil {
		conditions = append(conditions, fmt.Sprintf("p.is_featured = $%d", argIndex))
		args = append(args, *filters.IsFeatured)
		argIndex++
	}

	if filters.Search != nil && *filters.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(p.title ILIKE $%d OR p.description ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+*filters.Search+"%")
		argIndex++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	// Add sorting
	sortBy := "created_at"
	sortDirection := "DESC"
	if filters.SortBy != "" {
		sortBy = filters.SortBy
	}
	if filters.SortDirection != "" {
		sortDirection = strings.ToUpper(filters.SortDirection)
	}
	query += fmt.Sprintf(" ORDER BY p.%s %s", sortBy, sortDirection)

	// Add pagination
	if filters.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filters.Limit)
		argIndex++
	}
	if filters.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filters.Offset)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*domain.Product
	for rows.Next() {
		var p domain.Product
		var category domain.Category
		var brand domain.Brand
		var categoryID, brandID *string
		var categoryName, categorySlug, brandName, brandSlug *string

		err := rows.Scan(
			&p.ID, &p.Slug, &p.Title, &p.Description, &p.BasePriceCents, &p.Currency, &p.CategoryID, &p.BrandID, &p.SKU, &p.Weight, &p.Dimensions, &p.IsActive, &p.IsFeatured, &p.CreatedAt, &p.UpdatedAt,
			&categoryID, &categoryName, &categorySlug,
			&brandID, &brandName, &brandSlug,
		)
		if err != nil {
			return nil, err
		}

		if categoryID != nil {
			category.ID = *categoryID
			category.Name = *categoryName
			category.Slug = *categorySlug
			p.Category = &category
		}

		if brandID != nil {
			brand.ID = *brandID
			brand.Name = *brandName
			brand.Slug = *brandSlug
			p.Brand = &brand
		}

		products = append(products, &p)
	}

	return products, rows.Err()
}

func (r *ProductRepoPG) FindByID(ctx context.Context, id string) (*domain.Product, error) {
	q := `SELECT p.id, p.slug, p.title, p.description, p.base_price_cents, p.currency, p.category_id, p.brand_id, p.sku, p.weight, p.dimensions, p.is_active, p.is_featured, p.created_at, p.updated_at,
		         c.id, c.name, c.slug,
		         b.id, b.name, b.slug
		  FROM products p
		  LEFT JOIN categories c ON p.category_id = c.id
		  LEFT JOIN brands b ON p.brand_id = b.id
		  WHERE p.id = $1`

	var p domain.Product
	var category domain.Category
	var brand domain.Brand
	var categoryID, brandID *string
	var categoryName, categorySlug, brandName, brandSlug *string

	err := r.DB.QueryRowContext(ctx, q, id).Scan(
		&p.ID, &p.Slug, &p.Title, &p.Description, &p.BasePriceCents, &p.Currency, &p.CategoryID, &p.BrandID, &p.SKU, &p.Weight, &p.Dimensions, &p.IsActive, &p.IsFeatured, &p.CreatedAt, &p.UpdatedAt,
		&categoryID, &categoryName, &categorySlug,
		&brandID, &brandName, &brandSlug,
	)
	if err != nil {
		return nil, err
	}

	if categoryID != nil {
		category.ID = *categoryID
		category.Name = *categoryName
		category.Slug = *categorySlug
		p.Category = &category
	}

	if brandID != nil {
		brand.ID = *brandID
		brand.Name = *brandName
		brand.Slug = *brandSlug
		p.Brand = &brand
	}

	return &p, nil
}

func (r *ProductRepoPG) FindBySlug(ctx context.Context, slug string) (*domain.Product, error) {
	q := `SELECT p.id, p.slug, p.title, p.description, p.base_price_cents, p.currency, p.category_id, p.brand_id, p.sku, p.weight, p.dimensions, p.is_active, p.is_featured, p.created_at, p.updated_at,
		         c.id, c.name, c.slug,
		         b.id, b.name, b.slug
		  FROM products p
		  LEFT JOIN categories c ON p.category_id = c.id
		  LEFT JOIN brands b ON p.brand_id = b.id
		  WHERE p.slug = $1`

	var p domain.Product
	var category domain.Category
	var brand domain.Brand
	var categoryID, brandID *string
	var categoryName, categorySlug, brandName, brandSlug *string

	err := r.DB.QueryRowContext(ctx, q, slug).Scan(
		&p.ID, &p.Slug, &p.Title, &p.Description, &p.BasePriceCents, &p.Currency, &p.CategoryID, &p.BrandID, &p.SKU, &p.Weight, &p.Dimensions, &p.IsActive, &p.IsFeatured, &p.CreatedAt, &p.UpdatedAt,
		&categoryID, &categoryName, &categorySlug,
		&brandID, &brandName, &brandSlug,
	)
	if err != nil {
		return nil, err
	}

	if categoryID != nil {
		category.ID = *categoryID
		category.Name = *categoryName
		category.Slug = *categorySlug
		p.Category = &category
	}

	if brandID != nil {
		brand.ID = *brandID
		brand.Name = *brandName
		brand.Slug = *brandSlug
		p.Brand = &brand
	}

	return &p, nil
}

func (r *ProductRepoPG) Update(ctx context.Context, p *domain.Product) error {
	q := `UPDATE products SET slug=$2, title=$3, description=$4, base_price_cents=$5, currency=$6, category_id=$7, brand_id=$8, sku=$9, weight=$10, dimensions=$11, is_active=$12, is_featured=$13, updated_at=NOW()
		  WHERE id=$1 RETURNING updated_at`
	return r.DB.QueryRowContext(ctx, q, p.ID, p.Slug, p.Title, p.Description, p.BasePriceCents, p.Currency, p.CategoryID, p.BrandID, p.SKU, p.Weight, p.Dimensions, p.IsActive, p.IsFeatured).
		Scan(&p.UpdatedAt)
}

func (r *ProductRepoPG) Delete(ctx context.Context, id string) error {
	q := `DELETE FROM products WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}

func (r *ProductRepoPG) Search(ctx context.Context, query string, limit, offset int) ([]*domain.Product, error) {
	filters := ProductFilters{
		Search: &query,
		Limit:  limit,
		Offset: offset,
	}
	active := true
	filters.IsActive = &active
	return r.List(ctx, filters)
}

func (r *ProductRepoPG) FindFeatured(ctx context.Context, limit int) ([]*domain.Product, error) {
	filters := ProductFilters{
		Limit: limit,
	}
	active := true
	featured := true
	filters.IsActive = &active
	filters.IsFeatured = &featured
	return r.List(ctx, filters)
}

func (r *ProductRepoPG) FindByCategory(ctx context.Context, categoryID string, limit, offset int) ([]*domain.Product, error) {
	filters := ProductFilters{
		CategoryID: &categoryID,
		Limit:      limit,
		Offset:     offset,
	}
	active := true
	filters.IsActive = &active
	return r.List(ctx, filters)
}

func (r *ProductRepoPG) FindByBrand(ctx context.Context, brandID string, limit, offset int) ([]*domain.Product, error) {
	filters := ProductFilters{
		BrandID: &brandID,
		Limit:   limit,
		Offset:  offset,
	}
	active := true
	filters.IsActive = &active
	return r.List(ctx, filters)
}

func (r *ProductRepoPG) Count(ctx context.Context, filters ProductFilters) (int, error) {
	query := `SELECT COUNT(*) FROM products p`

	var conditions []string
	var args []interface{}
	argIndex := 1

	if filters.CategoryID != nil {
		conditions = append(conditions, fmt.Sprintf("p.category_id = $%d", argIndex))
		args = append(args, *filters.CategoryID)
		argIndex++
	}

	if filters.BrandID != nil {
		conditions = append(conditions, fmt.Sprintf("p.brand_id = $%d", argIndex))
		args = append(args, *filters.BrandID)
		argIndex++
	}

	if filters.MinPrice != nil {
		conditions = append(conditions, fmt.Sprintf("p.base_price_cents >= $%d", argIndex))
		args = append(args, *filters.MinPrice)
		argIndex++
	}

	if filters.MaxPrice != nil {
		conditions = append(conditions, fmt.Sprintf("p.base_price_cents <= $%d", argIndex))
		args = append(args, *filters.MaxPrice)
		argIndex++
	}

	if filters.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("p.is_active = $%d", argIndex))
		args = append(args, *filters.IsActive)
		argIndex++
	}

	if filters.IsFeatured != nil {
		conditions = append(conditions, fmt.Sprintf("p.is_featured = $%d", argIndex))
		args = append(args, *filters.IsFeatured)
		argIndex++
	}

	if filters.Search != nil && *filters.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(p.title ILIKE $%d OR p.description ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+*filters.Search+"%")
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	var count int
	err := r.DB.QueryRowContext(ctx, query, args...).Scan(&count)
	return count, err
}
