# Obliquity and sidereal time (IERS 2010)

```
εA = 84381.406″ − 46.836769″t − 0.0001831″t² + 0.00200340″t³ − 0.000000576″t⁴ − 0.0000000434″t⁵
ε  = εA + Δε

ERA  = 2π (0.7790572732640 + 1.00273781191135448 · Tu),  Tu = JD(UT1) − 2451545.0        (5.14)
GMST = ERA + 0.014506″ + 4612.156534″t + 1.3915817″t² − 0.00000044″t³
           − 0.000029956″t⁴ − 0.0000000368″t⁵                                            (5.32)
GAST ≈ GMST + Δψ cos ε
```
The last line is the leading term only; TN36 adds small complementary terms (below 3 mas), which
move rise times by well under a millisecond.

Implemented in `internal/engine/astro/earth.go`.
