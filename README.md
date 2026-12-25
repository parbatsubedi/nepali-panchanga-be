# nepali-panchanga-be (PatroSetu backend)

```sh
make run     # listens on :8080
make test
curl 'http://localhost:8080/api/v1/astronomy/positions?at=2026-04-14T06:00:00%2B05:45'
```

Environment: `HTTP_ADDR` (`:8080`), `APP_ENV`, `LOG_LEVEL`, `SHUTDOWN_TIMEOUT` (`10s`).

## Calculation profile `drik-lahiri-v1`
- Sun: full VSOP87D, FK5 correction, nutation, aberration.
- Moon: Meeus chapter 47 (truncated ELP-2000/82) plus nutation.
- Geocentric apparent longitudes; mean Lahiri ayanamsa.
- Against JPL Horizons at 26 instants, 1900-2100: Sun within 0.1″, Moon within 9″.

## Panchanga
`GET /api/v1/panchanga/day?date=2026-04-14` and `GET /api/v1/panchanga/at?at=...`,
optionally with `lat`, `lon`, `tz`. Dates are AD until the BS calendar (B4).
- Each element starts and ends on the first whole second it holds.
- Rise and set: upper limb, 34' refraction, sea level (elevation is ignored).
- Against JPL Horizons: element boundaries within 5″ of angle at 24 instants;
  Sun and Moon rise/set agree to Horizons' 1 minute resolution.
- `vara` is the weekday of the AD date, counted from sunrise.

## Calendar and patro
- `GET /api/v1/calendar/convert?ad=2026-04-14` or `?bs=2083-01-01`
- `GET /api/v1/patro/day?bs=2083-01-01`
- `GET /api/v1/patro/month?year=2083&month=1`
- `GET /api/v1/patro/year?year=2083`

BS years 1975-2090; 2084 on are provisional. Events, muhurta and the printed
panchanga exist for 2083 only, credit मिति (Yarsa Himalaya), CC BY 4.0.

**Calculated and published panchanga differ.** For 2083 at Kathmandu the udaya
tithi agrees on 331 of 365 days, and tithi end times differ by -5.8 to +7.5 h.
Show `published` where it exists. The cause is not yet confirmed (B6).

## Limitations
- Not verified against any official Nepali Panchanga.
- ΔT uses the Espenak-Meeus polynomials. It is a prediction for future years, and
  runs a few seconds high for the 2020s. Longitude tests use TT, so they exclude it.
- UTC is treated as UT1 (under 0.9 s difference).
