# Nimbus

**An open-source control plane for GPU compute.** Submit a job; Nimbus decides
where and when to run it on a cluster, keeps it alive, recovers from failures,
serves the results, and shows you everything happening — the software layer that
sits on top of raw GPUs.

Built in the open, one layer of the AI-infrastructure stack at a time. See
[`docs/ROADMAP.md`](docs/ROADMAP.md) for the full plan and
[`docs/adr/`](docs/adr) for the design decisions behind it.

## Status: v0.1 (in progress)

The core control plane:

- [x] Job domain model + lifecycle state machine
- [x] Postgres store with atomic, concurrency-safe job claiming (`FOR UPDATE SKIP LOCKED`)
- [ ] HTTP API (`POST /jobs`, `GET /jobs/{id}`)
- [ ] Worker that pulls, runs, and heartbeats
- [ ] Reconciler for crash recovery

## Architecture

```
client ──▶ API ──▶ Postgres (source of truth + queue) ◀── Worker (pulls & runs)
                            ▲
                            └── Reconciler (requeues jobs from dead workers)
```

Key design decisions (full rationale in [`docs/adr/`](docs/adr)):

- **Postgres is the single source of truth and the queue** — no separate broker.
- **Pull-based dispatch** — workers claim work; the control plane is stateless about workers.
- **Heartbeats for liveness** — a missing heartbeat is how we detect a dead worker.
- **Go for the control plane** — the language of cloud infrastructure.

## Quickstart

```bash
# 1. Start Postgres
docker compose up -d

# 2. Apply the schema
docker exec -i nimbus-postgres psql -U nimbus -d nimbus < migrations/0001_init.sql

# 3. Build and test
go build ./...
NIMBUS_TEST_DSN="postgres://nimbus:nimbus@localhost:5433/nimbus" go test ./...
```

See [`docs/runbook.md`](docs/runbook.md) for operational notes.

## Tech

Go · Postgres · Docker. Kubernetes, Ray, MLflow, vLLM/Triton, Prometheus,
Grafana, and OpenTelemetry arrive in later phases (see the roadmap).
