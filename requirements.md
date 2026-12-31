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
- Rahu Kaal, Abhijit and Choghadiya follow customary weekday tables, not a primary source.
- Each kundali request (name, father’s name, birth place, date, time) is kept in PostgreSQL; the chart is not.
- Fit days are all calculated; each list shows its measured agreement, with the published list beside it (2082, 2083). Marriage and other ceremony rules need a jyotishi to approve them.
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

## Puja calling and messaging
- Accounts only by Google sign-in or mobile number; email verified; production refuses disposable addresses.
- Contacts by username (request and accept); users make groups from their contacts.
- Audio/video calls with no time limit via self-hosted LiveKit; group size bounded by `max_members` and server capacity.
- Content end-to-end encrypted by the app with post-quantum key agreement; server holds public keys and ciphertext only.
- PostgreSQL through GORM with SQL migrations; the patro API still runs without it.

## Language
Responses follow `Accept-Language` (`ne` or `en`, default English): names, messages and verification email/SMS.

## Access
- Roles `user` and `admin`; routes check permissions. Only administrators upload the official panchanga
  and assign roles. The first administrator is made on the server (`make admin user=<name>`).
