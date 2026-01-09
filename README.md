# 🚀 Serverless Compute Platform (SCP)

**Codename: Aether** | **Version: 1.0.0**

A distributed Function-as-a-Service (FaaS) system running on Kubernetes. Deploy functions in seconds, execute them via HTTP, and pay nothing when idle.

![Architecture](docs/architecture.png)

## 🎯 Key Features

- **Scale-to-Zero**: Resources consume $0 when idle
- **Cold Start < 500ms**: Instant function spin-up
- **Multi-Runtime**: Support for Python 3.9+ and Node.js 20+
- **Browser IDE**: Monaco Editor with syntax highlighting
- **Real-time Logs**: WebSocket-based log streaming

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           USER TRAFFIC                                   │
│                     POST /invoke/{function_id}                          │
└─────────────────────────────────┬───────────────────────────────────────┘
                                  │
                                  ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                         INGRESS (Traefik)                               │
│                    Route to appropriate service                         │
└─────────────────────────────────┬───────────────────────────────────────┘
                                  │
                    ┌─────────────┴─────────────┐
                    ▼                           ▼
┌───────────────────────────────┐ ┌───────────────────────────────────────┐
│       CONTROL PLANE           │ │           DATA PLANE                   │
│   (Go gRPC Server)            │ │     (Kubernetes Operator)              │
│                               │ │                                        │
│  • Function Management        │ │  • Pod Lifecycle Management           │
│  • Code Storage (MinIO)       │ │  • Scale-to-Zero Logic                │
│  • Metadata (Postgres)        │ │  • Cold Start Optimization            │
│  • Auth & Rate Limiting       │ │  • Warm Pool Management               │
└───────────────────────────────┘ └───────────────────────────────────────┘
                    │                           │
                    ▼                           ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                         KUBERNETES CLUSTER                              │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐   │
│  │  MinIO      │  │  Postgres   │  │  Python Pod │  │  Node Pod   │   │
│  │  (Storage)  │  │  (Metadata) │  │  (Runtime)  │  │  (Runtime)  │   │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘   │
└─────────────────────────────────────────────────────────────────────────┘
```

## 📁 Project Structure

```
serverless-platform/
├── infra/                  # Terraform Infrastructure
│   ├── main.tf             # Main infrastructure definition
│   ├── variables.tf        # Input variables
│   ├── outputs.tf          # Output values
│   └── modules/            # Reusable Terraform modules
├── backend/                # Go Control Plane
│   ├── cmd/server/         # Main entry point
│   ├── pkg/storage/        # MinIO integration
│   ├── pkg/k8s/            # Kubernetes client
│   ├── pkg/db/             # Postgres client
│   └── proto/              # gRPC definitions
├── frontend/               # React Dashboard
│   ├── src/components/     # UI Components
│   ├── src/proto/          # Generated TypeScript
│   └── src/hooks/          # Custom React hooks
├── runtimes/               # Container Images
│   ├── python/             # Python 3.11 runtime
│   └── node/               # Node.js 20 runtime
└── Makefile                # Automation
```

## 🚀 Quick Start

### Prerequisites

- Docker Desktop
- Kind (Kubernetes in Docker)
- Terraform >= 1.5
- Go >= 1.22
- Node.js >= 20
- protoc (Protocol Buffers compiler)

### 1. Create the Kubernetes Cluster

```bash
make kind-create
```

### 2. Deploy Infrastructure

```bash
make infra-init
make infra-apply
```

### 3. Build and Load Runtimes

```bash
make runtimes
make kind-load
```

### 4. Start Development

```bash
# Terminal 1: Backend
make backend-run

# Terminal 2: Frontend
make frontend-dev
```

Visit `http://localhost:5173` to access the dashboard.

## 🔧 Configuration

### Environment Variables

| Variable           | Description                | Default                  |
| ------------------ | -------------------------- | ------------------------ |
| `MINIO_ENDPOINT`   | MinIO server endpoint      | `localhost:9000`         |
| `MINIO_ACCESS_KEY` | MinIO access key           | `minioadmin`             |
| `MINIO_SECRET_KEY` | MinIO secret key           | `minioadmin`             |
| `POSTGRES_URL`     | PostgreSQL connection URL  | `postgres://...`         |
| `GRPC_PORT`        | gRPC server port           | `50051`                  |
| `HTTP_PORT`        | HTTP gateway port          | `8080`                   |
| `K8S_NAMESPACE`    | Kubernetes namespace       | `scp-system`             |

## 📡 API Reference

### gRPC Services

```protobuf
service PlatformService {
  rpc DeployFunction (DeployRequest) returns (DeployResponse);
  rpc ListFunctions (ListRequest) returns (ListResponse);
  rpc InvokeFunction (InvokeRequest) returns (InvokeResponse);
  rpc StreamLogs (LogRequest) returns (stream LogEntry);
}
```

### HTTP Endpoints (via gRPC-Gateway)

| Method | Endpoint                    | Description           |
| ------ | --------------------------- | --------------------- |
| POST   | `/api/v1/functions`         | Deploy a new function |
| GET    | `/api/v1/functions`         | List all functions    |
| POST   | `/api/v1/invoke/{id}`       | Invoke a function     |
| GET    | `/api/v1/logs/{id}/stream`  | Stream function logs  |

## 🧪 Testing

```bash
# Run all tests
make backend-test

# Test a specific package
cd backend && go test -v ./pkg/storage/...
```

## 📊 Monitoring

Access the monitoring dashboards:

- **MinIO Console**: `http://localhost:9001`
- **Postgres Admin**: `http://localhost:5050` (if pgAdmin deployed)

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

MIT License - see [LICENSE](LICENSE) for details.

---

**Built with ❤️ for learning cloud infrastructure**
