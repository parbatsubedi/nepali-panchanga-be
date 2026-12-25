# BS conversion: definition and requirements (Stage 2, for review)

## Definitions
- `λ(t)` Sun's true sidereal longitude, degrees; `t` instant (UT).
- Sankranti `t_k`: the instant `λ(t) = 30k` (k = 0 Mesha/Baisakh ... 11 Meena/Chaitra).
- `F(k)` first civil date (Nepal) of the month; month length `F(k+1) - F(k)` days.

## Solar longitude (S1)
`d` = civil days since the Kali epoch, midnight at Ujjain, JD 588465.5; `d = JD + 75.7683/360 - 588465.5`.
Mean `L = 360 frac(4,320,000 d / 1,577,917,828)`.
Apsis `A = frac(1,955,880,000 × 387 / 4,320,000,000) × 360 + 387×360 d / (1000 × 1,577,917,828)` = 77.130° at Kali.
Epicycle `p = 14 - |sin(L-A)|/3` degrees; `λ = L - asin(p/360 × sin(L-A))`, sines from the 24-value table
(radius 3438, step 225′, linear interpolation). Root: bisection, ±3 days, 40 iterations (< 1 µs).

## Month-start rule `sankranti-civil-v1` (hypothesis, from S5)
- Makara (Magh): at or after sunset → next day, else same day.
- Karka (Shrawan): before sunrise → previous day, else same day.
- Other ten: the day runs from true local midnight to true local midnight (miśramāna).

Sunrise/sunset: Kathmandu 27.7172 N 85.324 E, low-precision solar formula (a few minutes).

## Conversion
- AD→BS: last month start `≤ date`; day = date − start + 1. BS→AD: start + day − 1; reject day > length.
- Years 1975-2100. Every year is `provisional`, with its rule version and each month's margin in minutes.

## Accuracy and limits
Not verified against a primary publication (see `../validation/verification.md`). While the rule was
being found it was compared with a third-party month table, since removed: 1293 of 1308 month starts
agreed for BS 1975-2083 and all 168 for 2070-2083. The rule's shape was first noticed in that
comparison and then found stated in S5, so this is not an independent test.

## Implementation and tests
`internal/engine`: standard library only. Sunrise and sunset are passed in by `modules/calendar`, which
uses the panchanga's own (`panchanga/riseset.go`), so v1 differs from v0 in one month start: 2093 Magh
(2037-01-14, not 01-15; margin 1 minute). `sun.go` (longitude, sankranti), `civil.go` (sunrise, sunset,
month-start rule), `calendar.go` (years). Cases in `tests/unit/engine`: 2082 Magh 1 = 2026-01-15
(sankranti after sunset); 2078 Shrawan 1 = 2021-07-16 (before sunrise); 2083-01-01 = 2026-04-14.

## Limits
The sankranti is Surya Siddhanta
without a documented local-time (deshantara) convention beyond Ujjain mean time.
