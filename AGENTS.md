# Engineering guide for Puasa Sunnah API

This file governs the whole repository. Preserve both technical correctness and religious humility. This is a production-grade API that provides calendar-based planning information; it does not issue fatwas or decide a user's personal obligation.

## Definition of done

For code changes, run the narrowest relevant tests, then before finishing run:

```bash
gofmt -w <changed-go-files>
go test ./...
go vet ./...
go build -o bin/api ./cmd/api
```

For Vercel configuration changes also run `npx vercel build` when the Vercel CLI is available. Do not claim production deployment was tested unless an authenticated `npx vercel --prod` actually completed and the deployed health endpoint was checked.

Local development uses `air -c .air.toml`. Keep Air build output under ignored `tmp/air/`; do not point it at `bin/` or commit generated binaries. If the API entrypoint moves, update both `.air.toml` and `vercel.json`.

## Architecture constraints

- This is a modular monolith with module-owned delivery, use-case, and repository boundaries.
- `cmd/api` owns process lifecycle and graceful shutdown.
- `internal/app` is the composition root. Wire concrete dependencies explicitly there.
- Business modules live in `internal/domains/<module>`.
- A module root owns entities, DTOs, and narrow interfaces. Implementations belong in `usecase/`, `repository/`, and `delivery/http/` as needed.
- Fiber belongs only in delivery and app wiring. Never pass `*fiber.Ctx` to a use case or repository; pass `context.Context`.
- Use cases own rules and orchestration. Repositories own persistence/provider details. Do not add a repository for deterministic in-memory logic.
- Cross-module calls use narrow interfaces and constructor injection, never another module's concrete implementation or a service locator.
- Load environment configuration once through `internal/config`; domains must not call `os.Getenv`.
- Keep the API stateless. Vercel instances can be replaced between requests, and their bundled filesystem is read-only apart from temporary scratch space.
- Prefer the smallest implementation that preserves these boundaries. Do not create shared `utils`, `helpers`, or `models` catch-all packages.

When persistence becomes necessary, define the repository contract in the consuming module, keep SQL/database types out of the contract, use explicit versioned migrations, and make transaction boundaries match complete business state changes. Do not auto-migrate during API startup.

## HTTP conventions

- Prefix business routes with the required response language (`/api/en` or `/api/id`) and retain `/health` for platform probes. Do not add a version segment.
- Successful resources use `{ "data": ... }`; errors use `{ "error": { "code": <status>, "message": "..." } }`.
- Parse and validate transport input in delivery, but keep business/date validation in the use case.
- Return arrays as `[]`, not `null`.
- Derive weekdays from strict ISO `YYYY-MM-DD` dates.
- Keep Fiber-specific error mapping in delivery/app layers.
- Document every public endpoint with Swag annotations and concrete envelope schemas. After route or model changes, run `swag init -g main.go -d cmd/api,internal/app,internal/domains/fasting -o internal/domains/swagger/generated` and commit `internal/domains/swagger/generated/`.
- Swagger UI is served at `/swagger/index.html`; generated Swagger JSON is served at `/swagger/doc.json`. Never hand-edit generated Swagger files.

## Islamic-domain invariants

Religious accuracy has higher priority than convenience.

