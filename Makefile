.PHONY: fmt test vet check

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
