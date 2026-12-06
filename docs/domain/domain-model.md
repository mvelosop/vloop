---
name: domain-model
description: Binds vloop's whole-product model — the aggregates and their relations, the glossary every brief and session uses, the identifiers, the on-disk layout, and the numbered invariants (B-, P-, S-, R-, M-, C-) briefs cite instead of restating
---
# Domain model

As built through B6. Planned parts are marked *(planned, Bn)* and listed under
[Gaps](#gaps).

## The aggregates

```mermaid
classDiagram
  direction LR
  class Brief {
    name
    status: draft|ready|consumed|abandoned
    depends-on[]
    language sections
  }
  class Plan {
    run_id
    base, branch, shell
    status
  }
  class Task {
    id T<n>
    acceptance[], verify
    status, attempts
    gate_history[]
    area, kind, model, effort
  }
  class Run {
    folder
    ended: status
  }
  class Iteration {
    n, task, attempt
    outcome
  }
  class Session {
    phase: plan|work|review
    model, effort, cost, duration
  }
  class Proposal
  class Verdict { PASS|FAIL, findings[] }
  class Defect {
    origin, found-by, kind
    derived | recorded
  }
  class Metrics { per brief, per task }

  Brief "1" --> "0..*" Brief : depends-on
  Brief "1" --> "0..1" Plan : planned into
  Plan "1" *-- "1..*" Task
  Brief "1" --> "0..*" Run : run as
  Run "1" *-- "0..*" Iteration
  Iteration --> "1" Task
  Iteration *-- "1..2" Session : work, review
  Session --> "0..1" Proposal : work writes
  Session --> "0..1" Verdict : review writes
  Iteration --> "0..*" Defect : gate or review failure derives
  Brief --> "0..*" Defect : recorded against
  Brief --> "1" Metrics : measured as
```

- A **Brief** is the only input vloop takes about a project. Everything upstream
  of it (the design act, other kinds of brief) belongs to the consumer; the plugin
  offers `/vloop:create-brief` and `/vloop:review-brief` for the design act, but
  vloop never starts them and the brief stays its only input.
- A **Plan** is a brief decomposed into **Tasks**. There is one plan per repo at
  a time, and it belongs to the branch that planned it.
- A **Run** is one invocation of the driver on a plan. A brief may take several
  (a halt and a resume). A run is a sequence of **Iterations**, each on one task:
  a work **Session**, the gate, then (if the gate passed) a review Session.
- **Defects** are either derived from iterations (a gate failure, a review
  finding) or recorded by the operator as files.
- **Metrics** are computed per brief — from its runs, its commits, its plan in
  git and its defects — never stored as the source of truth.

## Glossary

| Term | Meaning |
| --- | --- |
| **operator** | the human who writes briefs, runs the loop, verifies, closes and merges — or an interactive session acting as the operator's hands |
| **design act** | turning the operator's intent into a loop brief; upstream of vloop; the plugin offers `/vloop:create-brief` and `/vloop:review-brief` for it, and the brief stays vloop's only input |
| **brief**, **loop brief** | `B<YYYYMMDD-HHMM>-<slug>.loop-brief.md`: the contract a run executes |
| **name**, **run id** | a brief's file name without `.md`; the name without `.loop-brief` |
| **plan** | the brief as tasks, in `state.json` |
| **task** | one independently verifiable unit of a plan, with its acceptance and its gate |
| **gate** | a task's `verify` and its gate folder: the planner's judge of the task's contract; the driver runs every done task's gate each iteration |
| **check** | one of the plan's repository tests or health checks, named and scoped by path globs; run after every iteration whose changes match, and all once in a final pass |
| **gate fixtures** | the files of a task's gate folder, `.vloop/state/gates/<task id>/`, written by the plan session and stamped in the plan; the work session cannot change them |
| **gate review** | the session that judges the plan's gates on the base before any work: `PASS` or `FAIL`, two rounds |
| **gate scratch** | the git-ignored folders (`run.gate-scratch`) where a gate copies its oracle to run it; emptied after every gate |
| **gate shell** | the shell a plan's gates are written for: `sh`, `bash`, `pwsh`, `powershell`, `cmd` |
| **attempt** | one failed try at a task; `attempts` counts them |
| **iteration** | one pass of the driver: pick a task, work, gate, review, commit |
| **run** | one driver invocation; its telemetry is a run folder |
| **session** | a fresh process of its phase's agent (Claude Code by default): `plan`, `gate-review`, `work`, `review`, `second-review` or `verify`; sessions share nothing but files |
| **proposal** | the work session's report on its task |
| **verdict** | the review session's independent `PASS` or `FAIL`, with findings |
| **second review** | an optional review session by a second reviewer (any agent and model) of the same task, after the primary (`run.second-review`); it decides nothing unless the mode is `both-pass` |
| **dissent** | a second review's verdict that differs from the primary's; the end of the run lists them and the operator reads them at close |
| **hook** | `vloop fence hook`, the `preToolUse` command every Copilot session runs: it judges each tool call against the review fence (the plan fence in a plan session, the work fence in a work session, the verify fence in a verify session, the gate-review fence in a gate-review session) and fails closed; a line before the driver's checks, not a replacement |
| **finding** | one problem a verdict names, with a kind |
| **journal** | the append-only per-brief log of iterations, one entry each |
| **driver** | the program that owns status, runs gates and commits (`.loop/run.sh`; `vloop run`); see [the driver](../guide/concepts.md#the-driver) |
| **fence** | the permission settings loop sessions run under |
| **work branch** | the branch a run happens on, named for the run id |
| **close** | recording findings, freezing metrics, writing the run record, marking the brief consumed |
| **release** | the brief's merge to the default branch |
| **snapshot** | a brief's metrics frozen at close |
| **defect** | a problem with an origin and a catcher; derived or recorded |
| **stack preset** | built-in path globs that classify a language's lines |
| **workspace** | a file listing several repos whose metrics are read together |
| **intervention** | anything the operator did around a run besides testing, with the options the model proposed and the operator's decision |

## Identifiers

| Entity | Identifier | Example |
| --- | --- | --- |
| brief | name | `B20260930-0929-vloop-close-export-workspace.loop-brief` |
| plan, run, journal | run id | `B20260930-0929-vloop-close-export-workspace` |
| run folder | start time | `20260930-121245` |
| task | `T<n>`, unique in the plan | `T3` |
| session record | `NNN-<phase>` within a run folder | `003-work` |
| recorded defect | `D<YYYYMMDD-HHMMSS>-<slug>` | `D20260930-080912-no-gate-ran-go-mod-tidy-diff` |
| derived defect | `<run id>/i<iteration>-gate`, `…-review-<n>` | `B20260101-0900-a/i2-gate` |
| intervention | `I<YYYYMMDD-HHMMSS>-<slug>` | `I20260929-222431-t1-blocked-twice-on-a-gnu-only-grep-patt` |
| JSON document | `schema: <name>/v<n>` | `state/v1` |

Identifiers made before B15 end in minutes (`D<YYYYMMDD-HHMM>-<slug>`); old IDs stay as they are and are still accepted everywhere.

## On disk

```
docs/briefs/<name>.md                     the briefs
docs/briefs/context-files/<brief id>/     external context a brief cites, copied in with its source and date
.vloop/config.toml                        the repo's config
.vloop/README.md                          what vloop and the folder are, owned by vloop
.vloop/state/state.json                   the plan            (the shell loop's is .loop/state/)
.vloop/state/plan.md                      the plan, rendered for people
.vloop/state/gates/<task id>/               the gate fixtures, written by the plan session
.vloop/state/journals/<run id>.md         the journal
.vloop/state/runs/<run id>/<folder>/      sessions/, iterations.jsonl, reports/, run.log
.vloop/state/metrics/<run id>.json        the snapshot, written by close
.vloop/state/brief-reviews/<run id>/<folder>/  a brief review's report and session record, written by vloop brief review
.vloop/defects/<id>.md                    recorded defects
.vloop/interventions/<id>.md              recorded interventions (data)
.vloop/tmp/proposal.json                  the work session's report, read back by the driver
.vloop/tmp/verdict.json                   the review session's verdict, read back by the driver
.vloop/tmp/verify.json                    the verify session's findings report, kept by the driver as reports/verify.json
.vloop/tmp/brief-review.json            the review-brief session's report, kept by vloop brief review
.vloop/tmp/checks.json                    the checks that ran this iteration, handed to the review session
.vloop/tmp/gate-verdict.json               the gate review session's verdict, read back by the driver
.vloop/tmp/gate-dispute.json               a work session's gate dispute, read by the gate review ruling it
.vloop/tmp/gate-dispute.log                where the gate failed for the disputing session, read by the gate review
.vloop/tmp/gate-ruling.json                the gate review's ruling on a dispute (gate-ruling/v1), read back by the driver
.vloop/tmp/gate-ruling/<id>/               a replacement gate's folder, proposed by the gate review
.vloop/tmp/request-ruling.json             the review's ruling on an operator request (request-ruling/v1), read back by the driver
.vloop/tmp/plan-problems.md                what the plan session must revise, written by the driver
.vloop/tmp/plugin/<version>/              the plugin extracted for sessions
.vloop/tmp/fence/<version>/settings.json  the fence extracted for sessions
```

`.vloop/tmp/` is cleared between sessions (S1): at run start, before every work
session, the final pass and the verify session, everything but the run's
`.running` lock.

## Invariants

Numbered so a brief can cite one instead of restating it. **As built** unless
marked.

### Briefs — B

- **B-1** Only loop briefs are vloop's input: files named `<name>.md` with
  `<name>` = `B<YYYYMMDD-HHMM>-<slug>.loop-brief`, in `docs/briefs/`. Any other
  file there is invisible to vloop.
- **B-2** A brief's frontmatter `status` is `draft`, `ready`, `consumed` or
  `abandoned`. Only `ready` is checked and plannable; `consumed` and
  `abandoned` are terminal. A brief runs once: its journal existing means it
  has run.
- **B-3** A brief's headings come from its repo's language heading set. There is
  no cross-language fallback.
- **B-4** A rule that reads a brief reads a named section, never the whole text.
  The task estimate is the `<n> to <m> tasks` phrase (`<n> a <m> tareas`) in
  `## Shape` (`## Forma`) only.
- **B-5** A binding reference is one repo-relative path, a separator and a
  reason; it must resolve, and a cited directory must have an entry point
  (`README.md`, `index.md` or `README-*.md`).
- **B-6** `depends-on` names loop briefs, has no cycles, and a brief is ready to
  plan when every dependency is `consumed`. A cycle is reported starting from
  its lexicographically smallest name.

### Plans and tasks — P

- **P-1** One plan per repo, belonging to the branch that planned it.
- **P-2** Only the driver changes a task's or a plan's status. Sessions propose.
- **P-3** Every task has an id `T<n>` unique in the plan, a non-empty
  `acceptance` and a non-empty `verify`; `depends_on` resolves and is acyclic.
  A task has no `files`; the plan has at least one check.
- **P-4** Gates are authored before the work they judge. A gate's judge is the
  planner's — its verify and its gate folder — and no task writes it; it is
  checked on the base and by the gate review before any work. Replacing a gate
  or its fixtures records the old ones, a reason and who replaced them in
  `gate_history`. The operator may replace a gate; so may the loop, when the gate
  review rules on a work session's dispute that the gate is wrong and the driver
  checks the replacement (it passes the gate's shape rules, runs no check, fails
  without the task's work and passes with it), recorded with `by: loop`.
- **P-5** A plan's gates are written for the plan's `shell`, which governs them
  from then on — not the config.
- **P-6** Model and effort for a task's session of kind `k`: the task's
  `model.k`/`effort.k`, else `VLOOP_MODEL_<K>`/`VLOOP_EFFORT_<K>`, else the
  config file, else the default.
- **P-7** A plan's checks are the repository's tests and health checks, named
  and scoped by path; they pass on the base, run after every iteration whose
  changes they match, and all run once when the last task is done.
- **P-8** A gate judges the brief's contract from outside the work: it never
  runs the repository's suite, a check, or a test a task writes. The checks run
  the tests (P-7). Every acceptance criterion is judged by its task's gate, by a
  check the plan holds, or by the review.

### Sessions — S

- **S-1** A session is a fresh process; sessions share nothing but files.
- **S-2** Sessions never commit, never set status and never move git refs. The
  fence denies the commands. The fence is advisory; the driver is the boundary. It halts (exit 9) if a ref, a key of `.git/config` or the git hooks change during a session or a gate — a key of `.git/config` changes, other than those `run.git-config-ignore` and the built-in editor keys ignore — and restores what a session changed among the driver's inputs. For a Copilot session it also halts (exit 9) when a call that ran is one the fence denies, or when the binary the fence hook runs changed. Refs under refs/remotes/ and the keys `branch.<name>.remote` and `branch.<name>.merge`, for any branch name, are not watched: a push or a fetch changes them.
- **S-4** A session writes nothing under `.git/` and nothing under `.vloop/` but `.vloop/tmp/` — the plan session also writes the plan and its gate folders.
- **S-3** A work session does exactly one task. A review session judges it
  independently, from the diff and the acceptance, not from the proposal's
  summary. A review of an operator request judges the request against the diff
  and the rules it cites, not the session's word for it.

### Runs — R

- **R-1** The driver makes exactly one commit per iteration, covering code,
  plan, journal and telemetry together.
- **R-2** A run happens on a work branch named for the run id, never on the
  default branch. *(Enforced by `vloop run`, which creates the work branch before
  the base checks and commits the run's empty plan there.)*
- **R-3** A run ends with one of the driver's exit codes: 0 complete, 1
  preflight, 2 blocked, 3 stalled, 4 max iterations, 5 not converging, 6 cost
  ceiling, 7 session error, 8 repeat blocked, 9 refs or repository configuration moved, or a Copilot session got past its fence, 10 needs the operator (no task is
  ready and one awaits the operator).
  Exit 2 also covers a plan the gate review failed twice and a final check pass
  that failed.
- **R-4** A run plans only a `ready` brief that passes the check, with its dependencies consumed, from a clean tree; every gate and session runs under a timeout and leaves no process behind.

### Measurement — M

- **M-1** Metrics are keyed by brief and recomputed from raw sources; sums use
  unrounded values.
- **M-2** Lines are added non-blank lines. **Delivered** is the plan's base to
  the brief's last run commit; **churn** is every task commit summed.
- **M-3** A path's category is decided by the first layer that matches:
  always-excluded (`.vloop/**`, `.loop/**`), the repo's globs, the stack
  presets, else `other`. A stack may be scoped, `<stack>@<path>` (for example
  `csharp@services/api`): a path's scope is the longest scoped path containing
  it, and inside a scope only that scope's stacks apply, matched relative to the
  scope's directory.
- **M-4** A defect has one origin (`brief`, `plan`, `work`, `env`) and one
  catcher (`gate`, `review`, `operator`, `user`). Derived defects are computed on
  every call, never stored. A recorded defect is an escape: it is
  **escaped** when its `created` time is after the committer time of its
  brief's release commit (M-5), whatever its `found-by`; otherwise it counts by
  catcher (`gate`, `review`, `operator` before release, `user` after).
- **M-5** A brief is released at the first commit on the default branch where it
  is `consumed`. The default branch is `origin/HEAD`'s target, else `main`, else
  `master`.
- **M-6** Closing is one commit on the work branch — intervention files, the snapshot
  and the brief — with the trailer `Vloop-Brief: <name>`, after the operator has
  stated findings or `--no-findings`. A close with neither shows the newest verify
  report and refuses, writing nothing.
- **M-7** An export carries numbers and titles only: no file contents, no
  absolute paths, no credentials.

### Configuration — C

- **C-1** Config lives in the repo only: `.vloop/config.toml`, shared, and the
  untracked `.vloop/config.local.toml`. Each key resolves as the `VLOOP_<KEY>`
  environment variable, else the local file, else the shared file, else the
  default. Nothing is global.
- **C-2** The repo root is the nearest ancestor (the start directory included)
  holding `.vloop/` or `.git`, whichever is found first; else the start
  directory. Every path vloop prints is relative to it, with `/`. When
  `self-update` runs outside any repository, external paths use `/` and
  abbreviate the home directory as `~/` (for example, `~/go/bin`).
- **C-3** Every JSON document vloop defines carries `schema: <name>/v<n>`;
  unknown keys are allowed; the schemas are embedded in the binary.
- **C-4** `language` (`en`, `es`) selects brief headings, templates and (from
  B5) the prose skills write. Keys, frontmatter, JSON, flags and vloop's own
  messages stay English.
- **C-5** `platforms` and `shell` are set in the shared file only, on every
  team: the local file and the environment are refused for them (an exception
  to C-1). When `platforms` lists two or more distinct platforms, `shell` is
  `pwsh` and the plan's gates call no command a declared platform lacks.

## Gaps

- **Shell-loop history.** `.vloop/state/` is the layout `vloop run` writes; the
  shell loop's plan and runs live in `.loop/state/`, and vloop reads them (B3).
- **Gate time and configured effort** are not recorded by the shell loop; the
  metrics show them as `n/a`.
- **`area` and `kind`** exist on tasks but no planner assigns them yet
  *(planned, B5)*.
