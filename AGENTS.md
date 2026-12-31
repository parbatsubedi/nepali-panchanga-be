# AGENTS.md (backend)

Read `requirements.md` first. B0-B2, B4 and B5 are built; later paths are planned.

## Layout
- `cmd/api`, `cmd/worker`: entry points
- `internal/modules/<feature>`: controller, service, repository, domain
- `internal/platform`: config, database, cache, logger, middleware, lifecycle, errors
- `tests/unit/<module>`: one package alone; `tests/feature/<area>`: across modules or HTTP
- `tests/testdata/<module>`: fixtures; `migrations/`, `docs/` (index: `docs/README.md`)

## Feature → File Map
| Feature | Path | Phase |
| --- | --- | --- |
| Entry point | `cmd/api/main.go` | B0 |
| Router, health, shutdown | `internal/platform/server` | B0 |
| Config, logging, envelope, middleware | `internal/platform/{config,logger,response,middleware}` | B0 |
| Sun/Moon degrees, ΔT, ayanamsa, profile | `internal/modules/astronomy` | B1 |
| Ephemeris (VSOP87D + Meeus) | `internal/modules/astronomy/meeus` | B1 |
| Positions endpoint | `internal/modules/astronomy/httpapi` | B1 |
| JPL fixtures | `tests/testdata` | B1 |
| Element checks against JPL | `tests/unit/element` | B6 |
| API contract | `docs/api/openapi.yaml` | B1 |
| Graha degrees | `internal/modules/astronomy` | B3 |
| Shared element types and boundary solver | `internal/modules/element` | B2 |
| Tithi / nakshatra and pada / yoga / karana / rashi | `internal/modules/{tithi,nakshatra,yoga,karana,rashi}` | B2 |
| Day composition, vara, method, lunar month | `internal/modules/panchanga/{service,method,names}.go` | B2 |
| Sunrise, sunset, moonrise, moonset | `internal/modules/panchanga/riseset.go` | B2 |
| Rahu Kaal, Abhijit, Choghadiya (`timings` in the day) | `internal/modules/panchanga/timings.go` | - |
| Day and instant endpoints | `internal/modules/panchanga/httpapi` | B2 |
| Surya Siddhanta longitudes | `internal/modules/astronomy/suryasiddhanta` | B6 |
| Method choice (surya default, drik) | `internal/modules/panchanga/method.go` | B6 |
| BS calendar engine (Sun, sankranti, month rule) | `internal/engine` | B4 |
| Check engine against a printed calendar | `cmd/bsverify` | B6 |
| Own obliquity and sidereal time (not wired in yet) | `internal/engine/astro` | B6 |
| Research check of the ELP Moon theory (data kept outside the repo) | `cmd/elpcheck` | B6 |
| Docker | `Dockerfile`, `docker-compose.yml` | B0 |
| Festival rules and dates | `internal/modules/festivals` (lunar rules in `rules.go`, fixed BS dates in `data/fixed_dates.csv`) | B8 |
| Lunar month (adhik/kshaya) | `internal/modules/lunarmonth` | B4 |
| Grahas and lagna (`GET /api/graha`) | `internal/modules/graha`, `panchanga/graha.go`, `astronomy/vsop87` | B3 |
| Birth chart (`POST /api/kundali`: Surya Siddhanta Sun, Moon, panchanga, dashas; drik others and lagna) | `internal/modules/kundali` | - |
| Official panchanga: PDF reader (learned glyph shapes, no OCR), checks, approval (`/api/official`) | `internal/modules/official/{page,glyph,row,service}.go`, `data/glyphs.json`, `httpapi/`, `cmd/api/almanac.go` |
| Patro day/month/year, eras | `internal/modules/patro` | B5 |
| Convert and patro endpoints | `internal/modules/patro/httpapi` | B5 |
| AD↔BS conversion over engine years | `internal/modules/calendar` | B4 |
| Verified month starts (override the engine) | `internal/modules/calendar/{verified.go,data/verified.csv}` | B4 |
| Places of Nepal (`GET /api/locations`): 7 provinces, 77 districts, 753 local levels; needs the database | `internal/modules/location`, `migrations/0004_locations.sql` | B5 |
| Calling wiring (on when `DATABASE_URL` is set) | `internal/calling`, `cmd/api/puja.go` | C |
| Sign-up (Google, phone + email codes), devices, sessions | `internal/modules/identity` | C |
| Roles and permissions (`user`, `admin`; `/api/admin/*`, `api role`, `make admin user=x`) | `internal/modules/identity/roles.go`, `identity/httpapi/roles.go`, `cmd/api/role.go` | C |
| Calling codes (`GET /api/country-codes`, `users.country_code`) and activity record (`/api/me/activity`, `/api/admin/activity`, kept 1 year) | `internal/modules/identity/{countries,activity}.go`, `migrations/0008_country_codes_activity.sql` | C |
| Chart analysis (karaka, avastha, dignity, vargas, bhava, ashtakavarga, shadbala, bhava bala) | `internal/modules/kundali/{analysis,ashtakavarga,strength}.go` | - |
| Chart reading (favourable things, running dasha, 56 questions, doshas, gochar, ghat chakra; wording in `ne.json`) | `internal/modules/kundali/reading` | - |
| A day's lagna and navamsa times (`GET /api/lagna`, for patrikas) | `internal/modules/kundali/lagna.go` | - |
| Patrika sentences (names filled in on the device) | `internal/modules/patrika` | - |
| Dream and mole meanings (`GET /api/beliefs/:topic`, our own text) | `internal/modules/belief` | - |
| Kundali milan (`POST /api/kundali/milan`, Ashtakoota of 36) | `internal/modules/kundali/milan.go` | - |
| Kundali request record (name, father, birth place and time; not the chart) | `internal/modules/kundali/{request.go,store}`, `migrations/0009_kundali_requests.sql` | - |
| Gotra, pravar and surnames (`GET /api/gotras`, community list) | `internal/modules/gotra` | - |
| Fit days (`GET /api/sait`): all calculated (`ceremonies.go`); printed lists are test data only | `internal/modules/sait`, fixtures `tests/fixtures/sait` | - |
| Rashifal (`GET /api/rashifal`, gochar rules for day, month, year) | `internal/modules/rashifal` | - |
| Public key directory and prekeys | `internal/modules/keys` | C |
| Conversations, encrypted message relay, blocks | `internal/modules/chat` | C |
| Contacts by username; user groups | `internal/modules/{contacts,group}` | C |
| Push notifications (content-free, Firebase) | `internal/modules/push`, `internal/platform/fcm` | C |
| Pujas, roles, invites | `internal/modules/puja` | C |
| Audio/video calls (LiveKit) | `internal/modules/call`, `internal/platform/livekit` | C |
| WebSocket `/api/ws` | `internal/modules/realtime` | C |
| Email validity and disposable list, email/SMS, Google tokens | `internal/platform/{mailcheck,notify,google}` | C |
| Database, migrations | `internal/platform/database`, `migrations/` | C |
| API and encryption protocol | `docs/api/calling.md`, `docs/security/e2ee.md` | C |
| Calling, real-time and WSS technology list | `docs/realtime.md` | C |

