SHELL := /bin/bash

# Logging function
define log
	echo "[$$(date '+%Y-%m-%d %H:%M:%S')][$1] $2"
endef

DEPS = go terraform golangci-lint docker docker-compose

# Local provider development
PROVIDER_NAME = mongodb
PROVIDER_VERSION = 1.0.0
PROVIDER_ORG = therealkaban9
GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)
USER_HOME := $(shell echo $$HOME)
PLUGIN_DIR = ~/.terraform.d/plugins/$(PROVIDER_ORG)/$(PROVIDER_NAME)/$(PROVIDER_VERSION)/$(GOOS)_$(GOARCH)

# E2E test with local provider and Docker Compose
# Usage: make e2e-local-test-compose E2E_TEST_CASE_FOLDER=complete
E2E_TEST_CASE_FOLDER ?= complete

# Directory containing bats tests (can override)
E2E_BATS_TEST_DIR ?= examples/$(E2E_TEST_CASE_FOLDER)/tests
BATS_LIBS_DIR = $(E2E_BATS_TEST_DIR)/libs

default: fmt lint install generate

build:
	$(call log,INFO,"Building provider binary...")
	go build -v -o bin/terraform-provider-mongodb ./cmd/terraform-provider-mongodb

install: build
	$(call log,INFO,"Installing provider binary...")
	go install -v ./cmd/terraform-provider-mongodb

lint:
	$(call log,INFO,"Running golangci-lint...")
	golangci-lint run

generate:
	$(call log,INFO,"Running go generate in tools...")
	cd tools; go generate ./...

fmt:
	$(call log,INFO,"Formatting Go code...")
	gofmt -s -w -e .

test:
	$(call log,INFO,"Running all tests...")
	go test -v -cover -timeout=120s -parallel=10 ./...

testunit:
	$(call log,INFO,"Running unit tests...")
	go test -v -cover -timeout=30s -parallel=10 ./internal/...

testacc:
	$(call log,INFO,"Running acceptance tests...")
	TF_ACC=1 go test -v -cover -timeout 120m ./...

# Check required dependencies and exit if any missing
check-deps:
	$(call log,INFO,"Checking required dependencies...")
	@missing=""; \
	for cmd in $(DEPS); do \
		if ! command -v $$cmd >/dev/null 2>&1; then \
			missing="$$missing $$cmd"; \
		fi; \
	done; \
	if [ -n "$$missing" ]; then \
		$(call log,ERROR,"Missing required dependencies:$$missing"); \
		exit 1; \
	else \
		$(call log,INFO,"All required dependencies are installed."); \
	fi

# ----------------------------------------
# Setup Bats submodules
# ----------------------------------------
setup-bats:
	$(call log,INFO,"Adding Bats submodules to $(BATS_LIBS_DIR)...")
	@if [ ! -d "$(BATS_LIBS_DIR)/bats-support" ]; then \
		git submodule add https://github.com/bats-core/bats-support $(BATS_LIBS_DIR)/bats-support; \
	else \
		$(call log,INFO,"bats-support already added"); \
	fi
	@if [ ! -d "$(BATS_LIBS_DIR)/bats-assert" ]; then \
		git submodule add https://github.com/bats-core/bats-assert $(BATS_LIBS_DIR)/bats-assert; \
	else \
		$(call log,INFO,"bats-assert already added"); \
	fi
	$(call log,INFO,"Initializing submodules recursively...")
	git submodule update --init --recursive

# Docker commands for local testing
docker-up:
	$(call log,INFO,"Starting Docker Compose...")
	docker-compose up -d
	$(call log,INFO,"Waiting for MongoDB to be ready...")
	@sleep 5
	@docker exec terraform-mongodb-test mongosh --eval "db.adminCommand('ping')" > /dev/null 2>&1 || sleep 10

docker-down:
	$(call log,INFO,"Stopping Docker Compose...")
	docker-compose down -v

docker-logs:
	$(call log,INFO,"Tailing MongoDB logs...")
	docker-compose logs -f mongodb

docker-test: docker-up
	$(call log,INFO,"Running tests against local MongoDB...")
	MONGODB_CONNECTION_STRING="mongodb://admin:password@localhost:27017/?authSource=admin" $(MAKE) testacc
	$(MAKE) docker-down

# Clean build artifacts
clean:
	$(call log,INFO,"Cleaning build artifacts...")
	rm -rf bin/
	rm -rf dist/

provider-prepare-local-build:
	$(call log,INFO,"Building provider for local development...")
	go build -o terraform-provider-$(PROVIDER_NAME) ./cmd/terraform-provider-mongodb
	$(call log,INFO,"Installing to local plugin directory...")
	mkdir -p $(PLUGIN_DIR)
	cp terraform-provider-$(PROVIDER_NAME) $(PLUGIN_DIR)/
	rm terraform-provider-$(PROVIDER_NAME)
	$(call log,INFO,"Provider installed to $(PLUGIN_DIR)")

provider-prepare-dot-terraform:
	@echo "Prepare template for provider $(PROVIDER_NAME) for user $(USER_HOME), OS=$(GOOS), ARCH=$(GOARCH)"
	@echo "Please, add this configuration to $(USER_HOME)/.terraformrc"
	@echo "provider_installation {"
	@echo "  dev_overrides {"
	@echo "    \"registry.terraform.io/$(PROVIDER_ORG)/$(PROVIDER_NAME)\" = \"$(PLUGIN_DIR)\""
	@echo "  }"
	@echo "  direct {}"
	@echo "}"

e2e-local-test-compose: setup-bats docker-down docker-up
	$(call log,INFO,Running E2E test for example: $(E2E_TEST_CASE_FOLDER))
	@pushd examples/$(E2E_TEST_CASE_FOLDER) && \
		terraform plan && \
		terraform apply -auto-approve && \
		terraform output && \
		rm terraform.tfstate terraform.tfstate.backup \
		$(call log,INFO,Terraform E2E test passed for $(E2E_TEST_CASE_FOLDER)); \
	popd >/dev/null; \
	if [ -d "$(E2E_BATS_TEST_DIR)" ] && [ -n "$$(ls $(E2E_BATS_TEST_DIR)/*.bats 2>/dev/null)" ]; then \
		$(call log,INFO,Found Bats tests in $(E2E_BATS_TEST_DIR), running...); \
		for test_file in $(E2E_BATS_TEST_DIR)/*.bats; do \
			$(call log,INFO,Running $$test_file...); \
			bats $$test_file || exit 1; \
		done; \
		$(call log,INFO,All Bats tests passed for $(E2E_TEST_CASE_FOLDER)); \
	else \
		$(call log,INFO,No Bats tests found in $(E2E_BATS_TEST_DIR)/ folder.); \
	fi

.PHONY: fmt lint test testunit testacc build install generate docker-up docker-down docker-logs docker-test clean provider-prepare-local-build provider-prepare-dot-terraform e2e-local-test-compose
