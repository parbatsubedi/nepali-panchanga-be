# Tithi validation (2026-12-25, profiles `drik-lahiri-v1` and `surya-siddhanta-bija-v1`)

## Results
| Check | Reference | Result |
|---|---|---|
| Where a drik tithi ends, 120 instants 1900-2100 | JPL Horizons | Moon−Sun within 11.78″ of the 12° multiple (about 23 s), mean 2.26″ |
| Continuity and length, every tithi 1975-2099 (46382) | definition | no gap or skipped number; 20.04 to 26.80 h |
| Sunrise tithi names (`surya`) against Hamro Patro | public app | 2080: 355/365; 2082: 365/365; 2083: 365/365 |
| Displayed end times (`drik`) against Hamro Patro | public app | 12 days within 7 min |
| Any approved panchanga | printed or official | **not done** |

## The two methods disagree on about one day in eleven
Tithi in force at Kathmandu sunrise, `surya` against `drik`:

| AD years | Days | Differ | `surya` skipped / repeated tithis |
|---|---|---|---|
| 1920-1959 | 14610 | 9.3% | 573 / 340 |
| 1980-2039 | 21915 | 9.4% | 847 / 499 |
| 2060-2099 | 14610 | 9.3% | 575 / 343 |

The app shows traditional names with modern times, so on many such days the name and the time do not
match each other. `/api/panchanga/at` can likewise return a tithi whose shown span excludes the instant.

## Confidence
| What | Status |
|---|---|
| Modern tithi boundaries | **Astronomically checked** against an independent ephemeris |
| Traditional sunrise tithi names, recent years | **Compared, unverified**: agrees with a public app; 2083 is not independent (the correction was chosen knowing it) |
| Traditional names, other years | **Unverified** |
| Traditional boundary times | **Unverified**; no longer displayed |
| Agreement with the official panchanga | **Unknown** |

## Limits
- UTC clock times for future years depend on predicted ΔT. The Horizons checks use TT and exclude it.
- The 120 instants sample the range; they are not every boundary.
