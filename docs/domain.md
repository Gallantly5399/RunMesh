# Domain Model (`internal/domain`)

`internal/domain` defines the shared vocabulary, error taxonomy, and pure business invariants of RunMesh with zero external dependencies.

## 1. Error Taxonomy (`errors.go`)

The package defines six sentinel errors:

| Sentinel | Meaning | HTTP Mapping |
| :--- | :--- | :--- |
| `ErrNotFound` | Target entity does not exist | 404 |
| `ErrInvalidInput` | Caller-supplied parameters violate domain rules | 422 |
| `ErrRequestKeyConflict` | Idempotency key reused with a different `Spec` | 422 |
| `ErrOptimisticLock` | Concurrent state modification detected via CAS | None; the scheduler logs it |
| `ErrConflict` | Action is disallowed in the entity's current state | Not used yet; intended as 409 |
| `ErrInvalidTransition` | Illegal lifecycle state change | Not used yet; intended as 409 |

### Design Trade-off
- `ValidationError` and `ConflictError` wrap a caller-facing English message while implementing `Unwrap() error` to return `ErrInvalidInput` or `ErrConflict`.
- **Why**: Outer layers check categories cleanly with `errors.Is(err, domain.ErrInvalidInput)` without importing HTTP status codes into the domain layer or matching brittle error strings.

## 2. Capability-Driven Extensibility (`types.go`)

The types in this section define the vocabulary for supporting several machines. `Platform` and `PlatformAuto` are in use today. `BackendKind` and `Capabilities` are defined but not consumed yet, because the server uses a single `local` runner.

### No Hardcoded Concrete Machines in `domain`
- `Platform` defines only a single engine-level sentinel, `PlatformAuto` (`"auto"`).
- Concrete machine identifiers (`"local"`, `"lab-node-1"`, `"lab-node-2"`, `"kaggle"`, `"colab"`, etc.) are **not** closed enums in `internal/domain`; each runner reports its own identifier at runtime.
- `BackendKind` separates a machine instance ID from its executor driver family, so that multiple machines (e.g., two Slurm clusters) can reuse the same executor implementation with zero code changes.

### `Capabilities` Over Platform Name Switches
Instead of branching on names like `if platform == "lab-node-1"` or `if platform == "kaggle"`, each registered machine will declare explicit behavioral flags in `Capabilities`:
- `ExclusiveTiming`: trusted timing runs require exclusive access to the machine.
- `FreeSlotOnCollect`: compute slot is released once remote execution finishes.
- `AsyncRemoteCancel`: running remote jobs accept asynchronous cancellation requests.
- `RetryCollectOnUnknown`: runs ending in `StateUnknown` may still retry result collection.
- `AllowCloseUnconfirmed`: stuck `StateUnconfirmed` runs may be closed manually by cancellation.
- `SupportsDrive` / `SupportsExternalFiles`: declares support for external cloud drive mounts or dataset pre-fetching.

**Design goal**: Adding a new machine of an existing driver family should require only a registration entry; adding an entirely new cloud provider should require only a new `internal/executor/<kind>` package, leaving `internal/domain`, `internal/store`, `internal/scheduler`, and `internal/api` unchanged.

### Dual-Track Lifecycle Model
Remote execution (`RunState`) and local artifact collection (`ResultState`) are tracked as independent axes so that logs and partial outputs can still be collected when a remote job fails, times out, or is cancelled. Artifact collection is not implemented yet: the scheduler sets `ready` when a run succeeds and `unavailable` when it fails.

### Two-Stage Submission Validation
1. **Stateless domain validation (`Spec.Validate()`, implemented)**: Enforces syntax and platform-agnostic invariants (`RequestKey` length 1–180, non-blank `Experiment`/`Title`, `Resource` in `{cpu, gpu}`, pinning restricted to trusted timing runs, valid target syntax `[a-z0-9][a-z0-9_-]{0,63}`, empty `Options.Accelerator`, `Options.PollMinutes >= MinPollMinutes`).
2. **Catalog-aware validation (planned)**: Will verify that pinned or allow-listed machine IDs exist among the registered machines and satisfy the required `Capabilities`. Until then these requests are accepted and run on `local`.

## 3. Minimal `Run` Aggregate (`run.go`)

For the initial vertical slice, `Run` carries only the active fields needed end-to-end (`ID`, `Experiment`, `Title`, `ResearchID`, `Platform`, `Resource`, `Timing`, `State`, `Result`, `Events`, `Logs`, plus store-managed `RowVersion` and audit timestamps). All methods use pointer receivers (`*Run`) consistently, capping timelines at `MaxEvents` (150) and captured output at `MaxLogs` (50). Additional lifecycle fields are added incrementally as remote backends are integrated.
