---
name: B20261204-0940-b49-i179-release-channels.loop-brief
description: Give vloop two release channels, stable by default through a stable branch that the marketplace instructions and declarations name, and rc on request through vloop self-update --channel
kind: brief
status: consumed
created: 2026-12-04
seeds: Issue #179 (release channels), the half B48 left open; the operator asked on 2026-12-04 for the usual two-channel pattern, stable by default and candidates on request
depends-on: [B20261203-2210-b48-i179-plugin-follows-binary.loop-brief]
---
# Brief — vloop B49: two release channels, stable and rc

- **Starting point:** extends `main` as it stands when the run starts, with
  this brief's ready commit on the run branch. The planner pins that SHA as
  the **base** every gate compares against — never `HEAD~n`.
- **Produced by:** the operator's decisions on 2026-12-04 (two channels; the
  channel inferred from the running binary); the rest by the author, listed
  under "Decided here".
- **Roadmap:** the row for B49 in `docs/design-notes/vloop-roadmap-b18-b21.md`
  points at this brief.
- **Preflight:** 2026-12-04, macOS (darwin/arm64), go1.27.1, PowerShell 7.6.6,
  Claude Code 2.1.336, GitHub Copilot CLI 1.0.103. `vloop doctor`: 0 problems,
  1 warning (self-hosting, the false alarm C5 removes). The agents' behaviour
  with a moving branch was measured on the real CLIs in throwaway homes, with
  git redirecting the GitHub URL to a local bare clone; see "What was
  measured". No new or changed `[[check]]`, and no new path outside
  `docs/briefs/`, so nothing to guard or to `git check-ignore`.
- **Review:** `vloop brief review` (Claude, opus), one round, 2026-12-04: `FIX`,
  4 findings, all fixed (the declaration's tests missing from those that may
  change; the `next:` line the worked example leaves out; B44's no-downgrade rule
  replaced for `--channel stable` only, now said; `upgrade` at the same version
  unchanged). No questions for the operator. No structural change, so no
  re-review.
- **Operator action, before the merge:** create the `stable` branch on GitHub
  at the latest release, `git push origin 'v0.14.0^{commit}:refs/heads/stable'`.
  The merged README names it, so it must exist first. No session does this.
- **Run environment:** any of the team's platforms (macOS, Windows), gates in
  pwsh. No session uses the network, the real agents or GitHub. See Constraints.

## Executive summary

The binary already has a stable channel: `go install …@latest` and plain
`vloop self-update` skip release candidates. The plugin marketplace has none:
the documented `claude plugin marketplace add mvelosop/vloop` follows `main`,
which carries each candidate's plugin, so today a new user gets the v0.14.0
binary with the v0.15.0-rc.7 plugin. And there is no candidate channel: a
candidate user must name every next candidate with `--version`.

**The goal:** everyone gets stable releases, binary and plugin, unless they ask
for candidates; whoever asks gets the newest candidate without naming it, until
the release replaces it.

- **C1 — a `stable` branch.** `go run ./tools/release publish` moves it to each
  release, never to a candidate.
- **C2 — the marketplace instructions and declarations name `stable`.** What
  vloop prints, writes and documents adds the marketplace at `stable`.
- **C3 — the rc channel.** `vloop self-update --channel rc` joins it, plain
  `self-update` on a candidate stays on it, `--channel stable` leaves it.
- **C4 — the guides** describe the two channels.
- **C5 — doctor accepts an installed candidate** as a released binary.

Unchanged: `--version`, B48's pin of each agent's marketplace to the installed
tag, `release prepare`, and candidates being merged and tagged on `main`.

## What it is

Two named release channels for vloop's users. `stable` is the default for the
binary and, new here, for the plugin marketplace before any `self-update`. `rc`
is opted into with one flag and needs no stored setting: a machine is on it
while its vloop is a candidate.

## Why this shape, and what was rejected

Decided with the operator on 2026-12-04. **Do not re-litigate these.**

