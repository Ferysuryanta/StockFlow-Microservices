package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/domain"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/handler/dto"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/service"
)

const (
	knownCategoryID = "10000000-0000-4000-8000-000000000001"
	knownProductID  = "20000000-0000-4000-8000-000000000001"
	knownVariantID  = "30000000-0000-4000-8000-000000000001"
)

// fakeProductRepository is an in-memory stand-in for the PostgreSQL
// repository. Each method returns the configured error when set, which lets
// the tests drive every domain error through the real service and handler.
//
// The known product has one variant. Its statuses default to ACTIVE (like the
// seed data) and follow the real domain lifecycle rules.
type fakeProductRepository struct {
	createErr     error
	deleteErr     error
	findCalled    bool
	lastFilter    domain.AdvancedProductFilter
	status        string
	variantStatus string
	updateCalled  bool
}

func (f *fakeProductRepository) statuses() (string, string) {
	if f.status == "" {
		f.status = domain.StatusActive
	}
	if f.variantStatus == "" {
		f.variantStatus = domain.StatusActive
	}
	return f.status, f.variantStatus
}

func (f *fakeProductRepository) product() *domain.Product {
	status, variantStatus := f.statuses()
	return &domain.Product{
		ID: knownProductID, CategoryID: knownCategoryID, Name: "Phone", Status: status,
		Variants: []domain.ProductVariant{{ID: knownVariantID, ProductID: knownProductID, SKU: "PHONE-1", Status: variantStatus}},
	}
}

func (f *fakeProductRepository) Create(_ context.Context, p domain.Product) (*domain.Product, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}
	p.ID = knownProductID
	return &p, nil
}

func (f *fakeProductRepository) FindByID(_ context.Context, id string) (*domain.Product, error) {
	f.findCalled = true
	if id != knownProductID {
		return nil, domain.ErrProductNotFound
	}
	return f.product(), nil
}

func (f *fakeProductRepository) FindAll(context.Context, domain.ProductFilter, int, int) ([]domain.Product, int64, error) {
	return nil, 0, nil
}

func (f *fakeProductRepository) Update(_ context.Context, id string, p domain.Product) (*domain.Product, error) {
	f.updateCalled = true
	p.ID = id
	p.Status, _ = f.statuses()
	return &p, nil
}

func (f *fakeProductRepository) Delete(_ context.Context, id string) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	if id != knownProductID {
		return domain.ErrProductNotFound
	}
	if status, _ := f.statuses(); !domain.CanHardDelete(status) {
		return domain.ErrProductNotDraft
	}
	return nil
}

func (f *fakeProductRepository) ChangeProductStatus(_ context.Context, id string, target string) (*domain.Product, error) {
	if id != knownProductID {
		return nil, domain.ErrProductNotFound
	}
	current, variant := f.statuses()
	if err := domain.ValidateProductTransition(current, target); err != nil {
		return nil, err
	}
	if current == domain.StatusDraft && target == domain.StatusActive && variant == domain.StatusDraft {
		f.variantStatus = domain.StatusActive
	}
	f.status = target
	return f.product(), nil
}

func (f *fakeProductRepository) ChangeVariantStatus(_ context.Context, productID, variantID, target string) (*domain.Product, error) {
	if productID != knownProductID {
		return nil, domain.ErrProductNotFound
	}
	if variantID != knownVariantID {
		return nil, domain.ErrVariantNotFound
	}
	productStatus, current := f.statuses()
	if err := domain.ValidateVariantTransition(productStatus, current, target); err != nil {
		return nil, err
	}
	f.variantStatus = target
	return f.product(), nil
}

func (f *fakeProductRepository) FindAllAdvanced(_ context.Context, filter domain.AdvancedProductFilter) ([]domain.Product, int64, error) {
	f.lastFilter = filter
	return []domain.Product{}, 25, nil
}

type fakeCategoryRepository struct {
	createErr  error
	findCalled bool
}

func (f *fakeCategoryRepository) FindAll(context.Context) ([]domain.Category, error) {
	return []domain.Category{}, nil
}

