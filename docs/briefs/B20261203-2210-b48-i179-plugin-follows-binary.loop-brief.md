---
name: B20261203-2210-b48-i179-plugin-follows-binary.loop-brief
description: Have vloop self-update pin each agent's vloop marketplace to the tag of the vloop it leaves running, so the Claude and Copilot plugins follow the installed binary, release candidates included
kind: brief
status: consumed
created: 2026-12-03
seeds: Issue #179 (release candidates reach stable users through the plugin marketplace), its self-update half; found by the operator on 2026-12-03, when vloop self-update and vloop self-update --version v0.15.0-rc.6 both left the Claude plugin at 0.14.0 under a v0.15.0-rc.6 binary, while the Copilot plugin, unpinned, followed main to 0.15.0-rc.6
depends-on: [B20261126-1036-b44-i98-self-update.loop-brief]
---
# Brief — vloop B48: the plugins follow the binary

- **Starting point:** extends `main` as it stands when the run starts, with
  this brief's ready commit on the run branch. The planner pins that SHA as
  the **base** every gate compares against — never `HEAD~n`.
- **Produced by:** the operator's report on 2026-12-03 (issue #179's
  self-update half); two forks decided by the operator on 2026-12-03, the rest
  by the author, listed under "Decided here".
- **Roadmap:** the row for B48 in `docs/design-notes/vloop-roadmap-b18-b21.md`
  points at this brief.
- **Preflight:** 2026-12-03, macOS (darwin/arm64), go1.27.1, PowerShell 7.6.6,
  Claude Code 2.1.336, GitHub Copilot CLI 1.0.103. `vloop doctor`: 0 problems,
  2 warnings (the plugin-version warning this brief removes, and self-hosting).
  The agents' marketplace behaviour this brief relies on was measured on the
  real CLIs in throwaway configuration directories (`CLAUDE_CONFIG_DIR`, and
  `HOME` for Copilot), recorded under "What the agents do". No new path, no
  new or changed `[[check]]`, so nothing to `git check-ignore` or guard.
- **Review:** `vloop brief review` (Claude, opus), one round, 2026-12-03:
  `FIX`, 7 findings, all fixed (test isolation and the call logs earlier tests
  may change; the `undeclared` case measured and given a fallback to B44; the
  bytes of an added `ref`; Copilot's foreign-source steps; every `--json`
  `ref` and `message` literal; the printed path pinned by the setup). Two
  questions answered by the operator. No structural change, so no re-review.
- **Run environment:** any of the team's platforms (macOS, Windows), gates in
  pwsh. No session uses the network or the real agents. See Constraints.

## Executive summary

`vloop self-update` installs the binary from a version tag, but updates the
plugins from wherever each agent's `vloop` marketplace points: the operator's
Claude marketplace was pinned by hand to `v0.14.0`, so the Claude plugin stayed
at 0.14.0 under a `v0.15.0-rc.6` binary; their Copilot marketplace was
unpinned, so it followed `main`. `--version` says so itself: `! with --version,
the plugins still update to their latest release, which may differ from vloop
v0.15.0-rc.6`.

**The goal:** after `vloop self-update`, with or without `--version`, every
installed vloop plugin is the version of the vloop binary it leaves running.

- **P1 — pin the Claude marketplace.** self-update sets the user-level `vloop`
  marketplace to the tag of the binary it leaves running, then updates each
  installation, as today.
- **P2 — pin the Copilot marketplace.** The same for Copilot, which today is
  not refreshed before its update at all.
- **P3 — say what moved.** One line per agent when its pin changes, a `ref` in
  `--json`, and the `--version` warning goes away.
- **P4 — the guides.** The release-candidate text in `docs/guide/concepts.md`
  and `README.md` stops saying the marketplace follows `main`.

Unchanged: the binary step (S1 of B44), doctor, `vloop upgrade`, the
repository's declaration in `.claude/settings.json`, and the release flow.

## What it is

A change to `vloop self-update`'s plugin step, for anyone who installs vloop
with `go install`: the plugin version stops depending on how each agent's
marketplace happens to be declared on the machine. A release-candidate user
gets the candidate's skills; a stable user gets the stable skills, even after a
candidate is merged on `main`, as soon as they run `vloop self-update`.

## Why this shape, and what was rejected

Decided with the operator on 2026-12-03. **Do not re-litigate these.**

