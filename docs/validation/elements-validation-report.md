# Nakshatra, yoga, karana and rashi validation (2026-12-25)

## Modern (`drik`) boundaries against JPL Horizons
40 instants per element, 1900-2100 (`tests/unit/element`). Tithi: [tithi report](tithi-validation-report.md).

| Element | Module | Worst distance from the boundary |
|---|---|---|
| Nakshatra | `internal/modules/nakshatra` | 5.4″ |
| Yoga | `internal/modules/yoga` | 6.2″ |
| Karana | `internal/modules/karana` | 6.7″ |
| Moon rashi | `internal/modules/rashi` | 5.5″ |
| Sun rashi | `internal/modules/rashi` | 0.1″ |

Each also runs through 2026 in order with no gap.

**Not covered:** the Lahiri ayanamsa is applied to both sides, so these checks say nothing about it
(karana excepted, which does not use it). Nutation is the library's on both sides. Nakshatra pada has
no separate check.

## What the app shows by default is the traditional method
These four elements' names and times are `surya`, **which nothing independent has checked**. Only tithi
has modern times. At Kathmandu sunrise, 2000-2039 (14610 days), `surya` and `drik` differ on:

| Nakshatra | Yoga | Karana | Moon rashi | Sun rashi |
|---|---|---|---|---|
| 8.2% | 8.7% | 18.8% | 3.7% | 1.1% |
