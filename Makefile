.PHONY: build run test docker-build docker-run fmt vet

build: ## Build the application
	go build -o off-lviv

run: ## Run the application
	go run .

test: ## Run the tests
	go test -v $(TESTARGS) ./...

docker-build: ## Build Docker image
	docker build -t off-lviv:latest .

docker-run: ## Run Docker container
	docker run -p 8080:8080 off-lviv:latest

fmt: ## Format code
	go fmt ./...

vet: ## Run go vet
	go vet ./...
