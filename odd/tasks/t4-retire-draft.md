# T4.D2 — Retire the draft adapter
Base 7587ed4433ef65b80cd521aa773f1d3f9d94ac83. Staging only.
## Specs
S1. Remove Bash draft dispatch, temporary YAML, help and exclusive tests under ADR 009 and DEV-01.
S2. Preserve configured render, repeated option diagnostics and shared safety controls.
S3. Reject former invocations as unknown without writes, renderer invocation or fallback.
S4. Retire only unused strings; retain regional Portuguese diagnostics and all locales.
S5. Register the development break under ADR 002; distinguish stable migration and future native preview.
S6. Preserve distribution and editorial guarantees. Count full changes within 650 lines.
## Tasks
T1 S1–S4 — inline retirement and regression checks; no commit
T2 S5 — inline migration and documentation; no commit
T3 S1–S6 — isolated checks, independent verification and RDD; no commit
## Log
L1. Approved single retirement under CONTRIBUTING; no replacement, release or change to stable 3.x.
L2. Removed adapter and nine keys per catalog. Fourteen rejection probes passed; shared diagnostics match the baseline apart from withdrawn usage lines.
L3. Updated migration, usage, D15, compatibility, register and changelog for development only.
