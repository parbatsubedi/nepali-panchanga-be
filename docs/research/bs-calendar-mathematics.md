# Stage 1: the Bikram Sambat civil calendar

## Confirmed by sources
- A solar month is defined by the Sun entering a sidereal sign (S1 I.13).
- Turning that instant into a civil day needs a separate convention, and India has several (S2).
- Nepal's panchangas need committee approval; for 2082 and earlier calls the computation had to be
  Surya Siddhanta (S3); for 2084, Saurokta for the panchanga section and Ketaki for other planets (S4).

## Established here by computation
- Month start = sankranti instant + civil-day rule. No rule from S2 fits Nepal's table.
- The rule in S5 fits 1295 of 1308 months (see `../mathematics/bs-conversion.md`).
- So BS month lengths look derivable, not arbitrary. This revises the earlier view in
  `../calendar/sources.md`, which tested only a single time-of-day cutoff.

## Not established
- That the committee applies S5's rule. No committee document states it.
- Any year against a primary printed calendar. The table tested (S8) is from GitHub.
- When and how the calendar was adopted officially (S7 conflicts: 1960 or 1961).
- Whether the method changed during 1975-2083. Misses cluster before 2070.

## Consequences for the engine
1. Published years stay as versioned data with provenance; the formula does not overwrite them.
2. Future years are computed with a versioned rule and labelled provisional.
3. Each month start carries its margin: minutes between the sankranti and the rule's boundary.
