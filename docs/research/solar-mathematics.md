# Solar mathematics: sources

| Quantity | Source | Status |
|---|---|---|
| Heliocentric L, B, R | VSOP87D: `A·cos(B+C·τ)`, τ in Julian millennia TT, mean equinox of date. Bretagnon & Francou, A&A 202, 309 (1988); IMCCE `vsop87.doc` | Read. Relative precision for Earth distance p0 = 2.5e-8; no licence text |
| FK5 frame shift −0.09033″, aberration −20.4898″/R | in our code; attributed to Meeus ch. 25 | **Primary not read** |
| Traditional mean Sun, manda correction | Surya Siddhanta I.29-44, II.14-45 (Burgess, ed. Gangooly 1935) | Read earlier; see `traditional-calculation-methods.md` |
| Traditional declination | II.28: sine of greatest declination 1397 (R = 3438) | Read |

VSOP87 is a fitted analytical theory: it cannot be derived by us, only evaluated. Independence means
our own evaluator over the authors' published coefficients, which is already the case for the Sun.
