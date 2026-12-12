---
name: create-brief
description: Write a vloop loop brief with the operator, interactively — find and read the project's documentation (from CLAUDE.md), explore the code the brief will touch, refine the requirements with the operator until every decision is settled, then draft the brief from the template, run an executable preflight of the environment, check it and have it reviewed once, independently. Use in an interactive session when the operator asks to write, draft, scope or revise a brief. Stops at status draft; running it is /vloop:operate's.
---

# Write a brief

You turn the operator's intent into a **loop brief**: the contract a `vloop run`
executes. The planner downstream is mechanical: it splits the brief into tasks
and hands each task the references the brief cites. It discovers nothing the
brief left out, so whatever binds a task must be in the brief.

This is interactive by nature. You survey and propose; the operator decides. You
do not write the brief until the requirements are clear, and you do not ask the
operator what you can find out yourself in the documentation or the code.

The two files next to this one are part of the skill:

- `guidelines.md`: what makes a brief good. Read it before you write.
- `templates/brief-<language>.md`: the shape, the template `vloop brief new`
  writes plus the executive summary.

## 0. What the operator hands you

- **A notes file** (a few paragraphs, often `*.brief.md`): read it. It is the
  starting intent, not settled decisions.
- **A ticket** ("GitHub issue #45", a Linear or Jira key): read it with `gh` or
  the tracker's MCP server; with neither, ask for its text. Name it in the
  brief's `seeds:`.
- **A plain request:** start from it.

## 1. Find the project's documentation

1. **Start at `CLAUDE.md`** (the root one, and any in the directories the brief
   touches). It is the entry point: the project's rules, its closed decisions,
   the documentation language, and where the rest of the documentation lives.
   Follow every pointer that bears on the request: the documentation's index
   files (`README-*.md`), the guidelines, the domain or application docs, ADRs,
   design notes, plans.
2. **If `CLAUDE.md` names no documentation**, look for it: `docs/` and its index
   files, `README.md`, ADR folders. Tell the operator what you found and ask
   whether something else binds.
3. **A document outside the repository** (a wiki, a ticket, a network drive)
   cannot bind a task: sessions cannot read it. Copy the part that binds into
   `docs/briefs/context-files/<brief id>/`, headed by its source and the date,
   and cite it; never anything sensitive, which the operator states in the
   brief instead.
4. Read `.vloop/config.toml`: `language` (the brief's language and the headings
   `vloop brief check` expects), `shell`, and every `[[check]]`, since checks
   constrain the order of the tasks.

Keep a list of what you read. It becomes the binding references, minus whatever
does not bind.

## 2. Survey what exists

- **The earlier briefs** in `docs/briefs/`: the ones this one builds on
  (`depends-on`), their run records and what they left open. A decision an
  earlier brief closed stays closed unless the operator reopens it.
- **The recorded defects and interventions** (`.vloop/defects/`,
  `.vloop/interventions/`), for anything to carry forward.
- **The code the brief will touch.** Open it. Every claim the brief will make
  about it (a path, a line range, a count, "nothing uses X") is one you checked.
  Measure real numbers; never estimate what you can count.
- **The documentation the change makes stale**: the README, guides, help text
  and messages that describe what changes. Updating each is a requirement,
  naming its file and section; one left out is found only after the run. Find
  them by searching (`grep`) the whole repository for every name the change
  touches (a command, a flag, a doctor row, a message), not only the help and
  the guide.

## 3. Refine the requirements with the operator

Start by stating back what you understood: the problem, and a one-sentence
**goal** in plain words. Then work through the open forks:

