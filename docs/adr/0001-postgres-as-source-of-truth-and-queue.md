# ADR-0001: Use Postgres as the source of truth and job queue

- Status: Accepted
- Date: 2026-07-27

## Context

Workers need to find and claim the next job to run. Options: a dedicated message
broker (Kafka/RabbitMQ), the database itself, or an in-memory queue.

Two observations shaped the decision:

1. Nimbus is a **scheduler** (it needs global, priority- and GPU-aware placement
   decisions), not merely a **task queue** (FIFO delivery). Brokers hand out
   messages before a scheduler can reason about the global picture, which is why
   Kubernetes, Slurm, Nomad, and Ray do not use a broker as their core queue.
2. We need durable job state anyway — for status, history, listing, and the UI —
   regardless of the queue choice.

## Decision

Use Postgres as the single source of truth. The `jobs` table also serves as the
queue: workers claim rows inside a transaction with
`SELECT ... FOR UPDATE SKIP LOCKED`. Defer introducing a broker until the
dedicated scheduler phase (v0.2+), where it can earn its place.

## Consequences

- (+) One system to run and reason about; "the queue" and "the job state" can
  never disagree because they are the same rows.
- (+) `FOR UPDATE SKIP LOCKED` gives exactly-once dispatch under concurrency with
  no double-run and no waiting (verified by a concurrency test: 80 workers, 50
  jobs, each claimed exactly once).
- (+) Teaches transactional row-level locking — the real mechanism behind
  DB-backed queues (pg-boss, River, GitLab).
- (-) Polling the DB is less efficient than broker push at very high job rates.
- (-) Will need revisiting when scheduling logic and throughput grow (this is a
  planned future decision, not a mistake).

## Alternatives considered

- **Broker from day one:** rejected for v0.1 — dual source of truth / dual-write
  complexity, and brokers express global scheduling decisions poorly.
- **In-memory queue:** rejected — not durable; lost on restart.
