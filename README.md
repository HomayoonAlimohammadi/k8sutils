# k8sutils

[![Go Reference](https://pkg.go.dev/badge/github.com/HomayoonAlimohammadi/k8sutils.svg)](https://pkg.go.dev/github.com/HomayoonAlimohammadi/k8sutils)
[![Go Report Card](https://goreportcard.com/badge/github.com/HomayoonAlimohammadi/k8sutils)](https://goreportcard.com/report/github.com/HomayoonAlimohammadi/k8sutils)
[![Test](https://github.com/HomayoonAlimohammadi/k8s-drainer/actions/workflows/test.yml/badge.svg)](https://github.com/HomayoonAlimohammadi/k8s-drainer/actions/workflows/test.yml)

A collection of Go utilities for Kubernetes operations using controller-runtime client. Provides programmatic interfaces for common Kubernetes tasks with production-ready implementations.

## Features

### Node Drainer (`drainer` package)
- ✅ **Cordon/Uncordon** nodes programmatically
- ✅ **Drain** nodes with PodDisruptionBudget awareness
- ✅ **Eviction API** with graceful fallback to deletion
- ✅ **Functional options** pattern for flexible configuration

### Coming Soon
- 🚧 Pod utilities
- 🚧 Deployment utilities
- 🚧 Resource management utilities
- 🚧 More Kubernetes operations

## Installation

```bash
go get github.com/HomayoonAlimohammadi/k8sutils
```

## Quick Start

### Node Drainer

```go
package main

import (
    "context"
    "time"

    "github.com/HomayoonAlimohammadi/k8sutils/drainer"
    ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

func main() {
    // Assume you have a controller-runtime client
    var client ctrlclient.Client

    // Create drainer with default options
    d := drainer.New(client)

    // Or with custom options
    d = drainer.New(client,
        drainer.WithTimeout(5*time.Minute),
        drainer.WithIgnoreDaemonsets(true),
        drainer.WithDeleteEmptydirData(true),
        drainer.WithForce(true),
    )

    ctx := context.Background()

    // Cordon a node
    if err := d.Cordon(ctx, "node-1"); err != nil {
        panic(err)
    }

    // Drain a node
    if err := d.Drain(ctx, "node-1"); err != nil {
        panic(err)
    }

    // Uncordon a node
    if err := d.Uncordon(ctx, "node-1"); err != nil {
        panic(err)
    }
}
```

## Documentation

### Node Drainer Package

#### Configuration Options

| Option | Description | kubectl Equivalent |
|--------|-------------|-------------------|
| `WithTimeout(duration)` | Maximum duration for a single drain cycle | - |
| `WithDeleteEmptydirData(bool)` | Delete pods with emptyDir volumes | `--delete-emptydir-data` |
| `WithForce(bool)` | Force drain even for pods without controllers | `--force` |
| `WithGracePeriodSeconds(int64)` | Grace period for pod termination | `--grace-period` |
| `WithIgnoreDaemonsets(bool)` | Ignore DaemonSet-managed pods | `--ignore-daemonsets` |
| `WithAllowDeletion(bool)` | Force delete pods blocked by PDBs | - |
| `WithEvictionRetryInterval(duration)` | Wait time between eviction retries (default: 20s) | - |

#### How It Works

**Drain Logic**

1. **Filter pods**: Identifies pods that need eviction
   - Skips static pods (mirror pods)
   - Skips/errors on DaemonSet pods based on `ignoreDaemonsets`
   - Errors on emptyDir volumes unless `deleteEmptydirData=true`
   - Errors on pods without controllers unless `force=true`

2. **Eviction strategy**:
   - First attempts eviction API (respects PDBs)
   - If eviction returns `429 TooManyRequests` and `allowDeletion=true`, falls back to direct deletion
   - Force deletes pods stuck in terminating state

3. **Retry loop**: Continues retrying until all pods are evicted or timeout is reached

**Cordon/Uncordon**

Sets the `spec.unschedulable` field on the node using optimistic locking to prevent concurrent modification issues.

For complete usage examples, see [example/drainer/main.go](example/drainer/main.go).

## Development

```bash
# Run tests with coverage
make test

# Run tests with CPU/memory profiling
make test-profile

# Clean generated files
make clean

# Show all available targets
make help
```

## Testing

The library includes comprehensive tests using:
- **Gomega** assertions
- **Fake clients** from controller-runtime
- **Field indexers** for pod listing by node name
- **Time injection** for testing timeout scenarios

Run tests:
```bash
make test
```

## Requirements

- Go 1.25.1+
- controller-runtime v0.22.3+
- k8s.io v0.34.1+

## Architecture

All utilities in this library:
- Use **controller-runtime client** (not standard client-go)
- Follow **functional options pattern** for configuration
- Implement **optimistic locking** for safe concurrent operations
- Use **structured logging** via controller-runtime
- Include comprehensive test coverage

## Contributing

Contributions welcome! Please ensure:
- Tests pass: `make test`
- Code is formatted: `make check`
