package repository

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Lifecycle tests (ADR-009) against a real, migrated catalog database. See
// product_repository_integration_test.go for how to enable them.

// createLifecycleProduct creates a DRAFT product with two variants. Released
// products cannot be deleted through the repository, so cleanup removes the
// test's own rows with SQL (the test database is disposable).
func createLifecycleProduct(t *testing.T, pool *pgxpool.Pool, repo *ProductRepository) *domain.Product {
	t.Helper()
	suffix := uniqueSuffix(t)

	created, err := repo.Create(testContext(t), domain.Product{
		CategoryID: seededCategoryID,
		Name:       "Lifecycle Test " + suffix,
		Variants: []domain.ProductVariant{
			{SKU: "IT-LC-A-" + suffix},
			{SKU: "IT-LC-B-" + suffix},
		},
	})
	if err != nil {
		t.Fatalf("create product: %v", err)
	}

	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = pool.Exec(ctx, `DELETE FROM product_variants WHERE product_id = $1`, created.ID)
		_, _ = pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, created.ID)
	})

	return created
}

func TestIntegrationLifecycleNewProductIsDraft(t *testing.T) {
	pool := testPool(t)
	repo := NewProductRepository(pool)
	p := createLifecycleProduct(t, pool, repo)

	if p.Status != domain.StatusDraft {
		t.Fatalf("product status = %s, want DRAFT", p.Status)
	}
	for _, v := range p.Variants {
		if v.Status != domain.StatusDraft {
			t.Fatalf("variant %s status = %s, want DRAFT", v.SKU, v.Status)
		}
	}

	// The column default is DRAFT as well, for rows inserted without a status.
	var def string
	if err := pool.QueryRow(testContext(t),
		`SELECT column_default FROM information_schema.columns
		  WHERE table_name = 'products' AND column_name = 'status'`).Scan(&def); err != nil {
		t.Fatalf("read default: %v", err)
	}
	if def != "'DRAFT'::character varying" {
		t.Fatalf("products.status default = %s, want 'DRAFT'", def)
	}
}

func TestIntegrationLifecycleDeleteDraftProduct(t *testing.T) {
	pool := testPool(t)
	repo := NewProductRepository(pool)
	p := createLifecycleProduct(t, pool, repo)

	if err := repo.Delete(testContext(t), p.ID); err != nil {
		t.Fatalf("delete DRAFT product: %v", err)
	}
	if _, err := repo.FindByID(testContext(t), p.ID); !errors.Is(err, domain.ErrProductNotFound) {
		t.Fatalf("after delete: err = %v, want ErrProductNotFound", err)
	}
}

func TestIntegrationLifecycleActivateReleasesVariantsAndBlocksDelete(t *testing.T) {
	pool := testPool(t)
	repo := NewProductRepository(pool)
	p := createLifecycleProduct(t, pool, repo)

	activated, err := repo.ChangeProductStatus(testContext(t), p.ID, domain.StatusActive)
	if err != nil {
		t.Fatalf("activate: %v", err)
	}
	if activated.Status != domain.StatusActive {
		t.Fatalf("product status = %s, want ACTIVE", activated.Status)
	}
	for _, v := range activated.Variants {
		if v.Status != domain.StatusActive {
			t.Fatalf("variant %s status = %s, want ACTIVE", v.SKU, v.Status)
		}
	}

	if err := repo.Delete(testContext(t), p.ID); !errors.Is(err, domain.ErrProductNotDraft) {
		t.Fatalf("delete ACTIVE product: err = %v, want ErrProductNotDraft", err)
	}
	if _, err := repo.FindByID(testContext(t), p.ID); err != nil {
		t.Fatalf("product must still exist after refused delete: %v", err)
	}

	if _, err := repo.ChangeProductStatus(testContext(t), p.ID, domain.StatusDraft); !errors.Is(err, domain.ErrInvalidStatusTransition) {
		t.Fatalf("ACTIVE -> DRAFT: err = %v, want ErrInvalidStatusTransition", err)
	}
	if got, _ := repo.FindByID(testContext(t), p.ID); got.Status != domain.StatusActive {
		t.Fatalf("status after refused transition = %s, want ACTIVE", got.Status)
	}
}

