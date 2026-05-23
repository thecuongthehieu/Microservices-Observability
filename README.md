# Microservices Observability

Observability baseline for microservices using OpenTelemetry and Grafana stack.

## Stack

| Signal | Backend |
|--------|---------|
| Traces | Grafana Tempo |
| Metrics | Prometheus |
| Logs | Grafana Loki |
| Visualization | Grafana |

## Architecture

```
curl -> gateway -> service-a -> service-b -> service-c
            |           |            |            |
            +---------- OTel Collector -----------+
                               |
                  +------------+------------+
                  |            |            |
               Traces       Metrics       Logs
               (Tempo)  (Prometheus)     (Loki)
                  |            |            |
                  +------------+------------+
                               |
                            Grafana
```

## Quick Start

```bash
make up
```

Send a request through the full chain:

```bash
curl http://localhost:8080/chain
```

Open Grafana at http://localhost:3000 (no login required).

## Make Commands

| Command | Description |
|---------|-------------|
| `make up` | Build and start all containers |
| `make down` | Stop containers |
| `make logs` | Tail all logs |
| `make build` | Rebuild images |
| `make ps` | Show container status |
| `make clean` | Stop containers and wipe volumes |

## Ports

| Service | Port |
|---------|------|
| Gateway | 8080 |
| Grafana | 3000 |
| Prometheus | 9090 |

## Signal Correlation

- **Metrics → Traces**: click an exemplar spike in Grafana → jumps to the trace
- **Traces → Logs**: click a span in Tempo → queries Loki for logs with matching trace_id
- **Logs → Traces**: click trace_id in Loki → opens trace in Tempo

## Roadmap

- [ ] Verify exemplar linkage end-to-end in Grafana
- [ ] Pyroscope — continuous profiling, trace-to-profile correlation
- [ ] gRPC — add gRPC transport between services with OTel instrumentation
- [ ] Async messaging — Kafka or RabbitMQ with OTel propagation across message boundaries
