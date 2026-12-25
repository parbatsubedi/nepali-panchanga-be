# BS calendar data sources (researched 2026-12-25)

No data is imported yet.

## Candidates
| Source | Years (BS) | Stated license | Notes |
| --- | --- | --- | --- |
| [sambat](https://github.com/rjach/sambat) `data/calendar.csv` | 1975-2083 | Apache-2.0 | Evidence level per year. 2081-2083 verified against panchangs, 101 consensus, 5 disputed |
| [Miti](https://miti.yarsahimalaya.com/source) | 2001-2083 | CC BY 4.0 (visible credit and link) | Says transcribed from published calendars; hosts the 2083 national panchang PDF |
| [medic/bikram-sambat](https://github.com/medic/bikram-sambat) | 1970-2090 | Apache-2.0 | No provenance found; no Baisakh 1 dates in the file used |
| [nepali-datetime](https://github.com/amitgaru/nepali-datetime) | 1975-2100 | GitHub: Apache-2.0, PyPI: MIT | No per-year provenance seen |
| [npdatetime](https://docs.rs/crate/npdatetime/0.2.4) | 1975-2099 | MIT (from search result, not checked) | 2082 and 2083 differ from the other sources |

Official publisher: Nepal Panchanga Nirnayak Bikas Samiti, https://npns.gov.np
(connection reset from this machine, so not read directly).

## Comparison
- Miti and sambat: identical for all 83 shared years.
- Miti and nepali-datetime: identical. Miti and medic: differ only in 2062.
- sambat's disputed years: 1989, 1991, 1993, 2004, 2062.
- Both sambat and Miti chain correctly (Baisakh 1 + year length = next Baisakh 1).
- Agreement is weak evidence: the tables copy each other.
- Not verified here: the 2083 month lengths against the official PDF pages.

## Check against calculated sankranti (profile drik-lahiri-v1)
Month start date minus the Nepal-time date of the Sun entering the rashi:

| | -1 day | same day | +1 day |
| --- | --- | --- | --- |
| Miti, 996 months | 4 | 725 | 267 |
| sambat, 1308 months | 14 | 976 | 318 |

- No month is off by more than a day.
- Every -1 case has the sankranti between 00:00 and 02:52.
- The best single time-of-day cutoff (18:45) predicts only 812 of 996 Miti
  months (82%). The engine therefore cannot generate or settle BS month lengths.
- In 1989, 1991, 1993 and 2062 the disputed month boundary follows an evening sankranti.

## Future years
medic, nepali-datetime and npdatetime agree on 2084-2090 except 2087. This is
not independent confirmation, and published years have contradicted earlier
projections (sambat: 12 of 20 tables were wrong about 2083).

## Also useful for B6
The [2083 national panchang PDF](https://miti.yarsahimalaya.com/data/patro/2083.pdf)
(27 image pages) prints tithi end times, sunrise, sunset and graha longitudes.
It gives official fixtures for validating the engine.

## Recommendation
1. Import sambat 1975-2083 as the primary dataset, keeping its license and
   evidence levels, and record Miti as a cross-check with visible credit.
2. Treat "verified" as upstream's claim until checked here.
3. 2084 onwards: provisional only.
