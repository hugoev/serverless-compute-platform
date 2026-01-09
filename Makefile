# =============================================================================
# Serverless Compute Platform (SCP) - Makefile
# Codename: Aether
# =============================================================================

.PHONY: all help infra backend frontend runtimes dev clean

# Default target
all: help

# -----------------------------------------------------------------------------
# Help
# -----------------------------------------------------------------------------
help:
	@echo "╔══════════════════════════════════════════════════════════════════╗"
	@echo "║     Serverless Compute Platform (SCP) - Aether                   ║"
	@echo "╚══════════════════════════════════════════════════════════════════╝"
	@echo ""
	@echo "Infrastructure Commands:"
	@echo "  make infra-init      - Initialize Terraform"
	@echo "  make infra-plan      - Plan infrastructure changes"
	@echo "  make infra-apply     - Apply infrastructure"
	@echo "  make infra-destroy   - Destroy infrastructure"
	@echo ""
	@echo "Development Commands:"
	@echo "  make proto           - Generate gRPC code from proto files"
	@echo "  make backend         - Build the Go backend"
	@echo "  make backend-run     - Run the backend server"
	@echo "  make frontend        - Install frontend dependencies"
	@echo "  make frontend-dev    - Run frontend dev server"
	@echo ""
	@echo "Runtime Commands:"
	@echo "  make runtimes        - Build all runtime Docker images"
	@echo "  make runtime-python  - Build Python runtime image"
	@echo "  make runtime-node    - Build Node.js runtime image"
	@echo ""
	@echo "Cluster Commands:"
	@echo "  make kind-create     - Create Kind cluster"
	@echo "  make kind-delete     - Delete Kind cluster"
	@echo "  make kind-load       - Load runtime images into Kind"
	@echo ""
	@echo "Full Stack:"
	@echo "  make dev             - Start full development environment"
	@echo "  make clean           - Clean all build artifacts"

# -----------------------------------------------------------------------------
# Kind Cluster
# -----------------------------------------------------------------------------
CLUSTER_NAME := scp-cluster

kind-create:
	@echo "🚀 Creating Kind cluster..."
	kind create cluster --name $(CLUSTER_NAME) --config infra/kind-config.yaml
	@echo "✅ Cluster created!"

kind-delete:
	@echo "🗑️  Deleting Kind cluster..."
	kind delete cluster --name $(CLUSTER_NAME)
	@echo "✅ Cluster deleted!"

kind-load: runtimes
	@echo "📦 Loading images into Kind..."
	kind load docker-image scp-runtime-python:latest --name $(CLUSTER_NAME)
	kind load docker-image scp-runtime-node:latest --name $(CLUSTER_NAME)
	kind load docker-image scp-controller:latest --name $(CLUSTER_NAME)
	@echo "✅ Images loaded!"

# -----------------------------------------------------------------------------
# Infrastructure (Terraform)
# -----------------------------------------------------------------------------
infra-init:
	@echo "🔧 Initializing Terraform..."
	cd infra && terraform init

infra-plan:
	@echo "📋 Planning infrastructure..."
	cd infra && terraform plan

infra-apply:
	@echo "🚀 Applying infrastructure..."
	cd infra && terraform apply -auto-approve

infra-destroy:
	@echo "🗑️  Destroying infrastructure..."
	cd infra && terraform destroy -auto-approve

# -----------------------------------------------------------------------------
# Protocol Buffers
# -----------------------------------------------------------------------------
proto:
	@echo "📝 Generating gRPC code..."
	cd backend && protoc --go_out=. --go-grpc_out=. proto/service.proto
	@echo "📝 Generating TypeScript gRPC code..."
	cd frontend && npx protoc --ts_out=src/proto --proto_path=../backend/proto ../backend/proto/service.proto
	@echo "✅ Proto generation complete!"

# -----------------------------------------------------------------------------
# Backend (Go)
# -----------------------------------------------------------------------------
backend:
	@echo "🔨 Building backend..."
	cd backend && go build -o bin/scp-server ./cmd/server

backend-run:
	@echo "🚀 Running backend..."
	cd backend && go run ./cmd/server

backend-test:
	@echo "🧪 Running backend tests..."
	cd backend && go test -v ./...

# -----------------------------------------------------------------------------
# Frontend (React)
# -----------------------------------------------------------------------------
frontend:
	@echo "📦 Installing frontend dependencies..."
	cd frontend && npm install

frontend-dev:
	@echo "🚀 Starting frontend dev server..."
	cd frontend && npm run dev

frontend-build:
	@echo "🔨 Building frontend..."
	cd frontend && npm run build

# -----------------------------------------------------------------------------
# Runtimes (Docker)
# -----------------------------------------------------------------------------
runtimes: runtime-python runtime-node runtime-controller

runtime-python:
	@echo "🐍 Building Python runtime..."
	docker build -t scp-runtime-python:latest runtimes/python

runtime-node:
	@echo "📦 Building Node.js runtime..."
	docker build -t scp-runtime-node:latest runtimes/node

runtime-controller:
	@echo "🎮 Building controller image..."
	docker build -t scp-controller:latest -f backend/Dockerfile backend

# -----------------------------------------------------------------------------
# Development
# -----------------------------------------------------------------------------
dev: kind-create infra-init infra-apply kind-load
	@echo "🎉 Development environment ready!"
	@echo "Run 'make backend-run' and 'make frontend-dev' in separate terminals"

# -----------------------------------------------------------------------------
# Clean
# -----------------------------------------------------------------------------
clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf backend/bin
	rm -rf frontend/dist
	rm -rf frontend/node_modules
	@echo "✅ Clean complete!"
