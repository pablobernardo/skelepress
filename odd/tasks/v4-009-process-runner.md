# V4-009 — Process runner

Status: Local candidate checked on macOS ARM64; review and native Windows qualification pending.
Base: `3d2157e68daefdc2722c6f71fd20903380417b08` (tree `9d63b22e6e46b6556105a0053b26cb1eb6ba8538`).

## Objective

Implement a bounded subprocess runner with explicit argument vectors, cancellation, and a controlled environment.

## Scope and dependencies

Depends on V4-005. Limit changes to this capability and its tests/docs; no unrelated features, release or integration changes.

## Acceptance and evidence

- Use controlled child processes to check literal argument passing (spaces, Unicode, shell metacharacters), working-directory and environment policy, missing executables, nonzero exits, bounded stdout/stderr, and timeouts.
- Verify cancellation and child cleanup on native supported OS families, including Windows; never interpolate shell commands or log secrets. Follow [the security model](../migration/security-model.md).

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.

## Specs

1. **S1 — Invocation.** Require absolute executable and working-directory paths. Pass argv literally without shell or PATH search; on Windows, require an explicit `.exe` name. Do not wire the runner into commands or adapters.
2. **S2 — Environment and diagnostics.** Pass only the caller's explicit child environment. Return stable classes without including paths, arguments, environment values or child output in errors.
3. **S3 — Bounds and lifecycle.** Require a positive timeout, respect earlier context cancellation, wait for the direct child and bound the output drained from separate streams. Distinguish invalid requests, start failures, nonzero exits, I/O failures and context errors. Process-tree termination, discovery and isolation remain separate.
4. **S4 — Evidence.** Test with controlled Go helpers, including direct-child cleanup, exact streams, status and redaction. Verify on local macOS; record cross-builds separately from missing native Linux/Windows evidence. Only one unpublished candidate commit after local checks; no delivery or hosted execution.
5. **S5 — Windows drain.** Use asynchronous pipe reads, join both readers and verify return before independently releasing idle and busy inherited writers. Preserve other platforms and error precedence.
6. **S6 — Eligibility.** Inspect the committed same-base scope read-only. Preserve the predecessor, its authority and its allowance.

## Tasks

- T1 — S1–S5 — Implement runner and regression coverage inline (implemented; focused macOS checks passed).
- T2 — S4–S5 — Local Go checks, cross-compilation, independent verification and one local commit (single unpublished candidate; identify by its sole parent and branch `feat/v4-009-async-pipes`).
- T3 — S6 — Read-only successor eligibility and integration comparison (pending; no commit).

## Log

- L1 — Verified the refreshed integration ref and accepted Go foundation. The read-only V4-008 preservation boundary is unchanged; this task runs in its own sibling worktree.
- L2 — Focused RED exit 1 against a no-op runner; GREEN exit 0. Final macOS ARM64 focused and race runs each passed 20 test/subtest entries (including inherited pipes), full suite 107. Vet, native test-binary smoke, docs and whitespace checks passed. Six CGO-disabled builds and test compiles passed; Linux and Windows were not executed.

- L3 — Successor preparation uses the frozen base above. L1–L2 describe the predecessor only. No correction submission, recovery or new authority.
- L4 — Go 1.27.5 on macOS ARM64: focused tests initially failed because the base lacked the package. Focused and full tests then passed (109 full-suite entries), including idle and busy holders returning control before release. Formatting, vet and race checks passed. Windows AMD64 and ARM64 builds, runner vet and test compilation passed; neither binary was run.
