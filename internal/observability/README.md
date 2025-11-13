# internal/observability - Observability Package

## Overview

The `observability` package provides metrics, tracing, and monitoring capabilities for GoMeta using Prometheus and OpenTelemetry.

## Features

- **Metrics**: Prometheus metrics for module execution, performance, errors
- **Tracing**: Distributed tracing with OpenTelemetry
- **Health Checks**: Readiness and liveness probes
- **Dashboards**: Pre-built Grafana dashboards

## Metrics

### Module Metrics
- `gometa_module_execution_total` - Total module executions
- `gometa_module_execution_duration_seconds` - Execution duration histogram
- `gometa_module_errors_total` - Error count by module

### System Metrics
- `gometa_build_info` - Build information
- `gometa_uptime_seconds` - Process uptime

## Usage

```go
import "github.com/kousha/gometa/internal/observability"

// Initialize metrics
obs := observability.New()
defer obs.Close()

// Record metric
obs.RecordModuleExecution("parser", time.Since(start))
```

## Prometheus Export

Metrics available at `http://localhost:9090/metrics`

See [PROMETHEUS_EXPORT.md](./PROMETHEUS_EXPORT.md) for details.

## Dashboards

Pre-built Grafana dashboards in [../../dashboards/](../../dashboards/)

## See Also

- [PROMETHEUS_EXPORT.md](./PROMETHEUS_EXPORT.md) - Metrics documentation
- [../../dashboards/](../../dashboards/) - Grafana dashboards
- [../../deployments/observability/](../../deployments/observability/) - Deployment configs
