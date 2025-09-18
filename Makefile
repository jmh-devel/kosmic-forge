# Makefile for KOSMIC Forge

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOLINT=golangci-lint

# Binary names
CONTROLLER_BINARY=kosmic-controller
PRISM_BINARY=prism

# Docker parameters
DOCKER_CMD=docker
CONTAINER_REGISTRY ?= ghcr.io/jmh-devel
VERSION ?= v0.1.0-alpha
CONTROLLER_IMAGE=$(CONTAINER_REGISTRY)/kosmic-controller:$(VERSION)
PRISM_IMAGE=$(CONTAINER_REGISTRY)/prism:$(VERSION)

# Kubernetes parameters
KUBECTL=kubectl
NAMESPACE=kosmic-system

.PHONY: all build build-controller build-prism clean test deps fmt lint help

# Default target
all: test build

## Build targets
build: build-controller build-prism build-adapters  ## Build all binaries

build-controller:  ## Build the KOSMIC controller
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o bin/$(CONTROLLER_BINARY) ./cmd/kosmic-controller

build-prism:  ## Build the PRISM inspector
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o bin/$(PRISM_BINARY) ./cmd/prism

build-adapters:  ## Build all adapter containers
	@echo "Building adapter containers..."
	@for adapter in adapters/*/; do \
		if [ -f "$$adapter/Dockerfile" ]; then \
			adapter_name=$$(basename $$adapter); \
			echo "Building $$adapter_name..."; \
			$(DOCKER_CMD) build -t $(CONTAINER_REGISTRY)/adapter-$$adapter_name:$(VERSION) $$adapter; \
		fi \
	done

## Container targets
docker-build: docker-build-controller docker-build-prism  ## Build all Docker images

docker-build-controller:  ## Build controller Docker image
	$(DOCKER_CMD) build -f build/Dockerfile.controller -t $(CONTROLLER_IMAGE) .

docker-build-prism:  ## Build PRISM Docker image
	$(DOCKER_CMD) build -f build/Dockerfile.prism -t $(PRISM_IMAGE) .

docker-push: docker-build  ## Push Docker images to registry
	$(DOCKER_CMD) push $(CONTROLLER_IMAGE)
	$(DOCKER_CMD) push $(PRISM_IMAGE)

## Development targets
deps:  ## Download dependencies
	$(GOMOD) download
	$(GOMOD) tidy

fmt:  ## Format Go code
	$(GOFMT) -s -w .

lint:  ## Run linter
	$(GOLINT) run ./...

test:  ## Run tests
	$(GOTEST) -v -race -coverprofile=coverage.out ./...

test-coverage:  ## Run tests with coverage report
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

## Code generation targets
generate:  ## Generate code (CRDs, clients, etc.)
	controller-gen object:headerFile="hack/boilerplate.go.txt" paths="./..."
	controller-gen crd:trivialVersions=true rbac:roleName=kosmic-controller webhook paths="./..." output:crd:artifacts:config=deploy/crds

## Deployment targets  
deploy-crds:  ## Deploy CRDs to cluster
	$(KUBECTL) apply -f deploy/crds/

deploy-controller:  ## Deploy controller to cluster
	$(KUBECTL) apply -f deploy/controller/

deploy-tekton:  ## Deploy Tekton tasks and pipelines
	$(KUBECTL) apply -f deploy/tekton/

deploy-dev: deploy-crds deploy-controller deploy-tekton  ## Deploy everything for development

undeploy:  ## Remove all deployments
	-$(KUBECTL) delete -f deploy/controller/
	-$(KUBECTL) delete -f deploy/tekton/
	-$(KUBECTL) delete -f deploy/crds/

## Dashboard targets
dashboard-install:  ## Install Laravel dashboard dependencies
	cd dashboard && composer install && npm install

dashboard-build:  ## Build dashboard assets
	cd dashboard && npm run build

dashboard-dev:  ## Run dashboard in development mode
	cd dashboard && php artisan serve &
	cd dashboard && npm run dev

## Example targets
examples-apply:  ## Apply example SystemImages
	$(KUBECTL) apply -f examples/

examples-delete:  ## Delete example SystemImages
	$(KUBECTL) delete -f examples/

## Cleanup targets
clean:  ## Clean build artifacts
	$(GOCLEAN)
	rm -rf bin/
	rm -f coverage.out coverage.html

clean-docker:  ## Clean Docker images
	$(DOCKER_CMD) rmi $(CONTROLLER_IMAGE) $(PRISM_IMAGE) || true

## Utility targets
logs-controller:  ## Show controller logs
	$(KUBECTL) logs -n $(NAMESPACE) -l app=kosmic-controller -f

logs-tekton:  ## Show recent Tekton pipeline logs
	tkn pipelinerun logs --last -n $(NAMESPACE) -f

status:  ## Show deployment status
	$(KUBECTL) get pods -n $(NAMESPACE)
	$(KUBECTL) get systemimages

help:  ## Show this help message
	@echo 'Usage: make <target>'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "}; /^[a-zA-Z_-]+:.*?## / {sub("\\\\n",sprintf("\n%22c"," "), $$2); printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)