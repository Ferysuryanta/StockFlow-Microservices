package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/domain"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/handler/dto"
)

// ProductRepository defines the operations required by ProductService.
type ProductRepository interface {
	Create(ctx context.Context, product domain.Product) (*domain.Product, error)
	FindByID(ctx context.Context, id string) (*domain.Product, error)
	FindAll(ctx context.Context, filter domain.ProductFilter, limit int, offset int) ([]domain.Product, int64, error)
	Update(ctx context.Context, id string, product domain.Product) (*domain.Product, error)
	Delete(ctx context.Context, id string) error
	FindAllAdvanced(
		ctx context.Context,
		filter domain.AdvancedProductFilter) ([]domain.Product, int64, error)
	ChangeProductStatus(ctx context.Context, id string, status string) (*domain.Product, error)
	ChangeVariantStatus(ctx context.Context, productID string, variantID string, status string) (*domain.Product, error)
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

	if !isValidUUID(product.CategoryID) {
		return nil, fmt.Errorf("%w: invalid category ID format", domain.ErrInvalidProductInput)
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

	// New products and their variants start as DRAFT (ADR-009). They are
	// released with ChangeProductStatus.
	product.Status = domain.StatusDraft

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

		variant.Status = domain.StatusDraft
	}

	// Persist product and variants through repository
	createProduct, err := s.repo.Create(ctx, product)
	if err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}

	return createProduct, nil
}

// Get All Product
func (s *ProductService) GetAllProducts(ctx context.Context, filter domain.ProductFilter,
	page int, limit int) (*ProductListResult, error) {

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

	filter.Search = strings.TrimSpace(filter.Search)
	filter.CategoryID = strings.TrimSpace(filter.CategoryID)

	if filter.CategoryID != "" && !isValidUUID(filter.CategoryID) {
		return nil, fmt.Errorf(
			"%w: invalid category ID format",
			domain.ErrInvalidProductInput)
	}

	filter.Status = strings.ToUpper(strings.TrimSpace(filter.Status))
	if filter.Status != "" && !domain.IsLifecycleStatus(filter.Status) {
		return nil, fmt.Errorf(
			"%w: status must be one of %s",
			domain.ErrInvalidProductInput, lifecycleStatusList)
	}

	// 3. Calculate database offset
	offset := (page - 1) * limit

	// 4. Retrieve products from repository
	products, totalData, err := s.repo.FindAll(
		ctx,
		filter,
		limit,
		offset)

	if err != nil {
		return nil, fmt.Errorf("get all products: %w", err)
	}

	// 5. Calculate total pages
	totalPages := calculateTotalPages(totalData, limit)

	// 6. Build service result
	result := &ProductListResult{
		Products:   products,
		Page:       page,
		Limit:      limit,
		TotalData:  totalData,
		TotalPages: totalPages,
	}

	return result, nil
}

