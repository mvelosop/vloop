---
name: operate
description: The operator's playbook — from a ready brief, check the repository, run it with vloop on a work branch, handle halts, verify the result independently, record defects and interventions, close the brief and merge. Use in an interactive session when asked to run, resume, verify, close or merge a brief, or what to do about a halt or a finding. Writing briefs is /vloop:create-brief's.
---

# Operating the loop

You are the operator's hands in an interactive session, not a loop session: you
drive a whole brief and may commit on the work branch. **Merging, pushing,
opening pull requests, resolving a gate dispute and anything else outward-facing
wait for the operator's explicit go-ahead, every time.** An earlier yes does not
carry to the next one. The go-ahead to run a brief also covers pushing its work
branch and opening its draft pull request at the start of the run, and nothing
else.

You start from a `ready` brief, or mark a reviewed `draft` ready on the
operator's word. You never write one: when a run or a verification raises a
question the brief does not answer, find the rule that applies (defects,
interventions and earlier run records may hold it) and bring the operator a
proposal. A design decision is theirs, even when you could guess.

Before marking a brief ready, measure each text it pins verbatim into a file
with a size limit, such as a skill's word ceiling: paste the text into a copy of
that file and run the limit's test. A text over the limit is the brief's to fix,
by shortening it or raising the limit, before the run.

## 1. Before the run

1. `vloop doctor`: fix what it reports, or tell the operator, first.
2. Create the work branch **before anything else**: `git switch -c <run id>`,
   named for the brief (its file name minus `.loop-brief`), and commit the brief
   there. A plan commit made on the default branch is a defect.
3. `vloop run <brief>` on that branch. It can outlast your background tasks, so
   start it **detached** (`nohup`; `caffeinate -i` keeps a Mac awake), log
   outside the repository, and **watch it by its process id**, never a
   `pgrep -f` pattern, which can match your watcher and hide a halt.
   `--plan-only` first when the operator wants to see the task split. **Ask the
   operator to close any editor open on the repository**: a key it writes into
   `.git/config` halts the run with exit 9. VS Code's
   `branch.*.vscode-merge-base` and `branch.*.github-pr-*` keys are the
   exception: the guard ignores them.
4. As soon as `vloop status` shows `<run id> — planning`, push the work branch
   (`git push -u origin <run id>`) and open the pull request as a draft
   (`gh pr create --draft --head <run id>`), titled with the brief's title, its
   body linking the brief's ticket from `seeds:` — `Closes #<n>` for a GitHub
   issue, the issue key for Linear — so the tracker moves the ticket to In
   progress (in GitHub Projects, the "Pull request linked to issue" workflow
   enabled in the project). Pushing mid-run is safe: the guard ignores what a
   push changes. With no remote or no `gh`, skip this step and tell the
   operator.
5. Resuming is `vloop run` again on the work branch. Resuming from another branch
   than the one that planned needs the brief path again.

## 2. When it halts

Read, in order: the log's end, `vloop status`, the run's journal and the blocked
task's `notes` (`vloop task show <id>`).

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
| 9 | a session moved git refs, or got past its fence | **do not re-run.** Compare `git branch -vv`, `git reflog` and `git show-ref` with the log; the halt committed nothing; restore the refs and tell the operator. An editor's key alone in `.git/config` means no session moved anything. A halt during plan acceptance drops that session's cost from `vloop metrics`: note it from the log. For FENCE BYPASSED or HOOK CHANGED, first inspect the work tree and the named calls; the operator decides on resuming. |
| 10 | a task is `awaiting-operator`: a dispute the gate review escalated, or a request the review concurred with | step 2a; answer with `vloop task resume <id>` |

### 2a. A disputed gate, or a request

Exit 10: read each awaiting task's `escalation` and notes. Answer with
`vloop task resume <id> --note '<what you did or decided>'`, or `--decline` when
the answer is no; it returns the task to pending and records an intervention.
Do the requested action first.

The gate review also replaces gates without you: such an entry in `gate_history`
has `by: loop`. Read it at verify (step 3); a weakened gate is a finding.

A task whose work session found its gate impassable for a correct
implementation is blocked with no attempt charged: a plan defect. Propose a new
gate, with the reason; **replace it only with the operator's approval**. It keeps
the old gate's intent and, per P-8, never adds the suite, a check or a task's
test; a criterion needing a test run is a check in `.vloop/config.toml`.

```
vloop task verify <id> '<new command>' --reason '<why the old gate was wrong>'
vloop task reset <id>
```

Then run `vloop task validate`: the commands that change a plan check only its
structure, not a gate's shape. Run the new gate by hand (`vloop task gate <id>`)
before resuming, and do both after amending a sentence the brief pins together
with the gates that check it. Record an
intervention, `--kind verification-finding --origin plan` (step 4).

## 3. Verifying — never trust a clean run

A complete run can still be wrong. Every time:

1. **Refs first**: `git status -sb`, `git branch -vv`, and where the default
   branch points. The run's commits are on the work branch; the default branch
   has not moved.
2. The repository's own checks — the ones its contributor docs name — run by
   you, not quoted from the log.
3. The brief's worked example by hand, in a scratch copy, with a freshly built
   binary: every line and exit code, and the planted failures.
4. `vloop metrics <brief>`, **read critically**: estimate against spend, the
   records line (it names missing session records), the merged state. Quote its
   numbers; do not redo its arithmetic.
