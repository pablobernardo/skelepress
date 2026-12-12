# V4-017 — Verified payload identity inspector
Baseline: `c24a315549a044f239fa3fe3efd36b0f872f2afb`. Internal, unpublished, standard-library-only increment.

## Specs
- S1. Inspect in-memory release package bytes against an independently trusted SHA-256. Return the verified digest, normalized legacy VERSION and known emoji-helper membership only after complete validation. No partial identity on failure.
- S2. Accept the existing release layout; reject ambiguous or conflicting names/types, unsafe paths, links, special entries, malformed archives and incomplete streams. Bound compressed bytes, total expanded bytes including framing, individual members and total entries. Use fixed diagnostics without archive-controlled text.
- S3. Use deterministic in-memory controls for both membership outcomes, UTF-8 VERSION normalization, digest mismatch, missing or ambiguous VERSION, late duplicates/conflicts and truncation, error paths, resource limits and repeatability. Exercise the real unpublished package as a separate positive control. No extraction, host filesystem inspection, writes, network or subprocesses in the inspector.
- S4. V4-017 owns payload identity and future managed-install qualification; V4-036 owns authorized build and release identity; V4-016 owns replacement, rollback and qualification invalidation. Do not change dependencies. Digest agreement proves none of publisher authenticity, locality, installed-instance integrity or qualification lifetime.
- S5. Run focused, full Go, vet, race, repository gate and applicable documentation checks before freeze. Verify independently and review the exact workspace. No correction rounds, staging, delivery or changes to CLI, installer, updater, release workflow or protected worktrees.

## Tasks
- T1 · S1–S4 · parent · implemented; focused checks passed and admission profile documented; no commit
- T2 · S3–S5 · parent and independent verifier · verification on the exact workspace; final verdict recorded separately; no commit

## Log
- L1. The source packager writes a deterministic gzip member containing a GNU tar built from committed payload paths. Legacy version decoding uses UTF-8, universal newlines and Python whitespace stripping. The expected digest is supplied independently, not derived as a trust decision by the inspector.
- L2. Focused tests initially failed with the inspector missing. Two malformed framing controls subsequently demonstrated erroneous qualified absence before the strict checks, and passed afterward. Baseline package control: SHA-256 `deb1a4de34ce14a08e32e2ae0f546692fb9b57c80d513626b5847561f8f1851c`, normalized version `3.12.0`, helper present. This note remains fixed for exact-workspace verification.
