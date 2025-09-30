package repo

import (
	"context"
	"database/sql"
	"time"

	"ecom-api/domain"
)

type NewsletterRepo interface {
	Subscribe(ctx context.Context, email string) error
	Unsubscribe(ctx context.Context, email string) error
	FindByEmail(ctx context.Context, email string) (*domain.Newsletter, error)
	FindAll(ctx context.Context, activeOnly bool) ([]*domain.Newsletter, error)
	IsSubscribed(ctx context.Context, email string) (bool, error)
}

type NewsletterRepoPG struct {
	DB *sql.DB
}

func (r *NewsletterRepoPG) Subscribe(ctx context.Context, email string) error {
	q := `INSERT INTO newsletter (email, is_active, subscribed_at)
		  VALUES ($1, true, NOW())
		  ON CONFLICT (email) DO UPDATE SET
		    is_active = true,
		    subscribed_at = NOW(),
		    unsubscribed_at = NULL
		  RETURNING id`
	var id string
	return r.DB.QueryRowContext(ctx, q, email).Scan(&id)
}

func (r *NewsletterRepoPG) Unsubscribe(ctx context.Context, email string) error {
	q := `UPDATE newsletter SET is_active = false, unsubscribed_at = NOW() WHERE email = $1`
	_, err := r.DB.ExecContext(ctx, q, email)
	return err
}

func (r *NewsletterRepoPG) FindByEmail(ctx context.Context, email string) (*domain.Newsletter, error) {
	q := `SELECT id, email, is_active, subscribed_at, unsubscribed_at
		  FROM newsletter WHERE email = $1`
	var n domain.Newsletter
	err := r.DB.QueryRowContext(ctx, q, email).Scan(&n.ID, &n.Email, &n.IsActive, &n.SubscribedAt, &n.UnsubscribedAt)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *NewsletterRepoPG) FindAll(ctx context.Context, activeOnly bool) ([]*domain.Newsletter, error) {
	q := `SELECT id, email, is_active, subscribed_at, unsubscribed_at FROM newsletter`
	args := []interface{}{}

	if activeOnly {
		q += ` WHERE is_active = true`
	}
	q += ` ORDER BY subscribed_at DESC`

	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var newsletters []*domain.Newsletter
	for rows.Next() {
		var n domain.Newsletter
		err := rows.Scan(&n.ID, &n.Email, &n.IsActive, &n.SubscribedAt, &n.UnsubscribedAt)
		if err != nil {
			return nil, err
		}
		newsletters = append(newsletters, &n)
	}

	return newsletters, rows.Err()
}

func (r *NewsletterRepoPG) IsSubscribed(ctx context.Context, email string) (bool, error) {
	q := `SELECT EXISTS(SELECT 1 FROM newsletter WHERE email = $1 AND is_active = true)`
	var exists bool
	err := r.DB.QueryRowContext(ctx, q, email).Scan(&exists)
	return exists, err
}