- Language (`Accept-Language: ne|en`): `internal/platform/locale` — add every new API message to `messages.go` (a test enforces it). Nginx: `deploy/nginx/`.

## Commands
- Run: `make run`
- Build: `make build`
- Test: `make test` (skips database tests) · `make test-db` (throwaway Postgres in Docker)
- Lint: `make lint`
- Docker: `make up`, `make down`, `make logs` (one compose file: API, Postgres, LiveKit, pgAdmin on 5051; secrets in `.env`, see `.env.example`)
- Capacity limits and scaling ladder: `docs/project/scaling.md` (`DB_MAX_CONNS`, `WS_MAX_SOCKETS`)
- API docs: `docs/api/` (OpenAPI, Postman, `inbox-flow.md`); test keys for Postman: `cmd/devkeys`
- Secrets in `.env` are sealed: `make encrypt`; read one with `make show name=X`; start with `make up|tunnel|run`, not bare compose (`internal/platform/sealed`, `cmd/api/secrets.go`; key in `~/.config/nepali-panchanga/`)
- Logs: JSON, one line per request with client IP, device (User-Agent), error code and cause; saved to `storage/logs/api.log`
- Public address: `make tunnel` (ngrok + `deploy/tunnel/nginx.conf`; `NGROK_AUTHTOKEN`, `NGROK_DOMAIN` in `.env`)
- Uploads: administrators only (needs accounts); data in `DATA_DIR` (Docker volume `data`); needs `poppler-utils`

## Conventions
- API base path is `/api`, with no version prefix while the project is being built.
- All test files live under `tests/`, never beside the code.
- Controller → Service → Repository; domain code is pure.
- Interfaces only at real boundaries (ephemeris, cache, storage).
- Pass `context.Context` through all layers.
- Responses: `{success, message, data, meta}`; errors add `error.code`.
- No AI attribution in commits.
- Names are readability first: `user` not `u`, `request` not `req`, `database` not `db`, receivers like
  `chatService`, plurals for collections. Keep `err`, `ctx`, `ok`, `i`, `id`, `t`. Do not rename
  old code in unrelated changes.

## Research
`docs/research/` (sources, BS calendar, methods, open questions), `docs/mathematics/bs-conversion.md`,
`docs/validation/verification.md`. Go only: no scripts in other languages in the repo.
No third-party calendar data or code as authority; `soniakeys/meeus` remains only in
`astronomy/meeus` until replaced.
