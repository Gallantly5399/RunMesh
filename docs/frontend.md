# Web Console (`frontend/`)

The RunMesh web console is a minimal React 18 + TypeScript + Vite single-page application designed to grow incrementally alongside the Go backend.

## Architecture & Request Flow

```mermaid
flowchart LR
    Browser["Browser"]
    Vite["Vite Dev Server (:5173)"]
    GoAPI["Go HTTP Server (:8080)"]
    Dist["frontend/dist (static assets)"]

    Browser -- "Dev mode: hot reload" --> Vite
    Vite -- "Proxy /api/*" --> GoAPI
    Browser -- "Built mode: / and /api/*" --> GoAPI
    GoAPI -. "os.DirFS(-web-dir)" .-> Dist
```

### Two Serving Modes
1. **Development mode (`npm run dev`)**: Vite serves the React app on `http://127.0.0.1:5173` with instant hot reload and proxies `/api/*` requests to the Go server on `http://127.0.0.1:8080` (configurable via `GO_API_ORIGIN`).
2. **Single-port built mode (`npm run build`)**: Vite compiles TypeScript and bundles static assets into `frontend/dist/`. When `cmd/runmesh` detects `index.html` in `-web-dir` (default `frontend/dist`), Go serves both the React app at `/` and the REST API at `/api/*` on `http://127.0.0.1:8080`.

### Why `os.DirFS` Instead of Mandatory `embed.FS` Initially
Keeping `frontend/dist/` out of Git while passing an optional `fs.FS` via `api.WithWebFS` allows `go test ./...` and `go build ./cmd/runmesh` to succeed immediately on a fresh clone without requiring Node.js first. A build-tagged `embed.FS` bundle can plug into the exact same `WithWebFS` option later when packaging Docker images.

### Security & Type Alignment
- `frontend/src/api.ts` mirrors the JSON contract of `internal/domain` (`Spec`, `Run`, `Event`).
- `internal/api`'s `localhostGuard` verifies both `Host` and `POST` `Origin` headers against localhost (`127.0.0.1`, `localhost`, `::1`), blocking cross-site browser requests while allowing both `http://127.0.0.1:8080` and `http://127.0.0.1:5173`.
