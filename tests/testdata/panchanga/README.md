# JPL Horizons fixtures (retrieved 2026-12-25, https://ssd.jpl.nasa.gov/api/horizons.api)
- `horizons_riseset.csv`: topocentric rise and set, `R_T_S_ONLY=TVH` (refracted
  upper limb), 1 minute steps, sea level.
- `horizons_boundaries.csv`: apparent geocentric longitudes of Sun and Moon at
  boundary instants found by our solver. `sidereal_offset` (ayanamsa plus
  nutation) and `target` come from our engine, so this checks positions and
  solving, not the ayanamsa.

`horizons_tithi.csv`: at 120 instants (1900-2100) where our drik tithi ends, the geocentric apparent
Moon minus Sun ecliptic longitude from Horizons (500@399, quantity 31, TT), retrieved 2026-12-25.
