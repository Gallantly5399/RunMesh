# RunMesh

A local compute job orchestrator written in Go for scheduling, monitoring, and collecting experiment runs across heterogeneous backends.

## Roadmap

- [x] Repository setup and coding guidelines
- [ ] Core domain models and run state machine (`internal/domain`)
- [ ] Normalized SQLite store with optimistic locking (`internal/store`)
- [ ] Priority scheduler, slot accounting, and backoff (`internal/scheduler`)
- [ ] REST API and embedded React console (`internal/api`, `frontend/`)
- [ ] Compute backends (`internal/executor`)
  - [ ] Local Docker
  - [ ] Slurm (SSH)
  - [ ] Kaggle
  - [ ] Google Colab
- [ ] Docker packaging and GitHub Actions CI

## License

MIT