# Plan — B20261210-2150-b56-i220-trust-from-ancestors

<!-- Rendered from .vloop/state/state.json by vloop status --markdown. Do NOT edit. -->

**Status:** running · **0/4 done** · iteration 0

**Brief:** `docs/briefs/B20261210-2150-b56-i220-trust-from-ancestors.loop-brief.md` · **Updated:** 2026-12-11T00:55:51Z

## Progress

- [ ] **T1** — Count trust inherited from a folder above the repository, and name that folder in doctor's trust row
- [ ] **T2** — Prove vloop brief review and vloop run pass the trust preflight with an inherited trust, end to end
- [ ] **T3** — Say in the concepts guide and the README that trust is inherited from a folder above
- [ ] **T4** — Close: the whole worked example and every earlier gate at once

## Tasks

### T1 — Count trust inherited from a folder above the repository, and name that folder in doctor's trust row

`pending` · depends on: none

Claude Code treats a folder as trusted when it or any folder above it has hasTrustDialogAccepted true in ~/.claude.json, and then writes no entry of its own; vloop only accepts an exact entry, so it refuses worktrees and clones under a trusted folder with a remedy that cannot work (#220). This task changes the one rule, doctorTrusted, that doctor, vloop run's preflight and vloop brief review's preflight all use, and makes doctor's trust row say which folder above granted the trust. The preflights then pass without further change; T2 proves that end to end.

**Acceptance**

- A folder is trusted when, for the repository root as vloop resolves it or the same path with symbolic links resolved, ~/.claude.json's projects has an entry with hasTrustDialogAccepted true whose key names the candidate or a folder above it; the folders above are those filepath.Dir gives, applied until the result stops changing, so the filesystem root (/ or C:\) is included.
- A key names a folder when, after a trailing separator is dropped (unless the key is a filesystem root), it equals the folder as trustKeyMatch compares: ~/src and ~/src/ name a folder above ~/src/repo-wt; ~/sr and ~/src/repo do not. A violation looks like a strings.HasPrefix match on the raw key that is not cut at a separator.
- Any trusted entry at or above the root grants trust: a nearer entry with hasTrustDialogAccepted false does not revoke it; the home folder counts like any other folder above.
- vloop doctor's trust row: with an entry for the root itself, '✓ trust' with no text (also when a folder above is trusted too); trusted only through a folder above, '✓ trust inherited from &lt;folder&gt;', &lt;folder&gt; being the nearest trusted folder above, spelled as its key (trailing separator dropped), / for \, and ~ for the home folder or a path inside it (~/src, ~/SRC on macOS for a key spelled SRC, ~ for the home itself).
- Untrusted (no entry, only false entries, a missing or unreadable ~/.claude.json): the warning row unchanged, '! trust this folder is not marked trusted in the Claude settings — run claude here once and accept the trust dialog'. The trust row is a pass or a warning, never a problem, so it never changes doctor's exit code.
- The ~ spelling reuses displaySelfUpdatePath in internal/cli/selfupdate.go (moved to a shared helper if needed), not a copy of its logic; self-update's own output is unchanged.
- There is one rule: doctor, runPreflight and briefReviewPreflight all reach it through the same function; no caller carries a second copy of the walk or the comparison. doctorTrusted's comment describes the ancestor rule.
- Committed unit tests in internal/cli (run by the go check) cover the worked example's doctor lines and the edges above: inherited from ~/src, the root's own entry, ~/src true with the root false, ~/sr and ~/src/repo refused, the nearest of ~ and ~/src named, ~/src/ with a trailing separator, case on darwin and windows. Every such test sets HOME and USERPROFILE to a temporary directory resolved with filepath.EvalSymlinks; none reads or writes the real ~/.claude.json.
- No existing test is weakened; one changes only where it pinned the exact-path rule, and only to the new behaviour. If any help text changes, docs/guide/commands.md is regenerated. The go check (go run ./tools/check) passes.
- The gate (.vloop/state/gates/T1, scenario doctor) passes: every doctor trust row it compares, as a whole trimmed line.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1
```

</details>

### T2 — Prove vloop brief review and vloop run pass the trust preflight with an inherited trust, end to end

`pending` · depends on: T1

The run's and the brief review's preflights refuse an untrusted folder; after T1 they must pass a folder trusted through one above it and still refuse ~/sr, printing nothing new. This task leaves the end-to-end tests with stub agents that keep that true, and fixes any caller that does not reach T1's rule. The gate drives both commands with a stub claude that always fails, so the preflight always stops them and only the trust line differs.

**Acceptance**

- With ~/.claude.json projects {"~/src": true} and the repository at ~/src/repo-wt (also with ~/src/repo-wt false beside it), vloop brief review &lt;brief&gt; and vloop run &lt;brief&gt; print no '✗ trust' line and go on to their next check.
- With {"~/sr": true}, both print '  ✗ trust this folder is not marked trusted in the Claude settings — run claude here once and accept the trust dialog' and 'vloop: preflight failed — &lt;n&gt; problem(s), nothing has run', and exit 1, as today.
- The preflights print nothing new and their messages are unchanged; neither carries its own copy of the trust rule (both call the one T1 changed).
- Committed tests leave this behind for the go check: an end-to-end test of vloop run with stub agents in cmd/vloop (the run harness, run_harness_test.go, whose stub claude is a POSIX script and skips on windows) passing the trust preflight with a trust inherited from a folder above, and a test of vloop brief review's preflight (internal/cli/brief_review_test.go or cmd/vloop) passing with ~/src and refusing with ~/sr. The windows-skipped tests are named here because no gate runs them; the review reads them.
- Every test sets HOME and USERPROFILE to a temporary directory resolved with filepath.EvalSymlinks before writing keys or creating the repository; none reads or writes the real ~/.claude.json, starts a real agent or uses the network.
- No existing test is weakened. The go check passes.
- The gate (.vloop/state/gates/T2, scenario preflight) passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T2/gate.ps1
```

</details>

### T3 — Say in the concepts guide and the README that trust is inherited from a folder above

`pending` · depends on: T1

Operators read the guides to learn why vloop refuses an untrusted folder and how to fix it; with T1 the rule now matches Claude's, and the guides must say so in the brief's exact words. If this task fails review twice on wording rather than on its gate, it is blocked and the operator finishes it by hand.

**Acceptance**

- docs/guide/concepts.md, right after the sentence ending 'and `self-hosting`.', has verbatim (line wrapping free): 'Workspace trust counts as Claude Code counts it: a folder is trusted when it or any folder above it is trusted in `~/.claude.json`, and the trust row then names the nearest trusted folder above (`✓ trust inherited from ~/src`).'
- README.md's 'Workspace trust' bullet reads 'open the repository, or a folder above it, once with `claude` and accept the trust prompt' where it read 'open the repository once with `claude` and accept the trust prompt'; the rest of the bullet is unchanged.
- No other prose claims more about Claude's rule than the brief does (issue #220's 'it or any of its ancestors'); no file outside these two changes, except docs/guide/commands.md if regenerated.
- The go check passes; the gate (.vloop/state/gates/T3, scenario docs) passes, comparing with runs of whitespace collapsed.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T3/gate.ps1
```

</details>

### T4 — Close: the whole worked example and every earlier gate at once

`pending` · depends on: T1, T2, T3

Each earlier task was judged alone; this task confirms the finished contract holds together: the worked example line by line (doctor, brief review, run) and the guides' texts, in one gate. Its work is to check, and to fix only what the combined run reveals (a stale docs/guide/commands.md, a comment that still describes the exact-path rule), not to add behaviour.

**Acceptance**

- Every line of the brief's worked example holds: the doctor rows for ~/src, the root's own entry, ~/src with the root false, ~/sr, ~ with ~/src, and ~/SRC on macOS; brief review and run pass the trust preflight with ~/src and refuse with ~/sr (exit 1).
- doctorTrusted's comment in internal/cli/doctor.go describes the ancestor rule; docs/guide/commands.md matches the generated help (regenerated if any help text changed).
- Any change this task makes is a fix the combined check revealed and comes with its test; no behaviour beyond the brief's is added. The go check passes.
- The gate (.vloop/state/gates/T4, scenarios doctor, preflight and docs) passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T4/gate.ps1
```

</details>

