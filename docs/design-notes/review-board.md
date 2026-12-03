---
name: review-board
description: Design of the review board — an operator and an agent review a finished piece of work point by point (highlights, a walkthrough, or documentation against code), the agreements are kept in .vloop/reviews/, and the board opens as a claude.ai artifact with Claude or as a local page with any other agent. Covers two briefs. Read before writing either.
kind: design-note
status: draft
created: 2026-12-03
---
# The review board

Approved by the operator on 2026-12-03, with the recommendations under
[Also decided](#also-decided). The two briefs still need their rows in the roadmap.

## Why

vloop's reviews ask whether the work meets the brief. They don't help the
operator **understand** what was built, and they don't ask what the brief never
asked (issue #150).

Two practices, tried in private repositories that use vloop, cover that gap:

- **A review board.** An agent gathers numbered points about finished work, the
  operator discusses them one at a time in the chat, and the board keeps what was
  agreed. A project-local skill does this today; it is the prototype for this note.
- **A documentation review.** The operator asks an agent to "verify the current
  documentation against the code", reads the result and asks questions.

What they have shown so far:

| Evidence | What it says |
| --- | --- |
| Six closed boards: 195 points, 123 with an agreement | The discussion produces decisions, not only reading |
| Three boards had points flagged "Worth a look": 31, all of which ended in an agreement | The flag is a good agenda |
| One of the six closed with 13 agreements and no destination for any | A rule that lives only in a skill gets skipped |
| After one documentation brief, the verify session found nothing; the operator's read then found a wrong source, a missing explanation, a wrong process description and a real gap in the code | Verify is not a substitute for this review |

This is a small sample from one operator. It supports building the tool, not
making it a required step.

## Decisions

Settled with the operator in the discussion before this note:

1. **The record in the repository is what lasts.** The page is a view of it.
2. **One page, two ways to open it**: a claude.ai artifact with Claude, which also
   works on a phone; a local page with Copilot or any other agent.
3. **Two briefs**: the review itself first, the local page second.
4. **Three modes**: `highlights`, `walkthrough` and `docs`.

Proposed in this note and approved with it:

5. **The names are `/vloop:review-board` and `vloop board`.** `review` already
   means the session that judges a task, and `/vloop:review` is its skill. (The
   discussion used `vloop review open`; this replaces it.)
6. **It is an operator's tool, not a driver session.** `vloop run` never starts
   it, and no run or close requires it.
7. **The verify session stays as it is.**
8. **The setting that keeps content off claude.ai ships in the first brief**, not
   the second. Until the local page exists, those repositories review in chat.

## How a review goes

1. **Start.** `/vloop:review-board <mode> <scope>`. The agent gathers the points,
   checking each one against the code, the records or a command's output.
2. **Open.** vloop writes the record and the agent opens the board. The agent says
   how many points there are and which are worth a look.
3. **Discuss.** The operator picks the points in the chat ("let's see 2.3"). The
   agent re-reads the code, presents the point and recommends something. Only the
   agreement is written to the board.
4. **Tick.** The operator closes points in the chat or ticks them on the page.
   The agent never closes a flagged point that was not discussed, unless the
   operator names it.
5. **Pause and resume** at any time, also from another session.
6. **Close.** Every agreement gets a destination, and vloop refuses to close the
   board until it has one.

The repository does not change during the review. An agreed change becomes a point
in the board's last section, written so that a brief can be made from it. Nothing
is committed, pushed or filed without the operator's go-ahead.

### The three modes

| Mode | Scope | Points |
| --- | --- | --- |
| `highlights` | this session's work, a brief, a pull request or a run | what could not be verified, findings, decisions taken for the operator, what is pending |
| `walkthrough` | an explicit range or pull request | one per meaningful change, with `path:line`; generated files grouped |
| `docs` | files or an area of the documentation | one per statement or group of statements that needs a look; the rest summarised in one point per document |

A brief is never required: a board can review work that vloop did not build.

### `docs` mode

The prompt that worked was plain, and this mode stays close to it:

1. **A fresh check.** An agent that did not write the documents verifies them
   against the code: a subagent where there is one, otherwise a new session. It
   reports what is wrong, with evidence on both sides, and what is missing.
2. **The walk.** The operator and the agent go through the flagged points. For
   each thing described, three questions find the omissions: **where is it set,
   who checks it, and what happens when it goes away?**
3. **An outcome per flagged point**: the document is wrong (`doc-wrong`), the code
   is wrong (`code-wrong`), the document describes work still to come (`pending`),
   or something is not explained (`missing`).

The agent does not assume the code is right. Which side is wrong is the
operator's decision.

### Where it fits in `/vloop:operate`

After verifying (step 3) and before closing (step 5), as an option the agent offers
when the change is large or the operator did not follow it closely.

- **Before the merge** is the default: fixes go on the work branch, and what the
  review found goes to `vloop brief close --finding`, with its origin.
- **After the merge** also works: the agreed changes become the next brief, and a
  defect that escaped is recorded with `vloop defect add`.

## The record

`.vloop/reviews/RB<YYYYMMDD-HHMM>-<suffix>.json`, schema `review/v1`. The suffix
comes from what is reviewed (`b48-i190`, `pr124`, `session`), never from free text.

vloop takes the prototype's schema as its `review/v1`, so the boards that already
exist stay valid. It changes in these ways:

| Field | Change | Why |
| --- | --- | --- |
| `mode` | adds `docs` | the third mode |
| `subjects[].kind` | adds `docs`, with a path | what a `docs` board reviews |
| `artifact` | optional | a local or chat board has none |
| `live` | new, optional: `artifact` or `repo` | which copy is being edited (below); without it, `artifact` if there is an artifact URL, else `repo` |
| `items[].outcome` | new, optional: the four outcomes above | `docs` mode |
| `labels` | no longer written | the page's fixed text comes with vloop, in `en` and `es` (C-4) |
| unknown keys | allowed | C-3 |

A made-up point, as it looks when the board closes:

```json
{
  "id": "2-3", "section": "s2", "n": 3,
  "title": "Expired links answer 404, and the guide says 410",
  "detail": "`internal/links/resolve.go:48` returns 404 …\n\nWorth a look: …",
  "attention": true,
  "outcome": "code-wrong",
  "agreement": "410 is right: a client can tell an expired link from a wrong one. …",
  "agreement-at": "2026-12-03T10:42:00Z",
  "resolved": true, "resolved-at": "2026-12-03T10:43:10Z",
  "destination": { "kind": "branch", "ref": "fix/expired-links" }
}
```

### One live copy at a time

Two copies that can both be edited would need merging. Each board therefore has
one live copy, named by `live`:

| `live` | The live copy | The operator's ticks | The agent's agreements | The record |
| --- | --- | --- | --- | --- |
| `artifact` | the artifact's database | written there, from any device | written there | updated from a fresh read: at the start, on pause and on close |
| `repo` | the record itself | written by vloop, from the local page | written by `vloop board set` | always current |

A board moves from one to the other by saving it and changing `live`. This is how
someone without access to the private artifact continues a board: from the
committed record, with any agent.

**vloop cannot read an artifact.** It validates what the agent hands it, not
whether that is the latest. To keep old ticks from being closed over, closing an
artifact board takes the freshly read content in the same command, and the skill
reads the database immediately before.

## The commands

| Command | Does | Brief |
| --- | --- | --- |
| `vloop board new <file>` | takes the gathered points, assigns the id and dates, validates, writes the record | 1 |
| `vloop board list` | every board: status, points, open, flagged and still open | 1 |
| `vloop board show <id>` | the board for reading; `--json` for an agent | 1 |
| `vloop board set <id> <file>` | adds points to a `repo` board or changes them; only the fields given | 1 |
| `vloop board save <id> <file>` | replaces the record of an `artifact` board with what its database holds; `--pause` | 1 |
| `vloop board check [<id>]` | the schema and the closing rules, changing nothing | 1 |
| `vloop board close <id> [<file>]` | applies the closing rules and closes; `--dry-run` | 1 |
| `vloop board open <id>` | serves the page on this machine and opens the browser | 2 |

**Closing rules.** `close` refuses, and names every point at fault, when:

- a point with an agreement has no destination;
- a point in the changes section has no destination;
- a flagged point has neither an agreement nor a tick.

A destination is `branch`, `brief`, `adr`, `design-note`, `issue` or `none`. It carries a
reference, except `none`, and `brief` while its file does not exist yet.

**Other refusals.** `save` refuses content that loses a point or an agreement the
record has. Nothing changes a closed board. Every command that writes refuses
while a run or a brief review holds the working tree's lock, because the driver
commits everything it finds (R-1).

**An uncommitted board stops the next `vloop run`**, like any other untracked file
(R-4). That stays: a tolerated board would be swept into a run's commit. The skill
says where to commit it: on the branch under review, or with the follow-up brief.

## The page

The prototype's page is one HTML file of about 320 lines with no build step. vloop
keeps one file, `assets/board.html` in the skill's folder. The skill publishes it,
and the binary serves the same file, since the plugin is already embedded.

Only one part depends on where it runs, a small data layer with three operations:

| Operation | Artifact | Local page |
| --- | --- | --- |
| be told of changes | the database's live updates | server-sent events |
| tick or untick a point | a write to the database | a request to vloop |
| may I write? | the viewer's access level | yes, unless the board is closed or a run holds the lock |

The first brief separates this layer although it has one implementation, so the
second adds one without touching the rest. It also makes two small changes: a
closed board can't be ticked, and the page uses the system's fonts, so that a local
board makes no request to the internet.

## Which view opens

1. **Artifact**, when the agent has artifacts with a database and the repository
   allows it.
2. **Local page**, otherwise, from the second brief on.
3. **Chat only**, when there is no browser, or until the second brief ships. The
   points and agreements are the same, through `vloop board show` and `set`.

The operator can always ask for another one.

**`board.artifact`** (default `true`) decides whether the repository allows
artifacts. With `false`, review content is never published to claude.ai. Like
`platforms` and `shell` (C-5), it is set in the shared file only, because it states
the repository's rule and not one person's preference. It instructs the skill, and
`vloop board` refuses a board with `live: artifact`; it cannot stop an agent from
publishing a page by other means.

### What this means for each agent

| | Claude Code | Copilot CLI, or another agent |
| --- | --- | --- |
| After brief 1 | artifact, at the desk or on the go | chat, with the same record |
| After brief 2 | the same, or the local page | local page |
| On a phone | yes; the chat also needs a session reachable from the phone | no |

### The local server (brief 2)

`vloop board open` runs until it is stopped. It must be safe for content a client
may not want seen:

- It listens on the loopback address only, on a free port.
- The address it opens carries a random token, and every request needs it.
- It checks the `Host` header, and `Origin` on writes, so another website open in
  the same browser can't reach it.
- It accepts one kind of write: ticking or unticking a point.
- The page's content policy blocks every outside request.
- Writes take a lock, read the record, change one point and replace the file
  whole, so a tick and an agreement written at the same time are both kept.

It uses Go's standard library, with no new dependency. It watches the record by
checking it about once a second.

### Copilot canvases: not now

The GitHub Copilot app has canvases: interactive side panels that a plugin can
ship. They are the closest thing to an artifact there. As of 2026-12-03 the SDK
bundled with Copilot CLI 1.0.117 marks the API experimental, extensions need the
experimental mode in the CLI, and nothing found says a canvas opens from a plain
terminal. Nothing was tried. A canvas could later wrap the local page.

Sources: [working with canvas extensions](https://docs.github.com/en/copilot/how-tos/github-copilot-app/working-with-canvas-extensions),
[the learning hub's page](https://awesome-copilot.github.com/learning-hub/working-with-canvas-extensions/).

## The two briefs

### Brief 1: the review and its record

**Owns**

- `review/v1` embedded, and `vloop board new`, `list`, `show`, `set`, `save`,
  `check` and `close`;
- `/vloop:review-board` with its three modes, the artifact view and the chat view,
  and a word ceiling of its own;
- the page, with its data layer separated and its labels in both languages;
- `board.artifact`;
- the optional step in `/vloop:operate`;
- protection: every session's fence denies writing `.vloop/reviews/` and the `board`
  commands that write, and the driver restores the folder if a session changes it;
- the domain (below), the guide, and `.vloop/README.md`'s list of folders.

**Done when**

- a board goes from `new` to `close` with commands alone, and each closing rule
  has a planted failure that `close` names;
- boards in the prototype's format are readable and valid, and `check` reports one
  that closed without destinations;
- eval cases show the skill flagging planted faults in `docs` mode, including an
  omission, and not editing the repository;
- the operator completes one real review with Claude, partly from a phone, and one
  in chat with Copilot.

### Brief 2: the local page

**Owns** `vloop board open`, its server and safeguards, the page's second data
layer, the skill's choice of view, moving a board between the two, and the guide.

**Done when**

- a tick on the page and an agreement from `vloop board set`, written at the same
  time, are both in the record;
- each request a safeguard must refuse is refused, in a test;
- the operator completes one real review with Copilot on the local page, and
  continues on it a board that was started as an artifact.

**Depends on** brief 1.

### Out of scope for both

Copilot canvases; opening the local page from another device; several people
editing one board at once; creating the brief or the issues automatically; the
what-if session of #150, whose gaps could later seed a board; a driver session for
the documentation check, until there are numbers to justify its cost.

## What changes in the domain

- **A new aggregate, Board**, in the measurement context next to interventions. It
  refers to briefs by name; nothing refers back to it.
- **Glossary**: *board*, *point*, *agreement*, *destination*, *worth a look*.
- **Identifier**: `RB<YYYYMMDD-HHMM>-<suffix>`.
- **Invariants**, in a series of their own, for brief 1 to word:
  - the record is the lasting one, and a board has one live copy;
  - a closed board has a destination for every agreement and does not change;
  - a board never changes a brief, a plan, a task or a verdict;
  - sessions started by vloop neither read nor write boards as part of their work.

## Also decided

Questions this note raised; the operator took the recommendation on each.

1. **How are findings from a board counted?** Today an intervention can't say which
   review found it, so the question "is this worth the time?" has no data.
   *Decided:* an optional `board` field on interventions (`RB…#2.3`), and
   `--board` on `vloop intervention add`. It adds to `intervention/v2` without
   breaking it. The alternative is to count from the boards alone, which misses
   whose defect each finding was.
2. **Should `vloop brief close` mention an open board of that brief?**
   *Decided:* yes, as a warning that does not refuse, because the review is
   optional and may finish after the merge.
3. **Should the record be committed in full?** It holds the reasoning behind each
   agreement, which is its value, and in a public repository everyone can read it.
   *Decided:* yes, in full, with the skill saying so before the first commit in
   a public repository.
4. **What happens to the project-local prototypes?** *Decided:* remove each one
   when its repository upgrades to the release with brief 1, as was done with the
   brief skills (B28).
