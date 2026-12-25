# Stage 1: the Bikram Sambat civil calendar

## Confirmed by sources
- A solar month is defined by the Sun entering a sidereal sign (S1 I.13).
- Turning that instant into a civil day needs a separate convention, and India has several (S2).
- Nepal's panchangas need committee approval; for 2082 and earlier calls the computation had to be
  Surya Siddhanta (S3); for 2084, Saurokta for the panchanga section and Ketaki for other planets (S4).

## Established here by computation
- Month start = sankranti instant + civil-day rule. The classical Indian rules (S2) fit Nepal's
  calendar far worse than the rule in S5.
- So BS month lengths look derivable, not arbitrary (see `../mathematics/bs-conversion.md`).

## Not established
- That the committee applies S5's rule. No committee document states it.
- Any year against a primary printed calendar.
- When and how the calendar was adopted officially (S7 conflicts: 1960 or 1961).
- Whether the method changed over time.

## Consequences for the engine
1. Every year is computed with a versioned rule and labelled provisional.
2. A primary publication, once held, overrides the computation for its months.
3. Each month start carries its margin: minutes between the sankranti and the rule's boundary.
