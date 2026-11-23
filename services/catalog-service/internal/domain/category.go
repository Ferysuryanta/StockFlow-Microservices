package domain

import (
	"errors"
	"time"
)

var (
	ErrCategoryNotFound = errors.New("category not found")

	ErrCategorySlugAlreadyExists = errors.New(
		"category slug already exists")

	ErrInvalidCategoryInput = errors.New("invalid category input")

	ErrCategoryInUse = errors.New(
		"category is being used by products")
)

type Category struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
