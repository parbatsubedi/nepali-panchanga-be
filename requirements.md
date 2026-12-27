# NepaliPanchanga backend: requirements

## Goal
Accurate, traceable Nepali patro and panchanga API: BS/AD dates, tithi and all
panchanga degrees, for past and future dates. Phases: `docs/project/roadmap.md`.

## Stack
Go, Gin, PostgreSQL, GORM, Redis (from B7), log/slog, OpenAPI, SQL migrations, Docker, Nginx.

## Constraints
- Separate repos for backend and frontend; never a monorepo.
- Go is the only source of domain calculations.
- Astronomy and calendar domain code imports neither Gin nor GORM.
- BS dates are calculated by `internal/engine`; unverified values are provisional, never official.
- Civil date and astronomical instant are distinct types; store instants in UTC.
- Udaya tithi, tithi at an instant and tithi at midnight are never interchanged.
- Calculation profiles and month rules are immutable and versioned.
- Nepali patro elements default to Surya Siddhanta with bija; drik is optional.
- Do not claim a generic ephemeris reproduces official Nepali Panchanga.
- Check licenses of ephemeris code and calendar data before use.
  Swiss Ephemeris is AGPL or commercial.
- Redis is a cache only.
- Modular monolith; no microservices, RabbitMQ or Kubernetes.

## Acceptance criteria
- Every result carries calendar rule version, calculation profile and engine version.
- Same inputs and versions give the same output.
- Each phase meets its "Done when" line in the roadmap.

## Independent calculation engine
- Own, source-traced mathematics. No third-party calendar dataset or app output in the product or tests.
- Primary sources first. Profiles and rules are immutable and versioned.
- Report per stage: established, primary-confirmed, derived, secondary, uncertain, discrepancies, next.
