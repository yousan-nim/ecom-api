package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"ecom-api/domain"
	"ecom-api/repo"
)

type CouponService struct {
	CouponRepo repo.CouponRepo
	OrderRepo  repo.OrderRepo
}

func (s *CouponService) CreateCoupon(ctx context.Context, coupon *domain.Coupon) error {
	// Validate coupon data
	if coupon.Code == "" {
		return errors.New("coupon code is required")
	}
	if coupon.DiscountType == "" {
		return errors.New("discount type is required")
	}
	if coupon.DiscountValue <= 0 {
		return errors.New("discount value must be positive")
	}

	// Normalize code to uppercase
	coupon.Code = strings.ToUpper(coupon.Code)

	// Check if code already exists
	existing, err := s.CouponRepo.FindByCode(ctx, coupon.Code)
	if err == nil && existing != nil {
		return errors.New("coupon code already exists")
	}

	// Set defaults
	if coupon.IsActive == nil {
		active := true
		coupon.IsActive = &active
	}

	return s.CouponRepo.Create(ctx, coupon)
}

func (s *CouponService) GetCoupon(ctx context.Context, id string) (*domain.Coupon, error) {
	return s.CouponRepo.FindByID(ctx, id)
}

func (s *CouponService) GetCouponByCode(ctx context.Context, code string) (*domain.Coupon, error) {
	return s.CouponRepo.FindByCode(ctx, strings.ToUpper(code))
}

func (s *CouponService) GetAllCoupons(ctx context.Context, limit, offset int) ([]*domain.Coupon, error) {
	return s.CouponRepo.List(ctx, limit, offset)
}

func (s *CouponService) UpdateCoupon(ctx context.Context, coupon *domain.Coupon) error {
	// Validate coupon data
	if coupon.Code == "" {
		return errors.New("coupon code is required")
	}
	if coupon.DiscountType == "" {
		return errors.New("discount type is required")
	}
	if coupon.DiscountValue <= 0 {
		return errors.New("discount value must be positive")
	}

	// Normalize code to uppercase
	coupon.Code = strings.ToUpper(coupon.Code)

	return s.CouponRepo.Update(ctx, coupon)
}

func (s *CouponService) DeleteCoupon(ctx context.Context, id string) error {
	return s.CouponRepo.Delete(ctx, id)
}

func (s *CouponService) ValidateCoupon(ctx context.Context, code string, orderTotal int) (*domain.CouponValidation, error) {
	coupon, err := s.CouponRepo.FindByCode(ctx, strings.ToUpper(code))
	if err != nil {
		return &domain.CouponValidation{
			Valid:   false,
			Message: "Coupon not found",
		}, nil
	}

	// Check if coupon is active
	if coupon.IsActive == nil || !*coupon.IsActive {
		return &domain.CouponValidation{
			Valid:   false,
			Message: "Coupon is not active",
		}, nil
	}

	// Check expiry date
	if coupon.ExpiryDate != nil && time.Now().After(*coupon.ExpiryDate) {
		return &domain.CouponValidation{
			Valid:   false,
			Message: "Coupon has expired",
		}, nil
	}

	// Check start date
	if coupon.StartDate != nil && time.Now().Before(*coupon.StartDate) {
		return &domain.CouponValidation{
			Valid:   false,
			Message: "Coupon is not yet active",
		}, nil
	}

	// Check usage limit
	if coupon.MaxUses != nil {
		usageCount, err := s.CouponRepo.GetUsageCount(ctx, coupon.ID)
		if err != nil {
			return &domain.CouponValidation{
				Valid:   false,
				Message: "Error checking coupon usage",
			}, nil
		}

		if usageCount >= *coupon.MaxUses {
			return &domain.CouponValidation{
				Valid:   false,
				Message: "Coupon usage limit exceeded",
			}, nil
		}
	}

	// Check minimum order amount
	if coupon.MinOrderAmount != nil && orderTotal < *coupon.MinOrderAmount {
		return &domain.CouponValidation{
			Valid:   false,
			Message: "Order total does not meet minimum amount requirement",
		}, nil
	}

	// Calculate discount
	discountAmount := s.calculateDiscount(coupon, orderTotal)

	return &domain.CouponValidation{
		Valid:          true,
		Message:        "Coupon is valid",
		DiscountAmount: discountAmount,
		Coupon:         coupon,
	}, nil
}

func (s *CouponService) ApplyCoupon(ctx context.Context, orderID, code string) error {
	order, err := s.OrderRepo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}

	validation, err := s.ValidateCoupon(ctx, code, order.SubtotalCents)
	if err != nil {
		return err
	}

	if !validation.Valid {
		return errors.New(validation.Message)
	}

	// Record coupon usage
	return s.CouponRepo.RecordUsage(ctx, validation.Coupon.ID, orderID, order.UserID)
}

func (s *CouponService) GetCouponUsage(ctx context.Context, couponID string) ([]*domain.CouponUsage, error) {
	return s.CouponRepo.GetUsage(ctx, couponID)
}

func (s *CouponService) GetCouponStats(ctx context.Context) (map[string]int, error) {
	return s.CouponRepo.GetStats(ctx)
}

func (s *CouponService) calculateDiscount(coupon *domain.Coupon, orderTotal int) int {
	switch coupon.DiscountType {
	case "percentage":
		discount := int(float64(orderTotal) * float64(coupon.DiscountValue) / 100.0)
		if coupon.MaxDiscountAmount != nil && discount > *coupon.MaxDiscountAmount {
			discount = *coupon.MaxDiscountAmount
		}
		return discount
	case "fixed":
		discount := coupon.DiscountValue
		if discount > orderTotal {
			discount = orderTotal
		}
		return discount
	default:
		return 0
	}
}