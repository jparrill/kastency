# 🔍 Troubleshooting

## Common Issues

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

## Prerequisites

- Access to a Kubernetes cluster
- Valid kubeconfig file (`KUBECONFIG` env var or `--kubeconfig` flag)
- Sufficient RBAC permissions for the target namespace