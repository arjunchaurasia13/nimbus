# ADR-0004: Go for the control plane

- Status: Accepted
- Date: 2026-07-27

## Context

Nimbus's control plane (API, scheduler, worker, reconciler) needs a primary
implementation language. The main candidates were Go, Python, and a hybrid.

## Decision

Build the control plane in Go. ML workloads that run *on* the platform (training,
inference) remain Python-native and are invoked as job payloads, not rewritten.

## Consequences

- (+) Go is the lingua franca of cloud infrastructure — Kubernetes, Docker,
  etcd, Prometheus, Helm, and the stacks at Crusoe/CoreWeave are all Go. We learn
  the exact ecosystem the target companies use.
- (+) Excellent concurrency (goroutines) for a system that is fundamentally about
  many concurrent jobs, workers, and control loops.
- (+) Single static binaries → tiny, simple container images.
- (-) Less convenient than Python for direct ML/numeric work — mitigated by
  keeping ML in the workload layer (Ray/PyTorch), not the control plane.

## Alternatives considered

- **Python:** fastest to start and ML-native, but weaker infra signal and story.
- **Hybrid from day one:** realistic long-term, but two languages to juggle up
  front. We effectively land here anyway (Go control plane, Python workloads).
