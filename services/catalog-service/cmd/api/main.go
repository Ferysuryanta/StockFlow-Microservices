package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/config"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/handler"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/repository"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/service"
)

func main() {

	// 1. Load application configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// 2. Initialize PostgreSQL connection pool
	dbPoll, err := repository.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	defer dbPoll.Close()

	log.Println("Connected to catalog PostgreSQL database")

	// 3. Initialize Category Repository
	categoryRepo := repository.NewCategoryRepository(dbPoll)
	productRepo := repository.NewProductRepository(dbPoll)

	// 4. Initialize Category Service
	categoryService := service.NewCategoryService(categoryRepo)
	productService := service.NewProductService(productRepo)

	// 5. Initialize Category Handler
	categoryHandler := handler.NewCategoryHandler(categoryService)
	productHandler := handler.NewProductHandler(productService)

	// 6. Initialize HTTP Router
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if err := dbPoll.Ping(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"status":   "unhealthy",
				"database": "disconnected",
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"service":  "catalog-service",
			"status":   "healthy",
			"database": "connected",
		})
	})

	// Category Routes
	mux.HandleFunc("GET /api/v1/categories", categoryHandler.GetAllCategories)
	mux.HandleFunc("GET /api/v1/categories/{id}", categoryHandler.GetCategoryByID)
	mux.HandleFunc("POST /api/v1/categories", categoryHandler.CreateCategory)
	mux.HandleFunc("PUT /api/v1/categories/{id}", categoryHandler.UpdateCategory)
	mux.HandleFunc("DELETE /api/v1/categories/{id}", categoryHandler.DeleteCategory)

	// Product Routes
	mux.HandleFunc("POST /api/v1/products", productHandler.CreateProduct)
	mux.HandleFunc("GET /api/v1/products/{id}", productHandler.GetProductByID)
	mux.HandleFunc("PUT /api/v1/products/{id}", productHandler.UpdateProduct)
	mux.HandleFunc("DELETE /api/v1/products/{id}", productHandler.DeleteProduct)
	mux.HandleFunc("GET /api/v1/products", productHandler.GetAllProducts)
	mux.HandleFunc("POST /api/v1/products/search", productHandler.AdvancedSearchProducts)

	// 7. Configure HTTP server
	server := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// 8. Start server
	log.Printf("Catalog Service starting on port %s", cfg.ServerPort)

	if err := server.ListenAndServe(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		log.Printf("Http server failed; %v", err)
	}
}
