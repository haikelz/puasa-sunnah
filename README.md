# Puasa Sunnah API

An HTTP API that tells you which days are sunnah fasting days (_puasa sunnah_), in English and Indonesian. Ask about one date, or get a whole week, month, or year. No API key needed.

> **Planning information, not a fatwa.** Hijri dates differ between countries, communities, and authorities. Ask a qualified scholar about personal rulings.

## Try it

```bash
curl https://<your-deployment>/api/en/fasting/days/2027-03-11
```

```json
{
  "data": {
    "date": "2027-03-11",
    "weekday": "Thursday",
    "hijri": { "year": 1448, "month": 10, "day": 2 },
    "verdict": "recommended",
    "recommendations": [
      { "key": "monday_thursday", "name": "Thursday fast", "evidence": "Jami` at-Tirmidhi 747" }
    ],
    "restrictions": [],
    "notes": [],
    "disclaimer": "Planning information only. ..."
  }
}
```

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

Every endpoint, parameter, and response schema is in the Swagger UI at `/swagger/index.html` (JSON at `/swagger/doc.json`).

## Which fasts it knows

Mondays and Thursdays, the White Days (13–15 of each Hijri month), six days of Shawwal, Ashura, the first nine days of Dhu al-Hijjah, Arafah, and the Fast of Dawud. It never lists Ramadan, Eid, or Tashriq days as voluntary fasts. Sources and caveats for each rule are in [docs/RULES.md](docs/RULES.md).

## Which calendar

A Hijri month starts on different days depending on the authority, so you choose with `calendar`:

- `id` (default): the Indonesian Kemenag calendar, 28 Dec 2025 to 31 Dec 2027. Sidang Isbat decisions can move Ramadan, Syawal, and Zulhijah.
- `umm-al-qura`: the Saudi civil planning calendar, 1937 to 2077.

A date outside the chosen calendar returns `422`. The API never switches calendars on its own, and each response says which one it used.

## Use it from an AI agent

Paste the prompt in [docs/AI_INTEGRATION.md](docs/AI_INTEGRATION.md) into your coding agent. It explains the endpoints and the religious-accuracy rules, so the agent builds the integration correctly. Tools that read [llms.txt](https://llmstxt.org) can fetch `/llms.txt` from the API itself.

## Good to know

- Success is `{ "data": ... }`. Errors are `{ "error": { "code": 400, "message": "..." } }`.
- Dates are `YYYY-MM-DD` in `Asia/Jakarta`. Weeks run Monday to Sunday.
- Personal history you send is used for that request only. It is never stored or logged.
- Explicit dates are cached for a day; "today" for five minutes.

## Run it yourself

Needs Go 1.26 or later.

```bash
go run ./cmd/api
curl http://localhost:8080/api/en/fasting/days/today
```

`PORT` sets the port (default `8080`) and `APP_NAME` sets the name `/health` reports. For live reload, install [Air](https://github.com/air-verse/air) and run `air -c .air.toml`.

Docker: `cp .env.example .env && docker compose up --build`.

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
swag init -g main.go -d cmd/api,internal/app,internal/domains/fasting -o internal/domains/swagger/generated
```

Architecture, calendar-data upkeep, and the religious-accuracy rules are in [AGENTS.md](AGENTS.md). To change a rule, see [docs/RULES.md](docs/RULES.md).
