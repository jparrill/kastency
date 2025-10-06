package load

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jparrill/kastency/pkg/config"
	"github.com/jparrill/kastency/pkg/metrics"
	"github.com/jparrill/kastency/pkg/results"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// Generator generates configurable load against the Kubernetes API Server
type Generator struct {
	config           *config.Config
	clientset        kubernetes.Interface
	restConfig       *rest.Config
	metricsCollector *metrics.Collector

	// Results tracking
	testResults      *results.TestResults
	clientMetrics    []results.ClientMetric
	serverMetrics    []*metrics.APIServerMetrics
	mu               sync.RWMutex
}

// NewGenerator creates a new load generator
func NewGenerator(cfg *config.Config, collector *metrics.Collector) (*Generator, error) {
	// Load Kubernetes configuration (respects KUBECONFIG env var)
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	configOverrides := &clientcmd.ConfigOverrides{}
	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, configOverrides)
	restConfig, err := kubeConfig.ClientConfig()
	if err != nil {
		// Try in-cluster config
		restConfig, err = rest.InClusterConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to load kubernetes config: %w", err)
		}
	}

	// Create clientset
	clientset, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes clientset: %w", err)
	}

	return &Generator{
		config:           cfg,
		clientset:        clientset,
		restConfig:       restConfig,
		metricsCollector: collector,
		testResults:      results.NewTestResults(cfg),
		clientMetrics:    make([]results.ClientMetric, 0),
		serverMetrics:    make([]*metrics.APIServerMetrics, 0),
	}, nil
}

// RunTest executes the complete load test
func (g *Generator) RunTest() (*results.TestResults, error) {
	ctx, cancel := context.WithTimeout(context.Background(), g.config.GetTotalDuration())
	defer cancel()

	if g.config.Verbose {
		fmt.Printf("🚀 Starting load test (total duration: %v)\n", g.config.GetTotalDuration())
	}

	// Start metrics collection
	metricsChannel := make(chan *metrics.APIServerMetrics, 100)
	go g.metricsCollector.StartContinuousCollection(
		ctx,
		g.config.Metrics.CollectionInterval,
		g.config.GetPrimaryOperation().Verb,
		g.config.GetPrimaryOperation().Resource,
		metricsChannel,
	)

	// Goroutine to collect server metrics
	go g.collectServerMetrics(ctx, metricsChannel)

	// Phase 1: Warmup
	if g.config.LoadTest.Warmup > 0 {
		if g.config.Verbose {
			fmt.Printf("🔥 Warmup phase (%ds)\n", g.config.LoadTest.Warmup)
		}
		warmupCtx, warmupCancel := context.WithTimeout(ctx, g.config.GetWarmupDuration())
		if err := g.runLoadPhase(warmupCtx, "warmup"); err != nil {
			warmupCancel()
			return nil, fmt.Errorf("warmup phase failed: %w", err)
		}
		warmupCancel()
	}

	// Phase 2: Main test
	if g.config.Verbose {
		fmt.Printf("⚡ Main test phase (%ds)\n", g.config.Duration)
	}
	testCtx, testCancel := context.WithTimeout(ctx, g.config.GetMainTestDuration())
	if err := g.runLoadPhase(testCtx, "main"); err != nil {
		testCancel()
		return nil, fmt.Errorf("main test phase failed: %w", err)
	}
	testCancel()

	// Phase 3: Cooldown
	if g.config.LoadTest.Cooldown > 0 {
		if g.config.Verbose {
			fmt.Printf("🧊 Cooldown phase (%ds)\n", g.config.LoadTest.Cooldown)
		}
		cooldownCtx, cooldownCancel := context.WithTimeout(ctx, g.config.GetCooldownDuration())
		if err := g.runCooldown(cooldownCtx); err != nil {
			cooldownCancel()
			return nil, fmt.Errorf("cooldown phase failed: %w", err)
		}
		cooldownCancel()
	}

	// Finalize results
	g.finalizeResults()

	if g.config.Verbose {
		fmt.Printf("✅ Load test completed\n")
		g.printSummary()
	}

	return g.testResults, nil
}

// runLoadPhase executes a load generation phase
func (g *Generator) runLoadPhase(ctx context.Context, phase string) error {
	// Create worker pool
	workerCount := g.config.Concurrency
	workChan := make(chan config.Operation, workerCount*2)
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go g.worker(ctx, &wg, workChan, phase)
	}

	// Calculate rate per worker
	ratePerWorker := g.config.Rate / workerCount
	if ratePerWorker == 0 {
		ratePerWorker = 1
	}

	// Generate work according to operation weights
	go g.generateWork(ctx, workChan, ratePerWorker)

	// Wait for workers to complete
	wg.Wait()
	close(workChan)

	return nil
}

