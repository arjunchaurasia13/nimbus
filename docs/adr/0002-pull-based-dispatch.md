# ADR-0002: Pull-based dispatch (workers claim work)

- Status: Accepted
- Date: 2026-07-27

## Context

Once a job is queued, it must reach a worker. Two models exist: the control
plane **pushes** jobs to known workers, or workers **pull** (ask for and claim)
work from the control plane.

## Decision

Use the pull model. Workers poll the control plane and claim a job via the
transactional `Claim` operation (see ADR-0001). The control plane stores no
per-worker connection state.

## Consequences

- (+) The control plane is **stateless about workers**: it never tracks worker
  addresses, health, or liveness for the purpose of dispatch.
- (+) Elasticity is trivial — a new worker simply starts pulling; a dead worker
  simply stops pulling. No registration/deregistration dance.
- (+) Backpressure is natural: a busy worker just pulls less often.
- (-) Polling adds a small latency (a job may wait up to one poll interval) and
  some idle query load. Both are tunable and acceptable at our scale.

## Alternatives considered

- **Push:** the control plane tracks every worker and sends jobs to them.
  Rejected for v0.1 — it couples the control plane to worker health and
  addressing, and must handle a worker being down mid-push. This is how kubelets
  and most schedulers avoid coupling: they pull.