func TestIntegrationLifecycleVariantRules(t *testing.T) {
	pool := testPool(t)
	repo := NewProductRepository(pool)
	p := createLifecycleProduct(t, pool, repo)
	variantID := p.Variants[0].ID

	// A variant of a DRAFT product is released only with its product.
	if _, err := repo.ChangeVariantStatus(testContext(t), p.ID, variantID, domain.StatusActive); !errors.Is(err, domain.ErrInvalidStatusTransition) {
		t.Fatalf("variant of DRAFT product: err = %v, want ErrInvalidStatusTransition", err)
	}

	if _, err := repo.ChangeProductStatus(testContext(t), p.ID, domain.StatusActive); err != nil {
		t.Fatalf("activate: %v", err)
	}

	got, err := repo.ChangeVariantStatus(testContext(t), p.ID, variantID, domain.StatusDiscontinued)
	if err != nil {
		t.Fatalf("discontinue variant: %v", err)
	}
	for _, v := range got.Variants {
		want := domain.StatusActive
		if v.ID == variantID {
			want = domain.StatusDiscontinued
		}
		if v.Status != want {
			t.Fatalf("variant %s status = %s, want %s", v.SKU, v.Status, want)
		}
	}

	if _, err := repo.ChangeProductStatus(testContext(t), p.ID, domain.StatusInactive); err != nil {
		t.Fatalf("deactivate product: %v", err)
	}
	if _, err := repo.ChangeVariantStatus(testContext(t), p.ID, variantID, domain.StatusActive); !errors.Is(err, domain.ErrInvalidStatusTransition) {
		t.Fatalf("variant ACTIVE under INACTIVE product: err = %v, want ErrInvalidStatusTransition", err)
	}

	// A variant ID that belongs to another product is not found.
	const seededVariantID = "30000000-0000-4000-8000-000000000001"
	if _, err := repo.ChangeVariantStatus(testContext(t), p.ID, seededVariantID, domain.StatusInactive); !errors.Is(err, domain.ErrVariantNotFound) {
		t.Fatalf("foreign variant: err = %v, want ErrVariantNotFound", err)
	}
}

// Activate and delete race on the same DRAFT product. The row lock must make
// exactly one of them win: either the product is deleted (activation then
// sees no product) or it is activated (delete is refused). Never both, and
// never a deleted product that reports ACTIVE.
func TestIntegrationLifecycleActivateDeleteRace(t *testing.T) {
	pool := testPool(t)
	repo := NewProductRepository(pool)

	for i := 0; i < 10; i++ {
		p := createLifecycleProduct(t, pool, repo)

		var wg sync.WaitGroup
		var activateErr, deleteErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, activateErr = repo.ChangeProductStatus(context.Background(), p.ID, domain.StatusActive)
		}()
		go func() {
			defer wg.Done()
			deleteErr = repo.Delete(context.Background(), p.ID)
		}()
		wg.Wait()

		switch {
		case activateErr == nil && errors.Is(deleteErr, domain.ErrProductNotDraft):
			// Activated first; delete refused.
		case deleteErr == nil && errors.Is(activateErr, domain.ErrProductNotFound):
			// Deleted first; activation found nothing.
		default:
			t.Fatalf("iteration %d: activate err = %v, delete err = %v", i, activateErr, deleteErr)
		}
	}
}

func TestIntegrationLifecycleCheckConstraintRejectsUnknownStatus(t *testing.T) {
	pool := testPool(t)
	repo := NewProductRepository(pool)
	p := createLifecycleProduct(t, pool, repo)

	if _, err := pool.Exec(testContext(t), `UPDATE products SET status = 'DELETED' WHERE id = $1`, p.ID); err == nil {
		t.Fatal("chk_product_status accepted DELETED")
	}
	if _, err := pool.Exec(testContext(t), `UPDATE product_variants SET status = 'DELETED' WHERE product_id = $1`, p.ID); err == nil {
		t.Fatal("chk_variant_status accepted DELETED")
	}
}

// Migration 000003 must leave the seed data (000002) unchanged.
func TestIntegrationLifecycleSeedDataStaysActive(t *testing.T) {
	pool := testPool(t)

	var products, variants int
	if err := pool.QueryRow(testContext(t),
		`SELECT
		    (SELECT count(*) FROM products
		      WHERE id BETWEEN '20000000-0000-4000-8000-000000000001' AND '20000000-0000-4000-8000-000000000010'
		        AND status = 'ACTIVE'),
		    (SELECT count(*) FROM product_variants
		      WHERE id BETWEEN '30000000-0000-4000-8000-000000000001' AND '30000000-0000-4000-8000-000000000020'
		        AND status = 'ACTIVE')`).Scan(&products, &variants); err != nil {
		t.Fatalf("count seed rows: %v", err)
	}
	if products != 10 || variants != 20 {
		t.Fatalf("ACTIVE seed rows = %d products, %d variants; want 10 and 20", products, variants)
	}
}