// generateWork generates work items based on operation weights and rate
func (g *Generator) generateWork(ctx context.Context, workChan chan<- config.Operation, ratePerWorker int) {
	ticker := time.NewTicker(time.Second / time.Duration(ratePerWorker))
	defer ticker.Stop()

	opIndex := 0
	operations := g.expandOperationsByWeight()

	for {
		select {
		case <-ticker.C:
			if len(operations) > 0 {
				op := operations[opIndex%len(operations)]
				select {
				case workChan <- op:
					opIndex++
				case <-ctx.Done():
					return
				}
			}
		case <-ctx.Done():
			return
		}
	}
}

// expandOperationsByWeight creates a weighted list of operations
func (g *Generator) expandOperationsByWeight() []config.Operation {
	var operations []config.Operation

	for _, op := range g.config.LoadTest.Operations {
		count := int(op.Weight * 100) // Convert weight to count (0.7 -> 70 operations)
		for i := 0; i < count; i++ {
			operations = append(operations, op)
		}
	}

	// If no operations due to low weights, add at least one
	if len(operations) == 0 && len(g.config.LoadTest.Operations) > 0 {
		operations = append(operations, g.config.LoadTest.Operations[0])
	}

	return operations
}

// worker executes operations
func (g *Generator) worker(ctx context.Context, wg *sync.WaitGroup, workChan <-chan config.Operation, phase string) {
	defer wg.Done()

	for {
		select {
		case op, ok := <-workChan:
			if !ok {
				return
			}
			g.executeOperation(ctx, op, phase)
		case <-ctx.Done():
			return
		}
	}
}

// executeOperation executes a single Kubernetes operation
func (g *Generator) executeOperation(ctx context.Context, op config.Operation, phase string) {
	start := time.Now()
	var err error
	var statusCode int = 200

	// Execute the operation based on verb and resource
	switch op.Verb {
	case "GET":
		err = g.executeGet(ctx, op.Resource)
	case "LIST":
		err = g.executeList(ctx, op.Resource)
	case "POST", "CREATE":
		err = g.executeCreate(ctx, op.Resource)
	case "PUT", "UPDATE":
		err = g.executeUpdate(ctx, op.Resource)
	case "PATCH":
		err = g.executePatch(ctx, op.Resource)
	case "DELETE":
		err = g.executeDelete(ctx, op.Resource)
	default:
		err = fmt.Errorf("unsupported operation: %s", op.Verb)
	}

	duration := time.Since(start)

	// Determine status code and success based on performance testing criteria
	statusCode, success := g.determineStatusAndSuccess(err)

	// Record client metric
	metric := results.ClientMetric{
		Timestamp:    start,
		Operation:    op.Verb,
		Resource:     op.Resource,
		Namespace:    g.config.Namespace,
		Latency:      duration,
		Success:      success,
		StatusCode:   statusCode,
	}

	if err != nil {
		metric.ErrorMessage = err.Error()
	}

	g.mu.Lock()
	g.clientMetrics = append(g.clientMetrics, metric)
	g.mu.Unlock()

	// Real-time display
	if g.config.Results.RealTimeDisplay && g.config.Verbose {
		status := "✅"
		if !success {
			status = "❌"
		}
		fmt.Printf("%s %s %s/%s - %v\n", status, op.Verb, op.Resource, g.config.Namespace, duration.Round(time.Millisecond))
	}
}

// determineStatusAndSuccess extracts HTTP status code and determines success for performance testing
func (g *Generator) determineStatusAndSuccess(err error) (statusCode int, success bool) {
	if err == nil {
		// No error means successful HTTP response (likely 200)
		return 200, true
	}

	// Check if it's a Kubernetes API error that contains HTTP status info
	if statusErr, ok := err.(*errors.StatusError); ok {
		code := int(statusErr.ErrStatus.Code)

		// In performance testing, any valid HTTP response is considered "successful"
		// Only server errors (5xx) and connection issues should be failures
		switch {
		case code >= 200 && code < 500:
			// 2xx, 3xx, 4xx are successful responses from performance perspective
			// This includes 404 "not found" which is a valid server response
			return code, true
		case code >= 500:
			// 5xx are server errors - these are true failures
			return code, false
		default:
			// Unknown status code, treat as server error
			return code, false
		}
	}

	// Check for specific Kubernetes error types
	if errors.IsNotFound(err) {
		if g.config.Verbose {
			fmt.Printf("Debug: NotFound error detected (should be success)\n")
		}
		return 404, true
	}

	if errors.IsAlreadyExists(err) {
		return 409, true
	}

	if errors.IsForbidden(err) {
		return 403, true
	}

	if errors.IsUnauthorized(err) {
		return 401, true
	}

	// If we can't extract status code, it's likely a connection/timeout error
	// These are true failures in performance testing
	if g.config.Verbose {
		fmt.Printf("Debug: Unknown error type, treating as failure\n")
	}
	return 500, false
}