- **The channel is inferred from the running binary**: a candidate follows
  candidates until a release replaces it, and the operator opts in again for
  the next cycle. *Rejected:* saving the channel: it would be vloop's first
  user-level configuration file, and it leaves people on candidates they forgot
  about.
- **`--channel stable` on a candidate may install an older version**, the latest
  release. This replaces, for that flag only, B44's rule that without `--version`
  only a newer version is installed: B44 protected a candidate user from an
  unasked downgrade, and here they ask for it. Plain `self-update` still never
  goes back.
- **A `stable` branch that moves with each release.** *Rejected:* keeping
  candidates off `main` (tagging them on their release branch): it changes how
  every candidate is made, and a new user would still get `main`'s unreleased
  skill text. *Rejected:* pointing `main`'s `marketplace.json` entry at the last
  release's tag: a candidate's own tag would then serve the old plugin.
  *Rejected:* making `stable` the repository's default branch: pull requests,
  clones and vloop's own default-branch detection all follow it.
- **`"ref": "stable"` in the repository's declaration.** B48 rejected a `ref`
  there because a *version* pinned per repository cannot hold: each agent keeps
  one marketplace per machine and the user's entry wins. This `ref` is the same
  in every repository and only a default for a machine whose user has no entry,
  so that reason does not apply; the user's pin still wins (measured below).

### What was measured (2026-12-04)

On Claude Code 2.1.336 and Copilot CLI 1.0.103, and the published v0.15.0-rc.7
where it says self-update:

| Case | Result |
| --- | --- |
| `claude plugin marketplace add mvelosop/vloop@stable`, `copilot plugin marketplace add mvelosop/vloop#stable` | both accepted; the user entry gets `"ref": "stable"`; with `stable` at v0.14.0 the plugin installs at 0.14.0 |
| `stable` moved to a later version, then marketplace update and plugin update | both agents move to that version |
| A repository declaring `stable`, the user's entry at the tag `v0.15.0-rc.7` | the plugin stays at 0.15.0-rc.7 in both agents after marketplace and plugin updates: the user's entry wins |
| A repository declaring `stable`, then `claude plugin marketplace add mvelosop/vloop` without a ref | accepted; follows `main`: the instructions must carry the ref |
| B48's self-update with a user entry at `stable` | `marketplace pinned to v0.15.0-rc.7 (was stable)`, the plugin updated, both agents |
| `go list -m -json -versions github.com/mvelosop/vloop` outside a module | a `Versions` array with every tagged version, candidates included, and no `Version` |

Not measured: Copilot installing a plugin from a repository's declaration at
`stable` on folder trust, which needs an interactive session; see Acceptance.

## Binding references

- `docs/briefs/B20261203-2210-b48-i179-plugin-follows-binary.loop-brief.md` — P1 to P3: the pin after the binary step, its lines and `ref`, which this brief keeps as they are
- `docs/briefs/B20261126-1036-b44-i98-self-update.loop-brief.md` — S1: the refusals, the install location checks and the lines of the binary step C3 extends
- `docs/domain/domain-model.md` — C-3: `self-update/v1` gains an optional key, so it stays v1
- `internal/cli/selfupdate.go` — `runSelfUpdate`, `latestVloopVersion`, `checkoutBuild`: where the channel goes
- `internal/cli/buildinfo.go` — `isRelease`, which C5 changes
- `internal/install/settings.go` — `MergeClaudeSettings`, the declaration C2 changes
- `tools/release/publish.go` — the steps C1 joins
- `schemas/self-update.v1.json` — the document C3 extends
- `docs/guide/concepts.md` — "Trying a release candidate", the release steps and the plugin install commands, which C2 and C4 rewrite

## Behaviour contract

