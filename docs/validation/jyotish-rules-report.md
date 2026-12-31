# Birth-chart rules: what has been cross-checked

Checked 2026-12-31. We calculate every value; these public pages are only used to check the rules.
None of them is a primary edition, so "agrees" means agrees with that page, not with the text itself.

| Rule | Result | Checked against |
| --- | --- | --- |
| Ashtakavarga benefic places (56 rows, `ashtakavarga.go`) | All agree; totals 48, 49, 39, 54, 56, 52, 39 = 337 | [VedAstro](https://vedastro.org/blog/Mastering-Ashtakavarga-Part-2-Building-Bhinnashtakavarga-Charts.html). [Balaji Chakra](https://balajichakra.com/index.php?page=ashtakavarga) gives the same totals; its grids are by sign for one chart and were not compared cell by cell |
| Naisargika bala and required shadbala | Agree | Several pages, e.g. [vedicmarga](https://vedicmarga.com/shadbala-calculator/) |
| Gochar favourable houses | Sun, Moon, Mars, Jupiter, Saturn, Rahu, Ketu agree. **Mercury and Venus unchecked** | [onlinejyotish](https://www.onlinejyotish.com/free-astrology/astrology-lessons/lesson_102.php) |
| Vimshottari balance at birth | Same balance (Surya 3y 3m) for one birth | The owner's reference china (another app), 2026-12-31 |
| Tribhagi lengths and the not-deducted rule | Corrected from a third to two thirds of Vimshottari; Surya 4y, Rahu from age 15 to 27 | same |
| Yogini order and lengths | Agree | same |
| Ghat chakra: tithi group, weekday, moon sign | Both agree for all 12 signs | [AstroVachmi](https://www.astrovachmi.com/ghat-chakra-calculator), [sushmajee](https://www.sushmajee.com/astrology/dosh/birth-dosh.htm) |
| Ghat chakra: nakshatra | Agree for 11 signs; Dhanu (Bharani) rests on AstroVachmi alone | same |
| Ghat chakra: month, yoga, karana, prahar | **One source only** | AstroVachmi |

## Not checked

- Shadbala and bhava bala as a whole: no worked example chart was found to compare against.
- Karaka, avastha, dignity, vargas; dosha rules; the eight newer muhurta rules.
- All reading, question, dasha, patrika, dream and mole wording (our own).

## One birth against the owner's reference app (2026-12-31)

2056-12-25 23:56, Budhanilkantha. The app is a third party, so a difference shows something to
settle against a printed patro, not which side is right.

**Agrees:** Surya Siddhanta Moon (Vrisha 2°42'), bhayat and bhabhoga, Vimshottari balance, Yogini,
Tribhagi (after the fix), Nepal Sambat, samvatsara, karaka method, avastha and dignity rules,
ghat tithi, weekday, nakshatra and moon sign.

**Differed:**
- Graha positions: our Sun and Moon were drik, which put pada 3 on the chart against a bhayat that
  means pada 2. **Fixed**, see below.
- Tithi, nakshatra and yoga end times: about 49 pala apart. Theirs contradict their own bhayat
  (ishta 45:16:57 less 25:46:07 puts the start of Krittika at 19:31, the china says 18:42); ours
  agree with our bhayat.
- Shaka year in Chaitra: ours 1921, theirs 1922. **Fixed.**
- Shadbala and bhava bala order, lucky numbers and colours: differ. Not explained.

## Method (2026-12-31)

- The committee asks for the panchanga by the सौर (Surya Siddhanta) method and the other grahas by
  केतकी: [notice of 21 Bhadra 2083](https://npns.gov.np/content/18/notice-regarding-publication-of-panchang/).
- Charts take the Sun and Moon from the Surya Siddhanta; the day's graha table is modern, to agree
  with the nakshatra shown beside it. Reading the Sun
  and Moon as part of the panchanga portion is our inference.
- **The other grahas are not Ketaki.** They are modern drik, expected to be close; not compared.
  Lagna is drik; the notice says nothing on it.
- Sait keeps modern positions: with the Surya Sun and Moon, griharambha agreement with the printed
  dates for 2082 fell from 0.50 to 0.36.
- Shaka turns at lunar Chaitra, as on Drik Panchang and the reference chart.
- Ghat chakra: all 12 signs match a
  [second source](https://jyotishmitramilind.in/2025/02/21/%E0%A4%B0%E0%A4%BE%E0%A4%B6%E0%A5%80%E0%A4%82%E0%A4%9A%E0%A5%87-%E0%A4%98%E0%A4%BE%E0%A4%A4-%E0%A4%9A%E0%A4%95%E0%A5%8D%E0%A4%B0/)
  (month, tithi, weekday, nakshatra, yoga, karana, first prahar). Another source gives शूल for
  Vrisha's yoga.
- Still unverified: Surya Siddhanta boundary times against a printed patro.

## Shown panchanga against Hamro Patro, grahas against JPL (2026-12-31)

90 days, one a week from 2025-04-16 to 2026-12-30, Kathmandu. Hamro Patro is a third party.

| Shown by the default method | Same name | Ends within 10 minutes (same-name days) |
|---|---|---|
| Nakshatra | 90/90 | 90/90, median 2.4 min |
| Yoga | 90/90 | 90/90, median 2.2 min |
| Karana | 89/90 | 88/89 |
| Tithi (name traditional, time drik) | 83/90 | 82/83 |

Sunrise and sunset agree within a minute. The tithi names that differ are from their computed
panchanga; their date label followed Surya Siddhanta on the 4 sampled days where methods disagree.

Nakshatra, pada, yoga, karana and Moon rashi shown by the default method are now drik (they were
Surya Siddhanta, 7/83 nakshatra ends within 10 minutes). Sait and charts keep Surya Siddhanta; with
drik elements, six sait scores fell below their floor.

Grahas against JPL Horizons, apparent tropical longitude (our ayanamsa added back), 12 instants
1950-2075: Sun within 3", Moon within 40", Mars to Saturn within 22". Rahu, Ketu and lagna not checked.

The day's graha table is modern again. Against JPL Horizons over the same 90 days, as shown by the
default method: nakshatra and yoga name at sunrise 90/90, tithi name 86/90 (traditional by design);
every first tithi, nakshatra, yoga and karana end within 0.6 minutes; Sun and Moon within 12".
The app's day page for 2026-12-31 showed the same values as the API.
