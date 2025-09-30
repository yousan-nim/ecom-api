package repo

import (
	"context"
	"database/sql"

	"ecom-api/domain"
)

type CartRepo interface {
	FindByUserID(ctx context.Context, userID string) (*domain.Cart, error)
	Create(ctx context.Context, userID string) (*domain.Cart, error)
	AddItem(ctx context.Context, cartID, productID string, variantID *string, qty int) error
	UpdateItemQuantity(ctx context.Context, cartID, productID string, variantID *string, qty int) error
	RemoveItem(ctx context.Context, cartID, productID string, variantID *string) error
	GetItems(ctx context.Context, cartID string) ([]*domain.CartItem, error)
	Clear(ctx context.Context, cartID string) error
	GetTotal(ctx context.Context, cartID string) (int, error)
	Delete(ctx context.Context, cartID string) error
}

type CartRepoPG struct {
	DB *sql.DB
}

func (r *CartRepoPG) FindByUserID(ctx context.Context, userID string) (*domain.Cart, error) {
	q := `SELECT id, user_id, created_at FROM carts WHERE user_id = $1`
	var cart domain.Cart
	err := r.DB.QueryRowContext(ctx, q, userID).Scan(&cart.ID, &cart.UserID, &cart.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

func (r *CartRepoPG) Create(ctx context.Context, userID string) (*domain.Cart, error) {
	q := `INSERT INTO carts (user_id) VALUES ($1) RETURNING id, user_id, created_at`
	var cart domain.Cart
	err := r.DB.QueryRowContext(ctx, q, userID).Scan(&cart.ID, &cart.UserID, &cart.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

func (r *CartRepoPG) AddItem(ctx context.Context, cartID, productID string, variantID *string, qty int) error {
	q := `INSERT INTO cart_items (cart_id, product_id, variant_id, qty)
		  VALUES ($1, $2, $3, $4)
		  ON CONFLICT (cart_id, product_id, variant_id)
		  DO UPDATE SET qty = cart_items.qty + EXCLUDED.qty, added_at = NOW()`
	_, err := r.DB.ExecContext(ctx, q, cartID, productID, variantID, qty)
	return err
}

func (r *CartRepoPG) UpdateItemQuantity(ctx context.Context, cartID, productID string, variantID *string, qty int) error {
	q := `UPDATE cart_items SET qty = $4, added_at = NOW()
		  WHERE cart_id = $1 AND product_id = $2 AND variant_id IS NOT DISTINCT FROM $3`
	_, err := r.DB.ExecContext(ctx, q, cartID, productID, variantID, qty)
	return err
}

func (r *CartRepoPG) RemoveItem(ctx context.Context, cartID, productID string, variantID *string) error {
	q := `DELETE FROM cart_items
		  WHERE cart_id = $1 AND product_id = $2 AND variant_id IS NOT DISTINCT FROM $3`
	_, err := r.DB.ExecContext(ctx, q, cartID, productID, variantID)
	return err
}

func (r *CartRepoPG) GetItems(ctx context.Context, cartID string) ([]*domain.CartItem, error) {
	q := `SELECT ci.id, ci.cart_id, ci.product_id, ci.variant_id, ci.qty, ci.added_at,
		         p.id, p.title, p.slug, p.base_price_cents, p.currency,
		         pv.id, pv.sku, pv.price_cents, pv.stock,
		         s.id, s.name, s.code,
		         c.id, c.name, c.hex_code
		  FROM cart_items ci
		  JOIN products p ON ci.product_id = p.id
		  LEFT JOIN product_variants pv ON ci.variant_id = pv.id
		  LEFT JOIN sizes s ON pv.size_id = s.id
		  LEFT JOIN colors c ON pv.color_id = c.id
		  WHERE ci.cart_id = $1
		  ORDER BY ci.added_at DESC`

	rows, err := r.DB.QueryContext(ctx, q, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*domain.CartItem
	for rows.Next() {
		var item domain.CartItem
		var product domain.Product
		var variant *domain.ProductVariant
		var size *domain.Size
		var color *domain.Color

		var variantID, variantSKU *string
		var variantPrice, variantStock *int
		var sizeID, sizeName, sizeCode *string
		var colorID, colorName, colorHex *string

		err := rows.Scan(
			&item.ID, &item.CartID, &item.ProductID, &item.VariantID, &item.Qty, &item.AddedAt,
			&product.ID, &product.Title, &product.Slug, &product.BasePriceCents, &product.Currency,
			&variantID, &variantSKU, &variantPrice, &variantStock,
			&sizeID, &sizeName, &sizeCode,
			&colorID, &colorName, &colorHex,
		)
		if err != nil {
			return nil, err
		}

		item.Product = &product

		if variantID != nil {
			variant = &domain.ProductVariant{
				ID:         *variantID,
				SKU:        *variantSKU,
				PriceCents: *variantPrice,
				Stock:      *variantStock,
			}

			if sizeID != nil {
				size = &domain.Size{
					ID:   *sizeID,
					Name: *sizeName,
					Code: *sizeCode,
				}
				variant.Size = size
			}

			if colorID != nil {
				color = &domain.Color{
					ID:      *colorID,
					Name:    *colorName,
					HexCode: *colorHex,
				}
				variant.Color = color
			}

			item.Variant = variant
		}

		items = append(items, &item)
	}

	return items, rows.Err()
}

func (r *CartRepoPG) Clear(ctx context.Context, cartID string) error {
	q := `DELETE FROM cart_items WHERE cart_id = $1`
	_, err := r.DB.ExecContext(ctx, q, cartID)
	return err
}

func (r *CartRepoPG) GetTotal(ctx context.Context, cartID string) (int, error) {
	q := `SELECT COALESCE(SUM(
		CASE
			WHEN ci.variant_id IS NOT NULL THEN pv.price_cents * ci.qty
			ELSE p.base_price_cents * ci.qty
		END
	), 0) as total
	FROM cart_items ci
	JOIN products p ON ci.product_id = p.id
	LEFT JOIN product_variants pv ON ci.variant_id = pv.id
	WHERE ci.cart_id = $1`

	var total int
	err := r.DB.QueryRowContext(ctx, q, cartID).Scan(&total)
	return total, err
}

func (r *CartRepoPG) Delete(ctx context.Context, cartID string) error {
	q := `DELETE FROM carts WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, cartID)
	return err
}