Three words are used throughout. A **release** is a version `vX.Y.Z`. A
**candidate** is a tagged version with a pre-release suffix (`v0.15.0-rc.7`,
`v0.9.0-beta.1`); a Go pseudo-version, or one with a `+` suffix, is neither.
Every message is exact; an error goes to stderr
after `vloop: `, as today (`release: ` in the release tool).

### C1 — `publish` moves `stable`

The last step of `go run ./tools/release publish <version>`, after the public
install is proven and before the `published …` line:

- **A candidate:** `stable` is neither read nor written. Prints
  `stable: not moved, <version> is a candidate`.
- **A release:** it reads `refs/heads/stable` on origin and compares it with the
  release commit:
  - absent: pushes it there, prints `stable: created at <version>`;
  - the same commit: prints `stable: already done`;
  - an ancestor of the release commit: pushes the release commit to it, prints
    `stable: moved to <version>`;
  - a descendant of the release commit (an older release published again):
    writes nothing, prints `stable: kept, it is already past <version>`;
  - anything else: writes nothing, exits 1 with
    `release: stable is not an ancestor of <version> — move it by hand, then publish again`.

The push is never forced. A failed push exits 1 with `release: <git's error>`,
as the tag's does; publishing again finishes the step. `--dry-run` prints, after
its `install:` line and before `dry run: nothing written`, the candidate line
above, or for a release `stable: would move to <version>`, and reads or writes
nothing for it.

### C2 — the instructions and the declaration name `stable`

- **The declaration** in `.claude/settings.json` that `vloop init` and
  `vloop upgrade` write is
  `"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "stable"}}`.
- **An existing declaration** whose source is `github` `mvelosop/vloop` with no
  `ref` gains `"ref": "stable"`, last in its `source`, in `init` and in
  `upgrade`; the file is then reported like any other change (`updated
  .claude/settings.json`, `would update …` with `--dry-run`). One with any `ref`,
  or with another source, is left as it is. `upgrade` at the repository's own
  version still touches only `.vloop/README.md`, as today: the `ref` arrives with
  the next version change.
- **Every command vloop prints or documents to add the marketplace** becomes
  `claude plugin marketplace add mvelosop/vloop@stable` and
  `copilot plugin marketplace add mvelosop/vloop#stable`: `vloop init`'s next
  steps, doctor's `plugin` and `copilot plugin` rows, vloop's `CLAUDE.md`
  section, `README.md` (Install), and `docs/guide/concepts.md` (the install
  commands and "From Copilot CLI"). Nothing else in those texts changes.
- **Not changed:** the commands `self-update` runs and names when it restores an
  `unpinned` entry (B48), and the copies of the section and the declaration in
  this repository's own `CLAUDE.md` and `.claude/settings.json`, which the
  operator's `vloop upgrade` refreshes after the next release.

### C3 — the rc channel in `self-update`

`vloop self-update [--check] [--channel <c>] [--version <v>]`. The flag's help is
``follow the `channel` stable (releases) or rc (candidates too); default: the running vloop's``.

- `--channel` with a value other than `stable` or `rc`, the empty one included:
  usage error (exit 2), `--channel <value> is not stable or rc`.
- `--channel` with `--version`: usage error (exit 2),
  `--channel and --version cannot be used together`.
- Both are checked before anything is looked up, after B44's `go` and checkout
  refusals.

| Running | Flag | Channel | Target | Installs when |
| --- | --- | --- | --- | --- |
| a release | none, or `stable` | `stable` | the latest release | it is newer |
| a release | `rc` | `rc` | the newest version | it is newer |
| a candidate | none, or `rc` | `rc` | the newest version | it is newer |
| a candidate | `stable` | `stable` | the latest release | always, so it may go back |

- **The latest release** is found as today
  (`go list -m -json github.com/mvelosop/vloop@latest`).
- **The newest version** is the highest by semver precedence among the releases
  and candidates in the `Versions` of
  `go list -m -json -versions github.com/mvelosop/vloop`, run outside any module
  as today's lookup is. `v0.15.0` is higher than `v0.15.0-rc.7`, so the release
  ends the candidates of its cycle. A failure exits 1 with
  `cannot find the newest version: <first line of go's output>`; a list with no
  release or candidate, with
  `cannot find the newest version: go list returned no versions`.
