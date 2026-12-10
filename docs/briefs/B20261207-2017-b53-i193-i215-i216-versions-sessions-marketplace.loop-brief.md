---
name: B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace.loop-brief
description: Make vloop say what it will run with — the versions self-update can install, each session kind's effective agent, model and effort in doctor — and keep Claude's registered vloop marketplace in step with self-update's pin, with doctor reporting when it is not
kind: brief
status: consumed
created: 2026-12-07
seeds: Issues #193 (self-update lists the installable versions), #215 (doctor shows each session kind's agent, model and effort) and #216 (self-update leaves the vloop marketplace ignored, and doctor does not see it)
depends-on: [B20261204-2208-b50-i203-doctor-versions.loop-brief]
---
# Brief — vloop B53: what vloop will run with, and a marketplace Claude does not ignore

- **Starting point:** extends `main` as it stands when the run starts (today
  `6773a4f0`), with this brief's ready commit on the run branch. The planner
  pins that SHA as the **base** every gate compares against — never `HEAD~n`.
- **Produced by:** the operator's request on 2026-12-07 (issues #193, #215 and
  #216 in one brief); the forms of the three items decided with the operator
  the same day; the details by the author, listed under "Decided here".
- **Roadmap:** the row for B53 in `docs/design-notes/vloop-roadmap-b18-b21.md`
  points at this brief.
- **Preflight:** 2026-12-07, macOS (darwin/arm64), go1.27.1, PowerShell
  7.6.7, Claude Code 2.1.337, GitHub Copilot CLI 1.0.114. `go run ./tools/check`
  in pwsh passes on `main` (`6773a4f0`). `vloop doctor` (built from `main`): 0
  problems, 2 warnings (the installed plugin is older than the binary; the
  checkout build carries no commit), neither in this brief's way. The new path
  schemas/self-update-list.v1.json is not ignored (`git check-ignore`). No new
  or changed `[[check]]`. The agents' behaviour was measured in throwaway
  config directories; see "What was measured".
- **Review:** `vloop brief review` (Claude, opus), 2026-12-07: `FIX`, 8
  findings, all fixed (task 3 regenerates the commands reference; the
  self-update and doctor tests that must change, and their isolation; the
  real-data check isolated and asserting one row; the records skipped; `--json`
  for M2's cases; the fixtures' `~` paths and unpinned reasons; which refusal
  comes first). No questions for the operator; no structural change, so no
  re-review. An earlier attempt the same day was discarded unread: the author
  edited the brief while it ran, and the command restored the file.
- **Run environment:** macOS, gates in pwsh. The doctor tests' stub agents are
  shell scripts, so those tests skip on Windows, as today: run this brief on
  macOS. The new self-update fakes are Go programs, as B48's. No session uses
  the network, the real agents, GitHub or the real user settings.

## Executive summary

