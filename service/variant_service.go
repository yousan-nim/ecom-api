package service

import (
	"context"
	"errors"

	"ecom-api/domain"
	"ecom-api/repo"
)

type SizeService struct {
	SizeRepo repo.SizeRepo
}

func (s *SizeService) Create(ctx context.Context, name, code string, sortOrder int) (*domain.Size, error) {
	if name == "" || code == "" {
		return nil, errors.New("size name and code are required")
	}

	size := &domain.Size{
		Name:      name,
		Code:      code,
		SortOrder: sortOrder,
	}

	err := s.SizeRepo.Create(ctx, size)
	if err != nil {
		return nil, err
	}

	return size, nil
}

func (s *SizeService) GetAll(ctx context.Context) ([]*domain.Size, error) {
	return s.SizeRepo.FindAll(ctx)
}

func (s *SizeService) GetByID(ctx context.Context, id string) (*domain.Size, error) {
	return s.SizeRepo.FindByID(ctx, id)
}

func (s *SizeService) Update(ctx context.Context, id, name, code string, sortOrder int) (*domain.Size, error) {
	if name == "" || code == "" {
		return nil, errors.New("size name and code are required")
	}

	size, err := s.SizeRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	size.Name = name
	size.Code = code
	size.SortOrder = sortOrder

	err = s.SizeRepo.Update(ctx, size)
	if err != nil {
		return nil, err
	}

	return size, nil
}

func (s *SizeService) Delete(ctx context.Context, id string) error {
	return s.SizeRepo.Delete(ctx, id)
}

type ColorService struct {
	ColorRepo repo.ColorRepo
}

func (s *ColorService) Create(ctx context.Context, name, hexCode string, sortOrder int) (*domain.Color, error) {
	if name == "" || hexCode == "" {
		return nil, errors.New("color name and hex code are required")
	}

	color := &domain.Color{
		Name:      name,
		HexCode:   hexCode,
		SortOrder: sortOrder,
	}

	err := s.ColorRepo.Create(ctx, color)
	if err != nil {
		return nil, err
	}

	return color, nil
}

func (s *ColorService) GetAll(ctx context.Context) ([]*domain.Color, error) {
	return s.ColorRepo.FindAll(ctx)
}

func (s *ColorService) GetByID(ctx context.Context, id string) (*domain.Color, error) {
	return s.ColorRepo.FindByID(ctx, id)
}

func (s *ColorService) Update(ctx context.Context, id, name, hexCode string, sortOrder int) (*domain.Color, error) {
	if name == "" || hexCode == "" {
		return nil, errors.New("color name and hex code are required")
	}

	color, err := s.ColorRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	color.Name = name
	color.HexCode = hexCode
	color.SortOrder = sortOrder

	err = s.ColorRepo.Update(ctx, color)
	if err != nil {
		return nil, err
	}

	return color, nil
}

func (s *ColorService) Delete(ctx context.Context, id string) error {
	return s.ColorRepo.Delete(ctx, id)
}

type ProductVariantService struct {
	VariantRepo repo.ProductVariantRepo
	SizeRepo    repo.SizeRepo
	ColorRepo   repo.ColorRepo
}

func (s *ProductVariantService) Create(ctx context.Context, productID string, sizeID, colorID *string, sku string, priceCents, stock int) (*domain.ProductVariant, error) {
	if productID == "" || sku == "" {
		return nil, errors.New("product ID and SKU are required")
	}

	if priceCents < 0 {
		return nil, errors.New("price cannot be negative")
	}

	if stock < 0 {
		return nil, errors.New("stock cannot be negative")
	}

	variant := &domain.ProductVariant{
		ProductID:  productID,
		SizeID:     sizeID,
		ColorID:    colorID,
		SKU:        sku,
		PriceCents: priceCents,
		Stock:      stock,
		IsActive:   true,
	}

	err := s.VariantRepo.Create(ctx, variant)
	if err != nil {
		return nil, err
	}

	return s.GetByID(ctx, variant.ID)
}

func (s *ProductVariantService) GetByProductID(ctx context.Context, productID string) ([]*domain.ProductVariant, error) {
	return s.VariantRepo.FindByProductID(ctx, productID)
}

func (s *ProductVariantService) GetByID(ctx context.Context, id string) (*domain.ProductVariant, error) {
	return s.VariantRepo.FindByID(ctx, id)
}

func (s *ProductVariantService) GetBySKU(ctx context.Context, sku string) (*domain.ProductVariant, error) {
	return s.VariantRepo.FindBySKU(ctx, sku)
}

