# =============================================================================
# Serverless Compute Platform (SCP) - Main Terraform Configuration
# =============================================================================

terraform {
  required_version = ">= 1.5.0"

  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.25"
    }
    helm = {
      source  = "hashicorp/helm"
      version = "~> 2.12"
    }
  }
}

# -----------------------------------------------------------------------------
# Providers
# -----------------------------------------------------------------------------

provider "kubernetes" {
  config_path    = var.kubeconfig_path
  config_context = var.kubeconfig_context
}

provider "helm" {
  kubernetes {
    config_path    = var.kubeconfig_path
    config_context = var.kubeconfig_context
  }
}

# -----------------------------------------------------------------------------
# Namespace
# -----------------------------------------------------------------------------

resource "kubernetes_namespace" "scp_system" {
  metadata {
    name = var.namespace

    labels = {
      "app.kubernetes.io/name"       = "scp"
      "app.kubernetes.io/component"  = "system"
      "app.kubernetes.io/managed-by" = "terraform"
    }
  }
}

# -----------------------------------------------------------------------------
# Service Account for Controller
# -----------------------------------------------------------------------------

resource "kubernetes_service_account" "scp_controller" {
  metadata {
    name      = "scp-controller"
    namespace = kubernetes_namespace.scp_system.metadata[0].name

    labels = {
      "app.kubernetes.io/name"      = "scp-controller"
      "app.kubernetes.io/component" = "control-plane"
    }
  }
}

# ClusterRole with permissions to manage pods and jobs
resource "kubernetes_cluster_role" "scp_controller" {
  metadata {
    name = "scp-controller"
  }

  # Pod management for function execution
  rule {
    api_groups = [""]
    resources  = ["pods", "pods/log", "pods/exec"]
    verbs      = ["get", "list", "watch", "create", "update", "patch", "delete"]
  }

  # Job management for function execution
  rule {
    api_groups = ["batch"]
    resources  = ["jobs"]
    verbs      = ["get", "list", "watch", "create", "update", "patch", "delete"]
  }

  # ConfigMaps for function configuration
  rule {
    api_groups = [""]
    resources  = ["configmaps", "secrets"]
    verbs      = ["get", "list", "watch", "create", "update", "patch", "delete"]
  }

  # Services for function networking
  rule {
    api_groups = [""]
    resources  = ["services"]
    verbs      = ["get", "list", "watch", "create", "update", "patch", "delete"]
  }

  # Events for debugging
  rule {
    api_groups = [""]
    resources  = ["events"]
    verbs      = ["get", "list", "watch", "create"]
  }
}

# Bind the ClusterRole to the ServiceAccount
resource "kubernetes_cluster_role_binding" "scp_controller" {
  metadata {
    name = "scp-controller"
  }

  role_ref {
    api_group = "rbac.authorization.k8s.io"
    kind      = "ClusterRole"
    name      = kubernetes_cluster_role.scp_controller.metadata[0].name
  }

  subject {
    kind      = "ServiceAccount"
    name      = kubernetes_service_account.scp_controller.metadata[0].name
    namespace = kubernetes_namespace.scp_system.metadata[0].name
  }
}

# -----------------------------------------------------------------------------
# MinIO (Object Storage)
# -----------------------------------------------------------------------------

resource "helm_release" "minio" {
  name       = "minio"
  repository = "https://charts.min.io/"
  chart      = "minio"
  version    = "5.0.15"
  namespace  = kubernetes_namespace.scp_system.metadata[0].name

  values = [
    yamlencode({
      mode = "standalone"

      replicas = 1

      persistence = {
        enabled = true
        size    = "10Gi"
      }

      resources = {
        requests = {
          memory = "256Mi"
          cpu    = "100m"
        }
        limits = {
          memory = "512Mi"
          cpu    = "500m"
        }
      }

      rootUser     = var.minio_root_user
      rootPassword = var.minio_root_password

      buckets = [
        {
          name   = "functions"
          policy = "none"
          purge  = false
        }
      ]

      service = {
        type     = "NodePort"
        nodePort = 30900
      }

      consoleService = {
        type     = "NodePort"
        nodePort = 30901
      }

      environment = {
        MINIO_BROWSER_REDIRECT_URL = "http://localhost:9001"
      }
    })
  ]

  depends_on = [kubernetes_namespace.scp_system]
}