Three things are hidden from the operator today. `vloop self-update --version
<v>` needs a version, and nothing in vloop lists them (#193). Nothing says, in
one place, which agent, model and effort each kind of session will use: env
variables, .vloop/config.local.toml and a task's own override change it
unseen, and the real model id shows only in `vloop metrics` afterwards (#215).
And once Claude's registered vloop marketplace differs from the pin `self-update`
writes in the user settings, Claude ignores the marketplace in every
repository — `/plugin` shows `Marketplace "vloop" is added but ignored` — while
`vloop doctor` reports 0 problems, and a later `self-update` that finds the
settings already at the tag never looks at the registration (#216).

**The goal:** before a run, vloop says what it will run with — the versions it
can install, and the agent, model and effort of every session kind — and the
vloop marketplace Claude has registered stays in step with the pin, or doctor
says it is not and how to fix it.

- **L1 — `vloop self-update --list`** lists every installable version, newest
  first, marking the running one and each channel's target, and each agent's
  marketplace pin (and, for Claude, its registered source). Installs nothing.
- **D1 — doctor's `session` rows**: one per session kind, with the effective
  agent, model and effort, where each came from, the model id the alias last
  ran as, and the tasks of the current plan that override them.
- **M1 — doctor's `marketplace` row**: a problem when Claude's registered vloop
  marketplace differs from the user settings entry, naming both and the fix.
- **M2 — self-update keeps the registration in step**: it re-registers the
  marketplace at the pinned tag when Claude's registration differs, also when
  the settings are already at the tag, and says so when it cannot.
- **G1 — the guides** explain the user pin, the repository's `stable` and
  Claude's registration, and list the new rows and flag.

Unchanged: P-6's resolution, `self-update`'s binary step and channels, the
`self-update/v1` document, doctor's other rows and its JSON shape, the run's
preflight, and every exit code except doctor's on M1's new problem.

## What it is

Read-only views of what is already decided elsewhere — the module proxy's
versions, the resolved config, the session records, the agents' settings — put
where the operator looks before a run, plus one repair in `self-update` for a
state its own pin can leave behind. It is for the operator of a repository and
for whoever helps them from a pasted `vloop doctor`.

**Why doctor missed #216.** Its `plugin` row reads `claude plugin list --json`,
which still lists the plugin of an ignored marketplace at its installed
version; nothing read the registration. And `self-update`'s B48 step "already at
the tag" trusts the user settings alone. Both blind spots close here: doctor and
self-update read the registration itself.

## Why this shape, and what was rejected

Decided with the operator on 2026-12-07. **Do not re-litigate these.**

- **L1 is a `--list` flag on `self-update`, with the agents' pins.**
  *Rejected:* extra lines on `--check` (changes `--check`'s output and the
  `self-update/v1` document); a new `vloop versions` command (the versions only
  matter for `self-update`); the GitHub API (B44 rejected it: the Go proxy is
  the channel `self-update` already uses).
- **D1's model id comes from this repository's session records**: the newest
  record of the same agent and configured model says what the alias last ran
  as. *Rejected:* a table of aliases shipped in vloop (stale at every model
  release); asking the agent (neither CLI resolves an alias without starting a
  session); leaving the id out (#215 asks for it).
- **M2 re-registers with `claude plugin marketplace add mvelosop/vloop@<tag>`,
  then reads the registration back.** Measured below: the add repairs a
  registration that differs from the user settings, in place, and the plugin
  stays installed. *Rejected:* `marketplace remove` + `add` + reinstalling the
  plugin at its scopes (heavier, touches installations, not needed); refusing
  and only printing the commands (leaves the operator to do what vloop can).
- **M1 and M2 read Claude's registration from its file**,
  `<config dir>/plugins/known_marketplaces.json` (`<config dir>` is
  `$CLAUDE_CONFIG_DIR`, else `~/.claude`, as B48's settings path).
  *Rejected:* `claude plugin marketplace list --json`: it omits an ignored
  marketplace, so it cannot name the registered ref; and it starts the agent.
  The cost: it is Claude's own file; its format is pinned by the measurement
  below and by the tests' fixtures.
- **Copilot has no M1 or M2.** Its registered marketplaces are its user
  settings' `extraKnownMarketplaces` (measured: `copilot plugin marketplace
  list` shows exactly those; `~/.copilot/config.json` keeps installations, not
  marketplaces), so there is no second source to fall out of step. Its pin is
  shown in `--list`.
- **One brief for the three issues**: they change the same two commands and
  share the registration reader.

### What was measured (2026-12-07)

On Claude Code 2.1.337 and GitHub Copilot CLI 1.0.114, in throwaway
`CLAUDE_CONFIG_DIR`s, with the published v0.15.0-rc.10:

| Case | Result |
| --- | --- |
| `claude plugin marketplace add mvelosop/vloop@stable` | user settings `extraKnownMarketplaces.vloop.source` and the registration file's `vloop.source` both become `{"source": "github", "repo": "mvelosop/vloop", "ref": "stable"}` |
| user settings `ref` set to `v0.15.0-rc.10`, registered at `stable` | `marketplace list --json` omits `vloop`; `plugin list --json` still lists `vloop@vloop` at its version; `marketplace update vloop` exits 1, `Marketplace 'vloop' not found`; `plugin update vloop@vloop` exits 1, `Plugin "vloop" not found` |
| then `claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10` (also from a repository whose `.claude/settings.json` declares `ref: stable`) | exit 0; the registration's `ref` becomes `v0.15.0-rc.10`; the plugin stays installed; `marketplace update` and `plugin update` work again |
| `claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10` with the user settings at `stable` | exit 1, `its source doesn't match its extraKnownMarketplaces entry in user or managed settings` (as B50 measured) |
| B48's sequence (settings `stable` → tag, then `add @<tag>`) | the registration follows: B48's path works when it runs; #216's state is reached when the registration changes afterwards and `self-update` then finds the settings already at the tag |
| `go list -m -json -versions github.com/mvelosop/vloop` | 18 versions, v0.7.0 … v0.15.0-rc.10; the retracted v1.0.0 is not listed |
| this repository's 1,046 session records (`.vloop/state/**/sessions/*.json`) | `sonnet` ran as `claude-sonnet-5-5` and `opus` as `claude-opus-5-5`; a Copilot record's `model` is already its id (`mai-code-2`); records before `agent` existed carry none, and were all Claude's |

## Binding references

- `docs/domain/domain-model.md` — P-6, the resolution D1 shows and never changes; P-8, what a gate judges; C-1, config read from the repository only (the agents' settings are read as B48 reads them); C-2, paths shown with `~`; C-3, the schema of the new JSON document; C-4, vloop's messages stay English
- `docs/domain/execution/task.md` — the per-task `model` and `effort` overrides (work and review) D1's `session overrides` row lists
- `docs/briefs/B20261203-2210-b48-i179-plugin-follows-binary.loop-brief.md` — P1: the Claude pin steps M2 extends, their lines and the exit-0 rule for plugin failures
- `docs/briefs/B20261204-0940-b49-i179-release-channels.loop-brief.md` — C3: the two channels and their targets L1 marks, and the words release and candidate
- `internal/cli/selfupdate.go` — `runSelfUpdate`, `newestVloopVersion`, `updateSelfUpdateClaude`: where L1 and M2 go
- `internal/cli/selfupdate_pin.go` — `readVloopMarketplace`, `claudeSettingsPath`, `copilotSettingsPath`, `pinOld`: the settings reader L1 and M1 reuse
- `internal/cli/doctor.go` — `runDoctor`, the row order and the `n/a` convention D1 and M1 follow
- `internal/config/config.go` — `Keys` (the session kinds and their defaults), `Value.Source` (the words D1 shows)
- `docs/guide/concepts.md` — "Trying a release candidate" (its plugin bullet) and the doctor paragraph, which G1 changes

## Behaviour contract

Every text below is exact. `<tag>` is a module version (`v0.15.0-rc.10`).
`<file>` is a path with the home directory as `~` (C-2). In doctor's `--json`
a row's text is its `message`, as today; its document's shape does not change.

**The registration** is the `vloop` member of `<config dir>/plugins/known_marketplaces.json`;
its `source` object is what is compared. **The pin** is the user settings'
`extraKnownMarketplaces.vloop.source` (B48's file). A source is **shown** as:

- `github` with repo `mvelosop/vloop`: its `ref`, or `unpinned` when it has none;
- any other source: `not github mvelosop/vloop`;
- no entry: `undeclared` for the pin, `not registered` for the registration.

A source is **named** (in M1's problem) as `<repo>@<ref>` (`<repo>` without a
ref) for `github`, else `<source> <url or path>`. Two sources **match** when
their `source`, `repo`, `url`, `path` and `ref` members are equal, a missing
member equal to an empty one.

### L1 — `vloop self-update --list`

1. Flags: `--list` with `--check`, `--channel` or `--version` is a usage error,
   exit 2: `--list cannot be used with --check, --channel or --version`,
   checked before anything else. Then, without `go` on `PATH`, today's refusal
   (exit 1). A checkout build is not
   refused: `--list` installs nothing.
2. It runs `go list -m -json -versions github.com/mvelosop/vloop` the way
   `newestVloopVersion` does, keeps the releases and candidates, and orders
   them newest first by semver. None left, or `go list` failing:
   `cannot list the versions: <reason>`, exit 1 (`go list returned no versions`
   for none).
3. **The channels' targets** come from that list: `stable` is the highest
   release, `rc` the highest version of all (B49's targets).
4. **One line per version**: the version padded with spaces to the longest
   version's length plus 2; the kind, `release` or `candidate`, padded to 11;
   then the notes, joined with ` · `: `running` (it is the running binary's
   module version), `channel stable`, `channel rc`, in that order. Trailing
   spaces are trimmed.
5. **Then one line per agent whose CLI is on `PATH`**, `claude` first:
   `claude marketplace: pinned <pin shown> · registered <registration shown>`
   and `copilot marketplace: pinned <pin shown>`. A file that cannot be read
   shows `unreadable (<reason>)` in place of its value. Nothing is written,
   nothing is judged: judging is doctor's (M1).
6. Exit 0.
7. **`--json`**: one document, schema `self-update-list/v1`, with a schema file
   in `schemas/` that `vloop schema list` lists:
   `{"schema": "self-update-list/v1", "current": "<running module version>", "stable": "<tag or empty>", "rc": "<tag or empty>", "versions": [{"version": "<tag>", "kind": "release|candidate"}], "marketplaces": [{"agent": "claude", "pinned": "<shown>", "registered": "<shown>"}, {"agent": "copilot", "pinned": "<shown>"}]}`
   — `versions` newest first, `marketplaces` as in 5 (an empty array when
   neither CLI is on `PATH`).

### D1 — doctor's `session` rows

In the bare `vloop doctor` only (not the run's preflight), when the config can
be read, immediately before the `claude` row: one row per session kind, in the
order `plan`, `gate-review`, `work`, `review`, `second-review`, `verify`,
`review-brief`, named `session <kind>`.

1. **A kind that runs** is a pass:
   `<agent> (<source>) · model <model> (<source>)[ → <id>, seen <date>] · effort <effort> (<source>)`
   — each value resolved as P-6 resolves it without a task (`agent.<kind>`,
   `model.<kind>`, `effort.<kind>`), each `<source>` the word `vloop config
   list` shows for it (`default`, `file`, `local`, `env`). An unset effort is
   `effort not set (default)`.
2. **The model id**: among the session records under `.vloop/state/`
   (`**/sessions/*.json`), those whose `agent` (absent: `claude`) and `model`
   equal the row's; the newest by `ended`; its `models_used` key with the
   highest `cost_usd` (ties: the first by name). Shown as ` → <id>, seen
   <YYYY-MM-DD>` (the date of `ended`, UTC) only when `<id>` differs from
   `<model>`. A record that cannot be read or parsed, or that has no valid
   RFC 3339 `ended` or an empty `models_used`, is skipped, and only that
   record. No record left: nothing shown, no warning.
3. **A kind that cannot run** is `n/a`: `session second-review` with
   `off: run.second-review = off`, `session verify` with
   `off: run.verify = false`.
4. **`session overrides`**, a pass, after the seven rows and only when there is
   something to list: the current plan's tasks whose status is not `done`, in
   a plan whose status is not `complete`, that carry a `model` or `effort`
   override: `T<n> <model|effort>.<kind> = <value>`, joined with ` · `, in task
   order, `model` before `effort`, `work` before `review`.
5. The rows warn of nothing. The existing warnings about these values (the
   Copilot model ids, `run.second-review:`) stay in their rows, unchanged.

### M1 — doctor's `marketplace` row

In the bare `vloop doctor` only, when `claude` is on `PATH`, immediately after
the `plugin` row, whichever agent the sessions use (an ignored marketplace
breaks Claude in every repository):

- **Pass** when either side is missing or they match:
  `pinned <pin shown> · registered <registration shown>`.
- **Problem** when both exist and do not match:
  `Claude ignores the vloop marketplace: the user settings say <pin named>, it is registered as <registration named> — run claude plugin marketplace add <pin named>`.
  When the pin is not `github`, the text after the dash is instead
  `make them agree: claude plugin marketplace remove vloop, then add it from the source the user settings name`.
- **Warning** when a file cannot be read or parsed: `cannot read <file>: <reason>`.

The repository's `.claude/settings.json` declaration is not compared: Claude
compares the registration with the user and managed settings only, and the
repository declares `stable` on purpose (B49) while `self-update` pins tags.

### M2 — self-update keeps the registration in step

For Claude only, inside B48's P1 (P1.n below is step n of its list), after
the plugin was found and the settings read. "Re-register" is `claude plugin marketplace add mvelosop/vloop@<tag>`;
"read back" reads the registration again; it is **in step** when it is
`github` `mvelosop/vloop` with `ref` `<tag>`.

1. **P1.3, already at the tag**: read the registration. In step: B48's path,
   unchanged (`marketplace update`, then the updates). Otherwise re-register:
   - succeeds and reads back in step: `plugin claude: marketplace registered again at <tag> (was <registration shown>)`,
     then the updates, with no `marketplace update`;
   - succeeds but reads back otherwise: the "still registered" line below;
   - fails, `<line>` its last line of output:
     `! plugin claude: cannot register the marketplace at <tag>: <line> — Claude ignores it, plugin not updated; run claude plugin marketplace add mvelosop/vloop@<tag>`.
2. **P1.4, the pin moved** (and an `undeclared` pin the add created): after the
   add succeeds and its `pinned to` line, read back. In step: B48's path. Else
   the "still registered" line, and no update.
3. **The "still registered" line**:
   `! plugin claude: the marketplace is still registered at <registration shown>, not <tag> — Claude ignores it, plugin not updated; run claude plugin marketplace remove vloop, then claude plugin marketplace add mvelosop/vloop@<tag>`.
4. **The registration cannot be read**:
   `! plugin claude: cannot read <file>: <reason> — the registration is not checked`,
   then B48's path as if in step.
5. In `--json`, the two cases that end `Claude ignores it, plugin not updated; …`
   (the failed add of 1, and 3) are the claude plugin entry, `result` `failed`,
   `message` the text after `! plugin claude: `, `ref` `<tag>`, in place of the
   updates' entries. Case 4 adds no entry: the entries are the updates', as
   B48's path makes them. The
   `self-update/v1` document's shape does not change. A plugin failure never
   changes the exit code (B44).
6. P1.2 (a foreign source) and Copilot are unchanged.

### G1 — the guides

- `docs/guide/concepts.md`, the plugin bullet of "Trying a release candidate":
  the user settings pin (`self-update`), the repository's `stable`
  declaration, and Claude's registration, which it makes once per user and
  ignores in every repository when it differs from the user settings entry,
  with the message `/plugin` shows; that doctor's `marketplace` row reports it
  and `self-update` repairs it; the command that fixes it by hand. And
  `vloop self-update --list`.
- The doctor paragraph: the `session` rows, `session overrides` and the
  `marketplace` row, in their places.
- `docs/guide/commands.md` regenerated from the binary.

### Decided here, because the cited documents leave it underdetermined

- **D1 and M1 are in the bare doctor only.** The run's preflight does not show
  them: the run's sessions load the plugin inside the binary, and the preflight
  already prints the model warnings it needs.
- **D1 shows a model id from any kind's records** with the same agent and
  model: an alias resolves the same whatever the kind.
- **D1's rows are passes, not warnings**: a stale env variable is a choice the
  operator can now see, not an error vloop can recognise.
- **M1 judges the registration whichever agent the sessions use**, and is a
  problem (exit 1), as #216 asks: Claude cannot update or install the plugin
  until it is fixed.
- **M1 reads no managed settings**: vloop never writes them.
- **L1's targets are computed from the one list**, not from a second
  `go list …@latest`: the highest release is what `@latest` returns.
- **L1 shows `kind` as B49's words** (`release`, `candidate`), and the pins
  without judging them.
- **M2 adds no `marketplace update` after a re-registration**: the add fetches
  the marketplace, as B48's P1.4.

### Violations the review must rule on

- A change to how P-6 resolves a value, or to which keys a task may override.
- M1 comparing the repository's `.claude/settings.json` declaration.
- A `session` row, `--list` or M1 that writes anything, starts an agent
  session or reaches the network (`--list`'s `go list` excepted).
- M2 running `marketplace remove`, reinstalling the plugin, or touching
  Copilot's steps.
- A test that reads or writes the real `~/.claude`, `~/.copilot` or a real
  agent, or a gate that runs the suite or the check (P-8).
- `--list` output that differs from the worked example in spacing.

## Worked example

Fixtures are built in temporary directories: `HOME` and `USERPROFILE` point
at one, and `CLAUDE_CONFIG_DIR` at its `.claude` folder, so the files show as
`~/.claude/…`; `go`, `claude` and `copilot` are fakes
on `PATH` that log their calls. "Registration X" means
`<CLAUDE_CONFIG_DIR>/plugins/known_marketplaces.json` holds
`{"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "X"}, "installLocation": "…", "lastUpdated": "…"}}`;
"pin X" means the user settings' `extraKnownMarketplaces.vloop.source` is
`{"source": "github", "repo": "mvelosop/vloop", "ref": "X"}`. A fake `claude`
whose add "registers" writes the registration to the added ref.

### L1

The fake `go` lists `v0.13.0 v0.14.0 v0.15.0-rc.9 v0.15.0-rc.10`; the running
binary is `v0.15.0-rc.9`; Claude pin `v0.15.0-rc.9`, registration `stable`;
Copilot pin `v0.15.0-rc.9`.

```
vloop self-update --list
  -> v0.15.0-rc.10  candidate  channel rc
     v0.15.0-rc.9   candidate  running
     v0.14.0        release    channel stable
     v0.13.0        release
     claude marketplace: pinned v0.15.0-rc.9 · registered stable
     copilot marketplace: pinned v0.15.0-rc.9                       exit 0

vloop self-update --list --json
  -> {"schema":"self-update-list/v1","current":"v0.15.0-rc.9","stable":"v0.14.0","rc":"v0.15.0-rc.10",
      "versions":[{"version":"v0.15.0-rc.10","kind":"candidate"},{"version":"v0.15.0-rc.9","kind":"candidate"},
                  {"version":"v0.14.0","kind":"release"},{"version":"v0.13.0","kind":"release"}],
      "marketplaces":[{"agent":"claude","pinned":"v0.15.0-rc.9","registered":"stable"},
                      {"agent":"copilot","pinned":"v0.15.0-rc.9"}]}   exit 0
     (one line; validates against self-update-list/v1)

the same, no Claude settings file and no registration, copilot not on PATH
  -> (the four version lines)
     claude marketplace: pinned undeclared · registered not registered   exit 0

vloop self-update --list --check
  -> --list cannot be used with --check, --channel or --version     exit 2

the fake go exits 1 printing "proxy unreachable"
  -> cannot list the versions: proxy unreachable                    exit 1
```

No call writes a file; the fake `claude` and `copilot` log no call.

### M1

```
claude on PATH, pin v0.15.0-rc.10, registration stable
vloop doctor
  -> ✗ marketplace Claude ignores the vloop marketplace: the user settings say mvelosop/vloop@v0.15.0-rc.10, it is registered as mvelosop/vloop@stable — run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10
     (right after the plugin row)                                    exit 1

pin v0.15.0-rc.10, registration v0.15.0-rc.10
  -> ✓ marketplace pinned v0.15.0-rc.10 · registered v0.15.0-rc.10

no user settings entry, registration stable
  -> ✓ marketplace pinned undeclared · registered stable

pin v0.15.0-rc.10, known_marketplaces.json holding "{"
  -> ! marketplace cannot read ~/.claude/plugins/known_marketplaces.json: <reason>

claude not on PATH
  -> no marketplace row
```

The `plugin` row of the first case is still a pass: that is the blind spot the
first line closes.

### M2

Running `v0.15.0-rc.10`, up to date on the rc channel; the plugin installed for
the project.

```
pin v0.15.0-rc.10, registration stable, the add registers
vloop self-update
  -> vloop v0.15.0-rc.10 is up to date (newest on the rc channel: v0.15.0-rc.10)
     plugin claude: marketplace registered again at v0.15.0-rc.10 (was stable)
     plugin claude (project): updated
     next: vloop upgrade in each repository that uses vloop, and vloop self-update there for a plugin installed for that repository   exit 0
  calls: plugin list --json · plugin marketplace add mvelosop/vloop@v0.15.0-rc.10 · plugin update vloop@vloop --scope project

the same, the add exits 0 but does not register
  -> … ! plugin claude: the marketplace is still registered at stable, not v0.15.0-rc.10 — Claude ignores it, plugin not updated; run claude plugin marketplace remove vloop, then claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10   exit 0
  calls: no plugin update

the same, the add exits 1 printing "network down"
  -> … ! plugin claude: cannot register the marketplace at v0.15.0-rc.10: network down — Claude ignores it, plugin not updated; run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10   exit 0

pin v0.15.0-rc.10, registration v0.15.0-rc.10
  -> B48's lines; calls: plugin marketplace update vloop · plugin update vloop@vloop --scope project (no add)

pin stable, registration stable, the add registers (B48's P1.4)
  -> plugin claude: marketplace pinned to v0.15.0-rc.10 (was stable)
     plugin claude (project): updated                               exit 0

the same, the add exits 0 but does not register
  -> plugin claude: marketplace pinned to v0.15.0-rc.10 (was stable)
     ! plugin claude: the marketplace is still registered at stable, not v0.15.0-rc.10 — …   exit 0

pin v0.15.0-rc.10, known_marketplaces.json holding "{"
  -> ! plugin claude: cannot read ~/.claude/plugins/known_marketplaces.json: <reason> — the registration is not checked
     plugin claude (project): updated                               exit 0
```

A `<reason>` is not pinned: the gate asserts the text up to it, that it is
not empty, and that it holds no temporary-directory path.

`--json` for the "network down" case: a `claude` plugin entry with `result`
`failed`, `message` `cannot register the marketplace at v0.15.0-rc.10: network down — Claude ignores it, plugin not updated; run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10`,
`ref` `v0.15.0-rc.10`; the document validates against `self-update/v1`.

### D1

A repository whose `.vloop/config.toml` sets `model.work = "opus"` and
`run.verify = "false"`; .vloop/config.local.toml sets `effort.plan = "high"`;
`VLOOP_MODEL_REVIEW=haiku`; session records:

| file | agent | model | ended | models_used (cost_usd) |
| --- | --- | --- | --- | --- |
| `.vloop/state/runs/Bx/1/sessions/001-work.json` | `claude` | `sonnet` | 2026-12-01T10:00:00Z | `claude-sonnet-5-5` 0.20, `claude-haiku-4-5` 0.01 |
| `.vloop/state/runs/Bx/1/sessions/002-review.json` | (absent) | `sonnet` | 2026-11-01T10:00:00Z | `claude-sonnet-5` 0.30 |
| `.vloop/state/brief-reviews/By/1/sessions/001-review-brief.json` | `claude` | `opus` | 2026-11-20T10:00:00Z | `claude-opus-5-5` 1.00 |

and a `running` plan whose `T1` (`done`) overrides `effort.review = low` and
`T2` (`pending`) overrides `model.work = sonnet` and `effort.work = high`.

```
vloop doctor
  -> ✓ session plan claude (default) · model opus (default) → claude-opus-5-5, seen 2026-11-20 · effort high (local)
     ✓ session gate-review claude (default) · model sonnet (default) → claude-sonnet-5-5, seen 2026-12-01 · effort not set (default)
     ✓ session work claude (default) · model opus (file) → claude-opus-5-5, seen 2026-11-20 · effort not set (default)
     ✓ session review claude (default) · model haiku (env) · effort not set (default)
     - session second-review off: run.second-review = off
     - session verify off: run.verify = false
     ✓ session review-brief claude (default) · model opus (default) → claude-opus-5-5, seen 2026-11-20 · effort not set (default)
     ✓ session overrides T2 model.work = sonnet · T2 effort.work = high
     (these eight rows immediately before the claude row)
```

With the plan `complete`, no `session overrides` row. With no session records,
no ` → …` part. A Copilot kind with `model.work = "mai-code-2"` and a Copilot
record of that model shows no ` → …` (the id equals the model).

**Real-data check:** `vloop -C <this repository> doctor`, run by a test with
`HOME`, `USERPROFILE` and `CLAUDE_CONFIG_DIR` in a temporary directory, no
agent on `PATH` and no `VLOOP_*` variable set, shows
`session work claude (default) · model sonnet (default) → claude-sonnet-5-5, seen <date>`;
the gate asserts that row only, not the other rows or the exit code;
the id and `<date>` being those of the newest of this repository's Claude
`sonnet` records (today `claude-sonnet-5-5`), which the gate computes from the
tree rather than hard-coding.

## Acceptance, at close (the operator's)

With the real agents, after `vloop self-update` installs the release that
carries this brief:

1. In a throwaway `CLAUDE_CONFIG_DIR`, in a repository declaring the plugin:
   `claude plugin marketplace add mvelosop/vloop@stable`, `claude plugin
   install vloop@vloop --scope project`, then set the user settings' `ref` to
   the installed tag by hand, leaving the registration at `stable` (#216's
   state). Then `vloop doctor` shows `✗ marketplace Claude ignores the vloop
   marketplace: …`; `vloop self-update` prints `plugin claude: marketplace
   registered again at <tag> (was stable)`; `/plugin` shows no "added but
   ignored" error; and `vloop doctor` shows `✓ marketplace pinned <tag> ·
   registered <tag>`.
2. `vloop self-update --list` lists the published versions, the retracted
   v1.0.0 absent.

## Out of scope

- Changing how P-6 resolves values, or letting a task override other kinds or
  the agent.
- Checking that an account can use a model (the agent's job at session start,
  beyond the Copilot model-id check doctor already does).
- Moving the existing Copilot-model and `run.second-review:` warnings onto the
  `session` rows.
- The `session` and `marketplace` rows in the run's preflight.
- Reading Claude's managed settings, or comparing the repository's declaration.
- A `marketplace` row or a repair for Copilot.
- Installing from `--list` (it only lists), or listing versions in `--check`.
- Release notes or changelogs per version in `--list`.

## Constraints

- Go, as pinned in `go.mod`; `go run ./tools/check` is the `[[check]]` and
  passes after every task. No new dependency.
- **Gates are pwsh and portable** (a mixed team: macOS and Windows). New fakes
  are Go programs; the doctor tests' existing stub scripts skip on Windows, as
  today.
- **No test touches the network, the real agents, or the real user settings**:
  `HOME`, `USERPROFILE` and `CLAUDE_CONFIG_DIR` point into the test's temporary
  directory.
- **Gates follow the diff surface.** Each gate runs the tests it needs
  (`go test ./internal/cli -run …`, `go test ./cmd/vloop -run …`), never the
  whole suite or the check (P-8).
- **No task may weaken a check to pass.** An earlier test changes only where it
  pins behaviour the contract changes, and only to the new behaviour: doctor
  outputs that gain the `session` and `marketplace` rows; every existing
  self-update test that reaches B48's P1.3 or P1.4 with a successful add, whose
  fake `claude` must now hold or write an in-step registration (P1.3) or
  register on add (P1.4); the `vloop schema list` expectations, which gain
  `self-update-list/v1`.
- **Doctor tests are isolated from the developer's machine**: every doctor
  test sets `CLAUDE_CONFIG_DIR` inside its temporary directory and unsets the
  `VLOOP_AGENT_*`, `VLOOP_MODEL_*` and `VLOOP_EFFORT_*` variables, in the
  shared harness where there is one.
- Tests build their fixtures in temporary directories and address repositories
  with `git -C`. Sessions never move refs. Repo-relative paths everywhere.

## Shape

5 to 6 tasks, in this order. Any task whose change makes
`docs/guide/commands.md` stale regenerates it, so the check stays green after
every task:

1. **The registration reader and M1**, doctor's `marketplace` row. Gated on the
   worked example's M1 lines, with the `plugin` row still passing in the first.
2. **M2**, self-update's re-registration and read-back, with B48's tests
   brought to an in-step registration. Gated on the worked example's M2 lines,
   their call logs and the `--json` case.
3. **L1**, `--list` and the `self-update-list/v1` schema, with
   `docs/guide/commands.md` regenerated in the same task (the commands
   reference test in the check fails while it is stale). Gated on the worked
   example's L1 lines, the document validating, and no file written.
4. **D1**, the `session` rows and `session overrides`. Gated on the worked
   example's D1 lines and the real-data check, the date computed from the tree.
5. **G1, the guides**: the concepts texts, and `docs/guide/commands.md`
   regenerated again if anything since task 3 made it stale. Gated on the
   texts present. If it fails review twice on
   wording rather than on its gate, it is blocked and the operator finishes it
   by hand.
6. **Close:** every earlier gate at once, and the worked example line by line
   with the fakes, as a gate.
<!-- vloop:run-record:begin -->
## Run record

Generated by vloop brief close on 2026-12-10. Recompute with: vloop metrics B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace.loop-brief

```
B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace  consumed · not merged
 tasks     6 planned (brief said 5–6) · 6 done · 0 blocked · first-pass 4/6
 size      delivered  code 554 · test 1,262 · docs 17 · test:code 2.28
           churn      code 554 · test 1,263 · docs 17 · rework 1.00
 time      agent 58.8 min (work 56.4 · review 2.5) · plan 11.2 min · gate review 0.7 min · verify 1.7 min · gates 1.0 · wall 120.7 min
 rate      9.4 code lines/min · 30.9 incl. tests
 cost      $7.60 · plan 3.39 · work 2.76 · review 0.94 · gate review 0.19 · verify 0.32 · $13.73/kloc
 models    plan claude-opus-5-5 · work claude-sonnet-5-5 · review claude-sonnet-5-5 · gate review claude-sonnet-5-5 · verify claude-sonnet-5-5
 defects   in-loop 2 · operator 2 · escaped 0 · removal efficiency 100%
 interventions  3 · recommended 0 · other-option 0 · adjusted 0 · different 0 · no-options 3
 instructions  plan 5,097 · gate review 2,698 · work 2,805 · review 2,734 · verify 2,291 words · guidelines 2 rules
```

```
id  area  kind     att  code+  test+  docs+  other+  test:code  $/kloc  agent   cost   model
T1  -     feature  1    150    138    0      0       0.92       4.53    11m28s  $0.68  claude-sonnet-5-5
T2  -     feature  2    69     124    0      0       1.80       10.89   16m28s  $0.75  claude-sonnet-5-5
T3  -     feature  2    192    119    2      0       0.62       3.80    9m10s   $0.73  claude-sonnet-5-5
T4  -     feature  1    143    108    0      0       0.76       4.30    7m47s   $0.61  claude-sonnet-5-5
T5  -     docs     1    0      0      15     0       -          -       0m57s   $0.25  claude-sonnet-5-5
T6  -     test     1    0      774    0      0       -          -       13m01s  $0.68  claude-sonnet-5-5
```

- B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace/i2-gate — regression, work, found by gate: check failed
- B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace/i4-gate — regression, work, found by gate: check failed
- I20261210-212212-m1-compares-claude-s-registration-with-t — verification-finding, brief, found by operator: M1 compares Claude's registration with the user settings only; the operator wants doctor to show the user pin, the project declaration and the registration (follow-up brief for #216)
- I20261210-212213-on-2026-12-07-claude-s-registration-move — verification-finding, env, found by operator: on 2026-12-07 Claude's registration moved from the user pin to the project's ref stable 4s after the plan session started; not reproduced on 2026-12-09 with plain, project-only or the run's full flags
<!-- vloop:run-record:end -->
