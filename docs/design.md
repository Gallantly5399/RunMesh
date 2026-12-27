# RunMesh Architecture & Design

This document evolves alongside the codebase and records the concrete design, boundaries, and trade-offs of each module.

## 1. System Overview

RunMesh orchestrates compute experiments across heterogeneous execution backends (`local`, `slurm`/`jasper`, `kaggle`, `colab`) behind a single HTTP API and embedded web console.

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

### Layering Rules
- **`cmd/runmesh`**: Thin process entrypoint (CLI flags, single-instance lock, dependency wiring, graceful shutdown).
- **`internal/domain`**: Core vocabulary, errors, state machine, and pure algorithms with zero database, HTTP, filesystem, or third-party dependencies.
- **`internal/store`**: Persistence and concurrency control (transactions and optimistic locking).
- **`internal/scheduler`**: Priority-based routing, slot accounting, exclusive timing mutual exclusion, and cooldown backoff.
- **`internal/executor/*`**: Backend-specific adapters hidden behind a common interface.
- **`internal/api`**: REST API handlers, security middleware, response compression, and embedded static assets.

---

## 2. Domain Layer (`internal/domain`)

### 2.1 Typed Errors (`errors.go`)
All layers share a small set of sentinel errors (`ErrNotFound`, `ErrInvalidInput`, `ErrConflict`, `ErrRequestKeyConflict`, `ErrOptimisticLock`, `ErrInvalidTransition`).

- `ValidationError` and `ConflictError` attach caller-facing messages while implementing `Unwrap() error`.
- **Rationale**: Outer layers (such as `internal/api`) map errors to HTTP status codes via `errors.Is(err, domain.ErrInvalidInput)` without coupling domain validation logic to HTTP status codes or string matching.

### 2.2 Core Types & Submission Validation (`types.go`)
- **Typed string enums** (`Platform`, `Resource`, `RunState`, `Stage`, `ResultState`, `ConnectionState`) keep JSON serialization human-readable and API-compatible while letting the Go compiler reject accidental cross-type assignments.
- **Dual-track lifecycle**: Execution state (`RunState`) and artifact collection state (`ResultState`) are modeled separately so partial outputs and logs can still be collected when a remote job fails, times out, or is cancelled.
- **Pure `Spec.Validate()`**: Enforces stateless invariants (non-empty `requestKey`/`experiment`/`title`, valid `cpu`/`gpu` resource, pinning restricted to trusted timing runs, valid platform allow-lists, minimum Slurm poll interval) with no filesystem or database I/O so validation is fast and deterministic in unit tests.
