# Feature Rollout Evaluator

This service evaluates feature flags for users using attribute segments, activation windows, and deterministic weighted allocation. It also validates and imports rollout configuration and records evaluation decisions for audit use.

Run `go run ./cmd/rollout-demo` for a small example. Use `go test ./...`, `go build ./...`, and `go vet ./...` for the full local checks.
