.PHONY: fmt test vet check migration-roundtrip

GO_SERVICES := services/catalog-service services/inventory-service

fmt:
	@for dir in $(GO_SERVICES); do \
		echo "==> gofmt $$dir"; \
		gofmt -w $$dir; \
	done

test:
	@set -e; for dir in $(GO_SERVICES); do \
		echo "==> go test $$dir"; \
		(cd $$dir && go test -race -count=1 ./...); \
	done

vet:
	@set -e; for dir in $(GO_SERVICES); do \
		echo "==> go vet $$dir"; \
		(cd $$dir && go vet ./...); \
	done

check:
	@set -e; for dir in $(GO_SERVICES); do \
		echo "==> checking $$dir"; \
		test -z "$$(gofmt -l $$dir)" || (gofmt -l $$dir; exit 1); \
		(cd $$dir && go test -race -count=1 ./... && go vet ./...); \
	done

# Migration chain integrity check (up -> down -all -> up) with golang-migrate.
# Uses dedicated disposable databases named <service>_migration_test; it never
# touches catalog_db, inventory_db or order_db.
# Example (docker compose PostgreSQL):
#   make migration-roundtrip DATABASE_BASE_URL=postgres://stockflow_admin:stockflow_local_password@localhost:5433
MIGRATION_SERVICES := catalog inventory order

migration-roundtrip:
	@test -n "$(DATABASE_BASE_URL)" || (echo "DATABASE_BASE_URL is required"; exit 1)
	@set -e; for svc in $(MIGRATION_SERVICES); do \
		db="$${svc}_migration_test"; \
		psql "$(DATABASE_BASE_URL)/postgres?sslmode=disable" -v ON_ERROR_STOP=1 -q \
			-c "DROP DATABASE IF EXISTS $$db" -c "CREATE DATABASE $$db"; \
		DATABASE_BASE_URL="$(DATABASE_BASE_URL)" scripts/migration-roundtrip.sh services/$$svc-service $$db; \
		psql "$(DATABASE_BASE_URL)/postgres?sslmode=disable" -v ON_ERROR_STOP=1 -q -c "DROP DATABASE $$db"; \
	done
