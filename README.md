# 🚀 Kastency - Kubernetes API Server Latency Testing Tool

A comprehensive performance testing tool that generates configurable load against the Kubernetes API Server and collects both client-side and server-side latency metrics in real-time.

![Performance Dashboard](https://img.shields.io/badge/Dashboard-Interactive-blue?style=for-the-badge&logo=chartdotjs)
![Kubernetes](https://img.shields.io/badge/Kubernetes-Tested-326CE5?style=for-the-badge&logo=kubernetes)
![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)

## ✨ Features

### 🎯 **Dual-Perspective Monitoring**
- **Client-side metrics**: Your perspective of API response times, success rates, and throughput
- **Server-side metrics**: Internal API Server performance (P50/P95/P99 latencies, etcd performance)

### 📊 **Interactive Dashboard**
- **Real-time HTML reports** with Chart.js visualizations
- **Latency timeline** with time-series analysis
- **Success rate tracking** over time
- **Throughput analysis** and distribution charts
- **Client vs Server comparison** for correlation analysis

### ⚙️ **Flexible Configuration**
- **Command-line interface** with Cobra for quick tests
- **JSON configuration files** for complex scenarios
- **Production-ready presets**: Low, Medium, High impact configurations
- **Multiple export formats**: JSON, CSV, HTML

### 🔧 **Smart Performance Testing**
- **Proper success criteria**: HTTP 404 = success (server responded correctly)
- **Configurable operations**: GET, LIST, POST, PUT, PATCH, DELETE
- **Weighted operation mixing** for realistic load patterns
- **Rate limiting** and concurrent worker management

## 🚀 Quick Start

### Installation

#### Option 1: Download Release Binary
```bash
# Download from GitHub releases
curl -LO https://github.com/jparrill/kastency/releases/latest/download/kastency_Linux_x86_64.tar.gz
tar -xzf kastency_Linux_x86_64.tar.gz
sudo mv kastency /usr/local/bin/

# Or for macOS
curl -LO https://github.com/jparrill/kastency/releases/latest/download/kastency_Darwin_arm64.tar.gz
tar -xzf kastency_Darwin_arm64.tar.gz
sudo mv kastency /usr/local/bin/
```

#### Option 2: Build from Source
```bash
git clone https://github.com/jparrill/kastency.git
cd kastency
make build
```

### Prerequisites

- Access to a Kubernetes cluster
- Valid kubeconfig file (`KUBECONFIG` env var or `--kubeconfig` flag)
- Sufficient RBAC permissions for the target namespace

### Basic Usage

```bash
# Simple performance test (60s, 10 workers, 50 RPS)
kastency --duration 60 --concurrency 10 --rate 50 --verbose

# Test specific resource and namespace
kastency --duration 30 --resource pods --namespace kube-system --rate 20

# Use configuration file
kastency -c configs/production-low.json
```

### Production Testing

For production environments, use our pre-configured test profiles:

```bash
# Low-impact baseline test (safe for daily monitoring)
make demo-low

# Medium-impact capacity test (weekly validation)
make demo-medium

# High-impact stress test (quarterly capacity planning)
make demo-high  # ⚠️ Use with caution!
```

📖 **[See Production Configuration Guide](configs/PRODUCTION-CONFIGS.md)** for detailed usage patterns and safety recommendations.

## 📊 Interactive Dashboard

The tool generates comprehensive HTML dashboards with real-time visualizations:

### Dashboard Features

- **📈 Client Latency Timeline**: Real-time latency from your perspective
- **🎯 Server Metrics Dashboard**: Internal API Server performance
  - P50, P95, P99 latencies with proper interpolation
  - etcd backend storage latency tracking
- **📊 Latency Distribution**: Histogram showing response time patterns
- **✅ Success Rate Over Time**: Request success patterns with 5-second intervals
- **⚡ Throughput Analysis**: Requests per second tracking
- **🔍 Client vs Server Comparison**: Dual-axis correlation analysis

### Key Metrics Explained

| Metric | Description | What It Tells You |
|--------|-------------|-------------------|
| **Client Latency** | Time from request to response | Your user experience |
| **Server P95** | 95th percentile API server internal time | Server processing efficiency |
| **Success Rate** | % of HTTP 2xx/3xx/4xx responses | Service availability |
| **etcd Latency** | Backend storage response time | Database bottlenecks |
| **Throughput** | Sustained requests per second | System capacity |

## 📋 Configuration

### Command Line Options

| Flag | Description | Default |
|------|-------------|---------|
| `--config, -c` | Configuration file path | - |
| `--duration, -d` | Test duration in seconds | 60 |
| `--concurrency, -n` | Number of concurrent workers | 10 |
| `--rate, -r` | Requests per second | 50 |
| `--resource` | Kubernetes resource type | pods |
| `--namespace` | Target namespace | default |
| `--verbose, -v` | Verbose output | false |

### Configuration File

Generate a sample configuration:

```bash
make sample-config
```

Example configuration:

```json
{
  "duration": 120,
  "concurrency": 20,
  "rate": 100,
  "resource_type": "pods",
  "namespace": "default",
  "verbose": true,
  "load_test": {
    "operations": [
      {"verb": "GET", "resource": "pods", "weight": 0.4},
      {"verb": "LIST", "resource": "pods", "weight": 0.3},
      {"verb": "GET", "resource": "services", "weight": 0.2},
      {"verb": "POST", "resource": "configmaps", "weight": 0.1}
    ],
    "warmup": 15,
    "cooldown": 10
  },
  "metrics": {
    "collection_interval": "5s",
    "enable_etcd_metrics": true
  },
  "results": {
    "output_dir": "./results",
    "formats": ["json", "csv", "html"],
    "realtime_display": true
  }
}
```

## 📊 Metrics Collected

### Client-Side Metrics
- **Latency Statistics**: Min, Max, Mean, Median, P90, P95, P99, StdDev
- **Success/Error Rates**: Per operation and overall
- **Throughput**: Requests per second
- **Operation Breakdown**: Statistics per verb/resource combination

### Server-Side Metrics (from API Server)
- **API Server Latency**: P50, P95, P99 percentiles from internal histograms
- **etcd Latency**: Backend storage latency impact
- **Request Rate**: Server-reported throughput
- **Error Rate**: Server-side error percentage
- **In-flight Requests**: Concurrent request handling

### Correlation Analysis
- Client vs Server latency correlation
- Load impact on response times
- Performance bottleneck identification

## 📈 Example Output

### Console Output
```
🚀 Starting Kubernetes API Server performance test
   Duration: 60s, Concurrency: 10, Rate: 50 RPS
   Resource: pods, Namespace: default

🔥 Warmup phase (10s)
⚡ Main test phase (60s)
✅ GET pods/default - 45ms
✅ LIST pods/default - 120ms
❌ GET pods/default - 2.1s (error: not found)
🧊 Cooldown phase (5s)

✅ Test completed. Results exported to: ./results/kube-perf-test-20241006-143022

📊 Test Summary:
   Total Requests: 3000
   Success Rate: 85.32%
   Average Latency: 156ms
   Server Metrics Collected: 15 samples
```

### Generated Files
```
results/kube-perf-test-20241006-143022/
├── results.json          # Complete test results and statistics
├── client_metrics.csv    # Individual client request data
├── server_metrics.csv    # API Server internal metrics
└── results.html          # Visual summary report
```

## 🔧 Development

### Setup Development Environment
```bash
make dev-setup
```

### Run Tests
```bash
make test
make test-race
```

### Code Quality
```bash
make fmt
make lint
```

### Build for Multiple Platforms
```bash
make build-all
```

## 🏗️ Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Load Generator│    │ Metrics Collector│    │ Results Exporter│
│                 │    │                 │    │                 │
│ • client-go     │    │ • /metrics API  │    │ • JSON          │
│ • HTTP requests │◄──►│ • Prometheus    │◄──►│ • CSV           │
│ • Concurrency   │    │ • Real-time     │    │ • HTML          │
│ • Rate limiting │    │ • Server stats  │    │ • Statistics    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 ▼
                     ┌─────────────────┐
                     │ Kubernetes API  │
                     │    Server       │
                     │                 │
                     │ • apiserver     │
                     │ • etcd          │
                     │ • Prometheus    │
                     └─────────────────┘
```

## 🎯 Use Cases

### 1. **Daily Monitoring**
```bash
# Automated health check in CI/CD
kastency -c configs/production-low.json
```

### 2. **Capacity Planning**
```bash
# Weekly capacity validation
kastency -c configs/production-medium.json
```

### 3. **Stress Testing**
```bash
# Quarterly limit discovery (use with caution!)
kastency -c configs/production-high.json
```

### 4. **SLA Validation**
```bash
# Custom test for specific SLA requirements
kastency --duration 300 --rate 100 --concurrency 20 \
  --namespace production --resource pods
```

### 5. **Performance Regression Testing**
```bash
# Before/after deployment comparison
kastency --config tests/baseline.json
# Deploy changes
kastency --config tests/baseline.json
```

### 6. **Mixed Workload Simulation**
```json
{
  "load_test": {
    "operations": [
      {"verb": "GET", "resource": "pods", "weight": 0.6},
      {"verb": "LIST", "resource": "services", "weight": 0.2},
      {"verb": "POST", "resource": "configmaps", "weight": 0.1},
      {"verb": "DELETE", "resource": "configmaps", "weight": 0.1}
    ]
  }
}
```

## 📈 Understanding Results

### Success Criteria

The tool uses **performance testing** success criteria:
- ✅ **2xx, 3xx, 4xx responses**: Success (server processed request)
- ❌ **5xx responses**: Server errors (failure)
- ❌ **Connection timeouts**: Network/cluster issues (failure)

### Key Metrics

| Metric | Description | Good Range |
|--------|-------------|------------|
| **Success Rate** | % of successfully processed requests | >95% |
| **P95 Client Latency** | 95th percentile response time | <100ms |
| **P95 Server Latency** | 95th percentile API server internal latency | <50ms |
| **Requests/sec** | Sustained throughput | Varies by cluster |
| **etcd Latency** | etcd storage latency | <10ms |

## 🛡️ Safety & Best Practices

### Before Running Tests
1. **Notify your team** about planned load testing
2. **Check cluster resources** - avoid peak hours
3. **Start with low-impact tests** to establish baseline
4. **Monitor cluster metrics** during tests
5. **Have rollback plan** ready for high-impact tests

### During Tests
- Monitor cluster CPU/Memory/Network usage
- Watch for error rates >5%
- Be ready to terminate if issues arise
- Monitor etcd performance especially during write operations

### Production Considerations
- **Low config**: Safe for daily monitoring
- **Medium config**: Use during low-traffic periods
- **High config**: ⚠️ Test environments only or coordinated maintenance windows

## 🔍 Troubleshooting

### Common Issues

**Authentication Errors**
```bash
# Ensure kubeconfig is properly configured
kubectl config current-context
kubectl auth can-i get pods --namespace default
```

**Metrics Collection Fails**
```bash
# Check API Server metrics endpoint access
kubectl get --raw /metrics | head
```

**High Error Rates**
- Check RBAC permissions for target namespace
- Verify cluster resource availability
- Reduce concurrent load if API Server is overwhelmed

**No Server Metrics**
- Ensure the tool can access the API Server `/metrics` endpoint
- Check authentication and authorization
- Verify Prometheus metrics are enabled on the API Server

## 🏗️ Development

### Building

```bash
# Install dependencies
make deps

# Build for current platform
make build

# Build for all platforms
make build-all

# Run tests
make test

# Run linter
make lint
```

### Release Process

```bash
# Install goreleaser
make setup-goreleaser

# Test release process
make release-dry-run

# Create snapshot (no git tag required)
make snapshot

# Create actual release (requires git tag)
git tag v1.0.0
git push origin v1.0.0
make release
```

### Available Make Targets

```bash
# Development
make build           # Build for current platform
make build-all       # Build for all platforms
make test           # Run tests
make lint           # Run linter
make clean          # Clean build artifacts

# Releases
make release-dry-run # Test release without publishing
make snapshot       # Create snapshot release
make release        # Create and publish release

# Demos
make demo-low       # Run low-impact demo
make demo-medium    # Run medium-impact demo
make demo-high      # Run high-impact demo (with confirmation)

# Utilities
make version        # Show version info
make help          # Show all targets
```

## 📝 Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Make changes and add tests
4. Run tests: `make test`
5. Format code: `make fmt`
6. Commit with sign-off: `git commit -s -m "feat: add new feature"`
7. Push and create a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Built with [Cobra CLI](https://github.com/spf13/cobra) for excellent command-line interface
- Uses [Chart.js](https://www.chartjs.org/) for interactive visualizations
- Inspired by tools like [k6](https://k6.io/) and [Vegeta](https://github.com/tsenart/vegeta)
- Kubernetes Go client library for seamless API integration

## 📚 Additional Resources

- **[Production Configurations Guide](configs/PRODUCTION-CONFIGS.md)** - Detailed usage patterns
- **[Kubernetes Performance Best Practices](https://kubernetes.io/docs/concepts/cluster-administration/cluster-management/#scaling-your-cluster)**
- **[API Server Monitoring](https://kubernetes.io/docs/tasks/debug-application-cluster/debug-cluster/#looking-at-logs)**

---

**⭐ If this tool helps you monitor your Kubernetes clusters, please consider giving it a star!**