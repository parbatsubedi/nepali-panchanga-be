# Lunar position

Current: library call, plus Δψ. Target: evaluate ELP 2000-82B directly.

Planned form (to be confirmed against `elp82b.ps` before any code):
- Main problem: `Σ A sin/cos(i1·D + i2·l′ + i3·l + i4·F)`, with A adjusted by the fitted constants.
- Perturbations: `Σ A sin(phase + multipliers·arguments)`, times t or t² for Poisson files.
- Sum longitude onto the Moon's mean longitude, then precess to the equinox of date.

Truncation: keep every term above a stated amplitude, chosen so the error against Horizons stays
under 1″ over 1900-2100 (1″ of Moon-Sun angle is about 2 s of tithi time). Record the threshold in
the profile. No formula here is final until the notice is read.
