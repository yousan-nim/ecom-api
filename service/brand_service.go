package service

import (
	"context"
	"errors"
	"strings"

	"ecom-api/domain"
	"ecom-api/repo"
)

type BrandService struct {
	BrandRepo repo.BrandRepo
}

func (s *BrandService) Create(ctx context.Context, name, description, logo, website string) (*domain.Brand, error) {
	if name == "" {
		return nil, errors.New("brand name is required")
	}

	brand := &domain.Brand{
		Name:        name,
		Slug:        s.generateSlug(name),
		Description: &description,
		Logo:        &logo,
		Website:     &website,
		IsActive:    true,
	}

	// Set nil for empty optional fields
	if description == "" {
		brand.Description = nil
	}
	if logo == "" {
		brand.Logo = nil
	}
	if website == "" {
		brand.Website = nil
	}

	err := s.BrandRepo.Create(ctx, brand)
	if err != nil {
		return nil, err
	}

	return brand, nil
}

func (s *BrandService) GetAll(ctx context.Context, activeOnly bool) ([]*domain.Brand, error) {
	return s.BrandRepo.FindAll(ctx, activeOnly)
}

func (s *BrandService) GetByID(ctx context.Context, id string) (*domain.Brand, error) {
	return s.BrandRepo.FindByID(ctx, id)
}

func (s *BrandService) GetBySlug(ctx context.Context, slug string) (*domain.Brand, error) {
	return s.BrandRepo.FindBySlug(ctx, slug)
}

func (s *BrandService) Update(ctx context.Context, id, name, description, logo, website string, isActive bool) (*domain.Brand, error) {
	if name == "" {
		return nil, errors.New("brand name is required")
	}

	brand, err := s.BrandRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	brand.Name = name
	brand.Slug = s.generateSlug(name)
	brand.IsActive = isActive

	// Set description
	if description == "" {
		brand.Description = nil
	} else {
		brand.Description = &description
	}

	// Set logo
	if logo == "" {
		brand.Logo = nil
	} else {
		brand.Logo = &logo
	}

	// Set website
	if website == "" {
		brand.Website = nil
	} else {
		brand.Website = &website
	}

	err = s.BrandRepo.Update(ctx, brand)
	if err != nil {
		return nil, err
	}

	return brand, nil
}

func (s *BrandService) Delete(ctx context.Context, id string) error {
	// TODO: Check if brand has products
	// For now, we'll allow deletion
	return s.BrandRepo.Delete(ctx, id)
}

func (s *BrandService) Activate(ctx context.Context, id string) error {
	brand, err := s.BrandRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	brand.IsActive = true
	return s.BrandRepo.Update(ctx, brand)
}

func (s *BrandService) Deactivate(ctx context.Context, id string) error {
	brand, err := s.BrandRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	brand.IsActive = false
	return s.BrandRepo.Update(ctx, brand)
}

func (s *BrandService) generateSlug(name string) string {
	// Convert to lowercase
	slug := strings.ToLower(name)

	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")

	// Remove special characters (keep only alphanumeric and hyphens)
	var result strings.Builder
	for _, char := range slug {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' {
			result.WriteRune(char)
		}
	}

	// Remove multiple consecutive hyphens
	slug = result.String()
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}

	// Trim hyphens from start and end
	slug = strings.Trim(slug, "-")

	return slug
}