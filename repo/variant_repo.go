package repo

import (
	"context"
	"database/sql"

	"ecom-api/domain"
)

type SizeRepo interface {
	Create(ctx context.Context, s *domain.Size) error
	FindAll(ctx context.Context) ([]*domain.Size, error)
	FindByID(ctx context.Context, id string) (*domain.Size, error)
	Update(ctx context.Context, s *domain.Size) error
	Delete(ctx context.Context, id string) error
}

type ColorRepo interface {
	Create(ctx context.Context, c *domain.Color) error
	FindAll(ctx context.Context) ([]*domain.Color, error)
	FindByID(ctx context.Context, id string) (*domain.Color, error)
	Update(ctx context.Context, c *domain.Color) error
	Delete(ctx context.Context, id string) error
}

type ProductVariantRepo interface {
	Create(ctx context.Context, v *domain.ProductVariant) error
	FindByProductID(ctx context.Context, productID string) ([]*domain.ProductVariant, error)
	FindByID(ctx context.Context, id string) (*domain.ProductVariant, error)
	FindBySKU(ctx context.Context, sku string) (*domain.ProductVariant, error)
	Update(ctx context.Context, v *domain.ProductVariant) error
	UpdateStock(ctx context.Context, id string, stock int) error
	Delete(ctx context.Context, id string) error
}

type ProductImageRepo interface {
	Create(ctx context.Context, img *domain.ProductImage) error
	FindByProductID(ctx context.Context, productID string) ([]*domain.ProductImage, error)
	Update(ctx context.Context, img *domain.ProductImage) error
	Delete(ctx context.Context, id string) error
	SetPrimary(ctx context.Context, productID, imageID string) error
}

// Size Repository Implementation
type SizeRepoPG struct {
	DB *sql.DB
}

func (r *SizeRepoPG) Create(ctx context.Context, s *domain.Size) error {
	q := `INSERT INTO sizes (name, code, sort_order) VALUES ($1, $2, $3) RETURNING id`
	return r.DB.QueryRowContext(ctx, q, s.Name, s.Code, s.SortOrder).Scan(&s.ID)
}

func (r *SizeRepoPG) FindAll(ctx context.Context) ([]*domain.Size, error) {
	q := `SELECT id, name, code, sort_order FROM sizes ORDER BY sort_order, name`
	rows, err := r.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sizes []*domain.Size
	for rows.Next() {
		var s domain.Size
		err := rows.Scan(&s.ID, &s.Name, &s.Code, &s.SortOrder)
		if err != nil {
			return nil, err
		}
		sizes = append(sizes, &s)
	}
	return sizes, rows.Err()
}

func (r *SizeRepoPG) FindByID(ctx context.Context, id string) (*domain.Size, error) {
	q := `SELECT id, name, code, sort_order FROM sizes WHERE id = $1`
	var s domain.Size
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&s.ID, &s.Name, &s.Code, &s.SortOrder)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SizeRepoPG) Update(ctx context.Context, s *domain.Size) error {
	q := `UPDATE sizes SET name=$2, code=$3, sort_order=$4 WHERE id=$1`
	_, err := r.DB.ExecContext(ctx, q, s.ID, s.Name, s.Code, s.SortOrder)
	return err
}

func (r *SizeRepoPG) Delete(ctx context.Context, id string) error {
	q := `DELETE FROM sizes WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}

// Color Repository Implementation
type ColorRepoPG struct {
	DB *sql.DB
}

func (r *ColorRepoPG) Create(ctx context.Context, c *domain.Color) error {
	q := `INSERT INTO colors (name, hex_code, sort_order) VALUES ($1, $2, $3) RETURNING id`
	return r.DB.QueryRowContext(ctx, q, c.Name, c.HexCode, c.SortOrder).Scan(&c.ID)
}

func (r *ColorRepoPG) FindAll(ctx context.Context) ([]*domain.Color, error) {
	q := `SELECT id, name, hex_code, sort_order FROM colors ORDER BY sort_order, name`
	rows, err := r.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var colors []*domain.Color
	for rows.Next() {
		var c domain.Color
		err := rows.Scan(&c.ID, &c.Name, &c.HexCode, &c.SortOrder)
		if err != nil {
			return nil, err
		}
		colors = append(colors, &c)
	}
	return colors, rows.Err()
}

func (r *ColorRepoPG) FindByID(ctx context.Context, id string) (*domain.Color, error) {
	q := `SELECT id, name, hex_code, sort_order FROM colors WHERE id = $1`
	var c domain.Color
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&c.ID, &c.Name, &c.HexCode, &c.SortOrder)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ColorRepoPG) Update(ctx context.Context, c *domain.Color) error {
	q := `UPDATE colors SET name=$2, hex_code=$3, sort_order=$4 WHERE id=$1`
	_, err := r.DB.ExecContext(ctx, q, c.ID, c.Name, c.HexCode, c.SortOrder)
	return err
}

func (r *ColorRepoPG) Delete(ctx context.Context, id string) error {
	q := `DELETE FROM colors WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}

