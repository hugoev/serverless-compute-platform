// =============================================================================
// Serverless Compute Platform (SCP) - PostgreSQL Database Client
// =============================================================================
package db

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
	"github.com/scp/backend/internal/config"
)

// Function represents a serverless function in the database
type Function struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Description    string            `json:"description"`
	Runtime        string            `json:"runtime"`
	Handler        string            `json:"handler"`
	MinIOPath      string            `json:"minio_path"`
	Version        int               `json:"version"`
	MemoryMB       int               `json:"memory_mb"`
	TimeoutSeconds int               `json:"timeout_seconds"`
	EnvVars        map[string]string `json:"env_vars"`
	Status         string            `json:"status"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

// Invocation represents a function invocation record
type Invocation struct {
	ID            string    `json:"id"`
	FunctionID    string    `json:"function_id"`
	Status        string    `json:"status"`
	InputPayload  string    `json:"input_payload"`
	OutputPayload string    `json:"output_payload"`
	ErrorMessage  string    `json:"error_message"`
	DurationMS    int64     `json:"duration_ms"`
	ColdStart     bool      `json:"cold_start"`
	CreatedAt     time.Time `json:"created_at"`
}

// PostgresClient handles database operations
type PostgresClient struct {
	pool *pgxpool.Pool
}

// NewPostgresClient creates a new Postgres connection pool
func NewPostgresClient(ctx context.Context, cfg *config.PostgresConfig) (*PostgresClient, error) {
	connString := cfg.ConnectionString()
	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse connection string: %w", err)
	}
	poolConfig.MaxConns = 20
	poolConfig.MinConns = 2
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	return &PostgresClient{pool: pool}, nil
}

func (p *PostgresClient) Close() { p.pool.Close() }

func (p *PostgresClient) CreateFunction(ctx context.Context, f *Function) (*Function, error) {
	if f.ID == "" {
		f.ID = uuid.New().String()
	}
	query := `INSERT INTO functions (id, name, description, runtime, handler, minio_path, version, memory_mb, timeout_seconds, env_vars)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, name, description, runtime, handler, minio_path, version, memory_mb, timeout_seconds, env_vars, created_at, updated_at`
	var result Function
	err := p.pool.QueryRow(ctx, query, f.ID, f.Name, f.Description, f.Runtime, f.Handler, f.MinIOPath, f.Version, f.MemoryMB, f.TimeoutSeconds, f.EnvVars).Scan(
		&result.ID, &result.Name, &result.Description, &result.Runtime, &result.Handler, &result.MinIOPath, &result.Version, &result.MemoryMB, &result.TimeoutSeconds, &result.EnvVars, &result.CreatedAt, &result.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create function: %w", err)
	}
	log.Info().Str("id", result.ID).Str("name", result.Name).Msg("Created function")
	return &result, nil
}

func (p *PostgresClient) GetFunction(ctx context.Context, id string) (*Function, error) {
	query := `SELECT id, name, description, runtime, handler, minio_path, version, memory_mb, timeout_seconds, env_vars, created_at, updated_at FROM functions WHERE id = $1`
	var f Function
	err := p.pool.QueryRow(ctx, query, id).Scan(&f.ID, &f.Name, &f.Description, &f.Runtime, &f.Handler, &f.MinIOPath, &f.Version, &f.MemoryMB, &f.TimeoutSeconds, &f.EnvVars, &f.CreatedAt, &f.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("function not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get function: %w", err)
	}
	return &f, nil
}

func (p *PostgresClient) GetFunctionByName(ctx context.Context, name string) (*Function, error) {
	query := `SELECT id, name, description, runtime, handler, minio_path, version, memory_mb, timeout_seconds, env_vars, created_at, updated_at FROM functions WHERE name = $1`
	var f Function
	err := p.pool.QueryRow(ctx, query, name).Scan(&f.ID, &f.Name, &f.Description, &f.Runtime, &f.Handler, &f.MinIOPath, &f.Version, &f.MemoryMB, &f.TimeoutSeconds, &f.EnvVars, &f.CreatedAt, &f.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("function not found: %s", name)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get function: %w", err)
	}
	return &f, nil
}

func (p *PostgresClient) ListFunctions(ctx context.Context, limit, offset int, runtimeFilter string) ([]*Function, int, error) {
	var totalCount int
	countQuery := "SELECT COUNT(*) FROM functions"
	if runtimeFilter != "" {
		countQuery += " WHERE runtime = $1"
		p.pool.QueryRow(ctx, countQuery, runtimeFilter).Scan(&totalCount)
	} else {
		p.pool.QueryRow(ctx, countQuery).Scan(&totalCount)
	}
	query := `SELECT id, name, description, runtime, handler, minio_path, version, memory_mb, timeout_seconds, env_vars, created_at, updated_at FROM functions ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := p.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list functions: %w", err)
	}
	defer rows.Close()
	var functions []*Function
	for rows.Next() {
		var f Function
		rows.Scan(&f.ID, &f.Name, &f.Description, &f.Runtime, &f.Handler, &f.MinIOPath, &f.Version, &f.MemoryMB, &f.TimeoutSeconds, &f.EnvVars, &f.CreatedAt, &f.UpdatedAt)
		functions = append(functions, &f)
	}
	return functions, totalCount, nil
}

