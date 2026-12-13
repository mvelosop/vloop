---
name: README-interventions
description: Indexes every recorded operator intervention — what the operator, or the assistant as the operator's hands, did around the loop's runs besides testing — by phase, kind and whether a driver could do it
---
# Operator interventions

One record per intervention, one file each: `I<YYYYMMDD-HHMM>-<slug>.md`. The
timestamp is an alias — roughly when it happened, so ids sort
chronologically — not a measurement. What the records say:
`docs/design-notes/vloop-interventions-b1-b4.md`.

Each record's frontmatter (`intervention/v2`; a record without the `schema`
line is v1 and reads as `no-options`):

| Field | Values |
| --- | --- |
| `id` | the file name without `.md` |
| `brief` | the loop brief it belongs to, or `""` for series-level |
| `phase` | `setup`, `design`, `run`, `halt`, `verify`, `close`, `next` |
| `kind` | `direction`, `decision`, `context-supply`, `halt`, `verification-finding`, `repair`, `carry-forward`, `ceremony` |
| `automatable` | `yes`, `partly`, `no` — could a driver do it |
| `by` | `operator`, `assistant`, `both` |
| `schema` | `intervention/v2` |
| `options` | `0`–`3`: how many options the model proposed before the operator decided — never padded to three |
| `recommended` | the option the model recommended, `1`–`3`; `0` with no options |
| `decided` | the option the operator chose, `1`–`3`, `other`, or `""` with no options |
| `adjusted` | `true` when the chosen option was adjusted; absent otherwise |
| `agreement` | derived from the three above: `recommended`, `other-option`, `adjusted`, `different`, `no-options` |
| `occurred`, `recorded` | dates; `backfilled: true` on records written after the fact |

Then the summary line and these sections, each only when it has content:
**Trigger.**, **Done.**, **Context.** (the run, iteration and task; the commit
or files; the triggering output; what changed because of it), **Options.** (a
numbered list, one line each), **Recommended.** (why that option),
**Suggested.** (migrated records only), **Decided.** (one sentence), **What
would automate it.** Record with `vloop intervention add`; correct the choice
with `vloop intervention set`; `vloop intervention migrate` turns v1 records
into v2 without touching their bodies.

## Index

Generated — regenerate with `tools/interventions-index.sh --write`;
`--check` fails when it is stale. Rows sort by phase, then kind, then id.

