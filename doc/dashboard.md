# 📊 Interactive Dashboard

The tool generates comprehensive HTML dashboards with real-time visualizations:

## Dashboard Features

- **📈 Client Latency Timeline**: Real-time latency from your perspective
- **🎯 Server Metrics Dashboard**: Internal API Server performance
  - P50, P95, P99 latencies with proper interpolation
  - etcd backend storage latency tracking
- **📊 Latency Distribution**: Histogram showing response time patterns
- **✅ Success Rate Over Time**: Request success patterns with 5-second intervals
- **⚡ Throughput Analysis**: Requests per second tracking
- **🔍 Client vs Server Comparison**: Dual-axis correlation analysis

## Key Metrics Explained

| Metric | Description | What It Tells You |
|--------|-------------|-------------------|
| **Client Latency** | Time from request to response | Your user experience |
| **Server P95** | 95th percentile API server internal time | Server processing efficiency |
| **Success Rate** | % of HTTP 2xx/3xx/4xx responses | Service availability |
| **etcd Latency** | Backend storage response time | Database bottlenecks |
| **Throughput** | Sustained requests per second | System capacity |

## Example Output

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