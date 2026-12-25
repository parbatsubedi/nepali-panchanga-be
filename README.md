# nepali-panchanga-be (PatroSetu backend)

```sh
make run     # listens on :8080
make test
make up      # Docker Compose, on 127.0.0.1:8081 (API_PORT to change)
curl 'http://localhost:8080/api/astronomy/positions?at=2026-04-14T06:00:00%2B05:45'
```

Environment: `HTTP_ADDR` (`:8080`), `APP_ENV`, `LOG_LEVEL`, `SHUTDOWN_TIMEOUT` (`10s`).

## Astronomy profile `drik-lahiri-v1`
- Sun: full VSOP87D, FK5 correction, nutation, aberration.
- Moon: Meeus chapter 47 (truncated ELP-2000/82) plus nutation.
- Geocentric apparent longitudes; mean Lahiri ayanamsa.
- Against JPL Horizons at 26 instants, 1900-2100: Sun within 0.1″, Moon within 9″.

## Panchanga
`GET /api/panchanga/day?date=2026-04-14` and `GET /api/panchanga/at?at=...`,
optionally with `lat`, `lon`, `tz`. Dates are AD until the BS calendar (B4).
- Each element starts and ends on the first whole second it holds.
- Rise and set: upper limb, 34' refraction, sea level (elevation is ignored).
- Against JPL Horizons: element boundaries within 5″ of angle at 24 instants;
  Sun and Moon rise/set agree to Horizons' 1 minute resolution.
- `vara` is the weekday of the AD date, counted from sunrise.

## Calendar and patro
- `GET /api/calendar/convert?ad=2026-04-14` or `?bs=2083-01-01`
- `GET /api/patro/day?bs=2083-01-01`
- `GET /api/patro/month?year=2083&month=1`
- `GET /api/patro/year?year=2083`

BS years 1975-2100. 2084 on are calculated by `go run ./cmd/bsgen`, not
published, and marked provisional. Events, muhurta and the printed
panchanga exist for 2083 only, credit मिति (Yarsa Himalaya), CC BY 4.0.

## Festivals
`festivals` is calculated from rules for every year; `events` is the published
2083 list. Rules are reckoned at Kathmandu with the Surya method and do not say
which days are government holidays. They match 57 of 57 shared names in 2083
(tuned on that year) and all 83 dates sampled from Hamro Patro for 2080-2082 (one rule was
adjusted on them). Fixed-date observances are rows in
`internal/modules/festivals/data/fixed_dates.csv`.

## Calculation methods
`method=surya` (default) is Surya Siddhanta with bija: tithi, nakshatra, yoga,
karana, rashi and lunar month. It reproduces the published 2083 tithi. `method=drik`
uses modern apparent positions. Sunrise, sunset, moonrise and `degrees` are
always drik. See `docs/validation/method-comparison.md`.

## Limitations
- Not verified against any official Nepali Panchanga.
- ΔT uses the Espenak-Meeus polynomials. It is a prediction for future years, and
  runs a few seconds high for the 2020s. Longitude tests use TT, so they exclude it.
- UTC is treated as UT1 (under 0.9 s difference).