- **The install, the pin and the plugin updates** are B44's and B48's, with that
  target.

What it says, beyond today's lines:

- Nothing to install on the rc channel:
  `vloop <running> is up to date (newest on the rc channel: <target>)`. On the
  stable channel the line is today's.
- **Leaving the channel without asking.** When the channel is `rc` and the vloop
  left running is a release, one line comes after the `installed …` or `… is up
  to date …` line, before the plugin lines:
  `vloop <v> is a release: vloop self-update follows releases from now on, and vloop self-update --channel rc moves to the next candidate`.
- `--check`: the second line on the rc channel is
  `latest   <target> (rc channel) — <action>`; on the stable channel,
  `latest   <target> — <action>`, as today. `<action>` is `up to date` when the
  table installs nothing, else `vloop self-update installs it`, or
  `vloop self-update --channel <c> installs it` when the flag was given.
- `--json`: the document gains `"channel"`, after `target`: `"stable"`, `"rc"`,
  or `""` with `--version`. `newer` keeps its meaning (target above the running
  version), so it is false when going back. `schemas/self-update.v1.json` gains
  `channel` as an optional string with those three values; the schema stays
  `self-update/v1` (C-3).

### C4 — the guides

- `docs/guide/concepts.md`: "Trying a release candidate" keeps its heading (the
  README links to it) and describes the two channels: `stable` is the default,
  for the binary and the marketplace; `vloop self-update --channel rc` joins
  `rc`; plain `self-update` on a candidate installs the next one; the release
  ends it, and you join again for the next cycle; `--channel stable` goes back
  to the latest release. The "next candidate" bullet, which says plain
  `self-update` keeps the binary, is replaced. The "Repositories" bullet stays,
  and adds that going back leaves a repository upgraded on the candidate refused
  by the older vloop. The "plugin" bullet says that a marketplace added without
  `stable` follows `main`, which may carry a candidate, until `self-update` pins
  it.
- `docs/guide/concepts.md`, release step 3, and `tools/release/README.md`,
  `publish`: a release moves `stable`, a candidate does not.
- `README.md`, "Trying a release candidate": `--channel rc` instead of naming a
  version; `go install …@<candidate>` stays as the way without vloop installed.
- `docs/guide/commands.md` regenerated for the new flag.

### C5 — doctor accepts an installed candidate

**Defect.** In vloop's own repository, doctor's `self-hosting` row warns `this
binary carries no commit — build releases with the stamped build in
docs/guide/concepts.md` for a candidate installed with `go install …@<tag>`. An
installed module carries no commit, so the row passes it by its version, but
`isRelease` matches only `vX.Y.Z`.

**Required.** An installed candidate passes the row as an installed release does.
A pseudo-version, a `+dirty` version and a build with no module version still
warn, with the same text.

**Gate.** The row with module `v0.15.0-rc.7` and commit `unknown` passes, which
fails on the base; with `v0.15.0-rc.7.0.20261204094055-abcdef123456` and
`v0.8.1-0.20260101000000-abcdef123456` it still warns.

### Decided here, because the cited documents leave it underdetermined

- **The names** `stable` and `rc`. Any pre-release suffix counts as `rc`: vloop
  has no separate beta line.
- **`--channel stable` goes back only from a candidate.** From a release it never
  installs an older one, so a module proxy that lags cannot downgrade anybody.
- **`stable` moves last**, after the public install is proven: a release that
  does not install never reaches it.
- **`upgrade` adds the `ref` to an existing declaration**, so repositories
  already set up get the default too; a `ref` somebody chose is kept.
- **C5 is in this brief** because it is the same question (is this a released
  version?), and everybody on the rc channel who works on vloop sees the false
  alarm.

### Violations the review must rule on