func (p *PostgresClient) DeleteFunction(ctx context.Context, id string) error {
	_, err := p.pool.Exec(ctx, "DELETE FROM functions WHERE id = $1", id)
	return err
}

func (p *PostgresClient) IncrementVersion(ctx context.Context, id, newMinIOPath string) (*Function, error) {
	query := `UPDATE functions SET version = version + 1, minio_path = $2 WHERE id = $1
		RETURNING id, name, description, runtime, handler, minio_path, version, memory_mb, timeout_seconds, env_vars, created_at, updated_at`
	var f Function
	err := p.pool.QueryRow(ctx, query, id, newMinIOPath).Scan(&f.ID, &f.Name, &f.Description, &f.Runtime, &f.Handler, &f.MinIOPath, &f.Version, &f.MemoryMB, &f.TimeoutSeconds, &f.EnvVars, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to increment version: %w", err)
	}
	return &f, nil
}

func (p *PostgresClient) CreateInvocation(ctx context.Context, inv *Invocation) (*Invocation, error) {
	if inv.ID == "" {
		inv.ID = uuid.New().String()
	}
	query := `INSERT INTO invocations (id, function_id, status, input_payload, cold_start) VALUES ($1, $2, $3, $4, $5)
		RETURNING id, function_id, status, input_payload, output_payload, error_message, duration_ms, cold_start, created_at`
	p.pool.QueryRow(ctx, query, inv.ID, inv.FunctionID, inv.Status, inv.InputPayload, inv.ColdStart).Scan(
		&inv.ID, &inv.FunctionID, &inv.Status, &inv.InputPayload, &inv.OutputPayload, &inv.ErrorMessage, &inv.DurationMS, &inv.ColdStart, &inv.CreatedAt)
	return inv, nil
}

func (p *PostgresClient) UpdateInvocation(ctx context.Context, id, status, output, errorMsg string, durationMS int64) error {
	_, err := p.pool.Exec(ctx, `UPDATE invocations SET status = $2, output_payload = $3, error_message = $4, duration_ms = $5 WHERE id = $1`, id, status, output, errorMsg, durationMS)
	return err
}

func (p *PostgresClient) GetInvocationHistory(ctx context.Context, functionID string, limit, offset int) ([]*Invocation, int, error) {
	var totalCount int
	p.pool.QueryRow(ctx, "SELECT COUNT(*) FROM invocations WHERE function_id = $1", functionID).Scan(&totalCount)
	rows, _ := p.pool.Query(ctx, `SELECT id, function_id, status, input_payload, output_payload, error_message, duration_ms, cold_start, created_at FROM invocations WHERE function_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, functionID, limit, offset)
	defer rows.Close()
	var invocations []*Invocation
	for rows.Next() {
		var inv Invocation
		rows.Scan(&inv.ID, &inv.FunctionID, &inv.Status, &inv.InputPayload, &inv.OutputPayload, &inv.ErrorMessage, &inv.DurationMS, &inv.ColdStart, &inv.CreatedAt)
		invocations = append(invocations, &inv)
	}
	return invocations, totalCount, nil
}

func (p *PostgresClient) HealthCheck(ctx context.Context) error { return p.pool.Ping(ctx) }
