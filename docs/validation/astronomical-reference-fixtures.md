# Reference fixtures

| Set | Oracle (independent of our code) | Covers | State |
|---|---|---|---|
| `tests/testdata/astronomy` | JPL Horizons | Sun, Moon longitude and latitude, 1900-2100 | Present |
| `tests/testdata/panchanga/horizons_boundaries.csv` | JPL Horizons | Element boundaries (drik) | Present |
| `tests/testdata/panchanga/horizons_riseset.csv` | JPL Horizons | Sun and Moon rise/set | Present |
| `tests/testdata/engine/horizons_earth.csv` | JPL Horizons | Obliquity, sidereal time | Present |
| Nutation | IAU SOFA published check values (site pages not found on 2026-12-25) | Own nutation | Needed |
| Traditional Sun, Moon, sunrise | Worked examples in the text; a printed Nepali patro | Past, current, future; several places | Needed |
| BS month starts | Printed approved calendar, `cmd/bsverify` | BS months | Needed |

A new formula gets its oracle before its code. A library we are removing may be compared with, but
never counts as verification.
