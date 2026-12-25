# Verification status

**BS calendar (`sankranti-civil-v0`): not verified against any primary publication.** Every year is
served as provisional. No third-party calendar dataset is kept in the repository.

To verify, type the month starts from a printed, approved calendar into a CSV and run:

```sh
go run ./cmd/bsverify printed.csv     # lines: bs_year,bs_month,ad_date
```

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
