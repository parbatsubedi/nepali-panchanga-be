# Which method matches the published panchang (tested 2026-12-25)

Prototype: `surya_siddhanta_prototype.py <patro data dir> <bs_years.csv>`.
Surya Siddhanta with bija (moon apsis revolutions -4), Ujjain mean time,
compared with Miti's 2083 panchanga at Kathmandu:

| Element | Result |
| --- | --- |
| Tithi at sunrise | 365 of 365 days (drik profile: 331) |
| Tithi end | median 0.3 min, 95th percentile 0.6 min; one outlier of 96 min (2026-12-17) |
| Nakshatra, yoga end | median 0.3 and 0.2 min |
| Karana end | median 0.3 min; 23 of 365 over 5 min (not investigated) |

BS month starts against 1975-2083: taking the day (midnight to midnight, Nepal
time) on which the Surya Siddhanta Sun enters the rashi gives 1241 of 1308
months. Verified years 2081-2083: 35 of 36. The exact rule is still unknown.
The 2084-2090 projections match this only 54 of 84 months.

Limits: one published year, from a third-party transcription.

Implemented in `internal/modules/astronomy/suryasiddhanta` as profile
`surya-siddhanta-bija-v1`. 2084-2100 are generated from it by `cmd/bsgen`.

## Cross-check with Hamro Patro (2026-12-25, read in a browser, nothing imported)
- Udaya tithi on 122 days sampled from 2080-01, 2081-06, 2082-07 and 2083-09:
  Surya Siddhanta 122 of 122, drik 106 of 122.
- Its month lengths for 2084, 2085, 2086 and 2090 are the nepali-datetime
  projection, not ours, and it showed no tithi for 2078-04, 2084-01 or 2085-06.

## Festival rules check (2026-12-25)
- 2083 against Miti: 57 of 57 shared names. Rule timings were tuned on this year.
- 2080-2082 against Hamro Patro, not used for that tuning: 80 of 83, then 82 of
  83 after fixing the fallback for a tithi skipped at midnight. The remaining
  difference was Ghode Jatra 2082; reckoning it at midday then matched all of
  2080-2083, so these years no longer count as unseen for that rule.