// Kubernetes operation implementations
func (g *Generator) executeGet(ctx context.Context, resource string) error {
	switch resource {
	case "pods":
		_, err := g.clientset.CoreV1().Pods(g.config.Namespace).Get(ctx, "nonexistent-pod", metav1.GetOptions{})
		return err
	case "services":
		_, err := g.clientset.CoreV1().Services(g.config.Namespace).Get(ctx, "nonexistent-service", metav1.GetOptions{})
		return err
	case "configmaps":
		_, err := g.clientset.CoreV1().ConfigMaps(g.config.Namespace).Get(ctx, "nonexistent-configmap", metav1.GetOptions{})
		return err
	default:
		return fmt.Errorf("unsupported resource for GET: %s", resource)
	}
}

func (g *Generator) executeList(ctx context.Context, resource string) error {
	switch resource {
	case "pods":
		_, err := g.clientset.CoreV1().Pods(g.config.Namespace).List(ctx, metav1.ListOptions{Limit: 10})
		return err
	case "services":
		_, err := g.clientset.CoreV1().Services(g.config.Namespace).List(ctx, metav1.ListOptions{Limit: 10})
		return err
	case "configmaps":
		_, err := g.clientset.CoreV1().ConfigMaps(g.config.Namespace).List(ctx, metav1.ListOptions{Limit: 10})
		return err
	default:
		return fmt.Errorf("unsupported resource for LIST: %s", resource)
	}
}

func (g *Generator) executeCreate(ctx context.Context, resource string) error {
	switch resource {
	case "configmaps":
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				GenerateName: "test-cm-",
				Namespace:    g.config.Namespace,
			},
			Data: map[string]string{
				"test-key": fmt.Sprintf("test-value-%d", time.Now().Unix()),
			},
		}
		created, err := g.clientset.CoreV1().ConfigMaps(g.config.Namespace).Create(ctx, cm, metav1.CreateOptions{})
		if err == nil && created != nil {
			// Clean up immediately to avoid cluttering
			go func() {
				time.Sleep(1 * time.Second)
				g.clientset.CoreV1().ConfigMaps(g.config.Namespace).Delete(context.Background(), created.Name, metav1.DeleteOptions{})
			}()
		}
		return err
	default:
		return fmt.Errorf("unsupported resource for CREATE: %s", resource)
	}
}

func (g *Generator) executeUpdate(ctx context.Context, resource string) error {
	// For UPDATE operations, we would first get an existing resource, modify it, and update it
	// This is a simplified implementation
	return fmt.Errorf("UPDATE operations not implemented yet")
}

func (g *Generator) executePatch(ctx context.Context, resource string) error {
	// For PATCH operations, we would patch an existing resource
	// This is a simplified implementation
	return fmt.Errorf("PATCH operations not implemented yet")
}

func (g *Generator) executeDelete(ctx context.Context, resource string) error {
	// For DELETE operations, we would delete an existing resource
	// This is a simplified implementation that attempts to delete a non-existent resource
	switch resource {
	case "configmaps":
		err := g.clientset.CoreV1().ConfigMaps(g.config.Namespace).Delete(ctx, "nonexistent-configmap", metav1.DeleteOptions{})
		return err
	default:
		return fmt.Errorf("unsupported resource for DELETE: %s", resource)
	}
}

// runCooldown performs cooldown operations (lighter load)
func (g *Generator) runCooldown(ctx context.Context) error {
	// During cooldown, we just wait while continuing to collect metrics
	select {
	case <-ctx.Done():
		return nil
	case <-time.After(g.config.GetCooldownDuration()):
		return nil
	}
}

// collectServerMetrics collects server-side metrics
func (g *Generator) collectServerMetrics(ctx context.Context, metricsChannel <-chan *metrics.APIServerMetrics) {
	for {
		select {
		case metric := <-metricsChannel:
			if metric != nil {
				g.mu.Lock()
				g.serverMetrics = append(g.serverMetrics, metric)
				g.mu.Unlock()
			}
		case <-ctx.Done():
			return
		}
	}
}

// finalizeResults processes all collected metrics and builds final results
func (g *Generator) finalizeResults() {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Process client metrics
	g.testResults.ClientMetrics = g.clientMetrics
	g.testResults.ServerMetrics = g.serverMetrics

	// Calculate summary statistics
	g.testResults.CalculateStatistics()
}

// printSummary prints a summary of test results
func (g *Generator) printSummary() {
	g.mu.RLock()
	defer g.mu.RUnlock()

	fmt.Printf("\n📊 Test Summary:\n")
	fmt.Printf("   Total Requests: %d\n", len(g.clientMetrics))

	// Calculate success rate
	successful := 0
	for _, metric := range g.clientMetrics {
		if metric.Success {
			successful++
		}
	}

	successRate := float64(successful) / float64(len(g.clientMetrics)) * 100
	fmt.Printf("   Success Rate: %.2f%%\n", successRate)

	// Calculate average latency
	var totalLatency time.Duration
	for _, metric := range g.clientMetrics {
		totalLatency += metric.Latency
	}

	if len(g.clientMetrics) > 0 {
		avgLatency := totalLatency / time.Duration(len(g.clientMetrics))
		fmt.Printf("   Average Latency: %v\n", avgLatency.Round(time.Millisecond))
	}

	fmt.Printf("   Server Metrics Collected: %d samples\n", len(g.serverMetrics))
}