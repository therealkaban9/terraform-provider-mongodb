default: fmt lint install generate

build:
	go build -v -o bin/terraform-provider-mongodb ./cmd/terraform-provider-mongodb

install: build
	go install -v ./cmd/terraform-provider-mongodb

lint:
	golangci-lint run

generate:
	cd tools; go generate ./...

fmt:
	gofmt -s -w -e .

test:
	go test -v -cover -timeout=120s -parallel=10 ./...

testunit:
	go test -v -cover -timeout=30s -parallel=10 ./internal/...

testacc:
	TF_ACC=1 go test -v -cover -timeout 120m ./...

# Check required dependencies and exit if any missing
check-deps:
	@echo "Checking required dependencies..."
	@missing=""; \
	for cmd in go terraform golangci-lint docker docker-compose; do \
		if ! command -v $$cmd >/dev/null 2>&1; then \
			missing="$$missing $$cmd"; \
		fi; \
	done; \
	if [ -n "$$missing" ]; then \
		echo "❌ Missing required dependencies:$$missing"; \
		exit 1; \
	else \
		echo "✅ All required dependencies are installed."; \
	fi

# Docker commands for local testing
docker-up:
	docker-compose up -d
	@echo "Waiting for MongoDB to be ready..."
	@sleep 5
	@docker exec terraform-mongodb-test mongosh --eval "db.adminCommand('ping')" > /dev/null 2>&1 || sleep 10

docker-down:
	docker-compose down -v

docker-logs:
	docker-compose logs -f mongodb

docker-test: docker-up
	@echo "Running tests against local MongoDB..."
	MONGODB_CONNECTION_STRING="mongodb://admin:password@localhost:27017/?authSource=admin" $(MAKE) testacc
	$(MAKE) docker-down

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf dist/

# Local provider development
PROVIDER_NAME = mongodb
PROVIDER_VERSION = 1.0.0
PROVIDER_ORG = therealkaban9
GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)
PLUGIN_DIR = ~/.terraform.d/plugins/$(PROVIDER_ORG)/$(PROVIDER_NAME)/$(PROVIDER_VERSION)/$(GOOS)_$(GOARCH)

prepare-local-provider:
	@echo "Building provider..."
	go build -o terraform-provider-$(PROVIDER_NAME) ./cmd/terraform-provider-mongodb
	@echo "Installing to local plugin directory..."
	mkdir -p $(PLUGIN_DIR)
	cp terraform-provider-$(PROVIDER_NAME) $(PLUGIN_DIR)/
	rm terraform-provider-$(PROVIDER_NAME)
	@echo "Provider installed to $(PLUGIN_DIR)"

# E2E test with local provider and Docker Compose
# Usage: make e2e-local-test-compose EXAMPLE=complete
EXAMPLE ?= complete

e2e-local-test-compose: prepare-local-provider docker-up
	@echo "Running E2E test for example: $(EXAMPLE)"
	@cd examples/$(EXAMPLE) && \
		terraform plan && \
		terraform apply -auto-approve && \
		terraform output && \
		echo "✓ E2E test passed for $(EXAMPLE)"

.PHONY: fmt lint test testunit testacc build install generate docker-up docker-down docker-logs docker-test clean prepare-local-provider e2e-local-test-compose
