# 🚀 Production Load Testing Configurations

This directory contains three production-ready load testing configurations designed for different testing scenarios against a Kubernetes API Server.

## 📊 Configuration Overview

| Config | Duration | Workers | RPS | Purpose | Operations |
|--------|----------|---------|-----|---------|------------|
| **Low** | 60s | 3 | 10 | Baseline/Monitoring | Read-only (90%) |
| **Medium** | 120s | 10 | 50 | Capacity Testing | Mixed read (100%) |
| **High** | 180s | 20 | 150 | Stress Testing | Full mix incl. writes |

## 🟢 production-low.json

**Purpose**: Baseline monitoring and health checks
- **Use case**: Daily monitoring, CI/CD pipelines, health validation
- **Safety**: Very safe for production - minimal impact
- **Operations**: 70% LIST pods, 20% GET pods, 10% LIST services
- **Metrics collection**: Every 5 seconds
- **Expected load**: ~30 total requests over 80s (including warmup/cooldown)

```bash
kastency -c configs/production-low.json
```

## 🟡 production-medium.json

**Purpose**: Capacity validation and performance baseline
- **Use case**: Weekly capacity checks, pre-deployment validation, SLA verification
- **Safety**: Safe for production during low-traffic periods
- **Operations**: Mixed read operations across pods, services, configmaps
- **Metrics collection**: Every 3 seconds
- **Expected load**: ~7,500 total requests over 150s

```bash
kastency -c configs/production-medium.json
```

## 🔴 production-high.json

**Purpose**: Stress testing and limit discovery
- **Use case**: Quarterly capacity planning, finding breaking points, chaos engineering
- **Safety**: ⚠️ **Use with caution** - coordinate with team, avoid peak hours
- **Operations**: Full operation mix including CREATE/DELETE configmaps (10% writes)
- **Metrics collection**: Every 2 seconds (high frequency)
- **Expected load**: ~30,000 total requests over 220s

```bash
kastency -c configs/production-high.json
```

## 🛡️ Safety Recommendations

### Before Running Tests:
1. **Notify your team** about planned load testing
2. **Check cluster resource usage** - avoid peak hours
3. **Start with Low** to establish baseline
4. **Monitor cluster metrics** during tests
5. **Have rollback plan** ready for High tests

### During Tests:
- Monitor cluster CPU/Memory/Network
- Watch for error rates > 5%
- Be ready to terminate if issues arise
- Monitor etcd performance especially during High tests

### Write Operations (High config only):
- Creates/deletes are limited to configmaps only (non-critical resources)
- Auto-cleanup after 1 second to avoid resource accumulation
- Only 10% of total operations are writes

## 📈 Expected Results

### Low Config:
- Success rate: >99%
- P95 latency: <50ms
- No impact on cluster performance

### Medium Config:
- Success rate: >98%
- P95 latency: <100ms
- Minimal cluster impact

### High Config:
- Success rate: >95%
- P95 latency: <200ms
- May show cluster stress indicators

## 🔧 Customization

To adapt for your environment:

1. **Namespace**: Change `clusters-jparrill-hosted` to your target namespace
2. **Operations**: Modify verb/resource combinations for your use case
3. **Rate limits**: Adjust RPS based on your cluster capacity
4. **Duration**: Increase/decrease based on your testing needs

## 📊 Results Analysis

Each test generates:
- **HTML Dashboard**: Interactive charts and visualizations
- **JSON**: Raw data for programmatic analysis
- **CSV**: For spreadsheet analysis and trending

Key metrics to monitor:
- Client-side latency (your perspective)
- Server-side latency (API server internal metrics)
- Success rate and error patterns
- Throughput sustainability
- etcd performance impact