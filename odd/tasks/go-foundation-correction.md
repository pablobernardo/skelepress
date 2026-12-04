# V4-004/V4-005 — Go foundation correction

Status: Local evidence recorded; hosted acceptance pending. Fixed source baseline `8e391a106e10cc1d1bb5c94b27fef57f7f960129`; input is revision 2 of the migration overlay.

## Specs

- **S1 — Official compatibility.** Confirm Go `1.27.4` is supported and the current relevant security patch, and verify archives for Linux, macOS and Windows on AMD64 and ARM64. Escalate a version discrepancy before changing the approved version. Verify signed upstream action commits, Node 24 metadata and hosted runner compatibility.
- **S2 — Foundation configuration.** Set `go.mod` and the dedicated CI workflow to Go `1.27.4`; use `GOTOOLCHAIN=local`, default builds to `CGO_ENABLED=0`, keep the foundation standard-library-only and pin `setup-go` to a verified full SHA. Keep the existing verified checkout SHA, `contents: read` and disabled credential persistence.
- **S3 — Efficient branch CI.** Run one Linux job for ordinary 4.x PR updates with formatting, vet, tests, a test-only CGO race lane, six CGO-disabled cross-builds and a native executable smoke check. Run additional native macOS/Windows only on selected foundation/platform/release evidence PRs. Avoid overlapping push/PR triggers and default-branch-dependent manual dispatch. The workflow must not grant delivery permissions.
- **S4 — Local evidence.** Verify formatting, vet, all existing tests, exact toolchain use, current-platform executable behavior and six successful CGO-disabled builds; label cross-builds as non-native. Check workflow YAML and event routing with installed tools. Hosted execution and unavailable native acceptance stay pending.
- **S5 — Scope and evidence.** Check that a future branch push alone is not a Pages or release trigger under the reviewed workflows; V4-036 still blocks experiments. Record actual verification in the ADR, ODD, migration notes and manifest while preserving legacy and source bytes. No runtime or legacy workflow changes, library/toolchain/dependency installation, repository settings, remote dispatch, issues or Git delivery mutations.

## Tasks

- T1 — S1, S5 — Verify official compatibility and input manifest; capture red workflow expectations — inline — no commit.
- T2 — S2–S3 — Align the module and dedicated workflow; preserve runtime and delivery boundaries — inline — no commit.
- T3 — S3–S4 — Run local verification plus independent workflow/environment check — inline and verifier — no commit.
- T4 — S4–S5 — Record local evidence and explicit hosted gaps; validate manifest and scope — inline — no commit.

## Log

- L1 — Official Go release and download metadata list `1.27.4` as the current supported 1.27 patch with all six archive targets. This slice keeps the accepted version and does not change the identity-only Go runtime.
- L2 — Nine workflow and module assertions rejected revision 2 and accepted the corrected CI. Strict YAML lint, Bash syntax and ShellCheck, and PowerShell AST parsing passed. Independent verification found no configuration or delivery-scope blocker; it did not substitute for hosted runs.
- L3 — Go formatting, vet, four unit tests, the test-only local race run, and the built macOS ARM64 identity and rejection smoke passed. All six CGO-disabled builds passed; only the local binary was executed. Go rejected a test module requiring a newer toolchain with switching disabled. Observations and remaining hosted gaps are in [V4-004](v4-004-go-spike.md) and [V4-005](v4-005-go-foundation.md).
