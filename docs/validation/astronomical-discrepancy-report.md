# Astronomical discrepancies

| Item | Size | Status |
|---|---|---|
| Drik Sun vs Horizons | within 0.1″ (26 instants) | Accepted |
| Drik Moon (library) vs Horizons | within 9″ (about 18 s of tithi time) | ELP measured below |
| Drik boundaries vs Horizons | within 5″ of angle | Accepted |
| Sun apsis: `suryasiddhanta` 77.12° vs `engine` 77.130° | 0.01° | Fix in a new profile |
| BS sunrise vs panchanga sunrise | one month start of 1512 (2093 Magh) | Unified in `sankranti-civil-v1` |
| Traditional vs modern sunrise | not measured | Needs implementation |

Constants are never changed only to match one printed calendar.

## ELP 2000-82B (2026-12-25, `go run ./cmd/elpcheck -data <dir>`)
All 37872 terms.

| Comparison | Result |
|---|---|
| Authors' check values, 1828-2047 (notice table H) | within 26 m; unexplained (gap 10) |
| JPL Horizons apparent longitude, 26 instants 1900-2100 | within 1.40″ (current library: 8.98″) |
| JPL Horizons latitude, same | within 0.10″ |
| Error by epoch | 0.05″ near 1975-2000, 0.64″ at 1900, 1.40″ at 2100 |

The comparison takes nutation from the current library; JPL is the reference. The planned 1″ target is
**not met after about 2075**. Likely causes, not yet separated: the DE200 fit, and the older precession
constant (5029.0966″ against 5028.796″ per century).

| Truncation threshold | Terms | Worst longitude change |
|---|---|---|
| 0.0001″ | 10148 | 0.010″ |
| 0.001″ | 3143 | 0.063″ |
| 0.01″ | 1047 | 0.400″ |

## Own obliquity and sidereal time (`internal/engine/astro`)
| Comparison with JPL Horizons | Result |
|---|---|
| Obliquity (IAU 2006 mean + library Δε), 10 instants 1900-2100 | within 0.052″ |
| Apparent sidereal time, 5 instants 1900-1961 | within 0.23″ (0.015 s of time) |

Sidereal time is not tested after 1961, where Horizons' "UT" becomes UTC. Not yet used by the app.
