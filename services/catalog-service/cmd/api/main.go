package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/config"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/handler"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/repository"
	"github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Server limits (ENH-015). WriteTimeout bounds a whole handler, including its
// database queries; shutdownTimeout bounds how long in-flight requests may
// finish after SIGINT or SIGTERM.
const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 15 * time.Second
	healthTimeout     = 2 * time.Second
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)).
		With("service", "catalog-service"))

	if err := run(); err != nil {
		slog.Error("catalog service stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 1. Load application configuration
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// 2. Initialize PostgreSQL connection pool
	dbPool, err := repository.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer dbPool.Close()

	slog.Info("connected to catalog database")

	// 3. Wire repositories, services and handlers
	categoryHandler := handler.NewCategoryHandler(
		service.NewCategoryService(repository.NewCategoryRepository(dbPool)))
	productHandler := handler.NewProductHandler(
		service.NewProductService(repository.NewProductRepository(dbPool)))

	// 4. Initialize HTTP Router
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler(dbPool))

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
	mux.HandleFunc("PATCH /api/v1/products/{id}/status", productHandler.ChangeProductStatus)
	mux.HandleFunc("PATCH /api/v1/products/{id}/variants/{variantId}/status", productHandler.ChangeVariantStatus)
	mux.HandleFunc("GET /api/v1/products", productHandler.GetAllProducts)
	mux.HandleFunc("POST /api/v1/products/search", productHandler.AdvancedSearchProducts)

	// 5. Configure HTTP server
	server := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           handler.Middleware(mux),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	// 6. Serve until the listener fails or a shutdown signal arrives
	serveErr := make(chan error, 1)
	go func() {
		slog.Info("catalog service starting", "port", cfg.ServerPort)
		serveErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}

	// 7. Graceful shutdown: stop accepting connections and let in-flight
	// requests finish before the database pool is closed.
	slog.Info("shutting down catalog service")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}

	slog.Info("catalog service stopped cleanly")
	return nil
}

func healthHandler(dbPool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), healthTimeout)
		defer cancel()

		w.Header().Set("Content-Type", "application/json")

		if err := dbPool.Ping(ctx); err != nil {
			slog.Error("health check failed", "error", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"service":  "catalog-service",
				"status":   "unhealthy",
				"database": "disconnected",
			})
			return
		}

		_ = json.NewEncoder(w).Encode(map[string]string{
			"service":  "catalog-service",
			"status":   "healthy",
			"database": "connected",
		})
	}
}
