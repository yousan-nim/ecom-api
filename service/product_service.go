package service

import (
	"context"
	"errors"

	"ecom-api/domain"
	"ecom-api/repo"
)

type ProductService struct {
	ProductRepo      repo.ProductRepo
	VariantRepo      repo.ProductVariantRepo
	ImageRepo        repo.ProductImageRepo
	SizeRepo         repo.SizeRepo
	ColorRepo        repo.ColorRepo
}

func (s *ProductService) List(ctx context.Context, filters repo.ProductFilters) ([]*domain.Product, error) {
	products, err := s.ProductRepo.List(ctx, filters)
	if err != nil {
		return nil, err
	}

	// Load variants and images for each product
	for _, p := range products {
		variants, err := s.VariantRepo.FindByProductID(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		p.Variants = variants

		images, err := s.ImageRepo.FindByProductID(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		p.Images = images
	}

	return products, nil
}

func (s *ProductService) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	p, err := s.ProductRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Load variants
	variants, err := s.VariantRepo.FindByProductID(ctx, id)
	if err != nil {
		return nil, err
	}
	p.Variants = variants

	// Load images
	images, err := s.ImageRepo.FindByProductID(ctx, id)
	if err != nil {
		return nil, err
	}
	p.Images = images

	return p, nil
}

func (s *ProductService) GetBySlug(ctx context.Context, slug string) (*domain.Product, error) {
	p, err := s.ProductRepo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	// Load variants
	variants, err := s.VariantRepo.FindByProductID(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	p.Variants = variants

	// Load images
	images, err := s.ImageRepo.FindByProductID(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	p.Images = images

	return p, nil
}

func (s *ProductService) Create(ctx context.Context, p *domain.Product) error {
	if p.Title == "" || p.Slug == "" || p.BasePriceCents <= 0 {
		return errors.New("invalid product")
	}
	return s.ProductRepo.Create(ctx, p)
}

func (s *ProductService) Update(ctx context.Context, p *domain.Product) error {
	if p.Title == "" || p.Slug == "" || p.BasePriceCents <= 0 {
		return errors.New("invalid product")
	}
	return s.ProductRepo.Update(ctx, p)
}

func (s *ProductService) Delete(ctx context.Context, id string) error {
	return s.ProductRepo.Delete(ctx, id)
}

func (s *ProductService) Search(ctx context.Context, query string, limit, offset int) ([]*domain.Product, error) {
	products, err := s.ProductRepo.Search(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}

	// Load variants and images for each product
	for _, p := range products {
		variants, err := s.VariantRepo.FindByProductID(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		p.Variants = variants

		images, err := s.ImageRepo.FindByProductID(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		p.Images = images
	}

	return products, nil
}

func (s *ProductService) GetFeatured(ctx context.Context, limit int) ([]*domain.Product, error) {
	products, err := s.ProductRepo.FindFeatured(ctx, limit)
	if err != nil {
		return nil, err
	}

	// Load variants and images for each product
	for _, p := range products {
		variants, err := s.VariantRepo.FindByProductID(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		p.Variants = variants

		images, err := s.ImageRepo.FindByProductID(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		p.Images = images
	}

	return products, nil
}

func (s *ProductService) GetByCategory(ctx context.Context, categoryID string, limit, offset int) ([]*domain.Product, error) {
	products, err := s.ProductRepo.FindByCategory(ctx, categoryID, limit, offset)
	if err != nil {
		return nil, err
	}

	// Load variants and images for each product
	for _, p := range products {
		variants, err := s.VariantRepo.FindByProductID(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		p.Variants = variants

		images, err := s.ImageRepo.FindByProductID(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		p.Images = images
	}

	return products, nil
}

func (s *ProductService) GetByBrand(ctx context.Context, brandID string, limit, offset int) ([]*domain.Product, error) {
	products, err := s.ProductRepo.FindByBrand(ctx, brandID, limit, offset)
	if err != nil {
		return nil, err
	}

	// Load variants and images for each product
	for _, p := range products {
		variants, err := s.VariantRepo.FindByProductID(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		p.Variants = variants

		images, err := s.ImageRepo.FindByProductID(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		p.Images = images
	}

	return products, nil
}

// Variant management
func (s *ProductService) CreateVariant(ctx context.Context, v *domain.ProductVariant) error {
	return s.VariantRepo.Create(ctx, v)
}

func (s *ProductService) GetVariantByID(ctx context.Context, id string) (*domain.ProductVariant, error) {
	return s.VariantRepo.FindByID(ctx, id)
}

func (s *ProductService) GetVariantBySKU(ctx context.Context, sku string) (*domain.ProductVariant, error) {
	return s.VariantRepo.FindBySKU(ctx, sku)
}

func (s *ProductService) UpdateVariant(ctx context.Context, v *domain.ProductVariant) error {
	return s.VariantRepo.Update(ctx, v)
}

func (s *ProductService) UpdateVariantStock(ctx context.Context, id string, stock int) error {
	return s.VariantRepo.UpdateStock(ctx, id, stock)
}

func (s *ProductService) DeleteVariant(ctx context.Context, id string) error {
	return s.VariantRepo.Delete(ctx, id)
}

// Image management
func (s *ProductService) AddImage(ctx context.Context, img *domain.ProductImage) error {
	return s.ImageRepo.Create(ctx, img)
}

func (s *ProductService) UpdateImage(ctx context.Context, img *domain.ProductImage) error {
	return s.ImageRepo.Update(ctx, img)
}

func (s *ProductService) DeleteImage(ctx context.Context, id string) error {
	return s.ImageRepo.Delete(ctx, id)
}

func (s *ProductService) SetPrimaryImage(ctx context.Context, productID, imageID string) error {
	return s.ImageRepo.SetPrimary(ctx, productID, imageID)
}

// Size and Color management
func (s *ProductService) GetAllSizes(ctx context.Context) ([]*domain.Size, error) {
	return s.SizeRepo.FindAll(ctx)
}

func (s *ProductService) GetAllColors(ctx context.Context) ([]*domain.Color, error) {
	return s.ColorRepo.FindAll(ctx)
}

func (s *ProductService) CreateSize(ctx context.Context, size *domain.Size) error {
	return s.SizeRepo.Create(ctx, size)
}

func (s *ProductService) CreateColor(ctx context.Context, color *domain.Color) error {
	return s.ColorRepo.Create(ctx, color)
}
