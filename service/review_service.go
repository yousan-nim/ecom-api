package service

import (
	"context"
	"errors"

	"ecom-api/domain"
	"ecom-api/repo"
)

type ReviewService struct {
	ReviewRepo repo.ReviewRepo
	OrderRepo  repo.OrderRepo
}

func (s *ReviewService) CreateReview(ctx context.Context, userID string, req *domain.CreateReviewRequest) (*domain.Review, error) {
	// Verify user has purchased this product
	hasOrder, err := s.hasUserPurchasedProduct(ctx, userID, req.ProductID)
	if err != nil {
		return nil, err
	}
	if !hasOrder {
		return nil, errors.New("you can only review products you have purchased")
	}

	// Check if user already reviewed this product
	existingReview, err := s.ReviewRepo.FindByUserAndProduct(ctx, userID, req.ProductID)
	if err == nil && existingReview != nil {
		return nil, errors.New("you have already reviewed this product")
	}

	// Validate rating
	if req.Rating < 1 || req.Rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}

	review := &domain.Review{
		UserID:     userID,
		ProductID:  req.ProductID,
		Rating:     req.Rating,
		Title:      req.Title,
		Comment:    req.Comment,
		IsApproved: false, // Reviews need admin approval
	}

	err = s.ReviewRepo.Create(ctx, review)
	if err != nil {
		return nil, err
	}

	return s.ReviewRepo.FindByID(ctx, review.ID)
}

func (s *ReviewService) GetReview(ctx context.Context, id string) (*domain.Review, error) {
	return s.ReviewRepo.FindByID(ctx, id)
}

func (s *ReviewService) GetProductReviews(ctx context.Context, productID string, limit, offset int) ([]*domain.Review, error) {
	return s.ReviewRepo.FindByProductID(ctx, productID, true, limit, offset) // Only approved reviews
}

func (s *ReviewService) GetUserReviews(ctx context.Context, userID string, limit, offset int) ([]*domain.Review, error) {
	return s.ReviewRepo.FindByUserID(ctx, userID, limit, offset)
}

func (s *ReviewService) GetAllReviews(ctx context.Context, filters repo.ReviewFilters) ([]*domain.Review, error) {
	return s.ReviewRepo.List(ctx, filters)
}

func (s *ReviewService) UpdateReview(ctx context.Context, reviewID, userID string, req *domain.UpdateReviewRequest) (*domain.Review, error) {
	review, err := s.ReviewRepo.FindByID(ctx, reviewID)
	if err != nil {
		return nil, err
	}

	// Only the review author can update their review
	if review.UserID != userID {
		return nil, errors.New("you can only update your own reviews")
	}

	// Validate rating
	if req.Rating < 1 || req.Rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}

	review.Rating = req.Rating
	review.Title = req.Title
	review.Comment = req.Comment
	review.IsApproved = false // Re-approval needed after edit

	err = s.ReviewRepo.Update(ctx, review)
	if err != nil {
		return nil, err
	}

	return s.ReviewRepo.FindByID(ctx, reviewID)
}

func (s *ReviewService) DeleteReview(ctx context.Context, reviewID, userID string) error {
	review, err := s.ReviewRepo.FindByID(ctx, reviewID)
	if err != nil {
		return err
	}

	// Only the review author can delete their review
	if review.UserID != userID {
		return errors.New("you can only delete your own reviews")
	}

	return s.ReviewRepo.Delete(ctx, reviewID)
}

func (s *ReviewService) ApproveReview(ctx context.Context, reviewID string) error {
	return s.ReviewRepo.Approve(ctx, reviewID)
}

func (s *ReviewService) RejectReview(ctx context.Context, reviewID string) error {
	return s.ReviewRepo.Reject(ctx, reviewID)
}

func (s *ReviewService) GetProductRating(ctx context.Context, productID string) (*domain.ProductRating, error) {
	return s.ReviewRepo.GetProductRating(ctx, productID)
}

func (s *ReviewService) GetReviewStats(ctx context.Context) (map[string]int, error) {
	return s.ReviewRepo.GetReviewStats(ctx)
}

func (s *ReviewService) hasUserPurchasedProduct(ctx context.Context, userID, productID string) (bool, error) {
	// Check if user has any confirmed orders containing this product
	filters := repo.OrderFilters{
		UserID: &userID,
	}
	orders, err := s.OrderRepo.List(ctx, filters)
	if err != nil {
		return false, err
	}

	for _, order := range orders {
		if order.Status == "delivered" || order.Status == "confirmed" {
			for _, item := range order.Items {
				if item.ProductID == productID {
					return true, nil
				}
			}
		}
	}

	return false, nil
}