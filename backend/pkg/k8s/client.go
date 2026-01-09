// =============================================================================
// Serverless Compute Platform (SCP) - Kubernetes Client
// =============================================================================
package k8s

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/scp/backend/internal/config"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// Client wraps the Kubernetes client for function execution
type Client struct {
	clientset *kubernetes.Clientset
	namespace string
	config    *config.KubernetesConfig
}

// NewClient creates a new Kubernetes client
func NewClient(cfg *config.KubernetesConfig) (*Client, error) {
	var k8sConfig *rest.Config
	var err error

	if cfg.InCluster {
		k8sConfig, err = rest.InClusterConfig()
	} else {
		k8sConfig, err = clientcmd.BuildConfigFromFlags("", cfg.KubeconfigPath)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to build k8s config: %w", err)
	}

	clientset, err := kubernetes.NewForConfig(k8sConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create k8s clientset: %w", err)
	}

	return &Client{
		clientset: clientset,
		namespace: cfg.Namespace,
		config:    cfg,
	}, nil
}

// ExecutionConfig holds configuration for function execution
type ExecutionConfig struct {
	FunctionID     string
	FunctionName   string
	Runtime        string
	Image          string
	CodePath       string
	Handler        string
	InputPayload   string
	MemoryMB       int
	TimeoutSeconds int
	EnvVars        map[string]string
}

// CreateFunctionJob creates a Kubernetes Job to execute a function
func (c *Client) CreateFunctionJob(ctx context.Context, cfg *ExecutionConfig) (string, error) {
	jobName := fmt.Sprintf("fn-%s-%d", cfg.FunctionID[:8], time.Now().UnixMilli())

	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      jobName,
			Namespace: c.namespace,
			Labels: map[string]string{
				"app.kubernetes.io/name":      "scp-function",
				"app.kubernetes.io/component": "runner",
				"scp.io/function-id":          cfg.FunctionID,
				"scp.io/function-name":        cfg.FunctionName,
			},
		},
		Spec: batchv1.JobSpec{
			TTLSecondsAfterFinished: int32Ptr(300),
			BackoffLimit:            int32Ptr(0),
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"app.kubernetes.io/name": "scp-function",
						"scp.io/function-id":     cfg.FunctionID,
					},
				},
				Spec: corev1.PodSpec{
					RestartPolicy: corev1.RestartPolicyNever,
					Containers: []corev1.Container{
						{
							Name:  "runner",
							Image: cfg.Image,
							Env: []corev1.EnvVar{
								{Name: "SCP_FUNCTION_ID", Value: cfg.FunctionID},
								{Name: "SCP_CODE_PATH", Value: cfg.CodePath},
								{Name: "SCP_HANDLER", Value: cfg.Handler},
								{Name: "SCP_INPUT_PAYLOAD", Value: cfg.InputPayload},
							},
						},
					},
				},
			},
		},
	}

	created, err := c.clientset.BatchV1().Jobs(c.namespace).Create(ctx, job, metav1.CreateOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to create job: %w", err)
	}

	log.Info().Str("job", created.Name).Str("function", cfg.FunctionID).Msg("Created function job")
	return created.Name, nil
}

// WaitForJobCompletion waits for a job to complete
func (c *Client) WaitForJobCompletion(ctx context.Context, jobName string, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		job, err := c.clientset.BatchV1().Jobs(c.namespace).Get(ctx, jobName, metav1.GetOptions{})
		if err != nil {
			return "", fmt.Errorf("failed to get job: %w", err)
		}

		if job.Status.Succeeded > 0 {
			logs, _ := c.GetPodLogs(ctx, jobName)
			return logs, nil
		}
		if job.Status.Failed > 0 {
			logs, _ := c.GetPodLogs(ctx, jobName)
			return logs, fmt.Errorf("job failed")
		}
		time.Sleep(100 * time.Millisecond)
	}
	return "", fmt.Errorf("job timed out")
}

// GetPodLogs gets logs from a job's pod
func (c *Client) GetPodLogs(ctx context.Context, jobName string) (string, error) {
	pods, err := c.clientset.CoreV1().Pods(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("job-name=%s", jobName),
	})
	if err != nil || len(pods.Items) == 0 {
		return "", fmt.Errorf("no pods found for job")
	}

	req := c.clientset.CoreV1().Pods(c.namespace).GetLogs(pods.Items[0].Name, &corev1.PodLogOptions{})
	result, err := req.Do(ctx).Raw()
	if err != nil {
		return "", err
	}
	return string(result), nil
}

// DeleteJob deletes a completed job
func (c *Client) DeleteJob(ctx context.Context, jobName string) error {
	propagation := metav1.DeletePropagationBackground
	return c.clientset.BatchV1().Jobs(c.namespace).Delete(ctx, jobName, metav1.DeleteOptions{
		PropagationPolicy: &propagation,
	})
}

// HealthCheck verifies Kubernetes connectivity
func (c *Client) HealthCheck(ctx context.Context) error {
	_, err := c.clientset.CoreV1().Namespaces().Get(ctx, c.namespace, metav1.GetOptions{})
	return err
}

func int32Ptr(i int32) *int32 { return &i }
