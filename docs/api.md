# HTTP API Reference (`internal/api`)

All endpoints bind to localhost (`127.0.0.1` / `localhost` / `::1`) only. Requests with non-localhost `Host` headers receive `403 Forbidden`. All `POST` endpoints require `Content-Type: application/json`, and when an `Origin` header is present it must be an `http://` localhost origin.

## Endpoints (Minimal Vertical Slice)

| Method & Path | Description | Success Status |
| :--- | :--- | :--- |
| `GET /` | Optional built React web console (when `-web-dir` contains `index.html`) | `200 OK` |
| `GET /api/health` | Liveness probe returning `{"status":"ok"}` | `200 OK` |
| `POST /api/runs` | Validate and enqueue an experiment run idempotently by `requestKey` | `202 Accepted` |
| `GET /api/runs` | List up to 200 of the most recent runs, ordered newest-first | `200 OK` |
| `GET /api/runs/{id}` | Fetch one run with its events and captured logs | `200 OK` |

## Example: Submit a Local Run

```json
{
  "requestKey": "smoke-001",
  "experiment": "CHECK-001",
  "title": "Minimal local execution",
  "resource": "cpu",
  "sourceDir": "/absolute/path/to/task-dir",
  "options": {
    "entry": "task.py"
  }
}
```

## Error Mapping

| Domain Error | HTTP Status |
| :--- | :--- |
| Malformed JSON body | `400 Bad Request` |
| Non-localhost `Host` or disallowed `Origin` | `403 Forbidden` |
| `domain.ErrNotFound` | `404 Not Found` |
| Missing `application/json` on `POST` | `415 Unsupported Media Type` |
| `domain.ErrInvalidInput` / `domain.ErrRequestKeyConflict` | `422 Unprocessable Entity` |
