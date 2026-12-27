# Architecture

RunMesh orchestrates compute experiments across heterogeneous execution backends (`local`, `slurm`/`jasper`, `kaggle`, `colab`) behind a single HTTP API and embedded web console.

## Package Dependency Flow

Dependencies point strictly inward toward `internal/domain`. Outer packages (HTTP, database, execution backends) depend on inner contracts, never the reverse.

```mermaid
flowchart TD
    UI["Web Console (React SPA via embed.FS)"]
    CLI["CLI / Scripts"]
    API["internal/api"]
    Sched["internal/scheduler"]
    Store["internal/store"]
    Domain["internal/domain (zero external deps)"]
    Exec["internal/executor (local / slurm / kaggle / colab)"]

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
| `cmd/runmesh` | CLI flags, single-instance lock, dependency wiring, graceful shutdown | All internal packages |
| `internal/domain` | Core types, error taxonomy, state machine, pure algorithms | Go standard library only (no DB, HTTP, or OS I/O) |
| `internal/store` | Persistence, transactions, and optimistic locking | `internal/domain`, database driver |
| `internal/scheduler` | Priority routing, slot accounting, exclusive timing, backoff cooldown | `internal/domain`, store & backend interfaces |
| `internal/executor/*` | Backend-specific execution and recovery (`local`, `slurm`, `kaggle`, `colab`) | `internal/domain`, store interface, external CLIs/SDKs |
| `internal/api` | REST endpoints, origin/host checks, gzip responses, embedded static assets | `internal/domain`, store & scheduler interfaces |