func (s *ProductVariantService) Update(ctx context.Context, id string, sizeID, colorID *string, sku string, priceCents, stock int, isActive bool) (*domain.ProductVariant, error) {
	if sku == "" {
		return nil, errors.New("SKU is required")
	}

	if priceCents < 0 {
		return nil, errors.New("price cannot be negative")
	}

	if stock < 0 {
		return nil, errors.New("stock cannot be negative")
	}

	variant, err := s.VariantRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	variant.SizeID = sizeID
	variant.ColorID = colorID
	variant.SKU = sku
	variant.PriceCents = priceCents
	variant.Stock = stock
	variant.IsActive = isActive

	err = s.VariantRepo.Update(ctx, variant)
	if err != nil {
		return nil, err
	}

	return s.GetByID(ctx, id)
}

func (s *ProductVariantService) UpdateStock(ctx context.Context, id string, stock int) error {
	if stock < 0 {
		return errors.New("stock cannot be negative")
	}

	return s.VariantRepo.UpdateStock(ctx, id, stock)
}

func (s *ProductVariantService) DecrementStock(ctx context.Context, id string, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}

	variant, err := s.VariantRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if variant.Stock < quantity {
		return errors.New("insufficient stock")
	}

	newStock := variant.Stock - quantity
	return s.VariantRepo.UpdateStock(ctx, id, newStock)
}

func (s *ProductVariantService) IncrementStock(ctx context.Context, id string, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}

	variant, err := s.VariantRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	newStock := variant.Stock + quantity
	return s.VariantRepo.UpdateStock(ctx, id, newStock)
}

func (s *ProductVariantService) Delete(ctx context.Context, id string) error {
	return s.VariantRepo.Delete(ctx, id)
}

func (s *ProductVariantService) Activate(ctx context.Context, id string) error {
	variant, err := s.VariantRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	variant.IsActive = true
	return s.VariantRepo.Update(ctx, variant)
}

func (s *ProductVariantService) Deactivate(ctx context.Context, id string) error {
	variant, err := s.VariantRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	variant.IsActive = false
	return s.VariantRepo.Update(ctx, variant)
}

type ProductImageService struct {
	ImageRepo repo.ProductImageRepo
}

func (s *ProductImageService) Create(ctx context.Context, productID, url, alt string, isPrimary bool, sortOrder int) (*domain.ProductImage, error) {
	if productID == "" || url == "" {
		return nil, errors.New("product ID and URL are required")
	}

	image := &domain.ProductImage{
		ProductID: productID,
		URL:       url,
		Alt:       &alt,
		IsPrimary: isPrimary,
		SortOrder: sortOrder,
	}

	if alt == "" {
		image.Alt = nil
	}

	err := s.ImageRepo.Create(ctx, image)
	if err != nil {
		return nil, err
	}

	// If this is set as primary, update all other images for this product
	if isPrimary {
		err = s.ImageRepo.SetPrimary(ctx, productID, image.ID)
		if err != nil {
			return nil, err
		}
	}

	return image, nil
}

func (s *ProductImageService) GetByProductID(ctx context.Context, productID string) ([]*domain.ProductImage, error) {
	return s.ImageRepo.FindByProductID(ctx, productID)
}

func (s *ProductImageService) Update(ctx context.Context, id, url, alt string, isPrimary bool, sortOrder int) (*domain.ProductImage, error) {
	if url == "" {
		return nil, errors.New("URL is required")
	}

	images, err := s.ImageRepo.FindByProductID(ctx, "")
	if err != nil {
		return nil, err
	}

	var image *domain.ProductImage
	for _, img := range images {
		if img.ID == id {
			image = img
			break
		}
	}

	if image == nil {
		return nil, errors.New("image not found")
	}

	image.URL = url
	if alt == "" {
		image.Alt = nil
	} else {
		image.Alt = &alt
	}
	image.IsPrimary = isPrimary
	image.SortOrder = sortOrder

	err = s.ImageRepo.Update(ctx, image)
	if err != nil {
		return nil, err
	}

	// If this is set as primary, update all other images for this product
	if isPrimary {
		err = s.ImageRepo.SetPrimary(ctx, image.ProductID, image.ID)
		if err != nil {
			return nil, err
		}
	}

	return image, nil
}

func (s *ProductImageService) SetPrimary(ctx context.Context, productID, imageID string) error {
	return s.ImageRepo.SetPrimary(ctx, productID, imageID)
}

func (s *ProductImageService) Delete(ctx context.Context, id string) error {
	return s.ImageRepo.Delete(ctx, id)
}