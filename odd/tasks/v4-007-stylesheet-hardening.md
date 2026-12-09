# V4-007 — Bounded public stylesheet validation

Base: `79eedf19b667fe0bdd9f8d175820c766804553fd` (integrated CFG-01). Local workspace-only slice. No staging, commits, pushes, hosted CI, merge, or release for this slice.

## Specs

1. S1 — Public `validate-config` retains readable UTF-8 checking for `output.html.custom_css`. Before reading stylesheet content, admit only regular files on local APFS within the qualified Darwin path, using path and opened-descriptor checks. Native render preflight owns render-specific CSS, imports and assets; no CSS parser or generic filesystem framework.
2. S2 — Accept up to `1 MiB` per stylesheet and `8 MiB` total per invocation; count distinct physical files once. Stop within the initial file length and reject detected changes, short reads, read failures, or invalid UTF-8. Do not promise immutable snapshots or a wall-clock deadline. Preserve rejection order, exit `1`, localized redacted field/index diagnostics on stdout and empty stderr; keep internal file-type-only validation unchanged.
3. S3 — Exercise the public command at boundaries, preserve readable/invalid UTF-8 coverage, prove repeated references are not charged twice, and cover the absolute config operand from a different invocation directory. Qualify file-backed success tests on macOS ARM64 and the actual local APFS test volume; do not claim new platform admission.
4. S4 — Record the 4.0 admission/limits compatibility decision, rollout guidance, changelog, and V4-007 verification. The YAML schema and `version: 1` remain unchanged. Preserve protected worktrees and the separate named-template CLI/distribution advisory. Run deterministic tests, applicable publication checks, independent verification and exact workspace review. No new dependencies. One bounded infrastructure diagnostic attempt (at most five minutes).

## Tasks

- T1 — S1–S3: Pin and implement bounded stylesheet admission, test qualification and public absolute-path regression. Inline, no commit.
- T2 — S4: Record the approved decision and migration, verify publications and the full candidate, independently verify and review the exact workspace. Inline with independent verifier, no commit.

## Log

- L1 — PR #304 integrated from one squash. The maintainer chose to retain standalone UTF-8 validation with regular local APFS files, inclusive 1 MiB per file and 8 MiB total, and existing redacted diagnostics. The existing stylesheet sample is 173 bytes; consumer sizes are unmeasured. This is a deliberate admission change, not a Linux/Windows qualification or full CSS parity decision.
- L2 — On macOS ARM64/local APFS, the public command accepted exact 1 MiB and 8 MiB inputs and rejected one byte over either limit. The integrated baseline failed both over-limit assertions. The candidate preserved the localized redacted field/index, exit `1`, and empty stderr. UTF-8 and absolute-operand controls passed.
- L3 — Independent verification of tree `840acdc63cabdb0ec8991ec6f6e3875fe351e026` passed S1–S3. Filesystem predicate controls and path/descriptor readback established admission before reads; no real network volume was tested. Scratch probes confirmed byte-bounded growth and truncation, read-error rejection, stable alias reuse, rejection after a detected metadata change, and the unchanged internal file-type-only check. The independent public probes confirmed diagnostic precedence and exact English and Spanish outputs. The verifier found that the compatibility register linked here for results that had not yet been recorded; this log supplies them.
- L4 — Before this evidence-only update, Go unit tests, vet, race tests, and `make gate` passed (1,200/1,200; 14 locales, 158 Markdown files, five plan cases). The rendered PDF, EPUB and VitePress Usage links targeted the migration section, which renders the locality policy, byte limits and migration example. Workspace review remains a separate step.
