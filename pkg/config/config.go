package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Config represents the test configuration
type Config struct {
	Duration     int    `json:"duration"`      // Test duration in seconds
	Concurrency  int    `json:"concurrency"`   // Number of concurrent workers
	Rate         int    `json:"rate"`          // Requests per second
	ResourceType string `json:"resource_type"` // Kubernetes resource type to test
	Namespace    string `json:"namespace"`     // Namespace for namespaced resources
	Verbose      bool   `json:"verbose"`       // Verbose output

	// Load test configuration
	LoadTest LoadTestConfig `json:"load_test"`

	// Metrics collection configuration
	Metrics MetricsConfig `json:"metrics"`

	// Results configuration
	Results ResultsConfig `json:"results"`
}

// LoadTestConfig configures the load testing behavior
type LoadTestConfig struct {
	Operations []Operation `json:"operations"` // List of operations to perform
	Warmup     int         `json:"warmup"`     // Warmup duration in seconds
	Cooldown   int         `json:"cooldown"`   // Cooldown duration in seconds
}

// Operation represents a Kubernetes operation to test
type Operation struct {
	Verb     string  `json:"verb"`     // GET, POST, PUT, PATCH, DELETE, LIST
	Resource string  `json:"resource"` // pods, services, configmaps, etc.
	Weight   float64 `json:"weight"`   // Weight for operation distribution (0.0-1.0)
}

// MetricsConfig configures metrics collection
type MetricsConfig struct {
	CollectionInterval time.Duration `json:"collection_interval"` // How often to collect API Server metrics
	EnableEtcdMetrics  bool          `json:"enable_etcd_metrics"` // Whether to collect etcd metrics
	PrometheusURL      string        `json:"prometheus_url"`      // External Prometheus URL (optional)
}

// ResultsConfig configures result output
type ResultsConfig struct {
	OutputDir       string   `json:"output_dir"`       // Directory to save results
	Formats         []string `json:"formats"`          // Output formats: json, csv, html
	RealTimeDisplay bool     `json:"realtime_display"` // Show real-time metrics during test
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		Duration:     60,
		Concurrency:  10,
		Rate:         50,
		ResourceType: "pods",
		Namespace:    "default",
		Verbose:      false,
		LoadTest: LoadTestConfig{
			Operations: []Operation{
				{Verb: "GET", Resource: "pods", Weight: 0.7},
				{Verb: "LIST", Resource: "pods", Weight: 0.2},
				{Verb: "POST", Resource: "configmaps", Weight: 0.1},
			},
			Warmup:   10,
			Cooldown: 5,
		},
		Metrics: MetricsConfig{
			CollectionInterval: 5 * time.Second,
			EnableEtcdMetrics:  true,
			PrometheusURL:      "",
		},
		Results: ResultsConfig{
			OutputDir:       "./results",
			Formats:         []string{"json", "csv", "html"},
			RealTimeDisplay: true,
		},
	}
}

// LoadConfig loads configuration from file or uses CLI parameters
func LoadConfig(configFile string, duration, concurrency, rate int, resourceType, namespace string, verbose bool) (*Config, error) {
	var cfg *Config

	if configFile != "" {
		// Load from file
		loadedCfg, err := LoadFromFile(configFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load config from file: %w", err)
		}
		cfg = loadedCfg
	} else {
		// Use default config
		cfg = DefaultConfig()
	}

	// Override with CLI parameters
	if duration > 0 {
		cfg.Duration = duration
	}
	if concurrency > 0 {
		cfg.Concurrency = concurrency
	}
	if rate > 0 {
		cfg.Rate = rate
	}
	if resourceType != "" {
		cfg.ResourceType = resourceType
	}
	if namespace != "" {
		cfg.Namespace = namespace
	}
	cfg.Verbose = verbose

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// LoadFromFile loads configuration from a JSON file
func LoadFromFile(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

// SaveToFile saves configuration to a JSON file
func (c *Config) SaveToFile(filename string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Duration <= 0 {
		return fmt.Errorf("duration must be positive")
	}
	if c.Concurrency <= 0 {
		return fmt.Errorf("concurrency must be positive")
	}
	if c.Rate <= 0 {
		return fmt.Errorf("rate must be positive")
	}
	if c.ResourceType == "" {
		return fmt.Errorf("resource type cannot be empty")
	}
	if c.Namespace == "" {
		return fmt.Errorf("namespace cannot be empty")
	}

	// Validate operations
	totalWeight := 0.0
	for i, op := range c.LoadTest.Operations {
		if op.Verb == "" {
			return fmt.Errorf("operation %d: verb cannot be empty", i)
		}
		if op.Resource == "" {
			return fmt.Errorf("operation %d: resource cannot be empty", i)
		}
		if op.Weight < 0 || op.Weight > 1 {
			return fmt.Errorf("operation %d: weight must be between 0.0 and 1.0", i)
		}
		totalWeight += op.Weight
	}

	if totalWeight > 1.01 { // Allow small floating point errors
		return fmt.Errorf("total operation weights exceed 1.0")
	}

	// Validate metrics configuration
	if c.Metrics.CollectionInterval <= 0 {
		return fmt.Errorf("metrics collection interval must be positive")
	}

	// Validate results configuration
	if c.Results.OutputDir == "" {
		return fmt.Errorf("output directory cannot be empty")
	}

	validFormats := map[string]bool{"json": true, "csv": true, "html": true}
	for _, format := range c.Results.Formats {
		if !validFormats[format] {
			return fmt.Errorf("invalid output format: %s", format)
		}
	}

	return nil
}

// GetTotalDuration returns the total test duration including warmup and cooldown
func (c *Config) GetTotalDuration() time.Duration {
	total := c.Duration + c.LoadTest.Warmup + c.LoadTest.Cooldown
	return time.Duration(total) * time.Second
}

// GetMainTestDuration returns just the main test duration
func (c *Config) GetMainTestDuration() time.Duration {
	return time.Duration(c.Duration) * time.Second
}

// GetWarmupDuration returns the warmup duration
func (c *Config) GetWarmupDuration() time.Duration {
	return time.Duration(c.LoadTest.Warmup) * time.Second
}

// GetCooldownDuration returns the cooldown duration
func (c *Config) GetCooldownDuration() time.Duration {
	return time.Duration(c.LoadTest.Cooldown) * time.Second
}

// GetPrimaryOperation returns the operation with the highest weight
func (c *Config) GetPrimaryOperation() Operation {
	if len(c.LoadTest.Operations) == 0 {
		return Operation{Verb: "GET", Resource: c.ResourceType, Weight: 1.0}
	}

	primary := c.LoadTest.Operations[0]
	for _, op := range c.LoadTest.Operations {
		if op.Weight > primary.Weight {
			primary = op
		}
	}

	return primary
}