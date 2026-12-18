package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/domain"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/handler/dto"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/service"
)

type ProductHandler struct {
	productService *service.ProductService
}

func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {

	var request dto.CreateProductRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})

		return
	}

	product := domain.Product{
		CategoryID:  request.CategoryID,
		Name:        request.Name,
		Description: request.Description,
		Variants:    make([]domain.ProductVariant, 0, len(request.Variants)),
	}

	for _, variant := range request.Variants {
		product.Variants = append(
			product.Variants,
			domain.ProductVariant{
				SKU:        variant.SKU,
				Barcode:    variant.Barcode,
				Attributes: variant.Attributes,
			})
	}

	createProduct, err := h.productService.CreateProduct(
		r.Context(),
		product)

	if err != nil {
		writeProductError(w, err)
		return
	}

	response := toProductResponse(createProduct)

	writeJSON(w, http.StatusCreated, response)
}

func (h *ProductHandler) GetAllProducts(w http.ResponseWriter, r *http.Request) {
	// 1. Read pagination parameters from URL

	query := r.URL.Query()

	page := 1
	limit := 10

	// 2. Parse limit parameter
	if pageValue := query.Get("page"); pageValue != "" {
		parsedPage, err := strconv.Atoi(pageValue)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "invalid page parameter",
			})
			return
		}

		page = parsedPage
	}

	// 3. Parse limit parameter
	if limitValue := query.Get("limit"); limitValue != "" {
		parsedLimit, err := strconv.Atoi(limitValue)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "invalid limit parameter",
			})
			return
		}

		limit = parsedLimit
	}

	filter := domain.ProductFilter{
		Search:     query.Get("search"),
		CategoryID: query.Get("category_id"),
		Status:     query.Get("status"),
	}

	// 4. Call Product Service
	result, err := h.productService.GetAllProducts(r.Context(),
		filter,
		page,
		limit)

	if err != nil {
		writeProductError(w, err)
		return
	}

	// 5. Convert domain products into response DTOs
	products := make([]dto.ProductResponse, 0, len(result.Products))

	for _, product := range result.Products {
		products = append(products, toProductResponse(&product))
	}

	// 6. Build response DTO
	response := dto.ProductListResponse{
		Data: products,
		Pagination: dto.PaginationResponse{
			Page:       result.Page,
			Limit:      result.Limit,
			TotalData:  result.TotalData,
			TotalPages: result.TotalPages,
		},
	}

	// 7. Return HTTP response
	writeJSON(w, http.StatusOK, response)
}

func (h *ProductHandler) GetProductByID(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	product, err := h.productService.GetProductByID(r.Context(), id)

	if err != nil {
		writeProductError(w, err)
		return
	}

	response := toProductResponse(product)

	writeJSON(w, http.StatusOK, response)
}

func (h *ProductHandler) UpdateProduct(
	w http.ResponseWriter,
	r *http.Request) {

	// 1. Get Product ID from URL
	id := r.PathValue("id")

	// 2. Decode request body into DTO
	var request dto.UpdateProductRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	// 3. Map DTO into domain product
	product := domain.Product{
		CategoryID:  request.CategoryID,
		Name:        request.Name,
		Description: request.Description,
		Status:      request.Status,
	}

	// 4. Call Product Service
	updatedProduct, err := h.productService.UpdateProduct(
		r.Context(),
		id,
		product)

	if err != nil {
		writeProductError(w, err)
		return
	}

	// 5. Map domain Product into response DTO
	response := toProductResponse(updatedProduct)

	// 6. Return HTTP 200
	writeJSON(w, http.StatusOK, response)

}

func (h *ProductHandler) DeleteProduct(
	w http.ResponseWriter,
	r *http.Request) {

	// 1. Get product ID form URL
	id := r.PathValue("id")

	// 2. Call product service
	err := h.productService.DeleteProduct(r.Context(), id)

	// 3. Handle errors.
	if err != nil {
		writeProductError(w, err)
		return
	}

	// 4. Return HTTP 204 No Content
	w.WriteHeader(http.StatusNoContent)

}

