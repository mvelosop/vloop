# vloop

A Go CLI and Claude Code plugin that packages the autonomous loop: plan a brief
into tasks, then per task a fresh work session, a gate, an independent review,
one commit. B1–B7 were built **by** a shell loop, whose run history stays in
`.loop/state/` (`.loop/RETIRED.md`); from
B8 it builds itself with `vloop run`, one brief at a time, following `docs/design-notes/vloop-roadmap.md` — read that first; its
"Owns" column says what exists and what comes next. The domain — vocabulary,
invariants, contexts — is `docs/domain/README-domain.md`. The briefs live in
`docs/briefs/`, each with a `## Run record` once consumed.

## Which rules bind you

- **Started by `vloop run`** (or, for B1–B7, the shell loop) as a plan, work
  or review session: the loop's rules below and the vloop section bind you, all
  of them. You do not commit, you do one task, you set no status.
- **An interactive session with the operator**: you are the operator's hands,
  not a loop session. Writing a brief follows `/vloop:create-brief` (the
  design act, reviewed once with `/vloop:review-brief` in a separate session);
  running, verifying and closing one follows `/vloop:operate`. What this
  repository adds to both is in "Writing and operating briefs here" below. You
  may commit on work branches; merging, pushing and anything outward-facing
  wait for the operator's go-ahead. Rules 1, 2 and 8 below bind you too.

## Toolchain

Go, as pinned in `go.mod`; module `github.com/mvelosop/vloop`, binary built from
`./cmd/vloop`. The checks every change must pass:

```
go test ./...   go vet ./...   gofmt -l .   go mod tidy -diff
GOOS=linux go build ./...   GOOS=windows go build ./...
```

`gofmt -l .` and `go mod tidy -diff` print nothing on success.
`go run ./tools/check` runs them all, in any shell; it is the `[[check]]`.
`.vloop/config.toml` is this repo's own vloop config (`metrics.stacks = ["go"]`);
`.vloop/defects/` holds its recorded defects.

## Writing and operating briefs here

What this repository adds to `/vloop:create-brief` and `/vloop:operate`:

- **Scope comes from the roadmap.** A brief's row in the roadmap (`docs/design-notes/vloop-roadmap.md`, continued in `docs/design-notes/vloop-roadmap-b18-b21.md`) says what it owns; the rows after it are its out-of-scope list. At hand-over, point the row at the brief; at close, mark it **consumed**.
- **Bind by invariant:** walk `docs/domain/README-domain.md` → `domain-model.md` → the context and entity pages each part of the brief touches, and cite the invariants that apply by ID.
- **Every brief carries** real numbers from `.vloop/state/runs/` and `vloop metrics` (B1–B7's history is the shell loop's, under `.loop/state/runs/`), and gates in pwsh, portable: this is a mixed team, on macOS and Windows.
- **Verifying** runs every check in "Toolchain" above, by you.
- **Interventions:** after recording any, `tools/interventions-index.sh --write`; `--check` when verifying.
- **Releasing**, only when the operator asks: `go run ./tools/release prepare <version>` opens the release PR (it and `publish` refuse an untracked file: move it aside); merge it on the operator's go-ahead; then `go run ./tools/release publish <version>` tags, releases, proves the public install and, for a release that is not a candidate, moves `stable`. Record a `ceremony` intervention, install the release, and `vloop upgrade` each repository that uses vloop. See `tools/release/README.md`.
- **The acceptance briefs' flaws stay where they are.** A brief used for acceptance runs (the URL shortener template's) can hold a flaw kept on purpose from an earlier run, to see how the loop and the agents handle it. Don't fix it, and don't describe it anywhere a session or a later fix could learn it: issues, skills, evals, anything under `plugin/`. Record what the run showed in the operator notes and the design notes, in words that don't give the flaw away; a fix to vloop uses a synthetic case.

<!-- vloop:begin -->
## vloop

Sessions started by the vloop loop (plan, gate review, work, review, second review, verify) follow these rules:

1. Use repo-relative paths only, in files, logs and commit messages.
2. A work session does one task and stops; it does not start the next one.
3. Sessions never commit, set a task status or move git refs; the driver does.
4. A task is done only when its gate passes and the review passes it.
5. Halting cleanly with an account of what blocked you is a success; faking progress is the only failure.

In an interactive session you are the operator's hands: follow the operator's playbook (/vloop:operate), not these session rules. To write a brief, follow /vloop:create-brief; to review one, run /vloop:review-brief in a separate session. If /vloop:operate is not available, the vloop plugin is not loaded: say so, give the user the ways to load it (in Claude Code, claude plugin install vloop@vloop --scope project, after claude plugin marketplace add mvelosop/vloop@stable if Claude does not know the marketplace, or claude --plugin-dir "$(vloop plugin path)"; in Copilot CLI, trust this folder, since .claude/settings.json declares the plugin, or copilot plugin install vloop@vloop after copilot plugin marketplace add mvelosop/vloop#stable, or copilot --plugin-dir "$(vloop plugin path)"), and meanwhile work from vloop --help.

When the default branch has moved, the current plan — .vloop/state/state.json, .vloop/state/plan.md and .vloop/state/gates/ — is one unit, and the work branch's survives whole: never mixed with the default branch's, never replaced by it. Bring the default branch into the work branch with a merge, not a rebase, and keep those three from the work branch; /vloop:operate has the commands. The squash then carries the branch's plan to the default branch. The run records beside them (the run, journal, metrics and brief-review folders, .vloop/interventions/ and .vloop/defects/) are named for their brief, run or date and do not conflict.

Written by vloop 0.15.0-rc.13. `vloop upgrade` rewrites this section, from its vloop:begin comment to its vloop:end comment, so edits here are lost; put your own rules outside it.
<!-- vloop:end -->

## Rules for any session working here

1. **All durable state stays in this repo.** Never write session state, memory,
   or config to `~/.claude` or any other global location. Drift there is
   invisible and unrepeatable. This is the rule everything else rests on.
2. **Repo-relative paths only** — in files, logs, journal entries, and commit
   messages. Never `/Users/...`. Write `~/...` if you must show an absolute
   path. The driver masks `$HOME` and the username out of everything it
   persists, but that is a backstop, not your excuse.
3. **One task per iteration.** Do the task you were given and stop. Do not start
   the next one even if it is trivial and you have the context. Running ahead
   desynchronizes the plan from reality and is the main failure mode of
   autonomous loops.
4. **You do not set task status.** The work session *proposes*; the gate and the
   review *dispose*. Status transitions belong to the driver.
5. **You do not commit.** The driver makes exactly one commit per iteration,
   covering code, state, journal and telemetry together.
6. **A task is done only when its verify command exits 0 and the review session
   passes it.** Claiming done without both just costs an attempt.
7. **No web access.** `WebFetch`/`WebSearch` are denied so a run cannot drift
   with the internet. Package installs are fine.
8. **Halting cleanly, with a clear account of what blocked you, is a success.
   Faking progress is the only real failure.**
