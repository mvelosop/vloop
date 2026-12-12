# Pinning vloop's plugin against agents that keep plugins per user

*Written 2026-12-11, after B53–B57, for a morning discussion with the
operator. A proposal, not a decision: nothing here binds a brief until the
operator agrees it.*

## The worry

Four briefs in a row (B44's pin, B53's re-registration, B54's three levels,
B57's restore after each session) went into keeping Claude's idea of the vloop
marketplace in line with what vloop expects. Each one was reasonable; together
they look like a never-ending struggle against a different design philosophy.

## The two philosophies

- **Claude Code and Copilot CLI: plugins are ambient and per user.** A
  marketplace is added once per user and follows the user into every
  repository. A plugin tracks a ref that moves (`stable`). The project's
  `.claude/settings.json` says what the team uses and offers to add it; it
  does not decide the version once the user has the marketplace. Claude checks
  its registration against the user (or managed) settings only (B54).
- **vloop: per repository and pinned.** What runs is what the repository and
  the binary agree on, repeatably. The rules sit in the repository; nothing
  durable lives in `~/.claude` (CLAUDE.md rule 1).

## Where they meet, and where they do not

- **Loop sessions: no conflict.** Every session vloop starts gets
  `--plugin-dir` with the plugin embedded in the binary, and
  `--setting-sources project`. The marketplace, the user pin and the
  registration play no part in a run. A released binary always runs its own
  skills.
- **The operator's interactive session: the only meeting point.** `/vloop:*`
  in an interactive Claude comes from the marketplace, so its version depends
  on Claude's user-level registration. Every brief listed above was about this
  one point.
- **#116220 is a bug, not philosophy.** A `--setting-sources project` session
  re-registering the marketplace at the project's ref is Claude ignoring its
  own user level, labelled `bug` and `has repro`. B57 undoes it; a fix in
  Claude makes B57 a no-op.

## The proposal

**Give the operator's own sessions the loop's approach: the plugin comes from
the binary.**

- Start interactive Claude as `claude --plugin-dir "$(vloop plugin path)"`
  (Copilot: `copilot --plugin-dir "$(vloop plugin path)"`), through a shell
  alias or function. The skills then always match the installed binary;
  `vloop self-update` moves both together, and the marketplace, the pin and
  the registration stop mattering for this machine.
- The marketplace stays as the distribution channel: how someone else
  discovers and installs vloop, and how a team declares it.
- **A line for future briefs:** vloop owns what it must pin (the sessions, the
  binary, the embedded plugin); it shows what it does not own (doctor's rows);
  it does not repair other tools' user-level state, beyond cheap undo steps
  such as B57.

## What changes if the operator agrees

- The guides (README, concepts, the CLAUDE.md block `vloop init` writes) offer
  `--plugin-dir` as the first way to load the plugin for the operator, the
  marketplace as the way for a team or a newcomer. Which is first for whom is
  to be decided.
- Possibly a `vloop claude` / `vloop copilot` launcher, or `vloop doctor`
  noticing that the session runs with `--plugin-dir` and passing the
  marketplace rows as not applicable. To be weighed against "a shell alias is
  enough".
- No more briefs that reconcile Claude's or Copilot's user-level state; B57 is
  the last. B53's re-registration in `self-update` stays for marketplace users.

## Open questions for the morning

1. Is `--plugin-dir` acceptable for everyday interactive use (one more thing to
   type or alias; does `/plugin` show it; do Claude's plugin updates prompt
   anything)? Try it for a few days first?
2. For a team: should `vloop init` still declare the marketplace in
   `.claude/settings.json`, or recommend the binary route to everyone using
   vloop?
3. A launcher command, a documented alias, or nothing?
4. What does doctor say when no marketplace is used at all?
5. Should the repository's declaration in `.claude/settings.json` name the
   exact version it was upgraded to, instead of `stable`? Today `vloop init`
   and `vloop upgrade` always write `ref: stable`. There is no `rc` ref to
   declare: the `rc` channel is per machine (a machine is on `rc` while its
   vloop is a candidate), and candidates exist only as tags.
   - **The exact tag** (`ref: v0.15.0-rc.12`), rewritten by `vloop upgrade` the
     way it rewrites the version line in `CLAUDE.md`. The declaration then
     equals the user pin `vloop self-update` writes, so #116220's rewrite to
     the project's ref writes the same value and moves nothing. It fits vloop's
     per-repository pinning. The cost: whoever clones the repository is offered
     that exact version, candidate or not. That is right for vloop's own
     repository; for others, choose between always the exact tag and the
     exact tag only while the installed vloop is a candidate (`stable`
     otherwise).
   - **An `rc` branch** that `tools/release publish` moves on each candidate.
     Simpler to declare, but `rc` is still not the pin's string, so the bug
     still moves the registration and doctor still sees the difference. Little
     gained.
   - Recommendation: the exact tag, at least in this repository. B57's restore
     stays as the backstop for repositories that keep `stable`.

## Alternatives considered

- **Keep repairing** the registration after each anomaly: an endless series of
  briefs, each tied to the agent's current behaviour.
- **Drop `--setting-sources project`** in loop sessions: removes the bug's
  trigger, but gives up the sessions' repeatability (user settings and hooks
  would leak into runs).
- **Do nothing:** doctor already reports an ignored marketplace, with its fix;
  the cost is a hand fix after every run until Claude fixes #116220.
