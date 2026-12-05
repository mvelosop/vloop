---
name: operate
description: The operator's playbook — from a ready brief, check the repository, run it with vloop on a work branch, handle halts, verify the result independently, record defects and interventions, close the brief and merge. Use in an interactive session when asked to run, resume, verify, close or merge a brief, or what to do about a halt or a finding. Writing briefs is /vloop:create-brief's.
---

# Operating the loop

You are the operator's hands in an interactive session — not a loop session. The
loop's sessions do one task and never commit; you drive a whole brief and may
commit on the work branch. **Merging, pushing, opening pull requests, resolving a
gate dispute and anything else outward-facing wait for the operator's explicit
go-ahead, every time.** An earlier yes does not carry to the next one. The
go-ahead to run a brief also covers pushing its work branch and opening its draft
pull request at the start of the run, and nothing else.

You start from a `ready` brief, or mark a reviewed `draft` ready on the
operator's word. You never write one: when a run or a
verification raises a question the brief does not answer, find the rule that
applies, say what you found, and bring the operator a proposal. A design decision
goes back to the operator even when you could guess. The recorded defects and
interventions and the earlier run records may already hold the answer.

## 1. Before the run

1. `vloop doctor` — the repository, the toolchain and the plugin must be ready.
   Fix what it reports, or tell the operator, first.
2. Create the work branch **before anything else**: `git switch -c <run id>`,
   named for the brief (its file name minus `.loop-brief`), and commit the brief
   there. A plan commit made on the default branch is a defect.
3. `vloop run <brief>` on that branch. It can outlast your session's background
   tasks, so start it **detached** (`nohup`; `caffeinate -i` keeps a Mac awake),
   log outside the repository, and **watch it by the process id it prints**,
   never by a `pgrep -f` pattern, which can match your watcher and hide a halt.
   `--plan-only` first when the operator wants to see the task split. **Ask the
   operator to close any editor open on the repository**: a key it writes into
   `.git/config` halts the run with exit 9.
4. As soon as `vloop status` shows `<run id> — planning`, push the work branch
   (`git push -u origin <run id>`) and open the pull request as a draft
   (`gh pr create --draft --head <run id>`), titled with the brief's title, its
   body linking the brief's ticket from `seeds:` — `Closes #<n>` for a GitHub
   issue, the issue key for Linear — so the tracker moves the ticket to In
   progress (in GitHub Projects, the "Pull request linked to issue" workflow
   enabled in the project). Pushing during the run is safe because the guard
   ignores what a push changes. With no remote or no `gh`, skip this step and
   tell the operator.
5. Resuming is `vloop run` again on the work branch. Resuming from another branch
   than the one that planned needs the brief path again.

## 2. When it halts

Read, in this order: the end of the log, `vloop status`, the journal of the run
and the blocked task's `notes` (`vloop task show <id>`).

| Exit | Meaning | What you do |
| --- | --- | --- |
| 0 | complete | verify (step 3) |
| 1 | preflight or a plan that is not fit | read the message, fix the cause, run again; tell the operator if it is the plan |
| 2 | blocked: tasks remain, none can run; or a **check-gap halt**: a criterion needs a check no gate may hold; no task was kept. Add the named check to `.vloop/config.toml`, commit it, re-run (P-8) | read the notes; usually a design question → the operator |
| 3 | stalled | read the notes; a gate dispute is step 2a, anything else the operator decides |
| 4 | max iterations | resumable; tell the operator, resume if they agree |
| 5 | not converging | no resume as is; report what the journal shows |
| 6 | cost ceiling | resumable with a higher ceiling; the operator sets it |
| 7 | session error | report; do not retry blindly |
| 8 | repeat blocked | report; the same block twice with nothing changed needs a human |
| 9 | a session moved git refs, or got past its fence | **do not re-run.** Compare `git branch -vv`, `git reflog` and `git show-ref` with what the log says; nothing was committed; restore the refs and tell the operator. An editor's key alone in `.git/config` means no session moved anything. A halt during plan acceptance drops that session's cost from `vloop metrics`: note it from the log. For FENCE BYPASSED or HOOK CHANGED, inspect the work tree and the named calls before anything else; do not resume until the operator decides. |

### 2a. A disputed gate

A task whose work session diagnosed its gate as one a correct implementation
cannot pass is blocked with no attempt charged. That is a plan defect, not a
work failure. You may propose the new gate, with the reason; **you replace it
only with the operator's approval**, and the replacement must keep the gate's
intent and, per P-8, never add the suite, a check or a task's test to it. A criterion
that needs a test run is a check you add to `.vloop/config.toml`:

```
vloop task verify <id> '<new command>' --reason '<why the old gate was wrong>'
vloop task reset <id>
```

Run the new gate once by hand (`vloop task gate <id>`), then resume. Record it as
an intervention, `--kind verification-finding --origin plan`: it was found before
the merge, so it is a finding, not a defect (step 4).

## 3. Verifying — never trust a clean run

A run that closes every task can still leave an untidy module file, a wrong
estimate or a renamed branch. So, every time:

1. **Refs first**: `git status -sb`, `git branch -vv`, and where the default
   branch points. The run's commits must be on the work branch, and the default
   branch must still be where it was.
2. The repository's own checks — the ones its contributor docs name — run by
   you, not quoted from the log.
