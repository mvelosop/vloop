# Plan — B20261204-0940-b49-i179-release-channels

<!-- Rendered from .vloop/state/state.json by vloop status --markdown. Do NOT edit. -->

**Status:** running · **3/6 done** · iteration 4

**Brief:** `docs/briefs/B20261204-0940-b49-i179-release-channels.loop-brief.md` · **Updated:** 2026-12-04T11:23:20Z

## Progress

- [x] **T1** — Make doctor accept an installed release candidate as a released binary
- [x] **T2** — Add the rc channel to vloop self-update
- [x] **T3** — Name the stable branch in the plugin declaration and in every marketplace command
- [ ] **T4** — Move the stable branch when publish publishes a release · 1 attempt(s)
- [ ] **T5** — Describe the two channels in the guides
- [ ] **T6** — Close: prove every contract together and walk a whole release cycle

## Tasks

### T1 — Make doctor accept an installed release candidate as a released binary

`done` · depends on: none

In vloop's own repository, doctor's self-hosting row warns that a candidate installed with go install carries no commit, although an installed module never carries one and an installed release passes. This task teaches the version test what a candidate is: a tagged version with a pre-release suffix, never a pseudo-version or a version with a + suffix. The rc channel in T2 decides by the same distinction, so release, candidate and neither must be tellable apart in one place.

**Acceptance**

