package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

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

	// 1. Insert product. A product without an explicit status starts as
	// DRAFT (ADR-009), the same as the column default.
	createdProduct := &domain.Product{}

	if product.Status == "" {
		product.Status = domain.StatusDraft
	}

	err = tx.QueryRow(ctx,
		`INSERT INTO products (
                      category_id,
                      name,
                      description,
                      status)
                      VALUES ($1, $2, $3, $4)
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
		product.Description,
		product.Status).Scan(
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

		if variant.Status == "" {
			variant.Status = domain.StatusDraft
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
                              attributes,
                              status)
						  VALUES ($1, $2, NULLIF($3, ''), $4, $5)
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
			attributesJSON,
			variant.Status).Scan(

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

	// Retrieve product variants. Variants created in one transaction share
	// created_at, so sku breaks the tie and keeps the order stable.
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
				   ORDER BY created_at, sku`,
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
	filter domain.ProductFilter,
	limit int,
	offset int) ([]domain.Product, int64, error) {

	// 1. Define shared filter conditions
	const whereClause = `
              WHERE
              (
              	$1 = ''
				OR p.name ILIKE '%' || $1 || '%'
				OR COALESCE(p.description, '') ILIKE '%' || $1 || '%'
      			OR EXISTS (
					SELECT 1
					FROM product_variants pv
					WHERE pv.product_id = p.id
					AND (
						pv.sku ILIKE '%' || $1 || '%'
						OR COALESCE(pv.barcode, '') ILIKE '%' || $1 || '%'
					)
				)
			  )
              AND ($2 = '' OR p.category_id::text = $2)
              AND ($3 = '' OR p.status = $3)`

	// 2. Count matching products
	countQuery :=
		`SELECT COUNT(*) FROM products p ` + whereClause

	var totalData int64

	err := r.db.QueryRow(
		ctx,
		countQuery,
		filter.Search,
		filter.CategoryID,
		filter.Status).Scan(&totalData)

	if err != nil {
		return nil, 0, fmt.Errorf("count productL %w", err)
	}

	// 3. Fetch products with their variants
	query :=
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
						ORDER BY pv.created_at ASC, pv.sku ASC
					)
					FROM product_variants pv
					WHERE pv.product_id = p.id
				),
				'[]'::jsonb
			) AS variants
		FROM products p
		` + whereClause + `
		ORDER BY p.created_at DESC, p.id DESC
		LIMIT $4 OFFSET $5
		`

	rows, err := r.db.Query(
		ctx,
		query,
		filter.Search,
		filter.CategoryID,
		filter.Status,
		limit,
		offset,
	)

	if err != nil {
		return nil, 0, fmt.Errorf("find products: %w", err)
	}

	defer rows.Close()

	// 4. Prepare result slice
	products := make([]domain.Product, 0)

	// 5. Iterate database rows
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

		// 6. Convert JSONB variants into GO structs
		if err := json.Unmarshal(variantJSON, &product.Variants); err != nil {
			return nil, 0, fmt.Errorf("unmarshal product variants: %w", err)
		}

		products = append(products, product)
	}

	// 7. Check errors during row iteration.
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate products: %w", err)
	}

	return products, totalData, nil
}

func (r *ProductRepository) FindAllAdvanced(
	ctx context.Context,
	filter domain.AdvancedProductFilter) ([]domain.Product, int64, error) {

	// 1. Build dynamic WHERE conditions
	conditions := make([]string, 0)
	args := make([]any, 0)

	// Search by product name, description, SKU, or Barcode
	if filter.Search != "" {
		// Add wildcard to search parameter
		searchValue := "%" + filter.Search + "%"

		args = append(args, searchValue)

		searchParam := len(args)

		conditions = append(conditions, fmt.Sprintf(`
        (
            p.name ILIKE $%d
            OR COALESCE(p.description, '') ILIKE $%d
            OR EXISTS (
                SELECT 1
                FROM product_variants pv
                WHERE pv.product_id = p.id
                AND (
                    pv.sku ILIKE $%d
                    OR COALESCE(pv.barcode, '') ILIKE $%d
                )
            )
        )
    `,
			searchParam,
			searchParam,
			searchParam,
			searchParam,
		))
	}

	// Filter by multiple categories
	if len(filter.CategoryIDs) > 0 {
		args = append(args, filter.CategoryIDs)
		categoryParam := len(args)

		conditions = append(conditions,
			fmt.Sprintf("p.category_id = ANY($%d::uuid[])",
				categoryParam))
	}

	// Filter by multiple statuses
	if len(filter.Statuses) > 0 {
		args = append(args, filter.Statuses)
		statusParam := len(args)

		conditions = append(conditions,
			fmt.Sprintf("p.status = ANY($%d::text[])",
				statusParam))
	}

	// 2. Combine WHERE conditions
	whereClause := ""

	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	// 3. Count matching products.
	countQuery := `
		 SELECT COUNT(*)
         FROM products p ` + whereClause

	var totalData int64

	err := r.db.QueryRow(ctx,
		countQuery,
		args...).Scan(&totalData)

	if err != nil {
		return nil, 0, fmt.Errorf(
			"count advanced search products: %w", err)
	}

	// 4. Resolve sorting using a whitelist.
	sortColumns := map[string]string{
		"created_at": "p.created_at",
		"updated_at": "p.updated_at",
		"name":       "p.name",
	}

	sortColumn := sortColumns[filter.SortBy]

	// 5. Calculated pagination offset.
	offset := (filter.Page - 1) * filter.Limit

	// 6. Build product query.
	query := fmt.Sprintf(`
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
                        ORDER BY pv.created_at ASC, pv.sku ASC
                    )
                    FROM product_variants pv
                    WHERE pv.product_id = p.id
                ),
                '[]'::jsonb
            ) AS variants
        FROM products p
        %s
        ORDER BY %s %s, p.id DESC
        LIMIT $%d OFFSET $%d
    `,
		whereClause,
		sortColumn,
		filter.SortOrder,
		len(args)+1,
		len(args)+2,
	)

	// 7. Append pagination arguments.
	queryArgs := append([]any{}, args...)
	queryArgs = append(queryArgs, filter.Limit, offset)

	// 8. Execute query
	rows, err := r.db.Query(
		ctx,
		query,
		queryArgs...)

	if err != nil {
		return nil, 0, fmt.Errorf(
			"find advanced search products: %w", err)
	}

	defer rows.Close()

	// 9. Prepare result
	products := make([]domain.Product, 0)

	// 10. Scan database rows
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
			return nil, 0, fmt.Errorf(
				"scan advanced search product: %w", err)
		}

		// Convert JSONB variants into Go structs
		if err := json.Unmarshal(
			variantJSON,
			&product.Variants); err != nil {
			return nil, 0, fmt.Errorf(
				"unmarshal advanced search product variants: %w", err)
		}

		products = append(products, product)
	}

	// 11. Check iteration errors.
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf(
			"iterated advanced search products: %w", err)
	}

	return products, totalData, nil

}

// Update changes the descriptive fields of a product. The lifecycle status is
// changed only through ChangeProductStatus (ADR-009).
func (r *ProductRepository) Update(ctx context.Context, id string, product domain.Product) (*domain.Product, error) {

	updateProduct := &domain.Product{}

	err := r.db.QueryRow(
		ctx,

		`UPDATE products
             SET
				category_id = $2,
				name = $3,
				description = $4,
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
		product.Description).Scan(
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

	// 3. Lock the product and allow a hard delete only while it is DRAFT
	// (ADR-009). A released product may be referenced by other services,
	// which cannot be checked with a foreign key across databases.
	var status string

	err = tx.QueryRow(ctx,
		`SELECT status FROM products WHERE id = $1 FOR UPDATE`,
		id).Scan(&status)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrProductNotFound
	}

	if err != nil {
		return fmt.Errorf("lock product for delete: %w", err)
	}

	if !domain.CanHardDelete(status) {
		return fmt.Errorf("%w: product is %s", domain.ErrProductNotDraft, status)
	}

	// 4. Delete product variants first.
	_, err = tx.Exec(ctx,
		`DELETE FROM product_variants WHERE product_id = $1`,
		id)

	if err != nil {
		return handleProductDeleteErr(err)
	}

	// 5. Delete the product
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

	// 6. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit delete product transaction :%w", err)
	}

	return nil
}

