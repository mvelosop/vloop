# Concepts guide

The ideas behind vloop, in the order you meet them. Every command is in
[commands.md](commands.md), every setting in [configuration.md](configuration.md).

## The loop

A loop starts from a **brief** and runs on its own until it is done or halts:

1. **Plan:** a session reads the brief and splits it into tasks, each with a
   **gate**: the command that proves the task is done.
2. **Gate review:** the driver runs every gate on the base, then a separate
   session judges the gates before any work starts. A plan that is not fit goes
   back to the plan session once.
3. For each task, in order:
   - **Work:** a session does the task.
   - **Gate:** the driver runs the task's verify command, and the repository's
     checks.
   - **Review:** a separate session judges the result independently. With
     `run.second-review` on, a second reviewer may judge it too (see [The second
     review](configuration.md#the-second-review)).
   - **Commit:** the driver makes one commit, whether the task passed or not.

   A task that fails its gate, a check or its review is tried again, with the
   findings.
4. **Final pass:** the driver runs every check once more, whatever the changes.
5. **Verify:** a final session checks the finished work against the brief and
   reports what it finds; it decides nothing. `run.verify = false` turns it off.

Before any of this, `vloop brief review <brief>` can run one more session, which
reviews the brief itself.

![The seven session types the driver starts, in order. Before the run: review-brief, optional. Once per run: plan, then gate-review. For each task: work, then the gates, checks, review and, optionally, second-review; the gate review rules on a dispute and the review on an operator request, with the path to awaiting-operator. When every task is done: verify.](images/session-types-light.svg)

Every session is a fresh agent session (Claude Code or Copilot CLI, according to
`agent.<kind>`) with no memory; the sessions share only files in the
repository. A run that cannot go on halts and says why (see
[Exit codes](#exit-codes)).

## The driver

The **driver** is `vloop run` itself: the deterministic half of the loop. It
plans nothing and judges nothing. It starts every session, runs every gate and
check, owns every status change and makes every commit. It is also the boundary
the permission fence only advises on: a session that moves a ref, a key of
`.git/config` or the git hooks halts the run with exit 9 (refs under
refs/remotes/ and the keys `branch.<name>.remote` and `branch.<name>.merge`,
for any branch name, are ignored, so a push or a fetch does not), and so does a
Copilot session that ran a call its fence denies or changed its hook's binary
(see [Exit codes](#exit-codes)), and the driver restores what a session changed
among its inputs.

| Who | Does | Never does |
| --- | --- | --- |
| The driver (`vloop run`) | starts every session; runs every gate and check; sets every task and plan status; makes the one commit per iteration; halts and exits | plan, judge or review |
| The plan session | splits the brief into tasks and writes each task's gate: its `verify` command and its gate folder | commit, set a status |
| The gate-review session | judges every gate of a fresh plan and answers `PASS` or `FAIL` | commit, set a status |
| The work session | does one task and proposes an outcome | commit, set a status, change its gate |
| The review session | judges the work independently and answers `PASS` or `FAIL` | commit, set a status |
| The second-review session (optional) | judges the same work without seeing the first verdict; its verdict never passes a task, and rejects one only in `both-pass` | commit, set a status |
| The verify session | checks the finished work against the brief and reports its findings | commit, set a status, change how the run ends |
| The review-brief session (optional, started by `vloop brief review`) | judges a brief before it is marked ready and answers `PASS`, `FIX` or `ASK` | commit, change the brief |
| The operator (you) | writes the brief; starts `vloop run`; decides at halts; amends gates; verifies and closes the brief | |

Sessions propose; the driver disposes.

## Skills

The plugin ships eight skills. Five are the sessions of the loop;
`vloop run` starts each one, you do not. The other three are the operator's.

- `/vloop:plan` reads the brief and its binding references and writes the plan
  (`.vloop/state/state.json`): tasks with acceptance criteria, a verify command,
  and `kind` (and `area`, when `areas` is set).
- `/vloop:work` takes one task: reads the plan, the journal and the task's
  references, does the task, runs its gate, and writes `proposal/v1`
  (`done`, or `blocked`, with a `gate_dispute` when the gate is wrong or an
  `operator_request` when only the operator can act). The gate review rules on a
  dispute: it upholds the gate, replaces it (`by: loop`, only when the driver
  can check the replacement) or sends it to the operator; the review concurs
  with or rejects a request. What the operator must answer leaves its task
  `awaiting-operator`, and `vloop task resume` answers it. It never
  commits or sets a status.
- `/vloop:gate-review` judges every gate of a fresh plan before any work starts
  and writes a `PASS` or `FAIL` verdict with findings (see [Gates and the gate
  shell](#gates-and-the-gate-shell)).
- `/vloop:review` reads the diff and the proposal and writes `verdict/v1`:
  `PASS` or `FAIL`, per-criterion evidence, and findings of kind `bug`,
  `spec-gap` or `gate-gap`. It fails closed. The second review runs this skill
  too.
- `/vloop:verify` runs once per complete run, in a session separate from the work
  and the reviews, checks the built result against the brief in three passes and
  writes `verify/v2`.
- `/vloop:operate` is yours: invoke it in an interactive session to run a brief
  on a work branch, handle halts, verify, record defects and interventions, close
  the brief and merge.
- `/vloop:create-brief` is yours too: invoke it in an interactive session to
  write a brief with the operator, from the project's documentation and code,
  up to status `draft`. `vloop run` never starts it.
- `/vloop:review-brief` is yours: invoke it in a separate interactive session to
  review a brief independently before it is marked ready and run, or let `vloop
  brief review <brief>` start that session for you and keep its report.

Each skill's behaviour is checked by evals in the plugin. The operator runs
them with `claude plugin eval`; `go run ./tools/agent-eval` replays the cases
on other agents (see [evals.md](evals.md)). `vloop run` never runs them.

## Briefs and their lifecycle

### Starting a brief

You don't write a brief from a blank page. Ask your agent, and
`/vloop:create-brief` writes it with you:

- **From your own notes:** write a few paragraphs in a plain file, such as
  `notes/export.brief.md`, and ask "create a brief from
  notes/export.brief.md". Keep notes outside `docs/briefs/`.
- **From a ticket:** "create a brief from GitHub issue #45", or a Linear or
  Jira key. The agent reads the ticket with a tool that reaches the tracker:
  `gh` for GitHub issues and Projects, an MCP server for Linear, Jira and
  others. Without one, paste the ticket's text.
- **From a plain request:** "let's write a brief for CSV export".

The skill then reads the project's documentation and the code, settles the open
decisions with you, and writes the brief as a `draft`. It asks about five
questions at most, only the ones that change what gets built, and lists what it
decided itself for you to reopen. Before the review it runs a preflight on the
machine the run will use (ignored paths, the checks' guards, tools and services,
`vloop doctor`) and records the result in the brief. The independent review
happens once; only a structural change to the brief calls for another. You
review the brief; you don't write it. Only `*.loop-brief.md` files in
`docs/briefs/` are briefs, so a notes file is never mistaken for one.

**Context from outside the repository.** Sessions read only the repository, so a
wiki page, a spec or a ticket that binds the work is copied into
`docs/briefs/context-files/<brief id>/` (the brief's file name without
`.loop-brief.md`) and cited under the brief's binding references. Each file
starts with its source and the date it was copied, and holds only the excerpt
that binds: every session re-reads what a brief cites. It is committed with the
repository, so nothing sensitive goes there. Knowledge that outlives one brief
belongs in the project's documentation instead.

### The brief file

A brief is a Markdown file `B<YYYYMMDD-HHMM>-<slug>.loop-brief.md` in
`docs/briefs/`, written with `vloop brief new` and checked with `vloop brief
check`. It opens with an executive summary: the problem, a **The goal:** line
and one bullet per item; `brief check` warns when either is missing. Its
`status` moves `draft` → `ready` → `consumed`, or to `abandoned` if it is
dropped. Only `ready` briefs are checked. `consumed` means a loop built it and
it was closed; `abandoned` means it never will be, and it blocks the briefs
that depend on it.

## depends-on

`depends-on` lists briefs, by name, that must be `consumed` before this one can
run. `vloop brief list` shows the briefs in dependency order, ready or blocked.
A name matching no brief, or a cycle, is a problem.

## Binding references

A brief's `## Binding references` lists the files the work is bound by, each
with the reason it binds. The plan attaches the relevant ones to each task as
`references`, and both the work and the review session read them: a convention
nobody points at is a convention that gets broken.

## Plans and tasks

The plan is `.vloop/state/state.json` (schema `state/v2`): a list of tasks,
each with a goal, acceptance criteria, a `verify` command, its dependencies,
its references and a status. A run starts with an empty plan committed: before
the base checks, `vloop run` makes the work branch, replaces the previous plan
with one with no tasks, `planning`, and commits it as `[vloop] start <run id>`.
A halt before the plan is accepted, other than exit 9, leaves the plan `halted`
and commits it as `[vloop] halted <run id>`; `vloop run` then plans an empty
one again, or resumes the acceptance of one that has tasks. The work session
only proposes an outcome; the gate and the review decide. `vloop status` and
`vloop task list` read the plan, and the `vloop task` commands that change it
refuse a result whose structure fails `vloop task validate`; the command also
runs the gate-shape and stray-folder checks the driver applies when it accepts a
plan.

## Keeping the machine awake

A run can last hours, and a machine that sleeps stalls it. With `run.keep-awake`
on (the default), `vloop run` holds a no-idle-sleep hold for its own lifetime:
`caffeinate -i -w <pid>` on macOS, `systemd-inhibit --what=idle` on Linux where
it is installed, and `SetThreadExecutionState` on Windows. The hold ends when
`vloop run` exits, however it exits. If it cannot be taken, `run.log` gets one
warning line and the run continues; with `run.keep-awake = off` none is
attempted. It does not cover closing a laptop's lid, which sleeps the machine
regardless: keep the lid open, or change the OS's lid setting.

## Platforms and the shell

Gates and checks are shell commands, so they are only as portable as the shell
and the tools they call. A gate written on macOS with BSD `grep` can fail on
Linux's GNU `grep`, and does not run at all on Windows, which has no `grep`.

- **`platforms`** lists the operating systems the team works on (`linux`,
  `macos`, `windows`). It is the repository's, not one machine's: it lives only
  in `.vloop/config.toml`.
- **`shell`** is the team's too, on every team: the checks and the gates are
  written for one shell, so it lives only in `.vloop/config.toml`, and no local
  file or environment variable can change it. A single-platform team picks it
  freely (`sh` by default, `pwsh` on Windows).
- **A mixed team** (two or more platforms) uses `pwsh` on every machine, macOS
  and Linux included. `shell = "pwsh"` must be in the shared file; `vloop
  doctor` and `vloop run` refuse anything else before planning.
- **The plan records the shell**, so every gate of a run runs in the same shell,
  whichever machine runs it.
- **vloop refuses a mixed team's plan whose gates call a tool some platform
  lacks** (`grep`, `sed`, `awk` and others on a fixed list); gates use pwsh
  cmdlets and the project's own toolchain instead.
- **Checks run in the same shell.** `vloop doctor` warns when a repository
  leaves the checks' shell to each machine.
- vloop runs `pwsh` gates and checks in UTF-8, without touching your terminal or
  your profile.

The details, with the exact messages and how to install pwsh, are in
[Mixed teams](configuration.md#mixed-teams).

## Gates and the gate shell

A task's `verify` command is its **gate**: the task is done only when it exits 0.
`vloop task gate <id>` runs it in the shell the `shell` key names (see
[Platforms and the shell](#platforms-and-the-shell)). A gate is written before
the work exists, and the work session may not change it; only the operator does,
with `vloop task verify <id> <command> --reason <text>`, which records the
change in the task's history. For a plan the next brief replaces, doctor checks
the configured shell.

**Gate fixtures.** What a gate needs besides its command (an oracle, a script,
expected outputs) lives in the task's gate folder, `.vloop/state/gates/<id>/`.
The plan session writes it, the plan stamps it, and the work session cannot
change it: the driver restores it from the stamp. `state.json`, `plan.md` and
`.vloop/state/gates/` belong to the current plan, and there is one plan per
repository. `vloop brief close` keeps them; they are replaced when `vloop run`
starts planning the next brief, and a new plan rejected as unfit is discarded.
Earlier plans' gate folders live in git history. `vloop task verify <id>
[<command>]` replaces a gate's command, its fixtures or both, and records the
old ones, the reason and who replaced them.

**Gate scratch.** A gate may copy its oracle into a git-ignored scratch folder
named by `run.gate-scratch` (for example `web/.gate/`) to run it there. The
folders are emptied after every gate, and a gate that changes anything else in
the working tree fails. A gate that runs past `run.gate-timeout` is killed and
is not run again.

**The gate review.** Before any work, the driver runs every gate on the base.
A gate that passes there proves nothing, and one that changes the tree is
refused; both go back to the plan session. Then a separate gate-review session
(`/vloop:gate-review`) judges the gates and answers `PASS` or `FAIL`. A `FAIL`
sends its findings back to the plan session; after two rounds a plan still
failing is saved blocked and the run ends with exit 2. A finding of kind
`check-gap` (a criterion that only a check could judge, which no gate may hold)
halts the run at once with exit 2 and keeps no task: add the named check to
`.vloop/config.toml`, commit it, and run again. Amend the gates, then
`vloop run` again to resume.

The plan is stamped on load and stays `planning` until acceptance passes or a
halt makes it `halted`. If a gate or the review halts the run during acceptance
(exit 9), restore what moved and run `vloop run <brief>` again: it prints
`resuming acceptance of <run id>: round <n>`, runs no second plan session,
re-runs the base gates of the round and goes on to the gate review. Work never
starts without a passed gate review.

**Checks.** A `[[check]]` in `.vloop/config.toml` is a command that proves a
part of the repository still works, scoped by path globs. The driver runs every
check on the base before planning (and refuses to plan with none, or with one
failing) and, after each iteration whose gate passed, the checks whose paths
match the changes. A failing check ends the iteration as `check_failed`: no
review, one attempt charged. When every task is done, all checks run once more
in a final pass; a failure there ends the run blocked, exit 2. The fields and
keys are in [configuration.md](configuration.md#checks).

## Versions and tags

Before the repository went public its releases were tagged
`v1.0.0`, `v2.0.0-beta.1`, `v2.0.0-beta.2` and `v2.0.0` (commits `fc0b67a`,
`42ee0a6`, `27871b2`, `d219473`); those tags were removed, and `go.mod` retracts
`v1.0.0` in case a copy surfaces, so `go install …@latest` resolves to the 0.x
line. Run records and PRs that name them are history. The
`v2` and `v3` in schema names (`state/v2`, `intervention/v2`, `metrics/v3`) is a format
version, unrelated to the release number. What each release changed is in its
notes on the [releases page](https://github.com/mvelosop/vloop/releases).

### Trying a release candidate

vloop has two release channels. `stable` is the default, for the binary and the
marketplace: `go install …@latest` installs the latest release, `vloop
self-update` on a release follows releases, and the documented marketplace
commands add the marketplace at the `stable` branch. The `rc` channel adds
release candidates. Join it with:

```
vloop self-update --channel rc
go install github.com/mvelosop/vloop/cmd/vloop@v0.15.0-rc.5     # without vloop installed
```

Nothing stores the channel: a machine is on `rc` while its vloop is a candidate.

- **The next candidate:** on a candidate, plain `vloop self-update` installs the
  next one, the newest version on the `rc` channel.
- **The release** ends it: once it is the newest version, `vloop self-update`
  installs it and follows releases from then on. To try the next cycle's
  candidates, join again with `--channel rc`.
- **Going back:** `vloop self-update --channel stable` goes back to the latest
  release, even when that is older than the candidate you are running.
- **Repositories:** once `vloop upgrade` runs in a repository on a candidate,
  an older vloop refuses that repository (`set up by vloop …, newer than this
  binary`), and that includes the one you go back to with `--channel stable`.
  Upgrade a repository to a candidate only when the whole team moves to it.
- **The plugin** follows the binary: `vloop self-update` pins each agent's vloop
  marketplace to the installed version's tag, candidates included. A marketplace
  added without `stable` follows `main`, which may carry a candidate, until
  `self-update` pins it. To install the plugin on a candidate, use the commands
  `vloop doctor` prints, which name the candidate's tag; when the marketplace is
  already added, install the plugin and run `vloop self-update`. A stable vloop
  with a candidate's plugin makes `vloop doctor` warn about the mismatch; `vloop
  run` is unaffected, since its sessions use the plugin inside the binary.
- **Three things name the marketplace:** the user settings pin that `vloop
  self-update` writes, the repository's `stable` declaration (in
  `.claude/settings.json`), and Claude's own registration of the marketplace.
  `vloop doctor`'s `marketplace` row shows all three, as `user <pin> · project
  <declaration> · registered <registration>`. Claude registers the marketplace
  once per user and checks that registration against the user (or managed)
  settings only: the repository's declaration says what the team installs, and
  does not override your pin in that check. So a declaration that differs from
  your pin is neither a warning nor a problem. A registration that differs from
  the user settings is a problem: Claude then ignores it in every repository,
  and `/plugin` shows `Marketplace "vloop" is added but ignored` (`vloop
  doctor` does not read the managed settings). The `plugin` row reports the
  effect: a problem saying `Claude does not load it` when Claude lists errors
  for the plugin, pointing at the `marketplace` row when the ignored
  marketplace is the cause and quoting Claude's first error otherwise. `vloop
  self-update` repairs the registration, re-registering the marketplace at the
  installed version's tag. By hand, `claude plugin marketplace add
  mvelosop/vloop@<tag>` fixes it. A Claude session that vloop starts can move the registration to the repository's declaration (anthropics/claude-code#116220); vloop puts it back after each session and says so in the run log, or on standard error in a brief review. Copilot has its own row, `copilot
  marketplace`, with two levels, `user <pin> · project <declaration>`: its user
  settings and the same declaration. It keeps no registration apart from its
  user settings, so that row is never a problem. `vloop self-update --list`
  shows the versions each channel offers.

## What is redacted

Before anything is written under `.vloop/state/` (gate logs, session records,
reports, `run.log`, the journal), the driver replaces every occurrence of the
value of an environment variable whose **name** contains `KEY`, `TOKEN`,
`SECRET`, `PASSWORD` or `CREDENTIAL` (any letter case) and whose value is at
least 8 characters with `<redacted:NAME>`. Redaction keys on names, not on what
a value looks like: a secret held in an innocently named variable, such as
`DB_URL` or `AUTH`, is **not** caught, and neither is one shorter than 8
characters. Session records keep, per permission denial, only the tool name and
the file path when there is one — never the command or the content.

## Exit codes

Every vloop command exits `0` on success, `1` when it ran and found problems or
failed, and `2` only on a usage error (an unknown command, flag or config key, a
missing argument, an invalid value). `vloop run` uses the same numbers and
adds its own, one per way a run can end:

| Exit | Ending | Resumable as is |
| --- | --- | --- |
| `0` | complete: every task is done | — |
| `1` | problems or failure, including a failed plan session or a mid-run error | after fixing the cause |
| `2` | usage; for `vloop run` also blocked: tasks remain but none can run (R-3); or a check-gap halt: add the named check to `.vloop/config.toml`, commit, re-run | no — a human decides |
| `3` | stalled: iterations in a row closed nothing and charged no attempt | yes, once understood |
| `4` | max iterations: `run.max-iterations` is spent | yes |
| `5` | not converging: too many iterations per closed task | no |
| `6` | cost ceiling: `run.cost-ceiling` is reached | yes, with a higher ceiling |
| `7` | session error: a session failed to run | no |
| `8` | repeat blocked: a task blocked twice with nothing changed | no |
| `9` | refs or repository configuration moved, or a Copilot session got past its fence: a session or a gate changed a ref, a key of `.git/config` (other than those `run.git-config-ignore` and the built-in editor keys ignore) or the git hooks (refs under refs/remotes/ and the keys `branch.<name>.remote` and `branch.<name>.merge` are ignored), or a Copilot session ran a call its fence denies (FENCE BYPASSED, the calls named) or the binary its fence hook runs changed (HOOK CHANGED); the halt committed nothing. The message names the key | no — restore the refs first; during acceptance, once restored, `vloop run` resumes acceptance, and the halted run's folder is kept and committed with the plan; after FENCE BYPASSED or HOOK CHANGED, inspect the work tree and the named calls first |
| `10` | needs the operator: no task is ready and a task is `awaiting-operator` (a concurred `operator_request` or a dispute that reached the operator) | yes, after `vloop task resume` |

While it runs, `vloop run` prints one line per finished session: its phase and
task, how long it took, what it cost and the run's spend against the ceiling,
for example `work T3 · 4m12s · $0.81 · run $3.10 / $40.00`. It warns once when
the spend crosses 50% and again at 80% of `run.cost-ceiling`. From another
terminal, `vloop status` shows the live run as `running: work T3 for 2m05s ·
$3.10 of $40.00` (or `running: gate review · …`, or `running: between
sessions`); the line reads the run lock and appears only while a run holds it.

Resuming is running `vloop run` again on the work branch. Errors go to stderr as
one line starting with `vloop: `, after any checks `vloop doctor` or a preflight
prints.

## Metrics and defects

`vloop metrics` reports what a brief's loop produced, what it cost and how long
it took, recomputed from run folders, git and the plan on every call; nothing
is entered by hand. See [metrics.md](metrics.md). A **defect** is something wrong
that the loop produced or let through, counted by where it entered and who caught
it. Some are derived from the run and some are recorded by hand with `vloop
defect add`. See [defects.md](defects.md).

## Repository guidelines

`.vloop/repo-guidelines.md` holds this repository's lessons: short rules a
brief would otherwise repeat as a constraint, brief after brief. `vloop init`
writes it empty. When it exists and is not empty, `vloop run` hands it to every
session it starts as extra instructions: Claude Code receives it as an appended
system prompt, and Copilot CLI receives it through a custom-instructions
directory. With no file, or an empty one, the sessions start as before. A
guideline never overrides the brief or a domain invariant.

A rule is a line starting with `- ` at the left margin, in any section.
`vloop brief check` does not read the file.

Every rule cites the defect or intervention that taught it (`D20261011-1455`,
`I20261011-0900`), in its line. `vloop doctor` warns, under `guidelines`, when
the file has more than 20 rules, and when a rule cites none. Retire or merge
rules before adding more; the budget is not configurable.

A lesson there replaces a constraint repeated brief after brief, which is the
point of the file. When a defect is one a guideline now prevents, record it:
`vloop defect set <id> fixed-by guideline`. `vloop brief close` prints each
defect's `rule` and `rule-outcome` (see [defects.md](defects.md)), and
`vloop metrics` shows how many words each session kind starts with (see
[metrics.md](metrics.md)).

## Closing and release

When a run is finished, `vloop brief close <brief>` with no flag prints the verify
session's findings and refuses, writing nothing. Once you have verified the run,
`vloop brief close <brief>` on the work branch records your findings as
verification-finding interventions (`--finding "<origin>: <summary>"`, or
`--no-findings` to say there were none), freezes the metrics as a snapshot, writes
the run record into the brief, marks it `consumed` and makes one commit. It
prints the `Vloop-Brief: <name>` trailer the squash-merge commit must carry.
`--abandon "<reason>"` closes an unfinished plan as `abandoned`, and `--dry-run`
shows what would happen and writes nothing. Close never merges and never pushes.

Release is not declared: vloop detects it as the brief's merge to the default
branch (`origin/HEAD`'s target, else `main`, else `master`), through that trailer
or the commit that marked the brief `consumed`. That is what lets `vloop defect
add --blame <file>:<line>` attribute a later bug to the brief that wrote the line.

### The stamped release build

Without a stamp, a binary names its commit from the VCS revision Go recorded
(`-dirty` when the tree was modified) and its version from the module, so
`go install` of a checkout carries a commit; one built with `-buildvcs=false`
carries none, and `vloop doctor` warns in this repository that the binary
carries no commit. Build releases with the stamped build:

```
go build -ldflags "-X main.commit=<sha>" -o vloop ./cmd/vloop
```

The version is not stamped: the binary reads it from the embedded
`plugin/.claude-plugin/plugin.json`, so the stamped build sets the commit only.

Release steps, as vloop's own releases are made with `tools/release`:

1. **Prepare**: `go run ./tools/release prepare <version>` makes the checks
   (module major, retraction, version after the latest tag, tag absent, `main`
   clean and equal to origin, the module zip of `HEAD`, the config's checks,
   `claude plugin validate`),
   then opens a `release/<version>` branch and PR that changes only the version
   in `plugin.json`. `--dry-run` writes nothing.
2. **Merge**: the operator squash-merges the PR to the default branch.
3. **Publish**: `go run ./tools/release publish <version>` tags the merge commit
   (annotated), pushes the tag, creates the GitHub release with its notes, then
   waits for the module proxy and proves the public install. A release then
   moves the `stable` branch to its commit; a candidate does not move it. A
   re-run finishes an interrupted release. A version with a suffix
   (`0.9.0-beta.1`) is a pre-release; upgrading to or from one needs `vloop
   upgrade --yes`.
4. **Install** the released vloop wherever it runs.
5. **Upgrade the repository** with `vloop upgrade --yes` on its own branch, in
   its own PR: it refreshes the install stamp and the `CLAUDE.md` section. The
   README installs `@latest`, so it needs no change.

A binary stamped with HEAD still draws the self-hosting warning; build the next
vloop with a released one.

## Setting up a repository

`vloop init` sets a git repository up and never commits. It writes
`.vloop/config.toml` with the stacks it detects (a stack in a subdirectory is
scoped to it, like `csharp@services/api`), the **stamp** `.vloop/install.json`
(which vloop version set the repository up), a starter brief, the lines
`.vloop/tmp/` and `.vloop/config.local.toml` in `.gitignore`, and vloop's section of `CLAUDE.md`, between
`<!-- vloop:begin -->` and `<!-- vloop:end -->` markers; text outside the markers
is kept; it also declares the plugin in `.claude/settings.json` (a marketplace
entry and an enabled plugin, merged into what is there). It refuses a repository already set up. `--dry-run` writes nothing.

`init` writes `.vloop/README.md`, and `upgrade` rewrites or restores it.

`vloop upgrade` refreshes that `CLAUDE.md` section and the `.gitignore` lines, adds
what is missing of the plugin's declaration in `.claude/settings.json`, and
rewrites the stamp. It refuses a repository set up by a newer vloop, and a
breaking jump (a new major version, or a new minor while 0.x) or a pre-release
needs `--yes`.

Before upgrading repositories, run `vloop self-update` to update the released
vloop binary and every installed vloop plugin. It pins each agent's vloop
marketplace to the installed version's tag, in that agent's user settings. It
refuses a checkout build, when `go` is not on `PATH`, or when the running binary
is not at the install location where `go install` writes.

`go install` writes the binary to `$GOBIN`, or `$(go env GOPATH)/bin`
(`~/go/bin` by default), and never touches `PATH`; if `vloop` is not found, add
that directory:

```
export PATH="$PATH:$(go env GOPATH)/bin"
```

Put the line in the file your shell reads: zsh `~/.zprofile` (or `~/.zshrc`);
bash `~/.bash_profile` on macOS and `~/.profile` on most Linux. In PowerShell the
place is the user `Path` variable. The Go MSI installer usually adds
`%USERPROFILE%\go\bin` already; otherwise set it once, which new terminals,
`cmd` and apps inherit:

```
[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path', 'User') + ";$(go env GOPATH)\bin", 'User')
```

This is preferred over `$PROFILE`, which reaches PowerShell only.

`vloop doctor` checks the setup without writing anything: the `vloop` row first
(the binary's version, and for a build that is neither a release nor a candidate
also its commit or module), then git, the install stamp, the config,
`config.local` (when `.vloop/config.local.toml` exists), the `[[check]]` entries
(`checks`), the `session <kind>` rows (each session kind's agent, model and
effort, with where each comes from) and `session overrides` (the overrides in
effect), `claude`, workspace trust, the gate shell, the plan, the branch, the
`plugin` row (a warning when no vloop plugin is installed for this repository or
per user), the `marketplace` row (the user pin, the project's declaration and Claude's
registration of the vloop marketplace, a problem when Claude ignores it), a
`copilot plugin` row (the same for Copilot CLI), a `copilot marketplace` row
(Copilot's user pin and the project's declaration), `gate edits` (a
warning, with the rule to add, unless the operator's settings let a session edit
`.vloop/state/gates/`), the scoped `stacks` (printed only when `metrics.stacks`
has scoped entries) and `self-hosting`. Workspace trust counts as Claude Code
counts it: a folder is trusted when it or any folder above it is trusted in
`~/.claude.json`, and the trust row then names the nearest trusted folder above
(`✓ trust inherited from ~/src`). A passing plugin row shows the plugin's
version, and Claude's also its scope. The `plugin` row judges the plugin Claude
loads: the first enabled one that `claude plugin list` shows for the repository
(for Copilot CLI, the first enabled `vloop` entry of its list). The `claude`,
workspace trust, `plugin` and `gate edits` rows apply when a session in use runs
on Claude, and are `n/a` (`no session in use runs on claude`) otherwise; the
`copilot plugin` row is judged where the `copilot` row appears. An installed
agent that no session in use runs on shows its plugin's version too, when a
plugin is in effect for the repository: its plugin row is `n/a`, with the version
before `no session in use runs on` and the agent's name. It exits 1 on a problem.

The plugin ships inside the binary: `vloop plugin path` extracts it to
`.vloop/tmp/plugin/<version>/`, and refuses outside a repository where `vloop
init` ran. `vloop run` hands it to its sessions with `--plugin-dir`; for an
interactive session, from inside such a repository, start either agent the
same way:

```
claude --plugin-dir "$(vloop plugin path)"
copilot --plugin-dir "$(vloop plugin path)"
```

`vloop version --check-plugin
<dir>` compares an installed plugin with the binary.

`vloop init` declares the plugin in `.claude/settings.json`. Copilot CLI installs
a declared plugin when the folder is trusted. Claude Code is not relied on to
act on the declaration: install the plugin for the repository, from inside it
(without `--scope project` it installs for every repository):

```
claude plugin marketplace add mvelosop/vloop@stable
claude plugin install vloop@vloop --scope project
```

For Copilot CLI, per user instead of by trust:

```
copilot plugin marketplace add mvelosop/vloop#stable
copilot plugin install vloop@vloop
```

`vloop run`'s sessions load the plugin it hands them and not the plugins enabled
in your settings (measured 2026-10-11). For interactive sessions, use one of them: where the plugin is enabled for the repository (installed for it, or per user), do not also pass `--plugin-dir`.

### From Copilot CLI

Trust the folder: the declaration in `.claude/settings.json` then installs the
plugin for this repository on the first session. It is ignored in an untrusted
folder. A `.github/copilot/settings.local.json` can opt one person out; it is a
file that exists only in a repository that adds it.

Or install per user, with the two commands above (`copilot plugin marketplace
add mvelosop/vloop#stable`, then `copilot plugin install vloop@vloop`).

Or, for one session, from inside the repository:

```
copilot --plugin-dir "$(vloop plugin path)"
```

`vloop run`'s Copilot sessions load the plugin with `--plugin-dir` whatever is
installed.

## The .vloop/ layout

vloop keeps its files under `.vloop/` in the repository root:

- `.vloop/config.toml`: the settings, written by `vloop config set`.
- `.vloop/install.json`: the install stamp, written by `vloop init` and `vloop upgrade`.
- `.vloop/README.md`: what vloop and this folder are, for anyone who opens it; vloop owns it, so `vloop upgrade` rewrites or restores it.
- `.vloop/config.local.toml`: your own overrides of the settings, git-ignored.
- `.vloop/tmp/`: scratch space, git-ignored.
- `.vloop/state/state.json`: the plan.
- `.vloop/state/runs/<run id>/`: a run's folders, sessions and iteration records.
- `.vloop/state/metrics/<run id>.json`: the metrics snapshot `brief close` freezes.
- `.vloop/defects/`: one Markdown file per recorded defect.
- `.vloop/repo-guidelines.md`: this repository's lessons, handed to every session `vloop run` starts; see [Repository guidelines](#repository-guidelines).

Legacy: the shell loop that built vloop's first briefs. Its state lives in
`.loop/state/`; vloop reads it, in any repository that has it, and never writes
there. See [Retiring the shell loop](#retiring-the-shell-loop).

## Retiring the shell loop

For a repository that had the shell loop installed (`.loop/install.sh`) and now
runs vloop, remove:

- `.claude/skills/loop-plan`, `.claude/skills/loop-work` and
  `.claude/skills/loop-review`;
- the `<!-- loop:begin -->…<!-- loop:end -->` block in `CLAUDE.md`, first moving
  any rule it holds that vloop's section lacks into the repository's own part of
  `CLAUDE.md`: the shell loop's rule 1, that durable state never goes to
  `~/.claude`;
- `.claude/loop-knowledge.md`;
- `.loop/tmp/`.

Keep `.loop/state/`, with a one-line `.loop/RETIRED.md` saying the shell loop is
retired, because vloop reads its `state.json` and `runs/` for metrics and
defects. The rest of `.loop/` stays in git history.

## The flow

You ask your agent in plain words, and the matching skill runs the vloop
commands and checks the result.

| You say | Skill | What happens |
| --- | --- | --- |
| "Create a brief from GitHub issue #45", "…from notes/export.brief.md", "Let's write a brief for CSV export" | `/vloop:create-brief` | reads the documentation and the code, settles the open decisions with you, writes the brief as a `draft` and checks it (see [Starting a brief](#starting-a-brief)) |
| "Review the brief docs/briefs/B…", in a new session | `/vloop:review-brief` | an independent review: `PASS`, or findings to fix |
| "Mark it ready and run it" | `/vloop:operate` | marks a reviewed brief `ready`, checks the setup, runs the loop on a work branch and handles halts |
| "Verify the run" | `/vloop:operate` | checks the result itself and records defects and interventions |
| "Close the brief and merge it" | `/vloop:operate` | records the findings, writes the run record and closes the brief; the merge waits for your go-ahead |
| "What did that cost?", "Show the metrics for B…" | `/vloop:operate` | `vloop metrics` |
| "Record this bug as a defect from B…" | `/vloop:operate` | `vloop defect add --blame` |

### Under the hood

The commands the skills run, for scripting or for running a step by hand:

```
vloop brief new <slug>       write a draft brief, edit it
vloop brief check <path>     fix what it reports, set status: ready
(run the loop)               plan, then work → gate → review → commit per task
vloop defect add …           record what you find while verifying the run
vloop brief close <brief>    findings, snapshot, run record, consumed, one commit
(squash-merge)               with the trailer Vloop-Brief: <brief>
vloop defect add --blame …   after release, attribute a bug found later
vloop metrics [<brief>]      what it cost and delivered
vloop metrics export         the same as JSON Lines, numbers and titles only
vloop metrics --workspace <file>   one table across several repositories
```

`vloop metrics export` writes `export/v1` records with the repository's identity,
and `--workspace` reads the repositories a workspace file lists (see
[configuration.md](configuration.md)) and only reads them: each repository
owns its data.
