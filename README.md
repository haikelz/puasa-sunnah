# Puasa Sunnah API

An HTTP API that tells you which days are sunnah fasting days (_puasa sunnah_), in English and Indonesian. Ask about one date, or get a whole week, month, or year. No API key needed.

> **Planning information, not a fatwa.** Hijri dates differ between countries, communities, and authorities. Ask a qualified scholar about personal rulings.

## Try it

```bash
curl https://puasasunnah.ekel.dev/api/en/fasting/days/2027-03-11
```

```json
{
  "data": {
    "date": "2027-03-11",
    "weekday": "Thursday",
    "hijri": { "year": 1448, "month": 10, "day": 2 },
    "verdict": "recommended",
    "recommendations": [
      { "key": "monday_thursday", "name": "Thursday fast", "evidence": "Jami` at-Tirmidhi 747" },
      { "key": "six_shawwal_candidate", "name": "Eligible day among six days of Shawwal", "evidence": "Sahih Muslim 1164a" }
    ],
    "restrictions": [],
    "notes": ["The API marks eligible Shawwal dates; the caller must track which six days are observed."],
    "disclaimer": "Planning information only. ...",
    "calendar": "id"
  }
}
```

The example shortens `disclaimer` and leaves out `calendar_source` (publisher, coverage, and caveat) and `patterns`.

`verdict` is one of `optional`, `recommended`, `obligatory_period` (Ramadan), or `prohibited` (Eid and Tashriq days). Restrictions always come before recommendations.

Use `/api/id/...` for Indonesian text. Keys and verdicts are the same in both languages.

## Common requests

| I want to... | Request |
| --- | --- |
| Know if I should fast today | `GET /api/en/fasting/days/today` |
| Check one date | `GET /api/en/fasting/days/2027-03-10` |
| See this month's fasting days | `GET /api/en/fasting/schedules?period=month` |
| See the next 90 days | `GET /api/en/fasting/schedules?period=range&days=90` |
| Add fasting days to my phone calendar | `GET /api/en/fasting/schedules?period=range&days=90&format=ics&reminder=20:00` |
| Keep only some fasts | add `&types=monday_thursday,white_days` |
| Track my own pattern (six Syawal days, Dawud) | `POST /api/en/fasting/days/{date}` with your history |
| Read the rules and evidence | `GET /api/en/fasting/rules` |

Every endpoint, parameter, and response schema is in the [Swagger UI](https://puasasunnah.ekel.dev/swagger/index.html) ([JSON](https://puasasunnah.ekel.dev/swagger/doc.json)).

## Which fasts it knows

Mondays and Thursdays, the White Days (13–15 of each Hijri month), six days of Shawwal, Ashura, the first nine days of Dhu al-Hijjah, Arafah, and the Fast of Dawud. It never lists Ramadan, Eid, or Tashriq days as voluntary fasts. Sources and caveats for each rule are in [docs/RULES.md](docs/RULES.md).

## Which calendar

A Hijri month starts on different days depending on the authority, so you choose with `calendar`:

- `id` (default): the Indonesian Kemenag calendar, 28 Dec 2025 to 31 Dec 2027. Sidang Isbat decisions can move Ramadan, Syawal, and Zulhijah.
- `umm-al-qura`: the Saudi civil planning calendar, 1937 to 2077.

A date outside the chosen calendar returns `422`. A rolling feed (`period=range` with `days` and no `start`) stops at the last covered day instead and says so in `notes`. The API never switches calendars on its own, and each response says which one it used.

## Use it from an AI agent

Copy this prompt into your coding agent (Claude Code, Cursor, Codex, Amp, Copilot, and similar). Finish the last line with what you want built; "add a monthly fasting calendar page" works better than "integrate the API". If you host the API yourself, replace `https://puasasunnah.ekel.dev` with your own URL. Tools that read [llms.txt](https://llmstxt.org) can fetch [https://puasasunnah.ekel.dev/llms.txt](https://puasasunnah.ekel.dev/llms.txt).

<details>
<summary>Agent prompt</summary>

````text
You are integrating the Puasa Sunnah API into an existing application. The API tells which days are voluntary (sunnah) Islamic fasting days, with evidence, in English and Indonesian. Read this whole brief, inspect my codebase, then implement.

BASE URL: https://puasasunnah.ekel.dev
OpenAPI contract: https://puasasunnah.ekel.dev/swagger/doc.json
Interactive docs: https://puasasunnah.ekel.dev/swagger/index.html

