package service

import (
	"context"
	"errors"
	"strings"

	"ecom-api/domain"
	"ecom-api/repo"
)

type CategoryService struct {
	CategoryRepo repo.CategoryRepo
}

func (s *CategoryService) Create(ctx context.Context, name, description string, parentID *string) (*domain.Category, error) {
	if name == "" {
		return nil, errors.New("category name is required")
	}

	category := &domain.Category{
		Name:        name,
		Slug:        s.generateSlug(name),
		Description: &description,
		ParentID:    parentID,
		IsActive:    true,
	}

	err := s.CategoryRepo.Create(ctx, category)
	if err != nil {
		return nil, err
	}

	return category, nil
}

func (s *CategoryService) GetAll(ctx context.Context, activeOnly bool) ([]*domain.Category, error) {
	return s.CategoryRepo.FindAll(ctx, activeOnly)
}

func (s *CategoryService) GetByID(ctx context.Context, id string) (*domain.Category, error) {
	return s.CategoryRepo.FindByID(ctx, id)
}

func (s *CategoryService) GetBySlug(ctx context.Context, slug string) (*domain.Category, error) {
	return s.CategoryRepo.FindBySlug(ctx, slug)
}

func (s *CategoryService) GetChildren(ctx context.Context, parentID *string) ([]*domain.Category, error) {
	return s.CategoryRepo.FindByParentID(ctx, parentID)
}

func (s *CategoryService) GetTopLevel(ctx context.Context) ([]*domain.Category, error) {
	return s.CategoryRepo.FindByParentID(ctx, nil)
}

func (s *CategoryService) Update(ctx context.Context, id, name, description string, parentID *string, isActive bool) (*domain.Category, error) {
	if name == "" {
		return nil, errors.New("category name is required")
	}

	category, err := s.CategoryRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Check for circular reference if updating parent
	if parentID != nil && *parentID == category.ID {
		return nil, errors.New("category cannot be parent of itself")
	}

	category.Name = name
	category.Slug = s.generateSlug(name)
	category.Description = &description
	category.ParentID = parentID
	category.IsActive = isActive

	err = s.CategoryRepo.Update(ctx, category)
	if err != nil {
		return nil, err
	}

	return category, nil
}

func (s *CategoryService) Delete(ctx context.Context, id string) error {
	// Check if category has children
	children, err := s.CategoryRepo.FindByParentID(ctx, &id)
	if err != nil {
		return err
	}

	if len(children) > 0 {
		return errors.New("cannot delete category that has subcategories")
	}

	// TODO: Check if category has products
	// For now, we'll allow deletion

	return s.CategoryRepo.Delete(ctx, id)
}

func (s *CategoryService) Activate(ctx context.Context, id string) error {
	category, err := s.CategoryRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	category.IsActive = true
	return s.CategoryRepo.Update(ctx, category)
}

func (s *CategoryService) Deactivate(ctx context.Context, id string) error {
	category, err := s.CategoryRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	category.IsActive = false
	return s.CategoryRepo.Update(ctx, category)
}

func (s *CategoryService) generateSlug(name string) string {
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