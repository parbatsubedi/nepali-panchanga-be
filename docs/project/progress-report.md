# NepaliPanchanga progress report, 2026-12-25

## Summary
The calculated patro works end to end, from engine to website. None of it has been checked against an
official panchanga, so it is not ready to be presented as authoritative. The larger platform (users,
Kundali, bookings, payments) has not been started.

## By phase
| Phase | State | What is left |
|---|---|---|
| 1. BS civil calendar | Built | Official data to verify month lengths; all dates are provisional |
| 2. Tithi engine | Built | - |
| 3. Tithi and calendar validation | Partly | Astronomy checked; no official patro compared |
| 4. Nakshatra, yoga, karana, rashi, vara, sunrise, sunset | Built | Traditional values unchecked |
| 5. Observances | Partly | Muhurta and most brata; review by a pandit |
| 6. Patro website | Mostly built | English, sitemap (city and method choice added) |
| 7. Platform | Kundali chart built; rest not started | Users, documents, pandit and puja booking, samagri, payments, notifications |

Before launch, also not started: caching, rate limiting, metrics, Nginx. A database is not set up;
calendar values are calculated, with a file for verified corrections.

## What works today
- **Own BS calendar engine** (Surya Siddhanta Sun and sankranti rule).
- **Panchanga:** tithi, nakshatra, pada, yoga, karana, Sun and Moon rashi, vara, sunrise, sunset,
  moonrise, moonset, lunar month with adhik and kshaya.
- **Nine grahas** with speed and retrograde; lagna through the API.
- **Kundali:** houses, navamsa and Vimshottari dasha from modern positions, and a printable china; no interpretation.
- **Festivals and ekadashi** by rule, plus fixed national dates.
- **API:** day, month, year, date conversion, panchanga at an instant, grahas, astronomy positions.
- **Website:** today, month, day (tithi timeline, grahas, calculation note), festivals, converter.

## Accuracy evidence
| Check | Result |
|---|---|
| Tithi boundaries against JPL Horizons (120) | within 11.8 arcseconds, about 23 seconds of time |
| Nakshatra, yoga, karana, rashi boundaries (modern) against Horizons | within 6.7 arcseconds |
| Five planets against Horizons (20 dates, 1900-2100) | within 0.5 arcseconds |
| Daily tithi against Hamro Patro, BS 2080 and 2082 | 355/365 and 365/365 |
| Festival dates against Hamro Patro, BS 2079 and 2081 | 69/69 and 72/72 listed observances |
| Month starts against Hamro Patro, BS 2084 | 5/12; ours one day later in the other 7 |

Hamro Patro is a comparison, not an official source. The traditional correction was chosen knowing
2083, so that year is not counted. Rahu, Ketu and lagna have no outside comparison. Details are in
`docs/validation/`.

## Known limits
- Tithi names are traditional and their times modern, so they can disagree on a day.
- Nakshatra, yoga, karana and rashi shown by default are traditional and compared with nothing.
- Planets are modern positions, not Surya Siddhanta ones.

## Waiting on the owner
1. An approved printed or official patro, to verify dates.
2. A muhurta text or a pandit.
3. Terms from IMCCE: the planet and Sun data (VSOP87D, in the repository and pushed) state no licence.
   The request drafted for the Moon data has not been sent and does not yet mention VSOP87D.
4. A check of whether the GitHub repositories are public; older backend commits still hold the
   removed third-party calendar data.

## Size and tests
- Backend: about 3,600 lines of Go, 41 test functions, all passing.
- Website: 9 tests, passing when last changed.
- Both repositories are on GitHub.
