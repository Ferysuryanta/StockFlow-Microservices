package service

import (
	"context"
	"fmt"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/domain"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/repository"
)

type CategoryRepository interface {
	FindAll(ctx context.Context) ([]domain.Category, error)
}
type CategoryService struct {
	categoryRepo *repository.CategoryRepository
}

func NewCategoryService(
	categoryRepo *repository.CategoryRepository,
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
	category, err := s.categoryRepo.FindByID(ctx, id)
	if err != nil {
		return domain.Category{}, fmt.Errorf("Get category by ID: %w", err)
	}

	return category, nil
}
