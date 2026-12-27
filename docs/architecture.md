# Architecture

RunMesh orchestrates compute experiments across heterogeneous execution backends (such as local Docker containers, Slurm clusters, Kaggle, Colab, or future cloud providers) behind a single HTTP API and embedded web console.

## Package Dependency Flow

Dependencies point strictly inward toward `internal/domain`. Outer packages (HTTP, database, execution backends) depend on inner contracts, never the reverse. Core packages rely on runtime-registered machine `Capabilities` rather than hardcoded platform names so new machines or drivers can be added without modifying core logic.

```mermaid
flowchart TD
    UI["Web Console (React SPA via embed.FS)"]
    CLI["CLI / Scripts"]
    API["internal/api"]
    Sched["internal/scheduler"]
    Store["internal/store"]
    Domain["internal/domain (zero external deps)"]
    Exec["internal/executor (pluggable drivers)"]

    UI --> API
    CLI --> API
    API --> Sched
    API --> Store
    Sched --> Store
    Sched --> Exec
    Exec --> Store

    API --> Domain
    Sched --> Domain
    Store --> Domain
    Exec --> Domain
```

## Module Responsibilities

| Package | Responsibility | Allowed Dependencies |
| :--- | :--- | :--- |
| `cmd/runmesh` | CLI flags, single-instance lock, machine registration, dependency wiring, graceful shutdown | All internal packages |
| `internal/domain` | Core types, `Capabilities`, error taxonomy, state machine, pure algorithms | Go standard library only (no DB, HTTP, or OS I/O) |
| `internal/store` | Persistence, transactions, and optimistic locking | `internal/domain`, database driver |
| `internal/scheduler` | Priority routing, slot accounting, exclusive timing, backoff cooldown | `internal/domain`, store & backend interfaces |
| `internal/executor/*` | Pluggable backend drivers (`local`, `slurm`, `kaggle`, `colab`, etc.) | `internal/domain`, store interface, external CLIs/SDKs |
| `internal/api` | REST endpoints, origin/host checks, gzip responses, embedded static assets | `internal/domain`, store & scheduler interfaces |
