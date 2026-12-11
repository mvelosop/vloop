# Command reference

This page is generated from vloop's command tree. Do not edit it: run
`go generate ./...` to regenerate it. A test fails when it is out of date.

## Global flags

These work on every command.

- `-C, --dir path`: act as if started in path
- `--json`: machine-readable output on stdout
- `--no-color`: disable colour (also: non-empty NO_COLOR)
- `-q, --quiet`: print less
- `-v, --verbose`: print more

## vloop brief

Write, check, list and close loop briefs

```
vloop brief
```

## vloop brief check

Check that briefs are fit to plan

```
vloop brief check <path>...
```

## vloop brief close

Record findings, snapshot the metrics, write the run record, mark the brief consumed and commit

```
vloop brief close <brief> [flags]
```

- `--abandon string`: close a brief whose plan did not complete, as abandoned, with the reason
- `--dry-run`: print what a close would record, write and commit, and write nothing
- `--finding stringArray`: "<brief|plan|work|env>: <summary>": a defect you found in the run and whose it is, recorded as a verification-finding intervention (repeatable)
- `--no-findings`: state that you found nothing

## vloop brief list

List briefs in dependency order

```
vloop brief list
```

## vloop brief new

Write a draft brief from the template

```
vloop brief new <slug> [flags]
```

- `--dry-run`: print the path and write nothing

## vloop brief review

Review a brief in a fresh session and print the verdict

```
vloop brief review <path>
```

## vloop config

Read and write repo-local configuration

```
vloop config
```

## vloop config get

Show the resolved value of a key

```
vloop config get <key>
```

## vloop config list

List every key with its value and source

```
vloop config list
```

## vloop config path

Show the config file path, relative to the repo root

```
vloop config path [flags]
```

- `--local`: show the local file's path instead

## vloop config set

Set any key config list shows, in .vloop/config.toml or with --local in .vloop/config.local.toml (not platforms nor shell; '' removes it)

```
vloop config set [<key> <value>] [flags]
```

- `--agent string`: agent for every kind named by --kinds
- `--effort string`: effort for every kind named by --kinds
- `--kinds string`: set agent, model and effort for a comma-separated list of session kinds
- `--local`: write .vloop/config.local.toml, this machine's overrides, instead of the shared file
- `--model string`: model for every kind named by --kinds

## vloop defect

Record, list and update defects the loop cannot see

```
vloop defect
```

## vloop defect add

Record a defect as .vloop/defects/D<stamp>-<slug>.md and print its path

```
vloop defect add "<summary>" [flags]
```

- `--blame file:line`: attribute to the brief that wrote file:line when --brief is absent
- `--brief string`: the loop brief that introduced it
- `--case string`: the failing test written first
- `--found-by string`: who caught it: gate, review, operator, user
- `--kind string`: kind: bug, spec-gap, gate, gate-gap, regression (default bug)
- `--origin string`: where it came from: brief, plan, work, env (default work)
- `--severity string`: severity: low, medium, high, critical (default medium)
- `--task string`: the task in that brief's plan

## vloop defect list

List the recorded defects, or with --matrix the origin × catcher counts

```
vloop defect list [flags]
```

- `--brief string`: only defects of this loop brief
- `--matrix`: print origin × catcher counts, derived defects included

## vloop defect set

Set one field of a defect: status, fixed-by, case, severity, origin, kind, task

```
vloop defect set <id> <field> <value>
```

## vloop doctor

Check that the repository, the toolchain and the plugin are ready for a run

```
vloop doctor
```

## vloop fence

Judge a tool call against a session phase's fence

```
vloop fence
```

## vloop fence check

