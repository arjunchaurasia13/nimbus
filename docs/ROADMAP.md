# Nimbus Roadmap — the North Star

**Nimbus is a control plane for GPU compute.** You submit a job; Nimbus decides
where and when to run it on a cluster, keeps it alive, recovers from failures,
serves the results, and shows you everything happening. It is the software layer
that companies like Crusoe, CoreWeave, Together AI, and Baseten build on top of
raw GPUs.

Building it end-to-end is a guided tour of the entire AI-infrastructure stack,
from distributed-systems fundamentals up to model serving and observability.

## The AI Infrastructure Stack (the whole territory)

Read bottom-up — this is how a real GPU cloud is layered.

```
L8  OBSERVABILITY    metrics, logs, traces, GPU telemetry      "is it healthy? why slow?"
L7  GATEWAY / API    auth, API keys, rate limits, routing      "who's allowed, how much"
L6  SERVING          vLLM/Triton/KServe, autoscale, LB         "turn a model into an endpoint"
L5  ML LIFECYCLE     experiments, checkpoints, registry, S3    "track & store what we trained"
L4  WORKLOAD EXEC    distributed PyTorch, Ray, NCCL            "the actual GPU compute"
L3  SCHEDULING       queue, priority, fairness, bin-packing    "what runs where & when"   ★
L2  ORCHESTRATION    Kubernetes, containers, pods, operators   "launch & manage workloads"
L1  PROVISIONING     Terraform, nodes, cloud/bare-metal        "get the machines"
L0  HARDWARE         GPUs (A100/H100), NVLink, InfiniBand       "the silicon"

Cross-cutting everywhere: RELIABILITY · SECURITY · COST
```

## The build plan (each version fills in a layer)

| Version | Layer(s) | What we build | Concepts you own | Maps to |
|---|---|---|---|---|
| v0.1 Core | L2–L3 (basic) | API → queue → worker → DB | state machines, queues, idempotency, pull dispatch, heartbeats, crash recovery | distributed-systems fundamentals |
| v0.2 Scheduler | L3 ★ | priority queue, fairness, bin-packing, gang scheduling | the hard scheduling problems; when a broker earns its place | Crusoe GPU scheduler |
| v0.3 Kubernetes | L2 | run jobs as Pods; custom Operator + CRD | reconciliation loops, operator pattern | CoreWeave, platform teams |
| v0.4 Ray / Distributed | L4 | distributed execution, multi-worker PyTorch, NCCL basics | data/model parallelism, collective comms | OpenAI/Anthropic training |
| v0.5 MLflow + Storage | L5 | experiment tracking, checkpoints, registry, MinIO (S3) | artifacts, checkpoint/resume, object storage | production ML |
| v0.6 Serving | L6 | deploy a model (vLLM/Triton) as an autoscaled endpoint | KServe/Ray Serve, latency-based scaling, LB | Baseten, Together |
| v0.7 Observability | L8 | Prometheus + Grafana + OpenTelemetry + Loki + GPU metrics (DCGM) | metrics/logs/traces, SLIs/SLOs, alerting | Crusoe observability |
| v0.8 Autoscaler | cross-cut | scale on GPU-util / queue-depth / latency | control loops, backpressure | every platform team |
| v0.9 Gateway | L7 | auth, API keys, rate limiting, routing, multi-tenancy | edge concerns, quotas | OpenRouter-style LLM gateway |
| v1.0 Nimbus Cloud | all | everything wired end-to-end + polished docs | how the whole system composes | the flagship project |

## v0.1 slice plan (where we are)

- [x] **Slice 1** — Job domain model + state machine (pure Go, TDD)
- [x] **Slice 2** — Postgres store + atomic claim (`SELECT ... FOR UPDATE SKIP LOCKED`)
- [ ] **Slice 3** — HTTP API (`POST /jobs`, `GET /jobs/{id}`)
- [ ] **Slice 4** — Worker that pulls, runs, and heartbeats
- [ ] **Slice 5** — Reconciler for stale-heartbeat crash recovery
- [ ] **v0.1 done** — full walking skeleton, end-to-end

## How we work (the loop)

Every slice: **DESIGN → QUIZ/DECIDE → BUILD → WALK → RUN → BREAK → RECORD → EXPLAIN-BACK.**
AI writes code, but no concept lands that can't be explained. Decisions are
captured as ADRs in `docs/adr/`; operational gotchas in `docs/runbook.md`.

## Key vocabulary

- **Control plane vs data plane** — brains (cheap, always on) vs muscle (GPUs, expensive).
- **Spec vs status** — desired state (user owns) vs observed state (system owns).
- **Reconciliation** — continuously drive observed state toward desired state.
- **Mechanism vs policy** — "what moves are legal" vs "which move to take now."
