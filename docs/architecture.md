# Architecture

RunMesh accepts compute experiments through a localhost HTTP API and React web console, queues them, and runs them on an execution backend. It currently ships one backend, `local`, which runs Python scripts on the host. Slurm, Kaggle, Colab, and container backends are the design target, not existing features; see [Planned](#planned).

## Package Dependency Flow

Imports point inward toward `internal/domain`, which imports no other RunMesh package.

```mermaid
flowchart TD
    Main["cmd/runmesh"]
    API["internal/api"]
    Sched["internal/scheduler"]
    Store["internal/store"]
    Local["internal/executor/local"]
    Exec["internal/executor (Runner interface)"]
    Domain["internal/domain (standard library only)"]

    Main --> API
    Main --> Sched
    Main --> Store
    Main --> Local

    Sched --> Exec
    Local --> Exec

    API --> Domain
    Sched --> Domain
    Store --> Domain
    Exec --> Domain
    Local --> Domain
```

`internal/api` and `internal/scheduler` never import `internal/store`. Each declares the small interface it needs (`RunReader` and `RunSubmitter` in `api`, `RunStore` in `scheduler`), and `cmd/runmesh` passes in the concrete types. A store can therefore be replaced without changing either package.

## Life of a Run

1. `internal/api` decodes `POST /api/runs` and passes the `Spec` to the scheduler.
2. `internal/scheduler` validates the `Spec`, saves a `queued` run through `RunStore`, and wakes its dispatch loop.
3. The loop takes queued runs oldest-first, one at a time, and marks each as `running` with an optimistic-lock update.
4. The `Runner` executes the script and returns its output. The scheduler then saves the logs with a final `succeeded` or `failed` state.
5. The web console polls `internal/api` for the current state.

## Module Responsibilities

| Package | Responsibility today | Allowed Dependencies |
| :--- | :--- | :--- |
| `cmd/runmesh` | CLI flags, dependency wiring, graceful shutdown | All internal packages |
| `internal/domain` | Core types, submission validation, error taxonomy | Go standard library only (no DB, HTTP, or OS I/O) |
| `internal/store` | Run persistence, idempotent creation, and optimistic locking. The server uses the in-memory store; the PostgreSQL schema, migrations, and connection pool exist but are not wired in yet | `internal/domain`, database driver |
| `internal/scheduler` | Submission and sequential oldest-first dispatch to one `Runner` | `internal/domain`, `internal/executor` interface |
| `internal/executor` | The `Runner` interface shared by all backends | `internal/domain` |
| `internal/executor/local` | Runs a Python entry script on the host and captures its output | `internal/domain`, `internal/executor` |
| `internal/api` | REST endpoints, host and origin checks, optional static web console files from `-web-dir` | `internal/domain` |

## Planned

The following parts of the design are not implemented:

- **Durable state**: PostgreSQL-backed runs, recovery of interrupted runs after a restart, and a single-instance lock.
- **Multiple machines**: a registry of machines with declared `Capabilities`, and routing by resource, pinned platform, and exclusive timing. Until then every run executes on `local`, whatever `resource`, `platform`, or `timing` it requests.
- **More backends**: asynchronous remote execution, starting with Docker and Kubernetes, then Slurm, Kaggle, and Colab.
- **Artifact collection**: `result` becomes `ready` when a script succeeds, but RunMesh does not collect output files.
- **Single-binary packaging**: embedding the built web console with `embed.FS`; see [Web Console](frontend.md) for the current approach.
