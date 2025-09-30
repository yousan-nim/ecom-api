package service

import (
	"context"

	"ecom-api/domain"
	"ecom-api/repo"
)

type WishlistService struct {
	WishlistRepo repo.WishlistRepo
	ProductRepo  repo.ProductRepo
	VariantRepo  repo.ProductVariantRepo
	ImageRepo    repo.ProductImageRepo
}

func (s *WishlistService) GetUserWishlist(ctx context.Context, userID string) (*domain.Wishlist, error) {
	wishlist, err := s.WishlistRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Load wishlist items with product details
	items, err := s.WishlistRepo.GetItems(ctx, wishlist.ID)
	if err != nil {
		return nil, err
	}

	// Load additional product details for each item
	for _, item := range items {
		// Load product variants
		variants, err := s.VariantRepo.FindByProductID(ctx, item.Product.ID)
		if err == nil {
			item.Product.Variants = variants
		}

		// Load product images
		images, err := s.ImageRepo.FindByProductID(ctx, item.Product.ID)
		if err == nil {
			item.Product.Images = images
		}
	}

	wishlist.Items = items
	return wishlist, nil
}

func (s *WishlistService) AddToWishlist(ctx context.Context, userID, productID string) error {
	// Ensure wishlist exists for user
	wishlist, err := s.WishlistRepo.FindByUserID(ctx, userID)
	if err != nil {
		// Create wishlist if it doesn't exist
		wishlist, err = s.WishlistRepo.Create(ctx, userID)
		if err != nil {
			return err
		}
	}

	// Verify product exists
	_, err = s.ProductRepo.FindByID(ctx, productID)
	if err != nil {
		return err
	}

	return s.WishlistRepo.AddItem(ctx, wishlist.ID, productID)
}

func (s *WishlistService) RemoveFromWishlist(ctx context.Context, userID, productID string) error {
	wishlist, err := s.WishlistRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}

	return s.WishlistRepo.RemoveItem(ctx, wishlist.ID, productID)
}

func (s *WishlistService) ClearWishlist(ctx context.Context, userID string) error {
	wishlist, err := s.WishlistRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}

	return s.WishlistRepo.Clear(ctx, wishlist.ID)
}

func (s *WishlistService) IsInWishlist(ctx context.Context, userID, productID string) (bool, error) {
	wishlist, err := s.WishlistRepo.FindByUserID(ctx, userID)
	if err != nil {
		return false, err
	}

	return s.WishlistRepo.HasItem(ctx, wishlist.ID, productID)
}

func (s *WishlistService) GetWishlistItemCount(ctx context.Context, userID string) (int, error) {
	wishlist, err := s.WishlistRepo.FindByUserID(ctx, userID)
	if err != nil {
		return 0, err
	}

	return s.WishlistRepo.GetItemCount(ctx, wishlist.ID)
}