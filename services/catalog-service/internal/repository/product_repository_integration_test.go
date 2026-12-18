package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

// These tests run against a real, migrated catalog database so that
// PostgreSQL constraint names and JSONB decoding are verified rather than
// assumed. They are skipped unless CATALOG_TEST_DATABASE_URL is set, e.g.:
//
//	CATALOG_TEST_DATABASE_URL=postgres://user:pass@localhost:5433/catalog_db?sslmode=disable go test ./internal/repository/...
//
// The database must be disposable: the tests insert and delete their own
// rows (unique SKUs per run) and also read the seeded data from migration
// 000002.

const seededCategoryID = "10000000-0000-4000-8000-000000000001"

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	url := os.Getenv("CATALOG_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("CATALOG_TEST_DATABASE_URL not set; skipping PostgreSQL integration test")
	}

	pool, err := NewPostgresPool(url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	return pool
}

func uniqueSuffix(t *testing.T) string {
	t.Helper()
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("random suffix: %v", err)
	}
	return hex.EncodeToString(b)
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func createTestProduct(t *testing.T, repo *ProductRepository, sku string) *domain.Product {
	t.Helper()

	created, err := repo.Create(testContext(t), domain.Product{
		CategoryID: seededCategoryID,
		Name:       "Integration Test Product " + sku,
		Variants: []domain.ProductVariant{{
			SKU:        sku,
			Attributes: map[string]any{"color": "Red"},
		}},
	})
	if err != nil {
		t.Fatalf("create product: %v", err)
	}

	// The product is still DRAFT, so the repository may delete it (ADR-009).
	t.Cleanup(func() {
		_ = repo.Delete(context.Background(), created.ID)
	})

	return created
}

func TestIntegrationCreateWithUnknownCategory(t *testing.T) {
	repo := NewProductRepository(testPool(t))

	_, err := repo.Create(testContext(t), domain.Product{
		CategoryID: "10000000-0000-4000-8000-0000000000ff",
		Name:       "Orphan",
		Variants:   []domain.ProductVariant{{SKU: "ORPHAN-" + uniqueSuffix(t)}},
	})

	if !errors.Is(err, domain.ErrProductCategoryNotFound) {
		t.Fatalf("err = %v, want ErrProductCategoryNotFound", err)
	}
}

func TestIntegrationCreateWithDuplicateSKU(t *testing.T) {
	repo := NewProductRepository(testPool(t))
	sku := "IT-SKU-" + uniqueSuffix(t)
	createTestProduct(t, repo, sku)

	_, err := repo.Create(testContext(t), domain.Product{
		CategoryID: seededCategoryID,
		Name:       "Duplicate",
		Variants:   []domain.ProductVariant{{SKU: sku}},
	})

	if !errors.Is(err, domain.ErrProductSKUAlreadyExists) {
		t.Fatalf("err = %v, want ErrProductSKUAlreadyExists", err)
	}
}

func TestIntegrationCreateWithDuplicateBarcode(t *testing.T) {
	repo := NewProductRepository(testPool(t))

	// Barcode of a seeded variant (migration 000002).
	_, err := repo.Create(testContext(t), domain.Product{
		CategoryID: seededCategoryID,
		Name:       "Duplicate barcode",
		Variants:   []domain.ProductVariant{{SKU: "IT-BC-" + uniqueSuffix(t), Barcode: "8991000000019"}},
	})

	if !errors.Is(err, domain.ErrProductBarcodeExists) {
		t.Fatalf("err = %v, want ErrProductBarcodeExists", err)
	}
}

func TestIntegrationListAndSearchReturnVariantAttributes(t *testing.T) {
	repo := NewProductRepository(testPool(t))
	sku := "IT-ATTR-" + uniqueSuffix(t)
	createTestProduct(t, repo, sku)

	assertAttributes := func(t *testing.T, products []domain.Product) {
		t.Helper()
		for _, p := range products {
			for _, v := range p.Variants {
				if v.SKU == sku {
					if v.Attributes["color"] != "Red" {
						t.Fatalf("attributes = %v, want color=Red", v.Attributes)
					}
					return
				}
			}
		}
		t.Fatalf("variant %s not found in result", sku)
	}

	t.Run("FindAll", func(t *testing.T) {
		products, _, err := repo.FindAll(testContext(t), domain.ProductFilter{Search: sku}, 10, 0)
		if err != nil {
			t.Fatalf("find all: %v", err)
		}
		assertAttributes(t, products)
	})

	t.Run("FindAllAdvanced", func(t *testing.T) {
		products, _, err := repo.FindAllAdvanced(testContext(t), domain.AdvancedProductFilter{
			Search: sku, Page: 1, Limit: 10, SortBy: "created_at", SortOrder: "DESC",
		})
		if err != nil {
			t.Fatalf("find all advanced: %v", err)
		}
		assertAttributes(t, products)
	})
}