- **About five questions in all, for the whole brief** (this step and the
  review's together). Ask only what changes the contract: what gets built, a
  value a gate compares, what is out of scope, what the run may touch. Each one
  with options and your recommendation first (`AskUserQuestion` when it is
  available).
- **Facts are not forks.** What you can find in the code or the docs, you find.
- **Everything else you decide yourself**, with the sensible default, and it
  goes in your reply as "decisions to review" and in the brief's "decided here"
  section. The operator reads that list before marking the brief ready and
  reopens what they disagree with; that costs less than a question per fork.
- **Push back** when a request is two briefs, contradicts a closed decision or a
  rule in `CLAUDE.md`, or cannot be checked by a gate. Say so, with a proposal.

Iterate until you can answer each of these without guessing:

1. The goal in one sentence, and one line per item (requirement or defect).
2. For each item, the exact behaviour: values, formats, messages, exit codes,
   error cases. **Literal values stay literal** (`guidelines.md`).
3. A worked example with exact values, and the failures it must catch.
4. What is out of scope: the sibling work and the plausible additions.
5. The environment: the machine, the tools, the credentials or services the run
   needs, and what the run must never touch.
6. A task shape the configured checks survive after every task.

If one stays open, decide it or, if it changes the contract and you still have
questions left, ask; do not paper over it with vague wording. A sentence two
sessions could read two ways is a decision you have not made.

## 4. Write the brief

1. `vloop brief new <slug>` creates `docs/briefs/B<YYYYMMDD-HHMM>-<slug>.loop-brief.md`
   with the right name, frontmatter and language. Write the slug in the
   repository's convention (look at the existing briefs).
2. Fill it following `templates/brief-<language>.md` and `guidelines.md`. Fill
   the frontmatter: `description`, `seeds`, `depends-on`.
3. **The executive summary goes first**, after the header bullets: the problem,
   **the goal**, one bullet per item, what does not change. It restates the
   contract and never adds to it.
4. Pin decisions, leave mechanics open. Record every rejected option with why it
   lost, so no session reopens it.
5. Write in the language the project's documentation uses (`CLAUDE.md`,
   `language` in the config).

## 5. Run the preflight

What the run depends on in the environment is not argued about in a review: you
execute it, on the machine the run will use, before anyone reviews the brief.
Reading finds few of these faults; a command finds them in seconds. Run every
item that applies:

1. **New paths reach the commit:** `git check-ignore -v <path>` for every file
   or folder the brief makes the run create (use a sample file name inside a
   new folder). A match means `.gitignore` swallows it: change the path or
   bring the `.gitignore` change into the brief.
2. **Every check guard, both ways.** For each `[[check]]` the brief adds or
   changes, and each existing check whose script a task creates or rewrites,
   run its exact `run` command in a scratch copy of the repository, from the
   `shell` the config names (another shell can find tools this one does not):
   - with the script it calls **absent** (as on the base, before the task that
     creates it): the result must be the one the brief states, usually exit 0
     with a line saying it was skipped, because checks run on the base before
     planning;
   - with a stand-in script that **fails** (`exit 1`): the command must exit
     non-zero. A guard that swallows the failure keeps the check green forever.

   For a platform guard (skip off Windows, skip without Docker), run the side
   you are on and state which side remains unproven.
3. **Services and tools:** `docker info` if any check or gate needs Docker; the
   version of each tool the brief names (`dotnet --version`, `node -v`, ...);
   each environment variable the run needs is set (test that it is non-empty,
   never print a secret).
4. **`vloop doctor`.**

Record it in the header bullets as one line: the date, the machine's platform,
what you ran and the result. A failure is either fixed in the brief or becomes
an operator action before the run, named in the header; it is never left for a
reviewer to rediscover.

## 6. Check it

1. **Structure:** copy the brief, under the same file name, into a temporary
   directory outside `docs/briefs/` (`vloop brief check` compares the file name
   with the brief's name), set `status: ready` in the copy, and run
   `vloop brief check <copy>`. Aim for 0 problems and 0 warnings. Delete the copy.
2. **Your own read:** every sentence, asking "could two sessions read this two
   ways?"; every number and value against the worked example; every task
   against the checks.
3. **One independent review:** run `vloop brief review <brief>`, which runs
   `/vloop:review-brief` on the brief in a fresh session on the configured agent
   (`agent.review-brief`) that has none of your context, and prints the verdict
   and findings. It does not redo the preflight. Fix the `FIX` findings
   yourself. Bring the operator only the `ASK` findings that change the
   contract, within what is left of the five questions; decide the rest and add
   them to "decided here".
4. **No second round.** Re-review only after a structural change: an item added
   or removed, the task shape or its order changed, a gate replaced, the scope
   moved. Wording, values pinned more precisely and fixes to `FIX` findings are
   not structural. A re-review covers only what changed.

Record the review in the header bullets: the verdict, the number of findings,
the number of questions the operator answered, and the date.

## 7. Hand over

Leave the brief at `status: draft` and stop. Report to the operator:

- the goal and the items, as in the executive summary;
- the decisions you took yourself, one line each;
- the preflight's result, and the operator actions it produced;
- the review's verdict and what changed because of it;
- anything still open.

Marking it `ready`, running, verifying and closing it are the operator's, with
`/vloop:operate`. Commit only when the operator asks, on the current branch;
never push or merge without the operator's go-ahead.