- In a repository whose go.mod declares github.com/mvelosop/vloop, with commit unknown or empty, doctor's self-hosting row passes with an empty message for an installed candidate (v0.15.0-rc.7, v0.9.0-beta.1, v0.8.0-rc1) as it does for an installed release (v0.8.0).
- The row still warns `this binary carries no commit — build releases with the stamped build in docs/guide/concepts.md`, text unchanged, for a pseudo-version (v0.15.0-rc.7.0.20261204094055-abcdef123456, v0.8.1-0.20260101000000-abcdef123456), for a + suffix (v0.15.0-rc.7+dirty) and for a build with no module version.
- A candidate is any tagged version with a pre-release suffix, beta and rc alike; a pseudo-version treated as a candidate is a violation. Release, candidate and neither are decided in one place that T2 can use, not by a second version test at a call site.
- isRelease's table in internal/cli/root_test.go changes only as the brief says: v0.8.0-rc1 becomes true, and the malformed v0.0.0-20260101-abcdef becomes v0.0.0-20260101000000-abcdef123456, still false. No other row changes its value.
- Committed Go tests in internal/cli cover the doctor row for an installed candidate (pass) and for both pseudo-versions above (warning); shipping the change with no such test for the go check to run is a violation.
- The go check (go run ./tools/check) passes, with no new dependency and no earlier test weakened.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1
```

</details>

### T2 — Add the rc channel to vloop self-update

`done` · depends on: T1

Today a candidate user must name every next candidate with --version, because plain self-update only knows the latest release. This task gives self-update two channels, stable and rc, inferred from the running binary and overridable for one run with --channel, so whoever opts in gets the newest candidate until the release replaces it. Nothing is stored: the running vloop's version is the only record of the channel. Everything after the choice of target (the install, the plugin pin) stays as B44 and B48 made it.

**Acceptance**

- `--channel` with anything but stable or rc, the empty value included, exits 2 with `vloop: --channel <value> is not stable or rc`; with --version it exits 2 with `vloop: --channel and --version cannot be used together`. Both come after B44's go and checkout refusals and before any lookup.
- The channel is --channel's value, else rc when the running vloop is a candidate, else stable. On rc the target is the newest version, installed when newer than the running one. On stable the target is the latest release (found as today with go list -m -json github.com/mvelosop/vloop@latest), installed when newer from a release, and always from a candidate, so it may go back. Plain self-update never goes back.
- The newest version is the highest by semver precedence among the releases and candidates in the Versions of `go list -m -json -versions github.com/mvelosop/vloop`, run outside any module: rc.10 is above rc.9, and v0.15.0 above v0.15.0-rc.10. Pseudo-versions and versions with a + suffix are never chosen. A failure exits 1 with `vloop: cannot find the newest version: <first line of go's output>`; a list with no release or candidate, with `vloop: cannot find the newest version: go list returned no versions`.
- Nothing to install on rc prints `vloop <running> is up to date (newest on the rc channel: <target>)`; on stable the line is today's.
- When the channel is rc and the vloop left running is a release, `vloop <v> is a release: vloop self-update follows releases from now on, and vloop self-update --channel rc moves to the next candidate` is printed once, after the installed or up-to-date line and before the plugin lines. It is not printed with --check, --json or --version, nor on the stable channel.
- --check's second line is `latest   <target> (rc channel) — <action>` on rc and `latest   <target> — <action>` on stable; &lt;action&gt; is `up to date` when nothing would be installed, else `vloop self-update installs it`, or `vloop self-update --channel <c> installs it` when the flag was given.
- --json gains "channel" right after "target": "stable", "rc", or "" with --version. newer still means the target is above the running version, so it is false when going back. schemas/self-update.v1.json declares channel as an optional string with those three values, and the schema stays self-update/v1.
- The flag's help is ``follow the `channel` stable (releases) or rc (candidates too); default: the running vloop's``, the usage line is `vloop self-update [--check] [--channel <c>] [--version <v>]`, and docs/guide/commands.md is regenerated with the repository's generator, not edited by hand.
- Violations the review must rule on: the channel stored in any file or setting; the stable channel ever choosing a candidate; a pseudo-version treated as a candidate; a second definition of what a release or a candidate is beside T1's; any change to B48's pin, or to what --version does or prints.
- Committed Go tests in internal/cli/selfupdate_test.go, on B48's isolated harness with Go fakes and never shell scripts, cover each row of the channel table, the two usage errors, both lookup failures, the release that ends the cycle, going back, and the --json documents validated against the schema. Behaviour left with no test for the go check to run is a violation, and so is a test that touches the network, the real agents or the real user settings.
- Earlier self-update tests change only where the running binary is a candidate (the lookup, the up-to-date line and, where the target is a release, the new line) or where an exact --json document gains channel; cmd/vloop/b44_selfupdate_e2e_test.go is read for both.
- The go check (go run ./tools/check) passes, with no new dependency and no earlier test weakened.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T2/gate.ps1
```

</details>

### T3 — Name the stable branch in the plugin declaration and in every marketplace command

`done` · depends on: T2

The documented marketplace commands follow main, which carries each candidate's plugin, so a new user gets a stable binary with a candidate's plugin. This task makes what vloop writes (the declaration in .claude/settings.json), prints and documents name the stable branch, which T4 makes publish move. A ref or another source that somebody chose is theirs and stays.

**Acceptance**

- The declaration init and upgrade write is `"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "stable"}}`.
- An existing declaration whose source is github mvelosop/vloop with no ref gains "ref": "stable" last in its source, in init and in upgrade, with every other key and value kept in order; it is reported as `updated .claude/settings.json`, or `would update .claude/settings.json` with --dry-run, which writes nothing.
- A declaration with any ref, or with another source (a fork, a directory), is left byte for byte as it is and not reported as updated. Overwriting one is a violation.
- upgrade at the repository's own version still touches only .vloop/README.md.
- Every command that adds the marketplace is `claude plugin marketplace add mvelosop/vloop@stable` or `copilot plugin marketplace add mvelosop/vloop#stable` in init's next steps, doctor's plugin and copilot plugin rows, vloop's CLAUDE.md section, README.md (Install) and docs/guide/concepts.md (the install commands and From Copilot CLI). Nothing else in those texts changes.
- Not changed: the commands self-update runs and names when it restores an unpinned entry, and this repository's own CLAUDE.md and .claude/settings.json, which the operator's vloop upgrade refreshes after the next release. Any edit to those two files is a violation.
- Committed Go tests cover the declaration in init and upgrade: none, without a ref, with another ref, another repository, --dry-run, and upgrade at the same version. Behaviour left with no test for the go check to run is a violation.
- Earlier tests that pin the old commands or the old declaration change to the new text only: internal/cli/init_test.go, internal/cli/doctor_test.go, internal/cli/upgrade_test.go, internal/cli/b11_verify_test.go, internal/install/install_test.go, cmd/vloop/b13_e2e_test.go, and cmd/vloop/b5_e2e_test.go, which skips on Windows and must expect the two new commands in init's output.
- The go check (go run ./tools/check) passes, with no new dependency and no earlier test weakened.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T3/gate.ps1
```

</details>

### T4 — Move the stable branch when publish publishes a release

`pending` · 1 attempt(s) · depends on: T3

The marketplace commands T3 writes follow a branch named stable, so something must keep that branch at the latest release. This task makes it the last step of go run ./tools/release publish, after the public install is proven, so a release that does not install never reaches the users who follow stable. A candidate never touches the branch, and what cannot be fast-forwarded is the operator's to decide.

**Acceptance**

- For a candidate, stable is neither read nor written, and `stable: not moved, <version> is a candidate` is printed.
- For a release, refs/heads/stable on origin is compared with the release commit. Absent: created there, `stable: created at <version>`. The same commit: `stable: already done`. An ancestor: moved to the release commit, `stable: moved to <version>`. A descendant: nothing written, `stable: kept, it is already past <version>`. Anything else: nothing written, exit 1 with `release: stable is not an ancestor of <version> — move it by hand, then publish again`, also when the commit stable points at exists only on origin.
- The step runs after the install check and its line comes right before `published …`; when the step fails, `published …` is not printed. A failed push exits 1 with `release: <git's error>`, and publishing again finishes the step.
- --dry-run prints, after its install: line and before `dry run: nothing written`, the candidate line above, or `stable: would move to <version>` for a release, and reads or writes nothing for it.
- Violations the review must rule on: a push of stable that is forced in any spelling; stable moved by anything but publish of a release, or to anything but the release commit; a git failure while reading stable or testing ancestry taken for an absent branch or for `not an ancestor` instead of being reported.
- Committed Go tests in tools/release/publish_test.go cover the worked example's release lines in order, each asserting where stable is on the local bare origin, plus both dry runs and the failed push, with the gh and go stubs those tests already have; they skip on Windows as the others do. Behaviour left with no test for the go check to run is a violation, and so is a test that reaches the network or GitHub, or moves a ref of this repository.
- Earlier tests that pin exact publish output change only by the stable line; tools/release/e2e_test.go and tools/release/publish_test.go, which both skip on Windows, are read for it.
- The go check (go run ./tools/check) passes, with no new dependency and no earlier test weakened.

