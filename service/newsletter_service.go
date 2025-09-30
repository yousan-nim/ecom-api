package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"ecom-api/domain"
	"ecom-api/repo"
)

type NewsletterService struct {
	NewsletterRepo repo.NewsletterRepo
}

func (s *NewsletterService) Subscribe(ctx context.Context, email, name string) (*domain.NewsletterSubscription, error) {
	if !isValidEmail(email) {
		return nil, errors.New("invalid email address")
	}

	// Check if already subscribed
	existing, err := s.NewsletterRepo.FindByEmail(ctx, email)
	if err == nil && existing != nil {
		if existing.IsActive {
			return nil, errors.New("email already subscribed")
		}
		// Reactivate if previously unsubscribed
		existing.IsActive = true
		err = s.NewsletterRepo.Update(ctx, existing)
		if err != nil {
			return nil, err
		}
		return existing, nil
	}

	subscription := &domain.NewsletterSubscription{
		Email:    email,
		Name:     name,
		IsActive: true,
	}

	err = s.NewsletterRepo.Create(ctx, subscription)
	if err != nil {
		return nil, err
	}

	// TODO: Send welcome email
	fmt.Printf("Welcome email sent to %s\n", email)

	return subscription, nil
}

func (s *NewsletterService) Unsubscribe(ctx context.Context, email string) error {
	subscription, err := s.NewsletterRepo.FindByEmail(ctx, email)
	if err != nil {
		return errors.New("subscription not found")
	}

	subscription.IsActive = false
	err = s.NewsletterRepo.Update(ctx, subscription)
	if err != nil {
		return err
	}

	// TODO: Send unsubscribe confirmation email
	fmt.Printf("Unsubscribe confirmation sent to %s\n", email)

	return nil
}

func (s *NewsletterService) UnsubscribeByToken(ctx context.Context, token string) error {
	subscription, err := s.NewsletterRepo.FindByToken(ctx, token)
	if err != nil {
		return errors.New("invalid unsubscribe token")
	}

	subscription.IsActive = false
	return s.NewsletterRepo.Update(ctx, subscription)
}

func (s *NewsletterService) GetAllSubscriptions(ctx context.Context, activeOnly bool, limit, offset int) ([]*domain.NewsletterSubscription, error) {
	return s.NewsletterRepo.List(ctx, activeOnly, limit, offset)
}

func (s *NewsletterService) GetSubscription(ctx context.Context, id string) (*domain.NewsletterSubscription, error) {
	return s.NewsletterRepo.FindByID(ctx, id)
}

func (s *NewsletterService) GetSubscriptionByEmail(ctx context.Context, email string) (*domain.NewsletterSubscription, error) {
	return s.NewsletterRepo.FindByEmail(ctx, email)
}

func (s *NewsletterService) UpdateSubscription(ctx context.Context, id string, name string) error {
	subscription, err := s.NewsletterRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	subscription.Name = name
	return s.NewsletterRepo.Update(ctx, subscription)
}

func (s *NewsletterService) DeleteSubscription(ctx context.Context, id string) error {
	return s.NewsletterRepo.Delete(ctx, id)
}

func (s *NewsletterService) GetSubscriptionStats(ctx context.Context) (map[string]int, error) {
	return s.NewsletterRepo.GetStats(ctx)
}

func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
	return emailRegex.MatchString(email)
}