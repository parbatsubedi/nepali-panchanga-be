# BS year data, dataset version 2026.12.1 (built 2026-12-25)
- 1975-2083: [sambat](https://github.com/rjach/sambat) `data/calendar.csv`,
  Apache-2.0 (see `LICENSE-sambat`, `NOTICE-sambat`). Status is its evidence level.
  Changed here: columns renamed and reduced, `source` added.
- 2084-2100: calculated by `go run ./cmd/bsgen` (Surya Siddhanta sankranti).
  Provisional. That rule matched 95% of published month starts.

## Corrections
- 2026.12.1: replaced the 2084-2090 rows copied from nepali-datetime with
  calculated rows, and extended to 2100.

Never edit a row silently: change `DatasetVersion` and note the correction here.
