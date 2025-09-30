package repo

import (
	"context"
	"database/sql"
	"time"

	"ecom-api/domain"
)

type UserRepo interface {
	Create(ctx context.Context, u *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id string) (*domain.User, error)
	Update(ctx context.Context, u *domain.User) error
	SetResetToken(ctx context.Context, email, token string, expiry time.Time) error
	FindByResetToken(ctx context.Context, token string) (*domain.User, error)
	ClearResetToken(ctx context.Context, userID string) error
	VerifyEmail(ctx context.Context, userID string) error
}

type UserRepoPG struct {
	DB *sql.DB
}

func (r *UserRepoPG) Create(ctx context.Context, u *domain.User) error {
	q := `INSERT INTO users (email, password_hash, name, role) VALUES ($1,$2,$3,$4) RETURNING id, created_at, updated_at`
	return r.DB.QueryRowContext(ctx, q, u.Email, u.PasswordHash, u.Name, u.Role).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
}

func (r *UserRepoPG) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	q := `SELECT id, email, password_hash, name, role, is_email_verified, reset_token, reset_token_expiry, created_at, updated_at FROM users WHERE email=$1`
	var u domain.User
	err := r.DB.QueryRowContext(ctx, q, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.IsEmailVerified, &u.ResetToken, &u.ResetTokenExpiry, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepoPG) FindByID(ctx context.Context, id string) (*domain.User, error) {
	q := `SELECT id, email, password_hash, name, role, is_email_verified, reset_token, reset_token_expiry, created_at, updated_at FROM users WHERE id=$1`
	var u domain.User
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.IsEmailVerified, &u.ResetToken, &u.ResetTokenExpiry, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepoPG) Update(ctx context.Context, u *domain.User) error {
	q := `UPDATE users SET name=$2, email=$3, updated_at=NOW() WHERE id=$1 RETURNING updated_at`
	return r.DB.QueryRowContext(ctx, q, u.ID, u.Name, u.Email).Scan(&u.UpdatedAt)
}

func (r *UserRepoPG) SetResetToken(ctx context.Context, email, token string, expiry time.Time) error {
	q := `UPDATE users SET reset_token=$2, reset_token_expiry=$3, updated_at=NOW() WHERE email=$1`
	_, err := r.DB.ExecContext(ctx, q, email, token, expiry)
	return err
}

func (r *UserRepoPG) FindByResetToken(ctx context.Context, token string) (*domain.User, error) {
	q := `SELECT id, email, password_hash, name, role, is_email_verified, reset_token, reset_token_expiry, created_at, updated_at
		  FROM users WHERE reset_token=$1 AND reset_token_expiry > NOW()`
	var u domain.User
	err := r.DB.QueryRowContext(ctx, q, token).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.IsEmailVerified, &u.ResetToken, &u.ResetTokenExpiry, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepoPG) ClearResetToken(ctx context.Context, userID string) error {
	q := `UPDATE users SET reset_token=NULL, reset_token_expiry=NULL, updated_at=NOW() WHERE id=$1`
	_, err := r.DB.ExecContext(ctx, q, userID)
	return err
}

func (r *UserRepoPG) VerifyEmail(ctx context.Context, userID string) error {
	q := `UPDATE users SET is_email_verified=true, updated_at=NOW() WHERE id=$1`
	_, err := r.DB.ExecContext(ctx, q, userID)
	return err
}
