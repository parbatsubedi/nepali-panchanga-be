# Nutation (IERS 2010)

t = Julian centuries TT from J2000. Fundamental arguments (Eq. 5.43; constant in degrees, rest in ″):

```
l  = 134.96340251° + 1717915923.2178 t + 31.8792 t² + 0.051635 t³ − 0.00024470 t⁴
l' = 357.52910918° +  129596581.0481 t −  0.5532 t² + 0.000136 t³ − 0.00001149 t⁴
F  =  93.27209062° + 1739527262.8478 t − 12.7512 t² − 0.001037 t³ + 0.00000417 t⁴
D  = 297.85019547° + 1602961601.2090 t −  6.3706 t² + 0.006593 t³ − 0.00003169 t⁴
Ω  = 125.04455501° −    6962890.5431 t +  7.4722 t² + 0.007702 t³ − 0.00005939 t⁴
```
Series (Eq. 5.35): `Δψ = Σ (Ai + A'i t) sin(arg) + (A''i + A'''i t) cos(arg)`;
`Δε = Σ (Bi + B'i t) cos(arg) + (B''i + B'''i t) sin(arg)`, `arg = Σ multipliers × arguments`.
Coefficients: not obtained. The Δε form is the standard companion of 5.35; confirm when read.
