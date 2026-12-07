# Plan — B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace

<!-- Rendered from .vloop/state/state.json by vloop status --markdown. Do NOT edit. -->

**Status:** running · **2/6 done** · iteration 4

**Brief:** `docs/briefs/B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace.loop-brief.md` · **Updated:** 2026-12-07T21:59:22Z

## Progress

- [x] **T1** — Read Claude's vloop registration and add doctor's marketplace row (M1)
- [x] **T2** — Keep Claude's registration in step in self-update: re-register and read back (M2) · 1 attempt(s)
- [ ] **T3** — Add vloop self-update --list and the self-update-list/v1 schema (L1) · 1 attempt(s)
- [ ] **T4** — Show each session kind's agent, model and effort in doctor (D1)
- [ ] **T5** — Explain the pin, the stable declaration and Claude's registration in the guides (G1)
- [ ] **T6** — Close: the worked example as a committed end-to-end test, and every gate at once

## Tasks

### T1 — Read Claude's vloop registration and add doctor's marketplace row (M1)

`done` · depends on: none

Claude ignores the vloop marketplace in every repository once its registration (&lt;config dir&gt;/plugins/known_marketplaces.json) differs from the user settings pin that self-update writes, and vloop doctor today reports 0 problems in that state (#216). This task adds the reader of the registration, shared later by self-update's repair (T2) and --list (T3), and doctor's marketplace row that judges it. It is the foundation the later tasks reuse, so the shown/named/match rules of the brief's contract live here once.

**Acceptance**

- The registration is read from &lt;config dir&gt;/plugins/known_marketplaces.json, its vloop member's source object, where &lt;config dir&gt; is $CLAUDE_CONFIG_DIR else ~/.claude; the pin is the user settings' extraKnownMarketplaces.vloop.source. A source is shown as its ref (github mvelosop/vloop), unpinned (no ref), not github mvelosop/vloop (another source), undeclared (no pin) or not registered (no registration); named as &lt;repo&gt;@&lt;ref&gt;, &lt;repo&gt;, or &lt;source&gt; &lt;url or path&gt;; two sources match when source, repo, url, path and ref are equal, a missing member equal to an empty one.
- In the bare vloop doctor, when claude is on PATH and whichever agent the sessions use, a row named marketplace comes immediately after the plugin row: a pass 'pinned &lt;pin shown&gt; · registered &lt;registration shown&gt;' when either side is missing or they match; a problem (doctor exits 1) 'Claude ignores the vloop marketplace: the user settings say &lt;pin named&gt;, it is registered as &lt;registration named&gt; — run claude plugin marketplace add &lt;pin named&gt;' when both exist and differ, with the text after the dash 'make them agree: claude plugin marketplace remove vloop, then add it from the source the user settings name' when the pin is not github; a warning 'cannot read &lt;file&gt;: &lt;reason&gt;' (file shown with ~) when a file cannot be read or parsed. Each worked-example M1 line is produced exactly.
- With claude not on PATH there is no marketplace row; the run's preflight (runDoctor with a brief) shows no marketplace row.
- Violations: M1 comparing the repository's .claude/settings.json declaration; M1 reading Claude's managed settings; the row running any claude command (it reads the file, never claude plugin marketplace list) or writing any file; doctor's other rows, its JSON shape, or any other exit code changing.
- The plugin row of the worked example's first M1 case still passes: the plugin row is unchanged.
- Committed tests the check runs cover the reader (shown, named, match, missing and unparsable files) and the row's pass, problem (github and non-github pin), warning and absent cases. A task that ships this row and leaves no such test behind fails.
- Existing doctor tests whose expected output gains the marketplace row are brought to the new output, and only that. No existing test is weakened or deleted: an earlier test changes only where it pins behaviour this brief changes, and only to the new behaviour.
- Every test this task adds or changes sets HOME, USERPROFILE and CLAUDE_CONFIG_DIR inside its temporary directory and never reads or writes the real ~/.claude, ~/.copilot or a real agent; the doctor tests' shared harnesses (internal/cli and cmd/vloop) set CLAUDE_CONFIG_DIR inside the temporary directory and unset every VLOOP_AGENT_*, VLOOP_MODEL_* and VLOOP_EFFORT_* variable.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1
```

</details>

### T2 — Keep Claude's registration in step in self-update: re-register and read back (M2)

`done` · 1 attempt(s) · depends on: T1

self-update's B48 step trusts the user settings alone: when they are already at the tag it never looks at Claude's registration, so a registration left at another ref stays ignored (#216). This task extends B48's Claude pin steps (P1.3 and P1.4) to read the registration with T1's reader, re-register with claude plugin marketplace add mvelosop/vloop@&lt;tag&gt; when it differs, read it back, and say plainly when it cannot. A plugin failure never changes the exit code.

**Acceptance**

- P1.3 (settings already at the tag): the registration in step (github mvelosop/vloop, ref &lt;tag&gt;) keeps B48's path unchanged (marketplace update, then the updates). Otherwise self-update runs claude plugin marketplace add mvelosop/vloop@&lt;tag&gt; and reads the registration back: in step prints 'plugin claude: marketplace registered again at &lt;tag&gt; (was &lt;registration shown&gt;)' then the updates, with no marketplace update; not in step prints the 'still registered' line; a failed add prints '! plugin claude: cannot register the marketplace at &lt;tag&gt;: &lt;last line of its output&gt; — Claude ignores it, plugin not updated; run claude plugin marketplace add mvelosop/vloop@&lt;tag&gt;'. Neither failure updates the plugin.
- P1.4 (the pin moved, including an undeclared pin the add created): after the add succeeds and its 'pinned to' line, the registration is read back: in step continues B48's path; otherwise the 'still registered' line and no update.
- The 'still registered' line is exactly '! plugin claude: the marketplace is still registered at &lt;registration shown&gt;, not &lt;tag&gt; — Claude ignores it, plugin not updated; run claude plugin marketplace remove vloop, then claude plugin marketplace add mvelosop/vloop@&lt;tag&gt;'.
- A registration that cannot be read prints '! plugin claude: cannot read &lt;file&gt;: &lt;reason&gt; — the registration is not checked' (file with ~) and continues B48's path as if in step, adding no --json entry.
- In --json, the failed add and the 'still registered' case are one claude plugin entry with result failed, message the text after '! plugin claude: ', ref &lt;tag&gt;, in place of the updates' entries; the self-update/v1 document's shape does not change; the exit code stays 0. Each worked-example M2 line and call log is reproduced exactly.
- Violations: M2 running claude plugin marketplace remove, reinstalling the plugin, adding a marketplace update after a re-registration, or touching P1.2 (foreign source) or any Copilot step.
- Every existing self-update test that reaches P1.3 or P1.4 with a successful add has its fake claude hold or write an in-step registration (P1.3) or register on add (P1.4), and changes in nothing else. No existing test is weakened or deleted: an earlier test changes only where it pins behaviour this brief changes, and only to the new behaviour.
- Committed tests the check runs cover each M2 case: re-registered, add exits 0 without registering (P1.3 and P1.4), add fails, in step, registration unreadable, and the two --json entries. A task that ships M2 and leaves no such test behind fails.
- Every test this task adds or changes sets HOME, USERPROFILE and CLAUDE_CONFIG_DIR inside its temporary directory and never reads or writes the real ~/.claude, ~/.copilot or a real agent; the doctor tests' shared harnesses (internal/cli and cmd/vloop) set CLAUDE_CONFIG_DIR inside the temporary directory and unset every VLOOP_AGENT_*, VLOOP_MODEL_* and VLOOP_EFFORT_* variable.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T2/gate.ps1
```

</details>

### T3 — Add vloop self-update --list and the self-update-list/v1 schema (L1)

`pending` · 1 attempt(s) · depends on: T1

self-update --version &lt;v&gt; needs a version and nothing in vloop lists them (#193). --list lists every installable version from the Go module proxy, newest first, marks the running one and each channel's target, and shows each agent's marketplace pin (and Claude's registration, read with T1's reader) without judging it; it installs and writes nothing. The new flag changes the help, so docs/guide/commands.md is regenerated here to keep the commands-reference test in the check green.

**Acceptance**

- --list with --check, --channel or --version exits 2 with 'vloop: --list cannot be used with --check, --channel or --version' on stderr, checked before anything else (also without go on PATH); then without go on PATH, today's refusal (exit 1); a checkout build is not refused.
- It runs go list -m -json -versions github.com/mvelosop/vloop once, as newestVloopVersion does, and no second go list (no @latest); it keeps releases and candidates ordered newest first by semver; none left or go list failing exits 1 with 'cannot list the versions: &lt;reason&gt;' ('go list returned no versions' for none).
- Each version line is the version padded to the longest version's length plus 2, the kind (release or candidate) padded to 11, then the notes 'running', 'channel stable', 'channel rc' in that order joined by ' · ', trailing spaces trimmed; then 'claude marketplace: pinned &lt;shown&gt; · registered &lt;shown&gt;' and 'copilot marketplace: pinned &lt;shown&gt;' for each CLI on PATH, claude first, with 'unreadable (&lt;reason&gt;)' for a file that cannot be read. Exit 0. The worked example's L1 output matches byte for byte.
- --json prints one line, a self-update-list/v1 document {schema, current, stable, rc, versions[{version, kind}], marketplaces[{agent, pinned, registered (claude only)}]} with marketplaces [] when neither CLI is on PATH; schemas/self-update-list.v1.json exists, vloop schema list lists self-update-list/v1, and the schema rejects a kind other than release or candidate.
- Violations: --list installing anything, writing any file, starting an agent (claude and copilot are not run at all) or reaching the network beyond its go list; any change to --check's output, to the self-update/v1 document or to the channels.
- docs/guide/commands.md is regenerated from the binary (go generate ./cmd/vloop) in this task, so it documents --list and the commands-reference test passes.
- The vloop schema list expectations in the tests gain self-update-list/v1, and change in nothing else. No existing test is weakened or deleted: an earlier test changes only where it pins behaviour this brief changes, and only to the new behaviour.
- Committed tests the check runs cover --list's lines, notes and padding, the refusals, the go list failures, the marketplace lines (pinned, undeclared, not registered, unreadable) and --json validating against the schema; the new fake go is a Go program, as B48's fakes. A task that ships --list and leaves no such test behind fails.
- Every test this task adds or changes sets HOME, USERPROFILE and CLAUDE_CONFIG_DIR inside its temporary directory and never reads or writes the real ~/.claude, ~/.copilot or a real agent; the doctor tests' shared harnesses (internal/cli and cmd/vloop) set CLAUDE_CONFIG_DIR inside the temporary directory and unset every VLOOP_AGENT_*, VLOOP_MODEL_* and VLOOP_EFFORT_* variable.

**From the last attempt:** check go failed — see .vloop/state/runs/B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace/20261207-204603/checks/004-go.fail.log

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T3/gate.ps1
```

</details>

### T4 — Show each session kind's agent, model and effort in doctor (D1)

`pending` · depends on: T1

Nothing says in one place which agent, model and effort each kind of session will use: env variables, .vloop/config.local.toml and a task's own override change them unseen, and the real model id shows only in vloop metrics afterwards (#215). This task adds doctor's session rows, one per kind, with each value's source, the model id the alias last ran as (from this repository's session records) and the current plan's task overrides. They are read-only views: P-6's resolution is shown, never changed.

**Acceptance**

- In the bare vloop doctor only, when the config can be read, immediately before the claude row: rows named 'session &lt;kind&gt;' in the order plan, gate-review, work, review, second-review, verify, review-brief; a kind that runs is a pass '&lt;agent&gt; (&lt;source&gt;) · model &lt;model&gt; (&lt;source&gt;)[ → &lt;id&gt;, seen &lt;YYYY-MM-DD&gt;] · effort &lt;effort&gt; (&lt;source&gt;)', with 'effort not set (default)' when unset; second-review is n/a 'off: run.second-review = off' and verify n/a 'off: run.verify = false' when they cannot run.
- The model id comes from the session records under .vloop/state/ (**/sessions/*.json) whose agent (absent: claude) and model equal the row's, from any kind: the newest by ended, its models_used key with the highest cost_usd (ties: first by name), shown only when it differs from the model, with the UTC date of ended. A record that cannot be read or parsed, or has no valid RFC 3339 ended or an empty models_used, is skipped alone; no record left shows nothing and warns of nothing.
- 'session overrides', a pass after the seven rows only when there is something to list: the tasks of the current plan whose status is not done, in a plan whose status is not complete, carrying a model or effort override, as 'T&lt;n&gt; &lt;model|effort&gt;.&lt;kind&gt; = &lt;value&gt;' joined with ' · ', in task order, model before effort, work before review.
- The rows warn of nothing; the existing Copilot-model and run.second-review warnings stay in their rows, unchanged. The worked example's D1 lines are produced exactly, and on this repository the work row shows the id and date of its newest Claude sonnet record.
- Violations: a change to how P-6 resolves a value or to which keys a task may override; a session row writing anything, starting an agent session or reaching the network; the rows appearing in the run's preflight.
- Existing doctor tests whose expected output gains the session rows are brought to the new output, and only that. No existing test is weakened or deleted: an earlier test changes only where it pins behaviour this brief changes, and only to the new behaviour.
- Committed tests the check runs cover each source word, the model id (chosen record, highest cost, skipped records, id equal to model), the n/a rows, and the overrides row (done task and complete plan excluded). A task that ships these rows and leaves no such test behind fails.
- Every test this task adds or changes sets HOME, USERPROFILE and CLAUDE_CONFIG_DIR inside its temporary directory and never reads or writes the real ~/.claude, ~/.copilot or a real agent; the doctor tests' shared harnesses (internal/cli and cmd/vloop) set CLAUDE_CONFIG_DIR inside the temporary directory and unset every VLOOP_AGENT_*, VLOOP_MODEL_* and VLOOP_EFFORT_* variable.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T4/gate.ps1
```

</details>

### T5 — Explain the pin, the stable declaration and Claude's registration in the guides (G1)

`pending` · depends on: T1, T2, T3, T4

The operator needs to know that three things name the vloop marketplace — the user settings pin self-update writes, the repository's stable declaration, and Claude's own registration — and what happens when Claude's registration differs. This task updates docs/guide/concepts.md for the new flag and rows, and makes sure docs/guide/commands.md is what the binary generates. If it fails review twice on wording rather than on its gate, it is blocked and the operator finishes it by hand.

**Acceptance**

- The plugin bullet of 'Trying a release candidate' in docs/guide/concepts.md explains the user settings pin (written by self-update), the repository's stable declaration, and Claude's registration, which Claude makes once per user and ignores in every repository when it differs from the user settings entry, quoting the message /plugin shows (Marketplace "vloop" is added but ignored); says that doctor's marketplace row reports it and self-update repairs it; gives the command that fixes it by hand (claude plugin marketplace add mvelosop/vloop@&lt;tag&gt;); and mentions vloop self-update --list.
- The doctor paragraph lists the session rows (before claude), session overrides, and the marketplace row (after plugin), in their places in the row order it already describes.
- docs/guide/commands.md is what the binary generates (regenerated if anything since T3 made it stale).
- Nothing outside the guides and commands.md changes; what the guides say matches what T1-T4 built.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T5/gate.ps1
```

</details>

### T6 — Close: the worked example as a committed end-to-end test, and every gate at once

`pending` · depends on: T1, T2, T3, T4, T5

The gates are scaffolding archived with the plan; what outlives the run is the committed tests the check runs. This task leaves the brief's worked example (L1, M1, M2, D1) as cmd/vloop/b53_e2e_test.go, driving the built binary with Go fakes for go, claude and copilot in temporary homes, and its gate runs every earlier gate's scenarios at once.

**Acceptance**

- cmd/vloop/b53_e2e_test.go reproduces the worked example's L1, M1, M2 and D1 blocks line by line against the built binary, with fakes for go, claude and copilot that are Go programs logging their calls, and asserts the call logs and that --list writes no file.
- The test sets HOME, USERPROFILE and CLAUDE_CONFIG_DIR inside its temporary directory, unsets VLOOP_* variables, and never reaches the network, a real agent or the real user settings.
- No production code changes in this task unless the end-to-end test exposes a contract defect, which is then fixed to the contract and named in the proposal.
- Every earlier gate's scenarios pass together.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T6/gate.ps1
```

</details>

