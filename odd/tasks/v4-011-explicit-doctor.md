# V4-011 — Explicit command availability
Base 20e89f126d9b6668b17e0f0d91912703e6c49d50, feat/v4-011-explicit-doctor. Staging only.
Risk: item 2 (trusted configuration and executable lookup without execution).
## Specs
S1. Enable skelepress doctor -c skelepress.config.yaml and applicable existing aliases. Use internal/config before probing. Preserve absent, empty and explicit runtime.required_commands semantics. No discovery, defaults, format overrides, JSON, or functional checks.
S2. Separate reusable requirements, executable lookup and classification from CLI presentation. Match applicable strict/permissive rules, deterministic order, streams and exits. Localize actionable diagnostics and describe only availability, never full readiness.
S3. No shell, tool execution, downloads, installation, persistent environment changes, publications, project writes or unnecessary sensitive output. No dependency or governance changes. Preserve existing worktrees and frozen M3.
S4. Test first: available and multiple missing tools, custom list, strict/lax, invalid/missing config, absent/empty lists, order, localization, sentinel and side effects. Check real binary outside repository with isolated projects, separate stdout/stderr/status, compare applicable 3.x behavior. Document limitations. Distinguish project, format and legacy runtime requirements in future evaluation.
## Tasks
T1 S1–S4 | in progress | worker, external checks and independent verification | no commit
## Log
L1. Approved first explicit command slice only. Target 250–350 changed lines. No hosted workflows or delivery. Stop at verification blockers, mandatory native corrections, escalation or substantial expansion.
L2. Reopen S2 only: count relative and mixed PATH matches (exec.ErrDot) as available for diagnosis only. Preserve execution guards and environment; test the verifier regression before correction.
