package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/domain"
)

// CategoryRepository defines the persistence operations required by
// CategoryService. repository.CategoryRepository implements it; tests use
// in-memory fakes.
type CategoryRepository interface {
	FindAll(ctx context.Context) ([]domain.Category, error)
	FindByID(ctx context.Context, id string) (domain.Category, error)
	Create(ctx context.Context, category domain.Category) (domain.Category, error)
	Update(ctx context.Context, id string, category domain.Category) (domain.Category, error)
	Delete(ctx context.Context, id string) error
}

type CategoryService struct {
	categoryRepo CategoryRepository
}

func NewCategoryService(
	categoryRepo CategoryRepository,
) *CategoryService {
	return &CategoryService{
		categoryRepo: categoryRepo,
	}
}

func (s *CategoryService) GetAllCategories(
	ctx context.Context,
) ([]domain.Category, error) {

	categories, err := s.categoryRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all categories: %w", err)
	}

	return categories, nil
}

func (s *CategoryService) GetCategoryByID(ctx context.Context, id string) (domain.Category, error) {
	id = strings.TrimSpace(id)
	if err := validateCategoryID(id); err != nil {
		return domain.Category{}, err
	}

	category, err := s.categoryRepo.FindByID(ctx, id)
	if err != nil {
		return domain.Category{}, fmt.Errorf("Get category by ID: %w", err)
	}

	return category, nil
}

func (s *CategoryService) CreateCategory(ctx context.Context, category domain.Category) (domain.Category, error) {

	if err := ValidateCategoryInput(&category); err != nil {
		return domain.Category{}, err
	}

	// Save category through repository
	createdCategory, err := s.categoryRepo.Create(ctx, category)
	if err != nil {
		return domain.Category{}, fmt.Errorf("create category: %w", err)
	}

	return createdCategory, nil
}

func (s *CategoryService) UpdateCategory(
	ctx context.Context,
	id string,
	category domain.Category) (domain.Category, error) {

	// 1. Validate and normalize input
	id = strings.TrimSpace(id)
	if err := validateCategoryID(id); err != nil {
		return domain.Category{}, err
	}

	if err := ValidateCategoryInput(&category); err != nil {
		return domain.Category{}, err
	}

	// 2. Update category through repository
	updateCategory, err := s.categoryRepo.Update(
		ctx,
		id,
		category)

	if err != nil {
		return domain.Category{}, fmt.Errorf("Update category: %w", err)
	}

	// 3. Return updpated category
	return updateCategory, nil
}

func (s *CategoryService) DeleteCategory(
	ctx context.Context,
	id string) error {

	// 1. Validate category ID
	id = strings.TrimSpace(id)

	if err := validateCategoryID(id); err != nil {
		return err
	}

	// 2. Delete category through repository
	err := s.categoryRepo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("delete category: %w",
			err)
	}

	return nil
}

// Helper Create and Update Categories
func ValidateCategoryInput(category *domain.Category) error {
	// Normalize input
	category.Name = strings.TrimSpace(category.Name)
	category.Slug = strings.TrimSpace(category.Slug)

	// Validate name
	if category.Name == "" {
		return fmt.Errorf("%w: category name is required", domain.ErrInvalidCategoryInput)
	}

	if utf8.RuneCountInString(category.Name) > 100 {
		return fmt.Errorf("%w: category name must not exceed 100 characters", domain.ErrInvalidCategoryInput)
	}

	// Validate slug
	if category.Slug == "" {
		return fmt.Errorf("%w: category slug is required", domain.ErrInvalidCategoryInput)
	}

	if utf8.RuneCountInString(category.Slug) > 100 {
		return fmt.Errorf("%w: category slug must not exceed 100 characters", domain.ErrInvalidCategoryInput)
	}

	return nil
}

// validateCategoryID checks a category identifier taken from the request path.
func validateCategoryID(id string) error {
	if id == "" {
		return fmt.Errorf("%w: category ID is required", domain.ErrInvalidCategoryInput)
	}

	if !isValidUUID(id) {
		return fmt.Errorf("%w: invalid category ID format", domain.ErrInvalidCategoryInput)
	}

	return nil
}