1. **Do not silently infer authoritative Hijri dates.** Computed calendars are estimates/planning tools. Month starts can differ by accepted authority and locality. `/classify` takes an explicit Hijri date. `/days` derives one only from the caller-selected calendar (default `id`) and discloses that source; never guess an authority.
2. **Restrictions precede recommendations.** Ramadan is an obligatory period, not voluntary. Eid al-Fitr (1 Shawwal), Eid al-Adha (10 Dhu al-Hijjah), and Tashriq (11–13 Dhu al-Hijjah) must suppress ordinary voluntary recommendations. Preserve documented exceptional cases as caveats rather than broad permissions.
3. **Separate fixed-date rules from personal patterns.** Monday/Thursday, Ayyam al-Bid, Ashura, Arafah, and fixed prohibited days can be classified from one request. Six completed Shawwal days, three selected monthly days, Dawud alternation, Friday paired with an adjacent day, and personal make-up obligations require history or context. Evaluate those patterns only from history the caller sends to `POST /days/{date}` or `POST /patterns`, return them apart from fixed-date recommendations, and never store or log that history. A plan may project the Dawud alternation forward, but it stops at the first Ramadan or prohibited day and says so; never project six Shawwal days the caller has not recorded.
4. **Arafah requires pilgrim context.** Do not recommend the Arafah fast to a pilgrim standing at Arafah as though the same rule applied unconditionally.
5. **Do not turn disagreement into certainty.** Consecutive Shawwal days, combining intentions, Friday/Saturday details, local moon-sighting choices, and personal exemptions can involve jurisprudential differences. Label caveats and direct users to qualified scholars.
6. **Keep evidence traceable.** Material rules need a primary Qur'an/hadith reference and, where interpretation is not direct, recognized scholarly review. Do not use SEO calendar sites as the authority for production rules.
7. **Keep the disclaimer.** Outputs are planning information, not a fatwa. Do not promise reward, acceptance, or individual legal status.

Core rules and references are documented in `docs/RULES.md` and returned by `GET /api/{language}/fasting/rules`. Any rule change requires boundary/precedence tests in both supported languages. Before production release, seek review from qualified Islamic scholars, especially for Indonesian users and Kementerian Agama calendar policy.

## Calendar data

- Schedule generation uses the official yearly `Kalender Hijriah Indonesia` PDFs from Ditjen Bimas Islam, transcribed into `internal/domains/fasting/repository/kemenag/<year>.json`. There is no documented public Kemenag calendar API; do not claim one exists.
- The Kemenag repository is bounded by the transcribed years. Never extrapolate month lengths or label a generic MABIMS calculation as official Kemenag data.
- Schedule callers may explicitly select `calendar=id|umm-al-qura`; omitted values default to `id`. Never silently fall back from one source to the other.
- Umm al-Qura is a Saudi civil/planning calendar. Preserve its data provenance, supported range, planning status, and warning that other accepted authorities and localities can differ.
- Every schedule response must expose source URL, publisher, coverage, planning status, and a source-appropriate caveat. Indonesian calendar responses must state that Sidang Isbat can supersede Ramadan, Shawwal, or Dhu al-Hijjah planning dates.
- Weeks are Monday–Sunday. Months and years use Gregorian boundaries in `Asia/Jakarta`.
- Add a new year only from a Kemenag publication: add `<year>.json` with the PDF URL, SHA-256, coverage, and every month start (including the month in progress on 1 January), add transition tests, verify the full Gregorian year, and update the coverage dates in `README.md` and `docs/RULES.md`. `.github/workflows/kemenag-calendar.yaml` only opens an issue; never let automation write calendar data.
- Record a Sidang Isbat decision only from a Kemenag announcement: add it to that year's `isbat_decisions` with `month_start`, `decided_on`, and the announcement URL on a `kemenag.go.id` domain. When the decision differs from the PDF, add a test for the moved boundary. Keep the Isbat caveat even when some months in a response have a decision.
- Unsupported ranges must return an explicit error. Do not degrade to a different calendar authority. One exception: a rolling feed (`period=range` with `days` and no `start`) stops at the last covered day and says so in `notes`; it never adds dates past the coverage.

## Vercel deployment constraints

- Production uses Vercel's Go Framework Preset, not a Docker container. Keep `go.mod` at the repository root and the executable entrypoint at `cmd/api/main.go` unless `vercel.json` is updated in the same change.
- The process must listen on Vercel's runtime-provided `PORT`. Never replace it with a fixed production port; the local default may remain 8080.
- Keep `vercel.json` configured with `"framework": "go"`. Its build must emit a runnable binary from `./cmd/api`.
- Do not commit `.vercel/` or credentials. Configure production environment variables through Vercel project settings or the Vercel CLI.
- Treat the runtime filesystem as ephemeral. Persist future durable data in an external service, not local files.
- Ask before running `npx vercel --prod` because it changes shared production infrastructure. `npx vercel build` is safe local validation.

