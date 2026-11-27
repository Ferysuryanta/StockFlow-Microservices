package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{
		db: db,
	}
}

// Create saves a product and all its variants in one transaction.
func (r *ProductRepository) Create(
	ctx context.Context,
	product domain.Product) (*domain.Product, error) {

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin create product transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback(context.Background())
	}()

	// 1. Insert product
	createdProduct := &domain.Product{}

	err = tx.QueryRow(ctx,
		`INSERT INTO products (
                      category_id,
                      name,
                      description)
                      VALUES ($1, $2, $3)
			  RETURNING
				id::text,
				category_id::text,
				name,
				COALESCE(description, ''),
				status,
				created_at,
				updated_at
			  `,
		product.CategoryID,
		product.Name,
		product.Description).Scan(
		&createdProduct.ID,
		&createdProduct.CategoryID,
		&createdProduct.Name,
		&createdProduct.Description,
		&createdProduct.Status,
		&createdProduct.CreatedAt,
		&createdProduct.UpdatedAt)

	if err != nil {
		return nil, handleProductDatabaseError(err)
	}

	// 2. Insert product variants.
	createdProduct.Variants = make([]domain.ProductVariant, 0, len(product.Variants))

	for _, variant := range product.Variants {
		attributes := variant.Attributes

		if attributes == nil {
			attributes = map[string]any{}
		}

		attributesJSON, err := json.Marshal(attributes)
		if err != nil {
			return nil, fmt.Errorf("marshal variant attributes: %w", err)
		}

		createdVariant := domain.ProductVariant{}

		err = tx.QueryRow(ctx,
			`INSERT INTO product_variants (
                              product_id,
                              sku,
                              barcode,
                              attributes)
						  VALUES ($1, $2, NULLIF($3, ''), $4)
						  RETURNING 
						  id::text,
						  product_id::text,
						  sku,
						  COALESCE(barcode, ''),
						  attributes,
						  status,
						  created_at,
						  updated_at`,

			createdProduct.ID,
			variant.SKU,
			variant.Barcode,
			attributesJSON).Scan(

			&createdVariant.ID,
			&createdVariant.ProductID,
			&createdVariant.SKU,
			&createdVariant.Barcode,
			&attributesJSON,
			&createdVariant.Status,
			&createdVariant.CreatedAt,
			&createdVariant.UpdatedAt)

		if err != nil {
			return nil, handleProductDatabaseError(err)
		}

		if err := json.Unmarshal(attributesJSON, &createdVariant.Attributes); err != nil {
			return nil, fmt.Errorf("unmarshal variant attributes: %w", err)
		}

		createdProduct.Variants = append(
			createdProduct.Variants,
			createdVariant)
	}

	// 3. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, handleProductDatabaseError(err)
	}

	return createdProduct, nil

}

// FindByID retrieves a product and its variants.
func (r *ProductRepository) FindByID(ctx context.Context, id string) (*domain.Product, error) {

	product := &domain.Product{}

	err := r.db.QueryRow(ctx,
		`SELECT
                id::text,
                 category_id::text,
                 name,
                 COALESCE(description, ''),
                 status,
                 created_at,
                 updated_at
        	FROM products
        	WHERE id = $1`,

		id).Scan(
		&product.ID,
		&product.CategoryID,
		&product.Name,
		&product.Description,
		&product.Status,
		&product.CreatedAt,
		&product.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrProductNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find product: %w", err)
	}

	// Retrieve product variants.
	rows, err := r.db.Query(ctx,
		`SELECT
					   id::text,
					   product_id::text,
					   sku,
					   COALESCE(barcode, ''),
					   attributes,
					   status,
					   created_at,
					   updated_at
				   FROM product_variants
				   WHERE product_id = $1 
				   ORDER BY created_at `,
		product.ID)

	if err != nil {
		return nil, fmt.Errorf("find product variants: %w", err)
	}

	defer rows.Close()

	product.Variants = make([]domain.ProductVariant, 0)
	for rows.Next() {
		variant := domain.ProductVariant{}
		var attributesJSON []byte

		err := rows.Scan(
			&variant.ID,
			&variant.ProductID,
			&variant.SKU,
			&variant.Barcode,
			&attributesJSON,
			&variant.Status,
			&variant.CreatedAt,
			&variant.UpdatedAt)

		if err != nil {
			return nil, fmt.Errorf("scan product variants: %w", err)
		}

		if err := json.Unmarshal(attributesJSON, &variant.Attributes); err != nil {
			return nil, fmt.Errorf("unmarshal variant attributes: %w", err)
		}

		product.Variants = append(product.Variants, variant)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product variants: %w", err)
	}

	return product, nil
}

