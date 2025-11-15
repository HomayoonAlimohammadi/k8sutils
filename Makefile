.PHONY: help
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*##"; printf ""} /^[a-zA-Z_-]+:.*?##/ { printf "  %-15s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

.PHONY: fmt
fmt: ## Format Go code
	go fmt ./...

.PHONY: vet
vet: ## Run go vet
	go vet ./...

.PHONY: check
check: fmt vet ## Run all code quality checks

.PHONY: test
test: ## Run tests with coverage and generate reports
	go test ./... -race -v -coverprofile=coverage.out -covermode=atomic
	go tool cover -html=coverage.out -o coverage.html
	go tool cover -func=coverage.out

.PHONY: test-profile
test-profile: ## Run tests with CPU and memory profiling
	go test ./drainer -race -v -cpuprofile=cpu.prof -memprofile=mem.prof -coverprofile=coverage.out -covermode=atomic
	go tool cover -html=coverage.out -o coverage.html
	go tool cover -func=coverage.out

.PHONY: clean
clean: ## Remove generated test artifacts
	rm -f coverage.out coverage.html cpu.prof mem.prof drainer.test
