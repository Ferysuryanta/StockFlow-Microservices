package dto

type AdvancedProductSearchRequest struct {
	Search      string   `json:"search"`
	CategoryIDs []string `json:"category_ids"`
	Statuses    []string `json:"statuses"`
	Page        int      `json:"page"`
	Limit       int      `json:"limit"`
	SortBy      string   `json:"sort_by"`
	SortOrder   string   `json:"sort_order"`
}
