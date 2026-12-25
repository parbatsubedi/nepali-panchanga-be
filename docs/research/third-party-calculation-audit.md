# Third-party calculation audit (stage 1-2, 2026-12-25)

## Dependency chain

```
ΔT (Espenak-Meeus) ─┐
VSOP87D.ear ────────┼─► Sun ─┐
meeus/nutation ─────┘        ├─► drik sunrise ─► udaya tithi ─► patro day/month ─► festivals
meeus obliquity ─────────────┘        ▲                ▲
meeus/moonposition ─► Moon ─► moonrise, drik elements  │
Surya Siddhanta Sun, Moon (ours) ─► default elements ──┘─► lunar month (adhik, kshaya)
internal/engine: own Surya Siddhanta Sun + Spencer-1971 sunrise ─► BS month lengths
```

Two findings:
1. **The default (`surya`) profile is a hybrid.** Its elements are traditional, but the instant they
   are read at (sunrise) and the rise/set times are modern.
2. **There are two sunrise formulas.** The BS calendar uses a low-precision series
   (`engine/civil.go`); the panchanga uses `panchanga/riseset.go`. They can disagree.

## Inventory

| Calculation | Code | Method | Original source | External dependency | Replacement | Validation |
|---|---|---|---|---|---|---|
| Sun longitude, distance (drik) | `astronomy/meeus` | VSOP87D + FK5, aberration | Bretagnon & Francou 1988 | `VSOP87D.ear` data; our evaluator | None needed for code; corrections need a primary source | Horizons |
| Moon position | `astronomy/meeus` | Truncated ELP-2000/82 | Chapront-Touzé & Chapront 1983, 1988 (via Meeus ch. 47) | `soniakeys/meeus` moonposition | Own evaluator over ELP files | Horizons |
| Nutation | same | 1980-era series (Meeus ch. 22, unchecked) | not read | `soniakeys/meeus` nutation | IAU 2000B or 2000A tables | IERS tables, SOFA values |
| Obliquity | same | mean + Δε | not read | `soniakeys/meeus` | IERS (IAU 2006) polynomial + Δε | Published check values |
| Ayanamsa | `astronomy/ayanamsa.go` | Lahiri + precession | Indian Astronomical Ephemeris (not read) | none | Cite primary | IAE tables |
| ΔT | `astronomy/timescale.go` | Espenak-Meeus polynomials | NASA eclipse site (not re-read) | none (copied coefficients) | Cite primary | IERS observed ΔT |
| Sidereal time | `panchanga/riseset.go` | IAU 1982-style GMST + Δψ cos ε | attributed to Meeus ch. 12, unchecked | none | IERS Eq. 5.15, 5.32 | SOFA values |
| Sunrise, sunset | `panchanga/riseset.go` | altitude root, h0 −0.8333° | USNO definitions | the four rows above | Follows automatically | Horizons, USNO |
| Moonrise, moonset | same | h0 = 0.7275π − 34′ | USNO definitions | Moon, nutation | same | same |
| BS sunrise | `engine/civil.go` | Spencer 1971 series | Spencer, *Search* 2(5) (not read) | none | Use one sourced method | As sunrise |
| Traditional Sun, Moon | `astronomy/suryasiddhanta`, `engine/sun.go` | mean + manda | Surya Siddhanta I-II | none | Unify the two copies (apsis 77.12 vs 77.130) | Worked examples, printed patro |
| Tithi, nakshatra, yoga, karana, rashi, boundaries, lunar month | `panchanga` | angle divisions, root solving | definitions; Surya Siddhanta II.64-69 (not yet checked) | longitudes above | None for code; cite verses | Boundary tests |

Removing `soniakeys` needs exactly three replacements: Moon, nutation, mean obliquity. All are used
only in `astronomy/meeus/meeus.go`.
