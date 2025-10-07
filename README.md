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

## 📸 Screenshots

### Dashboard Overview
![Dashboard Header](doc/assets/1.header.png)

### Throughput Analysis
![Throughput Dashboard](doc/assets/2.SROT-Throughput.png)

### Client vs Server Latency Comparison
![Latency Comparison](doc/assets/3.CvS-latency.png)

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

## 📊 Sample Results

🔗 **[View Interactive Dashboard](results/kube-perf-test-20251006-153917/results.html)** - Click to see a live example of the generated dashboard with real performance data.

## 📚 Documentation

- **[Configuration Guide](doc/configuration.md)** - Detailed configuration options and metrics
- **[Interactive Dashboard](doc/dashboard.md)** - Dashboard features and metrics explanation
- **[Use Cases](doc/use-cases.md)** - Real-world usage scenarios and examples
- **[Troubleshooting](doc/troubleshooting.md)** - Common issues and best practices
- **[Architecture & Development](doc/architecture.md)** - Technical details and contribution guide

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

**⭐ If this tool helps you monitor your Kubernetes clusters, please consider giving it a star!**