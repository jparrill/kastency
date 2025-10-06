package metrics

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jparrill/kastency/pkg/config"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// APIServerMetrics represents internal API Server metrics
type APIServerMetrics struct {
	Timestamp       time.Time     `json:"timestamp"`
	LatencyP50      time.Duration `json:"latency_p50"`
	LatencyP95      time.Duration `json:"latency_p95"`
	LatencyP99      time.Duration `json:"latency_p99"`
	RequestRate     float64       `json:"request_rate"`
	ErrorRate       float64       `json:"error_rate"`
	InflightRequests int           `json:"inflight_requests"`
	EtcdLatency     time.Duration `json:"etcd_latency"`
}

// Collector collects internal Kubernetes API Server metrics
type Collector struct {
	config     *rest.Config
	httpClient *http.Client
	metricsURL string
	verbose    bool
}

// NewCollector creates a new metrics collector
func NewCollector(cfg *config.Config) (*Collector, error) {
	// Load Kubernetes configuration (respects KUBECONFIG env var)
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	configOverrides := &clientcmd.ConfigOverrides{}
	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, configOverrides)
	config, err := kubeConfig.ClientConfig()
	if err != nil {
		// If no kubeconfig available, try in-cluster config
		config, err = rest.InClusterConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to load kubernetes config: %w", err)
		}
	}

	// Create HTTP client with authentication
	httpClient, err := rest.HTTPClientFor(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP client: %w", err)
	}

	// Build metrics URL
	metricsURL := strings.TrimSuffix(config.Host, "/") + "/metrics"

	return &Collector{
		config:     config,
		httpClient: httpClient,
		metricsURL: metricsURL,
		verbose:    cfg.Verbose,
	}, nil
}

// CollectMetrics retrieves current API Server metrics
func (c *Collector) CollectMetrics(verb, resource string) (*APIServerMetrics, error) {
	// Make request to API Server /metrics endpoint
	req, err := http.NewRequest("GET", c.metricsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create metrics request: %w", err)
	}

	// Add authentication headers
	if c.config.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.BearerToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch metrics: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("metrics endpoint returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read metrics response: %w", err)
	}

	// Parse Prometheus metrics
	metrics, err := c.parsePrometheusMetrics(string(body), verb, resource)
	if err != nil {
		return nil, fmt.Errorf("failed to parse metrics: %w", err)
	}

	metrics.Timestamp = time.Now()
	return metrics, nil
}

// parsePrometheusMetrics parses Prometheus metrics format
func (c *Collector) parsePrometheusMetrics(metricsText, verb, resource string) (*APIServerMetrics, error) {
	metrics := &APIServerMetrics{}

	// Parse request latency (histogram)
	latencyBuckets := c.extractHistogramBuckets(metricsText, "apiserver_request_duration_seconds", verb, resource)
	if len(latencyBuckets) > 0 {
		metrics.LatencyP50 = c.calculatePercentile(latencyBuckets, 0.50)
		metrics.LatencyP95 = c.calculatePercentile(latencyBuckets, 0.95)
		metrics.LatencyP99 = c.calculatePercentile(latencyBuckets, 0.99)
	}

	// Parse request rate
	metrics.RequestRate = c.extractCounter(metricsText, "apiserver_request_total", verb, resource)

	// Parse error rate
	errorCount := c.extractCounterWithFilter(metricsText, "apiserver_request_total", verb, resource, `code!~"2.."`)
	totalCount := c.extractCounter(metricsText, "apiserver_request_total", verb, resource)
	if totalCount > 0 {
		metrics.ErrorRate = (errorCount / totalCount) * 100
	}

	// Parse in-flight requests
	metrics.InflightRequests = int(c.extractGauge(metricsText, "apiserver_current_inflight_requests"))

	// Parse etcd latency - focus on get operations for consistency with our load test
	etcdBuckets := c.extractHistogramBuckets(metricsText, "etcd_request_duration_seconds", "get", "")
	if len(etcdBuckets) == 0 {
		// Fallback to any etcd operation if no get operations found
		etcdBuckets = c.extractHistogramBuckets(metricsText, "etcd_request_duration_seconds", "", "")
		// But limit the buckets to avoid mixing too many different operations
		if len(etcdBuckets) > 50 {
			etcdBuckets = etcdBuckets[:24] // Take first 24 buckets only
		}
	}
	if len(etcdBuckets) > 0 {
		metrics.EtcdLatency = c.calculatePercentile(etcdBuckets, 0.95)
	}

	return metrics, nil
}

// HistogramBucket represents a Prometheus histogram bucket
type HistogramBucket struct {
	UpperBound float64
	Count      float64
}

