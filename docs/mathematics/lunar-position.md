# Lunar position (ELP 2000-82B)

Implemented for research in `cmd/elpcheck`; the application still uses `soniakeys/meeus`.

## Arguments (§7, fitted to DE200/LE200; arcseconds, t in Julian centuries TDB)
```
W1 = 218°18′59.95571″ + 1732559343.73604t −  5.8883t² + 0.006604t³ − 0.00003169t⁴
W2 =  83°21′11.67475″ +   14643420.2632t  − 38.2776t² − 0.045047t³ + 0.00021301t⁴
W3 = 125°02′40.39816″ −    6967919.3622t  +  6.3622t² + 0.007625t³ − 0.00003586t⁴
T  = 100°27′59.22059″ +  129597742.2758t  −  0.0202t² + 0.000009t³ + 0.00000015t⁴
ϖ′ = 102°56′14.42753″ +        1161.2283t +  0.5327t² − 0.000138t³

D = W1 − T + 180°    l′ = T − ϖ′    l = W1 − W2    F = W1 − W3    ζ = W1 + 5029.0966t
```
Perturbation files use only the linear parts of D, l′, l, F, ζ, T and the planets (table F).

## Series (§2.2)
```
files 1-3    Σ A sin|cos(i1·D + i2·l′ + i3·l + i4·F)         cos for distance
files 4-36   Σ A sin(Σ multipliers·arguments + phase)
```
Main-problem amplitudes are corrected for the fit (§7):
`A + δA`, `δA = −m·k·δν/ν + (B1 + 2αB5/3m)·δn′/ν + (B2δΓ + B3δE + B4δe′)/206264.81`,
where `k = B1 + 2αB5/3m` (plus `2A/3m` for distance), `m = n′/ν`, `α = a0/a′`.

## Coordinates (§8)
```
V = W1 + Σ longitude series      U = Σ latitude series      r = Σ distance series
longitude of date = V + pA,   pA = 5029.0966t + 1.1120t² + 0.000077t³ − 0.00002353t⁴
```
J2000 rectangular coordinates use Laskar's P, Q series and the rotation matrix of §8.

## Apparent longitude (our step, not in the notice)
Evaluate at t − r/c (light time), add pA and nutation Δψ.