// ChangeProductStatus handles PATCH /api/v1/products/{id}/status.
func (h *ProductHandler) ChangeProductStatus(
	w http.ResponseWriter,
	r *http.Request) {

	request, ok := decodeChangeStatusRequest(w, r)
	if !ok {
		return
	}

	product, err := h.productService.ChangeProductStatus(
		r.Context(),
		r.PathValue("id"),
		request.Status)

	if err != nil {
		writeProductError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toProductResponse(product))
}

// ChangeVariantStatus handles
// PATCH /api/v1/products/{id}/variants/{variantId}/status.
func (h *ProductHandler) ChangeVariantStatus(
	w http.ResponseWriter,
	r *http.Request) {

	request, ok := decodeChangeStatusRequest(w, r)
	if !ok {
		return
	}

	product, err := h.productService.ChangeVariantStatus(
		r.Context(),
		r.PathValue("id"),
		r.PathValue("variantId"),
		request.Status)

	if err != nil {
		writeProductError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toProductResponse(product))
}

func decodeChangeStatusRequest(
	w http.ResponseWriter,
	r *http.Request) (dto.ChangeStatusRequest, bool) {

	var request dto.ChangeStatusRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return request, false
	}

	return request, true
}

func (h *ProductHandler) AdvancedSearchProducts(
	w http.ResponseWriter,
	r *http.Request) {

	// 1. Decode JSON request body
	var request dto.AdvancedProductSearchRequest

	decoder := json.NewDecoder(r.Body)

	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	// 2. Call Product service
	result, err := h.productService.AdvancedSearchProducts(
		r.Context(),
		request)

	if err != nil {
		writeProductError(w, err)
		return
	}

	// 3. Convert domain products
	products := make([]dto.ProductResponse, 0, len(result.Products))

	for _, product := range result.Products {
		products = append(products, toProductResponse(&product))
	}

	// 4. Build response
	response := dto.ProductListResponse{
		Data: products,
		Pagination: dto.PaginationResponse{
			Page:       result.Page,
			Limit:      result.Limit,
			TotalData:  result.TotalData,
			TotalPages: result.TotalPages,
		},
	}

	// 5. Return HTTP 200
	writeJSON(w, http.StatusOK, response)
}

func toProductResponse(product *domain.Product) dto.ProductResponse {
	variants := make(
		[]dto.ProductVariantResponse,
		0,
		len(product.Variants))

	for _, variant := range product.Variants {
		variants = append(
			variants,
			dto.ProductVariantResponse{
				ID:         variant.ID,
				ProductID:  variant.ProductID,
				SKU:        variant.SKU,
				Barcode:    variant.Barcode,
				Attributes: variant.Attributes,
				Status:     variant.Status,
				CreatedAt:  variant.CreatedAt,
				UpdatedAt:  variant.UpdatedAt,
			})
	}

	return dto.ProductResponse{
		ID:          product.ID,
		CategoryID:  product.CategoryID,
		Name:        product.Name,
		Description: product.Description,
		Status:      product.Status,
		Variants:    variants,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}
}

func writeProductError(
	w http.ResponseWriter, err error) {

	switch {
	case errors.Is(err, domain.ErrInvalidProductInput):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})

	case errors.Is(err, domain.ErrProductNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "product not found",
		})

	case errors.Is(err, domain.ErrProductSKUAlreadyExists):
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": "product sku already exists",
		})

	case errors.Is(err, domain.ErrVariantNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "product variant not found",
		})

	case errors.Is(err, domain.ErrProductInUse):
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": "product is being used and cannot be deleted",
		})

	case errors.Is(err, domain.ErrProductNotDraft),
		errors.Is(err, domain.ErrInvalidStatusTransition):
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": err.Error(),
		})

	case errors.Is(err, domain.ErrProductBarcodeExists):
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": "product barcode already exists",
		})

	case errors.Is(err, domain.ErrProductCategoryNotFound):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "product category does not exists",
		})

	default:
		slog.Error("unhandled product error", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})

	}
}

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		return
	}
}