# -----------------------------------------------------------------------------
# PostgreSQL (Metadata Storage)
# -----------------------------------------------------------------------------

resource "helm_release" "postgresql" {
  name       = "postgresql"
  repository = "https://charts.bitnami.com/bitnami"
  chart      = "postgresql"
  version    = "14.0.5"
  namespace  = kubernetes_namespace.scp_system.metadata[0].name

  values = [
    yamlencode({
      auth = {
        postgresPassword = var.postgres_password
        username         = var.postgres_user
        password         = var.postgres_password
        database         = var.postgres_database
      }

      primary = {
        persistence = {
          enabled = true
          size    = "5Gi"
        }

        resources = {
          requests = {
            memory = "256Mi"
            cpu    = "100m"
          }
          limits = {
            memory = "512Mi"
            cpu    = "500m"
          }
        }

        service = {
          type = "NodePort"
          nodePorts = {
            postgresql = 30432
          }
        }

        initdb = {
          scripts = {
            "init.sql" = <<-EOT
              -- Create functions table
              CREATE TABLE IF NOT EXISTS functions (
                id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                name VARCHAR(255) NOT NULL UNIQUE,
                runtime VARCHAR(50) NOT NULL,
                handler VARCHAR(255) NOT NULL DEFAULT 'handler',
                minio_path VARCHAR(500) NOT NULL,
                version INTEGER NOT NULL DEFAULT 1,
                memory_mb INTEGER NOT NULL DEFAULT 128,
                timeout_seconds INTEGER NOT NULL DEFAULT 30,
                env_vars JSONB DEFAULT '{}',
                created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
                updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
              );

              -- Create invocations table for logging
              CREATE TABLE IF NOT EXISTS invocations (
                id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                function_id UUID NOT NULL REFERENCES functions(id) ON DELETE CASCADE,
                status VARCHAR(50) NOT NULL,
                input_payload TEXT,
                output_payload TEXT,
                error_message TEXT,
                duration_ms INTEGER,
                cold_start BOOLEAN DEFAULT false,
                created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
              );

              -- Create index for faster lookups
              CREATE INDEX IF NOT EXISTS idx_functions_name ON functions(name);
              CREATE INDEX IF NOT EXISTS idx_invocations_function_id ON invocations(function_id);
              CREATE INDEX IF NOT EXISTS idx_invocations_created_at ON invocations(created_at);

              -- Create updated_at trigger
              CREATE OR REPLACE FUNCTION update_updated_at_column()
              RETURNS TRIGGER AS $$
              BEGIN
                NEW.updated_at = NOW();
                RETURN NEW;
              END;
              $$ language 'plpgsql';

              CREATE TRIGGER update_functions_updated_at
                BEFORE UPDATE ON functions
                FOR EACH ROW
                EXECUTE FUNCTION update_updated_at_column();
            EOT
          }
        }
      }
    })
  ]

  depends_on = [kubernetes_namespace.scp_system]
}

# -----------------------------------------------------------------------------
# Traefik Ingress Controller
# -----------------------------------------------------------------------------

resource "helm_release" "traefik" {
  name       = "traefik"
  repository = "https://traefik.github.io/charts"
  chart      = "traefik"
  version    = "26.0.0"
  namespace  = kubernetes_namespace.scp_system.metadata[0].name

  values = [
    yamlencode({
      deployment = {
        replicas = 1
      }

      service = {
        type = "NodePort"
      }

      ports = {
        web = {
          nodePort = 30080
        }
        websecure = {
          nodePort = 30443
        }
      }

      ingressRoute = {
        dashboard = {
          enabled = true
        }
      }

      logs = {
        general = {
          level = "INFO"
        }
        access = {
          enabled = true
        }
      }
    })
  ]

  depends_on = [kubernetes_namespace.scp_system]
}

# -----------------------------------------------------------------------------
# SCP Controller Deployment
# -----------------------------------------------------------------------------

