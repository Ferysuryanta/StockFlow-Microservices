package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/domain"
)

// ProductRepository defines the operations required by ProductService.
type ProductRepository interface {
	Create(ctx context.Context, product domain.Product) (*domain.Product, error)
	FindByID(ctx context.Context, id string) (*domain.Product, error)
	FindAll(ctx context.Context, limit int, offset int) ([]domain.Product, int64, error)
	Update(ctx context.Context, id string, product domain.Product) (*domain.Product, error)
	Delete(ctx context.Context, id string) error
}

type ProductListResult struct {
	Products   []domain.Product
	Page       int
	Limit      int
	TotalData  int64
	TotalPages int64
}

// ProductService contains product business logic
type ProductService struct {
	repo ProductRepository
}

// NewProductService creates a new ProductService.
func NewProductService(repo ProductRepository) *ProductService {
	return &ProductService{
		repo: repo,
	}
}

// CreateProduct validate and creates a product with its variants
func (s *ProductService) CreateProduct(
	ctx context.Context,
	product domain.Product) (*domain.Product, error) {

	// Validate category
	product.CategoryID = strings.TrimSpace(product.CategoryID)
	if product.CategoryID == "" {
		return nil, fmt.Errorf("%w: category_id is required", domain.ErrInvalidProductInput)
	}

	// Validate product name.
	product.Name = strings.TrimSpace(product.Name)
	if product.Name == "" {
		return nil, fmt.Errorf("%w: product names is required", domain.ErrInvalidProductInput)
	}

	if utf8.RuneCountInString(product.Name) > 200 {
		return nil, fmt.Errorf("%w: product name must not exceed 200 characters", domain.ErrInvalidProductInput)
	}

	// Normalize description
	product.Description = strings.TrimSpace(product.Description)

	// A product must have at least one variant
	if len(product.Variants) == 0 {
		return nil, fmt.Errorf("%w: at least one product variant is required", domain.ErrInvalidProductInput)
	}

	// Set default product status.
	product.Status = "ACTIVE"

	// Validate each product variant.
	for i := range product.Variants {
		variant := &product.Variants[i]

		variant.SKU = strings.TrimSpace(variant.SKU)
		if variant.SKU == "" {
			return nil, fmt.Errorf("%w: SKU is required for variant at index %d",
				domain.ErrInvalidProductInput, i)
		}

		if utf8.RuneCountInString(variant.SKU) > 100 {
			return nil, fmt.Errorf("%w: SKU must not exceed 100 characters at index %d",
				domain.ErrInvalidProductInput, i)
		}

		variant.Barcode = strings.TrimSpace(variant.Barcode)

		if utf8.RuneCountInString(variant.Barcode) > 100 {
			return nil, fmt.Errorf("%w: Barcode must not exceed 100 characters at index %d", domain.ErrInvalidProductInput, i)
		}

		if variant.Attributes == nil {
			variant.Attributes = map[string]any{}
		}

		variant.Status = "ACTIVE"
	}

	// Persist product and variants through repository
	createProduct, err := s.repo.Create(ctx, product)
	if err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}

	return createProduct, nil
}

// Get All Product
func (s *ProductService) GetAllProducts(ctx context.Context, page int, limit int) (*ProductListResult, error) {

	// 1. Validate page
	if page < 1 {
		return nil, fmt.Errorf("%w: page must be greater than or equal to 1",
			domain.ErrInvalidProductInput)
	}

	// 2. Validate input
	if limit < 1 || limit > 100 {
		return nil, fmt.Errorf(
			"%w: limit must be between 1 and 100",
			domain.ErrInvalidProductInput)
	}

	// 3. Calculate database offset
	offset := (page - 1) * limit

	// 4. Retrieve products from repository
	products, total, err := s.repo.FindAll(
		ctx,
		limit,
		offset)

	if err != nil {
		return nil, fmt.Errorf("get all products: %w", err)
	}

	// 5. Calculate total pages
	var totalPages int64

	if total > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}

	// 6. Build service result
	result := &ProductListResult{
		Products:   products,
		Page:       page,
		Limit:      limit,
		TotalData:  total,
		TotalPages: totalPages,
	}

	return result, nil
}

// GetProductByID retrieves a product and its variants by ID.
func (s *ProductService) GetProductByID(ctx context.Context, id string) (*domain.Product, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, domain.ErrInvalidProductInput
	}

	product, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get product by ID: %w", err)
	}

	if product == nil {
		return nil, domain.ErrProductNotFound
	}

	return product, nil
}

// UpdateProduct Update Product By ID
func (s *ProductService) UpdateProduct(
	ctx context.Context,
	id string,
	product domain.Product) (*domain.Product, error) {

	id = strings.TrimSpace(id)
	product.CategoryID = strings.TrimSpace(product.CategoryID)
	product.Name = strings.TrimSpace(product.Name)
	product.Description = strings.TrimSpace(product.Description)
	product.Status = strings.ToUpper(strings.TrimSpace(product.Status))

	if id == "" {
		return nil, fmt.Errorf(
			"%w: product ID is required",
			domain.ErrInvalidProductInput)
	}

	if product.CategoryID == "" {
		return nil, fmt.Errorf("%w: category ID is required",
			domain.ErrInvalidProductInput)
	}

	if product.Name == "" {
		return nil, fmt.Errorf("%w: product name is required", domain.ErrInvalidProductInput)
	}

	if utf8.RuneCountInString(product.Name) > 200 {
		return nil, fmt.Errorf("%w: product name must not exceed 200 characters",
			domain.ErrInvalidProductInput)
	}

	if product.Status != "ACTIVE" && product.Status != "INACTIVE" {
		return nil, fmt.Errorf("%w: status must be ACTIVE or INACTIVE",
			domain.ErrInvalidProductInput)
	}

	updatedProduct, err := s.repo.Update(
		ctx,
		id,
		product,
	)

	if err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}

	return updatedProduct, nil
}

func (s *ProductService) DeleteProduct(
	ctx context.Context,
	id string) error {

	id = strings.TrimSpace(id)

	if id == "" {
		return fmt.Errorf("%w: product ID is required",
			domain.ErrInvalidProductInput)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	return nil
}
