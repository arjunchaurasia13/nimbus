# Architecture Decision Records (ADRs)

An ADR captures **one significant decision**: the context we were in, what we
decided, and what it costs us. Code says *what* the system does; ADRs say *why*
it is shaped that way. They are the project's long-term memory and prevent
re-litigating settled decisions.

Each ADR uses the same template: **Context → Decision → Consequences (+/-) →
Alternatives considered.** Status is one of `Proposed`, `Accepted`, `Superseded`.

## Index

- [ADR-0001](0001-postgres-as-source-of-truth-and-queue.md) — Postgres as source of truth and job queue
- [ADR-0002](0002-pull-based-dispatch.md) — Pull-based dispatch (over push)
- [ADR-0003](0003-heartbeats-for-liveness.md) — Heartbeats for liveness (over fixed timeouts)
- [ADR-0004](0004-go-for-control-plane.md) — Go for the control plane
