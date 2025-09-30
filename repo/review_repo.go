package repo

import (
	"context"
	"database/sql"

	"ecom-api/domain"
)

type ReviewRepo interface {
	Create(ctx context.Context, r *domain.Review) error
	FindByProductID(ctx context.Context, productID string, approvedOnly bool) ([]*domain.Review, error)
	FindByUserID(ctx context.Context, userID string) ([]*domain.Review, error)
	FindByID(ctx context.Context, id string) (*domain.Review, error)
	Update(ctx context.Context, r *domain.Review) error
	Approve(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
	GetAverageRating(ctx context.Context, productID string) (float64, error)
	GetProductStats(ctx context.Context, productID string) (map[int]int, error) // rating -> count
}

type ReviewRepoPG struct {
	DB *sql.DB
}

func (r *ReviewRepoPG) Create(ctx context.Context, review *domain.Review) error {
	q := `INSERT INTO reviews (user_id, product_id, rating, title, comment, is_verified)
		  VALUES ($1, $2, $3, $4, $5, $6)
		  RETURNING id, created_at, updated_at`
	return r.DB.QueryRowContext(ctx, q, review.UserID, review.ProductID, review.Rating, review.Title, review.Comment, review.IsVerified).
		Scan(&review.ID, &review.CreatedAt, &review.UpdatedAt)
}

func (r *ReviewRepoPG) FindByProductID(ctx context.Context, productID string, approvedOnly bool) ([]*domain.Review, error) {
	q := `SELECT r.id, r.user_id, r.product_id, r.rating, r.title, r.comment, r.is_verified, r.is_approved, r.created_at, r.updated_at,
		         u.id, u.name, u.email
		  FROM reviews r
		  JOIN users u ON r.user_id = u.id
		  WHERE r.product_id = $1`
	args := []interface{}{productID}

	if approvedOnly {
		q += ` AND r.is_approved = true`
	}
	q += ` ORDER BY r.created_at DESC`

	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []*domain.Review
	for rows.Next() {
		var review domain.Review
		var user domain.User
		err := rows.Scan(
			&review.ID, &review.UserID, &review.ProductID, &review.Rating, &review.Title, &review.Comment, &review.IsVerified, &review.IsApproved, &review.CreatedAt, &review.UpdatedAt,
			&user.ID, &user.Name, &user.Email,
		)
		if err != nil {
			return nil, err
		}
		review.User = &user
		reviews = append(reviews, &review)
	}

	return reviews, rows.Err()
}

func (r *ReviewRepoPG) FindByUserID(ctx context.Context, userID string) ([]*domain.Review, error) {
	q := `SELECT r.id, r.user_id, r.product_id, r.rating, r.title, r.comment, r.is_verified, r.is_approved, r.created_at, r.updated_at,
		         p.id, p.title, p.slug
		  FROM reviews r
		  JOIN products p ON r.product_id = p.id
		  WHERE r.user_id = $1
		  ORDER BY r.created_at DESC`

	rows, err := r.DB.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []*domain.Review
	for rows.Next() {
		var review domain.Review
		var product domain.Product
		err := rows.Scan(
			&review.ID, &review.UserID, &review.ProductID, &review.Rating, &review.Title, &review.Comment, &review.IsVerified, &review.IsApproved, &review.CreatedAt, &review.UpdatedAt,
			&product.ID, &product.Title, &product.Slug,
		)
		if err != nil {
			return nil, err
		}
		review.Product = &product
		reviews = append(reviews, &review)
	}

	return reviews, rows.Err()
}

func (r *ReviewRepoPG) FindByID(ctx context.Context, id string) (*domain.Review, error) {
	q := `SELECT id, user_id, product_id, rating, title, comment, is_verified, is_approved, created_at, updated_at
		  FROM reviews WHERE id = $1`
	var review domain.Review
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&review.ID, &review.UserID, &review.ProductID, &review.Rating, &review.Title, &review.Comment, &review.IsVerified, &review.IsApproved, &review.CreatedAt, &review.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &review, nil
}

func (r *ReviewRepoPG) Update(ctx context.Context, review *domain.Review) error {
	q := `UPDATE reviews SET rating=$2, title=$3, comment=$4, is_approved=$5, updated_at=NOW()
		  WHERE id=$1 RETURNING updated_at`
	return r.DB.QueryRowContext(ctx, q, review.ID, review.Rating, review.Title, review.Comment, review.IsApproved).
		Scan(&review.UpdatedAt)
}

func (r *ReviewRepoPG) Approve(ctx context.Context, id string) error {
	q := `UPDATE reviews SET is_approved = true, updated_at = NOW() WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}

func (r *ReviewRepoPG) Delete(ctx context.Context, id string) error {
	q := `DELETE FROM reviews WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}

func (r *ReviewRepoPG) GetAverageRating(ctx context.Context, productID string) (float64, error) {
	q := `SELECT COALESCE(AVG(rating::float), 0) FROM reviews WHERE product_id = $1 AND is_approved = true`
	var avgRating float64
	err := r.DB.QueryRowContext(ctx, q, productID).Scan(&avgRating)
	return avgRating, err
}

func (r *ReviewRepoPG) GetProductStats(ctx context.Context, productID string) (map[int]int, error) {
	q := `SELECT rating, COUNT(*) FROM reviews WHERE product_id = $1 AND is_approved = true GROUP BY rating`
	rows, err := r.DB.QueryContext(ctx, q, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make(map[int]int)
	for rows.Next() {
		var rating, count int
		err := rows.Scan(&rating, &count)
		if err != nil {
			return nil, err
		}
		stats[rating] = count
	}

	return stats, rows.Err()
}