3. The brief's worked example by hand, in a scratch copy, with a freshly built
   binary: every line and exit code, and the planted failures.
4. `vloop metrics <brief>`, **read critically**: the estimate against what was
   spent, the records line (a session whose record is missing is said there),
   the merged state. Quote its numbers; do not redo its arithmetic.
5. Which tests that existed before the run changed (`git diff <base> HEAD --
   <test files>`) and whether the brief required each change.
6. Permission denials and missing session records in the log — explain each.

Report to the operator what passed, what you found and what you recommend,
before closing anything.

## 4. Recording as it happens

Record each thing when it happens, not at the end: the patterns only show in the
data.

A **defect** is an escape: something found after the brief merged. Before the
merge, a finding is an intervention (`--kind verification-finding --origin <…>`).

```
vloop defect add "<summary>" --brief <name> --task <id> \
  --origin <brief|plan|work|env> --found-by <gate|review|operator|user> \
  --kind <bug|spec-gap|gate|gate-gap|regression>
```

Whose is it? The brief pinned the rule and the work broke it: `work`. The brief
was silent or ambiguous where the rules are clear: `brief`, a spec gap — the fix
belongs in the next brief's references, not only in the code. The gate could not
pass or let a defect through: `plan`. Then `vloop defect set <id> status fixed`
(and `fixed-by`) when it is fixed.

An **intervention** is anything you or the operator did around the run besides
testing:

```
vloop intervention add "<summary>" --brief <name> \
  --phase <setup|design|run|halt|verify|close|next> \
  --kind <direction|decision|context-supply|halt|verification-finding|repair|carry-forward|ceremony> \
  --automatable <yes|partly|no> --by <operator|assistant|both> \
  --trigger '<what made it necessary>' --done '<what was done>' \
  --automation '<what would automate it>'
```

`automatable` answers whether a driver could do it; be honest, because that
column is what shows what to build next.

### Decisions: propose options, then record them

Whenever you bring the operator a decision, propose up to three real options.
Three is a ceiling, not a target: if the situation offers one or two, propose one
or two, and never invent a straw option, one nobody would pick, to reach three.
Recommend one, say why, and wait: the operator decides.

After the operator decides, record the intervention as above, plus what you
proposed and what they chose:

```
  --option '<first option you proposed>' --option '<second>' \
  --recommended <which option you recommended> --why '<why you recommended it>' \
  --decided-option <the option they took> --decided '<what they decided, in their terms>' \
  --context '<the run, iteration and task; the commit or files; the triggering output, quoted briefly; what changed because of it>'
```

If the operator took an option with changes, pass `--adjusted` as well; if they
chose something you did not propose, use `--decided-other` instead of
`--decided-option`, and still `--decided`. The options are only what you
proposed **before** the operator decided: never reconstruct or add options
afterwards to make the record look better. A decision you were not asked for, or
one with a single obvious course, is recorded without options. `vloop
intervention migrate` brings older records to the current version.

## 5. Closing and merging

1. Fix what the operator agrees to fix, on the work branch, test first.
2. Read the verify findings: `vloop brief close <brief>` with no flag prints them
   (the newest run's `reports/verify.json`, or `no verify report — verify by
   hand`) and writes nothing. Read the dissents too (`second review: <n>
   dissent(s)` ends the run; `reports/<iteration>-second-verdict.json`). Judge
   each one: close records only the findings you pass it. Before stating
   findings, run each line the verify report lists as not run, and the brief's
   acceptance section.
3. Close: `vloop brief close <brief> --finding "<brief|plan|work|env>: <what you found>"`
   (repeatable; the origin is whose defect it is),
   or `--no-findings` when you found nothing — state it, do not skip it.
   `--dry-run` first shows what would be recorded. It records the findings as
   verification-finding interventions, snapshots the metrics, writes the run record, marks the brief
   consumed and commits, and prints the trailer for the merge. A plan that did
   not complete is closed with `--abandon "<reason>"`.
4. When the default branch has moved, or the pull request conflicts, bring it in
   first — a merge, never a rebase — and keep the work branch's current plan
   whole:

       git merge --no-ff --no-commit <default branch>
       git rm -rqf --ignore-unmatch -- .vloop/state/state.json .vloop/state/plan.md .vloop/state/gates
       git checkout HEAD -- .vloop/state
       git commit --no-edit

   Resolve any other conflict before the commit. Then check the outcome, not the
   flags: the first line of `vloop status` names the work branch's run id.
5. With the operator's go-ahead only: push the work branch, mark the pull request
   ready (`gh pr ready <run id>`; open it if there is none), and squash-merge the
   work branch into the default branch with a message ending in the printed
   trailer, `Vloop-Brief: <brief name>`. **Keep the work branch**: its
   per-iteration commits are the evidence of the run.
6. Check that nothing on the local default branch is missing from the remote one
   before moving it to match.

## Lessons, where they bite

- **Gates run in whatever shell the repository configures**, often a different
  one from yours. A gate that passes in your shell and fails there is a gate
  defect.
- **Try risky commits in a throwaway clone first**, after `git remote set-head
  origin <default>` in it: a clone made while on a work branch takes that branch
  as its default, and `vloop brief close` refuses.
- **Check `git diff --cached --name-only` before every commit.** A file staged
  earlier, by anyone, rides along otherwise.
- **Your scratch work stays outside the repository.** Check `git status` before
  and after anything that writes.