- A channel stored anywhere, in any file.
- A forced push, or `stable` moved by anything but `publish` of a release.
- The stable channel ever choosing a candidate.
- A pseudo-version treated as a candidate.
- A change to B48's pin, or to what `--version` does or prints.
- A `ref` or another source already in a declaration, overwritten.

## Worked example

Self-update, with B44's and B48's fakes. The fake `go` answers `@latest` with
`v0.14.0` and `-versions` with `v0.13.0`, `v0.14.0`, `v0.15.0-rc.2`,
`v0.15.0-rc.10`, `v0.15.0-rc.9`, unless a case says otherwise; no plugin is
installed, so each non-`--check` run also prints B44's `not installed` lines,
and each run that installs ends with B44's `next: vloop upgrade in each
repository …` line; both are unchanged and left out here.

```
running v0.14.0:  vloop self-update
  -> vloop v0.14.0 is up to date (latest release v0.14.0)                  exit 0

running v0.14.0:  vloop self-update --channel rc --check
  -> current  v0.14.0
     latest   v0.15.0-rc.10 (rc channel) — vloop self-update --channel rc installs it   exit 0

running v0.14.0:  vloop self-update --channel rc
  -> installing vloop v0.15.0-rc.10 (from v0.14.0)…
     installed vloop v0.15.0-rc.10 at <GOBIN>                              exit 0

running v0.15.0-rc.9:  vloop self-update --check
  -> current  v0.15.0-rc.9
     latest   v0.15.0-rc.10 (rc channel) — vloop self-update installs it   exit 0

running v0.15.0-rc.9:  vloop self-update
  -> installing vloop v0.15.0-rc.10 (from v0.15.0-rc.9)…
     installed vloop v0.15.0-rc.10 at <GOBIN>                              exit 0

running v0.15.0-rc.10:  vloop self-update
  -> vloop v0.15.0-rc.10 is up to date (newest on the rc channel: v0.15.0-rc.10)        exit 0

running v0.15.0-rc.10, -versions also lists v0.15.0:  vloop self-update
  -> installing vloop v0.15.0 (from v0.15.0-rc.10)…
     installed vloop v0.15.0 at <GOBIN>
     vloop v0.15.0 is a release: vloop self-update follows releases from now on, and vloop self-update --channel rc moves to the next candidate   exit 0

running v0.15.0, -versions also lists v0.15.0:  vloop self-update --channel rc
  -> vloop v0.15.0 is up to date (newest on the rc channel: v0.15.0)
     vloop v0.15.0 is a release: … (the same line)                         exit 0

running v0.15.0-rc.10:  vloop self-update --channel stable --check
  -> current  v0.15.0-rc.10
     latest   v0.14.0 — vloop self-update --channel stable installs it     exit 0

running v0.15.0-rc.10:  vloop self-update --channel stable
  -> installing vloop v0.14.0 (from v0.15.0-rc.10)…
     installed vloop v0.14.0 at <GOBIN>                                    exit 0

running v0.15.0, @latest still v0.14.0:  vloop self-update --channel stable
  -> vloop v0.15.0 is up to date (latest release v0.14.0)                  exit 0

running v0.14.0:  vloop self-update --channel rc --check --json
  -> {"schema":"self-update/v1","current":"v0.14.0","target":"v0.15.0-rc.10","channel":"rc","newer":true,"installed":false,"dir":"","plugins":[]}   exit 0

vloop self-update --channel beta
  -> stderr: vloop: --channel beta is not stable or rc                     exit 2
vloop self-update --channel rc --version v0.14.0
  -> stderr: vloop: --channel and --version cannot be used together        exit 2
running v0.15.0-rc.9, the fake's -versions call failing with "proxy down":  vloop self-update
  -> stderr: vloop: cannot find the newest version: proxy down             exit 1