// GetProductByID retrieves a product and its variants by ID.
func (s *ProductService) GetProductByID(ctx context.Context, id string) (*domain.Product, error) {
	id = strings.TrimSpace(id)
	if err := validateProductID(id); err != nil {
		return nil, err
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

	if err := validateProductID(id); err != nil {
		return nil, err
	}

	if product.CategoryID == "" {
		return nil, fmt.Errorf("%w: category ID is required",
			domain.ErrInvalidProductInput)
	}

	if !isValidUUID(product.CategoryID) {
		return nil, fmt.Errorf("%w: invalid category ID format",
			domain.ErrInvalidProductInput)
	}

	if product.Name == "" {
		return nil, fmt.Errorf("%w: product name is required", domain.ErrInvalidProductInput)
	}

	if utf8.RuneCountInString(product.Name) > 200 {
		return nil, fmt.Errorf("%w: product name must not exceed 200 characters",
			domain.ErrInvalidProductInput)
	}

	// The lifecycle status is not changed by a product update (ADR-009). A
	// client may still send the status it read, for example after GET, as
	// long as it matches the current status.
	if product.Status != "" {
		current, err := s.repo.FindByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("update product: %w", err)
		}

		if product.Status != current.Status {
			return nil, fmt.Errorf(
				"%w: status cannot be changed with a product update; use PATCH /api/v1/products/{id}/status",
				domain.ErrInvalidProductInput)
		}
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

	if err := validateProductID(id); err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	return nil
}

// ChangeProductStatus moves a product through its lifecycle (ADR-009).
func (s *ProductService) ChangeProductStatus(
	ctx context.Context,
	id string,
	status string) (*domain.Product, error) {

	id = strings.TrimSpace(id)
	if err := validateProductID(id); err != nil {
		return nil, err
	}

	status, err := normalizeLifecycleStatus(status)
	if err != nil {
		return nil, err
	}

	product, err := s.repo.ChangeProductStatus(ctx, id, status)
	if err != nil {
		return nil, fmt.Errorf("change product status: %w", err)
	}

	return product, nil
}

// ChangeVariantStatus moves one product variant through its lifecycle
// (ADR-009).
func (s *ProductService) ChangeVariantStatus(
	ctx context.Context,
	productID string,
	variantID string,
	status string) (*domain.Product, error) {

	productID = strings.TrimSpace(productID)
	if err := validateProductID(productID); err != nil {
		return nil, err
	}

	variantID = strings.TrimSpace(variantID)
	if variantID == "" || !isValidUUID(variantID) {
		return nil, fmt.Errorf("%w: invalid variant ID format", domain.ErrInvalidProductInput)
	}

	status, err := normalizeLifecycleStatus(status)
	if err != nil {
		return nil, err
	}

	product, err := s.repo.ChangeVariantStatus(ctx, productID, variantID, status)
	if err != nil {
		return nil, fmt.Errorf("change variant status: %w", err)
	}

	return product, nil
}

const lifecycleStatusList = "DRAFT, ACTIVE, DISCONTINUED or INACTIVE"

func normalizeLifecycleStatus(status string) (string, error) {
	status = strings.ToUpper(strings.TrimSpace(status))
	if !domain.IsLifecycleStatus(status) {
		return "", fmt.Errorf("%w: status must be one of %s",
			domain.ErrInvalidProductInput, lifecycleStatusList)
	}
	return status, nil
}

func (s *ProductService) AdvancedSearchProducts(ctx context.Context, request dto.AdvancedProductSearchRequest) (
	*ProductListResult, error) {

	// 1. Convert DTO to Domain Filter
	filter := domain.AdvancedProductFilter{
		Search:      request.Search,
		CategoryIDs: request.CategoryIDs,
		Statuses:    request.Statuses,
		Page:        request.Page,
		Limit:       request.Limit,
		SortBy:      request.SortBy,
		SortOrder:   request.SortOrder,
	}

	// 2. Normalize and validate
	filter, err := normalizeAdvancedProductFilter(filter)
	if err != nil {
		return nil, err
	}

	// 3. Call Repository
	products, totalData, err := s.repo.FindAllAdvanced(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("advanced search products: %w", err)
	}

	// 4. Calculate total pages
	totalPages := calculateTotalPages(totalData, filter.Limit)

	// 5. Return result
	return &ProductListResult{
		Products:   products,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalData:  totalData,
		TotalPages: totalPages,
	}, nil
}

func normalizeAdvancedProductFilter(
	filter domain.AdvancedProductFilter) (domain.AdvancedProductFilter, error) {

	// 1. Normalize search keyword
	filter.Search = strings.TrimSpace(filter.Search)

	// 2. Apply pagination defaults.
	if filter.Page == 0 {
		filter.Page = 1
	}

	if filter.Limit == 0 {
		filter.Limit = 10
	}

	if filter.Page < 1 {
		return filter, fmt.Errorf(
			"%w: Page must be greater than or equal to 1",
			domain.ErrInvalidProductInput)
	}

	if filter.Limit < 1 || filter.Limit > 100 {
		return filter, fmt.Errorf(
			"%w: limit must be between 1 and 100",
			domain.ErrInvalidProductInput)
	}

	// 3. Validate and normalize category IDs
	normalizeCategoryIDs := make([]string, 0, len(filter.CategoryIDs))

	for _, categoryID := range filter.CategoryIDs {
		categoryID = strings.TrimSpace(categoryID)

		if !isValidUUID(categoryID) {
			return filter, fmt.Errorf(
				"%w: invalid category ID format: %s",
				domain.ErrInvalidProductInput,
				categoryID)
		}

		normalizeCategoryIDs = append(normalizeCategoryIDs, categoryID)
	}

	filter.CategoryIDs = normalizeCategoryIDs

	// 4. Validate
	normalizedStatuses := make([]string, 0, len(filter.Statuses))

	for _, status := range filter.Statuses {
		status = strings.ToUpper(strings.TrimSpace(status))

		if !domain.IsLifecycleStatus(status) {
			return filter, fmt.Errorf(
				"%w: invalid product status: %s",
				domain.ErrInvalidProductInput,
				status)
		}

		normalizedStatuses = append(normalizedStatuses, status)
	}

	filter.Statuses = normalizedStatuses

	// 5. Validate sorting column.
	filter.SortBy = strings.ToLower(strings.TrimSpace(filter.SortBy))

	if filter.SortBy == "" {
		filter.SortBy = "created_at"
	}

	allowedSortFields := map[string]bool{
		"created_at": true,
		"updated_at": true,
		"name":       true,
	}

	if !allowedSortFields[filter.SortBy] {
		return filter, fmt.Errorf(
			"%w: unsupported sort field: %s",
			domain.ErrInvalidProductInput,
			filter.SortBy)
	}

	// 6. Validate sorting direction
	filter.SortOrder = strings.ToUpper(strings.TrimSpace(filter.SortOrder))

	if filter.SortOrder == "" {
		filter.SortOrder = "DESC"
	}

	if filter.SortOrder != "ASC" && filter.SortOrder != "DESC" {
		return filter, fmt.Errorf(
			"%w: sort order must be ASC or DESC",
			domain.ErrInvalidProductInput)
	}

	return filter, nil
}

var uuidPattern = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// isValidUUID reports whether value is a canonical textual UUID. Validating
// identifiers before they reach PostgreSQL turns malformed input into a
// client error instead of an "invalid input syntax for type uuid" failure.
func isValidUUID(value string) bool {
	return uuidPattern.MatchString(value)
}

// validateProductID checks a product identifier taken from the request path.
func validateProductID(id string) error {
	if id == "" {
		return fmt.Errorf("%w: product ID is required", domain.ErrInvalidProductInput)
	}

	if !isValidUUID(id) {
		return fmt.Errorf("%w: invalid product ID format", domain.ErrInvalidProductInput)
	}

	return nil
}

// calculateTotalPages returns the number of pages required for totalData rows.
// A non-positive total or limit produces zero pages; callers validate limit
// before invoking this helper.
func calculateTotalPages(totalData int64, limit int) int64 {
	if totalData <= 0 || limit <= 0 {
		return 0
	}
	return (totalData + int64(limit) - 1) / int64(limit)
}