resource "kubernetes_config_map" "scp_controller_config" {
  metadata {
    name      = "scp-controller-config"
    namespace = kubernetes_namespace.scp_system.metadata[0].name
  }

  data = {
    "config.yaml" = yamlencode({
      server = {
        grpc_port = 50051
        http_port = 8080
      }
      minio = {
        endpoint = "minio.${var.namespace}.svc.cluster.local:9000"
        bucket   = "functions"
        use_ssl  = false
      }
      postgres = {
        host     = "postgresql.${var.namespace}.svc.cluster.local"
        port     = 5432
        database = var.postgres_database
      }
      kubernetes = {
        namespace      = var.namespace
        pod_timeout    = "5m"
        warm_pool_size = 2
        idle_timeout   = "5m"
      }
      runtimes = {
        python = {
          image = "scp-runtime-python:latest"
        }
        node = {
          image = "scp-runtime-node:latest"
        }
      }
    })
  }
}

resource "kubernetes_secret" "scp_controller_secrets" {
  metadata {
    name      = "scp-controller-secrets"
    namespace = kubernetes_namespace.scp_system.metadata[0].name
  }

  data = {
    MINIO_ACCESS_KEY = var.minio_root_user
    MINIO_SECRET_KEY = var.minio_root_password
    POSTGRES_USER    = var.postgres_user
    POSTGRES_PASS    = var.postgres_password
  }

  type = "Opaque"
}

resource "kubernetes_deployment" "scp_controller" {
  metadata {
    name      = "scp-controller"
    namespace = kubernetes_namespace.scp_system.metadata[0].name

    labels = {
      "app.kubernetes.io/name"      = "scp-controller"
      "app.kubernetes.io/component" = "control-plane"
    }
  }

  spec {
    replicas = 1

    selector {
      match_labels = {
        "app.kubernetes.io/name" = "scp-controller"
      }
    }

    template {
      metadata {
        labels = {
          "app.kubernetes.io/name" = "scp-controller"
        }
      }

      spec {
        service_account_name = kubernetes_service_account.scp_controller.metadata[0].name

        container {
          name              = "controller"
          image             = "scp-controller:latest"
          image_pull_policy = "Never" # Use local image in Kind

          port {
            container_port = 50051
            name           = "grpc"
          }

          port {
            container_port = 8080
            name           = "http"
          }

          env_from {
            secret_ref {
              name = kubernetes_secret.scp_controller_secrets.metadata[0].name
            }
          }

          volume_mount {
            name       = "config"
            mount_path = "/etc/scp"
            read_only  = true
          }

          resources {
            requests = {
              memory = "128Mi"
              cpu    = "100m"
            }
            limits = {
              memory = "256Mi"
              cpu    = "500m"
            }
          }

          liveness_probe {
            http_get {
              path = "/healthz"
              port = 8080
            }
            initial_delay_seconds = 10
            period_seconds        = 10
          }

          readiness_probe {
            http_get {
              path = "/readyz"
              port = 8080
            }
            initial_delay_seconds = 5
            period_seconds        = 5
          }
        }

        volume {
          name = "config"
          config_map {
            name = kubernetes_config_map.scp_controller_config.metadata[0].name
          }
        }
      }
    }
  }

  depends_on = [
    helm_release.minio,
    helm_release.postgresql
  ]
}

# Service for the controller
resource "kubernetes_service" "scp_controller" {
  metadata {
    name      = "scp-controller"
    namespace = kubernetes_namespace.scp_system.metadata[0].name

    labels = {
      "app.kubernetes.io/name" = "scp-controller"
    }
  }

  spec {
    type = "NodePort"

    selector = {
      "app.kubernetes.io/name" = "scp-controller"
    }

    port {
      name        = "grpc"
      port        = 50051
      target_port = 50051
      node_port   = 30051
    }

    port {
      name        = "http"
      port        = 8080
      target_port = 8080
      node_port   = 30080
    }
  }
}

# -----------------------------------------------------------------------------
# Ingress for the API
# -----------------------------------------------------------------------------

resource "kubernetes_ingress_v1" "scp_api" {
  metadata {
    name      = "scp-api"
    namespace = kubernetes_namespace.scp_system.metadata[0].name

    annotations = {
      "kubernetes.io/ingress.class"                      = "traefik"
      "traefik.ingress.kubernetes.io/router.entrypoints" = "web"
    }
  }

  spec {
    rule {
      host = "api.scp.local"

      http {
        path {
          path      = "/"
          path_type = "Prefix"

          backend {
            service {
              name = kubernetes_service.scp_controller.metadata[0].name
              port {
                number = 8080
              }
            }
          }
        }
      }
    }
  }
}
