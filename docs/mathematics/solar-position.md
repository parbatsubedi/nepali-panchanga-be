# Solar position (drik)

τ = (JDE − 2451545)/365250. For each of L, B, R: `X = Σ_p τ^p Σ A cos(B + Cτ)` (VSOP87D).

```
λ_geo = L + 180° − 0.09033″ + Δψ − 20.4898″/R      β = −B
```
(the last two constants: see gap 3). Then, with ε the true obliquity:
```
α = atan2(sin λ cos ε − tan β sin ε, cos λ)
sin δ = sin β cos ε + cos β sin ε sin λ
sidereal = λ − Δψ − ayanamsa
```
Traditional position: `../research/traditional-calculation-methods.md` and `bs-conversion.md`.
