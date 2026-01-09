// =============================================================================
// Serverless Compute Platform (SCP) - gRPC Server Implementation
// =============================================================================
package server

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/scp/backend/internal/config"
	"github.com/scp/backend/pkg/db"
	"github.com/scp/backend/pkg/k8s"
	"github.com/scp/backend/pkg/storage"
)

const version = "1.0.0"

// PlatformService implements the gRPC PlatformService
type PlatformService struct {
	UnimplementedPlatformServiceServer
	minio  *storage.MinIOClient
	db     *db.PostgresClient
	k8s    *k8s.Client
	config *config.Config
}

// NewPlatformService creates a new platform service
func NewPlatformService(minio *storage.MinIOClient, dbClient *db.PostgresClient, k8sClient *k8s.Client, cfg *config.Config) *PlatformService {
	return &PlatformService{minio: minio, db: dbClient, k8s: k8sClient, config: cfg}
}

// CreateFunction creates a new function
func (s *PlatformService) CreateFunction(ctx context.Context, req *CreateFunctionRequest) (*CreateFunctionResponse, error) {
	fn := &db.Function{
		Name:           req.Name,
		Description:    req.Description,
		Runtime:        runtimeToString(req.Runtime),
		Handler:        req.Handler,
		MemoryMB:       int(req.MemoryMb),
		TimeoutSeconds: int(req.TimeoutSeconds),
		EnvVars:        req.EnvVars,
		Version:        0,
		Status:         "created",
	}
	if fn.Handler == "" {
		fn.Handler = "handler"
	}
	if fn.MemoryMB == 0 {
		fn.MemoryMB = 128
	}
	if fn.TimeoutSeconds == 0 {
		fn.TimeoutSeconds = 30
	}

	result, err := s.db.CreateFunction(ctx, fn)
	if err != nil {
		return nil, fmt.Errorf("failed to create function: %w", err)
	}
	return &CreateFunctionResponse{Function: dbFunctionToProto(result)}, nil
}

// GetFunction retrieves a function
func (s *PlatformService) GetFunction(ctx context.Context, req *GetFunctionRequest) (*Function, error) {
	var fn *db.Function
	var err error
	switch id := req.Identifier.(type) {
	case *GetFunctionRequest_Id:
		fn, err = s.db.GetFunction(ctx, id.Id)
	case *GetFunctionRequest_Name:
		fn, err = s.db.GetFunctionByName(ctx, id.Name)
	}
	if err != nil {
		return nil, err
	}
	return dbFunctionToProto(fn), nil
}

// ListFunctions lists all functions
func (s *PlatformService) ListFunctions(ctx context.Context, req *ListFunctionsRequest) (*ListFunctionsResponse, error) {
	pageSize := int(req.PageSize)
	if pageSize == 0 {
		pageSize = 20
	}
	offset := 0 // Simplified pagination
	functions, total, err := s.db.ListFunctions(ctx, pageSize, offset, runtimeToString(req.RuntimeFilter))
	if err != nil {
		return nil, err
	}
	protoFunctions := make([]*Function, len(functions))
	for i, fn := range functions {
		protoFunctions[i] = dbFunctionToProto(fn)
	}
	return &ListFunctionsResponse{Functions: protoFunctions, TotalCount: int32(total)}, nil
}

