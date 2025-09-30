package service

import (
	"context"
	"errors"
	"fmt"

	"ecom-api/domain"
	"ecom-api/repo"

	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/paymentintent"
	"github.com/stripe/stripe-go/v76/webhook"
)

type PaymentService struct {
	PaymentRepo repo.PaymentRepo
	OrderRepo   repo.OrderRepo
	StripeKey   string
}

func NewPaymentService(paymentRepo repo.PaymentRepo, orderRepo repo.OrderRepo, stripeKey string) *PaymentService {
	stripe.Key = stripeKey
	return &PaymentService{
		PaymentRepo: paymentRepo,
		OrderRepo:   orderRepo,
		StripeKey:   stripeKey,
	}
}

func (s *PaymentService) CreatePaymentIntent(ctx context.Context, orderID string) (*stripe.PaymentIntent, error) {
	order, err := s.OrderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}

	if order.PaymentStatus != "pending" {
		return nil, errors.New("order payment is not pending")
	}

	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(int64(order.TotalCents)),
		Currency: stripe.String(order.Currency),
		Metadata: map[string]string{
			"order_id":     order.ID,
			"order_number": order.OrderNumber,
			"user_id":      order.UserID,
		},
		AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
	}

	pi, err := paymentintent.New(params)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment intent: %w", err)
	}

	// Update order with payment intent ID
	err = s.OrderRepo.UpdatePaymentStatus(ctx, orderID, "processing", pi.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to update order payment status: %w", err)
	}

	return pi, nil
}

func (s *PaymentService) ConfirmPayment(ctx context.Context, paymentIntentID string) error {
	pi, err := paymentintent.Get(paymentIntentID, nil)
	if err != nil {
		return fmt.Errorf("failed to get payment intent: %w", err)
	}

	orderID := pi.Metadata["order_id"]
	if orderID == "" {
		return errors.New("order ID not found in payment intent metadata")
	}

	var paymentStatus string
	switch pi.Status {
	case stripe.PaymentIntentStatusSucceeded:
		paymentStatus = "paid"
	case stripe.PaymentIntentStatusRequiresAction:
		paymentStatus = "requires_action"
	case stripe.PaymentIntentStatusRequiresPaymentMethod:
		paymentStatus = "requires_payment_method"
	case stripe.PaymentIntentStatusProcessing:
		paymentStatus = "processing"
	case stripe.PaymentIntentStatusCanceled:
		paymentStatus = "cancelled"
	default:
		paymentStatus = "pending"
	}

	// Update order payment status
	err = s.OrderRepo.UpdatePaymentStatus(ctx, orderID, paymentStatus, paymentIntentID)
	if err != nil {
		return fmt.Errorf("failed to update order payment status: %w", err)
	}

	// If payment succeeded, update order status
	if paymentStatus == "paid" {
		err = s.OrderRepo.UpdateStatus(ctx, orderID, "confirmed")
		if err != nil {
			return fmt.Errorf("failed to update order status: %w", err)
		}
	}

	// Create payment record
	payment := &domain.Payment{
		OrderID:          orderID,
		PaymentIntentID:  paymentIntentID,
		Method:           "stripe",
		Status:           paymentStatus,
		AmountCents:      int(pi.Amount),
		Currency:         string(pi.Currency),
		GatewayResponse:  fmt.Sprintf("status: %s", pi.Status),
	}

	if paymentStatus == "paid" {
		now := &domain.NullTime{Valid: true, Time: pi.Created}
		payment.ProcessedAt = now
	}

	err = s.PaymentRepo.Create(ctx, payment)
	if err != nil {
		return fmt.Errorf("failed to create payment record: %w", err)
	}

	return nil
}

func (s *PaymentService) HandleWebhook(ctx context.Context, payload []byte, signature string, endpointSecret string) error {
	event, err := webhook.ConstructEvent(payload, signature, endpointSecret)
	if err != nil {
		return fmt.Errorf("failed to verify webhook signature: %w", err)
	}

	switch event.Type {
	case "payment_intent.succeeded":
		var pi stripe.PaymentIntent
		err := event.Data.Object.UnmarshalInto(&pi)
		if err != nil {
			return fmt.Errorf("failed to parse webhook data: %w", err)
		}
		return s.ConfirmPayment(ctx, pi.ID)

	case "payment_intent.payment_failed":
		var pi stripe.PaymentIntent
		err := event.Data.Object.UnmarshalInto(&pi)
		if err != nil {
			return fmt.Errorf("failed to parse webhook data: %w", err)
		}

		orderID := pi.Metadata["order_id"]
		if orderID != "" {
			err = s.OrderRepo.UpdatePaymentStatus(ctx, orderID, "failed", pi.ID)
			if err != nil {
				return fmt.Errorf("failed to update order payment status: %w", err)
			}
		}

	case "payment_intent.canceled":
		var pi stripe.PaymentIntent
		err := event.Data.Object.UnmarshalInto(&pi)
		if err != nil {
			return fmt.Errorf("failed to parse webhook data: %w", err)
		}

		orderID := pi.Metadata["order_id"]
		if orderID != "" {
			err = s.OrderRepo.UpdatePaymentStatus(ctx, orderID, "cancelled", pi.ID)
			if err != nil {
				return fmt.Errorf("failed to update order payment status: %w", err)
			}
		}
	}

	return nil
}

func (s *PaymentService) GetPaymentIntent(ctx context.Context, paymentIntentID string) (*stripe.PaymentIntent, error) {
	pi, err := paymentintent.Get(paymentIntentID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment intent: %w", err)
	}
	return pi, nil
}

func (s *PaymentService) CancelPayment(ctx context.Context, paymentIntentID string) error {
	_, err := paymentintent.Cancel(paymentIntentID, nil)
	if err != nil {
		return fmt.Errorf("failed to cancel payment intent: %w", err)
	}

	// Update order payment status
	pi, err := paymentintent.Get(paymentIntentID, nil)
	if err != nil {
		return fmt.Errorf("failed to get payment intent: %w", err)
	}

	orderID := pi.Metadata["order_id"]
	if orderID != "" {
		err = s.OrderRepo.UpdatePaymentStatus(ctx, orderID, "cancelled", paymentIntentID)
		if err != nil {
			return fmt.Errorf("failed to update order payment status: %w", err)
		}
	}

	return nil
}

func (s *PaymentService) RefundPayment(ctx context.Context, paymentIntentID string, amount *int64) error {
	// Get payment intent to find the charge
	pi, err := paymentintent.Get(paymentIntentID, nil)
	if err != nil {
		return fmt.Errorf("failed to get payment intent: %w", err)
	}

	if pi.Status != stripe.PaymentIntentStatusSucceeded {
		return errors.New("payment intent is not succeeded")
	}

	// Stripe will handle refunds automatically for successful payment intents
	refundParams := &stripe.RefundParams{
		PaymentIntent: stripe.String(paymentIntentID),
	}

	if amount != nil {
		refundParams.Amount = amount
	}

	_, err = stripe.New().Refunds.New(refundParams)
	if err != nil {
		return fmt.Errorf("failed to create refund: %w", err)
	}

	// Update order status
	orderID := pi.Metadata["order_id"]
	if orderID != "" {
		status := "refunded"
		if amount != nil && *amount < pi.Amount {
			status = "partially_refunded"
		}
		err = s.OrderRepo.UpdateStatus(ctx, orderID, status)
		if err != nil {
			return fmt.Errorf("failed to update order status: %w", err)
		}
	}

	return nil
}