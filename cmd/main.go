package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/jparrill/kastency/pkg/config"
	"github.com/jparrill/kastency/pkg/load"
	"github.com/jparrill/kastency/pkg/metrics"
	"github.com/jparrill/kastency/pkg/results"
)

var (
	configFile   string
	duration     int
	concurrency  int
	rate         int
	resourceType string
	namespace    string
	verbose      bool
)

var rootCmd = &cobra.Command{
	Use:   "kastency",
	Short: "Kastency - Kubernetes API Server latency testing tool",
	Long: `A performance testing tool that generates configurable load against the Kubernetes API Server
and collects both client-side and server-side latency metrics in real-time.`,
	RunE: runLoadTest,
}

func init() {
	rootCmd.Flags().StringVarP(&configFile, "config", "c", "", "Configuration file path")
	rootCmd.Flags().IntVarP(&duration, "duration", "d", 60, "Test duration in seconds")
	rootCmd.Flags().IntVarP(&concurrency, "concurrency", "n", 10, "Number of concurrent workers")
	rootCmd.Flags().IntVarP(&rate, "rate", "r", 50, "Requests per second")
	rootCmd.Flags().StringVarP(&resourceType, "resource", "", "pods", "Kubernetes resource type to test (pods, services, configmaps, etc.)")
	rootCmd.Flags().StringVarP(&namespace, "namespace", "", "default", "Namespace for namespaced resources")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
}

func runLoadTest(cmd *cobra.Command, args []string) error {
	// Load configuration
	cfg, err := config.LoadConfig(configFile, duration, concurrency, rate, resourceType, namespace, verbose)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	if cfg.Verbose {
		fmt.Printf("🚀 Starting Kubernetes API Server performance test\n")
		fmt.Printf("   Duration: %ds, Concurrency: %d, Rate: %d RPS\n", cfg.Duration, cfg.Concurrency, cfg.Rate)
		fmt.Printf("   Resource: %s, Namespace: %s\n", cfg.ResourceType, cfg.Namespace)
	}

	// Initialize metrics collector
	metricsCollector, err := metrics.NewCollector(cfg)
	if err != nil {
		return fmt.Errorf("failed to initialize metrics collector: %w", err)
	}

	// Initialize load generator
	loadGenerator, err := load.NewGenerator(cfg, metricsCollector)
	if err != nil {
		return fmt.Errorf("failed to initialize load generator: %w", err)
	}

	// Run the test
	testResults, err := loadGenerator.RunTest()
	if err != nil {
		return fmt.Errorf("test failed: %w", err)
	}

	// Export results
	exporter := results.NewExporter(cfg)
	if err := exporter.Export(testResults); err != nil {
		return fmt.Errorf("failed to export results: %w", err)
	}

	fmt.Printf("✅ Test completed. Results exported to: %s\n", exporter.GetOutputPath())

	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}