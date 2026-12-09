# Education Command Center Architecture

## Purpose

The command center turns one validated education snapshot into operational summaries and risk signals. It is an offline domain library, not a student-record system: callers own data collection, authorization, persistence, and privacy controls.

## Domain flow

1. Callers construct `commandcenter.Snapshot` from cohorts, course offerings, and dated attendance records.
2. `Aggregate` validates unique cohort/course IDs, learner membership, non-negative capacity and enrollment, attendance references, statuses, and one attendance record per learner/cohort/date.
3. Cohort aggregates count present, absent, and excused entries. Attendance rate is `present / (present + absent)`; excused entries do not affect the denominator. No eligible sessions produces a zero rate without a cohort attendance warning.
4. Course aggregates calculate available seats (`capacity - enrolled`) and utilization. Overbooking is reported rather than rejected so operations staff can act on it.
5. Risk signals flag cohort attendance below 75%, an individual below 50% attendance with at least two eligible sessions, a full course, or an over-capacity course. Critical over-capacity signals sort before warnings; all results have deterministic IDs/order.

## Packages

- `internal/commandcenter`: typed inputs, validation, aggregation, risk classification.
- `cmd/demo`: reproducible sample snapshot and console output.
- `docs/index.html`: static GitHub Pages overview; no learner data or runtime API.

## Boundaries

The engine stores no state and makes no network calls. It does not infer a learner's identity beyond the opaque ID provided by the caller. Thresholds are explicit policy defaults and should be reviewed by the deploying institution before operational use.
