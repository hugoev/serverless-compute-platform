// =============================================================================
// Serverless Compute Platform (SCP) - Configuration
// =============================================================================
package config

import (
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds all configuration for the SCP server
type Config struct {
	Server     ServerConfig     `yaml:"server"`
	MinIO      MinIOConfig      `yaml:"minio"`
	Postgres   PostgresConfig   `yaml:"postgres"`
	Kubernetes KubernetesConfig `yaml:"kubernetes"`
	Runtimes   RuntimesConfig   `yaml:"runtimes"`
}

type ServerConfig struct {
	GRPCPort int `yaml:"grpc_port"`
	HTTPPort int `yaml:"http_port"`
}

type MinIOConfig struct {
	Endpoint  string `yaml:"endpoint"`
	AccessKey string `yaml:"access_key"`
	SecretKey string `yaml:"secret_key"`
	Bucket    string `yaml:"bucket"`
	UseSSL    bool   `yaml:"use_ssl"`
}

type PostgresConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
	SSLMode  string `yaml:"ssl_mode"`
}

type KubernetesConfig struct {
	Namespace      string        `yaml:"namespace"`
	PodTimeout     time.Duration `yaml:"pod_timeout"`
	WarmPoolSize   int           `yaml:"warm_pool_size"`
	IdleTimeout    time.Duration `yaml:"idle_timeout"`
	InCluster      bool          `yaml:"in_cluster"`
	KubeconfigPath string        `yaml:"kubeconfig_path"`
}

type RuntimesConfig struct {
	Python RuntimeConfig `yaml:"python"`
	Node   RuntimeConfig `yaml:"node"`
}

type RuntimeConfig struct {
	Image string `yaml:"image"`
}

// Load reads configuration from file and environment variables
func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			GRPCPort: getEnvInt("GRPC_PORT", 50051),
			HTTPPort: getEnvInt("HTTP_PORT", 8080),
		},
		MinIO: MinIOConfig{
			Endpoint:  getEnv("MINIO_ENDPOINT", "localhost:9000"),
			AccessKey: getEnv("MINIO_ACCESS_KEY", "scpadmin"),
			SecretKey: getEnv("MINIO_SECRET_KEY", "scpadmin123!"),
			Bucket:    getEnv("MINIO_BUCKET", "functions"),
			UseSSL:    getEnvBool("MINIO_USE_SSL", false),
		},
		Postgres: PostgresConfig{
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnvInt("POSTGRES_PORT", 5432),
			User:     getEnv("POSTGRES_USER", "scp"),
			Password: getEnv("POSTGRES_PASS", "scppassword123!"),
			Database: getEnv("POSTGRES_DB", "scp_db"),
			SSLMode:  getEnv("POSTGRES_SSL_MODE", "disable"),
		},
		Kubernetes: KubernetesConfig{
			Namespace:      getEnv("K8S_NAMESPACE", "scp-system"),
			PodTimeout:     getEnvDuration("K8S_POD_TIMEOUT", 5*time.Minute),
			WarmPoolSize:   getEnvInt("K8S_WARM_POOL_SIZE", 2),
			IdleTimeout:    getEnvDuration("K8S_IDLE_TIMEOUT", 5*time.Minute),
			InCluster:      getEnvBool("K8S_IN_CLUSTER", false),
			KubeconfigPath: getEnv("KUBECONFIG", os.Getenv("HOME")+"/.kube/config"),
		},
		Runtimes: RuntimesConfig{
			Python: RuntimeConfig{
				Image: getEnv("RUNTIME_PYTHON_IMAGE", "scp-runtime-python:latest"),
			},
			Node: RuntimeConfig{
				Image: getEnv("RUNTIME_NODE_IMAGE", "scp-runtime-node:latest"),
			},
		},
	}

	// Try to load from config file if it exists
	configPath := getEnv("CONFIG_PATH", "/etc/scp/config.yaml")
	if _, err := os.Stat(configPath); err == nil {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, err
		}
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, err
		}
	}

	// Environment variables override config file
	overrideFromEnv(cfg)

	return cfg, nil
}

// overrideFromEnv applies environment variable overrides
func overrideFromEnv(cfg *Config) {
	if v := os.Getenv("MINIO_ACCESS_KEY"); v != "" {
		cfg.MinIO.AccessKey = v
	}
	if v := os.Getenv("MINIO_SECRET_KEY"); v != "" {
		cfg.MinIO.SecretKey = v
	}
	if v := os.Getenv("POSTGRES_USER"); v != "" {
		cfg.Postgres.User = v
	}
	if v := os.Getenv("POSTGRES_PASS"); v != "" {
		cfg.Postgres.Password = v
	}
}

// ConnectionString returns the PostgreSQL connection string
func (p *PostgresConfig) ConnectionString() string {
	return "postgres://" + p.User + ":" + p.Password + "@" + p.Host + ":" +
		strconv.Itoa(p.Port) + "/" + p.Database + "?sslmode=" + p.SSLMode
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
