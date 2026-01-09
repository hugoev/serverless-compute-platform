# =============================================================================
# Serverless Compute Platform (SCP) - Terraform Outputs
# =============================================================================

output "namespace" {
  description = "The Kubernetes namespace where SCP is deployed"
  value       = kubernetes_namespace.scp_system.metadata[0].name
}

# -----------------------------------------------------------------------------
# MinIO Outputs
# -----------------------------------------------------------------------------

output "minio_endpoint" {
  description = "MinIO API endpoint"
  value       = "localhost:9000"
}

output "minio_console_url" {
  description = "MinIO Console URL"
  value       = "http://localhost:9001"
}

output "minio_credentials" {
  description = "MinIO credentials"
  value = {
    access_key = var.minio_root_user
    secret_key = var.minio_root_password
  }
  sensitive = true
}

# -----------------------------------------------------------------------------
# PostgreSQL Outputs
# -----------------------------------------------------------------------------

output "postgres_host" {
  description = "PostgreSQL host"
  value       = "localhost"
}

output "postgres_port" {
  description = "PostgreSQL port"
  value       = 5432
}

output "postgres_connection_string" {
  description = "PostgreSQL connection string"
  value       = "postgresql://${var.postgres_user}:${var.postgres_password}@localhost:5432/${var.postgres_database}"
  sensitive   = true
}

# -----------------------------------------------------------------------------
# SCP Controller Outputs
# -----------------------------------------------------------------------------

output "scp_grpc_endpoint" {
  description = "SCP Controller gRPC endpoint"
  value       = "localhost:50051"
}

output "scp_http_endpoint" {
  description = "SCP Controller HTTP endpoint"
  value       = "http://localhost:8080"
}

output "scp_api_hostname" {
  description = "SCP API hostname (add to /etc/hosts)"
  value       = "api.scp.local"
}

# -----------------------------------------------------------------------------
# Connection Instructions
# -----------------------------------------------------------------------------

output "connection_instructions" {
  description = "Instructions for connecting to the services"
  value       = <<-EOT
    ╔══════════════════════════════════════════════════════════════════════╗
    ║               SCP Infrastructure Deployed Successfully!              ║
    ╚══════════════════════════════════════════════════════════════════════╝

    📦 MinIO (Object Storage):
       Console:  http://localhost:9001
       API:      localhost:9000
       User:     ${var.minio_root_user}
       Pass:     ****** (see terraform output minio_credentials)

    🐘 PostgreSQL (Metadata):
       Host:     localhost:5432
       Database: ${var.postgres_database}
       User:     ${var.postgres_user}
       Pass:     ****** (see terraform output postgres_connection_string)

    🎮 SCP Controller:
       gRPC:     localhost:50051
       HTTP:     http://localhost:8080

    📝 Optional: Add to /etc/hosts for domain access:
       127.0.0.1 api.scp.local

    🚀 Next Steps:
       1. Make sure runtime images are loaded: make kind-load
       2. Start the frontend: make frontend-dev
       3. Visit http://localhost:5173
  EOT
}
