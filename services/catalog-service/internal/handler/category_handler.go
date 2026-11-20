package handler

import (
	"encoding/json"
	"net/http"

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
