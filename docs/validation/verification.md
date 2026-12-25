# Verification status

**BS calendar (`sankranti-civil-v1`): not verified against any primary publication.** Every year is
served as provisional. No third-party calendar dataset is kept in the repository.

To verify, type the month starts from a printed, approved calendar into a CSV and run:

```sh
go run ./cmd/bsverify printed.csv     # lines: bs_year,bs_month,ad_date
```

To publish verified months, add them to `internal/modules/calendar/data/verified.csv` and rebuild.
Their dates are then served as `verified` with that source; a year is verified only when all its
months and the next Baisakh are.

Record for each file: publisher, title, year, page, who typed it and when. Look first at months whose
`boundary_margin_minutes` is small: there a small error moves the month by a day.

**Panchanga elements:** astronomical values are tested against JPL Horizons fixtures (`tests/testdata`).
The traditional (Surya Siddhanta) tithi and other elements have no reference in the repository.

## Comparison with a public app (2026-12-25, not verification)
Hamro Patro pages read in a browser; nothing stored in the project.

| BS year | Month starts | Tithi on each day | Note |
|---|---|---|---|
| 2080 | 12/12 | 355/365 | 10 days differ by one tithi |
| 2082 | 12/12 | 365/365 | |
| 2083 | 12/12 | 365/365 | The traditional correction was chosen knowing 2083 values |
| 2084 | 5/12 | not shown by the site | Ours is one day later for months 3, 5-10 |

The app is not an official source, and it may follow the same publications as other apps.

### The ten differing tithi days of 2080 (BS month-day)
4-23 to 4-26, 6-6, 7-9, 8-3, 9-7, 10-26, 12-24. On each the app's label is one tithi ahead of ours.

| Finding | Evidence |
|---|---|
| 4-23 to 4-26: app label matches `drik`, not `surya` | 4 days |
| Other six: label matches neither method, but the app's own end time matches `drik` (within 8 min), so its label and time disagree | 6 days |
| App end times follow `drik`, not `surya` | 12 sampled days in 2080-2083: within 7 min; `surya` up to 289 min off |
| App daily labels follow `surya`, not `drik` | 2080: 355 v 331 of 365; 2082: 365 v 340; 2083: 365 v 331 |

So the app appears to mix a traditional daily label with modern end times (inference). The cause of the
six cannot be decided without the committee's printed tithi end times. No constant was changed.