Judge one tool call the way the Copilot hook does, without running anything.
A shell tool's command string is split at ; && || | & and newlines outside
quotes, looked through env, command, exec, nohup, time, nice, timeout, stdbuf,
xargs, sh -c, pwsh and powershell -Command, and cmd /c, read through if, while, until, for, !, { } and subshells, and matched against the phase's fence (review, work, verify, gate-review, plan or review-brief) Bash deny rules and the
Copilot adapter's deny list. A word the shell expands ($, a glob, a brace expansion) matches as any text. A file tool's path, and a skill's name, are given
with --path. In a powershell call, pwsh's eval-like commands and script blocks are refused. Exits 0 and prints allow, or exits 1 and prints deny: <reason>;
bad arguments exit 2.

```
vloop fence check --phase <review|second-review|work|verify|gate-review|plan|review-brief> --root <dir> --tool <name> [--path <p>] ["<command>"] [flags]
```

- `--path string`: the file path a file tool names, or the skill's name
- `--phase string`: the session phase: review, second-review, work, verify, gate-review, plan or review-brief
- `--root string`: the repository root relative paths resolve against
- `--tool string`: the tool's name, as Copilot spells it

## vloop fence hook

Answer one Copilot preToolUse payload from stdin with an allow or deny line

```
vloop fence hook --phase <review|second-review|work|verify|gate-review|plan|review-brief> --root <dir> [flags]
```

- `--phase string`: the session phase: review, second-review, work, verify, gate-review, plan or review-brief
- `--root string`: the repository root relative paths resolve against

## vloop init

Set a repository up for vloop

```
vloop init [flags]
```

- `--dry-run`: print what would be written and write nothing
- `--language string`: language of briefs and guidance: en or es (default en)
- `--stacks string`: metrics.stacks to write, instead of the detected ones

## vloop intervention

Record, list and update operator interventions

```
vloop intervention
```

## vloop intervention add

Record an intervention as .vloop/interventions/I<stamp>-<slug>.md and print its path

```
vloop intervention add "<summary>" [flags]
```

- `--adjusted`: the decided option was adjusted
- `--automatable string`: could a driver do it: yes, partly, no
- `--automation string`: what would automate it
- `--brief string`: the loop brief it belongs to (none: series-level)
- `--by string`: who did it: operator, assistant, both
- `--context string`: the situation, and the ids it refers to
- `--decided string`: what was decided
- `--decided-option int`: the option decided, 1 to the number of options (default 0)
- `--decided-other`: something other than the options was decided
- `--done string`: what was done
- `--kind string`: kind: direction, decision, context-supply, halt, verification-finding, repair, carry-forward, ceremony
- `--option stringArray`: an option put to the operator (repeatable, at most three)
- `--origin string`: whose defect a verification-finding is: brief, plan, work, env
- `--phase string`: lifecycle phase: setup, design, run, halt, verify, close, next
- `--recommended int`: the recommended option, 1 to the number of options (default 0)
- `--trigger string`: what made it necessary
- `--why string`: why that option is recommended

## vloop intervention list

List the recorded interventions by phase, kind and id

```
vloop intervention list [flags]
```

- `--brief string`: only interventions of this loop brief

## vloop intervention migrate

Move v1 intervention records to intervention/v2, inserting the no-options frontmatter lines and changing nothing else

```
vloop intervention migrate [flags]
```

- `--dry-run`: list the records that would be migrated and write nothing

## vloop intervention set

Set one field of an intervention: brief, phase, kind, automatable, by, origin, occurred, recommended, decided, adjusted

```
vloop intervention set <id> <field> <value>
```

## vloop intervention show

Show an intervention and resolve the ids named in its Context

```
vloop intervention show <id>
```

## vloop metrics

Show what a brief cost and delivered, from its runs and commits

```
vloop metrics [<brief>…] [flags]
```

- `--by view`: break the summary down by view: task or session
- `--interventions`: report agreement with the recommended option, by kind (or phase, with --by phase), from the intervention records
- `--workspace file`: show every repository the workspace file lists, with a repo column

## vloop metrics classify

Show how paths are classified and by which glob

```
vloop metrics classify <path>…
```

## vloop metrics export