<!-- AI-GUIDELINES:BEGIN -->
## AI Engineering Guidelines

Read `.agents/general.md` and `.agents/preferences.md` for every task. Then select the smallest matching context profile below. Do not read every installed companion by default. Precedence follows `.agents/general.md` §2: repository-local instructions win, then the `haikel-*` owner profile, then the other guidelines.

Follow every checklist below on every task, even before opening the files they cite, and check your diff against them before reporting the work as done.

### Core Checklist

These rules apply to every task. Each one summarizes a section of the installed
guidelines; open that section when the line is not enough. Repository-local
instructions still win (`.agents/general.md` §2).

- **Read-only unless asked.** Questions, reviews, plans, and diagnosis change no
  file. Change work touches only what the request needs and preserves unrelated
  work (`.agents/general.md` §3).
- **Find code with Trail-Code, run commands through RTK.** Install `trail` and
  `rtk` when missing, query the graft map before grepping, and prefix shell
  commands with `rtk` (`.agents/general.md` §4).
- **Smallest complete change.** No new dependency, helper, wrapper, or layer
  without a current need. "Every" and "all" mean an inventory of the whole
  scope, not a sample (`.agents/preferences.md` §1).
- **Formatter first, then rhythm.** Run the repository formatter, then add one
  blank line between execution phases. Keep an operation beside its error
  check, keep consecutive guards together, and never leave doubled blank lines
  or blank lines inside braces (`.agents/preferences.md` §2–3).
- **Vertical and keyed.** Expand calls, literals, and signatures with several
  meaningful parts to one item per line. Use keyed fields for domain state,
  dependencies, and results (`.agents/preferences.md` §2).
- **No comment unless critical.** No narration, history, section banners, or
  commented-out code. A comment states why, in one or two lines
  (`.agents/preferences.md` §9).
- **Finish the experience.** UI work covers loading, empty, error, disabled,
  success, responsive, keyboard, and reduced-motion states, checked in the
  rendered page (`.agents/preferences.md` §1, §5).
- **Prove it.** Run the checks that match the change and report only proof you
  obtained, including failed and skipped checks (`.agents/general.md` §6–7).
- **No secrets anywhere.** Use placeholders such as `<DATABASE_URL>` in code,
  docs, fixtures, logs, and reports (`.agents/general.md` §8).
- **Git only as asked.** Commit when asked, as atomic Conventional Commits.
  Never push, merge, or deploy without explicit authorization. Run
  `trail check` before committing when the repository has `.trail/`
  (`.agents/general.md` §10).
- **Self-review before "done".** Re-read your whole diff against this checklist
  and any stack checklist below. Fix each miss, then report every item as pass,
  fixed, or not applicable (`.agents/general.md` §12).

### Go Checklist

These rules summarize `.agents/guidelines/haikel-go.md`; open its section when the line
is not enough.

- **Layers.** Route, then HTTP handler, then domain usecase, then repository
  interface, then GORM. Handlers never build repositories, usecases never see
  `echo.Context`, and GORM stays in repositories. Wire dependencies once at
  startup (§1, §4).
- **Layout and names.** Put `dto.go`, `errors.go`, `repository.go`, and
  `usecase.go` in `internal/domains/<domain>/`, with implementations in
  `delivery/http/`, `repository/`, and `usecase/`. Name types `OrderHandler`,
  `OrderUsecase`, and `OrderRepository`, with receivers `h`, `u`, and `r`
  (§1).
- **Three import groups.** Standard library, then module-local, then
  third-party, separated by one blank line. Never merge them into one block
  (§2).
- **Constructors.** Return the domain interface from a keyed, multiline
  literal. Do not validate dependencies or return an error (§2).