// Product Variant Repository Implementation
type ProductVariantRepoPG struct {
	DB *sql.DB
}

func (r *ProductVariantRepoPG) Create(ctx context.Context, v *domain.ProductVariant) error {
	q := `INSERT INTO product_variants (product_id, size_id, color_id, sku, price_cents, stock, is_active)
		  VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`
	return r.DB.QueryRowContext(ctx, q, v.ProductID, v.SizeID, v.ColorID, v.SKU, v.PriceCents, v.Stock, v.IsActive).Scan(&v.ID)
}

func (r *ProductVariantRepoPG) FindByProductID(ctx context.Context, productID string) ([]*domain.ProductVariant, error) {
	q := `SELECT pv.id, pv.product_id, pv.size_id, pv.color_id, pv.sku, pv.price_cents, pv.stock, pv.is_active,
		         s.id, s.name, s.code, s.sort_order,
		         c.id, c.name, c.hex_code, c.sort_order
		  FROM product_variants pv
		  LEFT JOIN sizes s ON pv.size_id = s.id
		  LEFT JOIN colors c ON pv.color_id = c.id
		  WHERE pv.product_id = $1
		  ORDER BY s.sort_order, c.sort_order`

	rows, err := r.DB.QueryContext(ctx, q, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var variants []*domain.ProductVariant
	for rows.Next() {
		var v domain.ProductVariant
		var size domain.Size
		var color domain.Color
		var sizeID, colorID *string
		var sizeName, sizeCode *string
		var colorName, colorHex *string
		var sizeSortOrder, colorSortOrder *int

		err := rows.Scan(
			&v.ID, &v.ProductID, &v.SizeID, &v.ColorID, &v.SKU, &v.PriceCents, &v.Stock, &v.IsActive,
			&sizeID, &sizeName, &sizeCode, &sizeSortOrder,
			&colorID, &colorName, &colorHex, &colorSortOrder,
		)
		if err != nil {
			return nil, err
		}

		if sizeID != nil {
			size.ID = *sizeID
			size.Name = *sizeName
			size.Code = *sizeCode
			size.SortOrder = *sizeSortOrder
			v.Size = &size
		}

		if colorID != nil {
			color.ID = *colorID
			color.Name = *colorName
			color.HexCode = *colorHex
			color.SortOrder = *colorSortOrder
			v.Color = &color
		}

		variants = append(variants, &v)
	}

	return variants, rows.Err()
}

func (r *ProductVariantRepoPG) FindByID(ctx context.Context, id string) (*domain.ProductVariant, error) {
	q := `SELECT pv.id, pv.product_id, pv.size_id, pv.color_id, pv.sku, pv.price_cents, pv.stock, pv.is_active,
		         s.id, s.name, s.code, s.sort_order,
		         c.id, c.name, c.hex_code, c.sort_order
		  FROM product_variants pv
		  LEFT JOIN sizes s ON pv.size_id = s.id
		  LEFT JOIN colors c ON pv.color_id = c.id
		  WHERE pv.id = $1`

	var v domain.ProductVariant
	var size domain.Size
	var color domain.Color
	var sizeID, colorID *string
	var sizeName, sizeCode *string
	var colorName, colorHex *string
	var sizeSortOrder, colorSortOrder *int

	err := r.DB.QueryRowContext(ctx, q, id).Scan(
		&v.ID, &v.ProductID, &v.SizeID, &v.ColorID, &v.SKU, &v.PriceCents, &v.Stock, &v.IsActive,
		&sizeID, &sizeName, &sizeCode, &sizeSortOrder,
		&colorID, &colorName, &colorHex, &colorSortOrder,
	)
	if err != nil {
		return nil, err
	}

	if sizeID != nil {
		size.ID = *sizeID
		size.Name = *sizeName
		size.Code = *sizeCode
		size.SortOrder = *sizeSortOrder
		v.Size = &size
	}

	if colorID != nil {
		color.ID = *colorID
		color.Name = *colorName
		color.HexCode = *colorHex
		color.SortOrder = *colorSortOrder
		v.Color = &color
	}

	return &v, nil
}

func (r *ProductVariantRepoPG) FindBySKU(ctx context.Context, sku string) (*domain.ProductVariant, error) {
	q := `SELECT id, product_id, size_id, color_id, sku, price_cents, stock, is_active
		  FROM product_variants WHERE sku = $1`
	var v domain.ProductVariant
	err := r.DB.QueryRowContext(ctx, q, sku).Scan(&v.ID, &v.ProductID, &v.SizeID, &v.ColorID, &v.SKU, &v.PriceCents, &v.Stock, &v.IsActive)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *ProductVariantRepoPG) Update(ctx context.Context, v *domain.ProductVariant) error {
	q := `UPDATE product_variants SET size_id=$2, color_id=$3, sku=$4, price_cents=$5, stock=$6, is_active=$7
		  WHERE id=$1`
	_, err := r.DB.ExecContext(ctx, q, v.ID, v.SizeID, v.ColorID, v.SKU, v.PriceCents, v.Stock, v.IsActive)
	return err
}

func (r *ProductVariantRepoPG) UpdateStock(ctx context.Context, id string, stock int) error {
	q := `UPDATE product_variants SET stock=$2 WHERE id=$1`
	_, err := r.DB.ExecContext(ctx, q, id, stock)
	return err
}

func (r *ProductVariantRepoPG) Delete(ctx context.Context, id string) error {
	q := `DELETE FROM product_variants WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}

// Product Image Repository Implementation
type ProductImageRepoPG struct {
	DB *sql.DB
}

func (r *ProductImageRepoPG) Create(ctx context.Context, img *domain.ProductImage) error {
	q := `INSERT INTO product_images (product_id, url, alt, is_primary, sort_order)
		  VALUES ($1, $2, $3, $4, $5) RETURNING id`
	return r.DB.QueryRowContext(ctx, q, img.ProductID, img.URL, img.Alt, img.IsPrimary, img.SortOrder).Scan(&img.ID)
}

func (r *ProductImageRepoPG) FindByProductID(ctx context.Context, productID string) ([]*domain.ProductImage, error) {
	q := `SELECT id, product_id, url, alt, is_primary, sort_order
		  FROM product_images WHERE product_id = $1 ORDER BY sort_order, created_at`
	rows, err := r.DB.QueryContext(ctx, q, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []*domain.ProductImage
	for rows.Next() {
		var img domain.ProductImage
		err := rows.Scan(&img.ID, &img.ProductID, &img.URL, &img.Alt, &img.IsPrimary, &img.SortOrder)
		if err != nil {
			return nil, err
		}
		images = append(images, &img)
	}
	return images, rows.Err()
}

func (r *ProductImageRepoPG) Update(ctx context.Context, img *domain.ProductImage) error {
	q := `UPDATE product_images SET url=$2, alt=$3, is_primary=$4, sort_order=$5 WHERE id=$1`
	_, err := r.DB.ExecContext(ctx, q, img.ID, img.URL, img.Alt, img.IsPrimary, img.SortOrder)
	return err
}

func (r *ProductImageRepoPG) Delete(ctx context.Context, id string) error {
	q := `DELETE FROM product_images WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}

func (r *ProductImageRepoPG) SetPrimary(ctx context.Context, productID, imageID string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Clear existing primary
	_, err = tx.ExecContext(ctx, `UPDATE product_images SET is_primary = false WHERE product_id = $1`, productID)
	if err != nil {
		return err
	}

	// Set new primary
	_, err = tx.ExecContext(ctx, `UPDATE product_images SET is_primary = true WHERE id = $1`, imageID)
	if err != nil {
		return err
	}

	return tx.Commit()
}