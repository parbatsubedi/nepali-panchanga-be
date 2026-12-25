# Lunar mathematics: sources

**Modern: ELP 2000-82B.** Provenance and terms: [elp2000-82b-provenance.md](elp2000-82b-provenance.md).
Section numbers are those of the authors' notice.

## Foundations
- Semi-analytical theory: the Moon's motion solved as trigonometric series (main problem: Sun, Earth,
  Moon as points) plus perturbation series (§3).
- Perturbations: Earth figure (J2, J3), planets (from VSOP80), tides, Moon figure, relativity, solar
  eccentricity. Poisson series carry a factor t or t².
- Constants of the theory §6; then fitted over one century to JPL DE200/LE200 (§7). Arguments from
  ELP 2000-85. Papers: §10.

## Files, units, frame, time
| Files | Content | Units |
|---|---|---|
| 1-3 | Main problem: longitude, latitude, distance; 4 multipliers, amplitude, 6 derivatives | ″, ″, km |
| 4-36 | Perturbations in the same triple order: multipliers, phase, amplitude, period | phase in °, period in years |

- Time: TDB, Julian centuries from JD 2451545.0.
- Natural frame: inertial mean ecliptic of date and a departure point; rotation to the J2000 ecliptic
  and FK5 equator in §8.
- Geocentric, geometric. Light time, nutation and aberration are **not** included.

## Precision and limitations
- Truncation level PREC drops smaller terms (§9). Measured effect is in the discrepancy report.
- Fitted to DE200 (1981), over one century: error against modern ephemerides grows away from 2000.
- The notice states no overall accuracy figure.

## Terms of the Moon's motion
Evection, variation and annual equation are individual main-problem terms, identified by their
multipliers of D, l′, l, F.

**Traditional:** Surya Siddhanta gives the Moon one correction only (manda, II.29-45): no evection,
variation or annual equation. Latitude: I.68-70 and II.57.
