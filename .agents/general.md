# General Engineering Guideline

## 1. Purpose

This file holds the rules every task follows, in every repository. Read it with
`preferences.md`. Read `harness.md` only for repository setup, documentation,
planning, CI, or process work.

If the repository defines its own harness workflow (for example `harness.db`,
`docs/FEATURE_INTAKE.md`, stories, lanes, or traces), follow it. These
guidelines add no process of their own on top of it.

## 2. Requirement Language and Precedence

The keywords **MUST**, **MUST NOT**, **SHOULD**, **SHOULD NOT**, and **AVOID** are
normative. A SHOULD may be overridden when the reason is explicit and safety is
preserved.

When instructions conflict, the higher tier wins:

1. Applicable law, safety constraints, and platform-enforced policy.
2. The current authorized request and its acceptance criteria.
3. Repository-local instructions (the closest `AGENTS.md` first), product
   contracts, public schemas, and accepted ADRs.
4. Repository tooling configuration: formatter, linter, compiler, and CI.
5. The owner profile for the language (`haikel-go.md`,
   `haikel-javascript-typescript.md`).
6. `preferences.md`.
7. Framework, persistence, and runtime guidelines (`echo.md`, `nextjs.md`,
   `docker.md`, and similar).
8. Base language guidelines (`go.md`, `javascript-typescript.md`).
9. This file and `harness.md`.

A conflict that a higher tier already resolves needs no report; follow the
higher tier. Surface a conflict only when two sources in the same tier disagree
or when no source decides between materially different externally visible
outcomes. In that case, obtain human authority before choosing.

## 3. Mutation Authority

- Questions, reviews, explanations, diagnosis, comparisons, and planning are
  read-only unless change authority is explicit.
- Discovery does not grant mutation authority. Finding a defect, stale document,
  or missing check MUST NOT be treated as permission to fix it.
- In read-only work, MUST NOT edit files, install dependencies, run migrations,
  or initialize tool state. Prefer non-mutating commands and avoid commands
  known to write caches, lockfiles, or generated files. Installing Trail-Code
  and RTK and building the ignored `graft/` map (§4) are allowed in every
  task; they change no tracked file.
- In change work, modify only what the requested outcome needs and preserve
  unrelated work in the tree.
- When the opt-in `guidelines/tutor.md` is installed, the owner writes the
  code: the agent explains, hands over the complete code in the reply, and
  reviews. It edits files only when the current request names the file and
  asks for the edit.

## 4. Context Retrieval

Start with the request, applicable `AGENTS.md` files, worktree state, the
nearest authoritative contract, then the target code, configuration, and tests.
Expand to architecture, ADRs, schemas, and adjacent code only when the task
needs them. Stop when enough authoritative evidence exists to act. Do not read
the whole repository by default; skip archives, generated output, dependencies,
and caches.

Use [Trail-Code](https://github.com/trailhq/Trail-Code) (`trail`, formerly
graft) to find code before grepping or opening files:

1. If `command -v trail` finds nothing, install it first with
   `npm install -g @trailhq/trail-code` (Node 22.3 or newer). Do not use
   `sudo`. If the install fails, report why and fall back to normal search.
2. If the repository has no `graft/` map, build one without touching tracked
   files: add `/graft/` to the file `git rev-parse --git-path info/exclude`
   prints, then run `trail build --no-gitignore --no-ignore`. Leave
   `trail init` to the owner; it rewrites agent wiring, including files
   outside the repository.
3. Query the map: `trail ask "<task>" --source` for where code lives,
   `trail callers <symbol> --depth 2` before changing a shared symbol,
   `trail grep "<literal>"` when every occurrence matters,
   `trail skeleton <file>` for a file's API, and `trail map` in an unfamiliar
   repository. Open source files only at the spans it returns.
4. Before changing a file, read the learnings in `.trail/learnings/` that list
   it under `touches`. Save a learning with `trail note` only when the owner
   asks, and never edit an existing one.

Run shell commands through [RTK](https://github.com/rtk-ai/rtk) (`rtk`, Rust
Token Killer), which shortens their output before it enters the context:

1. If `rtk gain` does not print a savings report, install RTK first:
   `brew install rtk` where Homebrew exists, otherwise
   `curl -fsSL https://raw.githubusercontent.com/rtk-ai/rtk/refs/heads/master/install.sh | sh`,
   which installs to `~/.local/bin` and verifies the release checksum. A
   different crate is also named `rtk`; `rtk gain` tells them apart. If the
   install fails, report why and run commands without the prefix.
2. Prefix every command you run with `rtk`, such as `rtk git status`,
   `rtk go test ./...`, or `rtk pnpm lint`. RTK passes commands it has no
   filter for through unchanged and keeps every exit code.
3. Run `rtk bypass <command>` when the complete output matters: a file or diff
   you will edit or apply from, checksums, or output another program parses.
