# Journal — B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes

Append-only narrative of this plan. Rendered state lives in .vloop/state/plan.md.

## Plan — B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes

- **Brief:** `docs/briefs/B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes.loop-brief.md`
- **Tasks:** 10

## T1 — Add the records: awaiting-operator and escalation in the plan, operator_request in the proposal, needs_operator in the iteration records, the two ruling schemas and run.gate-dispute

- **Outcome:** done (review: PASS)
- **Summary:** Records added: state/proposal/iteration fields and enums, gate-ruling/v1 and request-ruling/v1, run.gate-dispute with its docs row and tests.
- **Files:** schemas/state.v2.json, schemas/proposal.v1.json, schemas/iteration.v2.json, schemas/iteration.v3.json, schemas/gate-ruling.v1.json, schemas/request-ruling.v1.json, internal/config/config.go, docs/guide/configuration.md, internal/schema/b52_test.go
- **Notes for next iteration:** internal/schema/testdata/b52 holds copies of the gate samples, judged by name in b52_test.go. Pins of the schema list, config list and embedded count (embed_test.go, cli/schema_test.go, cmd/vloop/b2_e2e_test.go, e2e_test.go, config tests) changed only to add the new entries. The TestTaskGate* tests fail inside a loop session only because VLOOP_PLAN_SHA256 is set; unset it to run them.
