.PHONY: all clean tests lint build format benchmarks

all: build tests lint

COMPONENTS = modulea moduleb

# Run tests for all modules
tests:
	@echo "Running tests for all modules..."
	@packages=$$(go list -race ./...) || exit 1; \
	if [ -n "$$packages" ]; then \
		go test -v -race -covermode=atomic -coverprofile=coverage.out ./... && \
		go tool cover -func=coverage.out; \
	fi
	@for dir in $(COMPONENTS); do \
		$(MAKE) -C $$dir tests || exit 1; \
	done

# Run benchmarks for all modules
benchmarks:
	@echo "Running benchmarks for all modules..."
	@for dir in $(COMPONENTS); do \
		$(MAKE) -C $$dir benchmarks || exit 1; \
	done

# Build all modules
build:
	@echo "Building all modules..."
	go build ./...
	@for dir in $(COMPONENTS); do \
		$(MAKE) -C $$dir build || exit 1; \
	done

# Format all code
format:
	@echo "Formatting code..."
	@gofmt -s -w .
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
	else \
		echo "goimports not installed, skipping goimports"; \
	fi
	@if command -v golines >/dev/null 2>&1; then \
		golines -w .; \
	else \
		echo "golines not installed, skipping golines"; \
	fi
	@for dir in $(COMPONENTS); do \
		$(MAKE) -C $$dir format || exit 1; \
	done

# Lint all code
lint:
	@echo "Linting code..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
		for dir in $(COMPONENTS); do \
			$(MAKE) -C $$dir lint || exit 1; \
		done; \
	else \
		echo "golangci-lint not installed, skipping lint"; \
	fi
