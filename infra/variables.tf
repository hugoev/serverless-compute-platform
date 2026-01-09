# =============================================================================
# Serverless Compute Platform (SCP) - Terraform Variables
# =============================================================================

# -----------------------------------------------------------------------------
# Kubernetes Configuration
# -----------------------------------------------------------------------------

variable "kubeconfig_path" {
  description = "Path to the kubeconfig file"
  type        = string
  default     = "~/.kube/config"
}

variable "kubeconfig_context" {
  description = "Kubernetes context to use"
  type        = string
  default     = "kind-scp-cluster"
}

variable "namespace" {
  description = "Kubernetes namespace for SCP components"
  type        = string
  default     = "scp-system"
}

# -----------------------------------------------------------------------------
# MinIO Configuration
# -----------------------------------------------------------------------------

variable "minio_root_user" {
  description = "MinIO root user"
  type        = string
  default     = "scpadmin"
}

variable "minio_root_password" {
  description = "MinIO root password"
  type        = string
  default     = "scpadmin123!"
  sensitive   = true
}

# -----------------------------------------------------------------------------
# PostgreSQL Configuration
# -----------------------------------------------------------------------------

variable "postgres_user" {
  description = "PostgreSQL username"
  type        = string
  default     = "scp"
}

variable "postgres_password" {
  description = "PostgreSQL password"
  type        = string
  default     = "scppassword123!"
  sensitive   = true
}

variable "postgres_database" {
  description = "PostgreSQL database name"
  type        = string
  default     = "scp_db"
}

# -----------------------------------------------------------------------------
# Runtime Configuration
# -----------------------------------------------------------------------------

variable "python_runtime_image" {
  description = "Docker image for Python runtime"
  type        = string
  default     = "scp-runtime-python:latest"
}

variable "node_runtime_image" {
  description = "Docker image for Node.js runtime"
  type        = string
  default     = "scp-runtime-node:latest"
}

# -----------------------------------------------------------------------------
# Resource Limits
# -----------------------------------------------------------------------------

variable "function_memory_default" {
  description = "Default memory limit for functions in MB"
  type        = number
  default     = 128
}

variable "function_timeout_default" {
  description = "Default timeout for functions in seconds"
  type        = number
  default     = 30
}

variable "warm_pool_size" {
  description = "Number of warm pods to keep ready"
  type        = number
  default     = 2
}

variable "idle_timeout_minutes" {
  description = "Minutes before an idle pod is terminated"
  type        = number
  default     = 5
}
