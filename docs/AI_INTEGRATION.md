# Integrate the Puasa Sunnah API with an AI agent

Copy the prompt below into your AI coding agent (Claude Code, Cursor, Codex, Amp, Copilot, and similar). Replace `<BASE_URL>` with your deployment URL, such as `https://your-deployment.vercel.app`, and fill in the last line with what you want built.

The agent can also read the machine-readable contract at `<BASE_URL>/swagger/doc.json` (OpenAPI 2.0) to generate a typed client.

````text copy Copy Agent Prompt
You are integrating the Puasa Sunnah API into an existing application. The API tells which days are voluntary (sunnah) Islamic fasting days, with evidence, in English and Indonesian. Read this whole brief, inspect my codebase, then implement.

BASE URL: <BASE_URL>
OpenAPI contract: <BASE_URL>/swagger/doc.json
Interactive docs: <BASE_URL>/swagger/index.html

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
- No API key and no authentication.
- Errors to handle: `400` bad input (for example a date not in `YYYY-MM-DD`), `413` body over 16 KiB, `422` date outside the chosen calendar's coverage (show the message, and offer `calendar=umm-al-qura` only if the user agrees), `503` request took over 5 seconds (retry once with backoff).
- Each response has an `X-Request-ID` header. Log it with any error you report.
- Responses for an explicit date are cacheable for a day; "today" and relative ranges for five minutes. Do not poll faster than that.

## Endpoints

Replace `{lang}` with `en` or `id`. `calendar` is optional on every call.

1. `GET /health` returns `{"status":"ok","service":"..."}`.
2. `GET /api/{lang}/fasting/days/{date}` where `{date}` is `YYYY-MM-DD` or `today`. Answers "should I fast on this day?". Fields in `data`: `date`, `weekday`, `hijri {year,month,day}`, `verdict`, `recommendations [{key,name,evidence}]`, `restrictions [{key,name,evidence}]`, `notes []`, `disclaimer`, `calendar`, `calendar_source`, `patterns []`.
   `verdict` is one of `optional`, `recommended`, `obligatory_period`, `prohibited`.
3. `GET /api/{lang}/fasting/schedules` lists recommended days only (Ramadan, Eid, and Tashriq never appear).
   - `period=week|month|year` around `date` (default today), or `period=range` with `start` plus `end` or `days` (at most 366 days).
   - `types=` comma-separated filter: `monday_thursday`, `white_days`, `ashura`, `six_shawwal_candidate`, `first_nine_dhul_hijjah`, `arafah`.
   - `is_pilgrim_at_arafah=true` removes the Arafah fast for a pilgrim.
   - `format=ics` returns a calendar file instead of JSON. Omit `start` for a rolling feed users can subscribe to; `reminder=HH:MM` adds an alarm the evening before each fast.
   - JSON `data`: `period`, `calendar`, `start_date`, `end_date`, `timezone`, `total`, `dates [{date,weekday,hijri,recommendations,notes}]`, `calendar_source`, `disclaimer`.
4. `POST /api/{lang}/fasting/days/{date}` is the same as the GET plus personal patterns. Body: `{"fasting_dates":["YYYY-MM-DD"],"observes_dawud":true}`. `fasting_dates` holds at most 366 days the user fasted or plans to fast. The response adds `patterns` with keys `six_shawwal_candidate` (`in_progress` or `complete`), `dawud` (`fast_day` or `rest_day`), and `friday_alone` (`caution`, `paired`, or `coincides`).
5. `POST /api/{lang}/fasting/patterns?start=...&end=...` (or `days=`) takes the same body and returns patterns across a range. Same query options as above plus `calendar` and `is_pilgrim_at_arafah`.
6. `POST /api/{lang}/fasting/classify` takes `{"date":"YYYY-MM-DD","hijri":{"year":1448,"month":1,"day":10}}`. Use it only when the user supplies their own Hijri date from an authority they follow.
7. `GET /api/{lang}/fasting/rules` returns every rule with evidence links and caveats. Use it for an "evidence" or "learn more" screen.
8. `GET /api/{lang}/fasting/calendars` returns each calendar's coverage, source PDFs, and recorded Isbat decisions. Use it to tell the user which dates are supported.

Calendar coverage: `id` covers 2025-12-28 to 2027-12-31; `umm-al-qura` covers 1937-03-14 to 2077-11-16.

## Examples

```http
GET <BASE_URL>/api/en/fasting/days/today
GET <BASE_URL>/api/id/fasting/schedules?period=month&date=2027-03-01&types=monday_thursday,white_days
GET <BASE_URL>/api/id/fasting/schedules?period=range&days=90&format=ics&reminder=20:00
POST <BASE_URL>/api/en/fasting/days/2027-08-06
Content-Type: application/json

{ "fasting_dates": ["2027-08-04"], "observes_dawud": true }
```

## How to work

1. Inspect my project first: language, framework, HTTP client, UI toolkit, test setup, and how it handles configuration. Follow its conventions and add no dependency unless you need one.
2. Put the base URL in configuration (an environment variable or config file), never hard-coded.
3. Write one small API client module that owns the calls, the `{data}`/`{error}` unwrapping, timeouts (5 seconds or less per call), and the error handling above. Type the responses from `swagger/doc.json`.
4. Build the feature on top of that module, following the rules at the top of this brief.
5. Handle loading, empty, error, and out-of-coverage states in any UI you build.
6. Test the client against recorded sample responses, and add tests for: a `prohibited` day, an `obligatory_period` day (Ramadan), a 422 out-of-range error, and a 400 invalid date. Do not add tests that call the live API from CI.
7. Run my existing checks (tests, linter, type check, build) and report what passed. Say plainly what you could not verify.

WHAT I WANT BUILT: <describe the feature, for example "a daily notification that says whether tomorrow is a recommended fast, in Indonesian, using the Indonesian calendar">
````

## Tips for the person pasting this

- Give the agent a concrete feature in the last line. "Add a monthly fasting calendar page" works better than "integrate the API".
- If the agent cannot reach the internet, paste a real response from `<BASE_URL>/api/en/fasting/days/today` after the prompt.
- Agents that support tools can be given `<BASE_URL>/swagger/doc.json` or `<BASE_URL>/llms.txt` directly instead of the endpoint list.
