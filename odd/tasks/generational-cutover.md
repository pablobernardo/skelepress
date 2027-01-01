# Development cutover (T3)
Base db43e1e after #351. Documentation only, staged; limit 500 changed lines.
## Specs
S1. Separate development retirement from release readiness. Preserve stable history, review, security and explicit approval for each break.
S2. Classify qualified scope, gaps, controls, future editorial goals and dependencies. Estimate T4 separately from T5; no implementation or retirement.
S3. Check documentation and contracts, obtain independent verification and assess staged changes. No local full gate, workflows or delivery.
## Tasks
T1 S1–S2 inline — decision and references; no commit
T2 S3 parent and verifier — evidence and governance; no commit
## T4 planning estimate

At db43e1e, `wc -l` counts 4,890 lines in the entrypoint and runtime plus
969 in the Bookkit builder. Review these 5,859 proposed deletions separately;
do not count legacy suites, delivery tooling or shared assets as disposable.
A literal search across Make, workflows, scripts and tests finds 62 files
including the producers themselves. Resolve indirect consumers before sizing
further deletions.

Assuming unavailable distribution fails closed rather than building a new
installer, allow roughly 1–2 engineering weeks, not an authorization or cap:

| Work | Estimated changed lines excluding bulk deletion |
| --- | ---: |
| New Go checks for uncovered active guarantees | 150–350 |
| Entry points, payload checks and consumer adaptations | 200–450 |
| Regression and negative tests | 300–700 |
| CI and Make transitions | 120–300 |
| Documentation and migration | 100–250 |

Re-estimate after mapping controls, especially archive ownership and CI
coverage. If equivalent protection requires a new installer or format,
stop for a scope decision. Do not split off a reader-only transition.

## Log
L1. T1 (#349) and T2 (#351) integrated. Development direction accepted; execution of the cut requires separate authorization.