```

With a fake `claude` whose user settings pin `v0.15.0-rc.9`, the run from
`v0.15.0-rc.9` also prints
`plugin claude: marketplace pinned to v0.15.0-rc.10 (was v0.15.0-rc.9)` and
`plugin claude (user): updated` (B48, unchanged).

The release tool, on its tests' local origin, with the stubs they use:

```
publish v0.2.0-rc.1   -> … stable: not moved, v0.2.0-rc.1 is a candidate   exit 0   (no stable on origin)
publish v0.2.0        -> … stable: created at v0.2.0                       exit 0
publish v0.2.0 again  -> … stable: already done                            exit 0
publish v0.3.0        -> … stable: moved to v0.3.0                         exit 0
publish v0.2.0 again  -> … stable: kept, it is already past v0.2.0         exit 0   (stable still at v0.3.0)
stable set to a commit outside main, publish v0.4.0
  -> release: stable is not an ancestor of v0.4.0 — move it by hand, then publish again   exit 1   (stable unmoved)
```

The declaration:

```
vloop init, no .claude/settings.json            -> the declaration with "ref": "stable"
(each upgrade here is from an older version)
vloop upgrade, the declaration without a ref    -> "ref": "stable" added, every other key and value kept
vloop upgrade, the declaration at "ref": "main" -> .claude/settings.json unchanged
vloop upgrade, the repo someone/vloop           -> .claude/settings.json unchanged
```

## Acceptance, at close (the operator's)

No session can reach GitHub or run the real agents.

1. **Before the merge:** the operator action in the header, then
   `git ls-remote origin refs/heads/stable` shows v0.14.0's commit. In throwaway
   homes, both agents' `marketplace add` at `stable` and plugin install give
   0.14.0.
2. **At the next candidate:** `publish` prints `stable: not moved, …`, and
   `vloop self-update` from the candidate after that installs it without
   `--version`.
3. **At v0.15.0:** `publish` prints `stable: moved to v0.15.0`.
4. **Copilot, once, interactively:** trusting a folder whose declaration has
   `"ref": "stable"` installs the plugin from `stable`.

## Out of scope

- Listing the versions that can be installed (issue #193).
- Saving a channel, or a channel in `.vloop/config.toml`.
- More channels (beta, nightly), and builds of `main`'s head (issue #154).
- Keeping candidates, or their `plugin.json` version, off `main`.
- Warning about, or repairing, a marketplace added without a ref: `self-update`
  already pins it.
- A release branch for patches to an older version.
- Publishing a release, or creating `stable` on GitHub: the operator's.

## Constraints

- Go, as pinned in `go.mod`; `go run ./tools/check` is the `[[check]]` and
  passes after every task. No new dependency.
- **Gates are pwsh and portable** (a mixed team: macOS and Windows). Self-update's
  fakes are Go programs, never shell scripts; the release tests keep the `gh` and
  `go` stubs they have, and the platforms they run on.
- **No test touches the network, GitHub, the real agents or the real user
  settings**: self-update tests use B48's isolated harness, release tests a local
  bare origin in a temporary directory.
- **Gates follow the diff surface.** Each gate runs the named tests it needs
  (`go test <package> -run …`), never the whole suite or the check (P-8).
- **No task may weaken a check to pass.** An earlier test changes only where it
  pins behaviour the contract changes, and only to the new behaviour:
  self-update tests whose running binary is a candidate (the lookup, the `up to
  date` line and, where the target is a release, the new line); exact `--json`
  documents (`channel`); exact `publish` output; the marketplace commands in the
  init, doctor and section tests; the tests that pin the declaration `init` and
  `upgrade` write, or an existing one without a `ref` kept as it is; and `isRelease`'s table, where `v0.8.0-rc1`
  becomes true and `v0.0.0-20260101-abcdef`, which is not a well-formed
  pseudo-version, becomes `v0.0.0-20260101000000-abcdef123456`, still false.
- Tests build their fixtures in temporary directories and address repositories
  with `git -C`. Sessions never move refs of this repository. Repo-relative paths
  everywhere.

## Shape

5 to 6 tasks, in this order:

1. **C5 and the version test it needs** (release, candidate, neither). Gated on
   the doctor rows and the `isRelease` table.
2. **C3**, the rc channel: flag, lookup, lines, `--json` and the schema, with
   `docs/guide/commands.md` regenerated. Gated on the worked example's
   self-update lines, the document validating against the schema.
3. **C2**, the declaration and the printed and documented commands. Gated on the
   declaration cases, and on no `marketplace add mvelosop/vloop` without a ref
   left (one in `docs/guide/concepts.md` is wrapped over two lines) in
   `README.md`, `docs/guide/`, `internal/cli/init.go`,
   `internal/cli/doctor.go` and `internal/install/section.go`.
4. **C1**, `publish` and `stable`. Gated on the worked example's release lines,
   each asserting where `stable` is on the local origin.
5. **C4**, the guides. Gated on `--channel rc` present in both guides and the old
   "next candidate" text absent. If it fails review twice on wording rather than
   on its gate, it is blocked and the operator finishes it by hand.
6. **Close:** every earlier gate at once, and the worked example line by line
   with the fakes, as a gate.
<!-- vloop:run-record:begin -->
## Run record

Generated by vloop brief close on 2026-12-04. Recompute with: vloop metrics B20261204-0940-b49-i179-release-channels.loop-brief

```
B20261204-0940-b49-i179-release-channels  consumed · not merged
 tasks     6 planned (brief said 5–6) · 6 done · 0 blocked · first-pass 5/6
 size      delivered  code 294 · test 594 · docs 37 · test:code 2.02
           churn      code 294 · test 594 · docs 37 · rework 1.00
 time      agent 61.5 min (work 55.3 · review 6.2) · plan 12.6 min · gate review 5.9 min · verify 3.3 min · gates 1.7 · wall 117.6 min
 rate      4.8 code lines/min · 14.4 incl. tests
 cost      $10.43 · plan 3.81 · work 2.73 · review 1.52 · gate review 1.58 · verify 0.78 · $35.48/kloc
 models    plan claude-opus-5-5 · work claude-sonnet-5-5 · review claude-sonnet-5-5 · gate review claude-sonnet-5-5 · verify claude-sonnet-5-5
 defects   in-loop 1 · operator 2 · escaped 0 · removal efficiency 100%
 interventions  2 · recommended 0 · other-option 0 · adjusted 0 · different 0 · no-options 2
 instructions  plan 4,999 · gate review 2,416 · work 2,483 · review 2,504 · verify 2,157 words · guidelines 2 rules