## Rules you must follow (religious accuracy beats convenience)

1. The API gives planning information, not a fatwa. Show the `disclaimer` text from the response (or an equivalent line) wherever you show a verdict or a schedule.
2. Never decide that a day is allowed or forbidden yourself. Render the API's `verdict`, `recommendations`, and `restrictions` as returned.
3. Show `restrictions` before `recommendations`. If `verdict` is `prohibited` or `obligatory_period`, never present the day as a voluntary fast.
4. Never compute or guess a Hijri date on the client. Use the `hijri` field the API returns, and show which calendar produced it (`calendar`, `calendar_source.name`).
5. Hijri month starts differ by authority. Keep the user's calendar choice explicit: `calendar=id` (default, Kementerian Agama Indonesia) or `calendar=umm-al-qura` (Saudi civil planning calendar). Never switch calendars silently when a request fails.
6. Show `calendar_source.caveat` and `notes` to the user when they are not empty. For `id`, Sidang Isbat can change Ramadan, Syawal, and Zulhijah dates.
7. Personal patterns (six days of Syawal, Dawud fasting, Friday alone) need the user's fasting history. Send it only in the request body, never store or log it, and show these results apart from the fixed-date recommendations.
8. Make no claims about reward, acceptance, or an individual's legal status. For personal rulings (make-up fasts, illness, travel, pregnancy, vows), tell the user to ask a qualified scholar.

## Conventions

- Every business route starts with `/api/en` or `/api/id`. Use the user's language. Keys, verdicts, and statuses are identical in both; names, notes, and errors are translated. Key your UI logic on `key` and `verdict`, never on translated text.
- Dates are strict `YYYY-MM-DD` in the `Asia/Jakarta` time zone. Weeks run Monday to Sunday. For "today", call `/days/today`; do not build the date from the device clock, which may be in another time zone.
- Success: `{ "data": ... }`. Error: `{ "error": { "code": <status>, "message": "..." } }`. Lists are `[]`, never `null`.
- No API key and no authentication. Browsers can call the API directly from any website, so no proxy is needed.
- Errors to handle: `400` bad input (for example a date not in `YYYY-MM-DD`), `413` body over 16 KiB, `422` date outside the chosen calendar's coverage (show the message, and offer `calendar=umm-al-qura` only if the user agrees), `503` request took over 5 seconds (retry once with backoff).
- Each response has an `X-Request-ID` header. Log it with any error you report.
- Responses for an explicit date are cacheable for a day; "today" and relative ranges for five minutes. Do not poll faster than that.

## Endpoints

Replace `{lang}` with `en` or `id`. The `days`, `schedules`, and `patterns` endpoints accept an optional `calendar` query parameter; the others do not use it.

1. `GET /health` returns `{"status":"ok","service":"..."}`.
2. `GET /api/{lang}/fasting/days/{date}` where `{date}` is `YYYY-MM-DD` or `today`. Answers "should I fast on this day?". Fields in `data`: `date`, `weekday`, `hijri {year,month,day}`, `verdict`, `recommendations [{key,name,evidence}]`, `restrictions [{key,name,evidence}]`, `notes []`, `disclaimer`, `calendar`, `calendar_source`, `patterns []`.
   `verdict` is one of `optional`, `recommended`, `obligatory_period`, `prohibited`.
3. `GET /api/{lang}/fasting/schedules` lists recommended days only (Ramadan, Eid, and Tashriq never appear).
   - `period=week|month|year` around `date` (default today), or `period=range` with `start` plus `end` or `days` (at most 366 days).
   - `types=` comma-separated filter: `monday_thursday`, `white_days`, `ashura`, `six_shawwal_candidate`, `first_nine_dhul_hijjah`, `arafah`.
   - `is_pilgrim_at_arafah=true` removes the Arafah fast for a pilgrim.
   - `format=ics` returns a calendar file instead of JSON. Omit `start` and use `days` for a rolling feed users can subscribe to; `reminder=HH:MM` adds an alarm the evening before each fast.
   - A rolling feed (`days` without `start`, JSON or ICS) that runs past the calendar's coverage stops at the last covered day. `end_date` is then earlier than requested and `notes` says why.
   - JSON `data`: `period`, `calendar`, `start_date`, `end_date`, `timezone`, `total`, `dates [{date,weekday,hijri,recommendations,notes}]`, `notes []`, `calendar_source`, `disclaimer`.
