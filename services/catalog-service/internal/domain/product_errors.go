package domain

import "errors"

var (
	ErrInvalidProductInput     = errors.New("invalid product input")
	ErrProductNotFound         = errors.New("product not found")
	ErrProductSKUAlreadyExists = errors.New("product sku already exists")
	ErrProductBarcodeExists    = errors.New("product barcode already exists")
	ErrProductCategoryNotFound = errors.New("product category not found")
	ErrProductInUse            = errors.New("product is being used and cannot be deleted")
)
