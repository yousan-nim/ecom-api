package repo

import (
	"context"
	"database/sql"

	"ecom-api/domain"
)

type WishlistRepo interface {
	Add(ctx context.Context, userID, productID string) error
	Remove(ctx context.Context, userID, productID string) error
	FindByUserID(ctx context.Context, userID string) ([]*domain.Wishlist, error)
	IsInWishlist(ctx context.Context, userID, productID string) (bool, error)
	Clear(ctx context.Context, userID string) error
}

type WishlistRepoPG struct {
	DB *sql.DB
}

func (r *WishlistRepoPG) Add(ctx context.Context, userID, productID string) error {
	q := `INSERT INTO wishlist (user_id, product_id) VALUES ($1, $2)
		  ON CONFLICT (user_id, product_id) DO NOTHING`
	_, err := r.DB.ExecContext(ctx, q, userID, productID)
	return err
}

func (r *WishlistRepoPG) Remove(ctx context.Context, userID, productID string) error {
	q := `DELETE FROM wishlist WHERE user_id = $1 AND product_id = $2`
	_, err := r.DB.ExecContext(ctx, q, userID, productID)
	return err
}

func (r *WishlistRepoPG) FindByUserID(ctx context.Context, userID string) ([]*domain.Wishlist, error) {
	q := `SELECT w.id, w.user_id, w.product_id, w.created_at,
		         p.id, p.title, p.slug, p.base_price_cents, p.currency, p.is_active
		  FROM wishlist w
		  JOIN products p ON w.product_id = p.id
		  WHERE w.user_id = $1 AND p.is_active = true
		  ORDER BY w.created_at DESC`

	rows, err := r.DB.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var wishlistItems []*domain.Wishlist
	for rows.Next() {
		var item domain.Wishlist
		var product domain.Product
		err := rows.Scan(
			&item.ID, &item.UserID, &item.ProductID, &item.CreatedAt,
			&product.ID, &product.Title, &product.Slug, &product.BasePriceCents, &product.Currency, &product.IsActive,
		)
		if err != nil {
			return nil, err
		}
		item.Product = &product
		wishlistItems = append(wishlistItems, &item)
	}

	return wishlistItems, rows.Err()
}

func (r *WishlistRepoPG) IsInWishlist(ctx context.Context, userID, productID string) (bool, error) {
	q := `SELECT EXISTS(SELECT 1 FROM wishlist WHERE user_id = $1 AND product_id = $2)`
	var exists bool
	err := r.DB.QueryRowContext(ctx, q, userID, productID).Scan(&exists)
	return exists, err
}

func (r *WishlistRepoPG) Clear(ctx context.Context, userID string) error {
	q := `DELETE FROM wishlist WHERE user_id = $1`
	_, err := r.DB.ExecContext(ctx, q, userID)
	return err
}