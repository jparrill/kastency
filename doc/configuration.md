# 📋 Configuration

## Command Line Options

| Flag | Description | Default |
|------|-------------|---------|
| `--config, -c` | Configuration file path | - |
| `--duration, -d` | Test duration in seconds | 60 |
| `--concurrency, -n` | Number of concurrent workers | 10 |
| `--rate, -r` | Requests per second | 50 |
| `--resource` | Kubernetes resource type | pods |
| `--namespace` | Target namespace | default |
| `--verbose, -v` | Verbose output | false |

## Configuration File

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

### Generated Files
```
results/kube-perf-test-20241006-143022/
├── results.json          # Complete test results and statistics
├── client_metrics.csv    # Individual client request data
├── server_metrics.csv    # API Server internal metrics
└── results.html          # Visual summary report
```