```

```
id  area  kind     att  code+  test+  docs+  other+  test:code  $/kloc  agent   cost   model
T1  -     fix      1    28     32     0      0       1.14       18.89   11m10s  $0.53  claude-sonnet-5-5
T2  -     feature  1    141    231    2      0       1.64       6.99    11m43s  $0.99  claude-sonnet-5-5
T3  -     feature  1    37     87     5      0       2.35       17.05   7m11s   $0.63  claude-sonnet-5-5
T4  -     feature  2    88     187    0      0       2.12       12.25   15m39s  $1.08  claude-sonnet-5-5
T5  -     docs     1    0      0      30     0       -          -       8m37s   $0.52  claude-sonnet-5-5
T6  -     test     1    0      57     0      0       -          -       7m12s   $0.51  claude-sonnet-5-5
```

- B20261204-0940-b49-i179-release-channels/i4-gate — regression, work, found by gate: check failed
- I20261204-121531-stale-texts-after-the-channels-version-h — verification-finding, brief, found by assistant: stale texts after the channels: --version help, publish in the operator skill
- I20261204-121532-a-check-failed-on-a-git-error-in-an-unre — verification-finding, env, found by assistant: a check failed on a git error in an unrelated test and charged T4 an attempt
<!-- vloop:run-record:end -->
