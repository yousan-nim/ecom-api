package domain

import "time"

type User struct {
	ID               string    `json:"id" db:"id"`
	Email            string    `json:"email" db:"email"`
	PasswordHash     string    `json:"-" db:"passwordHash"`
	Name             string    `json:"name" db:"name"`
	Role             string    `json:"role" db:"role"`
	IsEmailVerified  bool      `json:"isEmailVerified" db:"isEmailVerified"`
	ResetToken       *string   `json:"-" db:"resetToken"`
	ResetTokenExpiry *time.Time `json:"-" db:"resetTokenExpiry"`
	CreatedAt        time.Time `json:"createdAt" db:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt" db:"updatedAt"`
}