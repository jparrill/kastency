# 🎯 Use Cases

## 1. **Daily Monitoring**
```bash
# Automated health check in CI/CD
kastency -c configs/production-low.json
```

## 2. **Capacity Planning**
```bash
# Weekly capacity validation
kastency -c configs/production-medium.json
```

## 3. **Stress Testing**
```bash
# Quarterly limit discovery (use with caution!)
kastency -c configs/production-high.json
```

## 4. **SLA Validation**
```bash
# Custom test for specific SLA requirements
kastency --duration 300 --rate 100 --concurrency 20 \
  --namespace production --resource pods
```

## 5. **Performance Regression Testing**
```bash
# Before/after deployment comparison
kastency --config tests/baseline.json
# Deploy changes
kastency --config tests/baseline.json
```

## 6. **Mixed Workload Simulation**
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