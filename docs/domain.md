# Domain Model (`internal/domain`)

`internal/domain` defines the shared vocabulary, error taxonomy, and pure business invariants of RunMesh with zero external dependencies.

## 1. Error Taxonomy (`errors.go`)

All layers share six sentinel errors:

| Sentinel | Meaning | Typical Outer Mapping |
| :--- | :--- | :--- |
| `ErrNotFound` | Target entity does not exist | HTTP 404 |
| `ErrInvalidInput` | Caller-supplied parameters violate domain rules | HTTP 422 |
| `ErrConflict` | Action is disallowed in the entity's current state | HTTP 409 |
| `ErrRequestKeyConflict` | Idempotency key reused with a different `Spec` | HTTP 422 |
| `ErrOptimisticLock` | Concurrent state modification detected via CAS | HTTP 409 |
| `ErrInvalidTransition` | Illegal lifecycle state change | HTTP 409 / internal error |

### Design Trade-off
- `ValidationError` and `ConflictError` wrap a caller-facing English message while implementing `Unwrap() error` to return `ErrInvalidInput` or `ErrConflict`.
- **Why**: Outer layers check categories cleanly with `errors.Is(err, domain.ErrInvalidInput)` without importing HTTP status codes into the domain layer or matching brittle error strings.

## 2. Core Types & Spec Validation (`types.go`)

### Typed String Enums
`Platform`, `Resource`, `RunState`, `Stage`, `ResultState`, and `ConnectionState` are defined as named string types rather than untyped strings or integer iota enums.

- **Why string-backed**: Preserves readable, API-compatible JSON values (`"queued"`, `"gpu"`, `"colab"`) without custom marshal boilerplate.
- **Why distinct named types**: Prevents accidentally passing a `Resource` where a `Platform` is expected at compile time, and allows attaching cohesive helpers (`Platform.IsConcrete()`, `Platform.DisplayName()`).

### Dual-Track Lifecycle Model
Remote execution (`RunState`) and local artifact collection (`ResultState`) are tracked as independent axes so logs and partial outputs can still be collected when a remote job fails, times out, or is cancelled.

### Pure `Spec.Validate()`
`Spec.Validate()` enforces stateless submission invariants without performing filesystem or database I/O:
- `RequestKey` must be 1–180 characters.
- `Experiment` and `Title` must be non-blank.
- `Resource` must be `cpu` or `gpu`.
- Pinning a concrete `Platform` is restricted to trusted timing runs (`Timing: true`).
- `Options.Platforms` may contain only concrete platforms.
- `Options.Accelerator` must remain empty (chosen by the scheduler).
- `Options.PollMinutes`, when non-zero, must be at least `MinSlurmPollMinutes` (2).
