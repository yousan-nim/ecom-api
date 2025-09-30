package domain

import "time"

type Category struct {
	ID          string     `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	Slug        string     `json:"slug" db:"slug"`
	Description *string    `json:"description" db:"description"`
	ParentID    *string    `json:"parentId" db:"parentId"`
	IsActive    bool       `json:"isActive" db:"isActive"`
	CreatedAt   time.Time  `json:"createdAt" db:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt" db:"updatedAt"`
}

type Brand struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Slug        string    `json:"slug" db:"slug"`
	Description *string   `json:"description" db:"description"`
	Logo        *string   `json:"logo" db:"logo"`
	Website     *string   `json:"website" db:"website"`
	IsActive    bool      `json:"isActive" db:"isActive"`
	CreatedAt   time.Time `json:"createdAt" db:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updatedAt"`
}

type Size struct {
	ID        string `json:"id" db:"id"`
	Name      string `json:"name" db:"name"`
	Code      string `json:"code" db:"code"`
	SortOrder int    `json:"sortOrder" db:"sortOrder"`
}

type Color struct {
	ID        string `json:"id" db:"id"`
	Name      string `json:"name" db:"name"`
	HexCode   string `json:"hexCode" db:"hexCode"`
	SortOrder int    `json:"sortOrder" db:"sortOrder"`
}

type Product struct {
	ID             string    `json:"id" db:"id"`
	Slug           string    `json:"slug" db:"slug"`
	Title          string    `json:"title" db:"title"`
	Description    *string   `json:"description" db:"description"`
	BasePriceCents int       `json:"basePriceCents" db:"basePriceCents"`
	Currency       string    `json:"currency" db:"currency"`
	CategoryID     string    `json:"categoryId" db:"categoryId"`
	BrandID        *string   `json:"brandId" db:"brandId"`
	SKU            *string   `json:"sku" db:"sku"`
	Weight         *float64  `json:"weight" db:"weight"`
	Dimensions     *string   `json:"dimensions" db:"dimensions"`
	IsActive       bool      `json:"isActive" db:"isActive"`
	IsFeatured     bool      `json:"isFeatured" db:"isFeatured"`
	CreatedAt      time.Time `json:"createdAt" db:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt" db:"updatedAt"`

	// Relations
	Category *Category        `json:"category,omitempty"`
	Brand    *Brand           `json:"brand,omitempty"`
	Images   []ProductImage   `json:"images,omitempty"`
	Variants []ProductVariant `json:"variants,omitempty"`
}

type ProductImage struct {
	ID        string `json:"id" db:"id"`
	ProductID string `json:"productId" db:"productId"`
	URL       string `json:"url" db:"url"`
	Alt       *string `json:"alt" db:"alt"`
	IsPrimary bool   `json:"isPrimary" db:"isPrimary"`
	SortOrder int    `json:"sortOrder" db:"sortOrder"`
}

type ProductVariant struct {
	ID         string  `json:"id" db:"id"`
	ProductID  string  `json:"productId" db:"productId"`
	SizeID     *string `json:"sizeId" db:"sizeId"`
	ColorID    *string `json:"colorId" db:"colorId"`
	SKU        string  `json:"sku" db:"sku"`
	PriceCents int     `json:"priceCents" db:"priceCents"`
	Stock      int     `json:"stock" db:"stock"`
	IsActive   bool    `json:"isActive" db:"isActive"`

	// Relations
	Size  *Size  `json:"size,omitempty"`
	Color *Color `json:"color,omitempty"`
}