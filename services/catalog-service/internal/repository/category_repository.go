package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CategoryRepository struct {
	db *pgxpool.Pool
}

func NewCategoryRepository(db *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{
		db: db,
	}
}

func (r *CategoryRepository) FindAll(
	ctx context.Context) ([]domain.Category, error) {

	query :=
		`SELECT 
           id::text,
           name,
           slug,
           status,
           created_at,
           updated_at
        FROM categories
        ORDER BY name ASC
        `

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query categoriesL %w", err)
	}

	defer rows.Close()

	categories := make([]domain.Category, 0)

	for rows.Next() {
		var category domain.Category

		err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Slug,
			&category.Status,
			&category.CreatedAt,
			&category.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate categoriesL %w", err)
	}

	return categories, nil
}

func (r *CategoryRepository) FindByID(ctx context.Context, id string) (domain.Category, error) {

	query := `
			SELECT 
			id:: text,
			name,
			slug,
			status,
			created_at,
			updated_at
			FROM categories WHERE id = $1
          `

	var category domain.Category

	err := r.db.QueryRow(ctx, query, id).Scan(
		&category.ID,
		&category.Name,
		&category.Slug,
		&category.Status,
		&category.CreatedAt,
		&category.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Category{}, domain.ErrCategoryNotFound
		}
		return domain.Category{}, fmt.Errorf(
			"find category by ID: %w", err)
	}

	return category, nil
}

func (r *CategoryRepository) Create(
	ctx context.Context, category domain.Category,
) (domain.Category, error) {
	query := `
             INSERT INTO categories (
                id,
				name,
			 	slug,
				status,
				created_at,
				updated_at
             ) VALUES (
			   	gen_random_uuid(),
			   	$1,
			   	$2,
			   	'ACTIVE',
			   	now(),
			   	now()
             )
             RETURNING 
             id::text,
             name,
             slug,
             status,
             created_at,
             updated_at`

	var createdCategory domain.Category

	err := r.db.QueryRow(
		ctx,
		query,
		category.Name,
		category.Slug).Scan(
		&createdCategory.ID,
		&createdCategory.Name,
		&createdCategory.Slug,
		&createdCategory.Status,
		&createdCategory.CreatedAt,
		&createdCategory.UpdatedAt)

	if err != nil {
		return domain.Category{}, fmt.Errorf("Create category: %w",
			handleCategoryDatabaseError(err))
	}

	return createdCategory, nil
}

func (r *CategoryRepository) Update(
	ctx context.Context,
	id string,
	category domain.Category) (domain.Category, error) {

	query := `
         UPDATE categories
         SET
            name = $1,
            slug = $2,
            updated_at = NOW()
         WHERE id = $3
         RETURNING
           id::text,
           name,
           slug,
           status,
           created_at,
           updated_at`

	var updateCategory domain.Category

	err := r.db.QueryRow(
		ctx,
		query,
		category.Name,
		category.Slug,
		id,
	).Scan(
		&updateCategory.ID,
		&updateCategory.Name,
		&updateCategory.Slug,
		&updateCategory.Status,
		&updateCategory.CreatedAt,
		&updateCategory.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Category{}, domain.ErrCategoryNotFound
		}

		return domain.Category{}, fmt.Errorf("update category: database operation: %w",
			handleCategoryDatabaseError(err))
	}

	return updateCategory, nil
}

func (r *CategoryRepository) Delete(ctx context.Context, id string) error {
	query := `
         DELETE FROM categories
         WHERE id = $1
         `

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete category: %w", handleCategoryDeleteError(err))
	}

	if commandTag.RowsAffected() == 0 {
		return domain.ErrCategoryNotFound
	}

	return nil
}

func handleCategoryDatabaseError(err error) error {

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		if pgErr.Code == "23505" {
			return domain.ErrCategorySlugAlreadyExists
		}
	}
	return err
}

func handleCategoryDeleteError(err error) error {

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case "23503", "23001":
			// PostgreSQL foreign_key_violation
			return domain.ErrCategoryInUse
		}
	}

	return err
}