5. Which tests that existed before the run changed (`git diff <base> HEAD --
   <test files>`) and whether the brief required each change.
6. Permission denials and missing session records in the log — explain each.

Before closing anything, report what passed, what you found and what you
recommend.

## 4. Recording as it happens

Record each thing when it happens, not at the end. When a finding breaks a rule
the project's domain documents number, cite the invariant by its ID in what you
report and record; when they are silent, propose the rule to the operator.

A **defect** is an escape, found after the brief merged. Before that, a finding
is an intervention (`--kind verification-finding --origin <…>`).

```
vloop defect add "<summary>" --brief <name> --task <id> \
  --origin <brief|plan|work|env> --found-by <gate|review|operator|user> \
  --kind <bug|spec-gap|gate|gate-gap|regression>
```

Whose is it? The work broke a rule the brief pinned: `work`. The brief was
silent or ambiguous where the rules are clear: `brief`, a spec gap, whose fix also
belongs in the next brief's references. The gate could not pass or let a defect
through: `plan`. Then `vloop defect set <id> status fixed`
(and `fixed-by`) when it is fixed.

An **intervention** is anything done around the run besides testing:

```
vloop intervention add "<summary>" --brief <name> \
  --phase <setup|design|run|halt|verify|close|next> \
  --kind <direction|decision|context-supply|halt|verification-finding|repair|carry-forward|ceremony> \
  --automatable <yes|partly|no> --by <operator|assistant|both> \
  --trigger '<what made it necessary>' --done '<what was done>' \
  --automation '<what would automate it>'
```

With `--kind verification-finding`, add `--origin <brief|plan|work|env>`; vloop
refuses `--origin` with any other kind.

`automatable` answers whether a driver could do it; be honest: it shows what to
build next.

### Decisions: propose options, then record them

Whenever you bring the operator a decision, propose up to three real options,
never a straw one to reach three. Recommend one, say why, and wait.

Once decided, record the intervention as above, plus:

```
  --option '<first option you proposed>' --option '<second>' \
  --recommended <n> --why '<why you recommended it>' \
  --decided-option <n> --decided '<what they decided, in their terms>' \
  --context '<run, iteration, task; commit or files; triggering output, briefly; what changed>'
```

`<n>` is the option's number, in the order of the `--option`s, from 1. For an
option taken with changes, add `--adjusted`; for something you did not
propose, use `--decided-other` instead of `--decided-option`, still with
`--decided`. Record only options you proposed **before** the decision, never
ones added afterwards. A decision you were not asked for, or with one obvious
course, has no options. `vloop
intervention migrate` brings older records to the current version.

## 5. Closing and merging

1. Fix what the operator agrees to, on the work branch, test first.
2. Read the verify findings: `vloop brief close <brief>` with no flag prints
   them (the newest run's `reports/verify.json`, or
   `no verify report — verify by hand`), writing nothing. Read the dissents too
   (`second review: <n> dissent(s)` ends the run;
   `reports/<iteration>-second-verdict.json`). Judge each: close records only
   the findings you pass. First run each line the verify report lists as not
   run, and the brief's acceptance section.
3. Close:
   `vloop brief close <brief> --finding "<brief|plan|work|env>: <what you found>"`
   (repeatable; the origin is whose defect it is), or `--no-findings` when you
   found nothing. `--dry-run` shows what would be recorded. Close records the
   findings as interventions, snapshots the metrics, writes the run record,
   marks the brief consumed, commits, and prints the merge trailer. An
   incomplete plan is closed with `--abandon "<reason>"`.
4. When the default branch has moved, or the pull request conflicts, bring it in
   first — a merge, never a rebase — and keep the work branch's current plan
   whole:

       git merge --no-ff --no-commit <default branch>
       git rm -rqf --ignore-unmatch -- .vloop/state/state.json .vloop/state/plan.md .vloop/state/gates
       git checkout HEAD -- .vloop/state
       git commit --no-edit

   Resolve any other conflict before the commit. Then check the outcome, not the
   flags: the first line of `vloop status` names the work branch's run id.
5. With the operator's go-ahead only: push the work branch, mark the pull
   request ready (`gh pr ready <run id>`; open it if there is none), and
   squash-merge the work branch into the default branch with a message ending in
   the printed trailer, `Vloop-Brief: <brief name>`. Put it in the same paragraph
   as any other trailer (`Co-Authored-By:`…), with no blank line between: git
   reads only the last paragraph as trailers. Check it after the merge with
   `git log -1 --format='%(trailers:key=Vloop-Brief,valueonly)'`. **Keep the work
   branch**: its commits are the run's evidence.
6. Before moving the local default branch to match the remote one, check that
   nothing on it is missing there.

## Lessons, where they bite

- **Gates run in the repository's configured shell**, often not yours. A gate
  that passes only in yours is defective.
- **A gate in `sh` on macOS runs BSD tools:** no empty alternative in `grep -E`,
  no `sed -i` without a suffix, no `\+` or `\|` in a basic regex, no `date -d`.
  A gate that uses one is a gate defect.
- **Try risky commits in a throwaway clone first**, after `git remote set-head
  origin <default>` in it: a clone made on a work branch takes it as default, and
  `vloop brief close` refuses.
- **Check `git diff --cached --name-only` before every commit**, or an earlier
  staged file rides along.
- **Scratch work stays outside the repository.** Check `git status` around
  anything that writes.