4. `POST /api/{lang}/fasting/days/{date}` is the same as the GET plus personal patterns. Body: `{"fasting_dates":["YYYY-MM-DD"],"observes_dawud":true}`. `fasting_dates` holds at most 366 days the user fasted or plans to fast. The response adds `patterns` with keys `six_shawwal_candidate` (`in_progress` or `complete`), `dawud` (`fast_day` or `rest_day`), and `friday_alone` (`caution`, `paired`, or `coincides`).
5. `POST /api/{lang}/fasting/patterns?start=...&end=...` (or `days=`) takes the same body and returns patterns across a range. It also accepts `calendar` and `is_pilgrim_at_arafah`, but not `period`, `types`, `format`, or `reminder`.
6. `POST /api/{lang}/fasting/classify` takes `{"date":"YYYY-MM-DD","hijri":{"year":1448,"month":1,"day":10}}`. Use it only when the user supplies their own Hijri date from an authority they follow.
7. `GET /api/{lang}/fasting/rules` returns every rule with evidence links and caveats. Use it for an "evidence" or "learn more" screen.
8. `GET /api/{lang}/fasting/calendars` returns each calendar's coverage, source PDFs, and recorded Isbat decisions. Use it to tell the user which dates are supported; never hard-code the coverage, because it grows each year.

## Examples

```http
GET https://puasasunnah.ekel.dev/api/en/fasting/days/today
GET https://puasasunnah.ekel.dev/api/id/fasting/schedules?period=month&date=2027-03-01&types=monday_thursday,white_days
GET https://puasasunnah.ekel.dev/api/id/fasting/schedules?period=range&days=90&format=ics&reminder=20:00
POST https://puasasunnah.ekel.dev/api/en/fasting/days/2027-08-06
Content-Type: application/json

{ "fasting_dates": ["2027-08-04"], "observes_dawud": true }
```

## How to work

1. Inspect my project first: language, framework, HTTP client, UI toolkit, test setup, and how it handles configuration. Follow its conventions and add no dependency unless you need one.
2. Put the base URL in configuration (an environment variable or config file), never hard-coded.
3. Write one small API client module that owns the calls, the `{data}`/`{error}` unwrapping, a 10-second timeout per call (the API answers `503` after 5 seconds), and the error handling above. Type the responses from `swagger/doc.json`.
4. Build the feature on top of that module, following the rules at the top of this brief.
5. Handle loading, empty, error, and out-of-coverage states in any UI you build.
6. Test the client against recorded sample responses, and add tests for: a `prohibited` day, an `obligatory_period` day (Ramadan), a 422 out-of-range error, and a 400 invalid date. Do not add tests that call the live API from CI.
7. Run my existing checks (tests, linter, type check, build) and report what passed. Say plainly what you could not verify.

WHAT I WANT BUILT: <describe the feature, for example "a daily notification that says whether tomorrow is a recommended fast, in Indonesian, using the Indonesian calendar">
````

</details>

## Good to know

- Success is `{ "data": ... }`. Errors are `{ "error": { "code": 400, "message": "..." } }`.
- Dates are `YYYY-MM-DD` in `Asia/Jakarta`. Weeks run Monday to Sunday.
- Personal history you send is used for that request only. It is never stored or logged.
- Explicit dates are cached for a day; "today" for five minutes.
- Websites on any domain can call the API directly from the browser.

## Run it yourself

Needs Go 1.26 or later.

```bash
go run ./cmd/api
curl http://localhost:8080/api/en/fasting/days/today
```

`PORT` sets the port (default `8080`) and `APP_NAME` sets the name `/health` reports. For live reload, install [Air](https://github.com/air-verse/air) and run `air -c .air.toml`.

With Docker:

```bash
cp .env.example .env
docker network create shared-network   # once
docker compose up --build
```

Production runs on Vercel (`npx vercel --prod`; `vercel.json` builds `./cmd/api`). Never commit `.vercel/` or credentials.

## Contributing

Before a commit:

```bash
go test ./...
go vet ./...
go build -o bin/api ./cmd/api
```

After changing routes or models, regenerate Swagger and commit the result (never edit it by hand):

```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.4
swag init -g main.go -d cmd/api,internal/app,internal/domains/fasting -o internal/domains/swagger/generated
```

Architecture, calendar-data upkeep, and the religious-accuracy rules are in [AGENTS.md](AGENTS.md). To change a rule, see [docs/RULES.md](docs/RULES.md).
