# nepali-panchanga-be (NepaliPanchanga backend)

```sh
make run     # listens on :8080
make test
make up      # API, Postgres and LiveKit; API on 127.0.0.1:8081 (API_PORT to change)
curl 'http://localhost:8080/api/astronomy/positions?at=2026-04-14T06:00:00%2B05:45'
```

Before the first `make up`: `cp .env.example .env` and set its three secrets.

Only administrators may upload the official panchanga. Register on the website, then make that
account the first administrator: `make admin user=<username>`.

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

BS years 1975-2100 are calculated by `internal/engine` (Surya Siddhanta sankranti and a civil
month-start rule, `docs/mathematics/bs-conversion.md`). Dates are provisional until a month start from
an approved patro is added to `internal/modules/calendar/data/verified.csv`; none has been yet. Published events, holidays and muhurta are not included.

## Festivals
`festivals` is calculated from rules for every year. Rules are reckoned at Kathmandu with the Surya
method and do not say which days are government holidays. Fixed-date observances are rows in
`internal/modules/festivals/data/fixed_dates.csv`.

## Calculation methods
`method=surya` (default) is Surya Siddhanta with bija: tithi, nakshatra, yoga,
karana, rashi and lunar month. Tithi names are traditional but their start and end times are
drik, so on a few days (18 in 2083) the sunrise tithi is shown as already ended. `method=drik`
uses modern apparent positions. Sunrise, sunset, moonrise and `degrees` are
always drik.

## Calls and messaging
Accounts, end-to-end encrypted messaging, pujas and audio/video calls: see
[docs/api/calling.md](docs/api/calling.md) and [docs/security/e2ee.md](docs/security/e2ee.md).

## Limitations
- Not verified against any official Nepali Panchanga.
- ΔT uses the Espenak-Meeus polynomials. It is a prediction for future years, and
  runs a few seconds high for the 2020s. Longitude tests use TT, so they exclude it.
- UTC is treated as UT1 (under 0.9 s difference).

## Secrets in `.env`

Passwords and tokens in `.env` are encrypted (ML-KEM-768 with AES-256-GCM) and
look like `NAME=enc:v1:...`. The key is `~/.config/nepali-panchanga/master.key`.
Back it up: without it the values cannot be recovered.

**Add or change one credential**

1. In `.env`, write it in plain text: `SMTP_PASSWORD=the-new-value`
2. Run `make encrypt`. Only plain values are encrypted; sealed ones are left alone.

For a variable that is not one of the built-in secrets, name it:
`make encrypt name=MY_API_TOKEN`. To be used by a container, it must also be
listed under `environment:` in `docker-compose.yml`.

**Read a value you forgot** (printed in your terminal only)

```bash
make show name=SMTP_PASSWORD   # one
make show                      # all
```

**Start the server** with `make up`, `make tunnel` or `make run`. They decrypt for
that run only. Plain `docker compose up` would pass the encrypted text through.

Never put real values in `.env.example`: git tracks it.

## Logs

One JSON line per event. A request's line has `request_id` (also sent back as the
`X-Request-ID` header), `route`, `status`, `duration_ms`, and when it fails
`error_code` and, for unexpected errors, `error`. Request bodies and query strings
are not logged. In development, unsent email and SMS codes are.

They are also saved in `storage/logs/api.log`, which you can open in any editor.
At 10 MB it becomes `api.log.1` and a new one starts. Start with `make up`,
`make tunnel` or `make run`: they create the folder with the right permissions.

