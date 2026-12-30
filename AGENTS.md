# RunMesh Agent Guidelines

## Language Policy
- Write all repository content in English: code, identifiers, comments, logs, API error messages, UI text, documentation, branch names, and Git commit messages.

## Git Workflow & Commit Convention
- **Branch isolation**: Never edit or commit directly on `main`. Before making any repository change, create and switch to a dedicated English branch named `<type>/<short-topic>` (e.g., `feat/domain-state-machine`, `chore/agents-guidelines`) and commit only on that branch.
- **Pull request gate**: Push only the current non-`main` topic branch, and open a pull request against `main` once the verification gate passes. Never push to `main`, force-push, merge a pull request, or enable auto-merge. The repository owner reviews and merges every pull request.
- **Conventional Commits**: Format every commit message in English as `<type>(<scope>): <imperative lowercase summary>` (allowed types: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`; subject under 72 characters, no trailing period). Keep each commit atomic (one logical change).
- **Agent co-author trailer**: Append a blank line and the matching GitHub `Co-authored-by` trailer at the end of every agent-authored commit:
  - Claude: `Co-authored-by: Claude <81847+claude@users.noreply.github.com>`
  - Codex: `Co-authored-by: Codex <267193182+codex@users.noreply.github.com>`
  - Gemini: `Co-authored-by: Gemini <200291788+gemini-code-assist@users.noreply.github.com>`
- **Repository hygiene**: Keep credentials, `.env` files, local database files, `.console/`, `results/`, and personal hostnames or legacy local paths out of Git.

## Architecture & Go Standards
- **Package boundaries**: Keep `cmd/runmesh` thin (flags, wiring, graceful shutdown). Keep `internal/domain` free of third-party, database, HTTP, or OS I/O dependencies. Isolate each execution backend (`local`, `slurm`, `kaggle`, `colab`) under `internal/executor/` behind a shared interface.
- **Error handling**: Wrap errors with `%w` to preserve error chains; inspect errors with `errors.Is` and `errors.As`. Handle every returned error explicitly.
- **Concurrency & context**: Pass `context.Context` as the first argument across I/O, database, and background loops. Keep method receiver types consistent per type, and pass structs containing `sync.Mutex` or `sync.WaitGroup` by pointer only.
- **Testing**: Write colocated table-driven tests (`t.Run`) in `*_test.go`. Inject interfaces and fakes at external boundaries (CLI, SSH, Docker, clock).

## Verification Gate
Before finishing any Go change or committing on a branch:
1. Run `gofmt -s -w .` and verify `gofmt -l .` returns empty.
2. Run `go vet ./...` with zero warnings.
3. Run `go test -race ./...` with all tests passing.
4. Verify `git status` and `git diff` contain only intended, English-only changes on a non-`main` branch.

## Documentation (Diátaxis)
Use a flat `docs/<topic>.md` layout with a `docs/README.md` index grouped by Diátaxis quadrant (create each file only when its content exists; introduce a subdirectory only when a topic grows into a multi-file series):
- **Tutorial / Quick Start**: root `README.md` (end-to-end onboarding).
- **Explanation**: focused architecture and module design docs such as `docs/architecture.md`, `docs/domain.md`, `docs/storage.md`, `docs/scheduler.md` (update whenever a module is added or redesigned).
- **Reference**: `docs/api.md`, `docs/config.md` (HTTP API, CLI flags, and configuration contracts).
- **How-to Guides**: task-oriented operational guides such as `docs/docker.md` and `docs/backends.md`.
