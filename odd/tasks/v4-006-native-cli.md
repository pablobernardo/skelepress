# V4-006 — Native CLI

Status: Initial CLI-01 slice and its diagnostic corrections accepted. Final checker portability fixes verified locally; delivery awaits authorization. Full task remains open.

## Objective

Port command parsing, flags, exit codes, and machine-readable contracts. Evaluate the CLI parsing strategy here; do not adopt a framework or change public syntax without an approved decision.

## Scope and dependencies

Depends on V4-002, V4-005. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Differentially check help, version, info, and command/option dispatch against [the CLI contract](../migration/compatibility-contract.md), including exact stdout, stderr and exit status; for JSON, preserve keys and types.
- Check unknown or missing arguments and options, `--`, and paths with spaces. Rejected parsing must not reach network, subprocess, or write operations. Update help/docs only for approved public changes.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.

## Specs — initial and correction slices

1. **S1 — CLI-01 baseline:** compare the pinned source with the Go executable. Preserve argument boundaries, aliases, top-level dispatch, rejection status and streams; report any deliberate prototype difference narrowly.
2. **S2 — Prototype safety and contracts:** preserve the exact development version `4.0.0-dev` and the existing four-key `info --json` identity. Advertise only working commands. No shell, external command, network, writes on rejection, new dependencies or legacy fallback.
3. **S3 — Deferred parity:** leave full localized help and errors, legacy `info` data, and option parsing behind unimplemented capabilities open. Use existing catalog strings only; no new locale resolution in this slice. No unapproved public breaking change.
4. **S4 — Local evidence:** capture RED/GREEN, exact streams and exit codes, formatting, vet, tests, race, one native smoke, and six CGO-disabled builds. Cross-builds are not native acceptance. No staging, commit or delivery.
5. **S5 — R1-001:** escape unsafe control values before inserting rejected argv into catalog diagnostics. Preserve ordinary text, spaces, ampersands, interpolation-like text, established trailing-LF behavior, statuses, streams and wording. Record the approved 4.0 difference without broadening the CLI contract.
6. **S6 — R3-001:** the checker must use the supplied executable target, not Python's architecture. Verify a mismatched interpreter, using Rosetta if available.
7. **S7 — R3-002:** check fixture names, types, contents, supported permission modes and link targets without traversing links. Demonstrate a permission-change negative control where supported. Document limits.
8. **S8 — Final checker portability:** transport Unicode test argv as UTF-8 bytes on POSIX and strings on Windows. Skip only the permission-specific negative control when the fixture file cannot change its mode; keep snapshot assertions for supported mutations and normal runs. No production Go changes.

## Tasks

- T1 — S1 — Establish the pinned CLI-01 evidence — inline — complete, no commit.
- T2 — S1–S3 — Run RED and implement bounded native dispatch and output — inline — complete, no commit.
- T3 — S1–S4 — Differential, native, cross-build and independent verification; document gaps — inline + independent verifier — complete for the bounded slice, no commit.
- T4 — S5–S7 — Reproduce the advisories and implement the bounded corrections — inline — complete, no commit.
- T5 — S4–S7 — Verify corrected candidate with focused, differential, cross-build and independent checks — inline + independent verifier — complete for the bounded corrections, no commit.
- T6 — S8 — Pin the accepted candidate, verify final checker portability and prepare one coherent PR without publishing — inline — complete, no commit.

## Log

- L1 — Integration base `beb2f8a674c605597e7246ea3d686b1dea9ffb4a` and source fixture `8e391a106e10cc1d1bb5c94b27fef57f7f960129` verified. Published `v3.12.0` is distinct release evidence, not the source probe target. Observed Bash help/version aliases ignore trailing arguments, repeated `info --json` is accepted, and `--` is not a separator for top-level or `info` parsing. Missing subcommand operands can use stderr; top-level errors and `info` argument rejection use stdout.
- L2 — Focused `go test` failed on the foundation with 14 failing cases (exit 1), then passed after native dispatch and output implementation (exit 0). Standard-library token parsing preserves argv as supplied; `flag` defaults would give different status, stream and separator rules. The Go executable uses the existing English catalog for three messages; it adds no catalog data, runtime loader or locale resolution. The compact usage lists only implemented forms. Unavailable commands keep the foundation's silent exit 2, not a legacy fallback.
- L3 — Independent verification found that Bash strips trailing newlines and that Bash versions disagree on ampersand substitution. Two focused tests failed before the diagnostic-format correction, then passed. Independent recheck verified the bounded slice; the register keeps exact shell-dependent stable parity open. No legacy behavior changed.
- L4 — The final CLI-01 check passed 58 invocations per Bash version (3.2 and 5.3) on macOS ARM64 and eight foundation controls matched exactly. Nine rejected invocations retained exit and both streams under a sandbox that denied writes, child execution and loopback network access in a negative control. `gofmt`, `go vet ./...`, `go test -count=1 -v ./...` and `CGO_ENABLED=1 go test -race -count=1 ./...` passed. All six Linux/macOS/Windows AMD64/ARM64 targets built with `CGO_ENABLED=0` under Go `1.27.4`; only macOS ARM64 was executed. `go list -m all` showed the main module only.
- L5 — The maintainer accepted the initial bounded slice and approved diagnostic control escaping and literal interpolation for 4.0. Preserve the existing worktree and previous evidence; corrections only, no staging or delivery.
- L6 — Diagnostic regressions showed six failing cases across both routes before escaping and ten passing cases afterward. Simulated x86-64 Python initially expected `amd64` and failed against the actual ARM64 binary; the explicit target passed. Rosetta was not available. The old checker missed a chmod-only mutation; the corrected checker rejected it with exit 1. Four checker unit tests passed.
- L7 — Corrected CLI-01 passed 74 invocations each on Bash 3.2 and 5.3 with exact expected streams and status. Eleven controls matched the previously accepted native executable. Twelve rejections matched under macOS denial of writes, subprocesses and network; the sandbox negative controls succeeded. Formatting, Go vet, unit and race checks passed. All six `CGO_ENABLED=0` targets built under Go `1.27.4`; only `darwin/arm64` was executed.
- L8 — The independent verifier passed S4–S7 after checking the exact archived source and focused Go and Python tests, plus the native public interface. The candidate remains unstaged.
- L9 — The maintainer accepted the original three findings as resolved and approved a one-time size exception for one PR containing the initial CLI, security corrections, direct tests, differential checker and documentation. No staging, commit or delivery authorized.
- L10 — Final checker RED reproduced non-UTF-8 parent encoding and unsupported or ineffective `chmod`. All eight checker tests passed after correction. The unchanged native build passed 74 CLI-01 invocations on each of Bash 3.2 and 5.3, and the actual checker still rejected a chmod-only mutation. Production Go source and catalog unchanged; six prior cross-builds and guarded rejection evidence reused.