func (f *fakeCategoryRepository) FindByID(_ context.Context, id string) (domain.Category, error) {
	f.findCalled = true
	if id != knownCategoryID {
		return domain.Category{}, domain.ErrCategoryNotFound
	}
	return domain.Category{ID: id, Name: "Electronics", Slug: "electronics", Status: "ACTIVE"}, nil
}

func (f *fakeCategoryRepository) Create(_ context.Context, c domain.Category) (domain.Category, error) {
	if f.createErr != nil {
		return domain.Category{}, f.createErr
	}
	c.ID = knownCategoryID
	return c, nil
}

func (f *fakeCategoryRepository) Update(_ context.Context, id string, c domain.Category) (domain.Category, error) {
	c.ID = id
	return c, nil
}

func (f *fakeCategoryRepository) Delete(context.Context, string) error {
	return nil
}

// newMux wires real services and handlers exactly as cmd/api does, but on
// top of the fakes.
func newMux(products *fakeProductRepository, categories *fakeCategoryRepository) *http.ServeMux {
	productHandler := NewProductHandler(service.NewProductService(products))
	categoryHandler := NewCategoryHandler(service.NewCategoryService(categories))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/categories/{id}", categoryHandler.GetCategoryByID)
	mux.HandleFunc("POST /api/v1/categories", categoryHandler.CreateCategory)
	mux.HandleFunc("PUT /api/v1/categories/{id}", categoryHandler.UpdateCategory)
	mux.HandleFunc("DELETE /api/v1/categories/{id}", categoryHandler.DeleteCategory)
	mux.HandleFunc("POST /api/v1/products", productHandler.CreateProduct)
	mux.HandleFunc("GET /api/v1/products/{id}", productHandler.GetProductByID)
	mux.HandleFunc("PUT /api/v1/products/{id}", productHandler.UpdateProduct)
	mux.HandleFunc("DELETE /api/v1/products/{id}", productHandler.DeleteProduct)
	mux.HandleFunc("PATCH /api/v1/products/{id}/status", productHandler.ChangeProductStatus)
	mux.HandleFunc("PATCH /api/v1/products/{id}/variants/{variantId}/status", productHandler.ChangeVariantStatus)
	mux.HandleFunc("POST /api/v1/products/search", productHandler.AdvancedSearchProducts)
	return mux
}

func do(t *testing.T, mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

// assertJSONError checks the status code and that the body is a JSON object
// with a non-empty "error" field, the error format used by every endpoint.
func assertJSONError(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, wantStatus, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] == "" {
		t.Fatalf("body is not a JSON error object: %s", rec.Body.String())
	}
}

const validProductBody = `{"category_id":"` + knownCategoryID + `","name":"Phone","variants":[{"sku":"PHONE-1"}]}`

func TestProductErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		repo       *fakeProductRepository
		method     string
		path       string
		body       string
		wantStatus int
	}{
		// C2: malformed identifiers are client errors, not database failures.
		{name: "get malformed product ID", method: http.MethodGet, path: "/api/v1/products/not-a-uuid", wantStatus: http.StatusBadRequest},
		{name: "update malformed product ID", method: http.MethodPut, path: "/api/v1/products/not-a-uuid",
			body: `{"category_id":"` + knownCategoryID + `","name":"X","status":"ACTIVE"}`, wantStatus: http.StatusBadRequest},
		{name: "update malformed category ID", method: http.MethodPut, path: "/api/v1/products/" + knownProductID,
			body: `{"category_id":"nope","name":"X","status":"ACTIVE"}`, wantStatus: http.StatusBadRequest},
		{name: "delete malformed product ID", method: http.MethodDelete, path: "/api/v1/products/123", wantStatus: http.StatusBadRequest},
		{name: "create malformed category ID", method: http.MethodPost, path: "/api/v1/products",
			body: `{"category_id":"nope","name":"Phone","variants":[{"sku":"PHONE-1"}]}`, wantStatus: http.StatusBadRequest},
		{name: "get unknown product", method: http.MethodGet, path: "/api/v1/products/20000000-0000-4000-8000-0000000000ff", wantStatus: http.StatusNotFound},
		// C3: duplicate SKU is a conflict.
		{name: "create duplicate SKU", repo: &fakeProductRepository{createErr: domain.ErrProductSKUAlreadyExists},
			method: http.MethodPost, path: "/api/v1/products", body: validProductBody, wantStatus: http.StatusConflict},
		{name: "create duplicate barcode", repo: &fakeProductRepository{createErr: domain.ErrProductBarcodeExists},
			method: http.MethodPost, path: "/api/v1/products", body: validProductBody, wantStatus: http.StatusConflict},
		// C4: unknown category is a client error.
		{name: "create unknown category", repo: &fakeProductRepository{createErr: domain.ErrProductCategoryNotFound},
			method: http.MethodPost, path: "/api/v1/products", body: validProductBody, wantStatus: http.StatusBadRequest},
		// C7 (error mapping only): product still referenced.
		{name: "delete product in use", repo: &fakeProductRepository{deleteErr: domain.ErrProductInUse},
			method: http.MethodDelete, path: "/api/v1/products/" + knownProductID, wantStatus: http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := tt.repo
			if repo == nil {
				repo = &fakeProductRepository{}
			}
			rec := do(t, newMux(repo, &fakeCategoryRepository{}), tt.method, tt.path, tt.body)
			assertJSONError(t, rec, tt.wantStatus)
		})
	}
}

