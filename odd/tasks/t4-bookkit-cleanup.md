# T4.D1b.2 + T4.D1c — Remove residual Bookkit resources
Base ddbb43c6a22d74f9f299df1800b0d270b7fee79f after #355. Staging only.
## Specs
S1. Delete the inactive historical tests/l1/bookkit.sh (blob 14a78fa194489f7afd25cc5c56f684410e866278); retain independent controls and Git history.
S2. Remove only book.help.{description,projects,check,out,template,help,examples,positionals,options} in all 14 catalogs and the Swedish whitespace assertion. No product callers remain.
S3. Drop the loader exception, keeping discovery and bidirectional registration aligned.
S4. Preserve public behavior, including rejection without writes or fallback, and dated PDF/EPUB coverage.
S5. Preserve distribution safety, shared resources, documentation and V4-015 recovery. Verify embedded catalogs and candidate packages.
S6. Count all deletions for review under the CONTRIBUTING retirement exception. Only the identical 1,375-line deletion is already charged; incremental limit 242.
## Tasks
T1. S1–S6 — Joint residual retirement, inline; isolated gates, independent verification and RDD; no commit.
## Log
L1. Joint cleanup supersedes separate sequencing in T4.D1b S5. ADR 009 and DEV-01: no further public capability is withdrawn.
