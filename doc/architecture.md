# 🏗️ Architecture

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

## 🙏 Acknowledgments

- Built with [Cobra CLI](https://github.com/spf13/cobra) for excellent command-line interface
- Uses [Chart.js](https://www.chartjs.org/) for interactive visualizations
- Inspired by tools like [k6](https://k6.io/) and [Vegeta](https://github.com/tsenart/vegeta)
- Kubernetes Go client library for seamless API integration

## 📚 Additional Resources

- **[Kubernetes Performance Best Practices](https://kubernetes.io/docs/concepts/cluster-administration/cluster-management/#scaling-your-cluster)**
- **[API Server Monitoring](https://kubernetes.io/docs/tasks/debug-application-cluster/debug-cluster/#looking-at-logs)**