# Sunrise

## Modern
For latitude φ, east longitude λg, body (α, δ): `H = GAST + λg − α`.
```
sin h = sin φ sin δ + cos φ cos δ cos H
```
Rise or set is the instant where `h(t) = h0`, solved by bracketing and bisection (no iteration on
H, so no separate equation of time). Sun `h0 = −0.8333°`. Moon `h0 = 0.7275·π − 0.5667°`, where
`π = asin(6378.14 km / distance)`, which is π − s − 34′ with s = 0.2725π.

## Traditional (our reading of the verses; needs a worked example to confirm)
```
sin δ   = sin(sayana Sun) × 1397/3438                      II.28
kujya   = sin δ × equinoctial shadow / 12                  II.61   (shadow/12 = tan φ)
sin cara = kujya / cos δ                                    II.61
sunrise = 6h local mean time ∓ cara (− for north δ)         II.61-62
          + bhujantara (daily motion × Sun's equation / 21600, II.46)
          − (λg − 75.7683°)/15 h to convert from Ujjain     I.60-61
```
21600 respirations = one day, so cara in arcminutes is cara/21600 of a day.