- **Declarations.** Name transport types `Dto<Action><Noun>`. Order struct tags
  `json`, then `form` or `query`, then `gorm` or `swaggertype`, then
  `validate`. Declare one field per line, keep status values in one `const`
  block, and never use positional literals for application structs (§2).
- **Errors.** Wrap with the operation, such as
  `fmt.Errorf("lock order: %w", err)`, never "failed to ...". Never return
  `err.Error()` to a client. Match missing rows with
  `errors.Is(err, gorm.ErrRecordNotFound)` (§3–4).
- **Data safety.** Query through `r.Conn.WithContext(ctx)`, keep money in
  integer units, and never interpolate request values into SQL identifiers
  (§4–5).
- **API docs.** Document every HTTP service with swaggo: a godoc block on each
  handler, general annotations above `main`, and a committed `docs/` from
  `go tool swag init -g cmd/app/main.go -o docs --parseDependency`. Never
  hand-edit `docs/` or pass `--useStructName`. Write `// @Summary List orders`
  with one space after each tag; never align annotations or run `swag fmt`
  (§3).
- **Verify.** Run `golangci-lint fmt --diff ./...`, `golangci-lint run ./...`,
  `go vet ./...`, `go test ./...`, `go build` of the entrypoint, and
  `git diff --check` (§8).

### Context profiles

- **Repository setup, documentation, planning, CI, or process:** `.agents/harness.md`.
- **Go language, package, or service work:** `.agents/guidelines/go.md` and `.agents/guidelines/haikel-go.md`.
- **Fiber HTTP work:** `.agents/guidelines/go.md`, `.agents/guidelines/haikel-go.md`, and `.agents/guidelines/fiber.md`.
- **Container, Compose, delivery, or runtime work:** `.agents/guidelines/docker.md`; add an application profile only when its build or runtime behavior also changes.
- **Cross-cutting work:** use the union of only the affected profiles and state why each additional document is needed.
<!-- AI-GUIDELINES:END -->

<!-- graft:start -->
## Graft — repo context graph

This repo is indexed in `graft/`: small linked markdown nodes that explain each
system and carry exact file:line spans, kept in sync with the code through git.

For ANY task here — understanding how something works, finding where code lives,
or scoping a change — get context from the graph before grepping or opening
source files. Re-ask freely (it's cheap) and reuse literal identifiers you
already have (symbol, error string, file name) as the query. New to this repo?
Run `graft map` first — a token-budgeted orientation (dir clusters, hubs,
hotspots), no LLM, no key.

- Run `graft ask "<your question>" --source` → ranked nodes with the relevant
  code spans inlined (each hit's ≤8-line crux by default; `--full` for whole
  definitions when the crux isn't enough). Match the tool to the task shape:
  for understanding or editing, the top node IS the answer — cite its
  `covers:` file:line spans and edit straight from `--source`. For
  exhaustive tasks ("every occurrence / every caller of this pattern"), ranked
  results are top-N, not complete — run `graft grep "<literal>"` instead
  (exhaustive over indexed files, grouped by enclosing symbol), falling back
  to raw `grep -rn` only for unindexed files.
- `graft skeleton <file>` → every definition's signature + span, ~10× cheaper
  than reading the file; use it to skim an API surface.
- `graft callers <symbol>` gives precomputed, exact edges — who calls this.
  Add `--direction out` for what it calls, or `--depth N` to walk
  transitively for the full blast radius. For structural questions, skip
  ranking and use this directly.
- Or browse: `graft/INDEX.md` lists every node; follow the links.
- Monorepos and folders of multiple repos rank fairly across sub-projects —
  hits carry `[scope/]` labels naming which one they're from. Narrow with
  `graft ask "<task>" --in <scope>/` once you know where you're working.

If a returned span is truncated ("+N more lines"), open the file at that exact
range before finalizing. Only open source files when a node genuinely lacks a
needed detail, and then at the exact file:line the node points to — never
re-read whole files.

After big code changes, refresh the graph with `graft build` (deterministic,
no API key, $0).
<!-- graft:end -->