**From the last attempt:** check go failed — see .vloop/state/runs/B20261204-0940-b49-i179-release-channels/20261204-100448/checks/004-go.fail.log

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T4/gate.ps1
```

</details>

### T5 — Describe the two channels in the guides

`pending` · depends on: T4

The guides still say that self-update never installs a candidate and that each next one must be named, which T2 made untrue. This task rewrites the passages the brief names so a reader learns the two channels, how to join rc, when it ends and how to go back, and so whoever releases knows that a release moves stable.

**Acceptance**

- docs/guide/concepts.md, Trying a release candidate, keeps its heading and says: stable is the default, for the binary and the marketplace; `vloop self-update --channel rc` joins rc; plain self-update on a candidate installs the next one; the release ends it, and you join again for the next cycle; `--channel stable` goes back to the latest release.
- The next-candidate bullet, which says plain self-update keeps the binary, is replaced. The Repositories bullet stays, and adds that going back leaves a repository upgraded on the candidate refused by the older vloop. The plugin bullet says that a marketplace added without stable follows main, which may carry a candidate, until self-update pins it.
- docs/guide/concepts.md, release step 3, and tools/release/README.md, publish, both say that a release moves stable and a candidate does not.
- README.md, Trying a release candidate, uses `vloop self-update --channel rc` instead of naming a version, keeps `go install github.com/mvelosop/vloop/cmd/vloop@<candidate>` as the way without vloop installed, and keeps its link to the guide.
- No sentence left in README.md or docs/guide/ says that self-update never installs a candidate, or that a candidate user must name the next one. No text shows a marketplace add command without stable, and no unrelated passage changes.
- This task ships no behaviour, so it leaves no new test; docs/guide/commands.md stays what the generator writes.
- The go check (go run ./tools/check) passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T5/gate.ps1
```

</details>

### T6 — Close: prove every contract together and walk a whole release cycle

`pending` · depends on: T5

Each earlier task was judged on its own piece. This one proves that the pieces hold at once, with the brief's worked example and one machine going from a release to a candidate, through the release that ends the cycle, and back, its channel known only from the vloop that runs. It fixes what that shows and leaves the committed test of the cycle.

**Acceptance**

- The T1 to T5 gates pass together, and with them every line of the brief's worked example: self-update, the release tool and the declaration.
- A machine on v0.14.0 joins rc; plain self-update takes it to the next candidate, then to the release with the leaving line; plain self-update then stays on the release although a newer candidate exists; --channel rc joins again, and --channel stable goes back. No file is written in the home directory on the way.
- internal/cli/selfupdate_test.go has a committed test that walks that cycle with the Go fakes and asserts the printed lines of each step; if T2 already left one, nothing is added. Leaving the cycle with no test for the go check to run is a violation.
- Any fix made here stays within the brief's contract and changes no message the brief does not name; none edits this repository's own CLAUDE.md or .claude/settings.json.
- The go check (go run ./tools/check) passes, with no new dependency and no earlier test weakened.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T6/gate.ps1
```

</details>

