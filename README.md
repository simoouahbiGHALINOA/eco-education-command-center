# eco-education-command-center

An offline Go operations dashboard for cohort attendance, course capacity, and actionable learner/course risk signals.

## What it does

`internal/commandcenter.Aggregate` validates a point-in-time education snapshot and returns stable summaries:

- Cohort size and present/absent/excused counts, with attendance calculated as present ? (present + absent); excused sessions are excluded.
- Course enrollment, remaining seats, and utilization, including visible over-capacity courses.
- Risk signals for cohort attendance below 75%, learners attending fewer than half of at least two recorded sessions, courses at capacity, and over-capacity courses.
- Duplicate IDs, unknown learners/cohorts, duplicate learner-session records, invalid statuses, and negative capacities are rejected.

The engine is a deterministic library with no database or network dependency. Input snapshots can be supplied by an importing service; this repository does not persist student records.

## Run

```powershell
go run ./cmd/demo
```

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Architecture

See [docs/architecture.md](docs/architecture.md). The static project overview is [docs/index.html](docs/index.html).
