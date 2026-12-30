# Development commands. Keep the syntax compatible with GNU Make 3.81, the
# version that ships with macOS.

.PHONY: check fmt fmt-check vet test db-up

# Run every check required before a commit. This is the first target, so a
# plain "make" runs it too.
check: fmt-check vet test

# Rewrite Go files in the standard format.
fmt:
	gofmt -s -w .

# List badly formatted Go files and fail if there are any. Changes nothing.
fmt-check:
	test -z "$$(gofmt -s -l . | tee /dev/stderr)"

vet:
	go vet ./...

# Load .env in the same shell as the tests: without the database URL the
# PostgreSQL tests are skipped. Needs a running database, see db-up.
test:
	set -a && . ./.env && set +a && go test -race ./...

# Start PostgreSQL and wait until it is healthy.
db-up:
	docker compose up -d --wait
