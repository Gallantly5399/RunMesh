# RunMesh

RunMesh is a Go orchestrator for running compute experiments across heterogeneous backends behind a single localhost HTTP API and React web console.

## Quick Start

### 1. Build the Web Console (one-time)

```sh
cd frontend && npm ci && npm run build && cd ..
```

### 2. Start RunMesh

```sh
go run ./cmd/runmesh -port 8080
```

Open `http://127.0.0.1:8080` in your browser to submit local Python runs and watch live status and logs.

*(For frontend hot-reload development, run `go run ./cmd/runmesh -port 8080` in one terminal and `cd frontend && npm run dev` in a second terminal, then open `http://127.0.0.1:5173`.)*

### 3. Or Submit via `curl`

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

## Documentation

See [docs/README.md](docs/README.md) for architecture notes, domain design, web console setup, and the HTTP API reference.
