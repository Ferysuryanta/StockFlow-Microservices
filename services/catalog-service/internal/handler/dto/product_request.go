package dto

type CreateProductRequest struct {
	CategoryID  string                        `json:"category_id"`
	Name        string                        `json:"name"`
	Description string                        `json:"description"`
	Variants    []CreateProductVariantRequest `json:"variants"`
}

type CreateProductVariantRequest struct {
	SKU        string         `json:"sku"`
	Barcode    string         `json:"barcode"`
	Attributes map[string]any `json:"attributes"`
}

type UpdateProductRequest struct {
	CategoryID  string `json:"category_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

// ChangeStatusRequest is the body of the product and variant status
// endpoints (ADR-009).
type ChangeStatusRequest struct {
	Status string `json:"status"`
}
