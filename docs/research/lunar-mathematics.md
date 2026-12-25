# Lunar mathematics: sources

**Modern:** ELP 2000-82B (IMCCE), <https://ftp.imcce.fr/pub/ephem/moon/elp82b/>. README read 2026-12-25:
- Semi-analytical theory; constants fitted to JPL DE200/LE200; arguments from ELP 2000-85.
- Chapront-Touzé & Chapront, A&A 124, 50 (1983); A&A 190, 342 (1988).
- 36 series files (longitude, latitude in arcseconds; distance in km): main problem ELP1-3, then
  Earth figure, planetary, tidal, Moon figure, relativistic and solar eccentricity perturbations.
- Arguments, constants and coordinate systems are in the notice `elp82b.ps`. **Not yet read.**
- No licence or usage terms in the README.

Evection, variation, annual equation and latitude terms are not separate formulas in ELP: they are
individual terms of the main-problem series, identified by their multipliers of D, l′, l, F.

**Traditional:** Surya Siddhanta gives the Moon one correction only (manda, II.29-45): no evection,
variation or annual equation. Latitude: I.68-70 and II.57 (chord of distance from the node).

**Do not** transcribe Meeus ch. 47 or `soniakeys` tables: both are secondary truncations of ELP.