// extractHistogramBuckets extracts histogram buckets for a specific metric
func (c *Collector) extractHistogramBuckets(metricsText, metricName, verb, resource string) []HistogramBucket {
	var buckets []HistogramBucket

	lines := strings.Split(metricsText, "\n")
	bucketMetric := metricName + "_bucket"

	for _, line := range lines {
		if !strings.HasPrefix(line, bucketMetric+"{") {
			continue
		}

		// Check if this line contains the required labels
		if verb != "" && !strings.Contains(line, fmt.Sprintf(`verb="%s"`, verb)) {
			continue
		}
		if resource != "" && !strings.Contains(line, fmt.Sprintf(`resource="%s"`, resource)) {
			continue
		}

		// Extract le and value using regex
		lePattern := regexp.MustCompile(`le="([^"]+)"`)
		valuePattern := regexp.MustCompile(`\} ([0-9.]+)$`)

		leMatch := lePattern.FindStringSubmatch(line)
		valueMatch := valuePattern.FindStringSubmatch(line)

		if len(leMatch) >= 2 && len(valueMatch) >= 2 {
			upperBound, err := strconv.ParseFloat(leMatch[1], 64)
			if err != nil {
				continue
			}
			count, err := strconv.ParseFloat(valueMatch[1], 64)
			if err != nil {
				continue
			}

			buckets = append(buckets, HistogramBucket{
				UpperBound: upperBound,
				Count:      count,
			})
		}
	}

	return buckets
}

// calculatePercentile calculates a percentile from a histogram
func (c *Collector) calculatePercentile(buckets []HistogramBucket, percentile float64) time.Duration {
	if len(buckets) == 0 {
		return 0
	}

	// Get total observations from last bucket (+Inf)
	totalCount := buckets[len(buckets)-1].Count
	targetCount := totalCount * percentile

	// Find bucket containing the percentile
	for i, bucket := range buckets {
		if bucket.Count >= targetCount {
			// Linear interpolation within bucket
			if i == 0 {
				// For first bucket, interpolate between 0 and upper bound
				ratio := targetCount / bucket.Count
				interpolated := ratio * bucket.UpperBound
				return time.Duration(interpolated * float64(time.Second))
			}

			prevBucket := buckets[i-1]
			ratio := (targetCount - prevBucket.Count) / (bucket.Count - prevBucket.Count)

			var lowerBound float64
			if i > 0 {
				lowerBound = prevBucket.UpperBound
			}

			interpolated := lowerBound + ratio*(bucket.UpperBound-lowerBound)
			return time.Duration(interpolated * float64(time.Second))
		}
	}

	// If we didn't find the percentile, return the last value
	return time.Duration(buckets[len(buckets)-1].UpperBound * float64(time.Second))
}

// extractCounter extracts the value of a Prometheus counter
func (c *Collector) extractCounter(metricsText, metricName, verb, resource string) float64 {
	lines := strings.Split(metricsText, "\n")
	var total float64

	for _, line := range lines {
		if !strings.HasPrefix(line, metricName+"{") {
			continue
		}

		// Check if this line contains the required labels
		if verb != "" && !strings.Contains(line, fmt.Sprintf(`verb="%s"`, verb)) {
			continue
		}
		if resource != "" && !strings.Contains(line, fmt.Sprintf(`resource="%s"`, resource)) {
			continue
		}

		// Extract value using regex
		valuePattern := regexp.MustCompile(`\} ([0-9.]+)$`)
		valueMatch := valuePattern.FindStringSubmatch(line)

		if len(valueMatch) >= 2 {
			value, err := strconv.ParseFloat(valueMatch[1], 64)
			if err == nil {
				total += value
			}
		}
	}

	return total
}

// extractCounterWithFilter extracts counters with additional filter (for error rates)
func (c *Collector) extractCounterWithFilter(metricsText, metricName, verb, resource, filter string) float64 {
	// Simplified implementation - in production you'd use PromQL or Prometheus client
	lines := strings.Split(metricsText, "\n")
	var total float64

	for _, line := range lines {
		if strings.Contains(line, metricName) &&
		   strings.Contains(line, fmt.Sprintf(`verb="%s"`, verb)) &&
		   strings.Contains(line, fmt.Sprintf(`resource="%s"`, resource)) &&
		   (strings.Contains(line, `code="4`) || strings.Contains(line, `code="5`)) {

			parts := strings.Fields(line)
			if len(parts) >= 2 {
				value, err := strconv.ParseFloat(parts[len(parts)-1], 64)
				if err == nil {
					total += value
				}
			}
		}
	}

	return total
}

// extractGauge extracts the value of a Prometheus gauge
func (c *Collector) extractGauge(metricsText, metricName string) float64 {
	pattern := fmt.Sprintf(`%s\{[^}]*\} ([0-9.]+)`, metricName)
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(metricsText)

	if len(matches) >= 2 {
		value, err := strconv.ParseFloat(matches[1], 64)
		if err == nil {
			return value
		}
	}

	return 0
}

// StartContinuousCollection starts continuous metrics collection
func (c *Collector) StartContinuousCollection(ctx context.Context, interval time.Duration, verb, resource string, ch chan<- *APIServerMetrics) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			metrics, err := c.CollectMetrics(verb, resource)
			if err != nil {
				// Always log the first few errors, then only in verbose mode
				if c.verbose {
					fmt.Printf("Warning: failed to collect server metrics: %v\n", err)
				}
				continue
			}

			select {
			case ch <- metrics:
			case <-ctx.Done():
				return
			}

		case <-ctx.Done():
			return
		}
	}
}