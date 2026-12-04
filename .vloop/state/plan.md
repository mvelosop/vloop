# Plan — B20261204-2208-b50-i203-doctor-versions

<!-- Rendered from .vloop/state/state.json by vloop status --markdown. Do NOT edit. -->

**Status:** running · **0/4 done** · iteration 0

**Brief:** `docs/briefs/B20261204-2208-b50-i203-doctor-versions.loop-brief.md` · **Updated:** 2026-12-04T22:39:37Z

## Progress

- [ ] **T1** — Show the versions in doctor and judge the plugin each agent really loads
- [ ] **T2** — Make doctor's and init's marketplace commands match the binary
- [ ] **T3** — Describe the versions and the candidate's plugin commands in the guides
- [ ] **T4** — Close: prove every contract together on the worked example

## Tasks

### T1 — Show the versions in doctor and judge the plugin each agent really loads

`pending` · depends on: none

A pasted vloop doctor output does not say which vloop or which plugins produced it, and one plugin at the right version hides an old one that Claude loads instead. This task adds the vloop row, puts the version in the plugin rows (also for an installed agent that no session in use runs on) and makes only the plugin in effect decide. T2 changes the advice in the same rows, so their texts outside V1 and V2 stay as they are here.

**Acceptance**

- vloop doctor's first row, in text and in --json, is named vloop and always a pass. Its text is `<version>` for a release or a candidate (also when it has a commit); else `<version> (commit <commit>)`; else, with the commit empty or unknown, `<version> (module <module>)`; else `<version> (commit unknown)`. It is also first with a config that cannot be read.
- The plugin in effect is the first entry of claude plugin list --json that counts for this repository (as claudePluginMatches says today), is enabled, and that the repository does not opt out of; Copilot's is the first enabled entry named vloop. Only that one decides: an old one listed first gives today's mismatch warning naming its version, although a later one matches.
- When they pass, the plugin row's text is `<plugin version> (<scope>)`, or the version alone for an entry without a scope, and the copilot plugin row's is `<plugin version>`.
- For an agent that no session in use runs on, whose CLI is on PATH and whose plugin is in effect, at any version, the row is n/a: `<plugin version> (<scope>) · no session in use runs on claude` (the version alone without a scope), or `<plugin version> · no session in use runs on copilot`, the latter right after the plugin row. With no CLI, no plugin in effect, a list that cannot be read, or a config that cannot be read, the output is today's, with no copilot plugin row.
- Every other text and result of both rows is unchanged (the mismatch, `installed but not enabled…` and `cannot read…` warnings, and the n/a with no text when an agent in use cannot run), and so are the exit codes, the problem and warning counts and the shape of the --json document.
- vloop run's preflight prints and refuses what it does today, has no vloop row and runs no plugin list of an agent that no session in use runs on.
- Violations the review must rule on: a warning or a problem about an agent that no session in use runs on; a second place that tells a release from a candidate; vloop run's preflight listing plugins it does not list today; doctor reading another file of Claude's to find the plugin in effect.
- Committed Go tests in internal/cli, on the doctor tests' stub environment, cover each form of the vloop row, the two Claude entries in both orders, the project entry of another folder, the passing texts, both agents not in use (listed, not listed, list failing), the config that cannot be read, and the preflight running no new list. Leaving any of this behaviour with no test for the go check to run is a violation.
- An earlier test changes only where it pins what this contract changes, and only to the new behaviour: the exact doctor output (the vloop row, the passing rows' texts), the test that no copilot runs without a copilot key (it becomes: its failing list adds no row), the plugin n/a text where every session is on copilot and the stub claude lists vloop, and tests that pass a plugin row because any entry matches. The tests that pin the "not available" texts stay as they are.
- No test that runs doctor can start a real agent: each uses a PATH that holds only stubs and the tools it needs. In cmd/vloop that changes the PATH of the tests that run doctor with the machine's own: b5_e2e_test.go, b20261005_e2e_test.go, b40_mixed_os_test.go, b39_worked_example_test.go and any other found (run_harness_test.go also appends the machine's PATH). b5Binary builds with -buildvcs=false. The tests there that skip on Windows get the same changes.
- The gate builds vloop from cli.Execute and cli.Build with its fields Version, Commit and Module, which exist today in internal/cli/root.go: they keep their names and meaning.
- The go check (go run ./tools/check) passes, with no new dependency and no earlier test weakened.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1
```

</details>

### T2 — Make doctor's and init's marketplace commands match the binary

`pending` · depends on: T1

On a candidate, doctor and vloop init suggest the marketplace at stable, so whoever follows them gets the latest release's plugin with the candidate's binary. This task makes the suggested commands name the candidate's own tag, and adds what to do when they install another version, because an agent that already knows the marketplace keeps its old ref. What a repository commits and shares stays at stable, since people on different versions share it.

**Acceptance**

- In doctor's two "not available" warnings and in init's next steps, the commands are `claude plugin marketplace add mvelosop/vloop@<ref>` and `copilot plugin marketplace add mvelosop/vloop#<ref>`, unquoted, where &lt;ref&gt; is the binary's module version on a candidate (v0.15.0-rc.8) and `stable` on a release and on a build that is neither.
- On a release or a candidate each of those two warnings ends with `; if that installs another version than <version>, run vloop self-update here`, and init's next steps have the line `  if either installs another version than <version>: vloop self-update, here` right after the Copilot `or, for one session` line.
- A build that is neither (no module version, a pseudo-version, a + suffix) prints exactly today's texts, whatever its own version says.
- Nothing else in those texts changes, and the mismatch, not-enabled and cannot-read warnings gain neither a tag nor the new clause.
- The declaration init and upgrade write in .claude/settings.json still has "ref": "stable", and vloop's section of CLAUDE.md still names stable in both commands, on a candidate too.
- Violations the review must rule on: stable replaced in the declaration or in the CLAUDE.md section; a pseudo-version or a checkout build's version suggested as a tag; a second place that tells a release from a candidate; any change to self-update.
- Committed Go tests in internal/cli cover both doctor warnings, whole, for a candidate, a release and neither, and a test of the vloop init command covers its whole next steps for the same three and the declaration still at stable on a candidate. Leaving any of these with no test for the go check to run is a violation.
- The tests that pin the "not available" texts and init's next steps of a build with no module version stay as they are. The go check (go run ./tools/check) passes, with no new dependency and no earlier test weakened.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T2/gate.ps1
```

</details>

### T3 — Describe the versions and the candidate's plugin commands in the guides

`pending` · depends on: T2

The guides still describe doctor without its vloop row, and do not tell a candidate user how to install the matching plugin. This task brings the named passages of the concepts guide and the README in line with what T1 and T2 built. It changes documentation only.

**Acceptance**

- docs/guide/concepts.md, the passage of "Setting up a repository" that lists doctor's rows, names the `vloop` row first, and says that the plugin rows show the version and Claude's also the scope; that the `plugin` row judges the plugin Claude loads, the first enabled one that `claude plugin list` shows for the repository; and that an installed agent that no session in use runs on shows its plugin's version too.
- That passage no longer says anything T1 made false: that the copilot plugin row appears only where the copilot row does, or that the plugin row is only `no session in use runs on claude` when no session runs on Claude.
- docs/guide/concepts.md, "Trying a release candidate", "The plugin" bullet says that to install the plugin on a candidate one uses the commands vloop doctor prints, which name the candidate's tag, and that when the marketplace is already added one installs the plugin and runs `vloop self-update`.
- README.md, "Trying a release candidate", says the same in one sentence and keeps the link to docs/guide/concepts.md#trying-a-release-candidate.
- The documented install commands stay at stable in both files: none is changed to a candidate's tag.
- Only these passages change, and no code. The go check (go run ./tools/check), which runs the repository's tests of the guide and the README, passes with no test changed to fit the wording.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T3/gate.ps1
```

</details>

### T4 — Close: prove every contract together on the worked example

`pending` · depends on: T3

Each earlier task was judged on its own piece. This one proves that they hold at once, with the brief's worked example line by line and one candidate user going from init to the matching plugin. It fixes what that shows, and leaves the worked example as a committed test.

**Acceptance**

- The T1, T2 and T3 gates pass together, and with them every case of the brief's worked example, its rows compared whole and the vloop row first in each.
- On a candidate, after vloop init, a 0.14.0 plugin listed for the project before the candidate's own for the user gives the mismatch warning; with the project's at the candidate's version, the rows are `✓ vloop 0.15.0-rc.8` and `✓ plugin 0.15.0-rc.8 (project)`.
- internal/cli has committed tests that cover every case of the worked example, doctor's and init's; a case that T1 or T2 already left a test for is not duplicated. Leaving a case with no test for the go check to run is a violation.
- Any fix made here stays within the brief's contract and changes no message the brief does not name; none edits this repository's own CLAUDE.md or .claude/settings.json.
- The go check (go run ./tools/check) passes, with no new dependency and no earlier test weakened.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T4/gate.ps1
```

</details>

