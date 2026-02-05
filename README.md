# Prometheus + Grafana Observability Demo

Complete observability stack demonstrating Prometheus metrics instrumentation, scraping, and Grafana visualization for chaos engineering scenarios.

## Architecture
```
Go Service (Port 8080)
  ↓ exposes /metrics
Prometheus (Port 9090)
  ↓ scrapes every 15s
Grafana (Port 3000)
  ↓ queries and visualizes
```
## Demo

### Grafana Dashboard
![Grafana Dashboard](grafana-dashboard.png)

### Metrics Endpoint
![Metrics Endpoint](metrics-endpoint.png)

## Metrics Exposed

- `chaos_experiments_total` - Counter with labels (experiment_type, status)
- `chaos_experiments_failed_total` - Counter
- `chaos_experiment_duration_seconds` - Histogram
- `chaos_experiments_active` - Gauge
- `system_health_score` - Gauge

## Quick Start
```bash
docker-compose up --build
```

Access:
- **Go Service**: http://localhost:8080
- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/admin)

## What's Happening

1. Go service simulates chaos experiments
2. Prometheus scrapes metrics every 15 seconds
3. Grafana displays real-time dashboards

## Technologies

- Go with Prometheus client library
- Prometheus for metrics storage
- Grafana for visualization
- Docker Compose for orchestration
