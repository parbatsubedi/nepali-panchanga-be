# PatroSetu backend: requirements

## Goal
Accurate, traceable Nepali patro and panchanga API: BS/AD dates, tithi and all
panchanga degrees, for past and future dates. Phases: `docs/project/roadmap.md`.

## Stack
Go, Gin, PostgreSQL, GORM, Redis (from B7), log/slog, OpenAPI, SQL migrations, Docker, Nginx.

## Constraints
- Separate repos for backend and frontend; never a monorepo.
- Go is the only source of domain calculations.
- Astronomy and calendar domain code imports neither Gin nor GORM.
- Never invent historical BS month lengths; projections are provisional, never official.
- Civil date and astronomical instant are distinct types; store instants in UTC.
- Udaya tithi, tithi at an instant and tithi at midnight are never interchanged.
- Calculation profiles and datasets are immutable and versioned.
- Nepali patro elements default to Surya Siddhanta with bija; drik is optional.
- Do not claim a generic ephemeris reproduces official Nepali Panchanga.
- Check licenses of ephemeris code and calendar data before use.
  Swiss Ephemeris is AGPL or commercial.
- Redis is a cache only.
- Modular monolith; no microservices, RabbitMQ or Kubernetes.

## Acceptance criteria
- Every result carries dataset version, calculation profile and engine version.
- Same inputs and versions give the same output.
- Each phase meets its "Done when" line in the roadmap.

## Independent calculation engine (research stage)
- Own, source-traced mathematics; GitHub code and data are never authority. Primary sources first.
- No production engine code until the research in `docs/research` is reviewed. Profiles are immutable and versioned.
- Report per stage: established, primary-confirmed, derived, secondary, uncertain, discrepancies, next.