func (r *ProductRepository) FindAll(
	ctx context.Context,
	limit int,
	offset int) ([]domain.Product, int64, error) {

	// 1. Retrieve total product count.
	var total int64

	err := r.db.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM products`).Scan(&total)

	if err != nil {
		return nil, 0, fmt.Errorf("count productL %w", err)
	}

	// 2. Retrieve products and their variants
	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			p.id::text,
			p.category_id::text,
			p.name,
			COALESCE(p.description, ''),
			p.status,
			p.created_at,
			p.updated_at,
			COALESCE(
				(
					SELECT jsonb_agg(
						jsonb_build_object(
							'id', pv.id::text,
							'product_id', pv.product_id::text,
							'sku', pv.sku,
							'barcode', COALESCE(pv.barcode, ''),
							'attributes', pv.attributes,
							'status', pv.status,
							'created_at', pv.created_at,
							'updated_at', pv.updated_at
						)
						ORDER BY pv.created_at ASC
					)
					FROM product_variants pv
					WHERE pv.product_id = p.id
				),
				'[]'::jsonb
			) AS variants
		FROM products p
		ORDER BY p.created_at DESC, p.id DESC
		LIMIT $1 OFFSET $2
		`,
		limit,
		offset,
	)

	if err != nil {
		return nil, 0, fmt.Errorf("find products: %w", err)
	}

	defer rows.Close()

	// 3. Prepare the result collection
	products := make([]domain.Product, 0)

	// 4. Iterate through query results.
	for rows.Next() {
		var product domain.Product
		var variantJSON []byte

		err := rows.Scan(
			&product.ID,
			&product.CategoryID,
			&product.Name,
			&product.Description,
			&product.Status,
			&product.CreatedAt,
			&product.UpdatedAt,
			&variantJSON)

		if err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}

		// 5. Convert JSONB variants into GO structs
		if err := json.Unmarshal(variantJSON, &product.Variants); err != nil {
			return nil, 0, fmt.Errorf("unmarshal product variants: %w", err)
		}

		products = append(products, product)
	}

	// 6. Check errors during row iteration.
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate products: %w", err)
	}

	return products, total, nil
}

func (r *ProductRepository) Update(ctx context.Context, id string, product domain.Product) (*domain.Product, error) {

	updateProduct := &domain.Product{}

	err := r.db.QueryRow(
		ctx,

		`UPDATE products
             SET
				category_id = $2,
				name = $3,
				description = $4,
				status = $5,
				updated_at = now()
				
			WHERE id = $1
			RETURNING 
				id::text,
				category_id::text,
				name,
				COALESCE(description, ''),
				status,
				created_at,
				updated_at`,
		id,
		product.CategoryID,
		product.Name,
		product.Description,
		product.Status).Scan(
		&updateProduct.ID,
		&updateProduct.CategoryID,
		&updateProduct.Name,
		&updateProduct.Description,
		&updateProduct.Status,
		&updateProduct.CreatedAt,
		&updateProduct.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrProductNotFound
	}

	if err != nil {
		return nil, handleProductDatabaseError(err)
	}

	return r.FindByID(ctx, updateProduct.ID)
}

func (r *ProductRepository) Delete(
	ctx context.Context,
	id string) error {

	// 1. Start database transaction
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete product transaction: %w", err)
	}

	// 2. Rollback automatically if the transaction is not committed
	defer func() {
		_ = tx.Rollback(context.Background())
	}()

	// 3. Delete product variants first.
	_, err = tx.Exec(ctx,
		`DELETE FROM product_variants WHERE product_id = $1`,
		id)

	if err != nil {
		return handleProductDeleteErr(err)
	}

	// 4. Delete the product and check whether it exists
	var deletedProductID string

	err = tx.QueryRow(
		ctx,
		`DELETE FROM products
              WHERE id = $1
              RETURNING id::text`,
		id).Scan(
		&deletedProductID)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrProductNotFound
	}

	if err != nil {
		return handleProductDeleteErr(err)
	}

	// 5. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("Commit delete product transaction :%w", err)
	}

	return nil
}

// Map PostgreSQL errors to domain errors.
func handleProductDatabaseError(err error) error {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case "23505":
		switch pgErr.ConstraintName {
		case "product_variants_sku_key":
			return domain.ErrProductSKUAlreadyExists
		case "product_variants_barcode_key":
			return domain.ErrProductBarcodeExists
		}

	case "23503":
		if pgErr.ConstraintName == "product_category_id_fkey" {
			return domain.ErrProductCategoryNotFound
		}
	}

	return err
}

func handleProductDeleteErr(err error) error {
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503", "23001":
			return domain.ErrProductInUse
		}
	}

	return fmt.Errorf("delete product: %w", err)
}
