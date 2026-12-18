package domain

import "time"

type Product struct {
	ID          string           `json:"id"`
	CategoryID  string           `json:"category_id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Status      string           `json:"status"`
	Variants    []ProductVariant `json:"variants,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

type ProductVariant struct {
	ID         string         `json:"id"`
	ProductID  string         `json:"product_id"`
	SKU        string         `json:"sku"`
	Barcode    string         `json:"barcode,omitempty"`
	Attributes map[string]any `json:"attributes"`
	Status     string         `json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

type ProductFilter struct {
	Search     string
	CategoryID string
	Status     string
}

type AdvancedProductFilter struct {
	Search      string
	CategoryIDs []string
	Statuses    []string
	Page        int
	Limit       int
	SortBy      string
	SortOrder   string
}
