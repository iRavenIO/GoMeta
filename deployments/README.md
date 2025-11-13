# deployments - Deployment Configurations

## Overview

The `deployments` directory contains deployment configurations and infrastructure-as-code for GoMeta and related services.

## Contents

```
deployments/
└── observability/   # Observability stack (Prometheus, Grafana)
```

## observability

Deployment configuration for monitoring and observability:

- **Prometheus**: Metrics collection
- **Grafana**: Dashboards and visualization
- **Docker Compose**: Local development setup

**Deploy**:
```bash
cd deployments/observability
docker-compose up -d
```

See [observability/README.md](./observability/README.md)

## See Also

- [../dashboards/](../dashboards/) - Grafana dashboards
- [../internal/observability/](../internal/observability/) - Observability package
