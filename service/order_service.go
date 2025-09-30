package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"ecom-api/domain"
	"ecom-api/repo"

	"github.com/google/uuid"
)

type OrderService struct {
	OrderRepo    repo.OrderRepo
	AddressRepo  repo.AddressRepo
	PaymentRepo  repo.PaymentRepo
	ShipmentRepo repo.ShipmentRepo
	CartRepo     repo.CartRepo
}

func (s *OrderService) CreateOrder(ctx context.Context, userID string, req *domain.CreateOrderRequest) (*domain.Order, error) {
	// Get cart
	cart, err := s.CartRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("cart not found: %w", err)
	}

	// Get cart items
	cartItems, err := s.CartRepo.GetItems(ctx, cart.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart items: %w", err)
	}

	if len(cartItems) == 0 {
		return nil, fmt.Errorf("cart is empty")
	}

	// Calculate totals
	subtotal := 0
	var orderItems []domain.OrderItem
	for _, cartItem := range cartItems {
		price := cartItem.Product.BasePriceCents
		if cartItem.Variant != nil {
			price = cartItem.Variant.PriceCents
		}

		orderItem := domain.OrderItem{
			ProductID:  cartItem.ProductID,
			VariantID:  cartItem.VariantID,
			Title:      cartItem.Product.Title,
			PriceCents: price,
			Qty:        cartItem.Qty,
		}

		if cartItem.Variant != nil {
			if cartItem.Variant.Size != nil {
				orderItem.Size = &cartItem.Variant.Size.Name
			}
			if cartItem.Variant.Color != nil {
				orderItem.Color = &cartItem.Variant.Color.Name
			}
		}

		orderItems = append(orderItems, orderItem)
		subtotal += price * cartItem.Qty
	}

	// Calculate tax and shipping (simplified - in production, use tax service)
	taxCents := int(float64(subtotal) * 0.08) // 8% tax
	shippingCents := 0
	if subtotal < 5000 { // Free shipping over $50
		shippingCents = 795 // $7.95 shipping
	}

	totalCents := subtotal + taxCents + shippingCents

	// Generate order number
	orderNumber := fmt.Sprintf("ORD-%d-%s", time.Now().Unix(), uuid.New().String()[:8])

	// Create order
	order := &domain.Order{
		OrderNumber:         orderNumber,
		UserID:              userID,
		Status:              "pending",
		SubtotalCents:       subtotal,
		TaxCents:            taxCents,
		ShippingCents:       shippingCents,
		TotalCents:          totalCents,
		Currency:            req.Currency,
		PaymentStatus:       "pending",
		ShippingAddressID:   req.ShippingAddressID,
		BillingAddressID:    req.BillingAddressID,
		Notes:               req.Notes,
		Items:               orderItems,
	}

	err = s.OrderRepo.Create(ctx, order)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Clear cart
	err = s.CartRepo.Clear(ctx, cart.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to clear cart: %w", err)
	}

	return order, nil
}

func (s *OrderService) GetOrder(ctx context.Context, id string) (*domain.Order, error) {
	return s.OrderRepo.FindByID(ctx, id)
}

func (s *OrderService) GetOrderByNumber(ctx context.Context, orderNumber string) (*domain.Order, error) {
	return s.OrderRepo.FindByOrderNumber(ctx, orderNumber)
}

func (s *OrderService) GetUserOrders(ctx context.Context, userID string, limit, offset int) ([]*domain.Order, error) {
	return s.OrderRepo.FindByUserID(ctx, userID, limit, offset)
}

func (s *OrderService) GetOrders(ctx context.Context, filters repo.OrderFilters) ([]*domain.Order, error) {
	return s.OrderRepo.List(ctx, filters)
}

func (s *OrderService) UpdateOrderStatus(ctx context.Context, id, status string) error {
	return s.OrderRepo.UpdateStatus(ctx, id, status)
}

func (s *OrderService) UpdatePaymentStatus(ctx context.Context, id, paymentStatus, paymentIntentID string) error {
	return s.OrderRepo.UpdatePaymentStatus(ctx, id, paymentStatus, paymentIntentID)
}

func (s *OrderService) CancelOrder(ctx context.Context, id string) error {
	return s.OrderRepo.UpdateStatus(ctx, id, "cancelled")
}

// Address management
func (s *OrderService) CreateAddress(ctx context.Context, addr *domain.Address) error {
	return s.AddressRepo.Create(ctx, addr)
}

func (s *OrderService) GetUserAddresses(ctx context.Context, userID string) ([]*domain.Address, error) {
	return s.AddressRepo.FindByUserID(ctx, userID)
}

func (s *OrderService) UpdateAddress(ctx context.Context, addr *domain.Address) error {
	return s.AddressRepo.Update(ctx, addr)
}

func (s *OrderService) SetDefaultAddress(ctx context.Context, userID, addressID string) error {
	return s.AddressRepo.SetDefault(ctx, userID, addressID)
}

func (s *OrderService) DeleteAddress(ctx context.Context, id string) error {
	return s.AddressRepo.Delete(ctx, id)
}

// Payment management
func (s *OrderService) CreatePayment(ctx context.Context, payment *domain.Payment) error {
	return s.PaymentRepo.Create(ctx, payment)
}

func (s *OrderService) GetOrderPayments(ctx context.Context, orderID string) ([]*domain.Payment, error) {
	return s.PaymentRepo.FindByOrderID(ctx, orderID)
}

func (s *OrderService) GetPaymentByIntent(ctx context.Context, paymentIntentID string) (*domain.Payment, error) {
	return s.PaymentRepo.FindByPaymentIntentID(ctx, paymentIntentID)
}

func (s *OrderService) UpdatePayment(ctx context.Context, payment *domain.Payment) error {
	return s.PaymentRepo.Update(ctx, payment)
}

// Shipment management
func (s *OrderService) CreateShipment(ctx context.Context, shipment *domain.Shipment) error {
	return s.ShipmentRepo.Create(ctx, shipment)
}

func (s *OrderService) GetOrderShipments(ctx context.Context, orderID string) ([]*domain.Shipment, error) {
	return s.ShipmentRepo.FindByOrderID(ctx, orderID)
}

func (s *OrderService) UpdateShipment(ctx context.Context, shipment *domain.Shipment) error {
	return s.ShipmentRepo.Update(ctx, shipment)
}

func (s *OrderService) UpdateShipmentStatus(ctx context.Context, id, status string) error {
	return s.ShipmentRepo.UpdateStatus(ctx, id, status)
}

func (s *OrderService) GetOrderStats(ctx context.Context) (map[string]int, error) {
	return s.OrderRepo.GetOrderStats(ctx)
}