// DeleteFunction deletes a function
func (s *PlatformService) DeleteFunction(ctx context.Context, req *DeleteFunctionRequest) (*emptypb.Empty, error) {
	if err := s.minio.DeleteCode(ctx, req.Id); err != nil {
		log.Warn().Err(err).Str("id", req.Id).Msg("Failed to delete code from MinIO")
	}
	if err := s.db.DeleteFunction(ctx, req.Id); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// DeployFunction deploys code to a function
func (s *PlatformService) DeployFunction(ctx context.Context, req *DeployFunctionRequest) (*DeployFunctionResponse, error) {
	fn, err := s.db.GetFunction(ctx, req.FunctionId)
	if err != nil {
		return nil, err
	}
	newVersion := fn.Version + 1
	path, err := s.minio.UploadCode(ctx, fn.ID, newVersion, req.CodeZip)
	if err != nil {
		return nil, fmt.Errorf("failed to upload code: %w", err)
	}
	updatedFn, err := s.db.IncrementVersion(ctx, fn.ID, path)
	if err != nil {
		return nil, err
	}
	return &DeployFunctionResponse{
		Function:     dbFunctionToProto(updatedFn),
		DeploymentId: uuid.New().String(),
		NewVersion:   int32(updatedFn.Version),
	}, nil
}

// InvokeFunction invokes a function
func (s *PlatformService) InvokeFunction(ctx context.Context, req *InvokeFunctionRequest) (*InvokeFunctionResponse, error) {
	start := time.Now()
	fn, err := s.db.GetFunction(ctx, req.FunctionId)
	if err != nil {
		return nil, err
	}
	inv := &db.Invocation{FunctionID: fn.ID, Status: "running", InputPayload: req.InputPayload, ColdStart: true}
	s.db.CreateInvocation(ctx, inv)

	image := s.config.Runtimes.Python.Image
	if fn.Runtime == "node" || fn.Runtime == "node20" {
		image = s.config.Runtimes.Node.Image
	}

	jobName, err := s.k8s.CreateFunctionJob(ctx, &k8s.ExecutionConfig{
		FunctionID: fn.ID, FunctionName: fn.Name, Runtime: fn.Runtime, Image: image,
		CodePath: fn.MinIOPath, Handler: fn.Handler, InputPayload: req.InputPayload,
		MemoryMB: fn.MemoryMB, TimeoutSeconds: fn.TimeoutSeconds, EnvVars: fn.EnvVars,
	})
	if err != nil {
		s.db.UpdateInvocation(ctx, inv.ID, "error", "", err.Error(), time.Since(start).Milliseconds())
		return nil, err
	}

	output, err := s.k8s.WaitForJobCompletion(ctx, jobName, time.Duration(fn.TimeoutSeconds)*time.Second)
	duration := time.Since(start).Milliseconds()
	status := "success"
	errMsg := ""
	if err != nil {
		status = "error"
		errMsg = err.Error()
	}
	s.db.UpdateInvocation(ctx, inv.ID, status, output, errMsg, duration)
	s.k8s.DeleteJob(ctx, jobName)

	return &InvokeFunctionResponse{
		InvocationId:  inv.ID,
		OutputPayload: output,
		Status:        invocationStatusFromString(status),
		DurationMs:    duration,
		ColdStart:     true,
		ErrorMessage:  errMsg,
	}, nil
}

// HealthCheck returns service health
func (s *PlatformService) HealthCheck(ctx context.Context, _ *emptypb.Empty) (*HealthCheckResponse, error) {
	services := map[string]bool{}
	services["minio"] = s.minio.HealthCheck(ctx) == nil
	services["postgres"] = s.db.HealthCheck(ctx) == nil
	services["kubernetes"] = s.k8s.HealthCheck(ctx) == nil
	healthy := services["minio"] && services["postgres"] && services["kubernetes"]
	return &HealthCheckResponse{Healthy: healthy, Version: version, Services: services}, nil
}

// StreamLogs streams function logs
func (s *PlatformService) StreamLogs(req *StreamLogsRequest, stream PlatformService_StreamLogsServer) error {
	// Simplified: just send a placeholder
	return stream.Send(&LogEntry{
		Timestamp:  timestamppb.Now(),
		Level:      LogLevel_LOG_LEVEL_INFO,
		Message:    "Log streaming connected for function: " + req.FunctionId,
		FunctionId: req.FunctionId,
	})
}

// GetInvocationHistory returns invocation history
func (s *PlatformService) GetInvocationHistory(ctx context.Context, req *GetInvocationHistoryRequest) (*GetInvocationHistoryResponse, error) {
	pageSize := int(req.PageSize)
	if pageSize == 0 {
		pageSize = 20
	}
	invocations, total, err := s.db.GetInvocationHistory(ctx, req.FunctionId, pageSize, 0)
	if err != nil {
		return nil, err
	}
	protoInvocations := make([]*Invocation, len(invocations))
	for i, inv := range invocations {
		protoInvocations[i] = &Invocation{
			Id: inv.ID, FunctionId: inv.FunctionID, Status: invocationStatusFromString(inv.Status),
			InputPayload: inv.InputPayload, OutputPayload: inv.OutputPayload,
			ErrorMessage: inv.ErrorMessage, DurationMs: inv.DurationMS, ColdStart: inv.ColdStart,
			CreatedAt: timestamppb.New(inv.CreatedAt),
		}
	}
	return &GetInvocationHistoryResponse{Invocations: protoInvocations, TotalCount: int32(total)}, nil
}

// UpdateFunction stub
func (s *PlatformService) UpdateFunction(ctx context.Context, req *UpdateFunctionRequest) (*Function, error) {
	return nil, fmt.Errorf("not implemented")
}

// Helper functions
func runtimeToString(r Runtime) string {
	switch r {
	case Runtime_RUNTIME_PYTHON39, Runtime_RUNTIME_PYTHON310, Runtime_RUNTIME_PYTHON311:
		return "python"
	case Runtime_RUNTIME_NODE18, Runtime_RUNTIME_NODE20:
		return "node"
	case Runtime_RUNTIME_GO122:
		return "go"
	}
	return ""
}

func invocationStatusFromString(s string) InvocationStatus {
	switch s {
	case "pending":
		return InvocationStatus_INVOCATION_STATUS_PENDING
	case "running":
		return InvocationStatus_INVOCATION_STATUS_RUNNING
	case "success":
		return InvocationStatus_INVOCATION_STATUS_SUCCESS
	case "error":
		return InvocationStatus_INVOCATION_STATUS_ERROR
	}
	return InvocationStatus_INVOCATION_STATUS_UNSPECIFIED
}

func dbFunctionToProto(f *db.Function) *Function {
	return &Function{
		Id: f.ID, Name: f.Name, Description: f.Description, Handler: f.Handler,
		MemoryMb: int32(f.MemoryMB), TimeoutSeconds: int32(f.TimeoutSeconds),
		Version: int32(f.Version), MinioPath: f.MinIOPath, EnvVars: f.EnvVars,
		CreatedAt: timestamppb.New(f.CreatedAt), UpdatedAt: timestamppb.New(f.UpdatedAt),
	}
}

// Logging interceptors
func LoggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	log.Info().Str("method", info.FullMethod).Dur("duration", time.Since(start)).Err(err).Msg("gRPC call")
	return resp, err
}

func StreamLoggingInterceptor(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	start := time.Now()
	err := handler(srv, ss)
	log.Info().Str("method", info.FullMethod).Dur("duration", time.Since(start)).Err(err).Msg("gRPC stream")
	return err
}
