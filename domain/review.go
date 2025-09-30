package domain

import "time"

type Review struct {
	ID         string    `json:"id" db:"id"`
	UserID     string    `json:"userId" db:"userId"`
	ProductID  string    `json:"productId" db:"productId"`
	Rating     int       `json:"rating" db:"rating"`
	Title      *string   `json:"title" db:"title"`
	Comment    *string   `json:"comment" db:"comment"`
	IsVerified bool      `json:"isVerified" db:"isVerified"`
	IsApproved bool      `json:"isApproved" db:"isApproved"`
	CreatedAt  time.Time `json:"createdAt" db:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt" db:"updatedAt"`

	// Relations
	User    *User    `json:"user,omitempty"`
	Product *Product `json:"product,omitempty"`
}

type Coupon struct {
	ID                string     `json:"id" db:"id"`
	Code              string     `json:"code" db:"code"`
	Name              string     `json:"name" db:"name"`
	Description       *string    `json:"description" db:"description"`
	Type              string     `json:"type" db:"type"` // "percentage" | "fixed"
	Value             int        `json:"value" db:"value"`
	MinimumCents      *int       `json:"minimumCents" db:"minimumCents"`
	MaxUsageCount     *int       `json:"maxUsageCount" db:"maxUsageCount"`
	CurrentUsageCount int        `json:"currentUsageCount" db:"currentUsageCount"`
	IsActive          bool       `json:"isActive" db:"isActive"`
	StartDate         *time.Time `json:"startDate" db:"startDate"`
	EndDate           *time.Time `json:"endDate" db:"endDate"`
	CreatedAt         time.Time  `json:"createdAt" db:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt" db:"updatedAt"`
}

type Wishlist struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"userId" db:"userId"`
	ProductID string    `json:"productId" db:"productId"`
	CreatedAt time.Time `json:"createdAt" db:"createdAt"`

	// Relations
	User    *User    `json:"user,omitempty"`
	Product *Product `json:"product,omitempty"`
}

type Newsletter struct {
	ID             string     `json:"id" db:"id"`
	Email          string     `json:"email" db:"email"`
	IsActive       bool       `json:"isActive" db:"isActive"`
	SubscribedAt   time.Time  `json:"subscribedAt" db:"subscribedAt"`
	UnsubscribedAt *time.Time `json:"unsubscribedAt" db:"unsubscribedAt"`
}