func TestGetProductMalformedIDDoesNotReachRepository(t *testing.T) {
	repo := &fakeProductRepository{}
	do(t, newMux(repo, &fakeCategoryRepository{}), http.MethodGet, "/api/v1/products/not-a-uuid", "")
	if repo.findCalled {
		t.Fatal("repository was called with a malformed ID")
	}
}

func TestCreateProductSuccess(t *testing.T) {
	rec := do(t, newMux(&fakeProductRepository{}, &fakeCategoryRepository{}), http.MethodPost, "/api/v1/products", validProductBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", rec.Code, rec.Body.String())
	}
}

// C5: the response reports the limit actually applied, including defaults.
func TestAdvancedSearchReportsNormalizedPagination(t *testing.T) {
	repo := &fakeProductRepository{}
	rec := do(t, newMux(repo, &fakeCategoryRepository{}), http.MethodPost, "/api/v1/products/search", `{}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}

	var body struct {
		Pagination struct {
			Page       int   `json:"page"`
			Limit      int   `json:"limit"`
			TotalData  int64 `json:"total_data"`
			TotalPages int64 `json:"total_pages"`
		} `json:"pagination"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	got := body.Pagination
	if got.Page != 1 || got.Limit != 10 || got.TotalData != 25 || got.TotalPages != 3 {
		t.Fatalf("pagination = %+v, want page 1, limit 10, total 25, pages 3", got)
	}
	if repo.lastFilter.Limit != 10 {
		t.Fatalf("repository received limit %d, want 10", repo.lastFilter.Limit)
	}
}

func TestCategoryErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		repo       *fakeCategoryRepository
		method     string
		path       string
		body       string
		wantStatus int
	}{
		// C6: validation failures are 400 on both create and update.
		{name: "create empty name", method: http.MethodPost, path: "/api/v1/categories", body: `{"name":"","slug":"x"}`, wantStatus: http.StatusBadRequest},
		{name: "update empty name", method: http.MethodPut, path: "/api/v1/categories/" + knownCategoryID, body: `{"name":"","slug":"x"}`, wantStatus: http.StatusBadRequest},
		{name: "update empty slug", method: http.MethodPut, path: "/api/v1/categories/" + knownCategoryID, body: `{"name":"X","slug":" "}`, wantStatus: http.StatusBadRequest},
		{name: "create invalid JSON", method: http.MethodPost, path: "/api/v1/categories", body: `{`, wantStatus: http.StatusBadRequest},
		// C6: duplicate slug is a conflict, not a 400.
		{name: "create duplicate slug", repo: &fakeCategoryRepository{createErr: domain.ErrCategorySlugAlreadyExists},
			method: http.MethodPost, path: "/api/v1/categories", body: `{"name":"X","slug":"electronics"}`, wantStatus: http.StatusConflict},
		// C6: an unexpected repository failure is a server error, not a 400.
		{name: "create database failure", repo: &fakeCategoryRepository{createErr: context.DeadlineExceeded},
			method: http.MethodPost, path: "/api/v1/categories", body: `{"name":"X","slug":"x"}`, wantStatus: http.StatusInternalServerError},
		// C2 for categories.
		{name: "get malformed ID", method: http.MethodGet, path: "/api/v1/categories/not-a-uuid", wantStatus: http.StatusBadRequest},
		{name: "update malformed ID", method: http.MethodPut, path: "/api/v1/categories/not-a-uuid", body: `{"name":"X","slug":"x"}`, wantStatus: http.StatusBadRequest},
		{name: "delete malformed ID", method: http.MethodDelete, path: "/api/v1/categories/not-a-uuid", wantStatus: http.StatusBadRequest},
		{name: "get unknown category", method: http.MethodGet, path: "/api/v1/categories/10000000-0000-4000-8000-0000000000ff", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := tt.repo
			if repo == nil {
				repo = &fakeCategoryRepository{}
			}
			rec := do(t, newMux(&fakeProductRepository{}, repo), tt.method, tt.path, tt.body)
			assertJSONError(t, rec, tt.wantStatus)
		})
	}
}

