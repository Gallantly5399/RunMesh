# RunMesh

RunMesh is a Go orchestrator for running compute experiments across heterogeneous backends behind a single localhost HTTP API.

## Quick Start

Start the minimal local server:

```sh
go run ./cmd/runmesh -port 8080
```

Submit a local Python script (`task.py` inside `/path/to/task-dir`):

```sh
curl -sS -X POST http://127.0.0.1:8080/api/runs \
  -H "Content-Type: application/json" \
  -d '{
    "requestKey": "smoke-001",
    "experiment": "CHECK-001",
    "title": "Local smoke test",
    "resource": "cpu",
    "sourceDir": "/path/to/task-dir"
  }'
```

Inspect run status and captured logs:

```sh
curl -sS http://127.0.0.1:8080/api/runs
```

## Documentation

See [docs/README.md](docs/README.md) for architecture notes, domain design, and the HTTP API reference.
