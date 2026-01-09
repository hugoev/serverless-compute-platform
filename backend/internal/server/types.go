// Generated proto types placeholder - run `make proto` to generate actual types
package server

import (
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Placeholder types until proto generation
type Runtime int32

const (
	Runtime_RUNTIME_UNSPECIFIED Runtime = 0
	Runtime_RUNTIME_PYTHON39    Runtime = 1
	Runtime_RUNTIME_PYTHON310   Runtime = 2
	Runtime_RUNTIME_PYTHON311   Runtime = 3
	Runtime_RUNTIME_NODE18      Runtime = 10
	Runtime_RUNTIME_NODE20      Runtime = 11
	Runtime_RUNTIME_GO122       Runtime = 20
)

type FunctionStatus int32
type InvocationStatus int32

const (
	InvocationStatus_INVOCATION_STATUS_UNSPECIFIED InvocationStatus = 0
	InvocationStatus_INVOCATION_STATUS_PENDING     InvocationStatus = 1
	InvocationStatus_INVOCATION_STATUS_RUNNING     InvocationStatus = 2
	InvocationStatus_INVOCATION_STATUS_SUCCESS     InvocationStatus = 3
	InvocationStatus_INVOCATION_STATUS_ERROR       InvocationStatus = 4
)

type LogLevel int32

const (
	LogLevel_LOG_LEVEL_UNSPECIFIED LogLevel = 0
	LogLevel_LOG_LEVEL_INFO        LogLevel = 2
)

type Function struct {
	Id, Name, Description, Handler, MinioPath string
	Runtime                                   Runtime
	MemoryMb, TimeoutSeconds, Version         int32
	Status                                    FunctionStatus
	EnvVars                                   map[string]string
	CreatedAt, UpdatedAt                      *timestamppb.Timestamp
}

type CreateFunctionRequest struct {
	Name, Description, Handler string
	Runtime                    Runtime
	MemoryMb, TimeoutSeconds   int32
	EnvVars                    map[string]string
}

type CreateFunctionResponse struct{ Function *Function }
type GetFunctionRequest struct {
	Identifier isGetFunctionRequest_Identifier
}
type isGetFunctionRequest_Identifier interface{ isGetFunctionRequest_Identifier() }
type GetFunctionRequest_Id struct{ Id string }
type GetFunctionRequest_Name struct{ Name string }

func (*GetFunctionRequest_Id) isGetFunctionRequest_Identifier()   {}
func (*GetFunctionRequest_Name) isGetFunctionRequest_Identifier() {}

type ListFunctionsRequest struct {
	PageSize      int32
	PageToken     string
	RuntimeFilter Runtime
}
type ListFunctionsResponse struct {
	Functions     []*Function
	NextPageToken string
	TotalCount    int32
}
type UpdateFunctionRequest struct{ Id string }
type DeleteFunctionRequest struct{ Id string }
type DeployFunctionRequest struct {
	FunctionId string
	CodeZip    []byte
}
type DeployFunctionResponse struct {
	Function     *Function
	DeploymentId string
	NewVersion   int32
}
type InvokeFunctionRequest struct {
	FunctionId, InputPayload string
	Async                    bool
}
type InvokeFunctionResponse struct {
	InvocationId, OutputPayload, ErrorMessage string
	Status                                    InvocationStatus
	DurationMs                                int64
	ColdStart                                 bool
}
type StreamLogsRequest struct {
	FunctionId string
	Follow     bool
	TailLines  int32
}
type LogEntry struct {
	Timestamp                         *timestamppb.Timestamp
	Level                             LogLevel
	Message, InvocationId, FunctionId string
}
type GetInvocationHistoryRequest struct {
	FunctionId, PageToken string
	PageSize              int32
}
type Invocation struct {
	Id, FunctionId, InputPayload, OutputPayload, ErrorMessage string
	Status                                                    InvocationStatus
	DurationMs                                                int64
	ColdStart                                                 bool
	CreatedAt                                                 *timestamppb.Timestamp
}
type GetInvocationHistoryResponse struct {
	Invocations   []*Invocation
	NextPageToken string
	TotalCount    int32
}
type HealthCheckResponse struct {
	Healthy  bool
	Version  string
	Services map[string]bool
}

type UnimplementedPlatformServiceServer struct{}
type PlatformService_StreamLogsServer interface {
	Send(*LogEntry) error
	grpc.ServerStream
}

func RegisterPlatformServiceServer(s *grpc.Server, srv *PlatformService) {
	// Registration placeholder
}