- **self-update writes the pin itself**, in the agents' user settings, and
  touches only the `vloop` entry's `ref`. Neither CLI can move a pin with a
  command alone (see "What the agents do"). *Rejected:* printing the steps for
  the operator to run (operator, 2026-12-03): every update stays a manual
  multi-step chore, the situation this brief exists to end.
- **The release flow is out of scope.** Someone who never runs `vloop
  self-update` and runs `claude plugin update` by hand still follows `main`;
  the guide tells them to run `vloop self-update`. *Rejected:* keeping
  `plugin/.claude-plugin/plugin.json` on `main` at the last stable release
  (operator, 2026-12-03): it changes `tools/release` and its proof, and is
  issue #179's remaining half.
- **The pin is per machine, at user level.** *Rejected:* a `ref` in the
  repository's declaration that `vloop init`/`upgrade` write: measured, the
  user-level declaration wins over the project's, and each agent keeps one
  marketplace clone per machine, so a per-repository pin cannot hold.
- **The plugin comes from GitHub, at the tag.** *Rejected:* a local directory
  marketplace pointing at the binary's embedded plugin (`vloop plugin path`):
  it would replace the GitHub marketplace the repositories declare for the
  whole team.

### What the agents do (measured 2026-12-03)

These are facts the implementation relies on; the tests' fakes follow them.

| | Claude Code 2.1.336 | Copilot CLI 1.0.103 |
| --- | --- | --- |
| User settings file | `$CLAUDE_CONFIG_DIR/settings.json`, else `~/.claude/settings.json` | `~/.copilot/settings.json` (from the home directory; `COPILOT_HOME` alone does not move it) |
| The entry | `extraKnownMarketplaces.vloop.source` = `{"source": "github", "repo": "mvelosop/vloop", "ref": "<tag>"}`, `ref` absent when unpinned | the same shape and key |
| Add at a tag | `claude plugin marketplace add mvelosop/vloop@<tag>` (writes the user entry) | `copilot plugin marketplace add mvelosop/vloop#<tag>` (writes the entry; `@<tag>` fails) |
| `add` when an entry with another ref exists | refused (its source does not match the settings entry) | refused (`already registered`) |
| Move the pin | set `ref` in the entry, then `claude plugin marketplace add mvelosop/vloop@<tag>`, then `claude plugin update vloop@vloop --scope <s>`; the plugin stays installed, older tags included. Setting `ref` without the `add` makes the marketplace unknown (`Marketplace 'vloop' not found`) | set `ref` in the entry, then `copilot plugin marketplace update vloop`, then `copilot plugin update vloop@vloop` |
| A tag that does not exist | `add` fails; the marketplace is unknown until the old `ref` is written back and `add …@<old>` is run, which restores it; the installed plugin is kept | `marketplace update` fails (`Remote branch <tag> not found in upstream origin`); writing the old `ref` back and updating again restores it |
| `marketplace remove` | uninstalls every plugin from it | refuses without `--force`, which uninstalls them |

## Binding references

- `docs/briefs/B20261126-1036-b44-i98-self-update.loop-brief.md` — S1 and S2: the binary step, the plugin discovery and update lines this brief extends, the fakes, and the exit-0 rule for plugin failures
- `docs/domain/domain-model.md` — C-2 (paths `self-update` prints outside a repository: `/` and `~`) and C-3 (`self-update/v1` gains an optional key, so it stays v1)
- `docs/domain/platform/platform-context.md` — the platform context `self-update` belongs to
- `internal/cli/selfupdate.go` — `runSelfUpdate`, `updateSelfUpdateClaude`, `updateSelfUpdateCopilot`: where the pin goes and the lines it keeps
- `internal/cli/selfupdate_test.go` — the existing fakes and tests the new cases join
- `schemas/self-update.v1.json` — the document P3 extends
- `docs/guide/concepts.md` — "Trying a release candidate" and the `vloop self-update` paragraph under setting up a repository, which P4 rewrites

## Behaviour contract