<!-- index:begin -->
| Phase | Kind | Automatable | Agreement | Id |
| --- | --- | --- | --- | --- |
| setup | ceremony | partly | no-options | [I20261012-0235-the-operator-s-uncommitted-plugin-settin](I20261012-0235-the-operator-s-uncommitted-plugin-settin.md) |
| setup | context-supply | no | no-options | [I20261031-144253-claude-trust-accepted-for-the-acceptance](I20261031-144253-claude-trust-accepted-for-the-acceptance.md) |
| setup | decision | partly | no-options | [I20261011-2233-b13-ran-from-the-unmerged-design-branch](I20261011-2233-b13-ran-from-the-unmerged-design-branch.md) |
| setup | direction | no | no-options | [I20261211-200938-b57-marked-ready-and-run](I20261211-200938-b57-marked-ready-and-run.md) |
| setup | direction | no | no-options | [I20261212-194738-b58-marked-ready-and-run](I20261212-194738-b58-marked-ready-and-run.md) |
| setup | direction | no | no-options | [I20261213-123811-b59-marked-ready-and-run](I20261213-123811-b59-marked-ready-and-run.md) |
| setup | repair | yes | no-options | [I20260928-2215-the-loop-s-install-proof-failed-in-every](I20260928-2215-the-loop-s-install-proof-failed-in-every.md) |
| setup | repair | partly | no-options | [I20261031-144252-the-default-node-had-no-pnpm-pnpm-10-33](I20261031-144252-the-default-node-had-no-pnpm-pnpm-10-33.md) |
| setup | repair | partly | no-options | [I20261101-222016-claude-trust-accepted-for-the-acceptance](I20261101-222016-claude-trust-accepted-for-the-acceptance.md) |
| setup | repair | partly | no-options | [I20261102-004524-claude-trust-accepted-for-the-acceptance](I20261102-004524-claude-trust-accepted-for-the-acceptance.md) |
| setup | repair | partly | no-options | [I20261102-202423-claude-trust-accepted-for-the-acceptance](I20261102-202423-claude-trust-accepted-for-the-acceptance.md) |
| setup | repair | partly | no-options | [I20261102-230008-claude-trust-accepted-for-the-two-accept](I20261102-230008-claude-trust-accepted-for-the-two-accept.md) |
| design | carry-forward | yes | no-options | [I20260929-2150-b1-s-open-items-carried-into-b2](I20260929-2150-b1-s-open-items-carried-into-b2.md) |
| design | carry-forward | no | recommended | [I20261210-231144-filed-anthropics-claude-code-116220-a-se](I20261210-231144-filed-anthropics-claude-code-116220-a-se.md) |
| design | context-supply | partly | no-options | [I20260929-1222-the-design-conversation-was-reachable-on](I20260929-1222-the-design-conversation-was-reachable-on.md) |
| design | decision | partly | no-options | [I20260929-1804-seven-forks-settled-for-the-first-brief](I20260929-1804-seven-forks-settled-for-the-first-brief.md) |
| design | decision | partly | no-options | [I20260929-2148-ten-choices-in-the-b2-draft-including-mo](I20260929-2148-ten-choices-in-the-b2-draft-including-mo.md) |
| design | decision | partly | no-options | [I20260929-2330-eleven-choices-in-the-b3-draft-and-real](I20260929-2330-eleven-choices-in-the-b3-draft-and-real.md) |
| design | decision | partly | no-options | [I20260930-0929-seven-choices-in-the-b4-draft](I20260930-0929-seven-choices-in-the-b4-draft.md) |
| design | decision | partly | no-options | [I20260930-2002-four-forks-settled-for-b5](I20260930-2002-four-forks-settled-for-b5.md) |
| design | decision | partly | no-options | [I20261001-0720-readme-cap-and-run-budgets](I20261001-0720-readme-cap-and-run-budgets.md) |
| design | decision | partly | no-options | [I20261001-1021-four-forks-settled-for-b7](I20261001-1021-four-forks-settled-for-b7.md) |
| design | decision | partly | no-options | [I20261001-1040-planner-gate-checks-questioned](I20261001-1040-planner-gate-checks-questioned.md) |
| design | decision | partly | no-options | [I20261002-2140-b8-designed-from-the-v1-0-review-securit](I20261002-2140-b8-designed-from-the-v1-0-review-securit.md) |
| design | decision | no | no-options | [I20261003-2053-b9-s-forks-settled-gates-may-be-the-plan](I20261003-2053-b9-s-forks-settled-gates-may-be-the-plan.md) |
| design | decision | no | no-options | [I20261004-1435-b10-s-forks-settled-options-as-body-sect](I20261004-1435-b10-s-forks-settled-options-as-body-sect.md) |
| design | decision | no | adjusted | [I20261005-0935-b11-s-forks-settled-user-facing-quality](I20261005-0935-b11-s-forks-settled-user-facing-quality.md) |
| design | decision | partly | recommended | [I20261008-2146-b12-s-forks-settled-a-key-aware-git-conf](I20261008-2146-b12-s-forks-settled-a-key-aware-git-conf.md) |
| design | decision | partly | recommended | [I20261011-2104-b13-s-forks-settled-doctor-warns-on-a-mi](I20261011-2104-b13-s-forks-settled-doctor-warns-on-a-mi.md) |
| design | decision | no | recommended | [I20261011-2254-b14-brief-check-learns-pinning-tests-fro](I20261011-2254-b14-brief-check-learns-pinning-tests-fro.md) |
| design | decision | no | recommended | [I20261011-2254-b14-the-driver-hands-repo-guidelines-md](I20261011-2254-b14-the-driver-hands-repo-guidelines-md.md) |
| design | decision | no | adjusted | [I20261011-2254-b14-the-gate-review-misses-and-the-open](I20261011-2254-b14-the-gate-review-misses-and-the-open.md) |
| design | decision | no | no-options | [I20261011-2254-b14-the-vloop-write-rule-moved-from-brie](I20261011-2254-b14-the-vloop-write-rule-moved-from-brie.md) |
| design | decision | no | recommended | [I20261011-2339-b14-rules-carry-provenance-and-a-20-rule](I20261011-2339-b14-rules-carry-provenance-and-a-20-rule.md) |
| design | decision | no | recommended | [I20261011-2339-b14-skills-measured-in-words-with-ceilin](I20261011-2339-b14-skills-measured-in-words-with-ceilin.md) |
| design | decision | no | recommended | [I20261011-2353-b14-closing-a-brief-triggers-the-learnin](I20261011-2353-b14-closing-a-brief-triggers-the-learnin.md) |
| design | decision | no | recommended | [I20261014-1143-b15-s-design-forks-operator-count-escape](I20261014-1143-b15-s-design-forks-operator-count-escape.md) |
| design | decision | no | recommended | [I20261015-101819-b16-s-design-forks-scope-filtered-to-the](I20261015-101819-b16-s-design-forks-scope-filtered-to-the.md) |
| design | decision | no | recommended | [I20261015-165314-b17-s-design-forks-a-repository-owned-re](I20261015-165314-b17-s-design-forks-a-repository-owned-re.md) |
| design | decision | no | recommended | [I20261025-104133-b18-s-design-forks-copilot-first-the-ser](I20261025-104133-b18-s-design-forks-copilot-first-the-ser.md) |
| design | decision | no | recommended | [I20261025-140145-b19-s-interim-policy-a-deny-list-with-ch](I20261025-140145-b19-s-interim-policy-a-deny-list-with-ch.md) |
| design | decision | no | recommended | [I20261025-230659-c-2-changed-to-the-git-boundary-a-nested](I20261025-230659-c-2-changed-to-the-git-boundary-a-nested.md) |
| design | decision | no | recommended | [I20261025-230700-a-check-gap-halts-for-the-operator-befor](I20261025-230700-a-check-gap-halts-for-the-operator-befor.md) |
| design | decision | no | recommended | [I20261025-230701-release-0-13-0-after-the-two-hardening-b](I20261025-230701-release-0-13-0-after-the-two-hardening-b.md) |
| design | decision | no | recommended | [I20261025-230702-hardening-order-the-loop-s-judgment-b20](I20261025-230702-hardening-order-the-loop-s-judgment-b20.md) |
| design | decision | no | different | [I20261025-230710-no-operator-override-to-mark-a-blocked-t](I20261025-230710-no-operator-override-to-mark-a-blocked-t.md) |
| design | decision | no | no-options | [I20261210-213349-marked-b54-ready-without-the-operator-s](I20261210-213349-marked-b54-ready-without-the-operator-s.md) |
| design | decision | no | recommended | [I20261210-231145-marked-b55-ready-without-the-operator-s](I20261210-231145-marked-b55-ready-without-the-operator-s.md) |
| design | decision | no | recommended | [I20261211-004412-marked-b56-ready-without-the-operator-s](I20261211-004412-marked-b56-ready-without-the-operator-s.md) |
| design | direction | no | no-options | [I20260929-1830-naming-and-scope-corrections-on-review-o](I20260929-1830-naming-and-scope-corrections-on-review-o.md) |
| design | direction | no | no-options | [I20260929-2155-gates-run-in-any-shell-of-the-os-not-onl](I20260929-2155-gates-run-in-any-shell-of-the-os-not-onl.md) |
| design | direction | no | no-options | [I20260929-2318-b3-split-in-two-and-the-roadmap-renumber](I20260929-2318-b3-split-in-two-and-the-roadmap-renumber.md) |
| design | direction | no | no-options | [I20260930-2001-b5-skills-move-to-b6-and-a-b7-review](I20260930-2001-b5-skills-move-to-b6-and-a-b7-review.md) |
| design | direction | no | no-options | [I20260930-2025-monorepos-need-stacks-by-path](I20260930-2025-monorepos-need-stacks-by-path.md) |
| design | direction | no | no-options | [I20260930-2240-b6-split-driver-skills-review](I20260930-2240-b6-split-driver-skills-review.md) |
| design | direction | no | no-options | [I20261001-1020-benchmark-brief-for-acceptance](I20261001-1020-benchmark-brief-for-acceptance.md) |
| design | direction | no | no-options | [I20261001-1041-interventions-as-a-vloop-record](I20261001-1041-interventions-as-a-vloop-record.md) |
| design | direction | no | no-options | [I20261001-1042-calibration-as-review-evals](I20261001-1042-calibration-as-review-evals.md) |
| design | verification-finding | yes | no-options | [I20260930-0935-vloop-s-checker-rejected-two-binding-ref](I20260930-0935-vloop-s-checker-rejected-two-binding-ref.md) |
| design | verification-finding | yes | no-options | [I20260930-2003-marketplace-manifest-invalid-since-b1](I20260930-2003-marketplace-manifest-invalid-since-b1.md) |
| design | verification-finding | yes | no-options | [I20260930-2009-checker-rejects-wrapped-binding-reason](I20260930-2009-checker-rejects-wrapped-binding-reason.md) |
| design | verification-finding | yes | no-options | [I20261001-0724-readme-shell-default-wrong-since-b2](I20261001-0724-readme-shell-default-wrong-since-b2.md) |
| design | verification-finding | yes | no-options | [I20261001-0730-b6-draft-cited-a-folder](I20261001-0730-b6-draft-cited-a-folder.md) |
| design | verification-finding | partly | no-options | [I20261001-1018-roadmap-contradiction-first-real-run](I20261001-1018-roadmap-contradiction-first-real-run.md) |
| run | ceremony | yes | no-options | [I20260929-1917-the-plan-commit-landed-on-main](I20260929-1917-the-plan-commit-landed-on-main.md) |
| run | ceremony | partly | recommended | [I20261011-0003-b12-s-work-branch-started-from-design-t1](I20261011-0003-b12-s-work-branch-started-from-design-t1.md) |
| run | context-supply | partly | no-options | [I20260929-1900-go-not-installed-and-the-loop-s-fence-ha](I20260929-1900-go-not-installed-and-the-loop-s-fence-ha.md) |
| run | halt | yes | no-options | [I20260929-1941-the-driver-refused-to-resume-on-the-new](I20260929-1941-the-driver-refused-to-resume-on-the-new.md) |
| run | halt | partly | no-options | [I20260929-2224-t1-blocked-twice-on-a-gnu-only-grep-patt](I20260929-2224-t1-blocked-twice-on-a-gnu-only-grep-patt.md) |
| run | halt | partly | no-options | [I20260930-2149-t6-gate-contradicted-its-own-acceptance](I20260930-2149-t6-gate-contradicted-its-own-acceptance.md) |
| run | halt | partly | no-options | [I20260930-2159-t8-gate-wrote-toml-into-the-wrong-table](I20260930-2159-t8-gate-wrote-toml-into-the-wrong-table.md) |
| run | repair | no | recommended | [I20261005-1204-t](I20261005-1204-t.md) |
| run | repair | no | no-options | [I20261005-1205-no-brief](I20261005-1205-no-brief.md) |
| run | verification-finding | yes | no-options | [I20261204-121532-a-check-failed-on-a-git-error-in-an-unre](I20261204-121532-a-check-failed-on-a-git-error-in-an-unre.md) |
| halt | context-supply | no | no-options | [I20261011-1027-operator-allowed-the-assistant-to-edit-g](I20261011-1027-operator-allowed-the-assistant-to-edit-g.md) |
| halt | context-supply | partly | no-options | [I20261012-0235-b14-t2-s-hidden-flag-confirmed-by-the-op](I20261012-0235-b14-t2-s-hidden-flag-confirmed-by-the-op.md) |
| halt | context-supply | partly | no-options | [I20261014-1823-t14-s-before-after-real-data-comparison](I20261014-1823-t14-s-before-after-real-data-comparison.md) |
| halt | decision | partly | no-options | [I20261101-222017-the-copilot-gate-review-found-a-check-ga](I20261101-222017-the-copilot-gate-review-found-a-check-ga.md) |
| halt | decision | partly | no-options | [I20261101-223145-the-copilot-gate-review-found-a-second-c](I20261101-223145-the-copilot-gate-review-found-a-second-c.md) |
| halt | halt | yes | no-options | [I20261003-2323-b9-halted-on-t2-s-gate-dispute-t1-s-new](I20261003-2323-b9-halted-on-t2-s-gate-dispute-t1-s-new.md) |
| halt | halt | partly | recommended | [I20261011-1027-b12-halted-blocked-on-t3-s-disputed-gate](I20261011-1027-b12-halted-blocked-on-t3-s-disputed-gate.md) |
| halt | halt | no | no-options | [I20261102-004525-acceptance-halted-twice-at-the-gate-revi](I20261102-004525-acceptance-halted-twice-at-the-gate-revi.md) |
| halt | halt | partly | no-options | [I20261102-202406-run-1-halted-refs-moved-the-operator-s-a](I20261102-202406-run-1-halted-refs-moved-the-operator-s-a.md) |
| halt | halt | partly | no-options | [I20261126-005105-copilot-model-endpoint-503s-ended-t4-s-w](I20261126-005105-copilot-model-endpoint-503s-ended-t4-s-w.md) |
| halt | halt | yes | no-options | [I20261204-000938-b48-s-run-was-started-on-the-wrong-claud](I20261204-000938-b48-s-run-was-started-on-the-wrong-claud.md) |
| halt | halt | yes | no-options | [I20261210-212200-pushed-the-work-branch-while-the-base-ch](I20261210-212200-pushed-the-work-branch-while-the-base-ch.md) |
| halt | halt | partly | recommended | [I20261210-235831-b55-halted-at-t2-the-brief-s-verbatim-sk](I20261210-235831-b55-halted-at-t2-the-brief-s-verbatim-sk.md) |
| halt | halt | partly | recommended | [I20261211-000527-b55-t2-gate-dispute-my-gate-amendment-le](I20261211-000527-b55-t2-gate-dispute-my-gate-amendment-le.md) |
| halt | repair | partly | no-options | [I20261003-1147-b8-halted-on-t12-s-gate-dispute-a-fixtur](I20261003-1147-b8-halted-on-t12-s-gate-dispute-a-fixtur.md) |
| halt | repair | yes | no-options | [I20261003-1217-b8-halted-again-on-t17-s-gate-dispute-th](I20261003-1217-b8-halted-again-on-t17-s-gate-dispute-th.md) |
| halt | repair | partly | recommended | [I20261004-2304-b10-blocked-on-t9-a-gate-needed-a-sessio](I20261004-2304-b10-blocked-on-t9-a-gate-needed-a-sessio.md) |
| halt | repair | partly | other-option | [I20261005-1125-b11-s-first-run-halted-with-exit-9-at-ac](I20261005-1125-b11-s-first-run-halted-with-exit-9-at-ac.md) |
| halt | repair | partly | recommended | [I20261005-2129-b11-blocked-on-t1-the-real-data-test-s-l](I20261005-2129-b11-blocked-on-t1-the-real-data-test-s-l.md) |
| halt | repair | partly | recommended | [I20261006-0907-b11-blocked-on-t12-s-gate-dispute-one-gr](I20261006-0907-b11-blocked-on-t12-s-gate-dispute-one-gr.md) |
| halt | repair | partly | no-options | [I20261011-1027-b12-halted-blocked-on-t4-s-disputed-gate](I20261011-1027-b12-halted-blocked-on-t4-s-disputed-gate.md) |
| halt | repair | partly | no-options | [I20261012-0235-b14-t9-s-gate-accepted-with-its-named-se](I20261012-0235-b14-t9-s-gate-accepted-with-its-named-se.md) |
| halt | repair | partly | no-options | [I20261014-1823-t1-reset-after-the-check-failed-on-the-p](I20261014-1823-t1-reset-after-the-check-failed-on-the-p.md) |
| halt | repair | no | no-options | [I20261014-1823-t10-s-disputed-gate-fixed-the-real-data](I20261014-1823-t10-s-disputed-gate-fixed-the-real-data.md) |
| halt | repair | partly | no-options | [I20261014-1823-t13-s-disputed-gate-fixed-bsd-awk-consum](I20261014-1823-t13-s-disputed-gate-fixed-bsd-awk-consum.md) |
| halt | repair | yes | no-options | [I20261015-151132-base-check-halted-on-a-github-pr-extensi](I20261015-151132-base-check-halted-on-a-github-pr-extensi.md) |
| halt | repair | partly | no-options | [I20261015-215305-t9-stalled-on-a-check-the-fence-forbids](I20261015-215305-t9-stalled-on-a-check-the-fence-forbids.md) |
| halt | repair | yes | no-options | [I20261102-093412-dropped-b28-s-consumed-plan-before-b29-s](I20261102-093412-dropped-b28-s-consumed-plan-before-b29-s.md) |
| halt | repair | yes | no-options | [I20261126-005104-gate-shell-refused-the-run-over-b39-s-co](I20261126-005104-gate-shell-refused-the-run-over-b39-s-co.md) |
| halt | repair | partly | recommended | [I20261126-115225-b42-s-first-attempt-halted-with-exit-9-f](I20261126-115225-b42-s-first-attempt-halted-with-exit-9-f.md) |
| halt | repair | partly | recommended | [I20261126-140046-b43-s-t3-close-gate-ran-vloop-in-its-own](I20261126-140046-b43-s-t3-close-gate-ran-vloop-in-its-own.md) |
| halt | verification-finding | no | recommended | [I20261102-112835-t2-s-gate-disputed-its-loop-variable-was](I20261102-112835-t2-s-gate-disputed-its-loop-variable-was.md) |
| halt | verification-finding | partly | no-options | [I20261103-005740-t2-s-gate-compared-an-unrounded-score-wi](I20261103-005740-t2-s-gate-compared-an-unrounded-score-wi.md) |
| halt | verification-finding | no | no-options | [I20261103-045334-t2-s-gate-wanted-the-any-text-message-wh](I20261103-045334-t2-s-gate-wanted-the-any-text-message-wh.md) |
| halt | verification-finding | partly | recommended | [I20261126-145532-b44-s-t1-gate-harness-assigned-home-powe](I20261126-145532-b44-s-t1-gate-harness-assigned-home-powe.md) |
| halt | verification-finding | partly | recommended | [I20261126-153734-b44-s-t4-gate-asserted-both-doctor-plugi](I20261126-153734-b44-s-t4-gate-asserted-both-doctor-plugi.md) |
| halt | verification-finding | partly | recommended | [I20261126-200120-b46-s-t6-close-gate-passed-but-was-weake](I20261126-200120-b46-s-t6-close-gate-passed-but-was-weake.md) |
| halt | verification-finding | partly | recommended | [I20261126-201157-b46-s-t6-close-gate-was-disputed-a-secon](I20261126-201157-b46-s-t6-close-gate-was-disputed-a-secon.md) |
| verify | ceremony | partly | no-options | [I20261031-144254-acceptance-on-the-real-cli-the-url-short](I20261031-144254-acceptance-on-the-real-cli-the-url-short.md) |
| verify | ceremony | partly | no-options | [I20261101-230340-acceptance-on-the-real-cli-the-url-short](I20261101-230340-acceptance-on-the-real-cli-the-url-short.md) |
| verify | ceremony | partly | no-options | [I20261102-004526-acceptance-on-the-real-cli-the-url-short](I20261102-004526-acceptance-on-the-real-cli-the-url-short.md) |
| verify | ceremony | partly | no-options | [I20261102-091452-acceptance-the-two-new-eval-cases-run-on](I20261102-091452-acceptance-the-two-new-eval-cases-run-on.md) |
| verify | ceremony | partly | no-options | [I20261102-112838-acceptance-on-the-real-cli-vloop-brief-r](I20261102-112838-acceptance-on-the-real-cli-vloop-brief-r.md) |
| verify | ceremony | partly | no-options | [I20261102-151340-acceptance-the-two-verify-evals-on-a-bin](I20261102-151340-acceptance-the-two-verify-evals-on-a-bin.md) |
| verify | ceremony | partly | no-options | [I20261102-203254-acceptance-the-plan-phase-s-edges-on-a-f](I20261102-203254-acceptance-the-plan-phase-s-edges-on-a-f.md) |
| verify | ceremony | partly | no-options | [I20261102-230009-acceptance-the-plan-and-gate-review-eval](I20261102-230009-acceptance-the-plan-and-gate-review-eval.md) |
| verify | ceremony | partly | no-options | [I20261103-005741-acceptance-tools-agent-eval-on-the-gate](I20261103-005741-acceptance-tools-agent-eval-on-the-gate.md) |
| verify | ceremony | partly | no-options | [I20261103-031502-acceptance-real-copilot-sessions-on-a-fr](I20261103-031502-acceptance-real-copilot-sessions-on-a-fr.md) |
| verify | ceremony | partly | no-options | [I20261103-052614-acceptance-the-b35-judge-on-real-data-an](I20261103-052614-acceptance-the-b35-judge-on-real-data-an.md) |
| verify | ceremony | yes | no-options | [I20261105-195353-worked-example-run-by-hand-verify-s-sand](I20261105-195353-worked-example-run-by-hand-verify-s-sand.md) |
| verify | ceremony | partly | no-options | [I20261105-195354-acceptance-the-plugin-declared-per-repos](I20261105-195354-acceptance-the-plugin-declared-per-repos.md) |
| verify | context-supply | partly | no-options | [I20261103-031501-trust-acceptance-for-the-b34-acceptance](I20261103-031501-trust-acceptance-for-the-b34-acceptance.md) |
| verify | context-supply | partly | no-options | [I20261105-195352-trust-acceptance-for-the-b36-acceptance](I20261105-195352-trust-acceptance-for-the-b36-acceptance.md) |
| verify | decision | partly | no-options | [I20260929-2246-the-brief-contradicted-itself-on-clearin](I20260929-2246-the-brief-contradicted-itself-on-clearin.md) |
| verify | decision | no | no-options | [I20260930-0028-a-work-session-created-the-repo-s-own-vl](I20260930-0028-a-work-session-created-the-repo-s-own-vl.md) |
| verify | decision | no | adjusted | [I20261015-151134-bare-close-shows-the-verify-report-dry-r](I20261015-151134-bare-close-shows-the-verify-report-dry-r.md) |
| verify | decision | no | no-options | [I20261027-004744-acceptance-run-in-b19-s-already-trusted](I20261027-004744-acceptance-run-in-b19-s-already-trusted.md) |
| verify | direction | no | no-options | [I20261015-151133-operator-fix-the-three-problems-found-in](I20261015-151133-operator-fix-the-three-problems-found-in.md) |
| verify | halt | partly | no-options | [I20261001-2020-eval-probe-blocked-by-docker-store](I20261001-2020-eval-probe-blocked-by-docker-store.md) |
| verify | halt | partly | no-options | [I20261102-112836-the-verify-session-left-no-valid-report](I20261102-112836-the-verify-session-left-no-valid-report.md) |
| verify | repair | partly | no-options | [I20260930-0805-the-planning-session-moved-this-repo-s-r](I20260930-0805-the-planning-session-moved-this-repo-s-r.md) |
| verify | repair | yes | no-options | [I20260930-1300-a-rehearsal-clone-took-the-work-branch-a](I20260930-1300-a-rehearsal-clone-took-the-work-branch-a.md) |
| verify | repair | partly | no-options | [I20261001-1415-eval-port-fixed-by-hand](I20261001-1415-eval-port-fixed-by-hand.md) |
| verify | repair | partly | no-options | [I20261001-2035-llm-grader-focus-fixed](I20261001-2035-llm-grader-focus-fixed.md) |
| verify | repair | partly | no-options | [I20261004-1143-b9-verified-the-worked-example-held-by-h](I20261004-1143-b9-verified-the-worked-example-held-by-h.md) |
| verify | repair | no | recommended | [I20261210-230056-restored-claude-s-vloop-marketplace-regi](I20261210-230056-restored-claude-s-vloop-marketplace-regi.md) |
| verify | verification-finding | yes | no-options | [I20260929-2010-go-mod-not-tidy](I20260929-2010-go-mod-not-tidy.md) |
| verify | verification-finding | partly | no-options | [I20260929-2012-brief-check-and-brief-list-started-a-rep](I20260929-2012-brief-check-and-brief-list-started-a-rep.md) |
| verify | verification-finding | yes | no-options | [I20260929-2245-one-review-session-s-telemetry-record-wa](I20260929-2245-one-review-session-s-telemetry-record-wa.md) |
| verify | verification-finding | partly | no-options | [I20260930-0026-the-task-estimate-was-read-from-the-firs](I20260930-0026-the-task-estimate-was-read-from-the-firs.md) |
| verify | verification-finding | partly | no-options | [I20260930-1302-the-loop-s-fence-blocked-the-read-only-g](I20260930-1302-the-loop-s-fence-blocked-the-read-only-g.md) |
| verify | verification-finding | yes | no-options | [I20260930-1305-schema-files-counted-as-other-lines](I20260930-1305-schema-files-counted-as-other-lines.md) |
| verify | verification-finding | partly | no-options | [I20261001-1005-plan-md-run-id-wording](I20261001-1005-plan-md-run-id-wording.md) |
| verify | verification-finding | yes | no-options | [I20261001-1338-eval-cases-fail-to-load-setup-key](I20261001-1338-eval-cases-fail-to-load-setup-key.md) |
| verify | verification-finding | partly | no-options | [I20261001-2310-eval-suite-first-run](I20261001-2310-eval-suite-first-run.md) |
| verify | verification-finding | partly | no-options | [I20261002-1426-b7-s-acceptance-run-restarted-detached-t](I20261002-1426-b7-s-acceptance-run-restarted-detached-t.md) |
| verify | verification-finding | partly | no-options | [I20261002-2118-the-url-shortener-benchmark-the-cost-dro](I20261002-2118-the-url-shortener-benchmark-the-cost-dro.md) |
| verify | verification-finding | partly | recommended | [I20261005-0757-b10-verified-the-worked-example-held-by](I20261005-0757-b10-verified-the-worked-example-held-by.md) |
| verify | verification-finding | partly | recommended | [I20261006-1028-b11-verified-the-worked-example-held-by](I20261006-1028-b11-verified-the-worked-example-held-by.md) |
| verify | verification-finding | partly | no-options | [I20261011-2233-verification-t3-changed-testinitdoesnotp](I20261011-2233-verification-t3-changed-testinitdoesnotp.md) |
| verify | verification-finding | partly | no-options | [I20261015-151154-v4-left-the-order-of-close-s-verify-repo](I20261015-151154-v4-left-the-order-of-close-s-verify-repo.md) |
| verify | verification-finding | partly | no-options | [I20261015-215245-t9-s-real-data-check-required-a-session](I20261015-215245-t9-s-real-data-check-required-a-session.md) |
| verify | verification-finding | partly | no-options | [I20261015-215246-the-session-fence-denies-read-only-git-t](I20261015-215246-the-session-fence-denies-read-only-git-t.md) |
| verify | verification-finding | partly | no-options | [I20261025-123516-the-domain-glossary-docs-domain-domain-m](I20261025-123516-the-domain-glossary-docs-domain-domain-m.md) |
| verify | verification-finding | partly | no-options | [I20261025-123517-a-metrics-comment-still-named-only-metri](I20261025-123517-a-metrics-comment-still-named-only-metri.md) |
| verify | verification-finding | partly | no-options | [I20261025-223642-a-copilot-session-s-own-copilot-home-hol](I20261025-223642-a-copilot-session-s-own-copilot-home-hol.md) |
| verify | verification-finding | partly | no-options | [I20261025-223643-the-c2-deny-list-does-not-see-through-sh](I20261025-223643-the-c2-deny-list-does-not-see-through-sh.md) |
| verify | verification-finding | partly | no-options | [I20261025-223644-the-verify-session-s-scratch-repository](I20261025-223644-the-verify-session-s-scratch-repository.md) |
| verify | verification-finding | partly | no-options | [I20261025-223645-in-the-c5-run-the-rule-that-a-gate-never](I20261025-223645-in-the-c5-run-the-rule-that-a-gate-never.md) |
| verify | verification-finding | partly | no-options | [I20261025-223646-in-the-c5-run-the-review-applied-no-abso](I20261025-223646-in-the-c5-run-the-review-applied-no-abso.md) |
| verify | verification-finding | partly | no-options | [I20261025-223647-53-recurred-an-unmasked-temp-dir-in-the](I20261025-223647-53-recurred-an-unmasked-temp-dir-in-the.md) |
| verify | verification-finding | partly | no-options | [I20261026-012945-the-run-left-the-domain-s-session-and-pl](I20261026-012945-the-run-left-the-domain-s-session-and-pl.md) |
| verify | verification-finding | partly | no-options | [I20261026-012946-in-j5-s-eval-08-the-review-passed-the-wo](I20261026-012946-in-j5-s-eval-08-the-review-passed-the-wo.md) |
| verify | verification-finding | partly | no-options | [I20261026-012947-in-j5-s-eval-gate-review-coverage-the-fu](I20261026-012947-in-j5-s-eval-gate-review-coverage-the-fu.md) |
| verify | verification-finding | partly | no-options | [I20261026-012948-eval-sessions-run-in-don-t-ask-mode-were](I20261026-012948-eval-sessions-run-in-don-t-ask-mode-were.md) |
| verify | verification-finding | partly | no-options | [I20261026-012949-calibration-04-unchecked-criterion-named](I20261026-012949-calibration-04-unchecked-criterion-named.md) |
| verify | verification-finding | partly | no-options | [I20261026-023243-the-verify-session-left-no-verify-json-f](I20261026-023243-the-verify-session-left-no-verify-json-f.md) |
| verify | verification-finding | partly | no-options | [I20261026-023244-r2-confirmed-on-real-records-the-url-sho](I20261026-023244-r2-confirmed-on-real-records-the-url-sho.md) |
| verify | verification-finding | no | no-options | [I20261027-004737-copilot-runs-the-call-when-a-pretooluse](I20261027-004737-copilot-runs-the-call-when-a-pretooluse.md) |
| verify | verification-finding | partly | no-options | [I20261027-004745-verify-s-one-finding-rejected-the-second](I20261027-004745-verify-s-one-finding-rejected-the-second.md) |
| verify | verification-finding | partly | no-options | [I20261027-004807-metrics-left-the-second-reviews-cost-cre](I20261027-004807-metrics-left-the-second-reviews-cost-cre.md) |
| verify | verification-finding | partly | no-options | [I20261027-004808-the-acceptance-kit-s-hook-probe-read-a-h](I20261027-004808-the-acceptance-kit-s-hook-probe-read-a-h.md) |
| verify | verification-finding | partly | no-options | [I20261027-232631-the-hook-s-help-the-copilot-credit-usd-d](I20261027-232631-the-hook-s-help-the-copilot-credit-usd-d.md) |
| verify | verification-finding | partly | no-options | [I20261027-232632-the-worked-example-wrote-fence-check-s-d](I20261027-232632-the-worked-example-wrote-fence-check-s-d.md) |
| verify | verification-finding | partly | no-options | [I20261027-232633-a-review-session-ran-python-and-left-too](I20261027-232633-a-review-session-ran-python-and-left-too.md) |
| verify | verification-finding | partly | no-options | [I20261027-232634-acceptance-on-the-real-cli-t6-s-retry-on](I20261027-232634-acceptance-on-the-real-cli-t6-s-retry-on.md) |
| verify | verification-finding | partly | no-options | [I20261027-232635-vloop-doctor-and-the-run-preflight-refus](I20261027-232635-vloop-doctor-and-the-run-preflight-refus.md) |
| verify | verification-finding | partly | no-options | [I20261102-112848-review-brief-s-report-step-said-brief-is](I20261102-112848-review-brief-s-report-step-said-brief-is.md) |
| verify | verification-finding | partly | no-options | [I20261102-230010-the-eval-case-s-brief-md-left-out-two-ph](I20261102-230010-the-eval-case-s-brief-md-left-out-two-ph.md) |
| verify | verification-finding | partly | no-options | [I20261103-005742-the-design-note-s-two-hard-parts-still-c](I20261103-005742-the-design-note-s-two-hard-parts-still-c.md) |
| verify | verification-finding | partly | no-options | [I20261103-031508-f4-s-list-missed-three-sentences-that-li](I20261103-031508-f4-s-list-missed-three-sentences-that-li.md) |
| verify | verification-finding | partly | no-options | [I20261105-232221-doc-fix-for-verify-s-finding-by-session](I20261105-232221-doc-fix-for-verify-s-finding-by-session.md) |
| verify | verification-finding | partly | no-options | [I20261106-213845-docs-guide-concepts-md-did-not-list-prep](I20261106-213845-docs-guide-concepts-md-did-not-list-prep.md) |
| verify | verification-finding | partly | no-options | [I20261106-213846-z2-pinned-git-s-error-as-release-git-s-e](I20261106-213846-z2-pinned-git-s-error-as-release-git-s-e.md) |
| verify | verification-finding | partly | no-options | [I20261126-094553-vloop-config-set-help-still-said-any-key](I20261126-094553-vloop-config-set-help-still-said-any-key.md) |
| verify | verification-finding | partly | no-options | [I20261126-094554-the-plan-skill-kept-the-mktemp-scratch-d](I20261126-094554-the-plan-skill-kept-the-mktemp-scratch-d.md) |
| verify | verification-finding | partly | no-options | [I20261126-094555-the-run-ran-on-windows-where-151-cmd-vlo](I20261126-094555-the-run-ran-on-windows-where-151-cmd-vlo.md) |
| verify | verification-finding | partly | no-options | [I20261126-110826-vloop-run-s-preflight-now-also-prints-th](I20261126-110826-vloop-run-s-preflight-now-also-prints-th.md) |
| verify | verification-finding | partly | no-options | [I20261126-133232-two-routes-past-the-new-pwsh-judging-tha](I20261126-133232-two-routes-past-the-new-pwsh-judging-tha.md) |
| verify | verification-finding | partly | no-options | [I20261126-141648-t3-s-close-gate-ran-vloop-in-its-own-scr](I20261126-141648-t3-s-close-gate-ran-vloop-in-its-own-scr.md) |
| verify | verification-finding | partly | no-options | [I20261126-141649-the-encoding-setup-the-contract-required](I20261126-141649-the-encoding-setup-the-contract-required.md) |
| verify | verification-finding | partly | no-options | [I20261126-161111-s3-changed-doctor-s-plugin-warnings-but](I20261126-161111-s3-changed-doctor-s-plugin-warnings-but.md) |
| verify | verification-finding | partly | no-options | [I20261126-161112-s1-step-2-took-a-checkout-build-to-be-on](I20261126-161112-s1-step-2-took-a-checkout-build-to-be-on.md) |
| verify | verification-finding | partly | no-options | [I20261126-181649-docs-domain-execution-task-md-still-said](I20261126-181649-docs-domain-execution-task-md-still-said.md) |
| verify | verification-finding | partly | no-options | [I20261126-203317-the-new-model-check-made-existing-cmd-vl](I20261126-203317-the-new-model-check-made-existing-cmd-vl.md) |
| verify | verification-finding | partly | no-options | [I20261127-202947-verify-found-the-guide-s-vloop-layout-li](I20261127-202947-verify-found-the-guide-s-vloop-layout-li.md) |
| verify | verification-finding | partly | no-options | [I20261127-202948-verify-noted-upgrade-s-help-still-says-i](I20261127-202948-verify-noted-upgrade-s-help-still-says-i.md) |
| verify | verification-finding | partly | no-options | [I20261127-202949-the-verify-fence-denies-vloop-init-so-al](I20261127-202949-the-verify-fence-denies-vloop-init-so-al.md) |
| verify | verification-finding | partly | no-options | [I20261204-000946-self-update-replaced-a-symlinked-setting](I20261204-000946-self-update-replaced-a-symlinked-setting.md) |
| verify | verification-finding | partly | no-options | [I20261204-000947-a-settings-file-that-could-not-be-writte](I20261204-000947-a-settings-file-that-could-not-be-writte.md) |
| verify | verification-finding | partly | no-options | [I20261204-000948-p4-kept-the-guide-s-next-candidate-bulle](I20261204-000948-p4-kept-the-guide-s-next-candidate-bulle.md) |
| verify | verification-finding | partly | no-options | [I20261204-121531-stale-texts-after-the-channels-version-h](I20261204-121531-stale-texts-after-the-channels-version-h.md) |
| verify | verification-finding | partly | no-options | [I20261205-121936-the-brief-did-not-name-vloop-operate-s-w](I20261205-121936-the-brief-did-not-name-vloop-operate-s-w.md) |
| verify | verification-finding | partly | no-options | [I20261205-121937-v2-kept-the-not-fit-halt-messages-unchan](I20261205-121937-v2-kept-the-not-fit-halt-messages-unchan.md) |
| verify | verification-finding | partly | no-options | [I20261205-121938-the-worked-example-assumed-a-gate-review](I20261205-121938-the-worked-example-assumed-a-gate-review.md) |
| verify | verification-finding | partly | no-options | [I20261207-194650-the-iteration-and-domain-model-diagrams](I20261207-194650-the-iteration-and-domain-model-diagrams.md) |
| verify | verification-finding | partly | no-options | [I20261210-212212-m1-compares-claude-s-registration-with-t](I20261210-212212-m1-compares-claude-s-registration-with-t.md) |
| verify | verification-finding | partly | no-options | [I20261210-212213-on-2026-12-07-claude-s-registration-move](I20261210-212213-on-2026-12-07-claude-s-registration-move.md) |
| verify | verification-finding | partly | recommended | [I20261210-230051-fixed-verify-s-finding-myself-the-doctor](I20261210-230051-fixed-verify-s-finding-myself-the-doctor.md) |
| verify | verification-finding | partly | no-options | [I20261210-230440-claude-s-vloop-marketplace-registration](I20261210-230440-claude-s-vloop-marketplace-registration.md) |
| verify | verification-finding | partly | recommended | [I20261211-003311-fixed-verify-s-two-findings-myself-vloop](I20261211-003311-fixed-verify-s-two-findings-myself-vloop.md) |
| verify | verification-finding | partly | no-options | [I20261211-003844-the-verbatim-plan-skill-sentences-the-br](I20261211-003844-the-verbatim-plan-skill-sentences-the-br.md) |
| verify | verification-finding | partly | no-options | [I20261211-020414-on-macos-a-trust-key-whose-home-part-dif](I20261211-020414-on-macos-a-trust-key-whose-home-part-dif.md) |
| verify | verification-finding | partly | no-options | [I20261212-211908-the-brief-forbade-any-go-change-but-the](I20261212-211908-the-brief-forbade-any-go-change-but-the.md) |
| verify | verification-finding | partly | no-options | [I20261213-162427-brief-check-counts-any-heading-containin](I20261213-162427-brief-check-counts-any-heading-containin.md) |
| close | carry-forward | partly | no-options | [I20260929-2325-the-bsd-tools-lesson-into-later-briefs](I20260929-2325-the-bsd-tools-lesson-into-later-briefs.md) |
| close | carry-forward | partly | no-options | [I20260930-0809-the-six-known-defects-of-b1-b3-recorded](I20260930-0809-the-six-known-defects-of-b1-b3-recorded.md) |
| close | ceremony | yes | no-options | [I20260929-2046-manual-close-run-record-consumed-status](I20260929-2046-manual-close-run-record-consumed-status.md) |
| close | ceremony | yes | no-options | [I20260929-2321-manual-close-of-b2](I20260929-2321-manual-close-of-b2.md) |
| close | ceremony | yes | no-options | [I20260930-0815-manual-close-of-b3-with-the-vloop-brief](I20260930-0815-manual-close-of-b3-with-the-vloop-brief.md) |
| close | ceremony | yes | no-options | [I20260930-1330-the-first-close-by-vloop-itself-plus-han](I20260930-1330-the-first-close-by-vloop-itself-plus-han.md) |
| close | ceremony | yes | no-options | [I20260930-2215-b5-closed-by-vloop-after-three-runs](I20260930-2215-b5-closed-by-vloop-after-three-runs.md) |
| close | ceremony | yes | no-options | [I20261001-1015-b6-closed-with-a-finding](I20261001-1015-b6-closed-with-a-finding.md) |
| close | ceremony | yes | no-options | [I20261011-2054-v0-9-0-released-so-b13-runs-on-b12-s-fix](I20261011-2054-v0-9-0-released-so-b13-runs-on-b12-s-fix.md) |
| close | ceremony | yes | no-options | [I20261015-094100-v0-10-0-released-so-b16-runs-on-b14-s-an](I20261015-094100-v0-10-0-released-so-b16-runs-on-b14-s-an.md) |
| close | ceremony | yes | no-options | [I20261015-161603-v0-11-0-released-so-b17-runs-on-b16-s-ve](I20261015-161603-v0-11-0-released-so-b17-runs-on-b16-s-ve.md) |
| close | ceremony | partly | no-options | [I20261026-092947-v0-13-0-released-after-the-two-hardening](I20261026-092947-v0-13-0-released-after-the-two-hardening.md) |
| close | ceremony | partly | no-options | [I20261028-115709-v0-14-0-released-after-b24](I20261028-115709-v0-14-0-released-after-b24.md) |
| close | ceremony | no | no-options | [I20261102-091451-the-brief-s-close-edits-this-repository](I20261102-091451-the-brief-s-close-edits-this-repository.md) |
| close | ceremony | partly | no-options | [I20261105-232224-acceptance-metrics-by-session-and-the-ki](I20261105-232224-acceptance-metrics-by-session-and-the-ki.md) |
| close | context-supply | partly | no-options | [I20261105-232222-trust-acceptance-for-the-b37-kit-s-scrat](I20261105-232222-trust-acceptance-for-the-b37-kit-s-scrat.md) |
| close | repair | yes | no-options | [I20260929-2048-local-main-reset-to-the-pre-merge-commit](I20260929-2048-local-main-reset-to-the-pre-merge-commit.md) |
| close | repair | yes | no-options | [I20261105-232223-run-sh-gatereview-sh-and-verify-sh-are-n](I20261105-232223-run-sh-gatereview-sh-and-verify-sh-are-n.md) |
| close | repair | yes | recommended | [I20261211-020413-restored-claude-s-vloop-marketplace-regi](I20261211-020413-restored-claude-s-vloop-marketplace-regi.md) |
| next | carry-forward | no | no-options | [I20260930-0900-the-shell-loop-fixed-so-sessions-cannot](I20260930-0900-the-shell-loop-fixed-so-sessions-cannot.md) |
| next | carry-forward | partly | no-options | [I20260930-0950-the-operator-role-written-down-claude-md](I20260930-0950-the-operator-role-written-down-claude-md.md) |
| next | ceremony | yes | no-options | [I20260930-1010-the-b4-draft-reached-main-inside-an-unre](I20260930-1010-the-b4-draft-reached-main-inside-an-unre.md) |
| next | ceremony | partly | no-options | [I20261004-1337-v2-0-0-beta-1-released-as-a-pre-release](I20261004-1337-v2-0-0-beta-1-released-as-a-pre-release.md) |
| next | ceremony | partly | recommended | [I20261005-0906-v2-0-0-beta-2-released-so-b11-runs-on-a](I20261005-0906-v2-0-0-beta-2-released-so-b11-runs-on-a.md) |
| next | ceremony | partly | recommended | [I20261006-1503-the-v1-0-0-and-v2-0-0-tags-deleted-befor](I20261006-1503-the-v1-0-0-and-v2-0-0-tags-deleted-befor.md) |
| next | ceremony | partly | no-options | [I20261006-1748-vloop-made-public-and-verified-from-outs](I20261006-1748-vloop-made-public-and-verified-from-outs.md) |
| next | ceremony | partly | no-options | [I20261102-210121-release-v0-15-0-rc-1-a-pre-release-for-t](I20261102-210121-release-v0-15-0-rc-1-a-pre-release-for-t.md) |
| next | ceremony | partly | no-options | [I20261106-213844-release-v0-15-0-rc-2-published-but-its-p](I20261106-213844-release-v0-15-0-rc-2-published-but-its-p.md) |
| next | ceremony | partly | no-options | [I20261109-194753-release-v0-15-0-rc-3-and-this-repository](I20261109-194753-release-v0-15-0-rc-3-and-this-repository.md) |
| next | ceremony | partly | no-options | [I20261125-214929-release-v0-15-0-rc-4-and-this-repository](I20261125-214929-release-v0-15-0-rc-4-and-this-repository.md) |
| next | ceremony | partly | no-options | [I20261202-120512-release-v0-15-0-rc-5-and-this-repository](I20261202-120512-release-v0-15-0-rc-5-and-this-repository.md) |
| next | ceremony | partly | no-options | [I20261203-181251-release-v0-15-0-rc-6-and-this-repository](I20261203-181251-release-v0-15-0-rc-6-and-this-repository.md) |
| next | ceremony | partly | no-options | [I20261204-092634-release-v0-15-0-rc-7-and-this-repository](I20261204-092634-release-v0-15-0-rc-7-and-this-repository.md) |
| next | ceremony | partly | no-options | [I20261204-220114-release-v0-15-0-rc-8-and-this-repository](I20261204-220114-release-v0-15-0-rc-8-and-this-repository.md) |
| next | ceremony | partly | no-options | [I20261205-073005-release-v0-15-0-rc-9-and-this-repository](I20261205-073005-release-v0-15-0-rc-9-and-this-repository.md) |
| next | ceremony | partly | no-options | [I20261205-161417-release-v0-15-0-rc-10-and-this-repositor](I20261205-161417-release-v0-15-0-rc-10-and-this-repositor.md) |
| next | ceremony | partly | no-options | [I20261211-182736-release-v0-15-0-rc-11-and-b53-s-acceptan](I20261211-182736-release-v0-15-0-rc-11-and-b53-s-acceptan.md) |
| next | ceremony | partly | no-options | [I20261212-190321-release-v0-15-0-rc-12-with-b57-s-registr](I20261212-190321-release-v0-15-0-rc-12-with-b57-s-registr.md) |
| next | ceremony | partly | no-options | [I20261213-163210-release-v0-15-0-rc-13-with-b59-the-last](I20261213-163210-release-v0-15-0-rc-13-with-b59-the-last.md) |
| next | decision | no | recommended | [I20261006-1237-renumbered-to-0-8-0-before-going-public](I20261006-1237-renumbered-to-0-8-0-before-going-public.md) |
| next | decision | no | recommended | [I20261014-1110-defects-narrowed-to-escapes-operator-fin](I20261014-1110-defects-narrowed-to-escapes-operator-fin.md) |
| next | direction | no | no-options | [I20260929-2130-the-metrics-and-defects-design-before-b2](I20260929-2130-the-metrics-and-defects-design-before-b2.md) |
| next | direction | no | no-options | [I20260930-0955-a-project-level-driver-over-project-stat](I20260930-0955-a-project-level-driver-over-project-stat.md) |
| next | direction | no | no-options | [I20260930-1654-a-documentation-layer-for-the-design-ste](I20260930-1654-a-documentation-layer-for-the-design-ste.md) |
| next | direction | no | no-options | [I20260930-1956-refocus-on-v1-and-intervention-data](I20260930-1956-refocus-on-v1-and-intervention-data.md) |
| next | direction | no | no-options | [I20261001-1043-horizon-now-next-later](I20261001-1043-horizon-now-next-later.md) |
| next | direction | no | no-options | [I20261001-1105-interventions-record-suggestion-and-context](I20261001-1105-interventions-record-suggestion-and-context.md) |
| next | direction | no | no-options | [I20261003-1811-the-v2-0-release-planned-the-gate-model](I20261003-1811-the-v2-0-release-planned-the-gate-model.md) |
<!-- index:end -->
