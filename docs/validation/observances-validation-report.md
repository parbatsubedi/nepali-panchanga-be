# Festival and adhik-month validation (2026-12-25)

## Festival dates against a public app
Hamro Patro's month pages, read in a browser; nothing stored in the project. 2079 and 2081 were not
used to tune any rule.

| BS year | Our observances | Found on the same BS date |
|---|---|---|
| 2079 | 69 | 69 |
| 2081 | 72 | 72 |

A few were matched by eye because the app spells them differently (पापांकुशा, उत्पतिका, पापमोचिनी,
य:मरि पुन्हि) or names the day differently (धान दिवस). This compares names we already have: it does not
show which observances we are **missing**, and the app is not an official source.

## Lunar months
`internal/modules/lunarmonth`, traditional method, 1975-2099: 1547 months, 50 adhik, 4 kshaya, no gap.
Adhik Shrawan 2080 and Adhik Jestha 2083 are tested. Other extra and dropped months are unchecked.

## Not built
Muhurta, and brata beyond the listed ekadashi and purnima observances. Their rules need an
authoritative text or a qualified pandit; none is held.
