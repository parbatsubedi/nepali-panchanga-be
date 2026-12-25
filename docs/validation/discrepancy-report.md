# Discrepancy report (2026-12-25)

## Month-start rules against the S8 table
Reproduce: `python3 -I month_start_rules.py ../../internal/modules/calendar/data/bs_years.csv`

```
text sine table
  same civil day, midnight to midnight     1975-2083: 1241/1308 | 2001-2083: 945/996 | 2070-2083: 160/168 | 2081-2083: 35/36
  Orissa: same sunrise-day                 1975-2083: 983/1308 | 2001-2083: 747/996 | 2070-2083: 123/168 | 2081-2083: 29/36
  Tamil: before sunset                     1975-2083: 980/1308 | 2001-2083: 748/996 | 2070-2083: 128/168 | 2081-2083: 26/36
  Malayali: first 3/5 of daylight          1975-2083: 718/1308 | 2001-2083: 550/996 | 2070-2083: 94/168 | 2081-2083: 20/36
  Bengal: next day, third after midnight   1975-2083: 323/1308 | 2001-2083: 247/996 | 2070-2083: 45/168 | 2081-2083: 7/36
  always next day                          1975-2083: 30/1308 | 2001-2083: 24/996 | 2070-2083: 4/168 | 2081-2083: 1/36
  midnight; Karka sunrise; Makara sunset   1975-2083: 1291/1308 | 2001-2083: 985/996 | 2070-2083: 167/168 | 2081-2083: 36/36
  true midnight; Karka sunrise; Makara sunset 1975-2083: 1295/1308 | 2001-2083: 988/996 | 2070-2083: 168/168 | 2081-2083: 36/36

```

## Months not explained by `sankranti-civil-v0`
```
true midnight; Karka sunrise; Makara sunset: 13 misses; Karka 3, Makara 1
  1977-02 published 1920-05-13, sankranti 00:13 NPT
  1977-07 published 1920-10-16, sankranti 00:15 NPT
  1989-08 published 1932-11-15, sankranti 00:13 NPT
  1993-04 published 1936-07-16, sankranti 05:08 NPT
  1998-06 published 1941-09-16, sankranti 00:03 NPT
  2014-03 published 1957-06-14, sankranti 00:04 NPT
  2018-09 published 1961-12-15, sankranti 00:05 NPT
  2024-04 published 1967-07-16, sankranti 05:39 NPT
  2035-02 published 1978-05-14, sankranti 00:24 NPT
  2035-10 published 1979-01-15, sankranti 17:17 NPT
  2046-11 published 1990-02-12, sankranti 00:20 NPT
  2051-04 published 1994-07-16, sankranti 05:19 NPT
  2066-12 published 2010-03-14, sankranti 00:14 NPT
```

## Generated future years that the rule would change
The app currently serves the "current" dates (as provisional). Nothing has been changed yet.

| BS month | current 1 gate | under the rule |
|---|---|---|
| 2085-04 | 2028-07-17 | 2028-07-16 |
| 2086-10 | 2030-01-14 | 2030-01-15 |
| 2089-04 | 2032-07-17 | 2032-07-16 |
| 2090-10 | 2034-01-14 | 2034-01-15 |
| 2093-04 | 2036-07-17 | 2036-07-16 |
| 2093-10 | 2037-01-14 | 2037-01-15 |
| 2094-10 | 2038-01-14 | 2038-01-15 |
| 2097-04 | 2040-07-17 | 2040-07-16 |
| 2097-10 | 2041-01-14 | 2041-01-15 |

## Other open differences
- Tithi end on 2026-12-17 differs from S9 by about 96 minutes; unexplained.
- Sun apsis constant 77.12° in code, 77.130° derived.
