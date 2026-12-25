# Rules, evidence, and calendars

The rules the API applies, with their sources. `GET /api/{lang}/fasting/rules` returns the same evidence as JSON.

## Fasts it covers

| Fast | When | Evidence and notes |
| --- | --- | --- |
| Mondays and Thursdays | Every Monday and Thursday | The Prophet fasted both days regularly ([Jamiʿ at-Tirmidhi 745](https://sunnah.com/tirmidhi:745), [Sunan Abi Dawud 2436](https://sunnah.com/abudawud:2436)), and deeds are presented on them ([Jamiʿ at-Tirmidhi 747](https://sunnah.com/tirmidhi:747)). [Sahih Muslim 1162b](https://sunnah.com/muslim:1162b) gives an additional reason for Monday. |
| Ayyam al-Bid (White Days) | 13, 14, and 15 of each Hijri month | [Sahih al-Bukhari 1981](https://sunnah.com/bukhari:1981), [Sunan an-Nasa'i 2420](https://sunnah.com/nasai:2420). |
| Six days of Shawwal | Any six days from 2 Shawwal | [Sahih Muslim 1164a](https://sunnah.com/muslim:1164a). 1 Shawwal is Eid. Scholars differ on consecutiveness and combining intentions. |
| Ashura | 10 Muharram, with 9 Muharram | [Sahih Muslim 1134b](https://sunnah.com/muslim:1134b), [Sahih Muslim 1162b](https://sunnah.com/muslim:1162b). The API marks 9 and 10; scholars also mention the 11th. |
| First nine days of Dhu al-Hijjah | 1–9 Dhu al-Hijjah | [Sunan Abi Dawud 2437](https://sunnah.com/abudawud:2437). [Sahih Muslim 1176](https://sunnah.com/muslim:1176) reports Aisha never saw him fast these days; scholars reconcile the two differently. |
| Arafah | 9 Dhu al-Hijjah, for a non-pilgrim | [Sahih Muslim 1162b](https://sunnah.com/muslim:1162b). A pilgrim standing at Arafah is treated differently. |
| Much of Sha'ban | A personal pattern in month 8 | [Sahih al-Bukhari 1969](https://sunnah.com/bukhari:1969). Not marked on dates, because the days near Ramadan need care. |
| Fast of Dawud | Alternate a fast day and a rest day | [Sahih al-Bukhari 1976](https://sunnah.com/bukhari:1976). Needs your history, so only `POST /days` and `POST /patterns` evaluate it. |

### Restrictions come first

1. **Ramadan:** obligatory for those it applies to, so never labeled voluntary (Qur'an 2:185).
2. **Eid al-Fitr (1 Shawwal) and Eid al-Adha (10 Dhu al-Hijjah):** fasting is prohibited ([Sahih al-Bukhari 1990](https://sunnah.com/bukhari:1990)).
3. **Tashriq (11–13 Dhu al-Hijjah):** days of eating, drinking, and remembrance of Allah ([Sahih Muslim 1141a](https://sunnah.com/muslim:1141a)). A narrow exception exists for a pilgrim without a sacrificial animal.
4. **Friday alone:** discouraged unless you also fast Thursday or Saturday, or the Friday carries a fast you observe ([Sahih al-Bukhari 1985](https://sunnah.com/bukhari:1985), [Sahih Muslim 1144b](https://sunnah.com/muslim:1144b)). It needs your history, so only `POST /days` and `POST /patterns` report it.

Make-up fasts, vows, illness, travel, pregnancy, menstruation, intention, and differences between schools are outside a date classifier. Ask a qualified scholar.

## Calendars

A Hijri month starts on different days depending on the authority. In Indonesia, Kementerian Agama combines _hisab_ and _rukyat_ ([PMA 1/2026](https://kemenag.go.id/nasional/kemenag-terbitkan-pma-12026-padukan-hisab-dan-rukyat-dalam-penetapan-awal-bulan-hijriah-a94ay)). You choose the calendar with `calendar`:

- **`id` (default):** the Kalender Hijriah Indonesia from Ditjen Bimas Islam, [Tahun 2026](https://simbi.kemenag.go.id/eliterasi/portal-web/buku-digital/kalender-hijriah-indonesia-2026-68e5d49985916) and [Tahun 2027](https://simbi.kemenag.go.id/eliterasi/portal-web/buku-digital/kalender-hijriah-indonesia-2027-6aab5dd9762fb). The links open Kemenag's Elipski library, which asks for visitor details before the PDF. Each PDF's month starts are typed by hand into `internal/domains/fasting/repository/kemenag/<year>.json` with the PDF's SHA-256. Coverage: 28 December 2025 to 31 December 2027.
  - Sidang Isbat decisions for Ramadan, Syawal, and Zulhijah go into the same file under `isbat_decisions`, with a link to the Kemenag announcement, and replace the PDF's planned start. The 1447 H decisions are recorded; all three matched the 2026 PDF.
  - The service refuses to start if the files disagree, leave a gap, or hold a month that isn't 29 or 30 days long.
- **`umm-al-qura`:** the Saudi civil planning calendar from [R.H. van Gent's data](https://webspace.science.uu.nl/~gent0113/islam/ummalqura.htm), 14 March 1937 to 16 November 2077. It is calculated, not an Indonesian religious determination.

A date outside the chosen calendar returns `422`; for `id`, the message suggests `calendar=umm-al-qura`. The API never switches calendars on its own. A rolling feed (`period=range` with `days` and no `start`) stops at the last covered day instead and says so in `notes`, so calendar subscriptions keep working while the next year is pending. Once today is past the coverage, the feed returns `422` too. Every response carries `calendar_source`: publisher, coverage, status, a caveat, the PDFs behind the range, and the Isbat decisions for the months it covers. Every `id` response keeps the Isbat caveat, because some months may not have a decision yet.

Kemenag has no public calendar API. A weekly job (`.github/workflows/kemenag-calendar.yaml`) opens an issue when the next year's PDF appears on Elipski or when fewer than 60 days of coverage remain. A person adds the year; the job never edits data.

## Changing a religious rule

1. Cite the primary evidence and the recognized scholarly reading.
2. Separate consensus, school-specific details, and implementation choices.
3. Add precedence and boundary tests in both languages.
4. Never present a projected Hijri date as an authoritative one.
5. Have qualified Islamic reviewers check material changes before release.

`GET /api/{lang}/fasting/rules` returns the evidence links. The English and Indonesian labels summarize the rules; they don't replace the Arabic texts or scholarly explanation.