Show briefs, tasks, defects and interventions as JSON Lines (export/v1), with the repository's identity

```
vloop metrics export [<brief>…] [flags]
```

- `--workspace file`: export every repository the workspace file lists

## vloop metrics stacks

Show the built-in stack presets

```
vloop metrics stacks [name]
```

## vloop models

List the Copilot model ids available to this account

```
vloop models copilot [flags]
```

- `--all`: include models not shown in Copilot's model picker

## vloop plugin

Work with the plugin embedded in the binary

```
vloop plugin
```

## vloop plugin path

Extract the embedded plugin under .vloop/tmp/plugin/ and print its path

```
vloop plugin path
```

## vloop run

Plan a brief and work it, task by task, on a work branch

```
vloop run [<brief>] [flags]
```

- `--cost-ceiling USD`: stop once the run's sessions cost USD dollars (default: config key run.cost-ceiling)
- `--max-attempts N`: block a task after N attempts (1 or more) (default: config key run.max-attempts)
- `--max-iterations N`: stop after N iterations in this run (0 or more) (default: config key run.max-iterations)
- `--plan-only`: stop after the plan is committed
- `--replan`: plan a brief again even though its journal exists
- `--stall-limit N`: stop after N iterations in a row that close nothing (1 or more) (default: config key run.stall-limit)

## vloop schema

List, show and validate against the embedded JSON Schemas

```
vloop schema
```

## vloop schema list

List the schema names

```
vloop schema list
```

## vloop schema show

Show a schema document

```
vloop schema show <name>
```

## vloop schema validate

Validate a JSON file against a schema

```
vloop schema validate <name> <file>
```

## vloop self-update

Update the vloop binary and installed plugins

```
vloop self-update [--check] [--channel <c>] [--version <v>] | --list [flags]
```

- `--channel channel`: follow the channel stable (releases) or rc (candidates too); default: the running vloop's
- `--check`: report whether an update is available without installing
- `--list`: list the installable versions, the channels' targets and each agent's marketplace pin; installs nothing
- `--version version`: install the exact version instead of following a channel

## vloop status

Show the plan's progress

```
vloop status [flags]
```

- `--markdown`: print the plan as markdown

## vloop task

Show, amend, gate and reset the plan's tasks

```
vloop task
```

## vloop task drop

Remove a task nothing depends on

```
vloop task drop <id>
```

## vloop task gate

Run a task's verify command in the plan's shell

```
vloop task gate <id>
```

## vloop task list

List the plan's tasks, one line each

```
vloop task list
```

## vloop task note

Replace a task's notes

```
vloop task note <id> <text>
```

## vloop task reset

Set a task back to pending with no attempts

```
vloop task reset <id>
```

## vloop task resume

Answer a task awaiting the operator: back to pending, the answer in its notes, an intervention recorded

```
vloop task resume <id> (--note <text> | --decline <text>) [flags]
```

- `--decline string`: why the operator did not
- `--note string`: what the operator did

## vloop task set

Set or clear one field of a task: area, kind, model.work, model.review, effort.work, effort.review

```
vloop task set <id> <field> <value>
```

## vloop task show

Show a task with the model and effort its sessions resolve to

```
vloop task show <id>
```

## vloop task validate

Check the plan's structure and its gates' shape

```
vloop task validate
```

## vloop task verify

Record a change to a task's gate: a new verify command, a changed gate folder, or both

```
vloop task verify <id> [<command>] [flags]
```

- `--reason string`: why the gate is being replaced (required)

## vloop upgrade

Refresh vloop's parts of a repository set up by an older vloop.

To update the vloop binary and its plugins, run vloop self-update first.

```
vloop upgrade [flags]
```

- `--dry-run`: print what would be updated and write nothing
- `--yes`: allow a breaking upgrade

## vloop version

Show the vloop and embedded plugin versions

```
vloop version [flags]
```

- `--check-plugin dir`: compare the plugin in dir with this binary's version; always exits 0

