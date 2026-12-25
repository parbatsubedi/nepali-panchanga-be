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
