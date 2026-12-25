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

## Month-start rule `sankranti-civil-v0` (hypothesis, from S5)
- Makara (Magh): at or after sunset → next day, else same day.
- Karka (Shrawan): before sunrise → previous day, else same day.
- Other ten: the day runs from true local midnight to true local midnight (miśramāna).

Sunrise/sunset: Kathmandu 27.7172 N 85.324 E, low-precision solar formula (a few minutes).

## Conversion (needs a table `F(y,m)`)
- AD→BS: last `(y,m)` with `F ≤ date`; day = date − F + 1. BS→AD: `F(y,m) + day − 1`, reject day > length.
- Table order of authority: primary publication > verified secondary > computed (`provisional`).
- Each row: value, source ID, status, dataset version, rule version, margin in minutes.

## Accuracy and limits
1295/1308 (1975-2083), 988/996 (2001-2083), 168/168 (2070-2083), 36/36 (2081-2083).
The 13 misses are all within 25 minutes of a boundary. The shape of the rule was first noticed in the same
data and then found stated in S5, so these figures are not an out-of-sample test.
Valid test ahead: a printed calendar we have not used, above all the nine dates in the discrepancy report.

## Verification and tests
`go run ./cmd/monthrules` (package `internal/research/monthrules`) is written from S1 and shares no code
with the engine. Its cases are in `tests/unit/research`.
Cases: 2082 Magh 1 = 2026-01-15 (sankranti 21:10 on the 14th, after sunset);
2078 Shrawan 1 = 2021-07-16 (sankranti 04:59 on the 17th, before sunrise); 2083-01-01 = 2026-04-14.

## Proposed module (not to be built before review)
`internal/engine/{ephemeris (per profile), sankranti, civilrule (versioned), calendar (published + computed),
provenance}`; pure Go, no Gin or database imports; the current modules move onto it only once it passes.
