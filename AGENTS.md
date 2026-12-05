# AGENTS.md

## Layout

- The root is not a Go module or workspace. There are eight independent modules: `domain-events/`, `observer-pattern/`, `semaphore-pattern/`, `fan-out-fan-in-pattern/`, `capital-gains/`, `fibonacci/`, `region/`, and `studies/`. Run Go commands from inside one module (`cd domain-events && go run .`); root-level `go test ./...` fails with "directory prefix . does not contain main module".
- Module paths are bare (`domain-events`, `observer-pattern`, `semaphore-pattern`, `fan-out-fan-in-pattern`, `capital-gains`, `fibonacci`, `region`, `studies`), so imports like `domain-events/domain/entity` resolve only inside that module.
- `domain-events` is hexagonal: `domain/{entity,port}` owns the model and outgoing interfaces, `service` is the application layer that depends only on ports, `adapter/{db,sns,pubsub}` implements those ports, and `main.go` is the composition root. Never import `adapter/...` from `domain/` or `service/`.

## Commands

- `domain-events`: `cd domain-events && go run .` prints the event flow. Go 1.27.1; uses `github.com/google/uuid`.
- `observer-pattern`: `cd observer-pattern && go run .` prints observer updates. Go 1.27.1.
- `semaphore-pattern`: `cd semaphore-pattern && go run .` uses Go 1.27.1. It launches goroutines; a buffered `chan struct{}` caps concurrent access and `sync.WaitGroup` lets `main` exit cleanly when all finish. A `time.Sleep` inside the protected section makes runs slow by design.
- `fan-out-fan-in-pattern`: `cd fan-out-fan-in-pattern && go run .` runs both examples (`errgroup.go` and `channel.go`) that fan out three fake external calls with different result types and join all values.
- `capital-gains`: `cd capital-gains && go run . --file <arquivo.json>` (CLI via `cobra`, flag `--file/-f`) reads stock operations, calculates capital gains, and writes a processed file. Hexagonal: `internal/domain/stocks` (rules) and `internal/infra/files` (I/O). Has tests (`go test ./...`), `Makefile`, and `Dockerfile`. Go 1.23.2; external dep `github.com/spf13/cobra`.
- `fibonacci`: `cd fibonacci && go run .` prints the smallest missing positive integer for a few sample slices.
- `region`: `cd region && go run .` compares fake `Region` values and prints equality/subregion results.
- `studies`: `cd studies && go run .` experiments with goroutines (`GOMAXPROCS`, `sync.WaitGroup`) printing letters concurrently.
- `capital-gains` is the only module with tests and a `Makefile`; the others have no tests, CI workflows, formatter, or lint config. `go test ./...` inside a module without tests reports `[no test files]`.

## Conventions

- Use Conventional Commits for commit messages (`feat:`, `fix:`, `docs:`, `chore:`, `refactor:`, `test:`, etc.).

## Gotchas

- `adapter/pubsub.InMemoryEventPublisher` dispatches asynchronous events (currently `OrderCreated`) in goroutines and exposes `Wait()`; `main` calls it before exiting or their output can be lost. `port.EventPublisher` intentionally does not include `Wait()`.
- `domain-events/docs/context.mmd` is a Mermaid C4 sketch with Java/Angular/SQL boxes; it does not describe this Go demo. Trust the Go sources. The old PlantUML sprites and legend were dropped because Mermaid C4 does not support them.
