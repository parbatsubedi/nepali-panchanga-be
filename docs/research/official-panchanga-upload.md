# Reading the official panchanga

Source used: Rashtriya Panchanga 2083 (Nepal Panchanga Nirnayak Vikas Samiti),
`https://giwmscdnone.gov.np/media/pages/files/FORMAT-2083-A_7f75xmb.pdf`, retrieved
2026-12-27. The PDF is not stored in this repository; its redistribution terms are
not established.

## Method

The PDF has no text layer. Pages are rendered at 400 dpi, the day table is found by
its ruled lines, and each character is matched against learned shapes
(`internal/modules/official/data/glyphs.json`). Corrections teach new shapes.

## Checks

- घडी।पला after sunrise must give the printed clock time.
- Dates must match the gate column.
- Values are compared with our Surya Siddhanta calculation for Kathmandu.

## Measured on 2083

365 days read; about 43 rows needed a person for an unread character. Printed
errors can exist: गण्ड yoga on 12 बैशाख prints 5:34 while its घडी।पला (54|16) and
our calculation give 27:14.

## Limits

Only the day table's gate, tithi number, end times, day length, sunrise and sunset
are read. Festival text, planet positions and the lagna table are not. The shapes
were taught from this publication; another year's font needs teaching again. The
2083 approvals are not included: a person approves each page.
