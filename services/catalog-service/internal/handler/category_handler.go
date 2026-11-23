package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/domain"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/handler/dto"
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

func (h *CategoryHandler) CreateCategory(
	w http.ResponseWriter,
	r *http.Request) {

	// 1. Decode JSON request body
	var request dto.CreatedCategoryRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(
			w,
			"Invalid request body",
			http.StatusBadRequest)
		return
	}

	// 2. Convert DTO to domain entity
	category := domain.Category{
		Name: request.Name,
		Slug: request.Slug,
	}

	// 3. Call service layer
	createdCategory, err := h.categoryService.CreateCategory(
		r.Context(),
		category)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest)
		return
	}

	// 4. Return created category
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(createdCategory); err != nil {
		return
	}
}

func (h *CategoryHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	// 1. Retrieve category ID from URL
	id := r.PathValue("id")

	// 2. Decode JSON request body
	var request dto.UpdateCategoryRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(
			w,
			"Invalid request body",
			http.StatusBadRequest)
		return
	}

	// 3. Convert DTO to domain entity
	category := domain.Category{
		Name: request.Name,
		Slug: request.Slug,
	}

	// 4. Call service layer
	updatedCategory, err := h.categoryService.UpdateCategory(
		r.Context(),
		id,
		category)

	//if err != nil {
	//	writeCategoryError(w, err)
	//	return
	//}

	if err != nil {
		log.Printf("Update category failed: %+v", err)
		writeCategoryError(w, err)
		return
	}

	// 5. Return update category
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(updatedCategory)

}

func (h *CategoryHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	// 1. Retrieve category ID from URL
	id := r.PathValue("id")

	// 2. Call service layer
	err := h.categoryService.DeleteCategory(r.Context(), id)

	// 3. Handle errors
	if err != nil {
		log.Printf("Delete category failed: %+v", err)
		writeCategoryError(w, err)
		return
	}

	// 4. Return HTTP 204 No Content
	w.WriteHeader(http.StatusNoContent)
}

func writeCategoryError(w http.ResponseWriter, err error) {
	statusCode := http.StatusInternalServerError
	message := "Internal server error"

	switch {
	case errors.Is(err, domain.ErrInvalidCategoryInput):
		statusCode = http.StatusBadRequest
		message = err.Error()

	case errors.Is(err, domain.ErrCategoryNotFound):
		statusCode = http.StatusNotFound
		message = "Category not found"

	case errors.Is(err, domain.ErrCategorySlugAlreadyExists):
		statusCode = http.StatusConflict
		message = "Category slug already exists"

	case errors.Is(err, domain.ErrCategoryInUse):
		statusCode = http.StatusConflict
		message = "Category is being used by products"

	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