"The tag" is the module version of the vloop that self-update leaves running:
the target when S1 installed it, else the running binary's version
(`v0.15.0-rc.6`). B44's checkout refusal runs first, so the tag is always a
release's. All of P1–P3 happens only for an agent whose vloop plugin S2 found
(B44's discovery, unchanged); an agent without one is untouched. Every message
below is exact; `<file>` is the settings file's path with the home directory as
`~` (C-2). A plugin failure never changes the exit code (B44).

### P1 — Claude

For `claude`, in place of today's `claude plugin marketplace update vloop`,
before the per-installation updates:

1. **Read** the user settings file. Missing, or no `extraKnownMarketplaces.vloop`
   entry: the old pin is `undeclared`. Not valid JSON, or unreadable:
   `! plugin claude: cannot read <file>: <reason> — not pinned, plugin not updated`,
   result `failed`, `message` `<reason>`, and nothing else is run for claude.
2. **A source that is not `github` `mvelosop/vloop`** (a fork, a directory, a
   URL): `! plugin claude: the vloop marketplace is not github mvelosop/vloop — not pinned`,
   then exactly B44's steps for claude: `claude plugin marketplace update
   vloop`, then the updates.
3. **Already at the tag** (`ref` equals it): no settings write;
   `claude plugin marketplace update vloop`, then the updates, as B44.
4. **Otherwise**, the old pin is the old `ref`, `unpinned` (an entry without
   `ref`) or `undeclared`. When an entry exists, self-update sets its `ref` to
   the tag; when there is none, it writes nothing. Then it runs
   `claude plugin marketplace add mvelosop/vloop@<tag>` (which, measured,
   creates the user entry when there is none, and overrides a marketplace known
   only from a repository's declaration). On success it prints
   `plugin claude: marketplace pinned to <tag> (was <old>)` and runs the
   updates, as B44.
5. **The add fails**, `<line>` being its last line of output:
   - **`undeclared`**: nothing was written, so nothing is restored. It prints
     `! plugin claude: cannot pin the marketplace to <tag>: <line> — left undeclared`
     and then runs B44's steps (marketplace update, the updates): never worse
     than before this brief. The entry's `result` is the updates'.
   - **An entry existed**: self-update writes the settings file back byte for
     byte as it was read, runs `claude plugin marketplace add mvelosop/vloop@<old>`
     (`claude plugin marketplace add mvelosop/vloop` for `unpinned`), runs no
     update, and prints
     `! plugin claude: cannot pin the marketplace to <tag>: <line> — left at <old>, plugin not updated`.
     If that restoring add fails too, printing `<line2>`, the line ends instead
     `… — left at <old>, plugin not updated; and restoring <old> failed: <line2>; run claude plugin marketplace add mvelosop/vloop@<old> by hand`
     (without `@<old>` for `unpinned`). Result `failed`, `message` `<line>`.

**The bytes of the write.** When `ref` exists, only its value changes, in
place: every other byte of the file is kept. When the entry has no `ref`, the
member `"ref": "<tag>"` is added last in the `source` object; the gate then
compares the parsed JSON (every other key and value equal, key order kept),
not the bytes. The file is written whole (to a temporary file in the same
directory, then renamed), never left half-written.

### P2 — Copilot

The same five steps for `copilot`, with its file, `#` instead of `@`, and
`copilot` in every line, with these commands:

- Step 2 (foreign source) runs exactly B44's step for copilot:
  `copilot plugin update vloop@vloop`, no marketplace update.
- Step 3, and step 4 when an entry exists: `copilot plugin marketplace update
  vloop` (new: B44 ran none for Copilot) after any write, then
  `copilot plugin update vloop@vloop`.
- Step 4 when `undeclared`: `copilot plugin marketplace add mvelosop/vloop#<tag>`,
  then the update.
- Step 5: the failing call is the marketplace update (or the add, when
  `undeclared`). `undeclared`: `… — left undeclared`, then B44's
  `copilot plugin update vloop@vloop`. An entry existed: the file written back,
  `copilot plugin marketplace update vloop` run to restore, no update,
  `! plugin copilot: cannot pin the marketplace to <tag>: <line> — left at <old>, plugin not updated`;
  if the restoring update fails, the line ends
  `… plugin not updated; and restoring <old> failed: <line2>; run copilot plugin marketplace update vloop by hand`.

### P3 — what self-update says

- The line `! with --version, the plugins still update to their latest release, which may differ from vloop <target>`
  is removed.
- The pinned line (P1 step 4) comes before that agent's `updated` lines, and
  only when the pin changed.
- `--json`: every plugin entry gains `"ref"`, always present: the `ref` of the
  agent's `vloop` entry in its user settings after the run: the tag on
  success, the old tag after a restore, `""` when the entry has no `ref`, there
  is no entry, its source is foreign, the file could not be read, or the plugin
  is `not installed` or its list failed. `schemas/self-update.v1.json` gains `ref` as an optional string;
  the schema stays `self-update/v1` (C-3).
- `--check` is unchanged: it installs nothing and pins nothing.

### P4 — the guides

- `docs/guide/concepts.md`, "Trying a release candidate": the "The plugin"
  bullet says `vloop self-update` pins each agent's vloop marketplace to the
  installed version's tag, so the plugins follow the binary, candidates
  included; that someone who updates plugins by hand without self-update
  follows the marketplace's current state, which on `main` may be a candidate.
  The "next candidate" bullet keeps its text.
- `docs/guide/concepts.md`, the `vloop self-update` paragraph: one sentence that
  it pins each agent's vloop marketplace in that agent's user settings.
- `README.md`, "Trying a release candidate" and the "To update later"
  sentence: the same in one sentence each.
- `docs/guide/commands.md` regenerated if any help text changed.

### Decided here, because the cited documents leave it underdetermined

- **Only the `vloop` entry's `ref`** is ever written; an entry is never created
  or removed by writing the file: when there is none, the agent's own `add`
  creates it.
- **`undeclared` falls back to B44** when its add fails. Copilot's
  trust-installed declaration could not be measured without an interactive
  trust prompt; the fallback means this brief never leaves a plugin less
  updated than B44 did.
- **A foreign source is left alone** but its plugin still updated, as today: a
  fork or a local marketplace is a deliberate choice.
- **A failed pin skips that agent's update**: updating from a marketplace in an
  unknown state could install the wrong version.
- **Already at the tag prints no pin line**: repeat runs stay quiet.
- **Tests** set `HOME`, `USERPROFILE` and `CLAUDE_CONFIG_DIR` to temporary
  directories, in the shared self-update harness, so every self-update test
  (B44's included) is isolated from the real user settings, and extend B44's Go fakes for `claude` and `copilot` to log
  their calls and to fail a named call on request; no test reaches the network
  or the real tools.

### Violations the review must rule on

- Any write to an agent's settings other than the `vloop` entry's `ref`, or by
  any command but `self-update`.
- `marketplace remove` called by vloop, in any form.
- A plugin updated after its pin failed with an entry present.
- A settings file left changed after a failed pin.
- A changed message anywhere but P3's and P1/P2's new lines.

## Worked example

Fakes on PATH (B44's `go`, which reports `v0.15.0` as latest; `claude` and
`copilot` that list `vloop@vloop`, log their calls and succeed), `HOME` (and
`USERPROFILE`) a temporary directory and `CLAUDE_CONFIG_DIR` its `.claude`, so
the files print as `~/.claude/settings.json` and `~/.copilot/settings.json`. The Claude settings file holds
`{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v0.14.0"}}}}`,
the Copilot one the same without `ref`. The binary under test reports
`v0.15.0-rc.6`, run from its GOBIN.

```
vloop self-update
  -> installing vloop v0.15.0 (from v0.15.0-rc.6)…
     installed vloop v0.15.0 at <GOBIN>
     plugin claude: marketplace pinned to v0.15.0 (was v0.14.0)
     plugin claude (user): updated
     plugin copilot: marketplace pinned to v0.15.0 (was unpinned)
     plugin copilot: updated
     next: vloop upgrade in each repository that uses vloop, and vloop self-update there for a plugin installed for that repository   exit 0
  claude's log:  plugin list --json · plugin marketplace add mvelosop/vloop@v0.15.0 · plugin update vloop@vloop --scope user
  copilot's log: plugin list --json · plugin marketplace update vloop · plugin update vloop@vloop
  both settings files: "ref": "v0.15.0", every other byte as before

the same again
  -> vloop v0.15.0 is up to date (latest release v0.15.0)
     plugin claude (user): updated
     plugin copilot: updated
     next: …                                                         exit 0
  claude's log: … plugin marketplace update vloop · plugin update …   (no add: already at the tag)

vloop self-update --version v0.15.0-rc.6      (from v0.15.0)
  -> installing vloop v0.15.0-rc.6 (from v0.15.0)…
     installed vloop v0.15.0-rc.6 at <GOBIN>
     plugin claude: marketplace pinned to v0.15.0-rc.6 (was v0.15.0)
     plugin claude (user): updated
     plugin copilot: marketplace pinned to v0.15.0-rc.6 (was v0.15.0)
     plugin copilot: updated
     next: …                                                         exit 0
  (no "! with --version" line)

a binary at v0.15.0-rc.6 with latest v0.14.0, Claude pinned to v0.14.0
  -> vloop v0.15.0-rc.6 is up to date (latest release v0.14.0)
     plugin claude: marketplace pinned to v0.15.0-rc.6 (was v0.14.0)
     plugin claude (user): updated
     …                                                               exit 0
     (the operator's case of 2026-12-03)

a fake claude whose marketplace add of @v0.15.0 exits 1 printing "Remote branch v0.15.0 not found"
  -> installing … installed … (as above)
     ! plugin claude: cannot pin the marketplace to v0.15.0: Remote branch v0.15.0 not found — left at v0.14.0, plugin not updated
     (copilot's lines as above)                                      exit 0
  claude's log: … plugin marketplace add mvelosop/vloop@v0.15.0 · plugin marketplace add mvelosop/vloop@v0.14.0   (no plugin update)
  the Claude settings file: byte for byte as before

no Claude settings file (undeclared), the rest as in the first case
  -> … plugin claude: marketplace pinned to v0.15.0 (was undeclared)
     plugin claude (user): updated                                   exit 0
  claude's log: … plugin marketplace add mvelosop/vloop@v0.15.0 · plugin update vloop@vloop --scope user
  (no settings file written by vloop: the fake's add writes the entry, as the real one does)

the same, the fake's add exiting 1 printing "network down"
  -> ! plugin claude: cannot pin the marketplace to v0.15.0: network down — left undeclared
     plugin claude (user): updated                                   exit 0
  claude's log: … plugin marketplace add mvelosop/vloop@v0.15.0 · plugin marketplace update vloop · plugin update vloop@vloop --scope user

a Claude settings file that is not JSON
  -> ! plugin claude: cannot read ~/.claude/settings.json: <reason> — not pinned, plugin not updated   exit 0
     (the file unchanged; no claude call after plugin list)

a Claude entry whose source is {"source": "directory", "path": "…"}
  -> ! plugin claude: the vloop marketplace is not github mvelosop/vloop — not pinned
     plugin claude (user): updated                                   exit 0

--json, first case
  -> {"schema":"self-update/v1", …, "plugins":[
       {"agent":"claude","scope":"user","result":"updated","message":"","ref":"v0.15.0"},
       {"agent":"copilot","result":"updated","message":"","ref":"v0.15.0"}]}
```

## Acceptance, at close (the operator's)

No session can run the real agents or reach GitHub, and no released binary has
this change until the next release. At the next release candidate, the
operator, in throwaway configuration directories (`CLAUDE_CONFIG_DIR=<tmp>/cc`
and `HOME=<tmp>/home` for Copilot) with the vloop plugin installed from a
marketplace pinned to `v0.14.0`, runs that candidate's `vloop self-update`:
both agents' `plugin list` show the candidate's version, and both settings
files carry `"ref": "<the candidate>"`. Then, on the real machine, `vloop
doctor` shows no plugin-version warning.

## Out of scope

- The release flow: keeping `main`'s `plugin.json` at the last stable release
  (issue #179's remaining half).
- A `ref` in the repository's declaration (`vloop init`/`upgrade`).
- `--check` reporting the plugins' pins.
- Head builds and their plugin (issue #154).
- A listing of the versions available to install (the module's tags, the
  agents' current pins): issue #193, proposed by the operator on 2026-12-03.
- Updating another repository's project or local installation: still `vloop
  self-update` run there (the marketplace pin is machine-wide; the update per
  installation is not).
- Any change to doctor's plugin rows.

## Constraints

- Go, as pinned in `go.mod`; `go run ./tools/check` is the `[[check]]` and
  passes after every task. No new dependency.
- **Gates are pwsh and portable** (a mixed team: macOS and Windows). The fakes
  are Go programs, never shell scripts.
- **No test touches the network, the real agents, or the real user settings**:
  `HOME`, `USERPROFILE` and `CLAUDE_CONFIG_DIR` point into the test's temporary
  directory.
- **Gates follow the diff surface.** Each gate runs the `TestSelfUpdate…` tests
  it needs (`go test ./internal/cli -run …`), never the whole suite or the
  check (P-8).
- **No task may weaken a check to pass.** An earlier test changes only where it
  pins behaviour the contract changes, and only to the new behaviour: the
  `--version` warning; the Claude call logs (with no settings file the case is
  `undeclared`, so `plugin marketplace add mvelosop/vloop@<tag>` replaces
  `plugin marketplace update vloop`, including in B44's marketplace-failure
  test); the Copilot call log (the new marketplace update).
- Tests build their fixtures in temporary directories and address repositories
  with `git -C`. Sessions never move refs. Repo-relative paths everywhere.

## Shape

4 to 5 tasks, in this order:

1. **P1, Claude's pin**, with the settings read and write and the restore, and
   the shared harness isolating `HOME`, `USERPROFILE` and `CLAUDE_CONFIG_DIR`
   for every self-update test.
   Gated on the worked example's Claude lines and logs, the failed add, the
   unreadable file and the foreign source, each asserting the settings bytes.
2. **P2, Copilot's pin**, with its new marketplace update. Gated on the Copilot
   lines and logs and a failed Copilot marketplace update.
3. **P3**: the `--version` line removed, `ref` in `--json` and the schema.
   Gated on the `--version` and `--json` lines, the document validating against
   the schema.
4. **P4, the guides**, with `docs/guide/commands.md` regenerated if needed.
   Gated on the texts present and the old "follows the main branch" sentence
   absent. If it fails review twice on wording rather than on its gate, it is
   blocked and the operator finishes it by hand.
5. **Close:** every earlier gate at once, and the worked example line by line
   with the fakes, as a gate.
<!-- vloop:run-record:begin -->
## Run record

Generated by vloop brief close on 2026-12-04. Recompute with: vloop metrics B20261203-2210-b48-i179-plugin-follows-binary.loop-brief

```
B20261203-2210-b48-i179-plugin-follows-binary  consumed · not merged
 tasks     5 planned (brief said 4–5) · 5 done · 0 blocked · first-pass 5/5
 size      delivered  code 418 · test 710 · docs 13 · test:code 1.70
           churn      code 426 · test 610 · docs 13 · rework 1.02
 time      agent 50.7 min (work 48.7 · review 2.0) · plan 13.7 min · gate review 0.5 min · verify 2.0 min · gates 0.6 · wall 90.1 min
 rate      8.2 code lines/min · 22.2 incl. tests
 cost      $8.00 · plan 3.89 · work 2.43 · review 0.94 · gate review 0.19 · verify 0.56 · $19.15/kloc
 models    plan claude-opus-5-5 · work claude-sonnet-5-5 · review claude-sonnet-5-5 · gate review claude-sonnet-5-5 · verify claude-sonnet-5-5
 defects   in-loop 0 · operator 3 · escaped 0 · removal efficiency 100%
 interventions  4 · recommended 0 · other-option 0 · adjusted 0 · different 0 · no-options 4
 instructions  plan 4,999 · gate review 2,416 · work 2,483 · review 2,504 · verify 2,157 words · guidelines 2 rules
```

```
id  area  kind     att  code+  test+  docs+  other+  test:code  $/kloc  agent   cost   model
T1  -     feature  1    315    314    0      0       1.00       2.60    10m50s  $0.82  claude-sonnet-5-5
T2  -     feature  1    92     181    0      0       1.97       5.76    7m55s   $0.53  claude-sonnet-5-5
T3  -     feature  1    19     45     0      0       2.37       53.66   11m15s  $1.02  claude-sonnet-5-5
T4  -     docs     1    0      0      13     0       -          -       14m05s  $0.54  claude-sonnet-5-5
T5  -     test     1    0      70     0      0       -          -       6m36s   $0.46  claude-sonnet-5-5
```

- I20261204-000946-self-update-replaced-a-symlinked-setting — verification-finding, work, found by operator: self-update replaced a symlinked settings.json with a regular file, leaving the linked file at the old pin; fixed by hand on the work branch, with a test for both agents
- I20261204-000947-a-settings-file-that-could-not-be-writte — verification-finding, work, found by operator: a settings file that could not be written was reported as 'cannot read', with the absolute path of the temporary file in the reason (C-2); the brief gave no message for a failed write; fixed by hand as 'cannot write <file>: <reason>', with a test
- I20261204-000948-p4-kept-the-guide-s-next-candidate-bulle — verification-finding, brief, found by operator: P4 kept the guide's 'next candidate' bullet, which said plain self-update changes nothing on a candidate, though it now pins the plugins; fixed by hand in docs/guide/concepts.md
<!-- vloop:run-record:end -->
