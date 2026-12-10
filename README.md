# Physics Engine

A simple, extensible 2D physics engine written in Go, paired with an [Ebitengine](https://ebitengine.org/) visual demo.

## Structure

- `engine/` — Pure Go physics core with zero rendering dependencies (SI units: meters, seconds, m/s², `+Y` pointing up).
- `cmd/demo/` — Ebitengine visual frontend for observing and interacting with the simulation.

## Running the Demo

```bash
go run ./cmd/demo
```

## Running Tests

```bash
go test ./...
```
