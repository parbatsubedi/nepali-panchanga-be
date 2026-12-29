# Backend roadmap

Backend first. Frontend work starts after B5. Each phase ends runnable and tested.
Status: B0 to B5 done. B3 (graha) done except traditional (Surya Siddhanta) planet positions. B6 started: the traditional
method is the default. B8 started: festival rules. B4 is calculated by
`internal/engine`; PostgreSQL waits until verified corrections need storing.

## B0: Skeleton
- Go module, Gin, config, slog with request ID, error envelope, graceful shutdown.
- `GET /api/health`, Makefile, Dockerfile.
- No Postgres or Redis yet.
- Done when: server starts, health passes, `go test ./...` passes.

## B1: Sun and Moon degrees
- `Ephemeris` interface, so the source can be replaced without touching domain code.
- Julian day, UTC/TT conversion with a ΔT model.
- Apparent tropical longitude of Sun and Moon, ayanamsa (Lahiri), sidereal longitude.
- Calculation profile and engine version on every result.
- Done when: longitudes match JPL Horizons fixtures within 15 arcseconds (1900-2100).

## B2: Panchanga elements
Tithi lives in `internal/modules/panchanga` with the other elements.
All with index, degrees, start and end instant (root solving, 360° wraparound):
- Tithi: (Moon - Sun) / 12°, with paksha.
- Nakshatra and pada: sidereal Moon / 13°20' and / 3°20'.
- Yoga: (sidereal Sun + sidereal Moon) / 13°20'.
- Karana: (Moon - Sun) / 6°.
- Rashi of Sun and Moon: sidereal longitude / 30°.
- Vara, sunrise, sunset, moonrise, moonset.
- Values at any instant and at local sunrise (udaya), kept separate.
- Done when: every boundary is tested just before, at and after; sunrise within 1 minute of reference.

## B3: Graha positions
- Mars, Mercury, Jupiter, Venus, Saturn, Rahu, Ketu: sidereal longitude, rashi,
  nakshatra, daily speed, retrograde flag. Lagna for a given time and place.
- Done when: positions match Horizons fixtures (Rahu/Ketu against the node formula).

## B4: BS civil calendar
Data research runs in parallel from B0, because it has no code dependency.
- Source, provenance, license and coverage for BS year data; status per year
  (verified, consensus, disputed, provisional).
- Versioned dataset in PostgreSQL with migrations; AD to BS and BS to AD.
- Projected future years marked provisional. Never invent month lengths.
- Done when: every month and year boundary in the covered range round-trips.

## B5: Patro API
- Daily, monthly and yearly patro joining BS date with B2/B3 results.
- Location parameter (default Kathmandu), historical timezone via `Asia/Kathmandu`.
- OpenAPI spec published.
- Done when: a full BS month returns BS/AD date, udaya tithi, all elements and degrees.

## B6: Validation
- Fixtures from published Nepali Panchangas; discrepancy report per element.
- Decide whether a second, traditional calculation profile is needed.
- Done when: differences are documented and each result carries a confidence status.

## B7: Hardening
- Redis cache (core calculation works without it), pool limits, rate limiting,
  worker and job table for precomputation, metrics, pprof, Nginx.

## B8: Traditional observances
- Adhik/kshaya maas, sankranti, brata, festival rules, muhurta. Needs expert review.

## Later
Frontend patro, then users, documents and storage, Kundali, pandit, puja booking,
samagri, payments, notifications.

## C: Puja calling and messaging
Built: accounts, devices, prekeys, encrypted relay, pujas, calls, WebSocket. Next: the mobile app,
push notifications, TURN and TLS deployment, signed membership changes, load test, security review.
