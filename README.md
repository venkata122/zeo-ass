# Native Durable Execution Engine

A durable execution engine written in Go that ensures workflows can resume from the point of failure without re-executing completed effects.

## Features
- **Durability**: Checkpoints step results to SQLite. Resumes from the last successful step on restart.
- **Concurrency**: Supports parallel execution of steps using `errgroup`.
- **Type Safety**: Uses Go Generics for the `Step[T]` primitive.
- **No DSL**: Workflows are written in standard Go code.

## Architecture
- **DurableContext**: Wraps `context.Context` and manages the SQLite connection and sequence tracking.
- **Step Primitive**: Handles caching (memoization) and persistence of results.
- **SQLite**: Stores step status (`PENDING`, `COMPLETED`, `FAILED`), output, and errors.

## Usage

### 1. Build and Run
```bash
go run main.go -id my-workflow-1
```

### 2. Simulate Crash & Resume
The engine uses a local SQLite file (`workflow.db`) to store state.
If you kill the process (Ctrl+C) during execution and run it again with the same `-id`, it will skip completed steps.

### 3. Clean Run
To start fresh, use the `-clean` flag or delete `workflow.db`.
```bash
go run main.go -id my-workflow-1 -clean
```

## Example: Employee Onboarding
The included example (`examples/onboarding`) demonstrates:
1. Sequential step (Create Record)
2. Parallel steps (Provision Laptop, Provision Access)
3. Sequential step (Send Email)

## Concurrency
Parallel steps are handled using `errgroup`. We use WAL mode in SQLite to handle concurrent writes safely.

## Automatic Sequence IDs
The engine uses an atomic counter in the `DurableContext` to generate sequential IDs if not provided. For parallel steps, explicit IDs are recommended to ensure deterministic resumption.
