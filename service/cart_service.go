package service

import (
	"context"
	"database/sql"

	"ecom-api/domain"
	"ecom-api/repo"
)

type CartService struct {
	CartRepo repo.CartRepo
}

func (s *CartService) ensureCart(ctx context.Context, userID string) (*domain.Cart, error) {
	cart, err := s.CartRepo.FindByUserID(ctx, userID)
	if err == sql.ErrNoRows {
		return s.CartRepo.Create(ctx, userID)
	}
	return cart, err
}

func (s *CartService) GetCart(ctx context.Context, userID string) (*domain.Cart, error) {
	cart, err := s.ensureCart(ctx, userID)
	if err != nil {
		return nil, err
	}

	items, err := s.CartRepo.GetItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	cart.Items = items

	total, err := s.CartRepo.GetTotal(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	cart.Total = total

	return cart, nil
}

func (s *CartService) AddItem(ctx context.Context, userID, productID string, variantID *string, qty int) error {
	cart, err := s.ensureCart(ctx, userID)
	if err != nil {
		return err
	}
	return s.CartRepo.AddItem(ctx, cart.ID, productID, variantID, qty)
}

func (s *CartService) UpdateItemQuantity(ctx context.Context, userID, productID string, variantID *string, qty int) error {
	cart, err := s.ensureCart(ctx, userID)
	if err != nil {
		return err
	}
	return s.CartRepo.UpdateItemQuantity(ctx, cart.ID, productID, variantID, qty)
}

func (s *CartService) RemoveItem(ctx context.Context, userID, productID string, variantID *string) error {
	cart, err := s.ensureCart(ctx, userID)
	if err != nil {
		return err
	}
	return s.CartRepo.RemoveItem(ctx, cart.ID, productID, variantID)
}

func (s *CartService) ClearCart(ctx context.Context, userID string) error {
	cart, err := s.ensureCart(ctx, userID)
	if err != nil {
		return err
	}
	return s.CartRepo.Clear(ctx, cart.ID)
}

func (s *CartService) GetCartTotal(ctx context.Context, userID string) (int, error) {
	cart, err := s.ensureCart(ctx, userID)
	if err != nil {
		return 0, err
	}
	return s.CartRepo.GetTotal(ctx, cart.ID)
}
