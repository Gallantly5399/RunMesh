# RunMesh Documentation

Documentation in this repository follows the [Diátaxis](https://diataxis.fr/) framework using a flat `docs/<topic>.md` layout. Each file is added alongside its corresponding module.

## Explanation
- [Architecture](architecture.md) — System layers, package boundaries, and dependency direction.
- [Domain Model](domain.md) — Core vocabulary, error taxonomy, capability-driven design, and `Run` aggregate (`internal/domain`).
- [Web Console](frontend.md) — React + Vite development proxy, Go static serving, and security boundary (`frontend/`).

## Reference
- [HTTP API](api.md) — REST endpoints, request/response formats, and status codes (`internal/api`).

## How-to Guides
*(Added as deployment and remote backend integrations are implemented.)*
