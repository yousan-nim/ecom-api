package domain

import "time"

type CartItem struct {
	ID        string    `json:"id" db:"id"`
	CartID    string    `json:"cartId" db:"cartId"`
	ProductID string    `json:"productId" db:"productId"`
	VariantID *string   `json:"variantId" db:"variantId"`
	Qty       int       `json:"qty" db:"qty"`
	AddedAt   time.Time `json:"addedAt" db:"addedAt"`

	// Relations
	Product *Product        `json:"product,omitempty"`
	Variant *ProductVariant `json:"variant,omitempty"`
}

type Cart struct {
	ID        string     `json:"id" db:"id"`
	UserID    string     `json:"userId" db:"userId"`
	CreatedAt time.Time  `json:"createdAt" db:"createdAt"`
	Items     []CartItem `json:"items,omitempty"`
}