func TestCreateCategorySuccess(t *testing.T) {
	rec := do(t, newMux(&fakeProductRepository{}, &fakeCategoryRepository{}), http.MethodPost, "/api/v1/categories", `{"name":"Toys","slug":"toys"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", rec.Code, rec.Body.String())
	}
}

const (
	productStatusPath = "/api/v1/products/" + knownProductID + "/status"
	variantStatusPath = "/api/v1/products/" + knownProductID + "/variants/" + knownVariantID + "/status"
)

func decodeProduct(t *testing.T, rec *httptest.ResponseRecorder) dto.ProductResponse {
	t.Helper()
	var body dto.ProductResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode product: %v; body: %s", err, rec.Body.String())
	}
	return body
}

// ADR-009: new products and their variants start as DRAFT.
func TestCreateProductStartsAsDraft(t *testing.T) {
	rec := do(t, newMux(&fakeProductRepository{}, &fakeCategoryRepository{}), http.MethodPost, "/api/v1/products", validProductBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", rec.Code, rec.Body.String())
	}
	got := decodeProduct(t, rec)
	if got.Status != domain.StatusDraft || len(got.Variants) != 1 || got.Variants[0].Status != domain.StatusDraft {
		t.Fatalf("product status %s, variants %+v; want DRAFT everywhere", got.Status, got.Variants)
	}
}

func TestLifecycleErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		repo       *fakeProductRepository
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{name: "unknown status value", method: http.MethodPatch, path: productStatusPath, body: `{"status":"DELETED"}`, wantStatus: http.StatusBadRequest},
		{name: "missing status", method: http.MethodPatch, path: productStatusPath, body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "unknown body field", method: http.MethodPatch, path: productStatusPath, body: `{"status":"ACTIVE","x":1}`, wantStatus: http.StatusBadRequest},
		{name: "malformed product ID", method: http.MethodPatch, path: "/api/v1/products/nope/status", body: `{"status":"ACTIVE"}`, wantStatus: http.StatusBadRequest},
		{name: "unknown product", method: http.MethodPatch, path: "/api/v1/products/20000000-0000-4000-8000-0000000000ff/status", body: `{"status":"ACTIVE"}`, wantStatus: http.StatusNotFound},
		{name: "active product back to draft", method: http.MethodPatch, path: productStatusPath, body: `{"status":"DRAFT"}`, wantStatus: http.StatusConflict},
		{name: "draft product straight to inactive", repo: &fakeProductRepository{status: domain.StatusDraft, variantStatus: domain.StatusDraft},
			method: http.MethodPatch, path: productStatusPath, body: `{"status":"INACTIVE"}`, wantStatus: http.StatusConflict},
		{name: "malformed variant ID", method: http.MethodPatch, path: "/api/v1/products/" + knownProductID + "/variants/nope/status", body: `{"status":"ACTIVE"}`, wantStatus: http.StatusBadRequest},
		{name: "variant of another product", method: http.MethodPatch,
			path: "/api/v1/products/" + knownProductID + "/variants/30000000-0000-4000-8000-0000000000ff/status", body: `{"status":"INACTIVE"}`, wantStatus: http.StatusNotFound},
		{name: "variant active under inactive product", repo: &fakeProductRepository{status: domain.StatusInactive, variantStatus: domain.StatusInactive},
			method: http.MethodPatch, path: variantStatusPath, body: `{"status":"ACTIVE"}`, wantStatus: http.StatusConflict},
		{name: "variant of draft product", repo: &fakeProductRepository{status: domain.StatusDraft, variantStatus: domain.StatusDraft},
			method: http.MethodPatch, path: variantStatusPath, body: `{"status":"ACTIVE"}`, wantStatus: http.StatusConflict},
		// Rule 1: hard delete only while DRAFT.
		{name: "delete active product", method: http.MethodDelete, path: "/api/v1/products/" + knownProductID, wantStatus: http.StatusConflict},
		{name: "delete discontinued product", repo: &fakeProductRepository{status: domain.StatusDiscontinued},
			method: http.MethodDelete, path: "/api/v1/products/" + knownProductID, wantStatus: http.StatusConflict},
		// A product update no longer changes the lifecycle status.
		{name: "update tries to change status", method: http.MethodPut, path: "/api/v1/products/" + knownProductID,
			body: `{"category_id":"` + knownCategoryID + `","name":"X","status":"INACTIVE"}`, wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := tt.repo
			if repo == nil {
				repo = &fakeProductRepository{}
			}
			rec := do(t, newMux(repo, &fakeCategoryRepository{}), tt.method, tt.path, tt.body)
			assertJSONError(t, rec, tt.wantStatus)
		})
	}
}

func TestUpdateProductWithoutStatusChange(t *testing.T) {
	for name, body := range map[string]string{
		"status omitted":       `{"category_id":"` + knownCategoryID + `","name":"X"}`,
		"same status repeated": `{"category_id":"` + knownCategoryID + `","name":"X","status":"active"}`,
	} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeProductRepository{}
			rec := do(t, newMux(repo, &fakeCategoryRepository{}), http.MethodPut, "/api/v1/products/"+knownProductID, body)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
			}
			if got := decodeProduct(t, rec).Status; got != domain.StatusActive {
				t.Fatalf("status = %s, want ACTIVE (unchanged)", got)
			}
		})
	}
}

func TestDeleteDraftProduct(t *testing.T) {
	repo := &fakeProductRepository{status: domain.StatusDraft, variantStatus: domain.StatusDraft}
	rec := do(t, newMux(repo, &fakeCategoryRepository{}), http.MethodDelete, "/api/v1/products/"+knownProductID, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body: %s", rec.Code, rec.Body.String())
	}
}

func TestProductLifecycleFlow(t *testing.T) {
	repo := &fakeProductRepository{status: domain.StatusDraft, variantStatus: domain.StatusDraft}
	mux := newMux(repo, &fakeCategoryRepository{})

	steps := []struct {
		path, status             string
		wantProduct, wantVariant string
	}{
		// Activating the product releases its DRAFT variants.
		{productStatusPath, "active", domain.StatusActive, domain.StatusActive},
		// Repeating the same status is an idempotent no-op.
		{productStatusPath, "ACTIVE", domain.StatusActive, domain.StatusActive},
		{variantStatusPath, "DISCONTINUED", domain.StatusActive, domain.StatusDiscontinued},
		{productStatusPath, "INACTIVE", domain.StatusInactive, domain.StatusDiscontinued},
		{productStatusPath, "ACTIVE", domain.StatusActive, domain.StatusDiscontinued},
		{variantStatusPath, "ACTIVE", domain.StatusActive, domain.StatusActive},
	}

	for i, step := range steps {
		rec := do(t, mux, http.MethodPatch, step.path, `{"status":"`+step.status+`"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("step %d: status = %d, want 200; body: %s", i, rec.Code, rec.Body.String())
		}
		got := decodeProduct(t, rec)
		if got.Status != step.wantProduct || got.Variants[0].Status != step.wantVariant {
			t.Fatalf("step %d: product %s variant %s, want %s/%s",
				i, got.Status, got.Variants[0].Status, step.wantProduct, step.wantVariant)
		}
	}
}