// ChangeProductStatus moves a product to a new lifecycle status. The product
// row is locked, so concurrent changes are serialized and the transition is
// validated against the committed status. Activating a DRAFT product releases
// its DRAFT variants in the same transaction.
func (r *ProductRepository) ChangeProductStatus(
	ctx context.Context,
	id string,
	target string) (*domain.Product, error) {

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin change product status transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback(context.Background())
	}()

	var current string

	err = tx.QueryRow(ctx,
		`SELECT status FROM products WHERE id = $1 FOR UPDATE`,
		id).Scan(&current)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrProductNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("lock product: %w", err)
	}

	if err := domain.ValidateProductTransition(current, target); err != nil {
		return nil, err
	}

	if current != target {
		if _, err := tx.Exec(ctx,
			`UPDATE products SET status = $2, updated_at = now() WHERE id = $1`,
			id, target); err != nil {
			return nil, fmt.Errorf("update product status: %w", err)
		}

		if current == domain.StatusDraft && target == domain.StatusActive {
			if _, err := tx.Exec(ctx,
				`UPDATE product_variants
				    SET status = $2, updated_at = now()
				  WHERE product_id = $1 AND status = $3`,
				id, domain.StatusActive, domain.StatusDraft); err != nil {
				return nil, fmt.Errorf("activate draft variants: %w", err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit change product status: %w", err)
	}

	return r.FindByID(ctx, id)
}

// ChangeVariantStatus moves one variant of a product to a new lifecycle
// status. The product row is share-locked and the variant row is locked, so a
// concurrent product status change cannot interleave with the check.
func (r *ProductRepository) ChangeVariantStatus(
	ctx context.Context,
	productID string,
	variantID string,
	target string) (*domain.Product, error) {

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin change variant status transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback(context.Background())
	}()

	var productStatus string

	err = tx.QueryRow(ctx,
		`SELECT status FROM products WHERE id = $1 FOR SHARE`,
		productID).Scan(&productStatus)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrProductNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("lock product: %w", err)
	}

	var current string

	err = tx.QueryRow(ctx,
		`SELECT status FROM product_variants
		  WHERE id = $1 AND product_id = $2
		  FOR UPDATE`,
		variantID, productID).Scan(&current)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrVariantNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("lock product variant: %w", err)
	}

	if err := domain.ValidateVariantTransition(productStatus, current, target); err != nil {
		return nil, err
	}

	if current != target {
		if _, err := tx.Exec(ctx,
			`UPDATE product_variants SET status = $2, updated_at = now() WHERE id = $1`,
			variantID, target); err != nil {
			return nil, fmt.Errorf("update variant status: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit change variant status: %w", err)
	}

	return r.FindByID(ctx, productID)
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
		// PostgreSQL names the inline FK on products.category_id
		// "products_category_id_fkey" (table_column_fkey).
		if pgErr.ConstraintName == "products_category_id_fkey" {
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
