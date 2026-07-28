# ADR-0003: Heartbeats for liveness (over fixed timeouts)

- Status: Accepted
- Date: 2026-07-27

## Context

A worker can die mid-job (crash, power loss, network partition) with no chance
to report anything. The job would otherwise be stuck in RUNNING forever. We need
a way for the system to *detect* this and recover the job.

## Decision

Running jobs carry a `last_heartbeat` timestamp that the owning worker refreshes
periodically. A background reconciler finds jobs that are RUNNING but whose
heartbeat is older than a threshold, and requeues them for retry.

## Consequences

- (+) Measures **liveness** (is it still breathing?) rather than **duration**
  (how long has it run?), so a legitimately long 12-hour job and a hung process
  are correctly distinguished.
- (+) Detection does not rely on the dead component reporting its own death —
  **the absence of a heartbeat is the signal.**
- (+) Recovery is uniform: any lost job is just "a RUNNING job with a stale
  heartbeat," handled by one reconciler.
- (-) Adds write load (periodic heartbeat updates) and a tunable threshold: too
  short risks killing slow-but-alive jobs; too long delays recovery.

## Alternatives considered

- **Fixed max-runtime timeout:** rejected — cannot distinguish a dead job from a
  legitimately long one.
- **Trust workers to self-report failure:** rejected — a powered-off worker
  cannot report anything; you can never rely on a dead component.
