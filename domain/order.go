package domain

import "time"

type Address struct {
	ID         string    `json:"id" db:"id"`
	UserID     string    `json:"userId" db:"userId"`
	Type       string    `json:"type" db:"type"`
	FirstName  string    `json:"firstName" db:"firstName"`
	LastName   string    `json:"lastName" db:"lastName"`
	Company    *string   `json:"company" db:"company"`
	Address1   string    `json:"address1" db:"address1"`
	Address2   *string   `json:"address2" db:"address2"`
	City       string    `json:"city" db:"city"`
	State      string    `json:"state" db:"state"`
	PostalCode string    `json:"postalCode" db:"postalCode"`
	Country    string    `json:"country" db:"country"`
	Phone      *string   `json:"phone" db:"phone"`
	IsDefault  bool      `json:"isDefault" db:"isDefault"`
	CreatedAt  time.Time `json:"createdAt" db:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt" db:"updatedAt"`
}

type OrderItem struct {
	ID         string  `json:"id" db:"id"`
	OrderID    string  `json:"orderId" db:"orderId"`
	ProductID  string  `json:"productId" db:"productId"`
	VariantID  *string `json:"variantId" db:"variantId"`
	Title      string  `json:"title" db:"title"`
	Size       *string `json:"size" db:"size"`
	Color      *string `json:"color" db:"color"`
	PriceCents int     `json:"priceCents" db:"priceCents"`
	Qty        int     `json:"qty" db:"qty"`

	// Relations
	Product *Product        `json:"product,omitempty"`
	Variant *ProductVariant `json:"variant,omitempty"`
}

type Order struct {
	ID                string    `json:"id" db:"id"`
	OrderNumber       string    `json:"orderNumber" db:"orderNumber"`
	UserID            string    `json:"userId" db:"userId"`
	Status            string    `json:"status" db:"status"`
	SubtotalCents     int       `json:"subtotalCents" db:"subtotalCents"`
	TaxCents          int       `json:"taxCents" db:"taxCents"`
	ShippingCents     int       `json:"shippingCents" db:"shippingCents"`
	TotalCents        int       `json:"totalCents" db:"totalCents"`
	Currency          string    `json:"currency" db:"currency"`
	PaymentStatus     string    `json:"paymentStatus" db:"paymentStatus"`
	PaymentIntentID   *string   `json:"paymentIntentId" db:"paymentIntentId"`
	ShippingAddressID *string   `json:"shippingAddressId" db:"shippingAddressId"`
	BillingAddressID  *string   `json:"billingAddressId" db:"billingAddressId"`
	Notes             *string   `json:"notes" db:"notes"`
	CreatedAt         time.Time `json:"createdAt" db:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt" db:"updatedAt"`

	// Relations
	User            *User      `json:"user,omitempty"`
	ShippingAddress *Address   `json:"shippingAddress,omitempty"`
	BillingAddress  *Address   `json:"billingAddress,omitempty"`
	Items           []OrderItem `json:"items,omitempty"`
	Payments        []Payment   `json:"payments,omitempty"`
	Shipments       []Shipment  `json:"shipments,omitempty"`
}

type Payment struct {
	ID              string     `json:"id" db:"id"`
	OrderID         string     `json:"orderId" db:"orderId"`
	PaymentIntentID string     `json:"paymentIntentId" db:"paymentIntentId"`
	Method          string     `json:"method" db:"method"`
	Status          string     `json:"status" db:"status"`
	AmountCents     int        `json:"amountCents" db:"amountCents"`
	Currency        string     `json:"currency" db:"currency"`
	GatewayResponse *string    `json:"gatewayResponse" db:"gatewayResponse"`
	CreatedAt       time.Time  `json:"createdAt" db:"createdAt"`
	ProcessedAt     *time.Time `json:"processedAt" db:"processedAt"`
}

type Shipment struct {
	ID             string     `json:"id" db:"id"`
	OrderID        string     `json:"orderId" db:"orderId"`
	TrackingNumber *string    `json:"trackingNumber" db:"trackingNumber"`
	Carrier        *string    `json:"carrier" db:"carrier"`
	Method         *string    `json:"method" db:"method"`
	Status         string     `json:"status" db:"status"`
	ShippedAt      *time.Time `json:"shippedAt" db:"shippedAt"`
	DeliveredAt    *time.Time `json:"deliveredAt" db:"deliveredAt"`
	CreatedAt      time.Time  `json:"createdAt" db:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt" db:"updatedAt"`
}