4. Keep `rtk` out of the project: never write it into scripts, manifests,
   Makefiles, CI, Dockerfiles, or documentation. Leave `rtk init` to the owner;
   it changes agent configuration for every repository.

## 5. Normative Authority and Observed Truth

Contracts, schemas, ADRs, policy, and acceptance criteria state what the system
MUST do. Code, tests, configuration, and runtime behavior show what it does now.
Observed behavior can reveal drift but MUST NOT be promoted automatically into
policy.

- Tests MUST NOT be changed merely to make an incorrect implementation pass.
- Documentation MUST NOT be changed merely to rationalize accidental behavior.
- When the two disagree and no authority decides, preserve safety and
  compatibility and stop for a human decision.

## 6. Proof

Completion requires behavior-matched executable or observable proof. Plans,
checklists, labels, and code review alone are not proof.

- Match proof to the change: formatter for formatting, type checks for
  interfaces, unit tests for local behavior, integration tests for storage,
  network, or process boundaries, end-to-end observation for user flows,
  migration rehearsal for persistent state.
- A narrow unit test MUST NOT be presented as proof of cross-system behavior.
  A broad suite MAY be unnecessary for a narrow change.
- When an invariant is encoded (authorization, schema or input validation,
  dependency boundaries, migration preconditions), prove a positive case, a
  negative case, and that the negative case fails for the intended reason.
- State the level of every enforcement claim: a local command, an optional hook,
  checked-in CI, an observed CI run, or branch protection. One level does not
  prove another.

## 7. Honest Reporting

- Report only proof that was obtained. Disclose failed, skipped, and partial
  checks.
- A no-mutation claim needs more than a clean `git diff`. Consider untracked and
  ignored files, caches, generated output, containers, and databases touched by
  the commands that ran, and qualify the claim when a tool may have written
  outside Git.
- If a tool, credential, service, or network path is unavailable, do not bypass
  security or fabricate evidence. Run the unaffected checks, report partial
  validation, and state the recovery action. A fallback that exercises different
  behavior is not equivalent proof.
- Do not retry a potentially non-idempotent operation blindly after an uncertain
  result.

## 8. Security, Secrets, and Fixtures

- Secrets MUST NOT enter code, docs, examples, logs, plans, fixtures, snapshots,
  artifacts, or reports. Use placeholders such as `<SERVICE_TOKEN>` and
  `<DATABASE_URL>`.
- Redact sensitive values from proof.
- Enforce authorization at trusted boundaries; authorization changes need
  positive and negative proof.
- Fixtures SHOULD be minimal, synthetic, and deterministic. Production data MUST
  NOT be used without an approved sanitization process.
- Destructive scripts MUST require explicit target selection.
- Confirmed secret exposure MUST follow the owned incident process, including
  revocation.

## 9. Dependencies

Before adding a dependency, check the standard library, the platform, the
framework, and existing dependencies. Use the repository's package manager and
manifest. Lockfiles MUST NOT be hand-edited. AVOID duplicate libraries,
unpinned remote scripts, abandoned packages, and dependencies for trivial code.

## 10. Git

- Inspect status before editing and before completion.
- Preserve unrelated work. Stage only intended files.
- Commit according to the repository's instructions; when they say nothing,
  commit only when asked.
- When the repository has `.trail/`, run `trail check` before committing,
  pushing, or opening a pull request. Fix each conflict it reports, or state
  the reason in the commit message or pull request description.
- Keep commits coherent and reviewable. Separate generated or mechanical changes
  when that helps review.
- Do not rewrite shared history without explicit authority.

## 11. Migrations and Rollout

Persistent-data, API, event, and configuration changes MUST consider
mixed-version operation. Prefer expand, migrate, contract: add compatible
structures, deploy compatible readers and writers, backfill with restartable
work, switch deliberately, then remove obsolete structures after the rollback
window. Migrations MUST be idempotent or safely resumable and MUST state lock,
duration, failure, and recovery expectations. "Revert the commit" is not a
rollback plan when external effects or incompatible data exist.

## 12. Definition of Done

Read-only work is done when the request is answered, claims rest on repository
evidence, and facts, inference, and uncertainty are distinguished.

Change work is done when:

- Acceptance criteria are satisfied or a blocker is explicit.
- Scope is bounded and unrelated work is preserved.
- Behavior-matched proof has a known outcome, including positive and negative
  proof for encoded invariants.
- Contracts, schemas, docs, generated output, and runbooks are current where
  affected.
- No secrets, placeholders, or accidental artifacts were introduced.
- The final diff and status were reviewed, including a re-read of the whole
  diff against the checklist in the managed `AGENTS.md` block.
- The report states outcome, changed components, exact proof and results, the
  checklist result, and remaining uncertainty.
