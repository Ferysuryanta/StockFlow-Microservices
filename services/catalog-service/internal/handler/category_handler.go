package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/domain"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/service"
)

type CategoryHandler struct {
	categoryService *service.CategoryService
}

func NewCategoryHandler(
	categoryService *service.CategoryService,
) *CategoryHandler {
	return &CategoryHandler{
		categoryService: categoryService,
	}
}

func (h *CategoryHandler) GetAllCategories(
	w http.ResponseWriter,
	r *http.Request,
) {
	categries, err := h.categoryService.GetAllCategories(r.Context())

	if err != nil {
		http.Error(
			w,
			"Failed to retrieve categories",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(categries); err != nil {
		return
	}
}

func (h *CategoryHandler) GetCategoryByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Retrieve category ID from URL path
	id := r.PathValue("id")

	// 2. Call service layer
	category, err := h.categoryService.GetCategoryByID(r.Context(), id)

	// 3. Handle errors
	if err != nil {
		if errors.Is(err, domain.ErrCategoryNotFound) {
			http.Error(
				w,
				"Category not found",
				http.StatusNotFound,
			)
			return
		}

		http.Error(
			w,
			"Failed to retrieve category",
			http.StatusInternalServerError,
		)
		return
	}

	// 4. Return JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(category); err != nil {
		return
	}
}
